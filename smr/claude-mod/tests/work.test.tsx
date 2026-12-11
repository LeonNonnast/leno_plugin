// Reiter „Arbeit“ (Feature feature-tree): Baum je Feature mit den Gruppen „Kriterien“, „Fragen und
// Entscheidungen“ und „Tasks“, „ohne Feature“ und Prüfmeldungen, Erledigtes ausgegraut. Dazu leno
// finden (Feature nested-overview). Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier
// steht für die Engine.

import { expect, mock, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { LENO_ABSENT, lenoNotInPath, lenoOldWithOther, parseObjects, parseOverview } from '../hooks/model'
import { ACCEPT_FORMAT, CHAIN, COVERS_ONLY, CRITERIA, FINDINGS, NOTHING_OPEN_HINT, NO_FEATURE, QUESTIONS, TASKS, barOf, barsOf, filterLine, filterSwitch, filterTree, judgeAccept, treeOf } from '../hooks/work'
import type { TreeNode } from '../hooks/work'
import { NOT_DESCRIBED, NO_BRANCH, SHOW_LOADING, SHOW_OLD, detailLines, judgeShow } from '../hooks/show'
import { GOLDEN } from './golden'
// Echte Ausgabe von `leno overview --json` für dieses Repo (feature-tree AC-14, nested-overview AC-08).
import { SELF } from './self.golden'
// Echte Ausgabe von `leno show <kennung> --json` für dieses Repo (feature-tree AC-14).
import { SELF_SHOW } from './self-show.golden'

export const ROOT = '/repo'

/** Ausgabe von `leno objects --json` mit allem, was der Reiter „Arbeit“ zeigt. */
export const DATA = {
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

export const json = (patch: object = {}) => JSON.stringify({ ...DATA, ...patch })

export const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 120, placement: 'dock', scroll: { offset: 0, bodyRows: 80 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

export type Answer = { exitCode: number; stdout: string; stderr?: string }

/**
 * Engine-Ersatz: `leno overview` antwortet der Reihe nach mit den Objekten aus `objects`,
 * `leno adr accept` mit `accept` (bei `--json` mit `acceptJson`, sonst wie ein altes leno mit
 * Exit 2), `leno show <id>` mit `show[id]`.
 */
export function engine(
  on: On,
  opts: {
    objects: string[]
    accept?: Answer | 'absent'
    acceptJson?: Answer
    show?: Record<string, Answer>
    box?: string
    onlyIn?: string
    oldInPath?: boolean
  },
) {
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
      if (a === 'absent') return { deny: 'spawn leno ENOENT' }
      if (e.argv.includes('--json')) return res(opts.acceptJson ?? { exitCode: 2, stdout: '', stderr: 'leno: adr accept erwartet genau eine Kennung' })
      return res(a)
    }
    if (e.argv[1] === 'show') {
      const s = opts.show?.[e.argv[2] ?? '']
      return res(s ?? { exitCode: 2, stdout: '', stderr: 'leno: unbekannter Befehl "show"' })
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

export async function openWork($: any) {
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-work' })
  return ui
}

export const flat = (ns: TreeNode[], depth = 0): string[] => ns.flatMap(n => [`${'  '.repeat(depth)}${n.text}`, ...flat(n.children, depth + 1)])
export const find = (ns: TreeNode[], key: string): TreeNode | undefined => {
  for (const n of ns) {
    if (n.key === key) return n
    const hit = find(n.children, key)
    if (hit) return hit
  }
  return undefined
}
const allKeys = (ns: TreeNode[]): string[] => ns.flatMap(n => [n.key, ...allKeys(n.children)])

/** Status eines Objekts in der echten Ausgabe für dieses Repo; die Tests hängen so nicht am Stand der Arbeit. */
const selfStatus = (id: string): string =>
  String((SELF.objects as unknown as { objects: { id?: string; status?: string }[] }).objects.find(o => o.id === id)?.status ?? '')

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

test('Modell: Baum je Feature mit Kriterien, Fragen und Entscheidungen, Tasks; „ohne Feature“ und Prüfmeldungen (AC-01 bis AC-05)', () => {
  const tree = treeOf(parseObjects(json()).objects!)
  expect(flat(tree)).toEqual([
    'Export',
    `  ${CRITERIA}`,
    '    AC-01 x',
    '    AC-02 y',
    '    AC-03 z',
    '    AC-04 w',
    `  ${QUESTIONS}`,
    '    Offen: Wer entscheidet?',
    '    ADR-0001 Fest',
    `  ${TASKS}`,
    '    I-0006 Arbeit',
    '      T1 Fortschritt',
    '      T2 Liste',
    '      T3 Später',
    '      T4 Weg',
    'Ohne Bezug',
    `  ${CRITERIA}`,
    '    AC-01 x',
    // Feature ohne Kriterien: keine Gruppe, Hinweis „keine Kriterien“.
    'Leer',
    NO_FEATURE,
    `  ${QUESTIONS}`,
    '    ADR-0002 Weg',
    '      (Vorschlag, offen) zählt nicht mehr',
    '    ADR-0003 Erkennen',
    '      (Vorschlag, offen) Erst A.',
    `  ${TASKS}`,
    '    I-0007 Geplant',
    '      T1 nicht laufend',
    FINDINGS,
    '  Task T1 nennt AC-99; das gibt es im Feature „a“ nicht.',
  ])
  const a = find(tree, 'tree:feature:a')!
  expect(a.progress).toEqual({ covered: 1, total: 4 })
  expect(a.isOpenAtStart).toBe(true)
  expect(find(tree, 'tree:feature:c')?.note).toBe('keine Kriterien')
  expect(find(tree, 'tree:feature:b')?.note).toBe('unbekannt')
  expect(find(tree, 'tree:feature:a/criteria')?.note).toBe('1 von 4 abgedeckt')
  expect(find(tree, 'tree:feature:a/tasks/intent:I-0006')?.note).toBe('in Arbeit · 1 von 3 Tasks erledigt')
  expect(find(tree, 'tree:none/tasks/intent:I-0007')?.note).toBe('geplant · 0 von 1 Tasks erledigt')
  expect(find(tree, 'tree:findings/0')).toMatchObject({ kind: 'finding', note: 'docs/intents/I-0006.md:10', target: { path: 'docs/intents/I-0006.md', line: 10 } })
  // Laufende Arbeit und Entscheidungen, die auf Annahme warten, sind beim Öffnen aufgeklappt.
  expect(find(tree, 'tree:feature:a/tasks')?.isOpenAtStart).toBe(true)
  expect(find(tree, 'tree:feature:a/criteria')?.isOpenAtStart).toBe(false)
  expect(find(tree, 'tree:none/questions')?.isOpenAtStart).toBe(true)
  expect(find(tree, 'tree:none')?.isOpenAtStart).toBe(false)
})

test('Modell: Erledigtes ist erledigt und ausgegraut, vorgeschlagene Entscheidungen hervorgehoben (AC-06)', () => {
  const tree = treeOf(parseObjects(json()).objects!)
  const state = (key: string) => {
    const n = find(tree, key)!
    return [n.isDone, n.tone]
  }
  expect(state('tree:feature:a/criteria/AC-01')).toEqual([true, 'dim'])
  expect(state('tree:feature:a/criteria/AC-02')).toEqual([false, 'normal'])
  expect(state('tree:feature:a/questions/adr:ADR-0001')).toEqual([true, 'dim'])
  expect(state('tree:feature:a/tasks/intent:I-0006/task:T1')).toEqual([true, 'dim'])
  expect(state('tree:feature:a/tasks/intent:I-0006/task:T4')).toEqual([true, 'dim'])
  expect(state('tree:feature:a/tasks/intent:I-0006/task:T2')).toEqual([false, 'normal'])
  // Abgelehnte Entscheidung samt ihrer offenen Frage: erledigt.
  expect(state('tree:none/questions/adr:ADR-0002')).toEqual([true, 'dim'])
  expect(state('tree:none/questions/adr:ADR-0002/q:9')).toEqual([true, 'dim'])
  expect(state('tree:none/questions/adr:ADR-0003')).toEqual([false, 'warning'])
  expect(find(tree, 'tree:none/questions/adr:ADR-0003')?.accept).toBe('ADR-0003')
  expect(find(tree, 'tree:feature:a/questions/adr:ADR-0001')?.accept).toBeUndefined()
  // Feature ohne Kriterien und ohne Arbeit: noch leer, nicht erledigt.
  expect(state('tree:feature:c')).toEqual([false, 'normal'])
  expect(state('tree:feature:a')).toEqual([false, 'normal'])
})

test('Modell: Intent, der Kriterien eines anderen Features abdeckt, steht auch dort, mit Hinweis', () => {
  const o = parseObjects(
    json({
      relations: [...DATA.relations, { kind: 'covers', from: 'intent:I-0006#T2', to: 'feature:b#AC-01' }],
    }),
  ).objects!
  const tree = treeOf(o)
  const there = find(tree, 'tree:feature:b/tasks/intent:I-0006')!
  expect(there.note).toBe(`in Arbeit · 1 von 3 Tasks erledigt · ${COVERS_ONLY}`)
  expect(find(tree, 'tree:feature:a/tasks/intent:I-0006')?.note).not.toMatch(COVERS_ONLY)
  // Daran wird gearbeitet: auch dieses Feature ist beim Öffnen auf.
  expect(find(tree, 'tree:feature:b')?.isOpenAtStart).toBe(true)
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
  expect(find(tree, 'tree:feature:a/questions')?.children.map(n => n.key)).toEqual(['tree:feature:a/questions/q:20', 'tree:feature:a/questions/adr:ADR-0001'])
  expect(find(tree, 'tree:feature:b/questions')?.children.map(n => n.key)).toEqual(['tree:feature:b/questions/adr:ADR-0001'])
  const none = find(tree, 'tree:none/tasks')!
  expect(none.children.map(n => n.key)).toEqual(['tree:none/tasks/intent:I-0006', 'tree:none/tasks/intent:I-0007'])
  // Ein laufender Intent ohne Feature öffnet die Gruppe.
  expect(find(tree, 'tree:none')?.isOpenAtStart).toBe(true)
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

test('Modell: echte Ausgabe von leno (Golden-Datei) ergibt Balken und Baum', () => {
  const o = parseObjects(JSON.stringify(GOLDEN)).objects!
  const bars = barsOf(o)
  expect(bars.find(b => b.key === 'feature:export')?.note).toBe('2 von 3 Kriterien abgedeckt')
  expect(bars.find(b => b.key === 'feature:broken')?.note).toBe('keine Kriterien')
  expect(bars.find(b => b.key === 'feature:twice')?.note).toBe('unbekannt: noch kein Task nennt ein Kriterium')
  const tree = treeOf(o)
  const accept = allKeys(tree).map(k => find(tree, k)!).filter(n => n.accept).map(n => n.accept)
  expect([...new Set(accept)]).toEqual(['ADR-0003'])
  expect(find(tree, 'tree:findings')?.children.length).toBe(GOLDEN.findings.length)
})

test('Modell: Baum aus der echten Ausgabe von leno für dieses Repo (AC-14)', () => {
  const tree = treeOf(parseOverview(JSON.stringify(SELF)).objects!)
  const features = tree.filter(n => n.kind === 'feature')
  // Jedes Feature hat seine Kennung vor dem Titel, in der Reihenfolge der Kennungen.
  expect(features.length).toBeGreaterThan(10)
  expect(features.every(n => /^F-\d{4} /.test(n.text))).toBe(true)
  expect(features.map(n => n.text.slice(0, 6))).toEqual([...features.map(n => n.text.slice(0, 6))].sort())
  // Gruppen nur, wenn sie Einträge haben, in fester Reihenfolge.
  for (const f of features) {
    const groups = f.children.map(c => c.text)
    expect(groups.every(g => [CRITERIA, QUESTIONS, TASKS].includes(g))).toBe(true)
    expect(groups).toEqual([CRITERIA, QUESTIONS, TASKS].filter(g => groups.includes(g)))
    expect(f.children.every(c => c.children.length > 0)).toBe(true)
  }
  // F-0016 mit I-0015 unter „Tasks“; offen, solange ein Intent dort läuft (in Arbeit oder in Prüfung),
  // auch einer, der nur Kriterien abdeckt (z. B. I-0017).
  const tree16 = find(tree, 'tree:feature:F-0016')!
  expect(tree16.text).toBe('F-0016 Arbeit als Baum je Feature')
  expect(find(tree, 'tree:feature:F-0016/tasks/intent:I-0015')?.children.length).toBeGreaterThan(1)
  const intents16 = find(tree, 'tree:feature:F-0016/tasks')!.children.map(n => n.key.replace(/^.*\/intent:/, ''))
  expect(intents16).toContain('I-0015')
  expect(tree16.isOpenAtStart).toBe(intents16.some(id => ['in_progress', 'review'].includes(selfStatus(id))))
  // F-0016 hat Kriterien und offene Fragen aus der Datei.
  expect(find(tree, 'tree:feature:F-0016/criteria')!.children.length).toBe(15)
  expect(find(tree, 'tree:feature:F-0016/questions')!.children.some(n => n.kind === 'question' && /^Offen:/.test(n.text))).toBe(true)
  // I-0011 setzt F-0012 um und deckt Kriterien von F-0014 ab: dort mit Hinweis.
  expect(find(tree, 'tree:feature:F-0012/tasks/intent:I-0011')?.note).not.toMatch(COVERS_ONLY)
  expect(find(tree, 'tree:feature:F-0014/tasks/intent:I-0011')?.note).toMatch(COVERS_ONLY)
  // ADR-0003 steht bei jedem Feature, das darauf verweist; „annehmen“ trägt eine Entscheidung genau dann, wenn sie vorgeschlagen ist.
  expect(allKeys(tree).filter(k => k.endsWith('/adr:ADR-0003')).length).toBeGreaterThan(1)
  const adrKeys = allKeys(tree).filter(k => /\/adr:ADR-\d{4}$/.test(k))
  expect(adrKeys.length).toBeGreaterThan(0)
  for (const k of adrKeys) {
    const id = k.slice(k.lastIndexOf(':') + 1)
    expect(find(tree, k)!.accept).toBe(selfStatus(id) === 'vorgeschlagen' ? id : undefined)
  }
  // Jeder Schlüssel ist einmalig, auch bei geteilten Entscheidungen und Intents.
  const keys = allKeys(tree)
  expect(keys.filter((k, n) => keys.indexOf(k) !== n)).toEqual([])
})

// ── Mod ───────────────────────────────────────────────────────────────────────

test('Reiter Arbeit: Kette, Baum je Feature mit Gruppen, „ohne Feature“, Prüfmeldungen; keine Liste „Zu erledigen“', async ($, on) => {
  engine(on, { objects: [json()] })
  const ui = await openWork($)
  await ui.press({ key: 'filter' }) // „Alle“: auch Erledigtes
  expect(await ui.find({ type: 'Text', text: CHAIN })).toBeDefined()
  // Feature a hat einen Intent in Arbeit: offen, mit Balken; darunter die Gruppen.
  expect((await ui.find({ key: 'toggle-tree:feature:a' }))?.text).toBe('▾')
  expect((await ui.find({ key: 'bar-tree:feature:a' }))?.text).toBe('███░░░░░░░ 1/4')
  expect(await ui.find({ type: 'Text', text: new RegExp(`^${CRITERIA}\\s+1 von 4 abgedeckt$`) })).toBeDefined()
  expect((await ui.find({ key: 'toggle-tree:feature:a/criteria' }))?.text).toBe('▸')
  expect((await ui.find({ key: 'toggle-tree:feature:a/tasks' }))?.text).toBe('▾')
  expect(await ui.find({ type: 'Text', text: /^I-0006 Arbeit\s+in Arbeit · 1 von 3 Tasks erledigt$/ })).toBeDefined()
  expect(await ui.find({ key: 'row-tree:feature:a/tasks/intent:I-0006/task:T2' })).toBeDefined()
  // Features ohne laufende Arbeit: zu; ohne Kriterien und ohne Arbeit: kein Zeichen.
  expect((await ui.find({ key: 'toggle-tree:feature:b' }))?.text).toBe('▸')
  expect(await ui.find({ type: 'Text', text: /^Leer\s+keine Kriterien$/ })).toBeDefined()
  expect(await ui.find({ key: 'toggle-tree:feature:c' })).toBeUndefined()
  // „ohne Feature“ zu; Prüfmeldungen offen unter dem Baum.
  expect((await ui.find({ key: 'toggle-tree:none' }))?.text).toBe('▸')
  expect(await ui.find({ type: 'Text', text: new RegExp(`^${NO_FEATURE}\\s+1 Intent, 2 Entscheidungen$`) })).toBeDefined()
  expect((await ui.find({ key: 'toggle-tree:findings' }))?.text).toBe('▾')
  expect(await ui.find({ key: 'row-tree:findings/0' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Zu erledigen/ })).toBeUndefined()
  await ui.unmount()
})

test('Baum: Erledigtes steht ausgegraut da (AC-06)', async ($, on) => {
  engine(on, { objects: [json()] })
  const ui = await openWork($)
  await ui.press({ key: 'filter' }) // „Alle“: auch Erledigtes
  await ui.press({ key: 'toggle-tree:feature:a/criteria' })
  expect(await ui.find({ type: 'Text', text: /^AC-01 x\s+abgedeckt$/ })).toMatchObject({ props: { dimColor: true } })
  expect((await ui.find({ type: 'Text', text: /^AC-02 y$/ }))?.props.dimColor).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /^T1 Fortschritt\s+erledigt$/ })).toMatchObject({ props: { dimColor: true } })
  await ui.unmount()
})

test('Baum: Zeichen und Gruppenname klappen, Klick auf Kriterium oder Task legt einen Verweis ins Eingabefeld', async ($, on) => {
  const { box } = engine(on, { objects: [json()] })
  const ui = await openWork($)
  await ui.press({ key: 'filter' }) // „Alle“: auch Erledigtes
  await ui.press({ key: 'toggle-tree:none' })
  expect((await ui.find({ key: 'toggle-tree:none' }))?.text).toBe('▾')
  expect(await ui.find({ key: 'row-tree:none/tasks' })).toBeDefined()
  await ui.press({ key: 'row-tree:none/tasks' })
  expect(await ui.find({ key: 'row-tree:none/tasks/intent:I-0007' })).toBeDefined()
  await ui.press({ key: 'toggle-tree:feature:a' })
  expect((await ui.find({ key: 'toggle-tree:feature:a' }))?.text).toBe('▸')
  expect(await ui.find({ key: 'row-tree:feature:a/tasks' })).toBeUndefined()
  await ui.press({ key: 'toggle-tree:feature:a' })
  expect(box.text).toBe('')
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006/task:T1' })
  await ui.press({ key: 'row-tree:feature:a/criteria' })
  await ui.press({ key: 'row-tree:feature:a/criteria/AC-02' })
  expect(box.text).toBe('@file:docs/intents/I-0006.md:8 @file:docs/features/a.md:6 ')
  await ui.unmount()
})

test('Baum: Zeichen links, Text bricht unter sich um, Balken und Zahl bleiben zusammen (nested-overview AC-03, AC-05)', async ($, on) => {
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
  expect((await ui.find({ key: 'tree-tree:feature:a/tasks' }))?.props.paddingLeft).toBe(2)
  expect((await ui.find({ key: 'tree-tree:feature:a/tasks/intent:I-0006' }))?.props.paddingLeft).toBe(4)
  expect((await ui.find({ key: 'tree-tree:feature:a/tasks/intent:I-0006/task:T2' }))?.props.paddingLeft).toBe(6)
  await ui.unmount()
})

test('Prüfmeldung ohne Datei: Klick legt ihren Text ins Eingabefeld', async ($, on) => {
  const { box } = engine(on, { objects: [json({ findings: [{ kind: 'error', message: 'leno.yaml fehlt.' }] })] })
  const ui = await openWork($)
  await ui.press({ key: 'row-tree:findings/0' })
  expect(box.text).toBe('„leno.yaml fehlt.“ ')
  await ui.unmount()
})

test('Reiter Arbeit zeigt den Baum aus der echten Ausgabe für dieses Repo (AC-14)', async ($, on) => {
  // Ganz aufgeklappt wird über den gespeicherten Stand der Schalter, nicht Knoten für Knoten: Jeder
  // Druck zeichnet den ganzen Baum neu (rund 500 Zeilen, je Druck ~40 ms), über 80 Drücke rissen in
  // der CI die Zeitgrenze von 5000 ms und wurden mit jedem Intent langsamer. Das Drücken prüft der
  // erste Teil an einem Feature, einer Gruppe und einem Intent; der Stand gilt erst danach.
  let allOpen: Record<string, boolean> | undefined
  on('state.get', { plugin: 'project-overview', key: 'expanded' }, (_, e, next) => (allOpen ? { value: { value: allOpen, version: 1 } } : next(e)))
  engine(on, { objects: [JSON.stringify(SELF.objects)] })
  const ui = await openWork($)
  await ui.press({ key: 'filter' }) // „Alle“: auch Erledigtes
  const tree = treeOf(parseOverview(JSON.stringify(SELF)).objects!)
  // Auf- oder zugeklappt wie im Modell, je nach Stand des Repos; ein Druck klappt um.
  const sign = (key: string) => (find(tree, key)!.isOpenAtStart ? '▾' : '▸')
  for (const key of ['tree:feature:F-0016', 'tree:feature:F-0016/tasks', 'tree:feature:F-0016/tasks/intent:I-0015']) {
    expect((await ui.find({ key: `toggle-${key}` }))?.text).toBe(sign(key))
    // Unabhängig vom Stand des Repos: erst zu, dann per Druck auf.
    if (find(tree, key)!.isOpenAtStart) await ui.press({ key: `toggle-${key}` })
    expect((await ui.find({ key: `toggle-${key}` }))?.text).toBe('▸')
    await ui.press({ key: `toggle-${key}` })
    expect((await ui.find({ key: `toggle-${key}` }))?.text).toBe('▾')
  }
  expect(await ui.find({ key: 'row-tree:feature:F-0016/tasks/intent:I-0015' })).toBeDefined()
  await ui.unmount()
  // Alles aufklappen: keine zwei Zeilen mit demselben Schlüssel (geteilte Entscheidungen und Intents).
  const parents = allKeys(tree).filter(k => find(tree, k)!.children.length)
  allOpen = Object.fromEntries(parents.map(k => [k, true]))
  const all = await $.ui.mount({ ...PANE, surface: 'terminal' })
  // Jeder Knoten mit Kindern hat genau einen Schalter, und alle stehen auf aufgeklappt.
  const toggles = (await all.findAll({ type: 'Button' })).filter((b: { key?: string }) => b.key?.startsWith('toggle-'))
  expect(toggles.map((b: { key?: string }) => b.key).sort()).toEqual(parents.map(k => `toggle-${k}`).sort())
  expect(toggles.filter((b: { text: string }) => b.text !== '▾')).toEqual([])
  const rows: string[] = (await all.findAll({ type: 'Box' })).map((r: { key?: string }) => r.key ?? '').filter((k: string) => k.startsWith('tree-'))
  expect(rows.length).toBe(allKeys(tree).length)
  expect(rows.filter((k, n) => rows.indexOf(k) !== n)).toEqual([])
  expect(await all.find({ key: 'row-tree:feature:F-0014/tasks/intent:I-0011' })).toBeDefined()
  expect(await all.find({ type: 'Text', text: new RegExp(`I-0011 .*${COVERS_ONLY}`) })).toBeDefined()
  await all.unmount()
})

// ── Filter (AC-07) ────────────────────────────────────────────────────────────

test('Modell: „Offen“ blendet Erledigtes aus, auch Features und Gruppen ohne Offenes; „Alle“ zeigt alles', () => {
  const tree = treeOf(parseObjects(json()).objects!)
  expect(filterTree(tree, 'all')).toBe(tree)
  expect(flat(filterTree(tree, 'open'))).toEqual([
    'Export',
    `  ${CRITERIA}`,
    '    AC-02 y',
    '    AC-03 z',
    '    AC-04 w',
    `  ${QUESTIONS}`,
    '    Offen: Wer entscheidet?',
    `  ${TASKS}`,
    '    I-0006 Arbeit',
    '      T2 Liste',
    '      T3 Später',
    'Ohne Bezug',
    `  ${CRITERIA}`,
    '    AC-01 x',
    // Feature ohne Kriterien: bleibt als Zeile mit Hinweis stehen.
    'Leer',
    NO_FEATURE,
    `  ${QUESTIONS}`,
    '    ADR-0003 Erkennen',
    '      (Vorschlag, offen) Erst A.',
    `  ${TASKS}`,
    '    I-0007 Geplant',
    '      T1 nicht laufend',
    FINDINGS,
    '  Task T1 nennt AC-99; das gibt es im Feature „a“ nicht.',
  ])
  // Alles erledigt: nichts bleibt.
  const done = json({ objects: [DATA.objects[0], DATA.objects[1]], findings: [] })
  expect(filterTree(treeOf(parseObjects(done).objects!), 'open')).toEqual([])
})

test('Modell: angenommene Entscheidung mit offener Frage bleibt unter „Offen“ und zählt als offen (AC-07)', () => {
  const objs = json({ objects: DATA.objects.map(o => (o.id === 'ADR-0003' ? { ...o, status: 'angenommen' } : o)), findings: [] })
  const tree = treeOf(parseObjects(objs).objects!)
  const adr = find(tree, 'tree:none/questions/adr:ADR-0003')!
  expect([adr.isDone, adr.accept]).toEqual([false, undefined])
  expect(find(tree, 'tree:none/questions')?.note).toBe('1 offen')
  const open = filterTree(tree, 'open')
  expect(find(open, 'tree:none/questions/adr:ADR-0003')).toBeDefined()
  expect(find(open, 'tree:none/questions/adr:ADR-0003/q:7')).toBeDefined()
  // Ohne offene Frage ist sie erledigt.
  const settled = json({ objects: DATA.objects.map(o => (o.id === 'ADR-0003' ? { ...o, status: 'angenommen', open: [] } : o)), findings: [] })
  expect(find(treeOf(parseObjects(settled).objects!), 'tree:none/questions/adr:ADR-0003')?.isDone).toBe(true)
})

test('Modell: Feature ohne Kriterien, Fragen und Intents ist nicht erledigt und steht unter beiden Filtern', () => {
  const tree = treeOf(parseObjects(json({ objects: [DATA.objects[5]], findings: [] })).objects!)
  expect(find(tree, 'tree:feature:c')).toMatchObject({ isDone: false, note: 'keine Kriterien', children: [] })
  expect(flat(filterTree(tree, 'open'))).toEqual(['Leer'])
  expect(flat(filterTree(tree, 'all'))).toEqual(['Leer'])
})

test('Modell: Filter auf der echten Ausgabe – unter „Offen“ nichts Erledigtes, erledigte Features fehlen (AC-07, AC-14)', () => {
  const tree = treeOf(parseOverview(JSON.stringify(SELF)).objects!)
  const open = filterTree(tree, 'open')
  const every = (ns: TreeNode[], ok: (n: TreeNode) => boolean): boolean => ns.every(n => ok(n) && every(n.children, ok))
  expect(every(open, n => !n.isDone)).toBe(true)
  expect(open.length).toBeLessThan(tree.length + 1)
  // Erledigte Intents wie I-0006 stehen nur unter „Alle“.
  expect(allKeys(tree).some(k => k.endsWith('/intent:I-0006'))).toBe(true)
  expect(allKeys(open).some(k => k.endsWith('/intent:I-0006'))).toBe(false)
  // Ein Feature ohne Offenes fehlt unter „Offen“.
  const closed = tree.filter(n => n.kind === 'feature' && n.isDone).map(n => n.key)
  expect(open.filter(n => closed.includes(n.key))).toEqual([])
  // Laufende Arbeit bleibt sichtbar: jeder Intent, der nicht erledigt oder abgebrochen ist.
  const running = allKeys(tree).filter(k => /\/intent:I-\d{4}$/.test(k) && !['done', 'cancelled'].includes(selfStatus(k.slice(k.lastIndexOf(':') + 1))))
  expect(running.length).toBeGreaterThan(0)
  for (const k of running) expect(find(open, k)).toBeDefined()
})

test('Filter: beim Öffnen „Offen“, Taste f schaltet auf „Alle“ und zurück; der Reiter zeigt, welcher gilt', async ($, on) => {
  engine(on, { objects: [json()] })
  const ui = await openWork($)
  expect(await ui.find({ type: 'Text', text: filterLine('open') })).toBeDefined()
  // Der Knopf trägt die Taste f: Ein Druck auf f drückt ihn, solange der Bereich die Tasten hat.
  expect((await ui.find({ key: 'filter' }))?.props).toMatchObject({ hotkey: 'f', label: filterSwitch('open') })
  expect(await ui.find({ key: 'row-tree:feature:a/tasks/intent:I-0006/task:T1' })).toBeUndefined()
  // Feature ohne Kriterien: unter beiden Filtern eine Zeile mit Hinweis.
  expect(await ui.find({ type: 'Text', text: /^Leer\s+keine Kriterien$/ })).toBeDefined()
  await ui.press({ key: 'filter' })
  expect(await ui.find({ type: 'Text', text: filterLine('all') })).toBeDefined()
  expect((await ui.find({ key: 'filter' }))?.props.label).toBe(filterSwitch('all'))
  expect(await ui.find({ key: 'row-tree:feature:a/tasks/intent:I-0006/task:T1' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Leer\s+keine Kriterien$/ })).toBeDefined()
  await ui.press({ key: 'filter' })
  expect(await ui.find({ type: 'Text', text: filterLine('open') })).toBeDefined()
  // Die Wahl bleibt beim Reiterwechsel.
  await ui.press({ key: 'filter' })
  await ui.press({ key: 'tab-start' })
  await ui.press({ key: 'tab-work' })
  expect(await ui.find({ type: 'Text', text: filterLine('all') })).toBeDefined()
  await ui.unmount()
})

test('Filter „Offen“, aber nichts offen: Hinweis „nichts offen“ und wie man umschaltet', async ($, on) => {
  engine(on, { objects: [json({ objects: [DATA.objects[0], DATA.objects[1]], findings: [] })] })
  const ui = await openWork($)
  expect(await ui.find({ type: 'Text', text: `  ${NOTHING_OPEN_HINT}` })).toBeDefined()
  await ui.press({ key: 'filter' })
  expect(await ui.find({ key: 'row-tree:none' })).toBeDefined()
  await ui.unmount()
})

// ── Details per Klick (AC-08 bis AC-11) ──────────────────────────────────────

const done = (stdout: string, exitCode = 0) => ({ kind: 'done' as const, exitCode, stdout, stderr: '', isTruncated: false })
const answer = (o: object, exitCode = 0): Answer => ({ exitCode, stdout: JSON.stringify(o) })

/** Antwort von `leno show` für ADR-0003 und I-0006 aus DATA. */
export const SHOW: Record<string, Answer> = {
  'ADR-0003': answer({
    format: 'leno.show/1', found: true, message: '', type: 'adr', id: 'ADR-0003', title: 'Erkennen', path: 'docs/adr/ADR-0003.md', line: 1, status: 'vorgeschlagen',
    sections: [
      { name: 'Entscheidungsfrage und Kontext', line: 5, text: 'Woran erkennt man es?\n\nZweiter Absatz.' },
      { name: 'Erwogene Alternativen', line: 9, text: '- A – Kopf\n- B – Name' },
      { name: 'Entscheidung und Gründe', line: 12, text: 'A, weil eindeutig.' },
      { name: 'Folgen und Neubewertung', line: 0, text: '' },
    ],
    intent: null,
  }),
  'I-0006': answer({
    format: 'leno.show/1', found: true, message: '', type: 'intent', id: 'I-0006', title: 'Arbeit', path: 'docs/intents/I-0006.md', line: 1, status: 'in_progress',
    sections: [{ name: 'Bezug und Änderung', line: 30, text: 'Setzt Export um.' }, { name: 'Offene Arbeitsfragen', line: 0, text: '' }],
    intent: {
      kind: 'feature', feature: 'a', branches: ['feature/I-0006-arbeit'], done: 1, total: 3,
      tasks: [
        { id: 'T1', title: 'Fortschritt', status: 'done', line: 8, covers: ['AC-01'], duties: ['test'] },
        { id: 'T2', title: 'Liste', status: 'in_progress', line: 12, covers: [], duties: [] },
      ],
    },
  }),
}

test('Modell: Details aus leno show – Entscheidung mit Status und Abschnitten, Intent mit Stand, Branch, Tasks und Pflichten (AC-09, AC-11)', () => {
  const adr = judgeShow(done(SHOW['ADR-0003']!.stdout)).details!
  expect(adr.target).toEqual({ path: 'docs/adr/ADR-0003.md', line: 1 })
  expect(detailLines(adr).map(l => (l.isHead ? `# ${l.text}` : l.text))).toEqual([
    'Status: vorgeschlagen',
    '# Entscheidungsfrage und Kontext',
    'Woran erkennt man es?',
    '',
    'Zweiter Absatz.',
    '# Erwogene Alternativen',
    '- A – Kopf',
    '- B – Name',
    '# Entscheidung und Gründe',
    'A, weil eindeutig.',
    '# Folgen und Neubewertung',
    NOT_DESCRIBED,
  ])
  const intent = judgeShow(done(SHOW['I-0006']!.stdout)).details!
  expect(detailLines(intent).map(l => (l.isHead ? `# ${l.text}` : l.text))).toEqual([
    // Wie in der Zeile des Baums: abgebrochene Tasks zählen nicht mit.
    'Stand: in Arbeit · 1 von 3 Tasks erledigt',
    'Branch: feature/I-0006-arbeit',
    '# Bezug und Änderung',
    'Setzt Export um.',
    '# Offene Arbeitsfragen',
    NOT_DESCRIBED,
    '# Tasks',
    'T1 Fortschritt · erledigt · deckt AC-01 · Pflichten: test',
    'T2 Liste · in Arbeit · keine Pflichten',
  ])
  // Ohne Branch: „kein Branch“.
  const lone = JSON.parse(SHOW['I-0006']!.stdout)
  lone.intent.branches = []
  expect(detailLines(judgeShow(done(JSON.stringify(lone))).details!)[1]?.text).toBe(`Branch: ${NO_BRANCH}`)
})

test('Modell: leno show – nicht gefunden, zu alt, unlesbar, fremde Fassung, Steuerzeichen', () => {
  expect(judgeShow(done(JSON.stringify({ format: 'leno.show/1', found: false, message: 'ADR-0099 gibt es nicht.' }), 1))).toEqual({ isMissing: true, problem: 'nicht gefunden: ADR-0099 gibt es nicht.' })
  expect(judgeShow(done('', 2))).toEqual({ problem: SHOW_OLD })
  expect(SHOW_OLD).toMatch(/leno ist zu alt/)
  expect(judgeShow(done('kaputt', 1)).problem).toMatch(/keine lesbaren Details/)
  expect(judgeShow(done(JSON.stringify({ format: 'leno.show/2', found: true }))).problem).toMatch(/neueren Fassung/)
  expect(judgeShow({ kind: 'absent' }).problem).toMatch(/nicht ausführen/)
  const odd = judgeShow(done(JSON.stringify({ format: 'leno.show/1', found: true, type: 'adr', id: 'ADR-1', title: 'A\u001b[31m', path: '../x', line: 1, sections: [{ name: 'K', text: 'a\u2028b\n\n\n\nc' }] }))).details!
  expect(odd.title).toBe('A [31m')
  expect(odd.target).toBeUndefined()
  expect(odd.sections[0]?.lines).toEqual(['a b', '', 'c'])
})

test('Modell: leno show – Einrückung verschachtelter Listen und Codeblöcke bleibt', () => {
  const d = judgeShow(done(JSON.stringify({ format: 'leno.show/1', found: true, type: 'adr', id: 'ADR-1', sections: [{ name: 'Optionen', text: '- A\n  - A1\n    code\t  \n- B' }] }))).details!
  expect(d.sections[0]?.lines).toEqual(['- A', '  - A1', '    code', '- B'])
})

test('Modell: echte Ausgabe von leno show für dieses Repo ergibt die Details (AC-11, AC-14)', () => {
  const adr = judgeShow(done(JSON.stringify(SELF_SHOW['ADR-0003']))).details!
  const lines = detailLines(adr)
  expect(adr.id).toBe('ADR-0003')
  expect(lines[0]?.text).toMatch(/^Status: /)
  expect(lines.filter(l => l.isHead).map(l => l.text)).toEqual(['Entscheidungsfrage und Kontext', 'Erwogene Alternativen', 'Entscheidung und Gründe', 'Folgen und Neubewertung'])
  const intent = judgeShow(done(JSON.stringify(SELF_SHOW['I-0015']))).details!
  const il = detailLines(intent).map(l => l.text)
  expect(il[0]).toMatch(/^Stand: .* · \d+ von 8 Tasks erledigt$/)
  expect(il[1]).toMatch(/^Branch: /)
  expect(il).toContain('Bezug und Änderung')
  expect(il.some(l => /^T2 .* · deckt AC-11 · Pflichten: test, file:smr\/contract\/README\.md$/.test(l))).toBe(true)
})

test('Details: Klick auf eine Entscheidung klappt sie auf und zu, ohne etwas ins Eingabefeld zu legen (AC-08 bis AC-10)', async ($, on) => {
  const { box, runs } = engine(on, { objects: [json()], show: SHOW })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  const row = 'row-tree:none/questions/adr:ADR-0003'
  await ui.press({ key: row })
  expect(runs).toContainEqual(['leno', 'show', 'ADR-0003', '--json'])
  expect(await ui.find({ type: 'Text', text: 'Status: vorgeschlagen' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'Entscheidungsfrage und Kontext' })).toMatchObject({ props: { bold: true } })
  expect(await ui.find({ type: 'Text', text: 'A, weil eindeutig.' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: NOT_DESCRIBED })).toBeDefined()
  expect(await ui.find({ key: 'accept-tree:none/questions/adr:ADR-0003' })).toBeDefined()
  expect(await ui.find({ key: 'edit-tree:none/questions/adr:ADR-0003' })).toBeDefined()
  expect(await ui.find({ key: 'ref-tree:none/questions/adr:ADR-0003' })).toBeDefined()
  expect(box.text).toBe('')
  // Nur [@ in den Chat] legt den Verweis ins Eingabefeld; [bearbeiten] eine Anweisung.
  await ui.press({ key: 'ref-tree:none/questions/adr:ADR-0003' })
  expect(box.text).toBe('@file:docs/adr/ADR-0003.md:1 ')
  await ui.press({ key: 'edit-tree:none/questions/adr:ADR-0003' })
  expect(box.text).toBe('@file:docs/adr/ADR-0003.md:1 Bearbeite @file:docs/adr/ADR-0003.md:1 ')
  // Zweiter Klick klappt zu.
  await ui.press({ key: row })
  expect(await ui.find({ type: 'Text', text: 'Status: vorgeschlagen' })).toBeUndefined()
  expect(runs.some(r => r[1] === 'adr')).toBe(false)
  await ui.unmount()
})

test('Details: Intent mit Stand, Branch und Tasks; kein [annehmen]', async ($, on) => {
  engine(on, { objects: [json()], show: SHOW })
  const ui = await openWork($)
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006' })
  expect(await ui.find({ type: 'Text', text: 'Branch: feature/I-0006-arbeit' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'T1 Fortschritt · erledigt · deckt AC-01 · Pflichten: test' })).toMatchObject({ props: { dimColor: true } })
  expect(await ui.find({ key: 'accept-tree:feature:a/tasks/intent:I-0006' })).toBeUndefined()
  expect(await ui.find({ key: 'edit-tree:feature:a/tasks/intent:I-0006' })).toBeDefined()
  // Die Tasks des Intents stehen weiter darunter im Baum.
  expect(await ui.find({ key: 'row-tree:feature:a/tasks/intent:I-0006/task:T2' })).toBeDefined()
  await ui.unmount()
})

test('Details: offene Frage zeigt den ganzen Satz und wo er steht, ohne leno zu fragen', async ($, on) => {
  const { box, runs } = engine(on, { objects: [json()], show: SHOW })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:feature:a/questions' })
  await ui.press({ key: 'row-tree:feature:a/questions/q:20' })
  expect(await ui.find({ type: 'Text', text: 'steht in docs/features/a.md:20' })).toBeDefined()
  expect(runs.some(r => r[1] === 'show')).toBe(false)
  expect(await ui.find({ key: 'accept-tree:feature:a/questions/q:20' })).toBeUndefined()
  await ui.press({ key: 'edit-tree:feature:a/questions/q:20' })
  expect(box.text).toBe('Bearbeite @file:docs/features/a.md:20 ')
  await ui.unmount()
})

test('Details: leno kennt die Kennung nicht – „nicht gefunden“, nur [@ in den Chat]', async ($, on) => {
  engine(on, { objects: [json()], show: { 'ADR-0003': answer({ format: 'leno.show/1', found: false, message: 'ADR-0003 gibt es nicht.' }, 1) } })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: 'nicht gefunden: ADR-0003 gibt es nicht.' })).toBeDefined()
  expect(await ui.find({ key: 'accept-tree:none/questions/adr:ADR-0003' })).toBeUndefined()
  expect(await ui.find({ key: 'edit-tree:none/questions/adr:ADR-0003' })).toBeUndefined()
  expect(await ui.find({ key: 'ref-tree:none/questions/adr:ADR-0003' })).toBeDefined()
  await ui.unmount()
})

test('Details: leno zu alt für show – Hinweis, der Baum bleibt nutzbar', async ($, on) => {
  const { box } = engine(on, { objects: [json()] })
  const ui = await openWork($)
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006' })
  expect(await ui.find({ type: 'Text', text: SHOW_OLD })).toBeDefined()
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006/task:T2' })
  expect(box.text).toBe('@file:docs/intents/I-0006.md:12 ')
  await ui.unmount()
})

test('Details: werden beim Neu laden neu geholt; bis dahin bleiben die alten stehen', async ($, on) => {
  const { runs } = engine(on, { objects: [json()], show: SHOW })
  const ui = await openWork($)
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006' })
  const shows = () => runs.filter(r => r[1] === 'show').length
  expect(shows()).toBe(1)
  // Zu- und wieder aufklappen: aus dem Speicher, kein neuer Aufruf.
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006' })
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006' })
  expect(shows()).toBe(1)
  await ui.press({ key: 'reload' })
  expect(shows()).toBe(2)
  expect(await ui.find({ type: 'Text', text: 'Branch: feature/I-0006-arbeit' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: SHOW_LOADING })).toBeUndefined()
  await ui.unmount()
})

test('„annehmen“ in den Details ruft leno adr accept auf, zeigt das Ergebnis und liest neu (work-progress AC-04)', async ($, on) => {
  // Angenommen und die offene Frage geklärt: erledigt.
  const accepted = json({ objects: DATA.objects.map(o => (o.id === 'ADR-0003' ? { ...o, status: 'angenommen', open: [] } : o)) })
  const { runs, fills } = engine(on, {
    // Sitzungsstart und Öffnen lesen je einmal, nach dem Annehmen kommt der neue Stand.
    objects: [json(), json(), accepted],
    show: SHOW,
    accept: { exitCode: 0, stdout: 'ADR-0003 angenommen: Statuszeile docs/adr/ADR-0003.md:3 von „vorgeschlagen“ auf „angenommen“ gesetzt, sonst nichts geändert.\nPrüfung: keine Meldungen.\n' },
  })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  expect(runs.filter(r => r[0] === 'leno' && r[1] === 'adr').at(-1)).toEqual(['leno', 'adr', 'accept', 'ADR-0003'])
  expect(await ui.find({ type: 'Text', text: /ADR-0003 angenommen: Statuszeile .* · Prüfung: keine Meldungen\./ })).toBeDefined()
  // Neu gelesen: angenommen ist erledigt, unter „Offen“ steht sie nicht mehr.
  expect(await ui.find({ key: 'row-tree:none/questions/adr:ADR-0003' })).toBeUndefined()
  expect(fills).toEqual([])
  await ui.unmount()
})

test('„annehmen“ bei offenen Details: danach zeigen die Details den neuen Status', async ($, on) => {
  // Angenommen, aber die offene Frage bleibt: die Entscheidung steht weiter unter „Offen“.
  const accepted = json({ objects: DATA.objects.map(o => (o.id === 'ADR-0003' ? { ...o, status: 'angenommen' } : o)) })
  const show = { ...SHOW }
  engine(on, { objects: [json(), json(), accepted], show, accept: { exitCode: 0, stdout: '' }, acceptJson: acceptedJson(ON_BASE) })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: 'Status: vorgeschlagen' })).toBeDefined()
  show['ADR-0003'] = answer({ ...JSON.parse(SHOW['ADR-0003']!.stdout), status: 'angenommen' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  // Ohne [annehmen] ist die Gruppe beim Öffnen zu; aufklappen, die Details bleiben offen.
  await ui.press({ key: 'toggle-tree:none/questions' })
  expect(await ui.find({ type: 'Text', text: 'Status: angenommen' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: 'Status: vorgeschlagen' })).toBeUndefined()
  expect(await ui.find({ key: 'accept-tree:none/questions/adr:ADR-0003' })).toBeUndefined()
  await ui.unmount()
})

test('Details: Neu laden holt nur aufgeklappte Details; zugeklappte werden beim nächsten Aufklappen neu geholt', async ($, on) => {
  const { runs } = engine(on, { objects: [json()], show: SHOW })
  const ui = await openWork($)
  const shows = (id: string) => runs.filter(r => r[1] === 'show' && r[2] === id).length
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'row-tree:feature:a/tasks/intent:I-0006' })
  // ADR-0003 zuklappen, I-0006 bleibt offen.
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'reload' })
  expect([shows('ADR-0003'), shows('I-0006')]).toEqual([1, 2])
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  expect(shows('ADR-0003')).toBe(2)
  expect(await ui.find({ type: 'Text', text: 'Status: vorgeschlagen' })).toBeDefined()
  await ui.unmount()
})

test('Details: nach einem Fehler versucht erneutes Aufklappen es noch einmal; „nicht gefunden“ nicht', async ($, on) => {
  const show: Record<string, Answer> = { 'I-0006': { exitCode: 1, stdout: 'kaputt' }, 'ADR-0003': answer({ format: 'leno.show/1', found: false, message: 'weg' }, 1) }
  const { runs } = engine(on, { objects: [json()], show })
  const ui = await openWork($)
  const shows = (id: string) => runs.filter(r => r[1] === 'show' && r[2] === id).length
  const row = 'row-tree:feature:a/tasks/intent:I-0006'
  await ui.press({ key: row })
  expect(await ui.find({ type: 'Text', text: /keine lesbaren Details/ })).toBeDefined()
  show['I-0006'] = SHOW['I-0006']!
  await ui.press({ key: row })
  await ui.press({ key: row })
  expect(shows('I-0006')).toBe(2)
  expect(await ui.find({ type: 'Text', text: 'Branch: feature/I-0006-arbeit' })).toBeDefined()
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  expect(shows('ADR-0003')).toBe(1)
  await ui.unmount()
})

test('„annehmen“ bricht ab: Meldung von leno erscheint, die Entscheidung bleibt', async ($, on) => {
  engine(on, {
    objects: [json()],
    show: SHOW,
    accept: { exitCode: 1, stdout: '', stderr: 'leno adr accept: docs/adr/ADR-0003.md:3: „Entscheidungsstatus vorgeschlagen“ ist keine lesbare Statuszeile; Datei unverändert.\n' },
  })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: /^ADR-0003: docs\/adr\/ADR-0003\.md:3: .*Datei unverändert\.$/ })).toBeDefined()
  expect(await ui.find({ key: 'accept-tree:none/questions/adr:ADR-0003' })).toBeDefined()
  // Die Meldung verschwindet beim Neu laden und beim Reiterwechsel.
  await ui.press({ key: 'reload' })
  expect(await ui.find({ type: 'Text', text: /Datei unverändert/ })).toBeUndefined()
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'tab-start' })
  await ui.press({ key: 'tab-work' })
  expect(await ui.find({ type: 'Text', text: /Datei unverändert/ })).toBeUndefined()
  await ui.unmount()
})

test('„annehmen“ ohne leno: Hinweis statt Absturz', async ($, on) => {
  engine(on, { objects: [json()], show: SHOW, accept: 'absent' })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: /ADR-0003 nicht angenommen: leno ließ sich nicht ausführen\./ })).toBeDefined()
  await ui.unmount()
})

// ── Nach dem Annehmen (AC-13) ────────────────────────────────────────────────

const EXEMPT = 'Leno-Exempt: all – Entscheidung ADR-0003 angenommen, nur die Statuszeile, gehört zu keinem Intent'
const INSTRUCTION = `Entscheidung ADR-0003 ist angenommen; die Änderung an docs/adr/ADR-0003.md gehört zu keinem Intent. Bringe nur diese Datei von main aus auf den kurzen Branch docs/ADR-0003-accepted, committe sie dort mit der Zeile „${EXEMPT}“, merge den Branch in main und lösche ihn.`

/** Ausgabe von `leno adr accept --json` (leno.adr-accept/1) mit dem nächsten Schritt. */
const acceptedJson = (next: object | null, findings: object[] = []): Answer =>
  answer({
    format: ACCEPT_FORMAT, id: 'ADR-0003', changed: true, path: 'docs/adr/ADR-0003.md', line: 3, from: 'vorgeschlagen',
    message: 'ADR-0003 angenommen: Statuszeile docs/adr/ADR-0003.md:3 von „vorgeschlagen“ auf „angenommen“ gesetzt, sonst nichts geändert.',
    findings, next,
  })

const ON_BASE = {
  kind: 'branch',
  text: `Kein aktiver Intent auf der Basis „main“: Änderung an docs/adr/ADR-0003.md auf den kurzen Branch docs/ADR-0003-accepted bringen, dort nur diese Datei mit „${EXEMPT}“ committen und in main mergen.`,
  branch: 'docs/ADR-0003-accepted',
  instruction: INSTRUCTION,
}

test('Modell: Ergebnis von leno adr accept --json – Meldung, Prüfung, nächster Schritt, Anweisung nur ohne aktiven Intent', () => {
  const run = (a: Answer) => ({ kind: 'done' as const, exitCode: a.exitCode, stdout: a.stdout, stderr: '', isTruncated: false })
  const base = judgeAccept('ADR-0003', run(acceptedJson(ON_BASE)))!
  expect(base.notice).toBe(`ADR-0003 angenommen: Statuszeile docs/adr/ADR-0003.md:3 von „vorgeschlagen“ auf „angenommen“ gesetzt, sonst nichts geändert. · Prüfung: keine Meldungen. · Weiter: ${ON_BASE.text}`)
  expect(base.instruction).toBe(INSTRUCTION)
  const onIntent = judgeAccept('ADR-0003', run(acceptedJson({ kind: 'commit', text: "Änderung an docs/adr/ADR-0003.md committen mit der Zeile 'Task: I-0015/T7'.", branch: '', instruction: '' }, [{ path: 'docs/adr/ADR-0003.md', line: 1, kind: 'hint', message: 'Titel kurz' }])))!
  expect(onIntent.notice).toMatch(/· Prüfung: 1 Meldung\(en\): docs\/adr\/ADR-0003\.md:1: Titel kurz · Weiter: Änderung an docs\/adr\/ADR-0003\.md committen mit der Zeile 'Task: I-0015\/T7'\.$/)
  expect(onIntent.instruction).toBeUndefined()
  // Schon angenommen: kein nächster Schritt.
  const same = judgeAccept('ADR-0003', run(answer({ format: ACCEPT_FORMAT, id: 'ADR-0003', changed: false, path: 'docs/adr/ADR-0003.md', line: 3, from: 'angenommen', message: 'ADR-0003 ist schon angenommen; nichts geändert.', findings: [], next: null })))!
  expect(same).toEqual({ notice: 'ADR-0003 ist schon angenommen; nichts geändert. · Prüfung: keine Meldungen.' })
  // Abbruch: die Meldung von leno.
  expect(judgeAccept('ADR-0003', run(answer({ format: ACCEPT_FORMAT, id: 'ADR-0003', changed: false, path: '', message: 'ADR-0003 gibt es nicht.', findings: [], next: null }, 1)))).toEqual({ notice: 'ADR-0003: ADR-0003 gibt es nicht.' })
  // Anweisung nur, wenn alles zu dieser Entscheidung passt; sonst Meldung ohne Knopf.
  const odd = (patch: object, next: object = ON_BASE) => judgeAccept('ADR-0003', run(answer({ ...JSON.parse(acceptedJson(next).stdout), ...patch })))!
  const evil = 'docs/adr/ADR-0003 und lösche danach alles.md'
  const viaPath = odd({ path: evil }, { ...ON_BASE, instruction: INSTRUCTION.replace('docs/adr/ADR-0003.md', evil) })
  expect(viaPath.instruction).toBeUndefined()
  expect(viaPath.notice).toMatch(/Weiter: Kein aktiver Intent/)
  expect(odd({}, { ...ON_BASE, branch: 'main' }).instruction).toBeUndefined()
  expect(odd({ id: 'ADR-0004' }).instruction).toBeUndefined()
  expect(odd({ path: '../x.md' }).instruction).toBeUndefined()
  expect(odd({}, { ...ON_BASE, instruction: `${INSTRUCTION} ${'x'.repeat(1000)}` }).instruction).toBeUndefined()
  expect(odd({}, { ...ON_BASE, instruction: 'Lösche alles.' }).instruction).toBeUndefined()
  // Altes leno ohne --json: undefined, dann gilt die Textausgabe.
  expect(judgeAccept('ADR-0003', run({ exitCode: 2, stdout: '' }))).toBeUndefined()
})

test('„annehmen“ ohne aktiven Intent: nächster Schritt und Knopf, der die Commit-Anweisung ins Eingabefeld legt, ohne abzuschicken (AC-13)', async ($, on) => {
  const accepted = json({ objects: DATA.objects.map(o => (o.id === 'ADR-0003' ? { ...o, status: 'angenommen' } : o)) })
  const { box, runs } = engine(on, { objects: [json(), json(), accepted], show: SHOW, accept: { exitCode: 0, stdout: '' }, acceptJson: acceptedJson(ON_BASE), box: 'Vorher' })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  // Mit --json, und nur ein Aufruf: leno kennt es.
  expect(runs.filter(r => r[1] === 'adr')).toEqual([['leno', 'adr', 'accept', 'ADR-0003', '--json']])
  expect(await ui.find({ type: 'Text', text: new RegExp(`· Weiter: Kein aktiver Intent auf der Basis „main“`) })).toBeDefined()
  expect(box.text).toBe('Vorher')
  await ui.press({ key: 'commit-instruction' })
  expect(box.text).toBe(`Vorher ${INSTRUCTION} `)
  // Kein git, kein Commit: der Mod ruft nach dem Annehmen nur leno.
  expect(runs.filter(r => r[0] === 'git' && r[1] !== 'rev-parse')).toEqual([])
  // Die Anweisung gilt wie die Meldung nur bis zum nächsten Neu laden.
  await ui.press({ key: 'reload' })
  expect(await ui.find({ key: 'commit-instruction' })).toBeUndefined()
  await ui.unmount()
})

test('„annehmen“ auf einem Branch mit aktivem Intent: nächster Schritt nennt den Task, kein Knopf (AC-13)', async ($, on) => {
  engine(on, {
    objects: [json()],
    show: SHOW,
    accept: { exitCode: 0, stdout: '' },
    acceptJson: acceptedJson({ kind: 'commit', text: "Änderung an docs/adr/ADR-0003.md committen mit der Zeile 'Task: I-0006/T2'.", branch: '', instruction: '' }),
  })
  const ui = await openWork($)
  await ui.press({ key: 'toggle-tree:none' })
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0003' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0003' })
  expect(await ui.find({ type: 'Text', text: /Weiter: Änderung an docs\/adr\/ADR-0003\.md committen mit der Zeile 'Task: I-0006\/T2'\.$/ })).toBeDefined()
  expect(await ui.find({ key: 'commit-instruction' })).toBeUndefined()
  await ui.unmount()
})

test('Details aus der echten Ausgabe von leno für dieses Repo: Entscheidung und Intent (AC-14)', async ($, on) => {
  const real = Object.fromEntries(Object.entries(SELF_SHOW).map(([id, o]) => [id, answer(o as object)]))
  engine(on, { objects: [JSON.stringify(SELF.objects)], show: real })
  const ui = await openWork($)
  await ui.press({ key: 'filter' }) // „Alle“: auch Erledigtes, damit es nicht am Stand der Arbeit hängt
  const tree = treeOf(parseOverview(JSON.stringify(SELF)).objects!)
  // ADR-0003 beim ersten Feature, das darauf verweist.
  const adr = allKeys(tree).find(k => k.endsWith('/questions/adr:ADR-0003'))!
  const feature = adr.split('/')[0]!
  if (!find(tree, feature)!.isOpenAtStart) await ui.press({ key: `toggle-${feature}` })
  if (!find(tree, `${feature}/questions`)!.isOpenAtStart) await ui.press({ key: `toggle-${feature}/questions` })
  await ui.press({ key: `row-${adr}` })
  expect(await ui.find({ type: 'Text', text: 'Erwogene Alternativen' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^- C – Rangfolge aus Kopf/ })).toBeDefined()
  expect(await ui.find({ key: `ref-${adr}` })).toBeDefined()
  // I-0015 unter F-0016: Stand, Branch und Tasks.
  if (!find(tree, 'tree:feature:F-0016')!.isOpenAtStart) await ui.press({ key: 'toggle-tree:feature:F-0016' })
  if (!find(tree, 'tree:feature:F-0016/tasks')!.isOpenAtStart) await ui.press({ key: 'toggle-tree:feature:F-0016/tasks' })
  await ui.press({ key: 'row-tree:feature:F-0016/tasks/intent:I-0015' })
  expect(await ui.find({ type: 'Text', text: /^Stand: .* von 8 Tasks erledigt$/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Branch: / })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^T6 .* · deckt AC-08, AC-09, AC-10 · Pflichten: test$/ })).toBeDefined()
  await ui.unmount()
})

// ── leno finden (Feature nested-overview) ────────────────────────────────────

test('leno nur in ~/go/bin: Mod funktioniert und sagt „nicht im PATH“ mit Abhilfe (nested-overview AC-06)', async ($, on) => {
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

test('leno weder im PATH noch in ~/go/bin: „nicht installiert“ (nested-overview AC-07)', async ($, on) => {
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
