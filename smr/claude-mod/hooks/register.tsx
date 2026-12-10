// Mod „Projektübersicht“: zeigt neben dem Chat, was im Repo ansteht, in Reitern (Start, Architektur,
// Arbeit, Changelog, Dateien, Worktrees, Abläufe, Eingang). Die Daten kommen aus `leno overview --json` (Kennzahlen,
// Konzepte und alle Objekte in einem Aufruf), `leno worktrees --json`, für den Changelog aus
// `leno changelog --json` (nur solange dieser Reiter offen ist) und für die geänderten Dateien aus
// `leno files --json`; fehlt leno oder ist es zu alt, steht ein Hinweis da. Der Mod liest keine
// Markdown-Dateien.
//
// Jeder Reiter steht in hooks/tabs/<name>.tsx; hier liegen Laden, Reiterleiste und Tasten
// (← und → blättern, 1 bis 8 wählen, r lädt neu; im Reiter Architektur Backspace zurück). Neu
// gelesen wird nach jeder Antwort, die geänderten Dateien zusätzlich kurz nach jedem Schreiben
// einer Datei (Edit, Write).
//
// Ist der Arbeitsordner selbst kein Repo, enthält aber Repos, liest der Mod dazu
// `leno overview --workspace --json` und zeigt oben rechts eine Auswahl der Repos und „alle“
// (Feature multi-repo). Ein gewähltes Repo zeigen alle Reiter wie ein einzelnes; bei „alle“ zeigt
// Start die Summe und jedes Repo.
//
// Der Reiter „Abläufe“ liest `leno workflows --json` und `leno skills --json`, sobald er gewählt
// wird (und beim Neu laden, solange er gewählt ist); die Vorschau fragt `leno workflow render`.

import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register, Timer } from 'claude-code'

import type { FilesState, Loaded, Place, ShowState, Target, TreeNode, WorkFilter } from '../types'
import { judgeChangelog, nextChangelog } from './changelog'
import { FILES_LIMIT, FILES_TIMEOUT_MS, FLASH_MS, SETTLE_MS, judgeFiles, nextFiles, relativeTo } from './files'
import { inboxOf } from './inbox'
import { judgeInboxNext } from './inbox-next'
import type { FilesRun } from './files'
import { LENO_TIMEOUT_MS, NO_DATA, archBack, archOpen, isExpanded, judgeOverview, lenoMissing, lenoNotInPath, lenoOldFor, lenoOldWithOther, plainText, refOf, str, viewOf } from './model'
import { TABS, stepTab, tabIndex } from './tabs'
import { allRepos, repoPicker } from './tabs/all'
import { SHOW_TIMEOUT_MS, judgeShow } from './show'
import { ADR_ID, SHOW_ID, acceptedText, judgeAccept, nextFilter, workOf } from './work'
import { EMPTY_BUILDER, RENDER_TIMEOUT_MS, addPick, stepHasInput, chooseWorkflow, judgeRender, judgeWorkflows, objectPicks, promptText, renderArgs, skillPicks, stepsOf, toggleMulti, togglePick, withValue } from './workflows'
import type { Builder } from './workflows'
import { activeKpi, judgeWorktrees, worktreeRef, worktreesOf } from './worktrees'
import { ALL, allStatus, chosenRepo, hasChoice, judgeWorkspace, nextWorkspace, prefixOf, refIn, repoDir, workspaceText } from './workspace'

const PANE = 'project-overview'
const TITLE = 'Projektübersicht'

const loaded = atom({ plugin: 'project-overview', key: 'loaded' } as const, null, { shape: 'loaded-10' })
/** Wurzel des Repos (ohne Git der Arbeitsordner), einmal je Sitzung ermittelt. */
const placeAtom = atom({ plugin: 'project-overview', key: 'place' } as const, null, { shape: 'place-1' })
/** Repos des Arbeitsordners; null, solange nicht gelesen oder der Ordner selbst ein Repo ist. */
const workspaceAtom = atom({ plugin: 'project-overview', key: 'workspace' } as const, null, { shape: 'workspace-1' })
/** Gewähltes Repo im Arbeitsordner (Ordner); ALL heißt „alle“. Gilt für die ganze Sitzung (Vorschlag, offen). */
const repoAtom = atom({ plugin: 'project-overview', key: 'repo' } as const, ALL)
/** Suche über der Auswahl der Repos. */
const repoSearchAtom = atom({ plugin: 'project-overview', key: 'repoSearch' } as const, '')
/** Einträge und „Noch nicht im Changelog“ für den Reiter „Changelog“. */
const changelogAtom = atom({ plugin: 'project-overview', key: 'changelog' } as const, null, { shape: 'changelog-1' })
/** Reiter „Eingang“: nächster Schritt für noch nicht committete Einträge (leno note next). */
const inboxNextAtom = atom({ plugin: 'project-overview', key: 'inboxNext' } as const, null, { shape: 'inbox-next-1' })
/** Geänderte Dateien für den Reiter „Dateien“. */
const filesAtom = atom({ plugin: 'project-overview', key: 'files' } as const, null, { shape: 'files-1' })
/** Gewählter Reiter (Index in TABS). */
const tabAtom = atom({ plugin: 'project-overview', key: 'tab' } as const, 0)
/** Auf- oder zugeklappte Konzepte der Startseite, nur wo jemand geklickt hat. */
const expandedAtom = atom({ plugin: 'project-overview', key: 'expanded' } as const, {})
/** Ergebnis der letzten Aktion im Bereich (z. B. „annehmen“). */
const noticeAtom = atom({ plugin: 'project-overview', key: 'notice' } as const, '')
/** Commit-Anweisung nach „annehmen“ ohne aktiven Intent (Knopf im Reiter Arbeit); gilt wie die Meldung. */
const instructionAtom = atom({ plugin: 'project-overview', key: 'instruction' } as const, '')
/** Filter des Reiters „Arbeit“: beim Öffnen „Offen“ (Vorschlag, offen), danach bleibt die Wahl. */
const filterAtom = atom({ plugin: 'project-overview', key: 'filter' } as const, 'open' as WorkFilter)
/** Details aus `leno show` je Kennung (Reiter Arbeit); gelten bis zum nächsten Neuladen (Vorschlag, offen). */
const detailsAtom = atom({ plugin: 'project-overview', key: 'details' } as const, {} as Record<string, ShowState>, { shape: 'details-1' })
/** Reiter Architektur: Weg der geöffneten Komponenten (zuletzt geöffnete zuletzt). */
const archAtom = atom({ plugin: 'project-overview', key: 'arch' } as const, [] as string[])
/** Reiter „Abläufe“: Liste aus leno; null, solange sie nicht gelesen ist. */
const workflowsAtom = atom({ plugin: 'project-overview', key: 'workflows' } as const, null, { shape: 'workflows-1' })
/** Reiter „Abläufe“: gewählter Ablauf, Schritt, Werte, Kontext und Vorschau. */
const builderAtom = atom({ plugin: 'project-overview', key: 'builder' } as const, EMPTY_BUILDER, { shape: 'builder-1' })

/**
 * Wurzel des Git-Repos des Arbeitsordners (ohne Git der Arbeitsordner). Quelle ist placeAtom, also
 * einmal je Sitzung gefragt; gleichzeitige Fragen teilen sich nur die gerade laufende Abfrage.
 */
let placeAsking: Promise<Place> | undefined
function placeOf($: EngineInterface): Promise<Place> {
  if (placeAsking) return placeAsking
  const asking = (async () => {
    const known = await read($, placeAtom)
    if (known) return known
    const cwd = await $.session.cwd()
    const r = await $.process.run(['git', 'rev-parse', '--show-toplevel'], { cwd, timeoutMs: 5000 }).catch(() => undefined)
    const isRepo = !!(r && r.exitCode === 0 && r.stdout.trim())
    const place = { root: isRepo ? r!.stdout.trim() : cwd, isRepo }
    await update($, placeAtom, () => place)
    return place
  })()
  placeAsking = asking
  // Danach gilt wieder placeAtom: kein Wert über die Sitzung hinaus im Modul.
  void asking.catch(() => undefined).finally(() => {
    if (placeAsking === asking) placeAsking = undefined
  })
  return asking
}

/** Welchen Ordner die Reiter zeigen und was vor jeden Pfad eines Verweises gehört. */
type Where = { root: string; prefix: string; isAll: boolean }

/** Das Repo der Sitzung; im Arbeitsordner das gewählte Repo oder bei „alle“ keins. */
async function whereOf($: EngineInterface): Promise<Where> {
  const place = await placeOf($)
  const ws = place.isRepo ? null : await read($, workspaceAtom)
  if (!hasChoice(ws)) return { root: place.root, prefix: '', isAll: false }
  const repo = chosenRepo(ws.info, await read($, repoAtom))
  return repo ? { root: repoDir(place.root, repo.path), prefix: prefixOf(repo.path), isAll: false } : { root: place.root, prefix: '', isAll: true }
}

/** Was leno liefern soll; workspace ist `leno overview --workspace`. */
type LenoCommand = 'overview' | 'worktrees' | 'workspace'
const ARGV: Record<LenoCommand, string[]> = {
  overview: ['leno', 'overview', '--json'],
  worktrees: ['leno', 'worktrees', '--json'],
  workspace: ['leno', 'overview', '--workspace', '--json'],
}

/**
 * Ordner, in denen `go install` leno ablegt, in dieser Reihenfolge: $GOBIN, das erste $GOPATH/bin,
 * ~/go/bin (Feature nested-overview; GOBIN und GOPATH: Vorschlag, offen).
 */
async function goBins($: EngineInterface): Promise<string[]> {
  const get = async (v: Promise<string | undefined>) => ((await v.catch(() => undefined)) ?? '').trim()
  const gobin = await get($.env.get('GOBIN'))
  const gopath = (await get($.env.get('GOPATH'))).split(':')[0] ?? ''
  const home = await get($.env.get('HOME'))
  return [...new Set([gobin, gopath && `${gopath}/bin`, home && `${home}/go/bin`].filter(d => d.startsWith('/')))]
}

/** Ein Aufruf von leno samt Ordner, aus dem es kam, wenn nicht aus dem PATH. */
type Ran = { run: FilesRun; from?: string }

async function spawn($: EngineInterface, argv: string[], cwd: string, timeoutMs: number): Promise<FilesRun> {
  const started = Date.now()
  try {
    const r = await $.process.run(argv, { cwd, timeoutMs })
    return { kind: 'done', exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr, isTruncated: r.isStdoutTruncated }
  } catch (err) {
    // Abgelehnt heißt: startet nicht (leno fehlt) oder läuft noch nach der Frist.
    const msg = err instanceof Error ? err.message : String(err)
    const isTimeout = /time|still running/i.test(msg) || Date.now() - started >= timeoutMs - 500
    return isTimeout ? { kind: 'timeout' } : { kind: 'absent' }
  }
}

/**
 * Startet leno: zuerst aus dem PATH; fehlt es dort, aus den Ordnern von `go install` (AC-06). Ein
 * dort liegendes, aber nicht ausführbares leno gilt wie keines.
 */
async function lenoRun($: EngineInterface, args: string[], cwd: string, timeoutMs: number): Promise<Ran> {
  const first = await spawn($, ['leno', ...args], cwd, timeoutMs)
  if (first.kind !== 'absent') return { run: first }
  for (const dir of await goBins($)) {
    const r = await spawn($, [`${dir}/leno`, ...args], cwd, timeoutMs)
    if (r.kind !== 'absent') return { run: r, from: dir }
  }
  return { run: first }
}

/**
 * Ist das leno im PATH zu alt, eines aus `go install` aber nicht: dessen Ordner, damit der Hinweis es
 * nennt (Vorschlag, offen). Das leno im PATH gilt trotzdem.
 */
async function newerElsewhere($: EngineInterface, args: string[], cwd: string): Promise<string | undefined> {
  for (const dir of await goBins($)) {
    const r = await spawn($, [`${dir}/leno`, ...args], cwd, LENO_TIMEOUT_MS)
    if (r.kind === 'done' && r.exitCode === 0) return dir
  }
  return undefined
}

const runLeno = ($: EngineInterface, root: string, command: LenoCommand): Promise<Ran> =>
  lenoRun($, ARGV[command].slice(1), root, LENO_TIMEOUT_MS)

/**
 * Fügt Objekte und Worktrees zur fertigen Ansicht oder zum Grund, warum es keine gibt. Die Worktrees
 * haben ihren eigenen Hinweis; die Kennzahl „aktive Worktrees“ kommt nur dazu, wenn leno sie
 * geliefert hat. `other`: Ordner eines passenden leno, wenn das im PATH zu alt ist.
 */
function compose(objects: Ran | undefined, worktrees: Loaded['worktrees'], other?: string): Loaded {
  if (!objects) return { problem: 'Lese die Projektübersicht …', worktrees }
  const verdict = judgeOverview(objects.run)
  // leno nur aus einem Ordner von `go install`: Daten zeigen und sagen, wie es in den PATH kommt.
  const note = objects.from ? { lenoNote: lenoNotInPath(objects.from) } : {}
  // Kennzahlen kommen aus leno (overview), nicht aus der eigenen Zählung; „aktive Worktrees“ aus leno worktrees.
  if ('start' in verdict) {
    const view = { ...viewOf(verdict.objects), kpis: [...verdict.start.kpis] }
    if (worktrees?.list) view.kpis.push(activeKpi(worktrees.list))
    return { view, start: verdict.start, work: workOf(verdict.objects), inbox: inboxOf(verdict.objects), worktrees, ...note }
  }
  if ('problem' in verdict) return { problem: verdict.problem, worktrees, ...note }
  // Fehlt leno oder ist es zu alt – nie beides in einem Hinweis (AC-07).
  if (verdict.why === 'old' && other) return { problem: lenoOldWithOther(other), worktrees }
  return { problem: lenoMissing(verdict.why), worktrees, ...note }
}

/**
 * Liest Startseite (mit allen Objekten) und Worktrees aus leno, beide gleichzeitig und unabhängig: Was zuerst fertig ist,
 * erscheint zuerst (`publish`), bis dahin bleibt der vorige Stand der Worktrees stehen. So wartet
 * die Übersicht nicht auf langsame Worktrees und umgekehrt.
 */
async function load($: EngineInterface, publish: (l: Loaded) => Promise<void>): Promise<Loaded> {
  const { root, isAll } = await whereOf($)
  // Bei „alle“ gibt es nur die Summe aus `leno overview --workspace`.
  if (isAll) return { isAll: true }
  let objects: Ran | undefined
  let other: string | undefined
  let worktrees = (await read($, loaded))?.worktrees
  // Nacheinander schreiben, jeweils den neuesten Stand: Ein früher gebautes Ergebnis überschreibt
  // nie ein späteres.
  let chain = Promise.resolve()
  const show = () => (chain = chain.then(() => publish(compose(objects, worktrees, other))))
  await Promise.all([
    runLeno($, root, 'overview').then(async r => {
      // Zu alt im PATH: Gibt es ein passendes leno aus `go install`, nennt der Hinweis es.
      if (!r.from && r.run.kind === 'done' && r.run.exitCode === 2) other = await newerElsewhere($, ARGV.overview.slice(1), root)
      objects = r
      return show()
    }),
    runLeno($, root, 'worktrees').then(r => {
      worktrees = worktreesOf(judgeWorktrees(r.run))
      return objects ? show() : undefined
    }),
  ])
  await chain
  return compose(objects, worktrees, other)
}

// Neu laden nur einmal gleichzeitig: Wer während eines Laufs fragt, bekommt einen weiteren Lauf
// danach; geschrieben wird nur das Ergebnis der jüngsten Generation (ein Repowechsel zählt sie
// hoch). Ein Lauf gilt als beendet im selben Schritt, in dem er zum letzten Mal prüft, ob noch
// jemand gefragt hat (finally in der Schleifenfunktion); so geht keine Frage dazwischen verloren.
// Dasselbe Muster gilt für die Dateien und die Repos des Arbeitsordners.
let generation = 0
let inFlight: Promise<Loaded> | undefined
let isWanted = false

function refresh($: EngineInterface): Promise<Loaded> {
  if (inFlight) {
    isWanted = true
    return inFlight
  }
  inFlight = refreshRuns($)
  return inFlight
}

async function refreshRuns($: EngineInterface): Promise<Loaded> {
  try {
    let now: Loaded
    do {
      isWanted = false
      now = await refreshOnce($)
    } while (isWanted)
    return now
  } finally {
    // Läuft erst nach dem ersten await, also nachdem inFlight gesetzt ist.
    inFlight = undefined
  }
}

async function refreshOnce($: EngineInterface): Promise<Loaded> {
  const mine = ++generation
  const publish = async (l: Loaded) => {
    if (mine !== generation) return
    await update($, loaded, () => l)
    const ws = l.isAll ? await read($, workspaceAtom) : null
    $.ui.status(l.view?.status ?? (hasChoice(ws) ? allStatus(ws.info) : undefined))
  }
  return load($, publish)
    .then(async l => {
      if (l.isAll) await publish(l)
      return l
    })
    .catch(async () => {
      const failed = { problem: NO_DATA }
      await publish(failed)
      return failed
    })
}

// ── Geänderte Dateien ─────────────────────────────────────────────────────────

/** Die Meldung von „annehmen“ gilt nur bis zum nächsten Neu laden, Reiter- oder Repowechsel. */
async function clearNotice($: EngineInterface): Promise<void> {
  await update($, noticeAtom, () => '')
  await update($, instructionAtom, () => '')
}

/** Werkzeuge, nach denen die Liste neu gelesen wird: Der Agent hat eine Datei geschrieben. */
const WRITING_TOOLS = ['Edit', 'Write', 'NotebookEdit']

async function runFiles($: EngineInterface, root: string): Promise<FilesRun> {
  return (await lenoRun($, ['files', '--json', '--limit', String(FILES_LIMIT)], root, FILES_TIMEOUT_MS)).run
}

/** Seit dem letzten Lauf geschriebene Dateien (relativ zum Repo); sie leuchten nach dem Lauf auf. */
const touched = new Set<string>()
/** Zählt, wie oft das Repo gewechselt wurde: Ein Ergebnis für das vorige Repo wird verworfen. */
let epoch = 0
let filesInFlight: Promise<void> | undefined
let isFilesWanted = false
let settleTimer: Timer | undefined
let flashTimer: Timer | undefined

/** Liest die geänderten Dateien; ein Lauf zur Zeit, wer währenddessen fragt, bekommt einen weiteren. */
function refreshFiles($: EngineInterface): Promise<void> {
  if (filesInFlight) {
    isFilesWanted = true
    return filesInFlight
  }
  filesInFlight = refreshFilesRuns($)
  return filesInFlight
}

async function refreshFilesRuns($: EngineInterface): Promise<void> {
  try {
    do {
      isFilesWanted = false
      await refreshFilesOnce($)
    } while (isFilesWanted)
  } finally {
    filesInFlight = undefined
  }
}

async function refreshFilesOnce($: EngineInterface): Promise<void> {
  const mine = epoch
  const where = await whereOf($)
  // Bei „alle“ zeigt der Reiter Dateien nur einen Hinweis.
  if (where.isAll) return
  const wrote = [...touched]
  touched.clear()
  const verdict = await runFiles($, where.root)
    .then(judgeFiles)
    .catch(() => ({ problem: 'Die geänderten Dateien ließen sich nicht lesen.' }))
  if (mine !== epoch) return
  let now: FilesState | undefined
  await update($, filesAtom, prev => (now = nextFiles(prev, verdict, wrote)))
  if (now?.flash.length) unflashLater($)
}

/** Nach FLASH_MS hört das Aufleuchten auf; ein neues Aufleuchten startet die Frist neu. */
function unflashLater($: EngineInterface): void {
  flashTimer?.cancel()
  try {
    flashTimer = $.clock.after(FLASH_MS, () => {
      flashTimer = undefined
      void update($, filesAtom, s => (s && s.flash.length ? { ...s, flash: [] } : s)).catch(() => undefined)
    })
  } catch {
    flashTimer = undefined
  }
}

/** Nach einem Schreiben: kurz sammeln, dann einmal neu lesen (mehrere Schreibvorgänge, ein Lauf). */
function afterWrite($: EngineInterface, path: string): void {
  if (path) touched.add(path)
  if (settleTimer) return
  try {
    settleTimer = $.clock.after(SETTLE_MS, () => {
      settleTimer = undefined
      void refreshFiles($).catch(() => undefined)
    })
  } catch {
    settleTimer = undefined
    void refreshFiles($).catch(() => undefined)
  }
}

// ── Changelog (Feature changelog-view) ───────────────────────────────────────

// Gelesen wird nur, solange der Reiter offen ist: beim Wechsel dorthin, nach jeder Antwort und mit r.
// Ein Lauf zur Zeit; wer währenddessen fragt, bekommt einen weiteren. Ein Ergebnis für das vorige
// Repo wird verworfen (epoch).
let changelogInFlight: Promise<void> | undefined
let isChangelogWanted = false

const isChangelogTab = async ($: EngineInterface) => TABS[wrap(await read($, tabAtom))]?.key === 'changelog'

function refreshChangelog($: EngineInterface): Promise<void> {
  if (changelogInFlight) {
    isChangelogWanted = true
    return changelogInFlight
  }
  changelogInFlight = (async () => {
    try {
      do {
        isChangelogWanted = false
        await refreshChangelogOnce($)
      } while (isChangelogWanted)
    } finally {
      changelogInFlight = undefined
    }
  })()
  return changelogInFlight
}

async function refreshChangelogOnce($: EngineInterface): Promise<void> {
  if (!(await isChangelogTab($))) return
  const mine = epoch
  const where = await whereOf($)
  // Bei „alle“ sagt der Reiter nur, dass er ein Repo braucht.
  if (where.isAll) return
  const verdict = judgeChangelog((await lenoRun($, ['changelog', '--json'], where.root, LENO_TIMEOUT_MS)).run)
  if (mine !== epoch) return
  await update($, changelogAtom, prev => nextChangelog(prev, verdict))
}

// ── Eingang nach dem Erfassen (Feature inbox, AC-13) ─────────────────────────

// Wie der Changelog: gelesen wird nur, solange der Reiter „Eingang“ offen ist, beim Wechsel dorthin,
// nach jeder Antwort und mit r; ein Lauf zur Zeit, ein Ergebnis für das vorige Repo wird verworfen.
let inboxNextInFlight: Promise<void> | undefined
let isInboxNextWanted = false

const isInboxTab = async ($: EngineInterface) => TABS[wrap(await read($, tabAtom))]?.key === 'inbox'

function refreshInboxNext($: EngineInterface): Promise<void> {
  if (inboxNextInFlight) {
    isInboxNextWanted = true
    return inboxNextInFlight
  }
  inboxNextInFlight = (async () => {
    try {
      do {
        isInboxNextWanted = false
        await refreshInboxNextOnce($)
      } while (isInboxNextWanted)
    } finally {
      inboxNextInFlight = undefined
    }
  })()
  return inboxNextInFlight
}

async function refreshInboxNextOnce($: EngineInterface): Promise<void> {
  if (!(await isInboxTab($))) return
  const mine = epoch
  const where = await whereOf($)
  if (where.isAll) return
  const next = judgeInboxNext((await lenoRun($, ['note', 'next', '--json'], where.root, LENO_TIMEOUT_MS)).run)
  if (mine !== epoch) return
  await update($, inboxNextAtom, () => next)
}

// ── Mehrere Repos (Feature multi-repo) ────────────────────────────────────────

// Repos des Arbeitsordners: ein Lauf zur Zeit, Ergebnisse also in der Reihenfolge der Läufe.
let wsInFlight: Promise<void> | undefined
let isWsWanted = false

/** Liest die Repos des Arbeitsordners; im Repo selbst nichts (AC-04). */
function refreshWorkspace($: EngineInterface): Promise<void> {
  if (wsInFlight) {
    isWsWanted = true
    return wsInFlight
  }
  wsInFlight = refreshWorkspaceRuns($)
  return wsInFlight
}

async function refreshWorkspaceRuns($: EngineInterface): Promise<void> {
  try {
    do {
      isWsWanted = false
      await refreshWorkspaceOnce($)
    } while (isWsWanted)
  } finally {
    wsInFlight = undefined
  }
}

/** Schlägt ein späterer Lauf fehl, bleiben Liste und Auswahl stehen; der Fehler wird ein Hinweis. */
async function refreshWorkspaceOnce($: EngineInterface): Promise<void> {
  const place = await placeOf($)
  if (place.isRepo) return
  const ws = judgeWorkspace((await runLeno($, place.root, 'workspace')).run)
  await update($, workspaceAtom, prev => nextWorkspace(prev, ws))
}

/** Liest Übersicht und Dateien des gezeigten Repos neu. */
const refreshRepo = ($: EngineInterface) => Promise.all([refresh($), refreshFiles($).catch(() => undefined)]).then(([now]) => now)

/**
 * Liest Repos des Arbeitsordners und Übersicht und Dateien neu. Beim ersten Mal erst die Repos, weil
 * erst sie sagen, was die Reiter zeigen; danach beides gleichzeitig, damit viele Repos das gewählte
 * nicht aufhalten.
 */
async function refreshAll($: EngineInterface): Promise<Loaded> {
  const ws = refreshWorkspace($).catch(() => undefined)
  if (!(await read($, workspaceAtom))) await ws
  const [, now] = await Promise.all([ws, refreshRepo($)])
  return now
}

/**
 * Wählt ein Repo oder „alle“: Alles Gelesene des vorigen gilt nicht mehr, Ergebnisse, die noch
 * unterwegs sind, werden verworfen; danach lesen alle Reiter das neue Repo.
 */
async function selectRepo($: EngineInterface, path: string): Promise<void> {
  if ((await read($, repoAtom)) === path) return
  generation++
  epoch++
  touched.clear()
  await update($, repoAtom, () => path)
  await update($, loaded, () => null)
  await update($, filesAtom, () => null)
  await update($, changelogAtom, () => null)
  await update($, inboxNextAtom, () => null)
  await update($, archAtom, () => [])
  await update($, expandedAtom, () => ({}))
  await update($, detailsAtom, () => ({}))
  await update($, workflowsAtom, () => null)
  await update($, builderAtom, () => EMPTY_BUILDER)
  await clearNotice($)
  await Promise.all([refreshRepo($), refreshChangelog($).catch(() => undefined), refreshInboxNext($).catch(() => undefined)])
  if (await isFlowsTab($)) await refreshWorkflows($)
}

/** Hängt Text an das Eingabefeld des Chats an; vorhandener Text bleibt, nichts wird abgeschickt. */
async function fillChat($: EngineInterface, text: string): Promise<void> {
  const box = await $.prompt.read().catch(() => ({ text: '' }))
  const sep = box.text && !/\s$/.test(box.text) ? ' ' : ''
  const filled = await $.prompt.fill({ text: `${sep}${text} `, mode: 'append' }).catch(() => ({ isFilled: false }))
  if (!filled.isFilled) $.ui.toast(`Konnte nichts ins Eingabefeld legen: ${text}`)
}

/** Legt eine Referenz auf Datei und Zeile ins Eingabefeld des Chats; im Arbeitsordner mit dem Repo davor. */
const toChat = ($: EngineInterface, t: Target, prefix: string) => fillChat($, prefix ? refIn(prefix)(t) : refOf(t))

/** Wie lange `leno adr accept` brauchen darf. */
const ACCEPT_TIMEOUT_MS = 10000

/**
 * Nimmt eine Entscheidung an: `leno adr accept <id> --json` ändert nur die Statuszeile, prüft
 * danach und nennt den nächsten Schritt; committet wird nie. Ohne aktiven Intent kommt dazu die
 * Commit-Anweisung für den Knopf (Feature feature-tree, AC-13). Kennt leno `--json` noch nicht,
 * gilt seine Textausgabe. Das Ergebnis steht im Bereich; danach wird neu gelesen.
 */
async function accept($: EngineInterface, id: string): Promise<void> {
  if (!ADR_ID.test(id)) return
  await clearNotice($)
  await update($, noticeAtom, () => `Nehme ${id} an …`)
  const root = (await whereOf($)).root
  const run = (await lenoRun($, ['adr', 'accept', id, '--json'], root, ACCEPT_TIMEOUT_MS)).run
  const result = judgeAccept(id, run) ?? acceptedText(id, (await lenoRun($, ['adr', 'accept', id], root, ACCEPT_TIMEOUT_MS)).run)
  await update($, noticeAtom, () => result.notice)
  await update($, instructionAtom, () => result.instruction ?? '')
  await refresh($)
  // Offene Details (auch die dieser Entscheidung) zeigen danach den neuen Status.
  await refreshDetails($)
}

// ── Details per Klick (Feature feature-tree) ──────────────────────────────────

/** Schlüssel, unter dem im Bereich steht, ob die Details einer Zeile aufgeklappt sind. */
const detailsKey = (nodeKey: string) => `details:${nodeKey}`
/** Kennung aus einem solchen Schlüssel, z. B. details:tree:…/adr:ADR-0003 → ADR-0003; sonst leer. */
const detailsId = (key: string) => (key.startsWith('details:') ? (/\/(?:adr|intent):([^/]+)$/.exec(key)?.[1] ?? '') : '')

/** Liest die Details einer Kennung aus `leno show <kennung> --json`; bis dahin „wird gelesen“. */
async function loadDetails($: EngineInterface, id: string): Promise<void> {
  if (!SHOW_ID.test(id)) return
  const mine = epoch
  const where = await whereOf($)
  if (where.isAll) return
  const known = (await read($, detailsAtom))[id]
  if (!known) await update($, detailsAtom, m => ({ ...m, [id]: { isLoading: true } }))
  const state = judgeShow((await lenoRun($, ['show', id, '--json'], where.root, SHOW_TIMEOUT_MS)).run)
  if (mine !== epoch) return
  await update($, detailsAtom, m => ({ ...m, [id]: state }))
}

/** Klappt die Details einer Zeile auf oder zu; beim Aufklappen holt es sie, wenn sie fehlen. */
async function toggleDetails($: EngineInterface, n: TreeNode): Promise<void> {
  const key = detailsKey(n.key)
  let isOpen = false
  await update($, expandedAtom, m => {
    isOpen = !m[key]
    return { ...m, [key]: isOpen }
  })
  if (!isOpen || !n.show) return
  const known = (await read($, detailsAtom))[n.show]
  // Fehlt der Eintrag oder schlug das Lesen fehl (nicht „nicht gefunden“), neu versuchen.
  if (!known || (known.problem && !known.isMissing)) await loadDetails($, n.show)
}

/**
 * Nach dem Neuladen: die Details, die gerade aufgeklappt sind, neu holen; bis dahin bleiben die
 * alten stehen. Die übrigen werden verworfen und beim nächsten Aufklappen neu geholt.
 */
async function refreshDetails($: EngineInterface): Promise<void> {
  const expanded = await read($, expandedAtom)
  const open = new Set(
    Object.entries(expanded)
      .filter(([, isOpen]) => isOpen)
      .map(([key]) => detailsId(key))
      .filter(id => SHOW_ID.test(id)),
  )
  await update($, detailsAtom, m => Object.fromEntries(Object.entries(m).filter(([id]) => open.has(id))))
  await Promise.all([...open].map(id => loadDetails($, id).catch(() => undefined)))
}

const wrap = (n: number) => ((n % TABS.length) + TABS.length) % TABS.length

const selectTab = async ($: EngineInterface, n: number) => {
  await clearNotice($)
  await update($, tabAtom, () => wrap(n))
  // Der Changelog wird erst gelesen, wenn jemand den Reiter öffnet.
  void refreshChangelog($).catch(() => undefined)
  void refreshInboxNext($).catch(() => undefined)
  if (TABS[wrap(n)]?.key === 'workflows') await refreshWorkflows($).catch(() => undefined)
}

/** Neu laden von außen (Knopf, Sitzung, Antwort): alte Meldung weg, dann lesen. */
async function reload($: EngineInterface): Promise<Loaded> {
  await clearNotice($)
  void refreshChangelog($).catch(() => undefined)
  void refreshInboxNext($).catch(() => undefined)
  const now = await refreshAll($)
  await refreshDetails($)
  if (await isFlowsTab($)) await refreshWorkflows($).catch(() => undefined)
  return now
}

// ── Abläufe (Feature workflow-builder) ────────────────────────────────────────

const isFlowsTab = async ($: EngineInterface) => TABS[wrap(await read($, tabAtom))]?.key === 'workflows'

/** Liest Abläufe und Skills des gezeigten Repos; bei „alle“ nichts (der Reiter sagt, dass er ein Repo braucht). */
async function refreshWorkflows($: EngineInterface): Promise<void> {
  const mine = epoch
  const where = await whereOf($)
  if (where.isAll) return
  const [wf, sk] = await Promise.all([
    lenoRun($, ['workflows', '--json'], where.root, LENO_TIMEOUT_MS),
    lenoRun($, ['skills', '--json'], where.root, LENO_TIMEOUT_MS),
  ])
  if (mine !== epoch) return
  await update($, workflowsAtom, () => judgeWorkflows(wf.run, sk.run))
}

/** Ändert die Wahl; jede Änderung macht eine alte Vorschau ungültig. */
const changeBuilder = ($: EngineInterface, f: (b: Builder) => Builder) =>
  update($, builderAtom, b => ({ ...f(b), preview: undefined }))

/** Der gewählte Ablauf aus der zuletzt gelesenen Liste. */
async function chosenWorkflow($: EngineInterface) {
  const b = await read($, builderAtom)
  return (await read($, workflowsAtom))?.list?.find(w => w.name === b.name)
}

/** Zählt die Aufrufe von `leno workflow render`; nur der zuletzt gestartete darf die Vorschau füllen. */
let renderSeq = 0

/** Geht zu einem Schritt; in der Vorschau setzt leno den Prompt zusammen. */
async function setStep($: EngineInterface, n: number): Promise<void> {
  const w = await chosenWorkflow($)
  if (!w) return
  const steps = stepsOf(w)
  const step = Math.min(Math.max(n, 0), steps.length - 1)
  await changeBuilder($, b => ({ ...b, step }))
  if (steps[step] !== 'preview') return
  const b = await read($, builderAtom)
  const args = renderArgs(w, b)
  const mine = epoch
  const request = ++renderSeq
  await update($, builderAtom, x => ({ ...x, preview: { notes: [], isLoading: true, request } }))
  const ran = await lenoRun($, args, (await whereOf($)).root, RENDER_TIMEOUT_MS)
  if (mine !== epoch) return
  // Nur der eigene Lauf, und nur, wenn sich die Wahl inzwischen nicht geändert hat: Jede Änderung
  // verwirft die Vorschau, ein neuer Lauf bekommt eine neue Kennung.
  await update($, builderAtom, x => (x.preview?.isLoading && x.preview.request === request ? { ...x, preview: judgeRender(ran.run) } : x))
}

/** Legt den Prompt der Vorschau ins Eingabefeld; abgeschickt wird nie von selbst (AC-12). */
async function fillPrompt($: EngineInterface): Promise<void> {
  const p = (await read($, builderAtom)).preview
  if (p?.prompt) await fillChat($, promptText(p))
}

/** Ändert den Kontext des gewählten Ablaufs. */
async function withWorkflow($: EngineInterface, f: (w: NonNullable<Awaited<ReturnType<typeof chosenWorkflow>>>, b: Builder) => Builder): Promise<void> {
  const w = await chosenWorkflow($).catch(() => undefined)
  if (w) await changeBuilder($, b => f(w, b)).catch(() => undefined)
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({
      name: 'project-overview',
      description: 'Projektübersicht neben dem Chat öffnen: Start, Architektur, Arbeit, Changelog, Dateien, Worktrees, Abläufe',
    })
    const started = await next(e)
    void reload($).catch(() => undefined)
    return started
  })

  // Nach jeder Antwort neu lesen: Dateien können sich geändert haben.
  on('turn.complete', async ($, e, next) => {
    const done = await next(e)
    void reload($).catch(() => undefined)
    return done
  })

  // Nach jedem Schreiben einer Datei die geänderten Dateien neu lesen (Feature files-view, AC-02).
  on('classic.PostToolUse', { tool_name: WRITING_TOOLS }, async ($, e, next) => {
    const done = await next(e)
    const input = (typeof e.tool_input === 'object' && e.tool_input !== null ? e.tool_input : {}) as { file_path?: unknown; notebook_path?: unknown }
    const where = await whereOf($).catch(() => undefined)
    if (where && !where.isAll) afterWrite($, relativeTo(where.root, input.file_path ?? input.notebook_path))
    return done
  }).catch(($, e, next) => next(e)) // nur Beobachter: nie etwas blockieren

  on('command.run', { command: 'project-overview' }, async $ => {
    const now = await reload($)
    const opened = await $.ui.open({ id: PANE, title: TITLE, focus: true })
    const ws = now.isAll ? await read($, workspaceAtom) : null
    if (hasChoice(ws)) return { text: opened.isPlaced ? `Projektübersicht geöffnet · ${allStatus(ws.info)}.` : workspaceText(ws.info) }
    if (opened.isPlaced) return { text: now.view ? `Projektübersicht geöffnet · ${now.view.status}.` : (now.problem ?? NO_DATA) }
    return { text: now.view ? plainText(now.view) : (now.problem ?? NO_DATA) }
  })

  // ← und → blättern durch die Reiter, solange der Bereich die Tasten hat.
  on('ui.key', { component: 'Pane', requestId: PANE, key: ['left', 'right'] }, async ($, e, next) => {
    // Im Reiter „Abläufe“ bewegen ← und → in einem Textfeld den Cursor.
    if ((await isFlowsTab($)) && stepHasInput(await chosenWorkflow($), await read($, builderAtom))) return next(e)
    await selectTab($, stepTab(wrap(await read($, tabAtom)), e.key === 'left' ? 'left' : 'right'))
    return {}
  })

  // Backspace geht im Reiter Architektur eine Ebene zurück; oben bleibt alles, wie es ist.
  on('ui.key', { component: 'Pane', requestId: PANE, key: 'backspace' }, async ($, e, next) => {
    if (TABS[wrap(await read($, tabAtom))]?.key !== 'architecture') return next(e)
    const now = await read($, loaded)
    await update($, archAtom, p => archBack(now?.view?.architecture, p))
    return {}
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const ui = $.ui.resolve(e)
    const { Box, Button, Text } = ui
    const isWidget = e.props.placement === 'widget'
    const now = await read($, loaded)

    // Arbeitsordner mit Repos: Auswahl oben rechts (AC-02); im Repo selbst keine (AC-04).
    const place = await read($, placeAtom)
    const ws = place && !place.isRepo ? await read($, workspaceAtom) : null
    const choice = hasChoice(ws) ? ws.info : undefined
    const repo = choice ? chosenRepo(choice, await read($, repoAtom)) : undefined
    const isAll = !!choice && !repo
    const prefix = repo ? prefixOf(repo.path) : ''
    const picker = choice
      ? repoPicker(
          ui,
          choice,
          repo ? repo.path : ALL,
          await read($, repoSearchAtom),
          path => void selectRepo($, path).catch(() => undefined),
          text => void update($, repoSearchAtom, () => text),
        )
      : null
    // Hinweis zum Arbeitsordner: leno zu alt oder keine Repos darin; die Übersicht zeigt dann den Ordner selbst.
    const wsNote = [ws?.problem || (ws?.info && !choice ? ws.info.message : ''), now?.lenoNote ?? '']
      .filter((t, n, all) => t && all.indexOf(t) === n && t !== now?.problem)
      .join(' ')
    const note = wsNote ? (
      <Text key="ws-note" dimColor wrap="wrap">
        {wsNote}
      </Text>
    ) : null
    const reloadButton = <Button key="reload" label="Neu laden" hotkey="r" plain dimColor onPress={() => reload($)} />

    if (isWidget && choice && isAll) return <Text wrap="truncate-end">{allStatus(choice)}</Text>
    if (!now && !isAll) {
      if (isWidget || !picker) return <Text dimColor>Lese die Projektübersicht …</Text>
      return (
        <Box flexDirection="column">
          <Box flexDirection="row" justifyContent="flex-end">{picker}</Box>
          <Text dimColor>Lese die Projektübersicht …</Text>
        </Box>
      )
    }
    const v = isAll ? undefined : now?.view
    // Ohne Objektansicht bleibt der Reiter Worktrees erreichbar, wenn seine Liste da ist.
    if (!isAll && !v && (isWidget || !now?.worktrees?.list)) {
      return (
        <Box flexDirection="column">
          {!isWidget && picker ? (
            <Box flexDirection="row" justifyContent="flex-end">
              {picker}
            </Box>
          ) : null}
          {isWidget ? null : note}
          <Text color="warning" wrap="wrap">{now?.problem ?? NO_DATA}</Text>
          {reloadButton}
        </Box>
      )
    }
    if (v && isWidget) return <Text wrap="truncate-end">{v.status}</Text>

    const at = wrap(await read($, tabAtom))
    const tab = TABS[at]!
    const chosen = await read($, expandedAtom)
    const flowsData = tab.key === 'workflows' ? await read($, workflowsAtom) : null
    const builder = await read($, builderAtom)
    const flows = flowsData
      ? {
          data: flowsData,
          builder,
          choose: (name: string) =>
            void (async () => {
              const w = (await read($, workflowsAtom))?.list?.find(x => x.name === name)
              if (w) await update($, builderAtom, () => chooseWorkflow(w))
            })().catch(() => undefined),
          setStep: (n: number) => void setStep($, n).catch(() => undefined),
          setValue: (field: string, value: string) => void withWorkflow($, (w, b) => withValue(w, b, field, value)),
          toggleValue: (field: string, value: string) =>
            void withWorkflow($, (w, b) => {
              const fd = w.fields.find(x => x.name === field)
              return fd ? withValue(w, b, field, toggleMulti(fd, b.values[field], value)) : b
            }),
          toggleSkill: (name: string) => void withWorkflow($, (w, b) => ({ ...b, skills: togglePick(skillPicks(w, b), name) })),
          addSkill: (name: string) => void withWorkflow($, (w, b) => ({ ...b, skills: addPick(skillPicks(w, b), name) })),
          toggleObject: (path: string) => void withWorkflow($, (w, b) => ({ ...b, objects: togglePick(objectPicks(w, b), path) })),
          addObject: (path: string) => void withWorkflow($, (w, b) => ({ ...b, objects: addPick(objectPicks(w, b), path) })),
          fill: () => void fillPrompt($).catch(() => undefined),
        }
      : undefined
    const ref = refIn(prefix)
    let body
    if (choice && isAll) body = allRepos(ui, choice, tab.key, path => void selectRepo($, path).catch(() => undefined))
    else if (now && (v || tab.withoutView)) {
      body = tab.render({
        ui,
        loaded: now,
        files: tab.key === 'files' || tab.key === 'start' ? await read($, filesAtom) : null,
        toChat: t => void toChat($, t, prefix),
        ref,
        toChatWorktree: dir => void fillChat($, worktreeRef(dir)),
        isOpen: (key, index) => isExpanded(chosen, key, index),
        toggle: (key, index) => void update($, expandedAtom, m => ({ ...m, [key]: !isExpanded(m, key, index) })),
        isOpenOr: (key, atStart) => chosen[key] ?? atStart,
        toggleOr: (key, atStart) => void update($, expandedAtom, m => ({ ...m, [key]: !(m[key] ?? atStart) })),
        fill: text => void fillChat($, text),
        accept: id => void accept($, id).catch(() => undefined),
        changelog: tab.key === 'changelog' ? await read($, changelogAtom) : null,
        inboxNext: tab.key === 'inbox' ? await read($, inboxNextAtom) : null,
        prefix,
        notice: await read($, noticeAtom),
        instruction: await read($, instructionAtom),
        filter: await read($, filterAtom),
        details: tab.key === 'work' ? await read($, detailsAtom) : {},
        isDetailsOpen: key => chosen[detailsKey(key)] === true,
        toggleDetails: n => void toggleDetails($, n).catch(() => undefined),
        toggleFilter: () => void update($, filterAtom, nextFilter),
        ...(flows ? { flows } : {}),
        openTab: key => {
          // Unbekannter Schlüssel: nichts tun, statt über wrap(-1) den letzten Reiter zu öffnen.
          const n = tabIndex(key)
          if (n >= 0) void selectTab($, n).catch(() => undefined)
        },
        arch: {
          path: await read($, archAtom),
          open: key => void update($, archAtom, p => archOpen(v?.architecture, p, key)),
          back: () => void update($, archAtom, p => archBack(v?.architecture, p)),
        },
      })
    } else body = <Text color="warning" wrap="wrap">{now?.problem ?? NO_DATA}</Text>
    return (
      <Box flexDirection="column">
        <Box flexDirection="row" justifyContent="space-between" gap={2} marginBottom={1}>
          <Box flexDirection="row" gap={2} flexWrap="wrap" flexShrink={1}>
            {TABS.map((t, n) => (
              <Button key={`tab-${t.key}`} label={t.label} hotkey={String(n + 1)} plain dimColor={n !== at} onPress={() => selectTab($, n)} />
            ))}
          </Box>
          {picker}
        </Box>
        {note}
        {body}
        <Box flexDirection="row" gap={2} marginTop={1}>
          <Text dimColor>{`← → oder 1–${TABS.length} wechseln den Reiter.`}</Text>
          {reloadButton}
        </Box>
      </Box>
    )
  })
}
