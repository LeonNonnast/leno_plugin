// Mehrere Repos in einem Arbeitsordner (Feature multi-repo): Auswahl oben rechts, „alle“ mit
// Summe, alle Reiter zeigen das gewählte Repo, Verweise mit dem Ordner des Repos davor; im Repo
// selbst keine Auswahl. Die Tests laufen ohne Dateisystem und Prozesse: jede Hook hier steht für
// die Engine.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { ALL, ALL_HINT, SEARCH_FROM, WORKSPACE_OLD, chosenRepo, instructionIn, judgeWorkspace, missingNote, nextWorkspace, parseWorkspace, refIn, repoOptions, repoPath, sumTitle, workspaceText } from '../hooks/workspace'
import { LENO_ABSENT } from '../hooks/model'

const WS = '/ws'

const kpi = (key: string, label: string, value: number, labelOne?: string) => ({ key, label, ...(labelOne ? { labelOne } : {}), value })

type Repo = { name: string; path?: string; message?: string; kpis?: object[]; worktreeOf?: string }
/** Ausgabe von `leno overview --workspace --json` (leno.workspace/1). */
function workspace(repos: Repo[], extra: object = {}) {
  return JSON.stringify({
    format: 'leno.workspace/1',
    name: 'ws',
    isWorkspace: true,
    message: '',
    kpis: [kpi('concepts', 'Vorhaben', 3), kpi('features', 'Features', 5, 'Feature')],
    missing: repos.filter(r => r.message).map(r => r.name),
    repos: repos.map(r => ({ name: r.name, path: r.path ?? r.name, message: r.message ?? '', worktreeOf: r.worktreeOf ?? '', kpis: r.kpis ?? [] })),
    ...extra,
  })
}

const TWO: Repo[] = [
  { name: 'alpha', kpis: [kpi('concepts', 'Vorhaben', 1), kpi('features', 'Features', 2)] },
  { name: 'beta', kpis: [kpi('concepts', 'Vorhaben', 2), kpi('features', 'Features', 3)] },
]

/** Ausgabe von `leno overview --json` eines Repos: ein ADR und ein Intent mit offenem Task. */
function overview(repo: string) {
  const objects = {
    format: 'leno.objects/1',
    types: ['adr', 'intent'],
    counts: { adr: 1, intent: 1, findings: 0 },
    objects: [
      { type: 'adr', id: 'ADR-0001', title: `Entscheidung ${repo}`, path: 'docs/adr/ADR-0001.md', line: 1, status: 'vorgeschlagen' },
      {
        type: 'intent', id: 'I-0001', title: `Arbeit ${repo}`, path: 'docs/intents/I-0001.md', line: 1, status: 'in_progress', kind: 'feature', feature: null,
        tasks: [{ id: 'T1', title: `Schritt ${repo}`, status: 'open', line: 9 }],
      },
    ],
    relations: [],
    findings: [],
  }
  return JSON.stringify({ format: 'leno.overview/1', kpis: [kpi('decisions', 'offene Entscheidungen', 1, 'offene Entscheidung')], concepts: [], objects })
}

/** Ausgabe von `leno changelog --json` eines Repos: ein Eintrag, ein Intent mit Commits, die fehlen. */
const changelog = (repo: string) =>
  JSON.stringify({
    format: 'leno.changelog/1',
    path: 'CHANGELOG.md',
    exists: true,
    entries: [{ type: 'changelog', id: '1.0', title: `1.0 ${repo}`, path: 'CHANGELOG.md', line: 3, items: [{ text: `Anfang ${repo}`, line: 4, section: '', intents: [] }], intents: [] }],
    pending: {
      since: { hash: 'abcdef0123456789abcdef0123456789abcdef01', subject: 'docs: Changelog' },
      count: 2,
      limit: 200,
      isLimited: false,
      isShallow: false,
      groups: [{ intent: 'I-0001', title: `Arbeit ${repo}`, path: 'docs/intents/I-0001.md', line: 1, status: 'in_progress', isKnown: true, count: 2, commits: [{ hash: '1111111111111111111111111111111111111111', subject: `feat: ${repo}` }] }],
      notes: [],
    },
    findings: [],
  })

const files = (path: string) => JSON.stringify({ format: 'leno.files/1', isRepo: true, count: 1, files: [{ path, change: 'modified' }] })

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 100, placement: 'dock', scroll: { offset: 0, bodyRows: 60 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

type Answer = { exitCode: number; stdout: string }
type Opts = {
  /** Antwort auf `leno overview --workspace --json`; fehlt: leno ohne diese Option (Exit 2). Änderbar im Test. */
  workspace?: Answer | 'absent' | 'timeout'
  /** git rev-parse findet ein Repo. */
  isRepo?: boolean
  /** Übersicht eines Repos, je Ordner; Standard: overview(<ordner>). */
  overview?: (cwd: string) => Promise<Answer> | Answer
  /** Antwort auf `leno changelog --json`, je Ordner; fehlt: leno ohne Antwort. */
  changelog?: (cwd: string) => Promise<Answer> | Answer
  /** Antwort auf `leno note next --json` bzw. `leno adr accept <id> --json`, je Ordner; fehlt: leno ohne Antwort. */
  noteNext?: (cwd: string) => Answer
  accept?: (cwd: string) => Answer
}

/** Engine-Ersatz: Sitzung in /ws; leno antwortet je Ordner (cwd) anders. */
function engine(on: On, opts: Opts) {
  const box = { text: '' }
  const fills: string[] = []
  const runs: string[] = []
  const statuses: (string | undefined)[] = []
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', (_, e) => {
    statuses.push(e.text)
    return { value: undefined }
  })
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: WS }))
  on('turn.complete', () => ({ text: '' }))
  on('classic.PostToolUse', () => ({}))
  on('process.run', async (_, e) => {
    const cwd = String(e.init?.cwd ?? '')
    const argv = e.argv.join(' ')
    runs.push(`${cwd}: ${argv}`)
    if (e.argv[0] === 'git') return res(opts.isRepo ? { exitCode: 0, stdout: `${WS}\n` } : { exitCode: 128, stdout: '' })
    if (argv === 'leno overview --workspace --json') {
      const w = opts.workspace ?? { exitCode: 2, stdout: '' }
      if (w === 'timeout') return { deny: 'process timed out' }
      return w === 'absent' ? { deny: 'spawn leno ENOENT' } : res(w)
    }
    const name = cwd.split('/').pop() ?? ''
    if (e.argv[1] === 'overview') return res(opts.overview ? await opts.overview(cwd) : { exitCode: 0, stdout: overview(name) })
    if (e.argv[1] === 'files') return res({ exitCode: 0, stdout: files(`${name}.md`) })
    if (e.argv[1] === 'changelog' && opts.changelog) return res(await opts.changelog(cwd))
    if (e.argv[1] === 'note' && e.argv[2] === 'next' && opts.noteNext) return res(opts.noteNext(cwd))
    if (e.argv[1] === 'adr' && e.argv[2] === 'accept' && opts.accept) return res(opts.accept(cwd))
    return { deny: 'spawn leno ENOENT' } // worktrees: hier nicht geprüft
  })
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)
    box.text += e.text
    return { isFilled: true }
  })
  return { fills, runs, statuses }
}

async function open($: any) {
  await $.session.start({ cwd: WS, surface: 'terminal', isInteractive: true })
  return $.command.run(typed)
}

const mount = ($: any) => $.ui.mount({ ...PANE, surface: 'terminal' })

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: Arbeitsordner lesen; im Repo selbst keine Auswahl (AC-04); unbrauchbare Antworten mit Grund', () => {
  const ok = parseWorkspace(workspace([...TWO, { name: 'gamma', message: 'Keine lesbare Übersicht: Ordner nicht lesbar' }]))
  expect(ok.info?.repos.map(r => r.path)).toEqual(['alpha', 'beta', 'gamma'])
  expect(ok.info?.repos[2]?.problem).toBe('Keine lesbare Übersicht: Ordner nicht lesbar')
  expect(ok.info?.kpis.map(k => k.value)).toEqual([3, 5])
  expect(ok.info?.missing).toEqual(['gamma'])
  expect(parseWorkspace(workspace(TWO, { isWorkspace: false }))).toEqual({})
  expect(parseWorkspace('kaputt').problem).toBe('kein gültiges JSON')
  expect(parseWorkspace(workspace(TWO, { format: 'leno.workspace/2' })).problem).toMatch(/neuere Fassung/)
  expect(parseWorkspace(workspace(TWO, { format: 'leno.overview/1' })).problem).toBe('unbekanntes Format')
  const run = (exitCode: number, stdout = '') => judgeWorkspace({ kind: 'done', exitCode, stdout, isTruncated: false })
  expect(run(2).problem).toBe(WORKSPACE_OLD)
  expect(judgeWorkspace({ kind: 'absent' }).problem).toBe(LENO_ABSENT)
  expect(run(1).problem).toMatch(/beendet mit Fehler 1/)
  expect(judgeWorkspace({ kind: 'timeout' }).problem).toMatch(/keine Antwort/)
  expect(judgeWorkspace({ kind: 'done', exitCode: 0, stdout: workspace(TWO), isTruncated: true }).problem).toMatch(/zu groß/)
  expect(run(0, workspace(TWO)).info?.repos.length).toBe(2)
})

test('Modell: nur einfache Ordnernamen sind wählbar; doppelte nur einmal', () => {
  expect(['alpha', 'a b', '../x', 'a/b', '.', '/abs', 'c:d', ''].map(repoPath)).toEqual(['alpha', '', '', '', '', '', '', ''])
  const w = parseWorkspace(workspace([{ name: 'gut' }, { name: 'mit Leerzeichen', path: 'mit Leerzeichen' }, { name: 'doppelt', path: 'gut' }]))
  expect(w.info?.repos.map(r => r.path)).toEqual(['gut', '', ''])
  expect(repoOptions(w.info!, ALL, '').map(o => o.label)).toEqual(['alle', 'gut'])
})

test('Modell: Auswahl mit Suche, gewähltes Repo bleibt drin; Verweise mit dem Repo davor; Summe nennt Fehlendes', () => {
  const info = parseWorkspace(workspace([{ name: 'Alpha' }, { name: 'beta' }, { name: 'gamma', message: 'kaputt' }])).info!
  expect(repoOptions(info, ALL, 'AL').map(o => o.value)).toEqual([ALL, 'Alpha'])
  expect(repoOptions(info, 'beta', 'al').map(o => o.value)).toEqual([ALL, 'Alpha', 'beta'])
  expect(chosenRepo(info, 'beta')?.name).toBe('beta')
  expect(chosenRepo(info, 'weg')).toBeUndefined()
  expect(chosenRepo(info, ALL)).toBeUndefined()
  expect(refIn('beta/')({ path: 'docs/a.md', line: 3 })).toBe('@file:beta/docs/a.md:3')
  expect(missingNote(info)).toBe('Ohne gamma: dieses Repo hat keine lesbare Übersicht.')
  expect(workspaceText(info)).toMatch(/^Summe über 3 Repos: 3 Vorhaben · 5 Features\nOhne gamma/)
  expect(workspaceText(info)).toMatch(/\ngamma: kaputt$/)
})

test('Modell: ein späterer Fehler ersetzt die gelesene Liste nicht, nur ohne Liste gilt er', () => {
  const good = parseWorkspace(workspace(TWO))
  const failed = judgeWorkspace({ kind: 'timeout' })
  const kept = nextWorkspace(good, failed)
  expect(kept.info).toBe(good.info)
  expect(kept.problem).toMatch(/keine Antwort .* zuletzt gelesene Liste/)
  expect(nextWorkspace(null, failed)).toBe(failed)
  expect(nextWorkspace(kept, good)).toBe(good)
  // Ist der Ordner inzwischen selbst ein Repo ({}), gilt das neue Ergebnis.
  expect(nextWorkspace(good, {})).toEqual({})
})

test('Modell: weitere Worktrees eines Repos stehen in der Liste, aber nicht in der Summe', () => {
  const info = parseWorkspace(workspace([...TWO, { name: 'alpha-x', worktreeOf: 'alpha' }, { name: 'alpha-y', worktreeOf: 'alpha' }])).info!
  expect(info.repos.map(r => r.worktreeOf)).toEqual(['', '', 'alpha', 'alpha'])
  expect(sumTitle(info)).toBe('Summe über 2 Repos (ohne 2 weitere Worktrees)')
  expect(sumTitle(parseWorkspace(workspace(TWO)).info!)).toBe('Summe über 2 Repos')
  expect(workspaceText(info)).toMatch(/\nalpha-x: .*Worktree von alpha, nicht in der Summe/)
})

// ── Im Bereich ────────────────────────────────────────────────────────────────

test('Arbeitsordner: Auswahl oben rechts mit „alle“; Start zeigt die Summe und jedes Repo (AC-02, AC-03)', async ($, on) => {
  const { runs, statuses } = engine(on, { workspace: { exitCode: 0, stdout: workspace(TWO) } })
  await open($)
  const ui = await mount($)
  const picker = await ui.find({ key: 'repo' })
  expect(picker?.type).toBe('Select')
  expect(picker?.props.value).toBe(ALL)
  expect((picker?.props.options as { label: string }[]).map(o => o.label)).toEqual(['alle', 'alpha', 'beta'])
  expect(await ui.find({ type: 'Text', text: /Summe über 2 Repos/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /^3 ?Vorhaben$/ })).toBeDefined()
  expect(await ui.find({ key: 'repo-alpha' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /1 Vorhaben · 2 Features/ })).toBeDefined()
  // Bei „alle“ zeigen die übrigen Reiter einen Hinweis; leno läuft nicht im Arbeitsordner selbst.
  await ui.press({ key: 'tab-work' })
  expect(await ui.find({ type: 'Text', text: ALL_HINT })).toBeDefined()
  await ui.press({ key: 'tab-files' })
  expect(await ui.find({ type: 'Text', text: ALL_HINT })).toBeDefined()
  await ui.unmount()
  expect(runs.filter(r => r.startsWith(`${WS}: leno`))).toEqual(runs.filter(r => r.endsWith('--workspace --json')))
  expect(statuses.at(-1)).toBe('alle 2 Repos')
})

test('Arbeitsordner: nach dem Umschalten zeigen alle Reiter das gewählte Repo, Verweise mit dem Repo davor (AC-02)', async ($, on) => {
  const { fills, runs } = engine(on, { workspace: { exitCode: 0, stdout: workspace(TWO) } })
  await open($)
  let ui = await mount($)
  await ui.select({ key: 'repo', value: 'alpha' })
  await ui.unmount()
  ui = await mount($)
  expect((await ui.find({ key: 'repo' }))?.props.value).toBe('alpha')
  expect(await ui.find({ type: 'Text', text: /ADR-0001 Entscheidung alpha/ })).toBeDefined()
  expect(runs).toContain(`${WS}/alpha: leno overview --json`)
  await ui.press({ key: 'row-task:I-0001/T1' })
  expect(fills).toEqual(['@file:alpha/docs/intents/I-0001.md:9 '])
  await ui.press({ key: 'tab-work' })
  expect(await ui.find({ type: 'Text', text: /Schritt alpha/ })).toBeDefined()
  await ui.press({ key: 'row-tree:none/tasks/intent:I-0001/task:T1' })
  expect(fills.at(-1)).toBe('@file:alpha/docs/intents/I-0001.md:9 ')
  await ui.press({ key: 'tab-files' })
  expect(await ui.find({ type: 'Text', text: /alpha\.md/ })).toBeDefined()
  expect(runs.some(r => r.startsWith(`${WS}/alpha: leno files`))).toBe(true)
  expect(runs.some(r => r.startsWith(`${WS}/alpha: leno worktrees`))).toBe(true)

  // Umschalten auf beta: nichts mehr von alpha.
  await ui.select({ key: 'repo', value: 'beta' })
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /beta\.md/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /alpha\.md/ })).toBeUndefined()
  await ui.press({ key: 'tab-start' })
  expect(await ui.find({ type: 'Text', text: /Entscheidung beta/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Entscheidung alpha/ })).toBeUndefined()

  // Zurück auf „alle“.
  await ui.select({ key: 'repo', value: ALL })
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /Summe über 2 Repos/ })).toBeDefined()
  await ui.unmount()
})

test('Arbeitsordner: Klick auf ein Repo bei „alle“ wählt es', async ($, on) => {
  engine(on, { workspace: { exitCode: 0, stdout: workspace(TWO) } })
  await open($)
  let ui = await mount($)
  await ui.press({ key: 'repo-beta' })
  await ui.unmount()
  ui = await mount($)
  expect((await ui.find({ key: 'repo' }))?.props.value).toBe('beta')
  expect(await ui.find({ type: 'Text', text: /Entscheidung beta/ })).toBeDefined()
  await ui.unmount()
})

test('Arbeitsordner: Repo ohne lesbare Übersicht erscheint mit Meldung, die Summe nennt, dass es fehlt', async ($, on) => {
  const repos = [...TWO, { name: 'gamma', message: 'Keine lesbare Übersicht: Ordner nicht lesbar' }]
  engine(on, { workspace: { exitCode: 0, stdout: workspace(repos) }, overview: () => ({ exitCode: 1, stdout: '' }) })
  await open($)
  let ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /Ohne gamma: dieses Repo hat keine lesbare Übersicht/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Keine lesbare Übersicht: Ordner nicht lesbar/ })).toBeDefined()
  // Liefert das gewählte Repo nichts, bleibt die Auswahl da, um zurückzuschalten.
  await ui.select({ key: 'repo', value: 'gamma' })
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /beendet mit Fehler 1/ })).toBeDefined()
  expect(await ui.find({ key: 'repo' })).toBeDefined()
  await ui.select({ key: 'repo', value: ALL })
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /Summe über 3 Repos/ })).toBeDefined()
  await ui.unmount()
})

test('Arbeitsordner: Ergebnis für das vorige Repo kommt zu spät und wird verworfen', async ($, on) => {
  const gates: Record<string, () => void> = {}
  const gated = (name: string) => new Promise<void>(r => (gates[name] = r))
  const waiting = { alpha: gated('alpha'), beta: gated('beta') }
  const settle = () => new Promise(r => setTimeout(r, 30))
  engine(on, {
    workspace: { exitCode: 0, stdout: workspace(TWO) },
    overview: async cwd => {
      const name = cwd.split('/').pop()! as 'alpha' | 'beta'
      await waiting[name]
      return { exitCode: 0, stdout: overview(name) }
    },
  })
  await open($)
  let ui = await mount($)
  await ui.select({ key: 'repo', value: 'alpha' })
  await settle()
  await ui.select({ key: 'repo', value: 'beta' })
  // alpha antwortet erst jetzt: Es erscheint nicht, beta wird noch gelesen.
  gates.alpha!()
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect((await ui.find({ key: 'repo' }))?.props.value).toBe('beta')
  expect(await ui.find({ type: 'Text', text: /Entscheidung alpha/ })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /Lese die Projektübersicht/ })).toBeDefined()
  gates.beta!()
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /Entscheidung beta/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Entscheidung alpha/ })).toBeUndefined()
  await ui.unmount()
})

test('Arbeitsordner: schlägt ein späteres Lesen der Repos fehl, bleiben Auswahl und gewähltes Repo', async ($, on) => {
  const opts: Opts = { workspace: { exitCode: 0, stdout: workspace(TWO) } }
  const { runs } = engine(on, opts)
  await open($)
  let ui = await mount($)
  await ui.select({ key: 'repo', value: 'alpha' })
  await ui.unmount()
  // Nach einer Antwort braucht leno zu lange.
  opts.workspace = 'timeout'
  ui = await mount($)
  await ui.press({ key: 'reload' })
  await ui.unmount()
  expect(runs.filter(r => r.endsWith('--workspace --json')).length).toBeGreaterThan(1)
  ui = await mount($)
  expect((await ui.find({ key: 'repo' }))?.props.value).toBe('alpha')
  expect(await ui.find({ type: 'Text', text: /Entscheidung alpha/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /keine Antwort in der erwarteten Zeit.*zuletzt gelesene Liste/ })).toBeDefined()
  // Klappt es wieder, verschwindet der Hinweis.
  opts.workspace = { exitCode: 0, stdout: workspace(TWO) }
  await ui.press({ key: 'reload' })
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /zuletzt gelesene Liste/ })).toBeUndefined()
  expect((await ui.find({ key: 'repo' }))?.props.value).toBe('alpha')
  await ui.unmount()
})

test('Arbeitsordner: ein weiterer Worktree steht mit Hinweis da und zählt nicht in der Summe', async ($, on) => {
  engine(on, { workspace: { exitCode: 0, stdout: workspace([...TWO, { name: 'alpha-x', worktreeOf: 'alpha' }]) } })
  await open($)
  const ui = await mount($)
  expect(await ui.find({ type: 'Text', text: 'Summe über 2 Repos (ohne 1 weiteren Worktree)' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Worktree von alpha, nicht in der Summe/ })).toBeDefined()
  expect(await ui.find({ key: 'repo-alpha-x' })).toBeDefined()
  await ui.unmount()
})

test('Arbeitsordner: bei vielen Repos filtert ein Suchfeld die Auswahl', async ($, on) => {
  const many = Array.from({ length: SEARCH_FROM + 2 }, (_, n) => ({ name: `repo-${String(n).padStart(2, '0')}` }))
  engine(on, { workspace: { exitCode: 0, stdout: workspace(many) } })
  await open($)
  let ui = await mount($)
  expect(((await ui.find({ key: 'repo' }))?.props.options as unknown[]).length).toBe(SEARCH_FROM + 3)
  await ui.input({ key: 'repo-search', text: '11', kind: 'change' })
  await ui.unmount()
  ui = await mount($)
  expect(((await ui.find({ key: 'repo' }))?.props.options as { label: string }[]).map(o => o.label)).toEqual(['alle', 'repo-11'])
  await ui.unmount()
})

test('Im Repo selbst: keine Auswahl, kein Aufruf für den Arbeitsordner, Übersicht wie bisher (AC-04)', async ($, on) => {
  const { runs, fills } = engine(on, { isRepo: true, workspace: { exitCode: 0, stdout: workspace(TWO) } })
  await open($)
  const ui = await mount($)
  expect(await ui.find({ key: 'repo' })).toBeUndefined()
  expect(runs.some(r => r.includes('--workspace'))).toBe(false)
  expect(await ui.find({ type: 'Text', text: /Entscheidung ws/ })).toBeDefined()
  await ui.press({ key: 'row-task:I-0001/T1' })
  expect(fills).toEqual(['@file:docs/intents/I-0001.md:9 '])
  await ui.unmount()
})

test('Ordner ohne Repo: Hinweis, keine Auswahl, Übersicht des Ordners wie bisher', async ($, on) => {
  engine(on, { workspace: { exitCode: 0, stdout: workspace([], { message: 'Dieser Ordner ist kein Repo und enthält keine Repos (direkte Unterordner mit Git).', kpis: [] }) } })
  await open($)
  const ui = await mount($)
  expect(await ui.find({ key: 'repo' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /enthält keine Repos/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Entscheidung ws/ })).toBeDefined()
  await ui.unmount()
})

test('leno kennt „--workspace“ noch nicht: Hinweis, Übersicht des Ordners wie bisher', async ($, on) => {
  engine(on, {})
  await open($)
  const ui = await mount($)
  expect(await ui.find({ key: 'repo' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /leno overview --workspace/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Entscheidung ws/ })).toBeDefined()
  await ui.unmount()
})

// ── Reiter Changelog im Arbeitsordner ─────────────────────────────────────────

test('Arbeitsordner: Changelog bei „alle“ nur ein Hinweis; ein verspätetes Ergebnis des vorigen Repos wird verworfen, parallele Anfragen werden ein Lauf', async ($, on) => {
  const gates: Record<string, () => void> = {}
  const waiting: Record<string, Promise<void>> = {
    alpha: new Promise<void>(r => (gates.alpha = r)),
    beta: new Promise<void>(r => (gates.beta = r)),
  }
  const settle = () => new Promise(r => setTimeout(r, 30))
  const { runs, fills } = engine(on, {
    workspace: { exitCode: 0, stdout: workspace(TWO) },
    changelog: async cwd => {
      const name = cwd.split('/').pop()!
      await waiting[name]
      return { exitCode: 0, stdout: changelog(name) }
    },
  })
  const changelogRuns = () => runs.filter(r => r.endsWith('leno changelog --json'))
  await open($)
  let ui = await mount($)
  // „alle“: der Reiter sagt, dass er ein Repo braucht; leno läuft nicht im Arbeitsordner.
  await ui.press({ key: 'tab-changelog' })
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: ALL_HINT })).toBeDefined()
  expect(changelogRuns()).toEqual([])

  // alpha wählen: der Lauf für alpha hängt.
  await ui.select({ key: 'repo', value: 'alpha' })
  await settle()
  expect(changelogRuns()).toEqual([`${WS}/alpha: leno changelog --json`])
  // Währenddessen auf beta umschalten und neu laden: zwei Anfragen, danach ein einziger Lauf für beta.
  await ui.select({ key: 'repo', value: 'beta' })
  await ui.press({ key: 'reload' })
  await settle()
  expect(changelogRuns().length).toBe(1)
  // alpha antwortet erst jetzt: Es erscheint nicht, beta wird noch gelesen.
  gates.alpha!()
  await settle()
  await ui.unmount()
  expect(changelogRuns()).toEqual([`${WS}/alpha: leno changelog --json`, `${WS}/beta: leno changelog --json`])
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /Arbeit alpha/ })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /Lese den Changelog/ })).toBeDefined()
  gates.beta!()
  await settle()
  await ui.unmount()
  expect(changelogRuns().length).toBe(2)
  ui = await mount($)
  expect((await ui.find({ key: 'repo' }))?.props.value).toBe('beta')
  expect(await ui.find({ type: 'Text', text: /Arbeit beta/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /alpha/ })).toBeUndefined()
  // Der Prompt nennt das Changelog und den Intent mit dem Ordner des Repos davor.
  await ui.press({ key: 'row-group:I-0001' })
  expect(fills).toEqual(['Ergänze beta/CHANGELOG.md um I-0001 (Arbeit beta) @file:beta/docs/intents/I-0001.md:1 '])
  await ui.press({ key: 'row-entry:0' })
  expect(fills.at(-1)).toBe('@file:beta/CHANGELOG.md:3 ')

  // Zurück auf „alle“: wieder nur der Hinweis, kein weiterer Lauf.
  await ui.select({ key: 'repo', value: ALL })
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: ALL_HINT })).toBeDefined()
  expect(changelogRuns().length).toBe(2)
  await ui.unmount()
})

test('Arbeitsordner: schlägt ein späteres Lesen des Changelogs fehl, bleiben die Daten mit „Stand veraltet“', async ($, on) => {
  let answer: Answer | undefined
  const settle = () => new Promise(r => setTimeout(r, 30))
  engine(on, {
    workspace: { exitCode: 0, stdout: workspace(TWO) },
    changelog: cwd => answer ?? { exitCode: 0, stdout: changelog(cwd.split('/').pop()!) },
  })
  await open($)
  let ui = await mount($)
  await ui.select({ key: 'repo', value: 'alpha' })
  await ui.press({ key: 'tab-changelog' })
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /Arbeit alpha/ })).toBeDefined()
  expect(await ui.find({ key: 'stale' })).toBeUndefined()
  answer = { exitCode: 1, stdout: '' }
  await ui.press({ key: 'reload' })
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ type: 'Text', text: /^Stand veraltet\. .*beendet mit Fehler 1/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Arbeit alpha/ })).toBeDefined()
  // Klappt es wieder, verschwindet der Hinweis.
  answer = undefined
  await ui.press({ key: 'reload' })
  await settle()
  await ui.unmount()
  ui = await mount($)
  expect(await ui.find({ key: 'stale' })).toBeUndefined()
  await ui.unmount()
})

// ── Commit-Anweisungen im Arbeitsordner ───────────────────────────────────────

const branchStep = (path: string, branch: string, done: string) => ({
  kind: 'branch',
  text: `Kein aktiver Intent auf der Basis „main“: Änderung an ${path} auf den kurzen Branch ${branch} bringen.`,
  branch,
  instruction: `${done}; die Änderung an ${path} gehört zu keinem Intent. Bringe nur diese Datei auf den kurzen Branch ${branch}.`,
})

test('Modell: Commit-Anweisung im Arbeitsordner nennt das Repo, im Repo selbst unverändert', () => {
  expect(instructionIn('alpha/', 'Committe x.')).toBe('Im Repo alpha: Committe x.')
  expect(instructionIn('', 'Committe x.')).toBe('Committe x.')
})

test('Arbeitsordner: Commit-Anweisungen aus Eingang und „annehmen“ nennen das gewählte Repo', async ($, on) => {
  const note = 'docs/inbox/N-0001-x.md'
  const noteNext = { format: 'leno.note-next/1', notes: [{ id: 'N-0001', path: note }], message: '', next: branchStep(note, 'docs/N-0001-inbox', 'Eingangseintrag N-0001 ist erfasst') }
  const adr = 'docs/adr/ADR-0001.md'
  const accepted = {
    format: 'leno.adr-accept/1', id: 'ADR-0001', changed: true, path: adr, line: 3, from: 'vorgeschlagen', message: 'ADR-0001 angenommen.', findings: [],
    next: branchStep(adr, 'docs/ADR-0001-accepted', 'Entscheidung ADR-0001 ist angenommen'),
  }
  const { fills } = engine(on, {
    workspace: { exitCode: 0, stdout: workspace(TWO) },
    // Ein leno, das den Eingang kennt (Typ note).
    overview: cwd => ({ exitCode: 0, stdout: overview(cwd.split('/').pop() ?? '').replace('"types":["adr","intent"]', '"types":["adr","intent","note"]') }),
    noteNext: () => ({ exitCode: 0, stdout: JSON.stringify(noteNext) }),
    accept: () => ({ exitCode: 0, stdout: JSON.stringify(accepted) }),
  })
  await open($)
  let ui = await mount($)
  await ui.select({ key: 'repo', value: 'alpha' })
  await ui.unmount()
  ui = await mount($)
  await ui.press({ key: 'tab-inbox' })
  await ui.press({ key: 'inbox-commit-instruction' })
  expect(fills.at(-1)).toBe(`Im Repo alpha: ${noteNext.next.instruction} `)
  await ui.press({ key: 'tab-work' })
  // „ohne Feature“ ist offen, weil I-0001 läuft.
  await ui.press({ key: 'row-tree:none/questions/adr:ADR-0001' })
  await ui.press({ key: 'accept-tree:none/questions/adr:ADR-0001' })
  await ui.press({ key: 'commit-instruction' })
  expect(fills.at(-1)).toBe(`Im Repo alpha: ${accepted.next.instruction} `)
  await ui.unmount()
})
