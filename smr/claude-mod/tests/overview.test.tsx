// Projektübersicht: Startseite (Kennzahlen, Vorhaben), Gruppen, Reiter, Klick in den Chat,
// Statuszeile, sichere Pfade, Antworten von leno und Reihenfolge beim Neu laden.
// Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier steht für die Engine.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { ARCH_NONE, ARCH_NO_PARTS, ARCH_UNKNOWN, LENO_ABSENT, LENO_OLD, NO_CONCEPT, archBack, archLevel, archOpen, cardOf, isExpanded, judgeLeno, judgeOverview, kpiText, num, parseObjects, parseOverview, safePath, statusOf, str, viewOf } from '../hooks/model'
import { TABS, stepTab } from '../hooks/tabs'
import { NOT_CLICKABLE, activeKpi, ago, headOf, judgeWorktrees, parseWorktrees, safeDir, worktreeGroups } from '../hooks/worktrees'
// Echte Ausgabe von leno für das Beispiel-Repo der CLI. Kopie von cli/internal/objects/testdata/repo.golden.json,
// weil der Mod nur Code aus seinem Ordner laden darf; TestModCopy in der CLI hält sie gleich.
import { GOLDEN } from './golden'
// Echte Ausgabe von `leno overview --json` für dasselbe Beispiel-Repo (TestGolden in cli/internal/overview).
import { OVERVIEW } from './overview.golden'
// Ausgabe von leno für ein Beispiel-Repo wie dieses (Clients, CLI, smr als Rahmen); Kopie von arch.golden.json.
import { ARCH_GOLDEN } from './golden-arch'
// Ausgabe von leno für das Beispiel-Repo mit Grenzfällen (cli/internal/objects/testdata/components).
import { COMPONENTS_GOLDEN } from './golden-components'
// Echte Ausgabe von `leno overview --json` für dieses Repo (TestModSelf in cli/internal/overview).
import { SELF } from './self.golden'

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

/** Zwei Konzepte, wie `leno overview` sie liefert: das oberste vollständig, das zweite ohne Ziel und Vision. */
const CONCEPTS = [
  {
    type: 'concept', id: '.', title: 'Gesamtvorhaben', path: 'CONCEPT.md', line: 1, folder: '.', depth: 0, kind: null, uses: [],
    idea: { text: 'Verständnis fehlt. → Ein Projekt erklärt sich selbst.', problem: 'Verständnis fehlt.', goal: 'Ein Projekt erklärt sich selbst.', line: 19 },
    sections: [
      { name: 'Vision', line: 3, text: 'Alle verstehen das Projekt.' },
      { name: 'Mission', line: 7, text: 'Wir machen es zugänglich.' },
      { name: 'Ziel', line: 19, text: 'Ein Projekt erklärt sich selbst.' },
      { name: 'Strategie', line: 38, text: '- Ableiten vor Erfassen.\n- Am Objekt statt daneben.' },
    ],
  },
  {
    type: 'concept', id: 'cli', title: 'CLI', path: 'cli/CONCEPT.md', line: 1, folder: 'cli', depth: 1, kind: null, uses: [],
    idea: { text: 'Einrichten ist mühsam.', problem: 'Einrichten ist mühsam.', goal: '', line: 11 },
    sections: [{ name: 'Problem', line: 11, text: '- Einrichten ist mühsam.' }, { name: 'Mission', line: 7, text: 'Ein Werkzeug.' }],
  },
]

const KPIS = [
  { key: 'concepts', label: 'Vorhaben', value: 2 },
  { key: 'features', label: 'Features', value: 1 },
  { key: 'findings', label: 'Prüfmeldungen', value: 1 },
]

/** Ausgabe von `leno overview --json` (leno.overview/1) mit den Objekten aus DATA. */
const overview = (patch: object = {}, objects: object = {}) =>
  JSON.stringify({ format: 'leno.overview/1', kpis: KPIS, concepts: CONCEPTS, objects: { ...DATA, ...objects }, ...patch })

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
    // Den Reiter „Dateien“ prüft files.test.tsx; hier liefert leno files nur eine leere Liste.
    if (e.argv[1] === 'files') return res({ exitCode: 0, stdout: '{"format":"leno.files/1","isRepo":true,"count":0,"files":[]}' })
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
  expect(v.kpis.map(k => `${k.value} ${k.label}`)).toEqual(['4 Vorhaben', '4 Features', '3 Entscheidungen', '2 offene Arbeit', '48 Prüfmeldungen'])
  expect(v.groups.map(g => g.key)).toEqual(['concepts', 'features', 'adrs', 'work', 'hints'])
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
  expect(parseObjects('{"format":"leno.objects/3"}').problem).toMatch(/neuere Fassung der Daten \(leno\.objects\/3\)/)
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
  expect(judgeLeno({ kind: 'absent' })).toEqual({ fallback: true, why: 'absent' })
  expect(judgeLeno({ kind: 'done', exitCode: 2, stdout: '', isTruncated: false })).toEqual({ fallback: true, why: 'old' })
  expect(judgeLeno({ kind: 'timeout' })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (keine Antwort in der erwarteten Zeit).' })
  expect(judgeLeno({ kind: 'done', exitCode: 1, stdout: '', isTruncated: false })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (beendet mit Fehler 1).' })
  expect(judgeLeno({ kind: 'done', exitCode: 0, stdout: json(), isTruncated: true })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (Ausgabe zu groß).' })
  expect(judgeLeno({ kind: 'done', exitCode: 0, stdout: '{"format":"x"}', isTruncated: false })).toEqual({ problem: 'leno hat keine lesbare Übersicht geliefert (unbekanntes Format).' })
  expect('objects' in judgeLeno({ kind: 'done', exitCode: 0, stdout: json(), isTruncated: false })).toBe(true)
})

// ── Mod ───────────────────────────────────────────────────────────────────────

test('Daten von leno: Reiter Start zeigt die Übersicht, auf jeder Oberfläche', async ($, on) => {
  const { statuses } = engine(on, { leno: [{ exitCode: 0, stdout: overview() }] })
  await open($)
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...PANE, surface })
    expect(await ui.find({ key: 'tab-start' })).toBeDefined()
    expect(await ui.find({ key: 'tab-worktrees' })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /Objekte darstellen/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /ADR-0001 Eine CLI/ })).toBeDefined()
    expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
    expect(await ui.find({ key: 'concept-concept:.' })).toBeDefined()
    await ui.unmount()
  }
  expect(statuses.at(-1)).toBe('I-0002 · 1/2 Schritte')
})

test('Reiter: 1 bis 8 wählen, Platzhalter „folgt“, Dateien ohne Änderungen', async ($, on) => {
  engine(on, { leno: [{ exitCode: 0, stdout: overview() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-architecture' })
  // DATA kennt keine Komponenten (leno ohne Adapter): Hinweis statt leerer Fläche.
  expect(await ui.find({ type: 'Text', text: /leno liefert noch keine Komponenten/ })).toBeDefined()
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeUndefined()
  await ui.press({ key: 'tab-work' })
  expect(await ui.find({ type: 'Text', text: /^Konzept → Feature/ })).toBeDefined()
  await ui.press({ key: 'tab-files' })
  expect(await ui.find({ type: 'Text', text: /keine Änderungen/ })).toBeDefined()
  await ui.press({ key: 'tab-worktrees' })
  // Ohne leno sagt der Reiter, wie leno eingerichtet wird.
  expect(await ui.find({ type: 'Text', text: /leno ist nicht installiert/ })).toBeDefined()
  await ui.press({ key: 'tab-start' })
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
  await ui.unmount()
})

test('Reiter: ← und → blättern ringsum', () => {
  expect(TABS.map(t => t.label)).toEqual(['Start', 'Architektur', 'Arbeit', 'Changelog', 'Dateien', 'Worktrees', 'Abläufe', 'Eingang'])
  expect(stepTab(0, 'right')).toBe(1)
  expect(stepTab(7, 'right')).toBe(0)
  expect(stepTab(0, 'left')).toBe(7)
  expect(stepTab(2, 'left')).toBe(1)
})

test('leno fehlt: „nicht installiert“, nie zugleich „zu alt“ (nested-overview AC-07)', async ($, on) => {
  const { statuses } = engine(on, { leno: ['absent'] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: LENO_ABSENT })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /zu alt/ })).toBeUndefined()
  expect(await ui.find({ key: 'reload' })).toBeDefined()
  await ui.unmount()
  expect(statuses.at(-1)).toBeUndefined()
})

test('leno kennt den Befehl noch nicht (Exit 2): „zu alt“, nie zugleich „nicht installiert“ (AC-07)', async ($, on) => {
  engine(on, { leno: [{ exitCode: 2, stdout: '' }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: LENO_OLD })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /nicht installiert/ })).toBeUndefined()
  expect(LENO_OLD).toMatch(/leno overview/)
  expect(LENO_OLD).toMatch(/go install \.\/cmd\/leno/)
  await ui.unmount()
})

const broken: [string, Leno, RegExp][] = [
  ['Fehler', { exitCode: 1, stdout: '' }, /beendet mit Fehler 1/],
  ['kein JSON', { exitCode: 0, stdout: 'Kaputt' }, /kein gültiges JSON/],
  ['abgeschnitten', { exitCode: 0, stdout: overview(), isStdoutTruncated: true }, /Ausgabe zu groß/],
  ['Zeitüberschreitung', 'timeout', /keine Antwort/],
  ['neuere Vertragsversion', { exitCode: 0, stdout: overview({ format: 'leno.overview/2' }) }, /neuere Fassung/],
  ['neuere Objektfassung', { exitCode: 0, stdout: overview({}, { format: 'leno.objects/3' }) }, /neuere Fassung/],
  ['nur Objekte (alte Antwort)', { exitCode: 0, stdout: json() }, /unbekanntes Format/],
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
  const { fills, box } = engine(on, { leno: [{ exitCode: 0, stdout: overview() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'row-task:I-0002/T2' })
  expect(fills).toEqual([' @file:docs/intents/I-0002.md:12 '])
  expect(box.text).toBe('Schau dir an @file:docs/intents/I-0002.md:12 ')
  await ui.unmount()
})

test('Zeile mit unzulässigem Pfad ist nicht klickbar', async ($, on) => {
  const bad = overview({}, { objects: [{ type: 'adr', id: 'ADR-9', title: 'Böse', path: '/etc/passwd', line: 1 }] })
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
  const old = overview({}, { objects: [{ type: 'adr', id: 'ADR-1', title: 'Alt', path: 'a.md', line: 1 }] })
  const fresh = overview({}, { objects: [{ type: 'adr', id: 'ADR-2', title: 'Neu', path: 'b.md', line: 1 }] })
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

// ── Startseite (Feature overview-start) ───────────────────────────────────────

test('Startseite: Kennzahlen und Konzepte kommen aus der echten Ausgabe von leno overview', () => {
  const r = parseOverview(JSON.stringify(OVERVIEW))
  expect(r.start!.kpis.map(k => `${k.value} ${k.label}`)).toEqual([
    '4 Vorhaben', '4 Features', '2 erledigte Akzeptanzkriterien', '6 Akzeptanzkriterien', '1 offene Entscheidungen', '1 Intents in Arbeit', '2 offene Tasks', '48 Prüfmeldungen', '1 neue Einträge im Eingang',
  ])
  // Nach Ordnertiefe, bei gleicher Tiefe alphabetisch nach Ordner (AC-02); Titelregel aus leno (AC-08).
  expect(r.start!.concepts.map(c => `${c.title} (${c.place})`)).toEqual([
    'Beispiel (CONCEPT.md)', 'app (app/CONCEPT.md)', 'Notizen (notes/vision.md)', 'Web-Oberfläche (app/web/CONCEPT.md)',
  ])
  expect(r.objects!.items.length).toBe(GOLDEN.objects.length)
})

test('Startseite: jedes Konzept zeigt Idee, Vision, Mission, Strategie; Fehlendes als Hinweis (AC-03, AC-06)', () => {
  const [top, cli] = parseOverview(overview()).start!.concepts
  expect(top!.parts.map(p => `${p.label}: ${p.lines.join(' / ')}${p.hint ? ` [${p.hint}]` : ''}`)).toEqual([
    'Idee: Verständnis fehlt. → Ein Projekt erklärt sich selbst.',
    'Vision: Alle verstehen das Projekt.',
    'Mission: Wir machen es zugänglich.',
    'Strategie: - Ableiten vor Erfassen. / - Am Objekt statt daneben.',
  ])
  expect(top!.parts[0]!.target).toEqual({ path: 'CONCEPT.md', line: 19 })
  expect(top!.parts[3]!.target).toEqual({ path: 'CONCEPT.md', line: 38 })
  expect(cli!.parts.map(p => p.hint ?? '')).toEqual(['Ziel fehlt noch', 'Abschnitt fehlt noch', '', 'Abschnitt fehlt noch'])
  // Ein fehlender Abschnitt zeigt auf den Kopf des Konzepts.
  expect(cli!.parts[1]!.target).toEqual({ path: 'cli/CONCEPT.md', line: 1 })
})

test('Startseite: Idee ohne Problem und Ziel nennt beides als fehlend; unzulässiger Pfad ohne Klickziel', () => {
  const item = parseObjects(json({ objects: [{ type: 'concept', id: 'x', title: 'X', path: '../x.md', line: 1, sections: [] }] })).objects!.items[0]!
  const c = cardOf(item)
  expect(c.parts[0]!.hint).toBe('Problem und Ziel fehlen noch')
  expect(c.parts.every(p => p.target === undefined)).toBe(true)
  expect(c.target).toBeUndefined()
})

test('Startseite: Kennzahl mit Wert 1 in der Einzahl', () => {
  const r = parseOverview(JSON.stringify(OVERVIEW))
  expect(r.start!.kpis.map(kpiText)).toEqual([
    '4 Vorhaben', '4 Features', '2 erledigte Akzeptanzkriterien', '6 Akzeptanzkriterien', '1 offene Entscheidung', '1 Intent in Arbeit', '2 offene Tasks', '48 Prüfmeldungen', 'Eingang: 1 neu',
  ])
  expect(kpiText({ key: 'decisions', label: 'offene Entscheidungen', value: 1 })).toBe('1 offene Entscheidungen')
})

test('Startseite: nicht lesbares Konzept erscheint als Eintrag mit Meldung', () => {
  const item = parseObjects(json({ objects: [{ type: 'concept', id: 'a', title: 'a', path: 'a/CONCEPT.md', line: 1, message: 'Datei nicht lesbar.', sections: [] }] })).objects!.items[0]!
  const c = cardOf(item)
  expect(c.title).toBe('a')
  expect(c.parts.map(p => `${p.label}: ${p.hint}`)).toEqual(['Nicht lesbar: Datei nicht lesbar.'])
  expect(c.parts[0]!.target).toEqual({ path: 'a/CONCEPT.md', line: 1 })
})

test('Startseite: gekürztes Problem hat ein eigenes Klickziel zum vollen Text', () => {
  const idea = { text: 'Lang… → Ziel.', problem: 'Lang…', goal: 'Ziel.', line: 9 }
  const sections = [{ name: 'Problem', line: 5, text: 'Lang und mehr.' }, { name: 'Ziel', line: 9, text: 'Ziel.' }]
  const item = parseObjects(json({ objects: [{ type: 'concept', id: '.', title: 'X', path: 'CONCEPT.md', line: 1, idea, sections }] })).objects!.items[0]!
  const c = cardOf(item)
  expect(c.parts[0]!.target).toEqual({ path: 'CONCEPT.md', line: 9 })
  expect(c.parts[0]!.links).toEqual([{ key: 'problem', label: 'Problem ganz lesen', target: { path: 'CONCEPT.md', line: 5 } }])
  const short = parseObjects(json({ objects: [{ type: 'concept', id: '.', title: 'X', path: 'CONCEPT.md', line: 1, idea: { ...idea, problem: 'Kurz.' }, sections }] })).objects!.items[0]!
  expect(cardOf(short).parts[0]!.links).toBeUndefined()
})

test('Startseite: nur das oberste Konzept ist anfangs aufgeklappt (AC-04)', () => {
  expect([isExpanded({}, 'a', 0), isExpanded({}, 'b', 1)]).toEqual([true, false])
  expect([isExpanded({ a: false }, 'a', 0), isExpanded({ b: true }, 'b', 1)]).toEqual([false, true])
})

test('Startseite: Kennzahlen ohne gültigen Wert entfallen, statt 0 zu zeigen', () => {
  const r = parseOverview(overview({ kpis: [{ key: 'files', label: 'geänderte Dateien', value: null }, { key: 'Böse Taste', value: 1 }, ...KPIS] }))
  expect(r.start!.kpis.map(k => k.key)).toEqual(['concepts', 'features', 'findings'])
  expect(judgeOverview({ kind: 'done', exitCode: 0, stdout: overview(), isTruncated: false })).toHaveProperty('start')
  expect(judgeOverview({ kind: 'done', exitCode: 2, stdout: '', isTruncated: false })).toEqual({ fallback: true, why: 'old' })
})

test('Startseite im Bereich: Kennzahlen oben, oberstes Konzept auf, zweites zu; Klick klappt um', async ($, on) => {
  engine(on, { leno: [{ exitCode: 0, stdout: overview() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /Prüfmeldungen/ })).toBeDefined()
  expect(await ui.find({ key: 'part-concept:.-idea' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Verständnis fehlt\. → Ein Projekt erklärt sich selbst\./ })).toBeDefined()
  expect(await ui.find({ key: 'part-concept:cli-idea' })).toBeUndefined()
  await ui.press({ key: 'concept-concept:cli' })
  expect(await ui.find({ key: 'part-concept:cli-idea' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Ziel fehlt noch/ })).toBeDefined()
  await ui.press({ key: 'concept-concept:.' })
  expect(await ui.find({ key: 'part-concept:.-idea' })).toBeUndefined()
  await ui.unmount()
})

test('Startseite im Bereich: Klick auf einen Abschnitt legt einen Verweis ins Eingabefeld (AC-07)', async ($, on) => {
  const { fills } = engine(on, { leno: [{ exitCode: 0, stdout: overview() }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'part-concept:.-strategie' })
  expect(fills).toEqual([' @file:CONCEPT.md:38 '])
  await ui.unmount()
})

test('Startseite im Bereich: ohne Konzept ein Hinweis, wie man eines anlegt', async ($, on) => {
  engine(on, { leno: [{ exitCode: 0, stdout: overview({ concepts: [], kpis: [{ key: 'concepts', label: 'Vorhaben', value: 0 }] }) }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: new RegExp(NO_CONCEPT.slice(0, 20)) })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /0/ })).toBeDefined()
  await ui.unmount()
})

// ── Reiter Architektur (Feature architecture-view) ───────────────────────────

const comp = (id: string, title: string, kind: string, children: object[] = [], parent: string | null = null) => ({
  type: 'component', id, title, path: `${id}/CONCEPT.md`, line: 1, kind, kindFrom: 'concept', dir: id,
  concept: `${id}/CONCEPT.md`, manifest: kind === 'other' ? null : `${id}/package.json`, parent, children,
})
const cmd = (name: string) => ({ name, part: 'command', path: `cli/cmd/leno/cmd_${name}.go`, component: null })

/** Clients (Mod mit einem Teil, VS-Code-Ansicht ohne Teile), CLI mit Befehlen, Kreis CLI → Mod. */
const ARCH = {
  ...DATA,
  types: ['adr', 'component', 'feature', 'intent'],
  objects: [
    comp('cli', 'leno', 'cli', [cmd('objects'), cmd('validate')]),
    comp('smr/claude-mod', 'Mod', 'client', [{ name: 'Teil', part: 'component', path: 'smr/claude-mod/part/CONCEPT.md', component: 'smr/claude-mod/part' }]),
    comp('smr/claude-mod/part', 'Teil', 'other', [cmd('x')], 'smr/claude-mod'),
    comp('smr/vscode', 'VS-Code-Ansicht', 'client'),
  ],
  relations: [
    { kind: 'uses', from: 'component:cli', to: 'component:smr/claude-mod' },
    { kind: 'uses', from: 'component:smr/claude-mod', to: 'component:cli' },
    { kind: 'uses', from: 'component:smr/vscode', to: 'component:cli' },
  ],
  findings: [],
}
const archOf = (data: object) => viewOf(parseObjects(JSON.stringify(data)).objects!).architecture

test('Architektur: in diesem Repo „Clients (…) → CLI (Befehle)“ (AC-08, Beispiel-Repo wie dieses)', () => {
  const a = archOf(ARCH_GOLDEN)!
  const level = archLevel(a, [])
  // smr ist nur Rahmen um Mod und VS-Code-Ansicht und bildet keine eigene Gruppe.
  expect(level.upper.map(u => u.text)).toEqual(['Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)'])
  expect(level.lower.map(s => s.title)).toEqual(['Clients', 'CLI · CLI'])
  expect(level.lower[1]!.entries.map(e => `${e.text}: ${e.note}`)).toEqual(['objects: Befehl', 'validate: Befehl'])
  expect(level.lower[1]!.entries[0]!.target).toEqual({ path: 'cli/cmd/leno/cmd_objects.go', line: 1 })
  expect(level.lower[0]!.entries.map(e => `${e.text}: ${e.note}`)).toEqual(['Mod: keine Teile', 'VS-Code-Ansicht: keine Teile'])
})

test('Architektur: dieses Repo zeigt oben „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“ (AC-08)', () => {
  const a = viewOf(parseOverview(JSON.stringify(SELF)).objects!).architecture!
  const level = archLevel(a, [])
  // Weitere Gruppen (z. B. „Plugins (leno-guide)“) dürfen dazukommen; AC-08 verlangt nur diese Zeile.
  expect(level.upper.map(u => u.text)).toContain('Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)')
  expect(level.lower[0]!.entries.map(e => e.text)).toEqual(['Mod', 'VS-Code-Ansicht'])
})

test('Architektur: immer genau zwei Ebenen, nach Art gruppiert, Kreis ohne Absturz (AC-01, AC-04)', () => {
  const a = archOf(ARCH)!
  const top = archLevel(a, [])
  // „Teil“ liegt im Mod und steht erst, wenn man den Mod öffnet.
  expect(top.upper.map(u => u.text)).toEqual([
    'Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)',
    'CLI (Befehle) → Clients (Mod, VS-Code-Ansicht)',
  ])
  expect(top.lower.map(s => s.title)).toEqual(['Clients', 'CLI · leno'])
  expect(top.lower[0]!.entries.map(e => [e.text, e.note, e.opens ?? ''])).toEqual([
    ['Mod', '1 Komponente', 'component:smr/claude-mod'],
    ['VS-Code-Ansicht', ARCH_NO_PARTS, ''],
  ])
  for (const path of [[], ['component:smr/claude-mod'], ['component:smr/claude-mod', 'component:smr/claude-mod/part']]) {
    const l = archLevel(a, path)
    expect(l.upper.length > 0 && l.lower.length > 0).toBe(true)
  }
})

test('Architektur: öffnen und zurück (AC-02); ohne Teile bleibt Öffnen wirkungslos', () => {
  const a = archOf(ARCH)!
  let path = archOpen(a, [], 'component:smr/claude-mod')
  let l = archLevel(a, path)
  expect(l.opened).toBe('component:smr/claude-mod')
  expect(l.upper.map(u => u.text)).toEqual(['Mod (Client)', '→ nutzt leno', '← genutzt von leno'])
  expect(l.upper[0]!.target).toEqual({ path: 'smr/claude-mod/CONCEPT.md', line: 1 })
  expect(l.lower[0]!.entries.map(e => [e.text, e.note, e.opens ?? ''])).toEqual([['Teil', 'Sonstiges · 1 Befehl', 'component:smr/claude-mod/part']])
  path = archOpen(a, path, 'component:smr/claude-mod/part')
  expect(archLevel(a, path).upper[0]!.text).toBe('Teil (Sonstiges)')
  path = archBack(a, path)
  expect(archLevel(a, path).opened).toBe('component:smr/claude-mod')
  path = archBack(a, path)
  expect(archLevel(a, path).opened).toBe('')
  // Oberste Ebene, zurück: bleibt.
  expect(archBack(a, path)).toEqual([])
  // Ein gemerkter Weg mit einer Komponente, die es nach dem Neu laden nicht mehr gibt: Das erste
  // Zurück wirkt sichtbar.
  expect(archBack(a, ['component:smr/claude-mod', 'component:weg'])).toEqual([])
  expect(archOpen(a, ['component:weg'], 'component:smr/claude-mod')).toEqual(['component:smr/claude-mod'])
  // Ohne Teile: nichts passiert.
  expect(archOpen(a, [], 'component:smr/vscode')).toEqual([])
  // Eine Komponente, die es nach dem Neu laden nicht mehr gibt, fällt weg.
  expect(archLevel(a, ['component:weg']).opened).toBe('')
})

test('Architektur: Grenzfälle aus leno (Komponente mit Unterkomponente, Rahmen, Einzahl)', () => {
  const a = archOf(COMPONENTS_GOLDEN)!
  const top = archLevel(a, [])
  const clients = 'Clients (ext, Benannt, Web)'
  const other = 'Sonstiges (broken, docs-only, lib, Oberflächenbausteine)'
  // lib hat eigene Pakete und ist deshalb kein Rahmen; Unterteil liegt in lib und steht nicht oben.
  expect(top.upper.map(u => u.text)).toEqual([
    `${clients} → ${other}`,
    `CLI (Programm) → ${other}`,
    `${other} → ${clients}`,
    'Plugins (plug)',
  ])
  expect(top.lower.map(s => s.title)).toEqual(['Clients', 'CLI · Werkzeug', 'Plugins · plug', 'Sonstiges'])
  expect(top.lower[1]!.entries.map(e => [e.text, e.note, e.target?.path])).toEqual([['tool', 'Programm', 'tool/cmd/tool/main.go']])
  expect(top.lower[3]!.entries.map(e => [e.text, e.opens ?? ''])).toEqual([
    ['broken', ''],
    ['docs-only', ''],
    ['lib', 'component:lib'],
    ['Oberflächenbausteine', ''],
  ])
  const lib = archLevel(a, archOpen(a, [], 'component:lib'))
  expect(lib.lower[0]!.entries.map(e => e.text)).toEqual(['Unterteil', 'lib', 'a'])
  // Ein Rahmen, auf den eine Beziehung zeigt, steht für seine Komponenten.
  const framed = archOf({
    ...ARCH,
    objects: [...ARCH.objects.filter(o => o.id !== 'smr/claude-mod/part').map(o => (o.id.startsWith('smr/') ? { ...o, parent: 'smr' } : o)),
      comp('smr', 'smr', 'other', [
        { name: 'Mod', part: 'component', path: 'smr/claude-mod/CONCEPT.md', component: 'smr/claude-mod' },
        { name: 'VS-Code-Ansicht', part: 'component', path: 'smr/vscode/CONCEPT.md', component: 'smr/vscode' },
      ])],
    relations: [{ kind: 'uses', from: 'component:cli', to: 'component:smr' }],
  })!
  expect(archLevel(framed, []).upper.map(u => u.text)).toEqual(['CLI (Befehle) → Clients (Mod, VS-Code-Ansicht)'])
})

test('Architektur: keine Komponenten oder leno ohne Komponenten ergibt einen Hinweis', () => {
  expect(archLevel(archOf({ ...ARCH, objects: [], relations: [] }), []).hint).toBe(ARCH_NONE)
  expect(archLevel(archOf(DATA), []).hint).toBe(ARCH_UNKNOWN)
  // Das Beispiel-Repo der CLI hat seit den Konzepten (I-0005) Komponenten: app (kind: cli) mit app/web.
  const golden = archLevel(archOf(GOLDEN), [])
  expect(golden.hint).toBeUndefined()
  expect(golden.lower.map(s => s.title)).toEqual(['CLI · app'])
})

// Backspace ist ein ui.key-Hook auf dem Bereich; den kann das Testkit nicht auslösen (nur Tasten eines
// Client). Er ruft dasselbe archBack wie „zurück“, das hier und im Modell geprüft ist.
test('Reiter Architektur: öffnen per Klick, zurück mit „zurück“', async ($, on) => {
  const { fills } = engine(on, { leno: [{ exitCode: 0, stdout: overview({ objects: ARCH }) }] })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-architecture' })
  expect(await ui.find({ type: 'Text', text: /^Clients \(Mod, VS-Code-Ansicht\) → CLI \(Befehle\)$/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^CLI · leno$/ })).toBeDefined()
  expect(await ui.find({ key: 'arch-back' })).toBeUndefined()
  // Ein Befehl legt einen Verweis auf seine Datei ins Eingabefeld.
  await ui.press({ key: 'arch-component:cli#0' })
  expect(fills).toEqual([' @file:cli/cmd/leno/cmd_objects.go:1 '])
  // Ohne Teile kein Öffnen: ein Klick legt den Verweis auf das Konzept ab.
  await ui.press({ key: 'arch-component:smr/vscode' })
  expect(fills.at(-1)).toContain('@file:smr/vscode/CONCEPT.md:1')
  expect(await ui.find({ key: 'arch-back' })).toBeUndefined()

  await ui.press({ key: 'arch-component:smr/claude-mod' })
  expect(await ui.find({ type: 'Text', text: /^Mod \(Client\)$/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Teile$/ })).toBeDefined()
  await ui.press({ key: 'arch-component:smr/claude-mod#0' })
  expect(await ui.find({ type: 'Text', text: /^Teil \(Sonstiges\)$/ })).toBeDefined()

  await ui.press({ key: 'arch-back' })
  expect(await ui.find({ type: 'Text', text: /^Mod \(Client\)$/ })).toBeDefined()
  await ui.press({ key: 'arch-up-open:component:smr/claude-mod' })
  expect(fills.at(-1)).toContain('@file:smr/claude-mod/CONCEPT.md:1')
  await ui.press({ key: 'arch-back' })
  expect(await ui.find({ type: 'Text', text: /^Clients \(Mod, VS-Code-Ansicht\) → CLI \(Befehle\)$/ })).toBeDefined()
  expect(await ui.find({ key: 'arch-back' })).toBeUndefined()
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
  expect(judgeWorktrees({ kind: 'absent' }).problem).toMatch(/nicht installiert/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 2, stdout: '', isTruncated: false }).problem).toMatch(/zu alt: Es kennt „leno worktrees“/)
  expect(judgeWorktrees({ kind: 'timeout' }).problem).toMatch(/keine Antwort/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 1, stdout: '', isTruncated: false }).problem).toMatch(/Fehler 1/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: 'x', isTruncated: false }).problem).toMatch(/kein gültiges JSON/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: trees({ format: 'leno.worktrees/2' }), isTruncated: false }).problem).toMatch(/neuere Fassung/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: trees(), isTruncated: true }).problem).toMatch(/zu groß/)
  expect(judgeWorktrees({ kind: 'done', exitCode: 0, stdout: trees(), isTruncated: false }).list?.worktrees.length).toBe(4)
})

test('Reiter Worktrees: Gruppen, Klick legt Verweis auf den Worktree ins Eingabefeld, Kennzahl auf Start', async ($, on) => {
  const { fills, calls } = engine(on, { leno: [{ exitCode: 0, stdout: overview() }], worktrees: { exitCode: 0, stdout: trees() } })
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
  engine(on, { leno: [{ exitCode: 0, stdout: overview() }], worktrees: { exitCode: 2, stdout: '' } })
  await open($)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /aktive Worktrees/ })).toBeUndefined()
  expect(await ui.find({ key: 'row-task:I-0002/T2' })).toBeDefined()
  await ui.press({ key: 'tab-worktrees' })
  expect(await ui.find({ type: 'Text', text: /leno ist zu alt: Es kennt „leno worktrees“ noch nicht/ })).toBeDefined()
  await ui.unmount()
})

test('Objekte erscheinen, ohne auf langsame Worktrees zu warten; die Worktrees kommen nach', async ($, on) => {
  let release: () => void = () => undefined
  const gate = new Promise<void>(r => {
    release = r
  })
  engine(on, {
    leno: [{ exitCode: 0, stdout: overview() }],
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
