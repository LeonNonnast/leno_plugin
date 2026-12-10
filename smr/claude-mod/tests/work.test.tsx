// Reiter „Arbeit“ (Feature work-progress): Fortschritt je Feature, Liste „Zu erledigen“, Klick legt
// einen Verweis ins Eingabefeld, „bearbeiten“ eine Anweisung, „annehmen“ ruft leno adr accept auf.
// Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier steht für die Engine.

import { expect, mock, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { LENO_ABSENT, lenoNotInPath, lenoOldWithOther, parseObjects, parseOverview } from '../hooks/model'
import { CHAIN, NO_FEATURE, barOf, barsOf, todoOf, todoRef, treeOf } from '../hooks/work'
import type { TreeNode } from '../hooks/work'
import { GOLDEN } from './golden'
// Echte Ausgabe von `leno overview --json` für dieses Repo (nested-overview AC-08).
import { SELF } from './self.golden'

const ROOT = '/repo'

/** Ausgabe von `leno objects --json` mit allem, was der Reiter „Arbeit“ zeigt. */
const DATA = {
  format: 'leno.objects/1',
  types: ['adr', 'feature', 'intent'],
  counts: {},
  objects: [
    { type: 'adr', id: 'ADR-0001', title: 'Fest', path: 'docs/adr/ADR-0001.md', line: 1, status: 'angenommen', open: [] },
    { type: 'adr', id: 'ADR-0002', title: 'Weg', path: 'docs/adr/ADR-0002.md', line: 1, status: 'abgelehnt', open: [{ line: 9, text: '(Vorschlag, offen) zählt nicht mehr' }] },
    { type: 'adr', id: 'ADR-0003', title: 'Erkennen', path: 'docs/adr/ADR-0003.md', line: 1, status: 'vorgeschlagen', open: [{ line: 7, text: '(Vorschlag, offen) Erst A.' }] },
    {
      type: 'feature', id: 'a', title: 'Export', path: 'docs/features/a.md', line: 1,
      criteria: [{ id: 'AC-01', line: 5, text: 'x', isProposal: false }, { id: 'AC-02', line: 6, text: 'y', isProposal: false }, { id: 'AC-03', line: 7, text: 'z', isProposal: false }, { id: 'AC-04', line: 8, text: 'w', isProposal: false }],
      progress: { covered: ['AC-01'], total: 4 },
      open: [{ line: 20, text: 'Offen: Wer entscheidet?' }],
    },
    { type: 'feature', id: 'b', title: 'Ohne Bezug', path: 'docs/features/b.md', line: 1, criteria: [{ id: 'AC-01', line: 5, text: 'x', isProposal: false }], progress: null, open: [] },
    { type: 'feature', id: 'c', title: 'Leer', path: 'docs/features/c.md', line: 1, criteria: [], progress: null, open: [] },
    {
      type: 'intent', id: 'I-0006', title: 'Arbeit', path: 'docs/intents/I-0006.md', line: 1, status: 'in_progress', feature: 'a',
      tasks: [
        { id: 'T1', title: 'Fortschritt', status: 'done', line: 8 },
        { id: 'T2', title: 'Liste', status: 'in_progress', line: 12 },
        { id: 'T3', title: 'Später', status: 'open', line: 16 },
        { id: 'T4', title: 'Weg', status: 'cancelled', line: 20 },
      ],
    },
    { type: 'intent', id: 'I-0007', title: 'Geplant', path: 'docs/intents/I-0007.md', line: 1, status: 'planned', tasks: [{ id: 'T1', title: 'nicht laufend', status: 'open', line: 8 }] },
  ],
  relations: [
    { kind: 'implements', from: 'intent:I-0006', to: 'feature:a' },
    { kind: 'references', from: 'feature:a', to: 'adr:ADR-0001' },
  ],
  findings: [{ path: 'docs/intents/I-0006.md', line: 10, kind: 'error', message: 'Task T1 nennt AC-99; das gibt es im Feature „a“ nicht.' }],
}

const json = (patch: object = {}) => JSON.stringify({ ...DATA, ...patch })

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 120, placement: 'dock', scroll: { offset: 0, bodyRows: 80 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

type Answer = { exitCode: number; stdout: string; stderr?: string }

/** Engine-Ersatz: `leno overview` antwortet der Reihe nach mit den Objekten aus `objects`, `leno adr accept` mit `accept`. */
function engine(on: On, opts: { objects: string[]; accept?: Answer | 'absent'; box?: string; onlyIn?: string; oldInPath?: boolean }) {
  const box = { text: opts.box ?? '' }
  const fills: string[] = []
  const runs: string[][] = []
  let n = 0
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr ?? '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: ROOT }))
  on('process.run', (_, e) => {
    runs.push([...e.argv])
    if (e.argv[0] === 'git') return res({ exitCode: 0, stdout: `${ROOT}\n` })
    // leno liegt nur in einem Ordner von `go install`, nicht im PATH.
    if (opts.onlyIn !== undefined && e.argv[0] !== `${opts.onlyIn}/leno`) return { deny: 'spawn leno ENOENT' }
    // Das leno im PATH ist zu alt und kennt keinen Befehl.
    if (opts.oldInPath && e.argv[0] === 'leno') return res({ exitCode: 2, stdout: '' })
    if (e.argv[1] === 'adr') {
      const a = opts.accept ?? 'absent'
      return a === 'absent' ? { deny: 'spawn leno ENOENT' } : res(a)
    }
    // `leno files` und `leno worktrees` (eigene Reiter) zählen nicht zur Reihe der Übersichten.
    if (e.argv[1] === 'files') return res({ exitCode: 0, stdout: JSON.stringify({ format: 'leno.files/1', isRepo: true, count: 0, files: [] }) })
    if (e.argv[1] === 'worktrees') return { deny: 'spawn leno ENOENT' }
    const objects = opts.objects[Math.min(n++, opts.objects.length - 1)]!
    // Der Mod liest `leno overview --json`; die Objekte stecken dort unter `objects`.
    return res({ exitCode: 0, stdout: JSON.stringify({ format: 'leno.overview/1', kpis: [], concepts: [], objects: JSON.parse(objects) }) })
  })
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)
    box.text += e.text
    return { isFilled: true }
  })
  return { box, fills, runs }
}

async function openWork($: any) {
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-work' })
  return ui
}

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: Balken je Feature – abgedeckt von gesamt, unbekannt, keine Kriterien', () => {
  const bars = barsOf(parseObjects(json()).objects!)
  expect(bars.map(b => [b.key, b.covered, b.total, b.note])).toEqual([
    ['feature:a', 1, 4, '1 von 4 Kriterien abgedeckt'],
    ['feature:b', null, 1, 'unbekannt: noch kein Task nennt ein Kriterium'],
    ['feature:c', null, 0, 'keine Kriterien'],
  ])
  expect(bars[0]?.target).toEqual({ path: 'docs/features/a.md', line: 1 })
  expect(barOf(1, 4)).toBe('███░░░░░░░')
  expect(barOf(0, 3)).toBe('░░░░░░░░░░')
  expect(barOf(7, 7)).toBe('██████████')
  expect(barOf(9, 3)).toBe('██████████')
  expect(barOf(1, 0)).toBe('')
})

test('Modell: Fortschritt aus leno wird nur geprüft übernommen', () => {
  const odd = json({
    objects: [
      { type: 'feature', id: 'x', title: 'X', path: 'x.md', line: 1, criteria: [{ id: 'AC-01' }], progress: { covered: ['AC-01', 'AC-01', 'AC-02'], total: 1 } },
      { type: 'feature', id: 'y', title: 'Y', path: 'y.md', line: 1, criteria: [{ id: 'AC-01' }], progress: { covered: [], total: -1 } },
      { type: 'feature', id: 'z', title: 'Z', path: 'z.md', line: 1, criteria: [{ id: 'AC-01' }] },
    ],
  })
  expect(barsOf(parseObjects(odd).objects!).map(b => [b.covered, b.total])).toEqual([[1, 1], [null, 1], [null, 1]])
})

test('Modell: „Zu erledigen“ – Entscheidungen, offene Tasks laufender Intents, Vorschläge, Prüfmeldungen, je mit Ort', () => {
  const todo = todoOf(parseObjects(json()).objects!)
  expect(todo.map(t => [t.kind, t.text, t.note])).toEqual([
    ['decision', 'ADR-0003 Erkennen', 'Entscheidung vorgeschlagen · docs/adr/ADR-0003.md:1'],
    ['task', 'I-0006/T2 Liste', 'Task in Arbeit (Intent in Arbeit) · docs/intents/I-0006.md:12'],
    ['task', 'I-0006/T3 Später', 'Task offen (Intent in Arbeit) · docs/intents/I-0006.md:16'],
    ['proposal', '(Vorschlag, offen) Erst A.', 'ungeklärter Vorschlag in Entscheidung ADR-0003 · docs/adr/ADR-0003.md:7'],
    ['proposal', 'Offen: Wer entscheidet?', 'offene Fachfrage in Feature a · docs/features/a.md:20'],
    ['finding', 'Task T1 nennt AC-99; das gibt es im Feature „a“ nicht.', 'Prüfmeldung · docs/intents/I-0006.md:10'],
  ])
  // Nur die vorgeschlagene Entscheidung hat „annehmen“.
  expect(todo.filter(t => t.accept).map(t => t.accept)).toEqual(['ADR-0003'])
  expect(todo.every(t => t.target)).toBe(true)
})

test('Modell: unzulässige Kennung oder Pfad – kein annehmen, kein Klickziel', () => {
  const bad = json({
    objects: [{ type: 'adr', id: 'ADR-1; rm -rf', title: 'Böse', path: '../x.md', line: 1, status: 'vorgeschlagen' }],
    findings: [],
  })
  const [d] = todoOf(parseObjects(bad).objects!)
  expect(d?.accept).toBeUndefined()
  expect(d?.target).toBeUndefined()
  expect(d?.note).toBe('Entscheidung vorgeschlagen · ohne Datei')
  // Verweis ohne Datei: der Text des Eintrags in Anführungszeichen.
  expect(todoRef(d!)).toBe('„ADR-1; rm -rf Böse“')
})

test('Modell: echte Ausgabe von leno (Golden-Datei) ergibt Balken und Liste', () => {
  const o = parseObjects(JSON.stringify(GOLDEN)).objects!
  const bars = barsOf(o)
  expect(bars.find(b => b.key === 'feature:export')?.note).toBe('2 von 3 Kriterien abgedeckt')
  expect(bars.find(b => b.key === 'feature:broken')?.note).toBe('keine Kriterien')
  expect(bars.find(b => b.key === 'feature:twice')?.note).toBe('unbekannt: noch kein Task nennt ein Kriterium')
  const todo = todoOf(o)
  expect(todo.filter(t => t.kind === 'decision').map(t => t.accept)).toEqual(['ADR-0003'])
  expect(todo.filter(t => t.kind === 'task').map(t => t.text)).toEqual(['I-0001/T2 JSON prüfen'])
  expect(todo.filter(t => t.kind === 'proposal').length).toBe(3)
  expect(todo.filter(t => t.kind === 'finding').length).toBe(GOLDEN.findings.length)
})

// ── Mod ───────────────────────────────────────────────────────────────────────

test('Reiter Arbeit: Kette, Baum und Liste', async ($, on) => {
  engine(on, { objects: [json()] })
  const ui = await openWork($)
  expect(await ui.find({ type: 'Text', text: CHAIN })).toBeDefined()
  // Feature a hat einen Intent in Arbeit: offen, mit Balken; darunter Intent, Tasks und Entscheidung.
  expect((await ui.find({ key: 'toggle-tree:feature:a' }))?.text).toBe('▾')
  expect((await ui.find({ key: 'bar-tree:feature:a' }))?.text).toBe('███░░░░░░░ 1/4')
  expect(await ui.find({ type: 'Text', text: /^I-0006 Arbeit\s+in Arbeit · 1 von 3 Tasks erledigt$/ })).toBeDefined()
  expect(await ui.find({ key: 'row-tree:feature:a/intent:I-0006/task:T2' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^1 erledigt, 1 abgebrochen$/ })).toBeDefined()
  expect(await ui.find({ key: 'row-tree:feature:a/intent:I-0006/task:T1' })).toBeUndefined()
  expect(await ui.find({ key: 'row-tree:feature:a/adr:ADR-0001' })).toBeDefined()
  // Features ohne Intent: zu, mit „unbekannt“ bzw. „keine Kriterien“ und ohne Zeichen, wenn nichts darunter steht.
  expect(await ui.find({ type: 'Text', text: /^Ohne Bezug\s+unbekannt$/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Leer\s+keine Kriterien$/ })).toBeDefined()
  expect(await ui.find({ key: 'toggle-tree:feature:b' })).toBeUndefined()
  // „ohne Feature“: geplanter Intent und nicht verwiesene Entscheidungen, zu.
  expect((await ui.find({ key: 'toggle-tree:none' }))?.text).toBe('▸')
  expect(await ui.find({ type: 'Text', text: new RegExp(`^${NO_FEATURE}\\s+1 Intent, 2 Entscheidungen$`) })).toBeDefined()
  expect(await ui.find({ key: 'row-tree:none/intent:I-0007' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /^Zu erledigen \(6\)$/ })).toBeDefined()
  expect(await ui.find({ key: 'accept-decision:ADR-0003' })).toBeDefined()
  expect(await ui.find({ key: 'edit-decision:ADR-0003' })).toBeUndefined()
  expect(await ui.find({ key: 'edit-task:I-0006/T2' })).toBeDefined()
  expect(await ui.find({ key: 'accept-task:I-0006/T2' })).toBeUndefined()
  // Geplante Intents laufen nicht: ihre Tasks fehlen in „Zu erledigen“.
  expect(await ui.find({ type: 'Text', text: /nicht laufend/ })).toBeUndefined()
  await ui.unmount()
})

test('Baum: Klick auf das Zeichen klappt, Klick auf den Text legt einen Verweis ins Eingabefeld (AC-03)', async ($, on) => {
  const { box } = engine(on, { objects: [json()] })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  expect((await ui.find({ key: 'toggle-tree:none' }))?.text).toBe('▾')
  expect(await ui.find({ key: 'row-tree:none/intent:I-0007' })).toBeDefined()
  expect(await ui.find({ key: 'row-tree:none/adr:ADR-0003' })).toBeDefined()
  await ui.press({ key: 'toggle-tree:feature:a' })
  expect((await ui.find({ key: 'toggle-tree:feature:a' }))?.text).toBe('▸')
  expect(await ui.find({ key: 'row-tree:feature:a/intent:I-0006' })).toBeUndefined()
  await ui.press({ key: 'toggle-tree:feature:a' })
  await ui.press({ key: 'toggle-tree:feature:a/intent:I-0006/done' })
  expect(await ui.find({ key: 'row-tree:feature:a/intent:I-0006/task:T1' })).toBeDefined()
  expect(box.text).toBe('')
  await ui.press({ key: 'row-tree:feature:a' })
  await ui.press({ key: 'row-tree:feature:a/intent:I-0006/task:T1' })
  expect(box.text).toBe('@file:docs/features/a.md:1 @file:docs/intents/I-0006.md:8 ')
  await ui.unmount()
})

test('Baum: Zeichen links, Text bricht unter sich um, Balken und Zahl bleiben zusammen (AC-03, AC-05)', async ($, on) => {
  engine(on, { objects: [json()] })
  const ui = await openWork($)
  const row = (await ui.find({ key: 'tree-tree:feature:a' }))!
  const [glyph, text, bar] = row.children as { props: Record<string, unknown> }[]
  expect(row.props.flexDirection).toBe('row')
  // Erst das Zeichen in fester Breite, dann der Text, der schrumpfen und umbrechen darf …
  expect(glyph!.props).toMatchObject({ flexShrink: 0, width: 1 })
  expect(row.text.startsWith('▾')).toBe(true)
  expect(text!.props).toMatchObject({ flexShrink: 1 })
  expect(await ui.find({ type: 'Text', text: /^Export$/ })).toMatchObject({ props: { wrap: 'wrap' } })
  // … dann Balken und Zahl in einem eigenen Block, der nicht schrumpft.
  expect(bar!.props).toMatchObject({ key: 'bar-tree:feature:a', flexShrink: 0 })
  expect(row.text.endsWith('███░░░░░░░ 1/4')).toBe(true)
  // Eingerückt wird die ganze Zeile, also auch die Fortsetzung eines Umbruchs.
  expect((await ui.find({ key: 'tree-tree:feature:a/intent:I-0006' }))?.props.paddingLeft).toBe(2)
  expect((await ui.find({ key: 'tree-tree:feature:a/intent:I-0006/task:T2' }))?.props.paddingLeft).toBe(4)
  await ui.unmount()
})

test('Reiter Arbeit: leere Liste sagt „nichts zu erledigen“', async ($, on) => {
  engine(on, { objects: [json({ objects: [DATA.objects[0], DATA.objects[5]], findings: [] })] })
  const ui = await openWork($)
  expect(await ui.find({ type: 'Text', text: /nichts zu erledigen/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Leer\s+keine Kriterien$/ })).toBeDefined()
  await ui.unmount()
})

test('Klick auf einen Eintrag legt einen Verweis ins Eingabefeld, ohne etwas abzuschicken', async ($, on) => {
  const { box, fills } = engine(on, { objects: [json()], box: 'Schau' })
  const ui = await openWork($)
  await ui.press({ key: 'row-task:I-0006/T2' })
  expect(fills).toEqual([' @file:docs/intents/I-0006.md:12 '])
  expect(box.text).toBe('Schau @file:docs/intents/I-0006.md:12 ')
  await ui.press({ key: 'row-tree:feature:a' })
  expect(box.text).toBe('Schau @file:docs/intents/I-0006.md:12 @file:docs/features/a.md:1 ')
  await ui.unmount()
})

test('„bearbeiten“ legt „Bearbeite @…“ ins Eingabefeld und hängt an vorhandenen Text an', async ($, on) => {
  const { box, runs } = engine(on, { objects: [json()], box: 'Vorher' })
  const ui = await openWork($)
  await ui.press({ key: 'edit-proposal:feature:a:20' })
  expect(box.text).toBe('Vorher Bearbeite @file:docs/features/a.md:20 ')
  expect(runs.some(r => r[1] === 'adr')).toBe(false)
  await ui.unmount()
})

test('„annehmen“ ruft leno adr accept auf, zeigt das Ergebnis und liest neu', async ($, on) => {
  const accepted = json({ objects: DATA.objects.map(o => (o.id === 'ADR-0003' ? { ...o, status: 'angenommen' } : o)) })
  const { runs, fills } = engine(on, {
    // Sitzungsstart und Öffnen lesen je einmal, nach dem Annehmen kommt der neue Stand.
    objects: [json(), json(), accepted],
    accept: { exitCode: 0, stdout: 'ADR-0003 angenommen: Statuszeile docs/adr/ADR-0003.md:3 von „vorgeschlagen“ auf „angenommen“ gesetzt, sonst nichts geändert.\nPrüfung: keine Meldungen.\n' },
  })
  const ui = await openWork($)
  await ui.press({ key: 'accept-decision:ADR-0003' })
  expect(runs.filter(r => r[0] === 'leno' && r[1] === 'adr')).toEqual([['leno', 'adr', 'accept', 'ADR-0003']])
  expect(await ui.find({ type: 'Text', text: /ADR-0003 angenommen: Statuszeile .* · Prüfung: keine Meldungen\./ })).toBeDefined()
  // Neu gelesen: die Entscheidung steht nicht mehr in der Liste.
  expect(await ui.find({ key: 'accept-decision:ADR-0003' })).toBeUndefined()
  expect(fills).toEqual([])
  await ui.unmount()
})

test('„annehmen“ bricht ab: Meldung von leno erscheint, Liste bleibt', async ($, on) => {
  engine(on, {
    objects: [json()],
    accept: { exitCode: 1, stdout: '', stderr: 'leno adr accept: docs/adr/ADR-0003.md:3: „Entscheidungsstatus vorgeschlagen“ ist keine lesbare Statuszeile; Datei unverändert.\n' },
  })
  const ui = await openWork($)
  await ui.press({ key: 'accept-decision:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: /^ADR-0003: docs\/adr\/ADR-0003\.md:3: .*Datei unverändert\.$/ })).toBeDefined()
  expect(await ui.find({ key: 'accept-decision:ADR-0003' })).toBeDefined()
  await ui.unmount()
})

test('„annehmen“ ohne leno: Hinweis statt Absturz', async ($, on) => {
  engine(on, { objects: [json()], accept: 'absent' })
  const ui = await openWork($)
  await ui.press({ key: 'accept-decision:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: /ADR-0003 nicht angenommen: leno ließ sich nicht ausführen\./ })).toBeDefined()
  await ui.unmount()
})

test('Eintrag ohne Datei: Klick und „bearbeiten“ legen den Text ins Eingabefeld', async ($, on) => {
  const { box } = engine(on, { objects: [json({ findings: [{ kind: 'error', message: 'leno.yaml fehlt.' }] })] })
  const ui = await openWork($)
  await ui.press({ key: 'row-finding:0' })
  expect(box.text).toBe('„leno.yaml fehlt.“ ')
  await ui.press({ key: 'edit-finding:0' })
  expect(box.text).toBe('„leno.yaml fehlt.“ Bearbeite „leno.yaml fehlt.“ ')
  await ui.unmount()
})

test('Meldung von „annehmen“ verschwindet beim Neu laden und beim Reiterwechsel', async ($, on) => {
  engine(on, {
    objects: [json()],
    accept: { exitCode: 1, stdout: '', stderr: 'leno adr accept: docs/adr/ADR-0003.md:3: kaputt; Datei unverändert.\n' },
  })
  const ui = await openWork($)
  const notice = { type: 'Text', text: /^ADR-0003: .*Datei unverändert\.$/ } as const
  await ui.press({ key: 'accept-decision:ADR-0003' })
  expect(await ui.find(notice)).toBeDefined()
  await ui.press({ key: 'reload' })
  expect(await ui.find(notice)).toBeUndefined()
  await ui.press({ key: 'accept-decision:ADR-0003' })
  expect(await ui.find(notice)).toBeDefined()
  await ui.press({ key: 'tab-start' })
  await ui.press({ key: 'tab-work' })
  expect(await ui.find(notice)).toBeUndefined()
  await ui.unmount()
})

// ── Baum (Feature nested-overview) ───────────────────────────────────────────

const flat = (ns: TreeNode[], depth = 0): string[] => ns.flatMap(n => [`${'  '.repeat(depth)}${n.text}`, ...flat(n.children, depth + 1)])
const find = (ns: TreeNode[], key: string): TreeNode | undefined => {
  for (const n of ns) {
    if (n.key === key) return n
    const hit = find(n.children, key)
    if (hit) return hit
  }
  return undefined
}

test('Modell: Baum Feature → Intent → Task, Entscheidungen beim Feature, Rest „ohne Feature“ (AC-01, AC-02, AC-04)', () => {
  const tree = treeOf(parseObjects(json()).objects!)
  expect(flat(tree)).toEqual([
    'Export',
    '  I-0006 Arbeit',
    '    T2 Liste',
    '    T3 Später',
    '    1 erledigt, 1 abgebrochen',
    '      T1 Fortschritt',
    '      T4 Weg',
    '  ADR-0001 Fest',
    'Ohne Bezug',
    'Leer',
    NO_FEATURE,
    '  I-0007 Geplant',
    '    T1 nicht laufend',
    '  ADR-0002 Weg',
    '  ADR-0003 Erkennen',
  ])
  expect(tree.filter(n => n.isOpenAtStart).map(n => n.key)).toEqual(['tree:feature:a'])
  expect(find(tree, 'tree:feature:a')?.progress).toEqual({ covered: 1, total: 4 })
  expect(find(tree, 'tree:feature:b')?.note).toBe('unbekannt')
  expect(find(tree, 'tree:none/intent:I-0007')?.note).toBe('geplant · 0 von 1 Tasks erledigt')
  expect(find(tree, 'tree:none/adr:ADR-0003')?.tone).toBe('warning')
})

test('Modell: eine Entscheidung steht bei jedem Feature, das auf sie verweist; unbekanntes Feature heißt „ohne Feature“', () => {
  const o = parseObjects(
    json({
      relations: [
        { kind: 'references', from: 'feature:a', to: 'adr:ADR-0001' },
        { kind: 'references', from: 'feature:b', to: 'adr:ADR-0001' },
        // Intent nennt ein Feature, das es nicht gibt: leno liefert keine Beziehung.
      ],
    }),
  ).objects!
  const tree = treeOf(o)
  expect(find(tree, 'tree:feature:a')?.children.map(n => n.key)).toEqual(['tree:feature:a/adr:ADR-0001'])
  expect(find(tree, 'tree:feature:b')?.children.map(n => n.key)).toEqual(['tree:feature:b/adr:ADR-0001'])
  const none = find(tree, 'tree:none')!
  expect(none.children.map(n => n.key)).toEqual(['tree:none/intent:I-0006', 'tree:none/intent:I-0007', 'tree:none/adr:ADR-0002', 'tree:none/adr:ADR-0003'])
  // Ein laufender Intent ohne Feature öffnet die Gruppe.
  expect(none.isOpenAtStart).toBe(true)
})

test('Modell: Features mit Kennung stehen mit der Kennung vor dem Titel (feature-ids AC-09)', () => {
  const o = parseObjects(
    JSON.stringify({
      format: 'leno.objects/2',
      types: ['feature', 'intent'],
      objects: [
        { type: 'feature', id: 'F-0003', slug: 'export', title: 'Export', path: 'docs/features/F-0003-export.md', line: 4, criteria: [], progress: null, open: [] },
        { type: 'intent', id: 'I-0001', title: 'Bauen', path: 'docs/intents/I-0001.md', line: 1, status: 'review', feature: 'F-0003', tasks: [] },
      ],
      relations: [{ kind: 'implements', from: 'intent:I-0001', to: 'feature:F-0003' }],
      findings: [],
    }),
  ).objects!
  expect(o.items[0]?.slug).toBe('export')
  const tree = treeOf(o)
  expect(tree.map(n => [n.text, n.isOpenAtStart])).toEqual([['F-0003 Export', true]])
  expect(barsOf(o)[0]?.text).toBe('F-0003 Export')
})

test('Modell: Baum aus der echten Ausgabe von leno für dieses Repo (AC-08)', () => {
  const r = parseOverview(JSON.stringify(SELF))
  const tree = treeOf(r.objects!)
  const features = tree.filter(n => n.kind === 'feature')
  // Jedes Feature hat seine Kennung vor dem Titel, in der Reihenfolge der Kennungen.
  expect(features.length).toBeGreaterThan(10)
  expect(features.every(n => /^F-\d{4} /.test(n.text))).toBe(true)
  expect(features.map(n => n.text.slice(0, 6))).toEqual([...features.map(n => n.text.slice(0, 6))].sort())
  // Diese Arbeit: Feature-IDs mit I-0011 darunter; offen genau dann, wenn ein Intent darunter läuft.
  const ids = features.find(n => n.text === 'F-0012 Feature-IDs')!
  expect(ids.children.some(n => n.key === 'tree:feature:F-0012/intent:I-0011')).toBe(true)
  expect(ids.isOpenAtStart).toBe(ids.children.some(n => n.kind === 'intent' && n.isOpenAtStart))
  expect(find(tree, 'tree:feature:F-0012/intent:I-0011')!.children.length).toBeGreaterThan(0)
  // ADR-0005 (Vorlagen in der CLI) steht bei jedem Feature, das darauf verweist.
  expect(features.filter(n => n.children.some(c => c.key.endsWith('/adr:ADR-0005'))).length).toBeGreaterThan(1)
  // Ein Feature ohne laufenden Intent ist zu.
  expect(features.filter(n => !n.children.some(c => c.kind === 'intent' && c.isOpenAtStart)).every(n => !n.isOpenAtStart)).toBe(true)
})

const allKeys = (ns: TreeNode[]): string[] => ns.flatMap(n => [n.key, ...allKeys(n.children)])

test('Modell: im Baum aus der echten Ausgabe ist jeder Schlüssel einmalig, auch bei geteilten Entscheidungen', () => {
  const tree = treeOf(parseOverview(JSON.stringify(SELF)).objects!)
  const keys = allKeys(tree)
  expect(keys.filter((k, n) => keys.indexOf(k) !== n)).toEqual([])
  // Dieselbe Entscheidung unter mehreren Features: je ein eigener Schlüssel nach dem Pfad.
  expect(keys.filter(k => k.endsWith('/adr:ADR-0005')).length).toBeGreaterThan(1)
})

test('Modell: abgeschlossene Tasks zählen erledigte und abgebrochene getrennt (echte Ausgabe, I-0002)', () => {
  const o = parseOverview(JSON.stringify(SELF)).objects!
  const item = o.items.find(i => i.type === 'intent' && i.id === 'I-0002')!
  const done = item.tasks.filter(t => t.status === 'done').length
  const cancelled = item.tasks.filter(t => t.status === 'cancelled').length
  expect(cancelled).toBeGreaterThan(0)
  const node = allKeys(treeOf(o)).filter(k => k.endsWith('/intent:I-0002'))
  expect(node.length).toBe(1)
  const intent = find(treeOf(o), node[0]!)!
  expect(intent.note).toMatch(new RegExp(` · ${done} von ${item.tasks.length - cancelled} Tasks erledigt$`))
  expect(intent.children.find(n => n.kind === 'done')?.text).toBe(`${done} erledigt, ${cancelled} abgebrochen`)
})

test('Reiter Arbeit zeigt den Baum aus der echten Ausgabe für dieses Repo (AC-08)', async ($, on) => {
  engine(on, { objects: [JSON.stringify(SELF.objects)] })
  const ui = await openWork($)
  const ids = treeOf(parseOverview(JSON.stringify(SELF)).objects!).find(n => n.key === 'tree:feature:F-0012')!
  expect((await ui.find({ key: 'toggle-tree:feature:F-0012' }))?.text).toBe(ids.isOpenAtStart ? '▾' : '▸')
  // Alle Features aufklappen: keine zwei Zeilen mit demselben Schlüssel (geteilte Entscheidungen).
  for (const n of treeOf(parseOverview(JSON.stringify(SELF)).objects!)) {
    if (!n.isOpenAtStart && n.children.length) await ui.press({ key: `toggle-${n.key}` })
  }
  const rows = (await ui.findAll({ type: 'Box' })).map(r => r.key ?? '').filter(k => k.startsWith('tree-'))
  expect(rows.length).toBeGreaterThan(0)
  expect(rows.filter((k, n) => rows.indexOf(k) !== n)).toEqual([])
  expect(await ui.find({ type: 'Text', text: /^F-0012 Feature-IDs$/ })).toBeDefined()
  expect(await ui.find({ key: 'row-tree:feature:F-0012/intent:I-0011' })).toBeDefined()
  await ui.unmount()
})

test('leno nur in ~/go/bin: Mod funktioniert und sagt „nicht im PATH“ mit Abhilfe (AC-06)', async ($, on) => {
  mock.env(on, { HOME: '/home/leon' })
  const { runs } = engine(on, { objects: [json()], onlyIn: '/home/leon/go/bin' })
  const ui = await openWork($)
  expect(await ui.find({ key: 'row-tree:feature:a' })).toBeDefined()
  const note = lenoNotInPath('/home/leon/go/bin')
  expect(note).toMatch(/^leno liegt nicht im PATH/)
  expect(note).toMatch(/export PATH="\/home\/leon\/go\/bin:\$PATH"/)
  expect(await ui.find({ type: 'Text', text: note })).toBeDefined()
  // Zuerst wird der PATH gefragt, dann ~/go/bin.
  expect(runs.filter(r => r[1] === 'overview').map(r => r[0])).toContain('leno')
  expect(runs.filter(r => r[1] === 'overview').map(r => r[0])).toContain('/home/leon/go/bin/leno')
  await ui.unmount()
})

test('leno weder im PATH noch in ~/go/bin: „nicht installiert“ (AC-07)', async ($, on) => {
  mock.env(on, { HOME: '/home/leon' })
  engine(on, { objects: [json()], onlyIn: '/nirgends' })
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: LENO_ABSENT })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /nicht im PATH|zu alt/ })).toBeUndefined()
  await ui.unmount()
})

test('leno im PATH zu alt, in ~/go/bin ein passendes: „zu alt“ nennt das andere; das im PATH gilt (Vorschlag, offen)', async ($, on) => {
  mock.env(on, { HOME: '/home/leon' })
  engine(on, { objects: [json()], oldInPath: true })
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: lenoOldWithOther('/home/leon/go/bin') })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /nicht installiert/ })).toBeUndefined()
  await ui.unmount()
})
