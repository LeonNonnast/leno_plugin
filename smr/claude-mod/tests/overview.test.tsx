// Projektübersicht: Kennzahlen, Gruppen, Vorschau-Hinweis, Klick in den Chat, Statuszeile,
// sichere Pfade, Antworten von leno und Reihenfolge beim Neu laden.
// Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier steht für die Engine.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { judgeLeno, num, parseObjects, safePath, statusOf, str, viewOf } from '../hooks/model'

const ROOT = '/repo'

const DATA = {
  format: 'leno-objects/0',
  isPreview: false,
  objects: [
    { type: 'concept', id: 'CONCEPT.md', title: 'Gesamtvorhaben', path: 'CONCEPT.md', line: 1, summary: 'Ein Projekt erklärt sich selbst.' },
    {
      type: 'feature', id: 'docs/features/a.md', title: 'Objekte darstellen', path: 'docs/features/a.md', line: 1,
      summary: '', criteria: [{ id: 'AC-01', line: 12, text: 'x', isProposal: false }],
      progress: { covered: 0, total: 1, isKnown: false }, intents: ['I-0002', 'I-0003'],
    },
    { type: 'adr', id: 'ADR-0001', title: 'Eine CLI', path: 'cli/docs/adr/ADR-0001.md', line: 1, status: 'angenommen' },
    {
      type: 'intent', id: 'I-0002', title: 'Übersicht', path: 'cli/docs/intents/I-0002.md', line: 1, status: 'in_progress',
      tasks: [
        { id: 'T1', title: 'Vertrag', status: 'done', line: 8 },
        { id: 'T2', title: 'Mod', status: 'in_progress', line: 12 },
        { id: 'T3', title: 'Weg', status: 'cancelled', line: 16 },
      ],
    },
    { type: 'intent', id: 'I-0003', title: 'Später', path: 'cli/docs/intents/I-0003.md', line: 1, status: 'planned', tasks: [] },
    { type: 'intent', id: 'I-0001', title: 'Fertig', path: 'cli/docs/intents/I-0001.md', line: 1, status: 'done', tasks: [] },
    { type: 'unbekannt', id: 'x', title: 'x', path: 'x' },
  ],
  findings: [],
}

const json = (patch: object = {}) => JSON.stringify({ ...DATA, ...patch })

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 100, placement: 'dock', scroll: { offset: 0, bodyRows: 60 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

type Answer = { exitCode: number; stdout: string; isStdoutTruncated?: boolean }
type Leno = Answer | 'absent' | 'timeout' | (() => Promise<Answer>)

/** Engine-Ersatz: leno antwortet je Aufruf wie angegeben, die Vorschau liegt im Repo (oder nicht). */
function engine(on: On, opts: { leno?: Leno[]; preview?: string }) {
  const box = { text: 'Schau dir an' }
  const fills: string[] = []
  const statuses: (string | undefined)[] = []
  const calls = { git: 0, leno: 0 }
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: '', isStdoutTruncated: r.isStdoutTruncated ?? false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', (_, e) => {
    statuses.push(e.text)
    return { value: undefined }
  })
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: `${ROOT}/cli` }))
  on('process.run', async (_, e) => {
    if (e.argv[0] === 'git') {
      calls.git++
      return res({ exitCode: 0, stdout: `${ROOT}\n` })
    }
    const answers = opts.leno ?? ['absent']
    const a = answers[Math.min(calls.leno++, answers.length - 1)]!
    // `{ deny }` lässt den Aufruf ablehnen, wie die Engine es bei fehlendem Programm oder Frist tut.
    if (a === 'absent') return { deny: 'spawn leno ENOENT' }
    if (a === 'timeout') return { deny: 'leno is still running after the timeout' }
    return res(typeof a === 'function' ? await a() : a)
  })
  on('fs.exists', (_, e) => ({ value: !!opts.preview && e.path === `${ROOT}/smr/contract/objects.preview.json` }))
  on('fs.read', () => ({ value: opts.preview ?? '' }))
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)
    box.text += e.text
    return { isFilled: true }
  })
  return { fills, statuses, box, calls }
}

async function open($: any) {
  await $.session.start({ cwd: `${ROOT}/cli`, surface: 'terminal', isInteractive: true })
  return $.command.run(typed)
}

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: Kennzahlen zählen offene Arbeit (geplant, in Arbeit, in Prüfung)', () => {
  const o = parseObjects(json()).objects!
  const v = viewOf(o)
  expect(v.kpis.map(k => `${k.value} ${k.label}`)).toEqual(['1 Vorhaben', '1 Features', '1 Entscheidungen', '2 offene Arbeit', '0 Hinweise'])
  const work = v.groups.find(g => g.key === 'work')!
  expect(work.title).toBe('Offene Arbeit')
  expect(work.rows.map(r => r.key)).toEqual(['intent:I-0002', 'task:I-0002/T2', 'intent:I-0003'])
  expect(work.rows[1]?.target).toEqual({ path: 'cli/docs/intents/I-0002.md', line: 12 })
  expect(statusOf(o)).toBe('I-0002 · 1/2 Schritte')
})

test('Modell: Features nennen ihre Intents mit Status, Fortschritt „noch unbekannt“', () => {
  const v = viewOf(parseObjects(json()).objects!)
  const f = v.groups.find(g => g.key === 'features')!.rows[0]!
  expect(f.note).toBe('1 Kriterien · Fortschritt noch unbekannt · dazu: I-0002 (in Arbeit), I-0003 (geplant)')
})

test('Modell: kaputte Daten führen zu einer verständlichen Meldung', () => {
  expect(parseObjects('kein json').problem).toBe('Die Übersicht ließ sich nicht lesen.')
  expect(parseObjects('{"format":"anders"}').problem).toBe('Die Daten haben ein unbekanntes Format.')
})

test('Modell: nur relative Pfade ohne .. werden Klickziele', () => {
  for (const bad of ['../geheim.md', 'a/../../b.md', '/etc/passwd', '\\\\server\\x', 'C:/x.md', 'c:x', '~/x.md', 'a b.md', 'a\nb.md', 'a\u202eb.md', '', 42]) {
    expect(safePath(bad)).toBe('')
  }
  expect(safePath('cli/docs/adr/ADR-0001.md')).toBe('cli/docs/adr/ADR-0001.md')
  const o = parseObjects(JSON.stringify({ format: 'leno-objects/0', objects: [{ type: 'adr', id: 'ADR-9', title: 'Böse', path: '../../etc/passwd', line: 1 }] })).objects!
  const row = viewOf(o).groups.find(g => g.key === 'adrs')!.rows[0]!
  expect(row.text).toBe('ADR-9 Böse')
  expect(row.target).toBeUndefined()
})

test('Modell: Texte ohne Steuerzeichen auf einer Zeile, Zeilen nur als ganze Zahl ab 1', () => {
  expect(str('Rot\u001b[31m\nzwei  Zeilen\u202e')).toBe('Rot [31m zwei Zeilen')
  expect([num(3), num(0), num(-1), num(1.5), num('7'), num(Number.NaN)]).toEqual([3, 1, 1, 1, 1, 1])
})

test('Modell: Antwort von leno beurteilen', () => {
  expect(judgeLeno({ kind: 'absent' })).toEqual({ fallback: true })
  expect(judgeLeno({ kind: 'done', exitCode: 2, stdout: '', isTruncated: false })).toEqual({ fallback: true })
  expect(judgeLeno({ kind: 'timeout' })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (keine Antwort in der erwarteten Zeit).' })
  expect(judgeLeno({ kind: 'done', exitCode: 1, stdout: '', isTruncated: false })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (beendet mit Fehler 1).' })
  expect(judgeLeno({ kind: 'done', exitCode: 0, stdout: json(), isTruncated: true })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (Ausgabe zu groß).' })
  expect(judgeLeno({ kind: 'done', exitCode: 0, stdout: '{"format":"x"}', isTruncated: false })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (unbekanntes Format).' })
  expect('objects' in judgeLeno({ kind: 'done', exitCode: 0, stdout: json(), isTruncated: false })).toBe(true)
})

// ── Mod ───────────────────────────────────────────────────────────────────────

test('Daten von leno: Übersicht ohne Vorschau-Hinweis, auf jeder Oberfläche', async ($, on) => {
  const { statuses } = engine(on, { leno: [{ exitCode: 0, stdout: json() }] })
  await open($)
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...PANE, surface })
    expect(await ui.find({ type: 'Text', text: /^Vorschau/ })).toBeUndefined()
    expect(await ui.find({ type: 'Text', text: /Gesamtvorhaben/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /ADR-0001 Eine CLI/ })).toBeDefined()
    expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
    await ui.unmount()
  }
  expect(statuses.at(-1)).toBe('I-0002 · 1/2 Schritte')
})

test('leno meldet sich als Vorschau: auch dann steht der Hinweis da', async ($, on) => {
  engine(on, { leno: [{ exitCode: 0, stdout: json({ isPreview: true }) }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /^Vorschau: / })).toBeDefined()
  await ui.unmount()
})

test('leno fehlt: die Vorschau wird gezeigt und gekennzeichnet', async ($, on) => {
  const { statuses } = engine(on, { leno: ['absent'], preview: json() })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /^Vorschau: / })).toBeDefined()
  await ui.unmount()
  expect(statuses.at(-1)).toBe('Vorschau · I-0002 · 1/2 Schritte')
})

test('leno kennt den Befehl noch nicht (Exit 2): die Vorschau wird gezeigt', async ($, on) => {
  engine(on, { leno: [{ exitCode: 2, stdout: '' }], preview: json() })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /^Vorschau: / })).toBeDefined()
  await ui.unmount()
})

const broken: [string, Leno, RegExp][] = [
  ['Fehler', { exitCode: 1, stdout: '' }, /beendet mit Fehler 1/],
  ['kein JSON', { exitCode: 0, stdout: 'Kaputt' }, /kein gültiges JSON/],
  ['abgeschnitten', { exitCode: 0, stdout: json(), isStdoutTruncated: true }, /Ausgabe zu groß/],
  ['Zeitüberschreitung', 'timeout', /keine Antwort/],
]
for (const [name, leno, why] of broken) {
  test(`leno antwortet unbrauchbar (${name}): sichtbarer Hinweis statt stiller Vorschau`, async ($, on) => {
    engine(on, { leno: [leno], preview: json() })
    await open($)
    const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
    expect(await ui.find({ type: 'Text', text: /^leno hat keine lesbare Übersicht geliefert/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: why })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /^Vorschau/ })).toBeUndefined()
    await ui.unmount()
  })
}

test('Klick auf eine Zeile legt einen Verweis auf Datei und Zeile ins Eingabefeld', async ($, on) => {
  const { fills, box } = engine(on, { leno: [{ exitCode: 0, stdout: json() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'row-task:I-0002/T2' })
  expect(fills).toEqual([' @file:cli/docs/intents/I-0002.md:12 '])
  expect(box.text).toBe('Schau dir an @file:cli/docs/intents/I-0002.md:12 ')
  await ui.unmount()
})

test('Zeile mit unzulässigem Pfad ist nicht klickbar', async ($, on) => {
  const bad = JSON.stringify({ format: 'leno-objects/0', objects: [{ type: 'adr', id: 'ADR-9', title: 'Böse', path: '/etc/passwd', line: 1 }] })
  engine(on, { leno: [{ exitCode: 0, stdout: bad }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /ADR-9 Böse/ })).toBeDefined()
  expect(await ui.find({ type: 'Button', key: 'row-adr:ADR-9' })).toBeUndefined()
  await ui.unmount()
})

test('Weder leno noch Vorschau: ein Hinweis statt einer leeren Fläche', async ($, on) => {
  engine(on, {})
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /noch keine Übersicht/ })).toBeDefined()
  await ui.unmount()
})

test('Neu laden: ein Lauf zur Zeit, das jüngste Ergebnis gewinnt, Wurzel nur einmal ermittelt', async ($, on) => {
  let release: () => void = () => undefined
  const gate = new Promise<void>(r => {
    release = r
  })
  const old = json({ objects: [{ type: 'adr', id: 'ADR-1', title: 'Alt', path: 'a.md', line: 1 }] })
  const fresh = json({ objects: [{ type: 'adr', id: 'ADR-2', title: 'Neu', path: 'b.md', line: 1 }] })
  const { calls } = engine(on, {
    leno: [
      async () => {
        await gate
        return { exitCode: 0, stdout: old }
      },
      { exitCode: 0, stdout: fresh },
    ],
  })
  await $.session.start({ cwd: `${ROOT}/cli`, surface: 'terminal', isInteractive: true })
  const ran = $.command.run(typed)
  release()
  await ran
  expect(calls.leno).toBe(2)
  expect(calls.git).toBe(1)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /ADR-2 Neu/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /ADR-1 Alt/ })).toBeUndefined()
  await ui.unmount()
})
