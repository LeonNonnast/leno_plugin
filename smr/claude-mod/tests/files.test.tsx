// Reiter „Dateien“ (Feature files-view): Liste aus `leno files --json`, Zeichen, Aufleuchten,
// Klick in den Chat, Neu laden nach Datei-Schreiben und nach jeder Antwort, Fehlerfälle.
// Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier steht für die Engine.

import { expect, mock, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { FILES_LENO_OLD, FLASH_MS, SETTLE_MS, fileText, judgeFiles, nextFiles, parseFiles, relativeTo, withFilesKpi } from '../hooks/files'
import { LENO_ABSENT } from '../hooks/model'
import type { FileRow } from '../hooks/files'

const ROOT = '/repo'

type F = { path: string; change: string; from?: string }
const out = (files: F[], extra: object = {}) =>
  JSON.stringify({ format: 'leno.files/1', isRepo: true, count: files.length, files, ...extra })

const OBJECTS = { format: 'leno.objects/1', types: ['adr'], counts: { adr: 0, findings: 0 }, objects: [], relations: [], findings: [] }
/** Ausgabe von `leno overview --json` (leno.overview/1) mit diesen Objekten. */
const OVERVIEW = JSON.stringify({ format: 'leno.overview/1', kpis: [], concepts: [], objects: OBJECTS })

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 100, placement: 'dock', scroll: { offset: 0, bodyRows: 60 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

type Answer = { exitCode: number; stdout: string; stderr?: string }
type Files = Answer | 'absent'

/** Engine-Ersatz: leno overview liefert eine leere Übersicht, leno files immer `now.files`. */
function engine(on: On, files: Files) {
  const box = { text: '' }
  const fills: string[] = []
  const calls = { files: 0 }
  const now = { files }
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr ?? '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: ROOT }))
  on('turn.complete', () => ({ text: '' }))
  on('classic.PostToolUse', () => ({}))
  on('process.run', async (_, e) => {
    if (e.argv[0] === 'git') return res({ exitCode: 0, stdout: `${ROOT}\n` })
    if (e.argv[1] === 'overview') return res({ exitCode: 0, stdout: OVERVIEW })
    calls.files++
    const a = now.files
    if (a === 'absent') return { deny: 'spawn leno ENOENT' }
    return res(a)
  })
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)
    box.text += e.text
    return { isFilled: true }
  })
  return { fills, calls, now }
}

async function openFiles($: any) {
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-files' })
  return ui
}

const wrote = ($: any, tool: string, file: string) =>
  $.classic.PostToolUse({ tool_name: tool, tool_input: { file_path: file }, tool_response: {}, tool_use_id: `t-${file}` })

const answer = ($: any) => $.turn.complete({ answer: 'fertig', durationMs: 1, isAborted: false, turnId: 't', reason: 'answer' })

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: Zeichen je Art, Umbenennung mit altem Pfad, Klickziel nur für vorhandene, zulässige Dateipfade', () => {
  const r = parseFiles(out([
    { path: 'a.md', change: 'added' },
    { path: 'b.go', change: 'modified' },
    { path: 'c.md', change: 'deleted' },
    { path: 'neu.md', change: 'renamed', from: 'alt.md' },
    { path: '../geheim', change: 'modified' },
    { path: 'x.md', change: 'kaputt' },
    { path: 'verschachtelt/', change: 'added' },
  ], { count: 9 }))
  const files = r.list!.files
  expect(files.map(fileText)).toEqual(['+ a.md', 'M b.go', '− c.md', 'R alt.md → neu.md', 'M ../geheim', '+ verschachtelt/'])
  expect(files.map(f => f.isClickable)).toEqual([true, true, false, true, false, false])
  expect(r.list!.count).toBe(9)
  expect(parseFiles(out([], { count: -3 })).list!.count).toBe(0)
  expect(parseFiles(out([], { isRepo: false })).list!.isRepo).toBe(false)
})

test('Modell: kaputte oder fremde Daten führen zu einer verständlichen Meldung', () => {
  expect(parseFiles('kein json').problem).toBe('kein gültiges JSON')
  expect(parseFiles('{"format":"leno.objects/1"}').problem).toBe('unbekanntes Format')
  expect(parseFiles('{"format":"leno.files/2"}').problem).toMatch(/neuere Fassung/)
})

test('Modell: Antwort von leno files beurteilen', () => {
  const done = (exitCode: number, stdout = '', stderr = '') => ({ kind: 'done' as const, exitCode, stdout, stderr, isTruncated: false })
  expect(judgeFiles({ kind: 'absent' })).toEqual({ problem: LENO_ABSENT })
  expect(judgeFiles(done(2))).toEqual({ problem: FILES_LENO_OLD })
  expect(judgeFiles({ kind: 'timeout' })).toEqual({ problem: 'Die geänderten Dateien ließen sich nicht lesen: keine Antwort in der erwarteten Zeit.' })
  expect(judgeFiles(done(1, '', 'leno: git fehlt oder startet nicht\n'))).toEqual({ problem: 'Die geänderten Dateien ließen sich nicht lesen: git fehlt oder startet nicht.' })
  expect(judgeFiles(done(1))).toEqual({ problem: 'Die geänderten Dateien ließen sich nicht lesen: beendet mit Fehler 1.' })
  expect(judgeFiles({ ...done(0, out([])), isTruncated: true })).toEqual({ problem: 'Die geänderten Dateien ließen sich nicht lesen: Ausgabe zu groß.' })
  expect('list' in judgeFiles(done(0, out([{ path: 'a', change: 'added' }])))).toBe(true)
})

test('Modell: Aufleuchten für neue, in der Art geänderte und gerade geschriebene Zeilen, nie beim ersten Lauf', () => {
  const row = (path: string, change: FileRow['change']): FileRow => ({ path, change, isClickable: true })
  const list = (files: FileRow[]) => ({ list: { isRepo: true, count: files.length, files } })
  const first = nextFiles(null, list([row('a', 'modified'), row('b', 'added')]), ['a'])
  expect(first.flash).toEqual([])
  const second = nextFiles(first, list([row('a', 'modified'), row('b', 'modified'), row('c', 'added'), row('d', 'modified')]), ['d', 'a'])
  expect(second.flash).toEqual(['a', 'b', 'c', 'd'])
  const same = nextFiles(second, list(second.files!), [])
  expect(same.flash).toEqual([])
})

test('Modell: ohne Antwort bleibt die letzte Liste sichtbar und gilt als veraltet', () => {
  const good = nextFiles(null, { list: { isRepo: true, count: 1, files: [{ path: 'a', change: 'added', isClickable: true }] } }, [])
  const stale = nextFiles(good, { problem: 'git fehlt' }, [])
  expect(stale.files).toEqual(good.files)
  expect(stale.isStale).toBe(true)
  expect(stale.problem).toBe('git fehlt')
  const none = nextFiles(null, { problem: 'git fehlt' }, [])
  expect(none.files).toBeUndefined()
  expect(none.isStale).toBe(false)
})

test('Modell: geschriebene Datei relativ zur Wurzel, außerhalb des Repos nichts', () => {
  expect(relativeTo('/repo', '/repo/docs/a.md')).toBe('docs/a.md')
  expect(relativeTo('/repo/', '/repo/a.md')).toBe('a.md')
  expect(relativeTo('/repo', '/repository/a.md')).toBe('')
  expect(relativeTo('/repo', '/etc/passwd')).toBe('')
  expect(relativeTo('/repo', 'a.md')).toBe('')
  expect(relativeTo('/repo', 42)).toBe('')
})

// ── Mod ───────────────────────────────────────────────────────────────────────

test('Reiter Dateien: Kennzahl, Zeichen je Zeile, gekürzt mit Anzahl der übrigen, auf jeder Oberfläche', async ($, on) => {
  const files = [
    { path: 'a.md', change: 'added' },
    { path: 'b.go', change: 'modified' },
    { path: 'c.md', change: 'deleted' },
    { path: 'neu.md', change: 'renamed', from: 'alt.md' },
  ]
  engine(on, { exitCode: 0, stdout: out(files, { count: 60 }) })
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount({ ...PANE, surface })
    await ui.press({ key: 'tab-files' })
    expect((await ui.find({ type: 'Text', text: /geänderte Dateien$/ }))?.text).toBe('60 geänderte Dateien')
    expect(await ui.find({ type: 'Text', text: /^ {2}\+ a\.md$/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /^ {2}M b\.go$/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /^ {2}− c\.md$/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /^ {2}R alt\.md → neu\.md$/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /… und 56 weitere/ })).toBeDefined()
    expect(await ui.find({ type: 'Button', key: 'file-c.md' })).toBeUndefined()
    await ui.unmount()
  }
})

test('Klick auf eine Datei legt einen Verweis ins Eingabefeld', async ($, on) => {
  const { fills } = engine(on, { exitCode: 0, stdout: out([{ path: 'docs/a.md', change: 'modified' }]) })
  const ui = await openFiles($)
  await ui.press({ key: 'file-docs/a.md' })
  expect(fills).toEqual(['@file:docs/a.md:1 '])
  await ui.unmount()
})

test('Keine Änderungen und kein Git-Repo: Hinweis statt Liste', async ($, on) => {
  const { now } = engine(on, { exitCode: 0, stdout: out([]) })
  const ui = await openFiles($)
  expect(await ui.find({ type: 'Text', text: /keine Änderungen/ })).toBeDefined()
  now.files = { exitCode: 0, stdout: out([], { isRepo: false }) }
  await answer($)
  expect(await ui.find({ type: 'Text', text: /kein Git-Repo/ })).toBeDefined()
  await ui.unmount()
})

test('Nach Datei-Schreiben erscheint die Datei ohne Zutun und leuchtet kurz; mehrere Schreibvorgänge, ein Lauf', async ($, on) => {
  const clock = mock.clock(on)
  const { calls, now } = engine(on, { exitCode: 0, stdout: out([{ path: 'b.md', change: 'modified' }]) })
  const ui = await openFiles($)
  const before = calls.files
  expect(await ui.find({ type: 'Text', text: /a\.md/ })).toBeUndefined()
  expect((await ui.find({ type: 'Text', text: /^ {2}M b\.md$/ }))?.props.bold).toBe(false)

  now.files = { exitCode: 0, stdout: out([{ path: 'a.md', change: 'added' }, { path: 'b.md', change: 'modified' }]) }

  await wrote($, 'Write', `${ROOT}/a.md`)
  await wrote($, 'Edit', `${ROOT}/b.md`)
  await wrote($, 'Read', `${ROOT}/c.md`)
  expect(calls.files).toBe(before)
  await clock.advance(SETTLE_MS)
  expect(calls.files).toBe(before + 1)

  const a = await ui.find({ type: 'Text', text: /^ {2}\+ a\.md$/ })
  const b = await ui.find({ type: 'Text', text: /^ {2}M b\.md$/ })
  expect(a?.props.bold).toBe(true)
  expect(b?.props.bold).toBe(true)
  expect(a?.props.color).toBe('success')

  await clock.advance(FLASH_MS)
  expect((await ui.find({ type: 'Text', text: /^ {2}\+ a\.md$/ }))?.props.bold).toBe(false)
  await ui.unmount()
})

test('Nach jeder Antwort ist die Liste auf dem Stand von git status', async ($, on) => {
  mock.clock(on)
  const { now } = engine(on, { exitCode: 0, stdout: out([{ path: 'a.md', change: 'added' }]) })
  const ui = await openFiles($)
  expect(await ui.find({ type: 'Text', text: /a\.md/ })).toBeDefined()
  now.files = { exitCode: 0, stdout: out([{ path: 'z.md', change: 'deleted' }]) }
  await answer($)
  expect(await ui.find({ type: 'Text', text: /a\.md/ })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /− z\.md/ })).toBeDefined()
  await ui.unmount()
})

test('git fehlt: Meldung, letzte Liste bleibt sichtbar und ist als veraltet markiert', async ($, on) => {
  const { now } = engine(on, { exitCode: 0, stdout: out([{ path: 'a.md', change: 'added' }]) })
  const ui = await openFiles($)
  now.files = { exitCode: 1, stdout: '', stderr: 'leno: git fehlt oder startet nicht\n' }
  await answer($)
  expect(await ui.find({ type: 'Text', text: /\+ a\.md/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^Stand veraltet\. .*git fehlt oder startet nicht/ })).toBeDefined()
  await ui.unmount()
})

test('leno kennt files noch nicht: Hinweis zum Einrichten, die Übersicht bleibt', async ($, on) => {
  engine(on, { exitCode: 2, stdout: '' })
  const ui = await openFiles($)
  expect(await ui.find({ type: 'Text', text: /„leno files“.*go install/ })).toBeDefined()
  await ui.press({ key: 'tab-start' })
  expect(await ui.find({ key: 'tab-files' })).toBeDefined()
  await ui.unmount()
})

test('leno fehlt ganz: „nicht installiert“', async ($, on) => {
  engine(on, 'absent')
  const ui = await openFiles($)
  expect(await ui.find({ type: 'Text', text: /leno ist nicht installiert/ })).toBeDefined()
  await ui.unmount()
})

// ── Kennzahl auf der Startseite (overview-start AC-01, I-0011 T10) ────────────

test('Modell: Kennzahl „geänderte Dateien“ vor „aktive Worktrees“, nur mit gültiger Liste', () => {
  const kpis = [{ key: 'findings', label: 'Prüfmeldungen', value: 0 }, { key: 'worktrees', label: 'aktive Worktrees', value: 1 }]
  const state = (patch: object = {}) => ({ files: [], isRepo: true, count: 3, isStale: false, flash: [], ...patch })
  expect(withFilesKpi(kpis, state()).map(k => `${k.key}=${k.value}`)).toEqual(['findings=0', 'files=3', 'worktrees=1'])
  expect(withFilesKpi([], state({ count: 1 }))).toEqual([{ key: 'files', label: 'geänderte Dateien', labelOne: 'geänderte Datei', value: 1 }])
  // Ohne Liste, ohne Repo, veraltet oder mit Fehler fehlt sie, statt 0 zu zeigen.
  for (const bad of [null, state({ files: undefined }), state({ isRepo: false }), state({ isStale: true }), state({ problem: 'x' })]) {
    expect(withFilesKpi(kpis, bad).map(k => k.key)).toEqual(['findings', 'worktrees'])
  }
})

test('Startseite zeigt die geänderten Dateien als Kennzahl', async ($, on) => {
  engine(on, { exitCode: 0, stdout: out([{ path: 'a.md', change: 'added' }, { path: 'b.go', change: 'modified' }]) })
  const ui = await openFiles($)
  await ui.press({ key: 'tab-start' })
  expect(await ui.find({ type: 'Text', text: /^2 geänderte Dateien$/ })).toBeDefined()
  await ui.unmount()
})
