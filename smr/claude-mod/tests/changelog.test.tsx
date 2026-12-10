// Reiter „Changelog“ (Feature changelog-view): Einträge aus dem Changelog, „Noch nicht im
// Changelog“ je Intent, Klick auf eine Gruppe legt einen Prompt ins Eingabefeld, Klick auf einen
// Eintrag einen Verweis auf seine Zeile. Die Tests laufen ohne Dateisystem und Prozesse: jede Hook
// hier steht für die Engine.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { CHANGELOG_OLD, groupText, judgeChangelog, nextChangelog, parseChangelog, pendingHead, promptOf } from '../hooks/changelog'
import { LENO_ABSENT } from '../hooks/model'
import { refIn } from '../hooks/workspace'
// Echte Ausgabe von `leno changelog --json` für dieses Repo (AC-07).
import { CHANGELOG_SELF } from './changelog.self'

const ROOT = '/repo'

/** Ausgabe von `leno changelog --json` mit allen Fällen, die der Reiter zeigt. */
const DATA = {
  format: 'leno.changelog/1',
  path: 'CHANGELOG.md',
  exists: true,
  entries: [
    {
      type: 'changelog', id: '0.2.0', title: '0.2.0 – 2026-12-10', path: 'CHANGELOG.md', line: 5, version: '0.2.0', date: '2026-12-10',
      items: [
        { text: 'Export als CSV (I-0001)', line: 8, section: 'Added', intents: ['I-0001'] },
        { text: 'Absturz behoben', line: 11, section: '', intents: [] },
      ],
      intents: ['I-0001'],
    },
    { type: 'changelog', id: '0.1.0', title: '0.1.0', path: 'CHANGELOG.md', line: 14, version: '0.1.0', date: null, items: [], intents: [] },
  ],
  pending: {
    since: { hash: 'abcdef0123456789abcdef0123456789abcdef01', subject: 'docs: Changelog' },
    count: 4,
    limit: 200,
    isLimited: false,
    isShallow: false,
    groups: [
      {
        intent: 'I-0011', title: 'Feature-IDs\nund‮verschachtelte Übersicht', path: 'docs/intents/I-0011-feature-ids.md', line: 1, status: 'review', isKnown: true, count: 2,
        commits: [{ hash: '1111111111111111111111111111111111111111', subject: 'fix: Review' }, { hash: '2222222222222222222222222222222222222222', subject: 'feat: IDs' }],
      },
      { intent: 'I-11', title: '', path: null, line: 0, status: null, isKnown: false, count: 1, commits: [{ hash: '3333333333333333333333333333333333333333', subject: 'chore: alt' }] },
      { intent: 'Task: rm -rf', title: 'böse', path: null, line: 0, status: null, isKnown: false, count: 1, commits: [] },
      { intent: null, title: 'ohne Intent', path: null, line: 0, status: null, isKnown: false, count: 1, commits: [{ hash: '4444444444444444444444444444444444444444', subject: 'chore: Werkzeug' }] },
    ],
    notes: [],
  },
  findings: [{ path: 'CHANGELOG.md', line: 14, kind: 'hint', message: 'Eintrag „0.1.0“ hat keine Punkte.' }],
}

const json = (patch: object = {}, pending: object = {}) => JSON.stringify({ ...DATA, ...patch, pending: { ...DATA.pending, ...pending } })

/** Ausgabe ohne Changelog-Datei: Commits seit Beginn (AC-05). */
const NONE = json({ exists: false, entries: [], findings: [] }, { since: null, count: 3 })

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: Einträge, Gruppen und Meldungen werden geprüft übernommen', () => {
  const d = parseChangelog(json()).data!
  expect(d.entries.map(e => [e.title, e.target, e.items.length])).toEqual([
    ['0.2.0 – 2026-12-10', { path: 'CHANGELOG.md', line: 5 }, 2],
    ['0.1.0', { path: 'CHANGELOG.md', line: 14 }, 0],
  ])
  expect(d.entries[0]!.items[0]).toEqual({ key: 'entry:0:0', text: 'Export als CSV (I-0001)', section: 'Added', target: { path: 'CHANGELOG.md', line: 8 } })
  // Eine Kennung, die nicht wie ein Intent aussieht, entfällt; „ohne Intent“ hat keine Kennung.
  expect(d.groups.map(g => [g.key, g.isKnown, g.count])).toEqual([
    ['group:I-0011', true, 2],
    ['group:I-11', false, 1],
    ['group:none', false, 1],
  ])
  // Eine klein geschriebene Kennung (älteres leno) gilt als Intent, groß geschrieben.
  const lower = parseChangelog(json({}, { groups: [{ ...DATA.pending.groups[1], intent: 'i-0001' }] })).data!
  expect(lower.groups.map(g => g.key)).toEqual(['group:I-0001'])
  // Titel ohne Steuer-, Zeilentrenn- und Richtungszeichen.
  expect(d.groups[0]!.title).toBe('Feature-IDs und verschachtelte Übersicht')
  expect(d.groups[1]!.target).toBeUndefined()
  expect(d.findings).toEqual([{ key: 'finding:0', text: 'Eintrag „0.1.0“ hat keine Punkte.', target: { path: 'CHANGELOG.md', line: 14 } }])
  // Unzulässiger Pfad: kein Klickziel.
  const bad = parseChangelog(json({ path: '../x.md', entries: [{ title: 'x', path: '/etc/passwd', line: 1, items: [{ text: 'y', line: 2 }] }] })).data!
  expect(bad.path).toBe('CHANGELOG.md')
  expect(bad.entries[0]!.target).toBeUndefined()
  expect(bad.entries[0]!.items[0]!.target).toBeUndefined()
})

test('Modell: kaputte oder fremde Daten und Antworten von leno ergeben einen Hinweis', () => {
  expect(parseChangelog('kein json').problem).toBe('kein gültiges JSON')
  expect(parseChangelog('{"format":"leno.objects/2"}').problem).toBe('unbekanntes Format')
  expect(parseChangelog('{"format":"leno.changelog/2"}').problem).toMatch(/neuere Fassung/)
  expect(judgeChangelog({ kind: 'absent' }).problem).toBe(LENO_ABSENT)
  expect(judgeChangelog({ kind: 'done', exitCode: 2, stdout: '', isTruncated: false }).problem).toBe(CHANGELOG_OLD)
  expect(CHANGELOG_OLD).toMatch(/zu alt.*leno changelog/)
  expect(judgeChangelog({ kind: 'timeout' }).problem).toMatch(/keine Antwort/)
  expect(judgeChangelog({ kind: 'done', exitCode: 1, stdout: '', isTruncated: false }).problem).toMatch(/Fehler 1/)
  expect(judgeChangelog({ kind: 'done', exitCode: 0, stdout: json(), isTruncated: true }).problem).toMatch(/zu groß/)
  // Ein späterer Fehler ersetzt gelesene Daten nicht, er steht dabei.
  const ok = judgeChangelog({ kind: 'done', exitCode: 0, stdout: json(), isTruncated: false })
  const later = nextChangelog(nextChangelog(null, ok), { problem: 'weg' })
  expect(later.data).toBeDefined()
  expect(later.problem).toBe('weg')
  expect(nextChangelog(null, { problem: 'weg' })).toEqual({ problem: 'weg' })
})

test('Modell: Zeilen der Gruppen in Alltagssprache', () => {
  const d = parseChangelog(json()).data!
  expect(pendingHead(d)).toBe('4 Commits seit abcdef0 (docs: Changelog)')
  expect(pendingHead(parseChangelog(NONE).data!)).toBe('3 Commits seit Beginn')
  // Begrenzt: Die Zahl ist nicht vollständig.
  expect(pendingHead(parseChangelog(json({}, { since: null, count: 200, isLimited: true })).data!)).toBe('mehr als 200 Commits seit Beginn')
  expect(d.groups.map(groupText)).toEqual([
    { text: 'I-0011 Feature-IDs und verschachtelte Übersicht', note: 'in Prüfung · 2 Commits · zuletzt: fix: Review' },
    { text: 'I-11', note: 'Intent nicht gefunden · 1 Commit · zuletzt: chore: alt' },
    { text: 'ohne Intent', note: '1 Commit · zuletzt: chore: Werkzeug' },
  ])
})

test('Modell: Prompt zum Ergänzen, bereinigt, mit Verweis auf den Intent (AC-03, AC-05)', () => {
  const d = parseChangelog(json()).data!
  const [known, unknown, none] = d.groups
  expect(promptOf(d, known!)).toBe('Ergänze CHANGELOG.md um I-0011 (Feature-IDs und verschachtelte Übersicht) @file:docs/intents/I-0011-feature-ids.md:1')
  expect(promptOf(d, unknown!)).toBe('Ergänze CHANGELOG.md um I-11 (Intent nicht gefunden)')
  expect(promptOf(d, none!)).toBe('Ergänze CHANGELOG.md um den Commit ohne Intent seit abcdef0')
  expect(promptOf(d, { ...none!, count: 3 })).toBe('Ergänze CHANGELOG.md um die 3 Commits ohne Intent seit abcdef0')
  // Im Arbeitsordner mit dem Ordner des Repos davor.
  expect(promptOf(d, known!, refIn('alpha/'), 'alpha/')).toBe('Ergänze alpha/CHANGELOG.md um I-0011 (Feature-IDs und verschachtelte Übersicht) @file:alpha/docs/intents/I-0011-feature-ids.md:1')
  // Kein Changelog: Der Klick schlägt vor, es anzulegen.
  const n = parseChangelog(NONE).data!
  expect(promptOf(n, n.groups[0]!)).toBe('Lege CHANGELOG.md an und ergänze I-0011 (Feature-IDs und verschachtelte Übersicht) @file:docs/intents/I-0011-feature-ids.md:1')
  expect(promptOf(n, n.groups[2]!)).toBe('Lege CHANGELOG.md an und ergänze den Commit ohne Intent')
  for (const g of d.groups) expect(promptOf(d, g)).not.toMatch(/[\u0000-\u001f‮]/)
})

// ── Mod ───────────────────────────────────────────────────────────────────────

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 120, placement: 'dock', scroll: { offset: 0, bodyRows: 80 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

type Answer = { exitCode: number; stdout: string }

/** Engine-Ersatz: `leno changelog` antwortet mit `changelog`; die übrigen Befehle mit leeren Daten. */
function engine(on: On, opts: { changelog: Answer | 'absent' }) {
  const box = { text: '' }
  const fills: string[] = []
  const runs: string[][] = []
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: ROOT }))
  on('process.run', (_, e) => {
    runs.push([...e.argv])
    if (e.argv[0] === 'git') return res({ exitCode: 0, stdout: `${ROOT}\n` })
    if (e.argv[1] === 'changelog') return opts.changelog === 'absent' ? { deny: 'spawn leno ENOENT' } : res(opts.changelog)
    if (e.argv[1] === 'files') return res({ exitCode: 0, stdout: JSON.stringify({ format: 'leno.files/1', isRepo: true, count: 0, files: [] }) })
    if (e.argv[1] === 'worktrees') return { deny: 'spawn leno ENOENT' }
    const objects = { format: 'leno.objects/2', types: ['intent'], counts: {}, objects: [], relations: [], findings: [] }
    return res({ exitCode: 0, stdout: JSON.stringify({ format: 'leno.overview/1', kpis: [], concepts: [], objects }) })
  })
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)
    box.text += e.text
    return { isFilled: true }
  })
  return { box, fills, runs }
}

async function openChangelog($: any) {
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-changelog' })
  return ui
}

test('Reiter Changelog zeigt die echte Ausgabe von leno für dieses Repo (AC-01, AC-02, AC-07)', async ($, on) => {
  const { runs } = engine(on, { changelog: { exitCode: 0, stdout: JSON.stringify(CHANGELOG_SELF) } })
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  // Gelesen wird erst, wenn der Reiter offen ist.
  expect(runs.some(r => r[1] === 'changelog')).toBe(false)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-changelog' })
  expect(runs.some(r => r[1] === 'changelog' && r[2] === '--json')).toBe(true)
  const d = parseChangelog(JSON.stringify(CHANGELOG_SELF)).data!
  expect(d.exists).toBe(true)
  expect(await ui.find({ type: 'Text', text: /^Noch nicht im Changelog$/ })).toBeDefined()
  // Jede Gruppe der echten Ausgabe steht als Zeile da, mit Kopfzeile aus derselben Ausgabe.
  for (const g of d.groups) expect(await ui.find({ key: `row-${g.key}` })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: `  ${pendingHead(d)}` })).toBeDefined()
  // Einträge neueste zuerst, je mit Überschrift und Punkten.
  expect(d.entries[0]!.title).toBe('2026-12-10')
  expect(await ui.find({ key: 'row-entry:0' })).toBeDefined()
  for (const it of d.entries[0]!.items) expect(await ui.find({ key: `row-${it.key}` })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Features mit Kennung/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /1–8 wechseln den Reiter/ })).toBeDefined()
  await ui.unmount()
})

test('Klick auf eine Gruppe legt den Prompt ins Eingabefeld, ohne abzuschicken (AC-03)', async ($, on) => {
  // Aus der echten Ausgabe, wenn darin ein bekannter Intent fehlt; sonst (alles im Changelog) aus den Beispieldaten.
  const self = parseChangelog(JSON.stringify(CHANGELOG_SELF)).data!
  const stdout = self.groups.some(g => g.isKnown && g.target) ? JSON.stringify(CHANGELOG_SELF) : json()
  const g = parseChangelog(stdout).data!.groups.find(g => g.isKnown && g.target)!
  const { fills, box } = engine(on, { changelog: { exitCode: 0, stdout } })
  const ui = await openChangelog($)
  await ui.press({ key: `row-${g.key}` })
  expect(fills).toEqual([`Ergänze CHANGELOG.md um ${g.intent} (${g.title}) @file:${g.target!.path}:${g.target!.line} `])
  expect(box.text.startsWith(`Ergänze CHANGELOG.md um ${g.intent}`)).toBe(true)
  await ui.unmount()
})

test('Klick auf einen Eintrag oder Punkt legt einen Verweis auf seine Zeile ins Eingabefeld (AC-06)', async ($, on) => {
  const { fills } = engine(on, { changelog: { exitCode: 0, stdout: json() } })
  const ui = await openChangelog($)
  await ui.press({ key: 'row-entry:0' })
  await ui.press({ key: 'row-entry:0:1' })
  expect(fills).toEqual(['@file:CHANGELOG.md:5 ', '@file:CHANGELOG.md:11 '])
  // Prüfmeldungen stehen mit Klickziel da.
  expect(await ui.find({ key: 'row-finding:0' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Intent nicht gefunden/ })).toBeDefined()
  await ui.unmount()
})

test('Kein Changelog: Der Reiter sagt es, zeigt die Commits seit Beginn und schlägt vor, es anzulegen (AC-05)', async ($, on) => {
  const { fills } = engine(on, { changelog: { exitCode: 0, stdout: NONE } })
  const ui = await openChangelog($)
  expect(await ui.find({ type: 'Text', text: /Es gibt noch kein CHANGELOG\.md\./ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /3 Commits seit Beginn/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /schlägt vor, CHANGELOG\.md anzulegen/ })).toBeDefined()
  await ui.press({ key: 'row-group:none' })
  expect(fills).toEqual(['Lege CHANGELOG.md an und ergänze den Commit ohne Intent '])
  await ui.unmount()
})

test('Nichts offen: „Alles steht im Changelog.“', async ($, on) => {
  engine(on, { changelog: { exitCode: 0, stdout: json({}, { count: 0, groups: [] }) } })
  const ui = await openChangelog($)
  expect(await ui.find({ type: 'Text', text: /Alles steht im Changelog/ })).toBeDefined()
  await ui.unmount()
})

test('leno fehlt oder kennt „changelog“ noch nicht: Hinweis statt Daten', async ($, on) => {
  engine(on, { changelog: { exitCode: 2, stdout: '' } })
  const ui = await openChangelog($)
  expect(await ui.find({ type: 'Text', text: CHANGELOG_OLD })).toBeDefined()
  await ui.unmount()
})

test('leno fehlt: „nicht installiert“', async ($, on) => {
  engine(on, { changelog: 'absent' })
  const ui = await openChangelog($)
  expect(await ui.find({ type: 'Text', text: LENO_ABSENT })).toBeDefined()
  await ui.unmount()
})
