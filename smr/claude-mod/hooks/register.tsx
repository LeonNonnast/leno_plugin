// Mod „Projektübersicht“: zeigt neben dem Chat, was im Repo ansteht, in Reitern (Start, Architektur,
// Arbeit, Dateien, Worktrees). Die Daten kommen aus `leno objects --json`, die geänderten Dateien
// aus `leno files --json`; fehlt leno oder ist es zu alt, steht ein Hinweis da. Der Mod liest keine
// Markdown-Dateien.
//
// Jeder Reiter steht in hooks/tabs/<name>.tsx; hier liegen Laden, Reiterleiste und Tasten
// (← und → blättern, 1 bis 5 wählen, r lädt neu). Neu gelesen wird nach jeder Antwort, die
// geänderten Dateien zusätzlich kurz nach jedem Schreiben einer Datei (Edit, Write).

import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register, Timer } from 'claude-code'

import type { FilesState, Loaded, Target } from '../types'
import { FILES_LIMIT, FILES_TIMEOUT_MS, FLASH_MS, SETTLE_MS, judgeFiles, nextFiles, relativeTo } from './files'
import type { FilesRun } from './files'
import { LENO_MISSING, LENO_TIMEOUT_MS, NO_DATA, judgeLeno, plainText, refOf, viewOf } from './model'
import type { LenoRun } from './model'
import { TABS, stepTab } from './tabs'

const PANE = 'project-overview'
const TITLE = 'Projektübersicht'

const loaded = atom({ plugin: 'project-overview', key: 'loaded' } as const, null, { shape: 'loaded-3' })
/** Wurzel des Repos, einmal je Sitzung ermittelt. */
const rootAtom = atom({ plugin: 'project-overview', key: 'root' } as const, '')
/** Geänderte Dateien für den Reiter „Dateien“. */
const filesAtom = atom({ plugin: 'project-overview', key: 'files' } as const, null, { shape: 'files-1' })
/** Gewählter Reiter (Index in TABS). */
const tabAtom = atom({ plugin: 'project-overview', key: 'tab' } as const, 0)

/**
 * Wurzel des Git-Repos des Arbeitsordners (ohne Git der Arbeitsordner). Quelle ist rootAtom, also
 * einmal je Sitzung gefragt; gleichzeitige Fragen teilen sich nur die gerade laufende Abfrage.
 */
let rootAsking: Promise<string> | undefined
function rootOf($: EngineInterface): Promise<string> {
  if (rootAsking) return rootAsking
  const asking = (async () => {
    const known = await read($, rootAtom)
    if (known) return known
    const cwd = await $.session.cwd()
    const r = await $.process.run(['git', 'rev-parse', '--show-toplevel'], { cwd, timeoutMs: 5000 }).catch(() => undefined)
    const root = r && r.exitCode === 0 && r.stdout.trim() ? r.stdout.trim() : cwd
    await update($, rootAtom, () => root)
    return root
  })()
  rootAsking = asking
  // Danach gilt wieder rootAtom: kein Wert über die Sitzung hinaus im Modul.
  void asking.catch(() => undefined).finally(() => {
    if (rootAsking === asking) rootAsking = undefined
  })
  return asking
}

async function runLeno($: EngineInterface, root: string): Promise<LenoRun> {
  const started = Date.now()
  try {
    const r = await $.process.run(['leno', 'objects', '--json'], { cwd: root, timeoutMs: LENO_TIMEOUT_MS })
    return { kind: 'done', exitCode: r.exitCode, stdout: r.stdout, isTruncated: r.isStdoutTruncated }
  } catch (err) {
    // Abgelehnt heißt: startet nicht (leno fehlt) oder läuft noch nach der Frist.
    const msg = err instanceof Error ? err.message : String(err)
    const isTimeout = /time|still running/i.test(msg) || Date.now() - started >= LENO_TIMEOUT_MS - 500
    return isTimeout ? { kind: 'timeout' } : { kind: 'absent' }
  }
}

/** Liest die Objekte aus leno und liefert die fertige Ansicht oder den Grund, warum es keine gibt. */
async function load($: EngineInterface): Promise<Loaded> {
  const verdict = judgeLeno(await runLeno($, await rootOf($)))
  if ('objects' in verdict) return { view: viewOf(verdict.objects) }
  if ('problem' in verdict) return { problem: verdict.problem }
  return { problem: LENO_MISSING }
}

// Neu laden nur einmal gleichzeitig: Wer während eines Laufs fragt, bekommt einen weiteren Lauf
// danach; geschrieben wird nur das Ergebnis der jüngsten Generation.
let generation = 0
let inFlight: Promise<Loaded> | undefined
let isWanted = false

function refresh($: EngineInterface): Promise<Loaded> {
  if (inFlight) {
    isWanted = true
    return inFlight
  }
  const run = async (): Promise<Loaded> => {
    let now: Loaded
    do {
      isWanted = false
      const mine = ++generation
      now = await load($).catch(() => ({ problem: NO_DATA }))
      if (mine === generation) {
        await update($, loaded, () => now)
        $.ui.status(now.view?.status)
      }
    } while (isWanted)
    return now
  }
  inFlight = run().finally(() => {
    inFlight = undefined
  })
  return inFlight
}

// ── Geänderte Dateien ─────────────────────────────────────────────────────────

/** Werkzeuge, nach denen die Liste neu gelesen wird: Der Agent hat eine Datei geschrieben. */
const WRITING_TOOLS = ['Edit', 'Write', 'NotebookEdit']

async function runFiles($: EngineInterface, root: string): Promise<FilesRun> {
  const started = Date.now()
  try {
    const r = await $.process.run(['leno', 'files', '--json', '--limit', String(FILES_LIMIT)], { cwd: root, timeoutMs: FILES_TIMEOUT_MS })
    return { kind: 'done', exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr, isTruncated: r.isStdoutTruncated }
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err)
    const isTimeout = /time|still running/i.test(msg) || Date.now() - started >= FILES_TIMEOUT_MS - 500
    return isTimeout ? { kind: 'timeout' } : { kind: 'absent' }
  }
}

/** Seit dem letzten Lauf geschriebene Dateien (relativ zum Repo); sie leuchten nach dem Lauf auf. */
const touched = new Set<string>()
let filesInFlight: Promise<void> | undefined
let isFilesWanted = false
let settleTimer: Timer | undefined
let flashTimer: Timer | undefined

/** Liest die geänderten Dateien; ein Lauf zur Zeit, wer währenddessen fragt, bekommt einen weiteren. */
function refreshFiles($: EngineInterface): Promise<void> {
  if (filesInFlight) {
    isFilesWanted = true
    return filesInFlight
  }
  const run = async () => {
    do {
      isFilesWanted = false
      const wrote = [...touched]
      touched.clear()
      const verdict = await runFiles($, await rootOf($))
        .then(judgeFiles)
        .catch(() => ({ problem: 'Die geänderten Dateien ließen sich nicht lesen.' }))
      let now: FilesState | undefined
      await update($, filesAtom, prev => (now = nextFiles(prev, verdict, wrote)))
      if (now?.flash.length) unflashLater($)
    } while (isFilesWanted)
  }
  filesInFlight = run().finally(() => {
    filesInFlight = undefined
  })
  return filesInFlight
}

/** Nach FLASH_MS hört das Aufleuchten auf; ein neues Aufleuchten startet die Frist neu. */
function unflashLater($: EngineInterface): void {
  flashTimer?.cancel()
  try {
    flashTimer = $.clock.after(FLASH_MS, () => {
      flashTimer = undefined
      void update($, filesAtom, s => (s && s.flash.length ? { ...s, flash: [] } : s)).catch(() => undefined)
    })
  } catch {
    flashTimer = undefined
  }
}

/** Nach einem Schreiben: kurz sammeln, dann einmal neu lesen (mehrere Schreibvorgänge, ein Lauf). */
function afterWrite($: EngineInterface, path: string): void {
  if (path) touched.add(path)
  if (settleTimer) return
  try {
    settleTimer = $.clock.after(SETTLE_MS, () => {
      settleTimer = undefined
      void refreshFiles($).catch(() => undefined)
    })
  } catch {
    settleTimer = undefined
    void refreshFiles($).catch(() => undefined)
  }
}

/** Liest Übersicht und Dateien neu. */
const refreshAll = ($: EngineInterface) => Promise.all([refresh($), refreshFiles($).catch(() => undefined)]).then(([now]) => now)

/** Legt eine Referenz auf Datei und Zeile ins Eingabefeld des Chats. */
async function toChat($: EngineInterface, t: Target): Promise<void> {
  const box = await $.prompt.read().catch(() => ({ text: '' }))
  const sep = box.text && !/\s$/.test(box.text) ? ' ' : ''
  const filled = await $.prompt.fill({ text: `${sep}${refOf(t)} `, mode: 'append' }).catch(() => ({ isFilled: false }))
  if (!filled.isFilled) $.ui.toast(`Konnte nichts ins Eingabefeld legen: ${refOf(t)}`)
}

const wrap = (n: number) => ((n % TABS.length) + TABS.length) % TABS.length
const selectTab = ($: EngineInterface, n: number) => update($, tabAtom, () => wrap(n))

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({
      name: 'project-overview',
      description: 'Projektübersicht neben dem Chat öffnen: Start, Architektur, Arbeit, Dateien, Worktrees',
    })
    const started = await next(e)
    void refreshAll($).catch(() => undefined)
    return started
  })

  // Nach jeder Antwort neu lesen: Dateien können sich geändert haben.
  on('turn.complete', async ($, e, next) => {
    const done = await next(e)
    void refreshAll($).catch(() => undefined)
    return done
  })

  // Nach jedem Schreiben einer Datei die geänderten Dateien neu lesen (Feature files-view, AC-02).
  on('classic.PostToolUse', { tool_name: WRITING_TOOLS }, async ($, e, next) => {
    const done = await next(e)
    const input = (typeof e.tool_input === 'object' && e.tool_input !== null ? e.tool_input : {}) as { file_path?: unknown; notebook_path?: unknown }
    const root = await rootOf($).catch(() => '')
    afterWrite($, relativeTo(root, input.file_path ?? input.notebook_path))
    return done
  }).catch(($, e, next) => next(e)) // nur Beobachter: nie etwas blockieren

  on('command.run', { command: 'project-overview' }, async $ => {
    const now = await refreshAll($)
    const opened = await $.ui.open({ id: PANE, title: TITLE, focus: true })
    if (opened.isPlaced) return { text: now.view ? `Projektübersicht geöffnet · ${now.view.status}.` : (now.problem ?? NO_DATA) }
    return { text: now.view ? plainText(now.view) : (now.problem ?? NO_DATA) }
  })

  // ← und → blättern durch die Reiter, solange der Bereich die Tasten hat.
  on('ui.key', { component: 'Pane', requestId: PANE, key: ['left', 'right'] }, async ($, e) => {
    await selectTab($, stepTab(wrap(await read($, tabAtom)), e.key === 'left' ? 'left' : 'right'))
    return {}
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const ui = $.ui.resolve(e)
    const { Box, Button, Text } = ui
    const now = await read($, loaded)
    if (!now) return <Text dimColor>Lese die Projektübersicht …</Text>
    const v = now.view
    if (!v) {
      return (
        <Box flexDirection="column">
          <Text color="warning" wrap="wrap">{now.problem ?? NO_DATA}</Text>
          <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => refreshAll($)} />
        </Box>
      )
    }
    if (e.props.placement === 'widget') return <Text wrap="truncate-end">{v.status}</Text>

    const at = wrap(await read($, tabAtom))
    const tab = TABS[at]!
    return (
      <Box flexDirection="column">
        <Box flexDirection="row" gap={2} flexWrap="wrap" marginBottom={1}>
          {TABS.map((t, n) => (
            <Button key={`tab-${t.key}`} label={t.label} hotkey={String(n + 1)} plain dimColor={n !== at} onPress={() => selectTab($, n)} />
          ))}
        </Box>
        {tab.render({ ui, loaded: now, files: tab.key === 'files' ? await read($, filesAtom) : null, toChat: t => void toChat($, t) })}
        <Box flexDirection="row" gap={2} marginTop={1}>
          <Text dimColor>← → oder 1–5 wechseln den Reiter.</Text>
          <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => refreshAll($)} />
        </Box>
      </Box>
    )
  })
}
