// Reiter „Eingang“ und Kennzahl „Eingang: n neu“ (Feature inbox, AC-06, AC-07, AC-10). Die Daten
// kommen aus der echten Ausgabe von `leno overview --json` für dieses Repo (self.golden.ts) und für
// das Beispiel-Repo der CLI (overview.golden.ts); die Tests laufen ohne Dateisystem und Prozesse.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { INBOX_EMPTY, INBOX_OLD, inboxKpiText, inboxOf } from '../hooks/inbox'
import { judgeInboxNext } from '../hooks/inbox-next'
import { kpiText, parseOverview, plainText } from '../hooks/model'
import { TABS, tabIndex } from '../hooks/tabs'
import { kpiLine } from '../hooks/workspace'
import { OVERVIEW } from './overview.golden'
import { SELF } from './self.golden'

const ROOT = '/repo'

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 120, placement: 'dock', scroll: { offset: 0, bodyRows: 80 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

/** Engine-Ersatz: `leno overview` antwortet mit `overview`, `leno note next` mit `noteNext` (fehlt er: leno kennt den Befehl nicht); Dateien leer, Worktrees fehlen. */
function engine(on: On, overview: unknown, noteNext?: unknown) {
  const box = { text: '' }
  const runs: string[][] = []
  const res = (stdout: string) => ({ value: { exitCode: 0, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: ROOT }))
  on('process.run', (_, e) => {
    if (e.argv[0] === 'git') return res(`${ROOT}\n`)
    if (e.argv[1] === 'files') return res(JSON.stringify({ format: 'leno.files/1', isRepo: true, count: 0, files: [] }))
    if (e.argv[1] === 'overview') return res(JSON.stringify(overview))
    if (e.argv[1] === 'note' && e.argv[2] === 'next') {
      runs.push(e.argv)
      return noteNext === undefined
        ? { value: { exitCode: 2, stdout: '', stderr: 'leno: unbekannt', isStdoutTruncated: false, isStderrTruncated: false } }
        : res(JSON.stringify(noteNext))
    }
    return { deny: 'spawn leno ENOENT' }
  })
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    box.text += e.text
    return { isFilled: true }
  })
  return { box, runs }
}

async function open($: any) {
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  return $.ui.mount({ ...PANE, surface: 'terminal' })
}

type Note = { type: string; id: string; status?: string; path: string; line: number; from?: string; kind?: string; about?: string }
const selfNotes = (SELF.objects.objects as readonly unknown[]).filter((o): o is Note => (o as Note).type === 'note')
const selfFresh = (SELF.kpis as readonly { key: string; value: number }[]).find(k => k.key === 'inbox')?.value

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: dieses Repo – Kennzahl aus leno gleich den neuen Einträgen, alle Einträge nach Status, neue zuerst (AC-10)', () => {
  const o = parseOverview(JSON.stringify(SELF)).objects!
  expect(o.types).toContain('note')
  expect(selfNotes.length).toBeGreaterThan(0)
  const inbox = inboxOf(o)
  expect(inbox.isKnown).toBe(true)
  expect(inbox.fresh).toBe(selfFresh!)
  expect(inbox.fresh).toBe(selfNotes.filter(n => n.status === 'neu').length)
  // Jeder Eintrag steht genau einmal da, unter seinem Status; „Neu“ kommt zuerst.
  const shown = inbox.groups.flatMap(g => g.rows.map(r => r.id))
  expect([...shown].sort()).toEqual(selfNotes.map(n => n.id).sort())
  if (inbox.fresh > 0) expect(inbox.groups[0]!.title).toBe('Neu')
  for (const n of selfNotes) {
    const row = inbox.groups.flatMap(g => g.rows).find(r => r.id === n.id)!
    expect(row.target).toEqual({ path: n.path, line: n.line })
    expect(row.head).toContain(n.from === 'agent' ? 'Agent' : 'Mensch')
    expect(row.head).toContain(`zu ${n.about}`)
  }
})

test('Modell: Beispiel-Repo der CLI – Reihenfolge der Status, Art, Herkunft, Bezug, Ergebnis', () => {
  const inbox = inboxOf(parseOverview(JSON.stringify(OVERVIEW)).objects!)
  expect(inbox.fresh).toBe(1)
  expect(inbox.groups.map(g => `${g.title}: ${g.rows.map(r => r.id).join(', ')}`)).toEqual([
    'Neu: N-0001',
    'Übernommen: N-0006',
    'Erledigt: N-0002',
    'Verworfen: N-0003',
    'Anderer Status: N-0004',
  ])
  const rows = inbox.groups.flatMap(g => g.rows)
  expect(rows.map(r => r.head)).toEqual([
    'Idee · Mensch · zu docs/features/export.md',
    'Idee · Mensch · zu mod',
    'Fehler · Agent · zu leno validate',
    'Feedback · Mensch · zu I-0099',
    'wunsch · roboter · ohne Bezug',
  ])
  expect(rows.find(r => r.id === 'N-0003')!.result).toBe('doppelt zu N-0001')
  expect(rows[0]!.text).toBe('Export schneller machen.')
  expect(rows[0]!.target).toEqual({ path: 'docs/inbox/N-0001-export-schneller.md', line: 10 })
})

test('Modell: leno ohne Eingang (älter) – Reiter sagt das; leerer Eingang sagt, wie man einträgt', () => {
  const objects = { ...SELF.objects, types: SELF.objects.types.filter((t: string) => t !== 'note'), objects: [] }
  expect(inboxOf(parseOverview(JSON.stringify({ ...SELF, objects })).objects!).isKnown).toBe(false)
  const empty = inboxOf(parseOverview(JSON.stringify({ ...SELF, objects: { ...SELF.objects, objects: [] } })).objects!)
  expect(empty).toEqual({ isKnown: true, fresh: 0, groups: [] })
  expect(inboxKpiText(3)).toBe('Eingang: 3 neu')
})

test('Modell: Die Kennzahl heißt überall „Eingang: n neu“ – Zeile je Repo, Summe bei „alle“, reiner Text', () => {
  const k = { key: 'inbox', label: 'neue Einträge im Eingang', labelOne: 'neuer Eintrag im Eingang', value: 1 }
  expect(kpiText(k)).toBe('Eingang: 1 neu')
  expect(kpiLine([{ key: 'features', label: 'Features', value: 2 }, k])).toBe('2 Features · Eingang: 1 neu')
  expect(plainText({ kpis: [k], groups: [] } as never)).toBe('Eingang: 1 neu')
})

test('Reiter: tabIndex findet den Eingang unabhängig von seiner Stelle; Unbekanntes ergibt -1', () => {
  expect(TABS[tabIndex('inbox')]!.label).toBe('Eingang')
  expect(tabIndex('gibt-es-nicht')).toBe(-1)
})

// ── Oberfläche ────────────────────────────────────────────────────────────────

test('Startseite: Kennzahl „Eingang: n neu“ aus leno; ein Klick öffnet den Reiter „Eingang“ (AC-06)', async ($, on) => {
  engine(on, SELF)
  const ui = await open($)
  expect(await ui.find({ type: 'Text', text: inboxKpiText(selfFresh!) })).toBeDefined()
  // Die Kennzahl steht nicht zusätzlich als „n neue Einträge im Eingang“ da.
  expect(await ui.find({ type: 'Text', text: /Einträge? im Eingang/ })).toBeUndefined()
  await ui.press({ key: 'kpi-inbox' })
  expect(await ui.find({ type: 'Text', text: /^Neu \(\d+\)$/ })).toBeDefined()
  // Aktiv ist genau der Reiter mit dem Schlüssel „inbox“, wo er auch steht.
  for (const t of TABS) expect((await ui.find({ key: `tab-${t.key}` }))?.props.dimColor).toBe(t.key !== 'inbox')
  await ui.unmount()
})

test('Reiter „Eingang“: Einträge mit Art, Herkunft, Bezug und Text; ein Klick legt einen Verweis ins Eingabefeld (AC-07)', async ($, on) => {
  const { box } = engine(on, SELF)
  const ui = await open($)
  await ui.press({ key: 'tab-inbox' })
  const first = selfNotes.find(n => n.status === 'neu') ?? selfNotes[0]!
  expect(await ui.find({ key: `row-note:${first.id}` })).toBeDefined()
  await ui.press({ key: `row-note:${first.id}` })
  expect(box.text).toBe(`@file:${first.path}:${first.line} `)
  expect(await ui.find({ type: 'Text', text: /Ablauf „Eingang abarbeiten“/ })).toBeDefined()
  await ui.unmount()
})

test('Reiter „Eingang“: leer – Hinweis, wie man einträgt; leno zu alt – Hinweis statt Liste', async ($, on) => {
  engine(on, { ...SELF, objects: { ...SELF.objects, objects: [] } })
  const ui = await open($)
  await ui.press({ key: 'tab-inbox' })
  expect(await ui.find({ type: 'Text', text: `  ${INBOX_EMPTY}` })).toBeDefined()
  await ui.unmount()
})

test('Reiter „Eingang“: leno ohne Eingang – Hinweis „zu alt“, Start ohne Kennzahl', async ($, on) => {
  const kpis = (SELF.kpis as readonly { key: string }[]).filter(k => k.key !== 'inbox')
  const objects = { ...SELF.objects, types: SELF.objects.types.filter((t: string) => t !== 'note'), objects: [] }
  engine(on, { ...SELF, kpis, objects })
  const ui = await open($)
  expect(await ui.find({ key: 'kpi-inbox' })).toBeUndefined()
  await ui.press({ key: 'tab-inbox' })
  expect(await ui.find({ type: 'Text', text: INBOX_OLD })).toBeDefined()
  await ui.unmount()
})

// ── Nach dem Erfassen (AC-12, AC-13) ──────────────────────────────────────────

const EXEMPT = 'Leno-Exempt: all – Eingangseintrag N-0001 erfasst, nur die Eingangsdatei, gehört zu keinem Intent'
const NOTE_PATH = 'docs/inbox/N-0001-export-schneller.md'
/** Ausgabe von `leno note next --json` auf main nach `leno note add` (so von leno erzeugt). */
const ON_BASE = {
  format: 'leno.note-next/1',
  notes: [{ id: 'N-0001', path: NOTE_PATH }],
  message: 'Noch nicht committet: N-0001.',
  next: {
    kind: 'branch',
    text: `Kein aktiver Intent auf der Basis „main“: Änderung an ${NOTE_PATH} auf den kurzen Branch docs/N-0001-inbox bringen, dort nur diese Datei mit „${EXEMPT}“ committen und in main mergen.`,
    branch: 'docs/N-0001-inbox',
    instruction: `Eingangseintrag N-0001 ist erfasst; die Änderung an ${NOTE_PATH} gehört zu keinem Intent. Bringe nur diese Datei von main aus auf den kurzen Branch docs/N-0001-inbox, committe sie dort mit der Zeile „${EXEMPT}“, merge den Branch in main und lösche ihn. Andere offene Änderungen im Ordner bleiben, wo sie sind; die Leno-Prüfung nicht umgehen.`,
  },
}
const done = (o: unknown, exitCode = 0) => ({ kind: 'done' as const, exitCode, stdout: JSON.stringify(o), stderr: '', isTruncated: false })

test('Modell: leno note next – Schritt mit Commit-Anweisung nur, wenn alles zu den Einträgen passt (AC-13)', () => {
  const next = judgeInboxNext(done(ON_BASE))!
  expect(next.ids).toEqual(['N-0001'])
  expect(next.text).toBe(ON_BASE.next.text)
  expect(next.instruction).toBe(ON_BASE.next.instruction)
  // Mit aktivem Intent: Schritt ohne Knopf.
  const onIntent = judgeInboxNext(done({ ...ON_BASE, next: { kind: 'commit', text: `Änderung an ${NOTE_PATH} committen mit der Zeile 'Task: I-0001/T1'.`, branch: '', instruction: '' } }))!
  expect(onIntent.text).toMatch(/Task: I-0001\/T1/)
  expect(onIntent.instruction).toBeUndefined()
  // Unpassendes: fremder Branch, Pfad mit .., Kennung ohne N-, Anweisung ohne den Pfad → kein Knopf.
  expect(judgeInboxNext(done({ ...ON_BASE, next: { ...ON_BASE.next, branch: 'main' } }))!.instruction).toBeUndefined()
  expect(judgeInboxNext(done({ ...ON_BASE, notes: [{ id: 'N-0001', path: '../x.md' }] }))!.instruction).toBeUndefined()
  expect(judgeInboxNext(done({ ...ON_BASE, notes: [{ id: 'X', path: NOTE_PATH }] }))!.instruction).toBeUndefined()
  expect(judgeInboxNext(done({ ...ON_BASE, next: { ...ON_BASE.next, instruction: 'Committe alles.' } }))!.instruction).toBeUndefined()
  // Nichts anstehend, leno zu alt, kein JSON, anderes Format: kein Schritt.
  expect(judgeInboxNext(done({ format: 'leno.note-next/1', notes: [], message: '', next: null }))).toBeNull()
  expect(judgeInboxNext(done({}, 2))).toBeNull()
  expect(judgeInboxNext({ kind: 'done', exitCode: 0, stdout: 'x', stderr: '', isTruncated: false })).toBeNull()
  expect(judgeInboxNext(done({ ...ON_BASE, format: 'leno.note-next/2' }))).toBeNull()
  expect(judgeInboxNext({ kind: 'absent' })).toBeNull()
})

test('Reiter „Eingang“: nicht committeter Eintrag – Schritt aus leno und Knopf legt die Anweisung ins Eingabefeld, ohne abzuschicken (AC-13)', async ($, on) => {
  const { box, runs } = engine(on, SELF, ON_BASE)
  const ui = await open($)
  expect(runs).toEqual([]) // gelesen wird erst im Reiter „Eingang“
  await ui.press({ key: 'tab-inbox' })
  expect(runs).toContainEqual(['leno', 'note', 'next', '--json'])
  expect(await ui.find({ type: 'Text', text: `Noch nicht committet: N-0001. Weiter: ${ON_BASE.next.text}` })).toBeDefined()
  await ui.press({ key: 'inbox-commit-instruction' })
  expect(box.text).toBe(`${ON_BASE.next.instruction} `)
  await ui.unmount()
})

test('Reiter „Eingang“: mit aktivem Intent nur der Schritt, kein Knopf', async ($, on) => {
  const commit = { ...ON_BASE, next: { kind: 'commit', text: `Änderung an ${NOTE_PATH} committen mit der Zeile 'Task: I-0001/T1'.`, branch: '', instruction: '' } }
  engine(on, SELF, commit)
  const ui = await open($)
  await ui.press({ key: 'tab-inbox' })
  expect(await ui.find({ type: 'Text', text: /Weiter: Änderung an .* 'Task: I-0001\/T1'\.$/ })).toBeDefined()
  expect(await ui.find({ key: 'inbox-commit-instruction' })).toBeUndefined()
  await ui.unmount()
})

test('Reiter „Eingang“: leno kennt „note next“ nicht – kein Schritt, Liste bleibt', async ($, on) => {
  engine(on, SELF)
  const ui = await open($)
  await ui.press({ key: 'tab-inbox' })
  expect(await ui.find({ type: 'Text', text: /Weiter:/ })).toBeUndefined()
  expect(await ui.find({ key: 'inbox-commit-instruction' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /^Neu \(\d+\)$/ })).toBeDefined()
  await ui.unmount()
})
