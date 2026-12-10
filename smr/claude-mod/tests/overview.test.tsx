// Projektübersicht: Kennzahlen, Gruppen, Reiter, Klick in den Chat, Statuszeile, sichere Pfade,
// Antworten von leno und Reihenfolge beim Neu laden.
// Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier steht für die Engine.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { judgeLeno, num, parseObjects, safePath, statusOf, str, viewOf } from '../hooks/model'
import { TABS, stepTab } from '../hooks/tabs'
import { NOT_CLICKABLE, activeKpi, ago, headOf, judgeWorktrees, parseWorktrees, safeDir, worktreeGroups } from '../hooks/worktrees'
// Echte Ausgabe von leno für das Beispiel-Repo der CLI. Kopie von cli/internal/objects/testdata/repo.golden.json,
// weil der Mod nur Code aus seinem Ordner laden darf; TestModCopy in der CLI hält sie gleich.
import { GOLDEN } from './golden'

const ROOT = '/repo'

/** Ausgabe von `leno objects --json` (leno.objects/1), wie sie ein Repo mit drei Typen liefert. */
const DATA = {
  format: 'leno.objects/1',
  types: ['adr', 'feature', 'intent'],
  counts: { adr: 1, feature: 1, intent: 3, findings: 1 },
  objects: [
    { type: 'adr', id: 'ADR-0001', title: 'Eine CLI', path: 'docs/adr/ADR-0001.md', line: 1, status: 'angenommen' },
    {
      type: 'feature', id: 'a', title: 'Objekte darstellen', path: 'docs/features/a.md', line: 1,
      story: 'Als Mensch will ich sehen.', concept: 'CONCEPT.md', sections: [],
      criteria: [{ id: 'AC-01', line: 12, text: 'x', isProposal: false }, { id: 'AC-02', line: 13, text: 'y', isProposal: true }],
      cases: [],
    },
    {
      type: 'intent', id: 'I-0002', title: 'Übersicht', path: 'docs/intents/I-0002.md', line: 1, status: 'in_progress', kind: 'feature', feature: 'a',
      tasks: [
        { id: 'T1', title: 'Vertrag', status: 'done', line: 8 },
        { id: 'T2', title: 'Mod', status: 'in_progress', line: 12 },
        { id: 'T3', title: 'Weg', status: 'cancelled', line: 16 },
      ],
    },
    { type: 'intent', id: 'I-0003', title: 'Später', path: 'docs/intents/I-0003.md', line: 1, status: 'planned', kind: 'feature', feature: 'a', tasks: [] },
    { type: 'intent', id: 'I-0001', title: 'Fertig', path: 'docs/intents/I-0001.md', line: 1, status: 'done', kind: 'docs', feature: null, tasks: [] },
    { type: 'Kaputt!', id: 'x', title: 'x', path: 'x' },
  ],
  relations: [
    { kind: 'implements', from: 'intent:I-0002', to: 'feature:a' },
    { kind: 'implements', from: 'intent:I-0003', to: 'feature:a' },
    { kind: 'covers', from: 'intent:I-0002#T1', to: 'feature:a#AC-01' },
  ],
  findings: [{ path: 'docs/features/a.md', line: 20, kind: 'hint', message: 'Abschnitt „Notizen“ gehört nicht zum Schema der Vorlage.' }],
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

/** Engine-Ersatz: leno antwortet je Aufruf wie angegeben. */
function engine(on: On, opts: { leno?: Leno[]; worktrees?: Leno }) {
  const box = { text: 'Schau dir an' }
  const fills: string[] = []
  const statuses: (string | undefined)[] = []
  const calls = { git: 0, leno: 0, worktrees: 0 }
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
    if (e.argv[1] === 'worktrees') {
      calls.worktrees++
      const w = opts.worktrees ?? 'absent'
      if (w === 'absent') return { deny: 'spawn leno ENOENT' }
      if (w === 'timeout') return { deny: 'leno is still running after the timeout' }
      return res(typeof w === 'function' ? await w() : w)
    }
    const answers = opts.leno ?? ['absent']
    const a = answers[Math.min(calls.leno++, answers.length - 1)]!
    // `{ deny }` lässt den Aufruf ablehnen, wie die Engine es bei fehlendem Programm oder Frist tut.
    if (a === 'absent') return { deny: 'spawn leno ENOENT' }
    if (a === 'timeout') return { deny: 'leno is still running after the timeout' }
    return res(typeof a === 'function' ? await a() : a)
  })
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

test('Modell: Kennzahlen nur für Typen, die leno ausliest; offene Arbeit zählt geplant, in Arbeit, in Prüfung', () => {
  const o = parseObjects(json()).objects!
  const v = viewOf(o)
  // Kein Konzept-Adapter: keine Kennzahl „Vorhaben“ statt 0, keine Gruppe.
  expect(v.kpis.map(k => `${k.value} ${k.label}`)).toEqual(['1 Features', '1 Entscheidungen', '2 offene Arbeit', '1 Prüfmeldungen'])
  expect(v.groups.map(g => g.key)).toEqual(['features', 'adrs', 'work', 'hints'])
  const work = v.groups.find(g => g.key === 'work')!
  expect(work.rows.map(r => r.key)).toEqual(['intent:I-0002', 'task:I-0002/T2', 'intent:I-0003'])
  expect(work.rows[1]?.target).toEqual({ path: 'docs/intents/I-0002.md', line: 12 })
  expect(statusOf(o)).toBe('I-0002 · 1/2 Schritte')
  const withConcept = viewOf(parseObjects(json({ types: ['concept', 'adr', 'feature', 'intent'] })).objects!)
  expect(withConcept.kpis[0]).toEqual({ key: 'concept', label: 'Vorhaben', value: 0 })
})

test('Modell: die echte Ausgabe von leno (Golden-Datei) ergibt Kennzahlen und Gruppen', () => {
  const o = parseObjects(JSON.stringify(GOLDEN)).objects!
  expect(o.items.length).toBe(GOLDEN.objects.length)
  const v = viewOf(o)
  expect(v.kpis.map(k => `${k.value} ${k.label}`)).toEqual(['4 Features', '2 Entscheidungen', '2 offene Arbeit', '12 Prüfmeldungen'])
  expect(v.groups.map(g => g.key)).toEqual(['features', 'adrs', 'work', 'hints'])
  const export_ = v.groups.find(g => g.key === 'features')!.rows.find(r => r.key === 'feature:export')!
  expect(export_.note).toBe('3 Kriterien · dazu: I-0001 (in Arbeit)')
  const work = v.groups.find(g => g.key === 'work')!
  expect(work.rows.map(r => r.key)).toEqual(['intent:I-0001', 'task:I-0001/T2', 'intent:I-0002', 'task:I-0002/T1'])
  // Jede Zeile hat ein Klickziel, jede Prüfmeldung eine Fundstelle.
  for (const g of v.groups) for (const r of g.rows) expect(r.target).toBeDefined()
  expect(statusOf(o)).toBe('I-0001 · 1/2 Schritte')
})

test('Modell: Features nennen ihre offenen Intents aus den Beziehungen', () => {
  const v = viewOf(parseObjects(json()).objects!)
  const f = v.groups.find(g => g.key === 'features')!.rows[0]!
  expect(f.note).toBe('2 Kriterien · dazu: I-0002 (in Arbeit), I-0003 (geplant)')
})

test('Modell: Prüfmeldungen erscheinen mit Fundstelle', () => {
  const v = viewOf(parseObjects(json()).objects!)
  const h = v.groups.find(g => g.key === 'hints')!.rows[0]!
  expect(h.note).toBe('docs/features/a.md:20')
  expect(h.target).toEqual({ path: 'docs/features/a.md', line: 20 })
})

test('Modell: kaputte oder fremde Daten führen zu einer verständlichen Meldung', () => {
  expect(parseObjects('kein json').problem).toBe('Die Übersicht ließ sich nicht lesen.')
  expect(parseObjects('{"format":"anders"}').problem).toBe('Die Daten haben ein unbekanntes Format.')
  expect(parseObjects('{"format":"leno-objects/0"}').problem).toBe('Die Daten haben ein unbekanntes Format.')
  expect(parseObjects('{"format":"leno.objects/2"}').problem).toMatch(/neuere Fassung der Daten \(leno\.objects\/2\)/)
})

test('Modell: nur relative Pfade ohne .. werden Klickziele', () => {
  for (const bad of ['../geheim.md', 'a/../../b.md', '/etc/passwd', '\\\\server\\x', 'C:/x.md', 'c:x', '~/x.md', 'a b.md', 'a\nb.md', 'a\u202eb.md', '', 42]) {
    expect(safePath(bad)).toBe('')
  }
  expect(safePath('docs/adr/ADR-0001.md')).toBe('docs/adr/ADR-0001.md')
  const o = parseObjects(json({ objects: [{ type: 'adr', id: 'ADR-9', title: 'Böse', path: '../../etc/passwd', line: 1 }] })).objects!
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

test('Daten von leno: Reiter Start zeigt die Übersicht, auf jeder Oberfläche', async ($, on) => {
  const { statuses } = engine(on, { leno: [{ exitCode: 0, stdout: json() }] })
  await open($)
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...PANE, surface })
    expect(await ui.find({ key: 'tab-start' })).toBeDefined()
    expect(await ui.find({ key: 'tab-worktrees' })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /Objekte darstellen/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /ADR-0001 Eine CLI/ })).toBeDefined()
    expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /Vorhaben/ })).toBeUndefined()
    await ui.unmount()
  }
  expect(statuses.at(-1)).toBe('I-0002 · 1/2 Schritte')
})

test('Reiter: 1 bis 5 wählen, Platzhalter „folgt“', async ($, on) => {
  engine(on, { leno: [{ exitCode: 0, stdout: json() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-architecture' })
  expect(await ui.find({ type: 'Text', text: /^Die Architektur in zwei Ebenen folgt \(I-0007\)\.$/ })).toBeDefined()
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeUndefined()
  await ui.press({ key: 'tab-work' })
  expect(await ui.find({ type: 'Text', text: /Arbeit und Fortschritt folgt \(I-0006\)/ })).toBeDefined()
  await ui.press({ key: 'tab-files' })
  expect(await ui.find({ type: 'Text', text: /geänderten Dateien folgt \(I-0008\)/ })).toBeDefined()
  await ui.press({ key: 'tab-worktrees' })
  // Ohne `leno worktrees` sagt der Reiter, wie leno eingerichtet wird.
  expect(await ui.find({ type: 'Text', text: /leno worktrees/ })).toBeDefined()
  await ui.press({ key: 'tab-start' })
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
  await ui.unmount()
})

test('Reiter: ← und → blättern ringsum', () => {
  expect(TABS.map(t => t.label)).toEqual(['Start', 'Architektur', 'Arbeit', 'Dateien', 'Worktrees'])
  expect(stepTab(0, 'right')).toBe(1)
  expect(stepTab(4, 'right')).toBe(0)
  expect(stepTab(0, 'left')).toBe(4)
  expect(stepTab(2, 'left')).toBe(1)
})

test('leno fehlt oder ist zu alt: Hinweis zum Einrichten statt Daten', async ($, on) => {
  const { statuses } = engine(on, { leno: ['absent'] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /leno fehlt hier oder ist zu alt/ })).toBeDefined()
  expect(await ui.find({ key: 'reload' })).toBeDefined()
  await ui.unmount()
  expect(statuses.at(-1)).toBeUndefined()
})

test('leno kennt den Befehl noch nicht (Exit 2): derselbe Hinweis', async ($, on) => {
  engine(on, { leno: [{ exitCode: 2, stdout: '' }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /go install \.\/cmd\/leno/ })).toBeDefined()
  await ui.unmount()
})

const broken: [string, Leno, RegExp][] = [
  ['Fehler', { exitCode: 1, stdout: '' }, /beendet mit Fehler 1/],
  ['kein JSON', { exitCode: 0, stdout: 'Kaputt' }, /kein gültiges JSON/],
  ['abgeschnitten', { exitCode: 0, stdout: json(), isStdoutTruncated: true }, /Ausgabe zu groß/],
  ['Zeitüberschreitung', 'timeout', /keine Antwort/],
  ['neuere Vertragsversion', { exitCode: 0, stdout: json({ format: 'leno.objects/2' }) }, /neuere Fassung/],
]
for (const [name, leno, why] of broken) {
  test(`leno antwortet unbrauchbar (${name}): sichtbarer Hinweis statt falscher Daten`, async ($, on) => {
    engine(on, { leno: [leno] })
    await open($)
    const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
    expect(await ui.find({ type: 'Text', text: why })).toBeDefined()
    expect(await ui.find({ key: 'tab-start' })).toBeUndefined()
    await ui.unmount()
  })
}

test('Klick auf eine Zeile legt einen Verweis auf Datei und Zeile ins Eingabefeld', async ($, on) => {
  const { fills, box } = engine(on, { leno: [{ exitCode: 0, stdout: json() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'row-task:I-0002/T2' })
  expect(fills).toEqual([' @file:docs/intents/I-0002.md:12 '])
  expect(box.text).toBe('Schau dir an @file:docs/intents/I-0002.md:12 ')
  await ui.unmount()
})

test('Zeile mit unzulässigem Pfad ist nicht klickbar', async ($, on) => {
  const bad = json({ objects: [{ type: 'adr', id: 'ADR-9', title: 'Böse', path: '/etc/passwd', line: 1 }] })
  engine(on, { leno: [{ exitCode: 0, stdout: bad }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /ADR-9 Böse/ })).toBeDefined()
  expect(await ui.find({ type: 'Button', key: 'row-adr:ADR-9' })).toBeUndefined()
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

// ── Worktrees ─────────────────────────────────────────────────────────────────

const NOW = Date.parse('2026-01-03T10:00:00Z')

/** Ausgabe von `leno worktrees --json` (leno.worktrees/1) mit je einem Worktree je Zustand. */
const TREES = {
  format: 'leno.worktrees/1',
  base: 'main',
  baseFound: true,
  activeHours: 24,
  counts: { active: 2, dormant: 1, done: 1 },
  worktrees: [
    {
      path: '/work/repo', name: 'repo', isMain: true, isMissing: false, branch: 'main', head: 'a1', ahead: 0, behind: 0, changedFiles: 0,
      lastCommit: { hash: 'a1', subject: 'Start', time: '2026-01-03T07:00:00Z' }, intent: null, intentStatus: null, isMerged: false,
      state: 'active', reason: 'Commit in den letzten 24 Stunden',
    },
    {
      path: '/work/repo-I-0009', name: 'repo-I-0009', isMain: false, isMissing: false, branch: 'feature/I-0009-worktrees-view', head: 'b2',
      ahead: 3, behind: 1, changedFiles: 2, lastCommit: { hash: 'b2', subject: 'Reiter', time: '2026-01-03T09:30:00Z' },
      intent: 'I-0009', intentStatus: 'in_progress', isMerged: false, state: 'active', reason: 'offene Änderungen',
    },
    {
      path: '/work/repo-alt', name: 'repo-alt', isMain: false, isMissing: true, branch: null, head: 'c3', ahead: null, behind: null,
      changedFiles: null, lastCommit: { hash: 'c3', subject: 'Alt', time: '2025-12-20T10:00:00Z' }, intent: null, intentStatus: null,
      isMerged: false, state: 'dormant', reason: 'keine offenen Änderungen und kein Commit in den letzten 24 Stunden',
    },
    {
      path: '/work/repo I-0002', name: 'repo I-0002', isMain: false, isMissing: false, branch: 'feature/I-0002-x', head: 'd4', ahead: 0, behind: 5,
      changedFiles: 1, lastCommit: null, intent: 'I-0002', intentStatus: 'done', isMerged: false, state: 'done',
      reason: 'Intent I-0002 ist erledigt, aber 1 offene Datei',
    },
    { path: '/x', name: 'kaputt', state: 'unbekannt' },
  ],
  findings: [],
}
const trees = (patch: object = {}) => JSON.stringify({ ...TREES, ...patch })

test('Worktrees-Modell: Kopfzeile, Gruppen nach Zustand, Kennzahl der aktiven', () => {
  const l = parseWorktrees(trees()).list!
  expect(l.worktrees.map(w => w.name)).toEqual(['repo', 'repo-I-0009', 'repo-alt', 'repo I-0002'])
  expect(headOf(l)).toBe('Basis main · 2 aktiv, 1 ruhend, 1 erledigt')
  expect(activeKpi(l)).toEqual({ key: 'worktrees', label: 'aktive Worktrees', value: 2 })
  const g = worktreeGroups(l, NOW)
  expect(g.map(x => x.title)).toEqual(['Aktiv', 'Ruhend', 'Erledigt'])
  expect(g[0]!.rows.map(r => r.text)).toEqual(['main (Haupt-Worktree)', 'feature/I-0009-worktrees-view'])
  expect(g[0]!.rows[1]!.note).toBe('3 vor, 1 zurück · 2 offene Dateien · vor 30 Minuten: Reiter · offene Änderungen')
  // Losgelöster HEAD und fehlender Ordner.
  expect(g[1]!.rows[0]!.text).toBe('kein Branch (repo-alt)')
  expect(g[1]!.rows[0]!.tone).toBe('warning')
  expect(g[1]!.rows[0]!.note).toMatch(/^Ordner fehlt · Abstand unbekannt · vor 14 Tagen: Alt/)
  // Erledigt mit Hinweis auf offene Dateien; Ordner mit Leerzeichen ist kein Klickziel.
  expect(g[2]!.rows[0]!.note).toMatch(/erledigt, aber 1 offene Datei · /)
  expect(g[2]!.rows[0]!.note.endsWith(NOT_CLICKABLE)).toBe(true)
  expect(g[0]!.rows[1]!.note).not.toContain(NOT_CLICKABLE)
  expect(g[2]!.rows[0]!.dir).toBeUndefined()
  expect(g[0]!.rows[1]!.dir).toBe('/work/repo-I-0009')
})

test('Worktrees-Modell: fehlende Basis, nur absolute Ordner als Klickziel, Zeitangaben', () => {
  const l = parseWorktrees(trees({ baseFound: false, findings: [{ kind: 'hint', message: 'Basis-Branch „develop“ (base_branch in leno.yaml) gibt es nicht.' }] })).list!
  expect(l.baseFound).toBe(false)
  expect(l.findings).toEqual(['Basis-Branch „develop“ (base_branch in leno.yaml) gibt es nicht.'])
  for (const bad of ['relativ/pfad', '/a/../b', '/a b', '/a\nb', '~/x', '', 3]) expect(safeDir(bad)).toBe('')
  expect(safeDir('/home/x/repo-I-0009')).toBe('/home/x/repo-I-0009')
  expect(safeDir('C:/x')).toBe('C:/x')
  expect(ago('2026-01-03T09:59:50Z', NOW)).toBe('gerade eben')
  expect(ago('2026-01-03T09:00:00Z', NOW)).toBe('vor 1 Stunde')
  expect(ago('kaputt', NOW)).toBe('')
})

test('Worktrees-Modell: losgelöste Worktrees mit verworfenem Ordner bleiben unterscheidbar, Schlüssel eindeutig', () => {
  const same = { name: 'repo', isMain: false, isMissing: false, branch: null, head: 'e5', ahead: 0, behind: 0, changedFiles: 0, lastCommit: null, state: 'dormant', reason: '' }
  const l = parseWorktrees(trees({ worktrees: [{ ...same, path: '/a b/repo' }, { ...same, path: '/c d/repo' }] })).list!
  const rows = worktreeGroups(l, NOW)[0]!.rows
  expect(rows.map(r => r.text)).toEqual(['kein Branch (repo)', 'kein Branch (repo)'])
  expect(new Set(rows.map(r => r.key)).size).toBe(2)
})

test('Worktrees-Modell: Antwort von leno beurteilen', () => {
  expect(judgeWorktrees({ kind: 'absent' }).problem).toMatch(/leno worktrees/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 2, stdout: '', isTruncated: false }).problem).toMatch(/zu alt/)
  expect(judgeWorktrees({ kind: 'timeout' }).problem).toMatch(/keine Antwort/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 1, stdout: '', isTruncated: false }).problem).toMatch(/Fehler 1/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: 'x', isTruncated: false }).problem).toMatch(/kein gültiges JSON/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: trees({ format: 'leno.worktrees/2' }), isTruncated: false }).problem).toMatch(/neuere Fassung/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: trees(), isTruncated: true }).problem).toMatch(/zu groß/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: trees(), isTruncated: false }).list?.worktrees.length).toBe(4)
})

test('Reiter Worktrees: Gruppen, Klick legt Verweis auf den Worktree ins Eingabefeld, Kennzahl auf Start', async ($, on) => {
  const { fills, calls } = engine(on, { leno: [{ exitCode: 0, stdout: json() }], worktrees: { exitCode: 0, stdout: trees() } })
  await open($)
  expect(calls.worktrees > 0).toBe(true)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /aktive Worktrees/ })).toBeDefined()
  await ui.press({ key: 'tab-worktrees' })
  expect(await ui.find({ type: 'Text', text: /Basis main · 2 aktiv, 1 ruhend, 1 erledigt/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /feature\/I-0009-worktrees-view/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Erledigt$/ })).toBeDefined()
  await ui.press({ key: 'row-worktree:/work/repo-I-0009' })
  expect(fills).toEqual([' @worktree:/work/repo-I-0009 '])
  // Ordner mit Leerzeichen: sichtbar, aber nicht klickbar.
  expect(await ui.find({ type: 'Text', text: /feature\/I-0002-x/ })).toBeDefined()
  expect(await ui.find({ type: 'Button', key: 'row-worktree:repo I-0002' })).toBeUndefined()
  await ui.unmount()
})

test('Reiter Worktrees: leno ohne „worktrees“ – Hinweis im Reiter, Start ohne Kennzahl', async ($, on) => {
  engine(on, { leno: [{ exitCode: 0, stdout: json() }], worktrees: { exitCode: 2, stdout: '' } })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /aktive Worktrees/ })).toBeUndefined()
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
  await ui.press({ key: 'tab-worktrees' })
  expect(await ui.find({ type: 'Text', text: /„leno worktrees“\. leno fehlt hier oder ist zu alt/ })).toBeDefined()
  await ui.unmount()
})

test('Objekte erscheinen, ohne auf langsame Worktrees zu warten; die Worktrees kommen nach', async ($, on) => {
  let release: () => void = () => undefined
  const gate = new Promise<void>(r => {
    release = r
  })
  engine(on, {
    leno: [{ exitCode: 0, stdout: json() }],
    worktrees: async () => {
      await gate
      return { exitCode: 0, stdout: trees() }
    },
  })
  await $.session.start({ cwd: `${ROOT}/cli`, surface: 'terminal', isInteractive: true })
  await new Promise(r => setTimeout(r, 20))
  let ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /aktive Worktrees/ })).toBeUndefined()
  await ui.press({ key: 'tab-worktrees' })
  expect(await ui.find({ type: 'Text', text: /werden noch gelesen/ })).toBeDefined()
  await ui.unmount()
  release()
  await $.command.run(typed)
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /Basis main · 2 aktiv/ })).toBeDefined()
  await ui.press({ key: 'tab-start' })
  expect(await ui.find({ type: 'Text', text: /aktive Worktrees/ })).toBeDefined()
  await ui.unmount()
})

test('Scheitert nur „leno objects“, bleibt der Reiter Worktrees erreichbar', async ($, on) => {
  const { fills } = engine(on, { leno: [{ exitCode: 1, stdout: '' }], worktrees: { exitCode: 0, stdout: trees() } })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /beendet mit Fehler 1/ })).toBeDefined()
  await ui.press({ key: 'tab-worktrees' })
  expect(await ui.find({ type: 'Text', text: /Basis main · 2 aktiv, 1 ruhend, 1 erledigt/ })).toBeDefined()
  await ui.press({ key: 'row-worktree:/work/repo-I-0009' })
  expect(fills).toEqual([' @worktree:/work/repo-I-0009 '])
  await ui.unmount()
})
