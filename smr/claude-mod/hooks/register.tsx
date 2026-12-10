// Mod „Projektübersicht“: zeigt neben dem Chat, was im Repo ansteht, in Reitern (Start, Architektur,
// Arbeit, Dateien, Worktrees). Die Daten kommen aus `leno objects --json` und `leno worktrees --json`;
// fehlt leno oder ist es zu alt, steht ein Hinweis da. Der Mod liest keine Markdown-Dateien.
//
// Jeder Reiter steht in hooks/tabs/<name>.tsx; hier liegen Laden, Reiterleiste und Tasten
// (← und → blättern, 1 bis 5 wählen, r lädt neu).

import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register } from 'claude-code'

import type { Loaded, Target } from '../types'
import { LENO_MISSING, LENO_TIMEOUT_MS, NO_DATA, judgeLeno, plainText, refOf, viewOf } from './model'
import type { LenoRun } from './model'
import { TABS, stepTab } from './tabs'
import { activeKpi, judgeWorktrees, worktreeRef, worktreesOf } from './worktrees'

const PANE = 'project-overview'
const TITLE = 'Projektübersicht'

const loaded = atom({ plugin: 'project-overview', key: 'loaded' } as const, null, { shape: 'loaded-4' })
/** Wurzel des Repos, einmal je Sitzung ermittelt. */
const rootAtom = atom({ plugin: 'project-overview', key: 'root' } as const, '')
/** Gewählter Reiter (Index in TABS). */
const tabAtom = atom({ plugin: 'project-overview', key: 'tab' } as const, 0)

/** Wurzel des Git-Repos des Arbeitsordners (ohne Git der Arbeitsordner); nur beim ersten Mal gefragt. */
async function rootOf($: EngineInterface): Promise<string> {
  const known = await read($, rootAtom)
  if (known) return known
  const cwd = await $.session.cwd()
  const r = await $.process.run(['git', 'rev-parse', '--show-toplevel'], { cwd, timeoutMs: 5000 }).catch(() => undefined)
  const root = r && r.exitCode === 0 && r.stdout.trim() ? r.stdout.trim() : cwd
  await update($, rootAtom, () => root)
  return root
}

async function runLeno($: EngineInterface, root: string, command: 'objects' | 'worktrees'): Promise<LenoRun> {
  const started = Date.now()
  try {
    const r = await $.process.run(['leno', command, '--json'], { cwd: root, timeoutMs: LENO_TIMEOUT_MS })
    return { kind: 'done', exitCode: r.exitCode, stdout: r.stdout, isTruncated: r.isStdoutTruncated }
  } catch (err) {
    // Abgelehnt heißt: startet nicht (leno fehlt) oder läuft noch nach der Frist.
    const msg = err instanceof Error ? err.message : String(err)
    const isTimeout = /time|still running/i.test(msg) || Date.now() - started >= LENO_TIMEOUT_MS - 500
    return isTimeout ? { kind: 'timeout' } : { kind: 'absent' }
  }
}

/**
 * Fügt Objekte und Worktrees zur fertigen Ansicht oder zum Grund, warum es keine gibt. Die Worktrees
 * haben ihren eigenen Hinweis; die Kennzahl „aktive Worktrees“ kommt nur dazu, wenn leno sie
 * geliefert hat.
 */
function compose(objects: LenoRun | undefined, worktrees: Loaded['worktrees']): Loaded {
  if (!objects) return { problem: 'Lese die Projektübersicht …', worktrees }
  const verdict = judgeLeno(objects)
  if ('objects' in verdict) {
    const view = viewOf(verdict.objects)
    if (worktrees?.list) view.kpis.push(activeKpi(worktrees.list))
    return { view, worktrees }
  }
  if ('problem' in verdict) return { problem: verdict.problem, worktrees }
  return { problem: LENO_MISSING, worktrees }
}

/**
 * Liest Objekte und Worktrees aus leno, beide gleichzeitig und unabhängig: Was zuerst fertig ist,
 * erscheint zuerst (`publish`), bis dahin bleibt der vorige Stand der Worktrees stehen. So wartet
 * die Übersicht nicht auf langsame Worktrees und umgekehrt.
 */
async function load($: EngineInterface, publish: (l: Loaded) => Promise<void>): Promise<Loaded> {
  const root = await rootOf($)
  let objects: LenoRun | undefined
  let worktrees = (await read($, loaded))?.worktrees
  // Nacheinander schreiben, jeweils den neuesten Stand: Ein früher gebautes Ergebnis überschreibt
  // nie ein späteres.
  let chain = Promise.resolve()
  const show = () => (chain = chain.then(() => publish(compose(objects, worktrees))))
  await Promise.all([
    runLeno($, root, 'objects').then(r => {
      objects = r
      return show()
    }),
    runLeno($, root, 'worktrees').then(r => {
      worktrees = worktreesOf(judgeWorktrees(r))
      return objects ? show() : undefined
    }),
  ])
  await chain
  return compose(objects, worktrees)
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
      const publish = async (l: Loaded) => {
        if (mine !== generation) return
        await update($, loaded, () => l)
        $.ui.status(l.view?.status)
      }
      now = await load($, publish).catch(async () => {
        const failed = { problem: NO_DATA }
        await publish(failed)
        return failed
      })
    } while (isWanted)
    return now
  }
  inFlight = run().finally(() => {
    inFlight = undefined
  })
  return inFlight
}

/** Legt einen Verweis (auf Datei und Zeile oder einen Worktree) ins Eingabefeld des Chats. */
async function toChat($: EngineInterface, ref: string): Promise<void> {
  const box = await $.prompt.read().catch(() => ({ text: '' }))
  const sep = box.text && !/\s$/.test(box.text) ? ' ' : ''
  const filled = await $.prompt.fill({ text: `${sep}${ref} `, mode: 'append' }).catch(() => ({ isFilled: false }))
  if (!filled.isFilled) $.ui.toast(`Konnte nichts ins Eingabefeld legen: ${ref}`)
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
    void refresh($).catch(() => undefined)
    return started
  })

  // Nach jeder Antwort neu lesen: Dateien können sich geändert haben.
  on('turn.complete', async ($, e, next) => {
    const done = await next(e)
    void refresh($).catch(() => undefined)
    return done
  })

  on('command.run', { command: 'project-overview' }, async $ => {
    const now = await refresh($)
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
    // Ohne Objektansicht bleibt der Reiter Worktrees erreichbar, wenn seine Liste da ist.
    if (!v && (e.props.placement === 'widget' || !now.worktrees?.list)) {
      return (
        <Box flexDirection="column">
          <Text color="warning" wrap="wrap">{now.problem ?? NO_DATA}</Text>
          <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => refresh($)} />
        </Box>
      )
    }
    if (v && e.props.placement === 'widget') return <Text wrap="truncate-end">{v.status}</Text>

    const at = wrap(await read($, tabAtom))
    const tab = TABS[at]!
    return (
      <Box flexDirection="column">
        <Box flexDirection="row" gap={2} flexWrap="wrap" marginBottom={1}>
          {TABS.map((t, n) => (
            <Button key={`tab-${t.key}`} label={t.label} hotkey={String(n + 1)} plain dimColor={n !== at} onPress={() => selectTab($, n)} />
          ))}
        </Box>
        {v || tab.withoutView ? (
          tab.render({
            ui,
            loaded: now,
            toChat: (t: Target) => void toChat($, refOf(t)),
            toChatWorktree: (dir: string) => void toChat($, worktreeRef(dir)),
          })
        ) : (
          <Text color="warning" wrap="wrap">{now.problem ?? NO_DATA}</Text>
        )}
        <Box flexDirection="row" gap={2} marginTop={1}>
          <Text dimColor>← → oder 1–5 wechseln den Reiter.</Text>
          <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => refresh($)} />
        </Box>
      </Box>
    )
  })
}
