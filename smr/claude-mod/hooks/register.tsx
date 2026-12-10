// Mod „Projektübersicht“: zeigt neben dem Chat, was im Repo ansteht. Die Daten kommen aus
// `leno objects --json`; fehlt leno oder kennt es den Befehl noch nicht, aus der Vorschau
// smr/contract/objects.preview.json (sichtbar als „Vorschau“). Antwortet leno unbrauchbar,
// steht das als Hinweis da. Der Mod liest keine Markdown-Dateien.

import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register } from 'claude-code'

import type { Loaded, Row, Target } from '../types'
import { LENO_TIMEOUT_MS, NO_DATA, PREVIEW_NOTE, PREVIEW_PATH, judgeLeno, plainText, previewOf, refOf, viewOf } from './model'
import type { LenoRun } from './model'

const PANE = 'project-overview'
const TITLE = 'Projektübersicht'

const loaded = atom({ plugin: 'project-overview', key: 'loaded' } as const, null, { shape: 'loaded-2' })
/** Wurzel des Repos, einmal je Sitzung ermittelt. */
const rootAtom = atom({ plugin: 'project-overview', key: 'root' } as const, '')

const joinPath = (a: string, b: string) => `${a.replace(/\/+$/, '')}/${b}`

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

/** Liest die Objekte: zuerst leno, sonst die Vorschau im Repo; liefert die fertige Ansicht. */
async function load($: EngineInterface): Promise<Loaded> {
  const root = await rootOf($)
  const verdict = judgeLeno(await runLeno($, root))
  if ('objects' in verdict) return { view: viewOf(verdict.objects) }
  if ('problem' in verdict) return { problem: verdict.problem }
  const file = joinPath(root, PREVIEW_PATH)
  if (!(await $.fs.exists(file).catch(() => false))) return { problem: NO_DATA }
  const r = previewOf(String(await $.fs.read(file).catch(() => '')))
  return r.objects ? { view: viewOf(r.objects) } : { problem: r.problem ?? NO_DATA }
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

/** Legt eine Referenz auf Datei und Zeile ins Eingabefeld des Chats. */
async function toChat($: EngineInterface, t: Target): Promise<void> {
  const box = await $.prompt.read().catch(() => ({ text: '' }))
  const sep = box.text && !/\s$/.test(box.text) ? ' ' : ''
  const filled = await $.prompt.fill({ text: `${sep}${refOf(t)} `, mode: 'append' }).catch(() => ({ isFilled: false }))
  if (!filled.isFilled) $.ui.toast(`Konnte nichts ins Eingabefeld legen: ${refOf(t)}`)
}

const TONE: Record<NonNullable<Row['tone']>, { dimColor?: boolean; color?: string }> = {
  normal: {},
  dim: { dimColor: true },
  warning: { color: 'warning' },
  success: { color: 'success' },
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({
      name: 'project-overview',
      description: 'Projektübersicht neben dem Chat öffnen: Vorhaben, Features, Entscheidungen, offene Arbeit',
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

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Button, Text } = $.ui.resolve(e)
    const now = await read($, loaded)
    if (!now) return <Text dimColor>Lese die Projektübersicht …</Text>
    const v = now.view
    if (!v) {
      return (
        <Box flexDirection="column">
          <Text color="warning" wrap="wrap">{now.problem ?? NO_DATA}</Text>
          <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => refresh($)} />
        </Box>
      )
    }
    if (e.props.placement === 'widget') return <Text wrap="truncate-end">{v.status}</Text>

    return (
      <Box flexDirection="column">
        {v.isPreview ? <Text color="warning" wrap="wrap">{PREVIEW_NOTE}</Text> : null}
        <Box flexDirection="row" gap={2} flexWrap="wrap" marginBottom={1}>
          {v.kpis.map(k => (
            <Text key={`kpi-${k.key}`}>
              <Text bold>{String(k.value)}</Text> {k.label}
            </Text>
          ))}
        </Box>
        {v.groups.map(g => (
          <Box key={`group-${g.key}`} flexDirection="column" marginBottom={1}>
            <Text bold>{g.title}</Text>
            {g.rows.length === 0 ? <Text dimColor>  nichts</Text> : null}
            {g.rows.map(r => {
              const line = (
                <Text {...TONE[r.tone ?? 'normal']} wrap="truncate-end">
                  {'  '.repeat((r.indent ?? 0) + 1) + r.text}
                  {r.note ? <Text dimColor>{`  ${r.note}`}</Text> : null}
                </Text>
              )
              const t = r.target
              return t ? (
                <Button key={`row-${r.key}`} plain onPress={() => toChat($, t)}>
                  {line}
                </Button>
              ) : (
                <Box key={`row-${r.key}`}>{line}</Box>
              )
            })}
          </Box>
        ))}
        <Box flexDirection="row" gap={2}>
          <Text dimColor>Klick auf eine Zeile legt einen Verweis ins Eingabefeld.</Text>
          <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => refresh($)} />
        </Box>
      </Box>
    )
  })
}
