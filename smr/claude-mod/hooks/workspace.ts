// Reines Modell für einen Arbeitsordner mit mehreren Repos (Feature multi-repo). Keine
// Engine-Imports, nur relative Imports und Typ-Imports.
//
// Liest die Ausgabe von `leno overview --workspace --json` (Vertrag leno.workspace/1,
// smr/contract/README.md) defensiv: Liste der Repos für die Auswahl oben rechts, Kennzahlen je
// Repo und ihre Summe für „alle“. Gezählt wird nur in leno.

import type { Kpi, RepoEntry, Target, WorkspaceInfo, WorkspaceState } from '../types'
import { LENO_ABSENT, kpiText, kpisFrom, lenoOldFor, refOf, safePath, str } from './model'
import type { LenoRun } from './model'

export type { RepoEntry, WorkspaceInfo, WorkspaceState }

/** Vertrag, den dieses Modell liest. */
export const WORKSPACE_FORMAT = 'leno.workspace/1'

/** Wert der Auswahl „alle“. */
export const ALL = ''
export const ALL_LABEL = 'alle'

/** Ab so vielen Repos erscheint über der Auswahl ein Suchfeld (Vorschlag, offen). */
export const SEARCH_FROM = 10

/** leno kennt `overview --workspace` noch nicht; fehlt leno ganz, gilt LENO_ABSENT. */
export const WORKSPACE_OLD = `${lenoOldFor('leno overview --workspace')} Bis dahin zeigt die Übersicht nur diesen Ordner.`

/** Bei „alle“ zeigen die übrigen Reiter nichts, sondern diesen Hinweis (Vorschlag, offen). */
export const ALL_HINT = 'Bei „alle“ zeigt nur Start etwas: die Summe und jedes Repo. Wähle oben rechts ein Repo, dann zeigt dieser Reiter dieses Repo.'

/** Statuszeile bei „alle“. */
export const allStatus = (info: WorkspaceInfo) => `alle ${info.repos.length} Repos`

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])

/**
 * Ordner eines Repos als Wert der Auswahl: ein einzelner Ordnername, der auch als Teil eines
 * Verweises taugt (wie `safePath`, ohne `/`, nicht `.`). Sonst leer: Das Repo erscheint, ist aber
 * nicht wählbar.
 */
export function repoPath(v: unknown): string {
  const p = safePath(v)
  return p && !/[\\/]/.test(p) && p !== '.' ? p : ''
}

/** Liest die Ausgabe von `leno overview --workspace --json`. */
export function parseWorkspace(text: string): WorkspaceState {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'kein gültiges JSON' }
  }
  if (!isObj(raw) || typeof raw.format !== 'string') return { problem: 'unbekanntes Format' }
  if (raw.format !== WORKSPACE_FORMAT) {
    return raw.format.startsWith('leno.workspace/')
      ? { problem: `neuere Fassung der Daten (${str(raw.format)}), die diese Ansicht noch nicht kennt` }
      : { problem: 'unbekanntes Format' }
  }
  // Ist der Ordner selbst ein Repo, gibt es keine Auswahl (AC-04).
  if (raw.isWorkspace !== true) return {}
  const repos: RepoEntry[] = []
  const seen = new Set<string>()
  for (const r of arr(raw.repos)) {
    if (!isObj(r)) continue
    const name = str(r.name)
    if (!name) continue
    let path = repoPath(r.path)
    if (seen.has(path)) path = ''
    if (path) seen.add(path)
    repos.push({ name, path, kpis: kpisFrom(r.kpis), problem: str(r.message), worktreeOf: str(r.worktreeOf) })
  }
  return {
    info: {
      name: str(raw.name),
      repos,
      kpis: kpisFrom(raw.kpis),
      missing: arr(raw.missing).map(str).filter(Boolean),
      message: str(raw.message),
    },
  }
}

/** Wie der Aufruf ausging: Arbeitsordner, nichts (kein Arbeitsordner) oder ein Hinweis. */
export function judgeWorkspace(r: LenoRun): WorkspaceState {
  const problem = (why: string) => ({ problem: `leno hat keine lesbare Liste der Repos geliefert (${why}).` })
  if (r.kind === 'absent') return { problem: LENO_ABSENT }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === 2) return { problem: WORKSPACE_OLD }
  if (r.exitCode !== 0) return problem(`beendet mit Fehler ${r.exitCode}`)
  if (r.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseWorkspace(r.stdout)
  return parsed.problem ? problem(parsed.problem) : parsed
}

/**
 * Neuer Stand nach einem Lesen: Schlägt es fehl, nachdem es schon eine Liste gab, bleibt diese samt
 * Auswahl stehen, und der Fehler erscheint nur als Hinweis.
 */
export function nextWorkspace(prev: WorkspaceState | null | undefined, next: WorkspaceState): WorkspaceState {
  if (!next.problem || !prev?.info) return next
  return { info: prev.info, problem: `${next.problem} Gezeigt wird die zuletzt gelesene Liste.` }
}

/** Gibt es eine Auswahl? Nur in einem Arbeitsordner mit mindestens einem Repo. */
export const hasChoice = (ws: WorkspaceState | null | undefined): ws is { info: WorkspaceInfo } => !!ws?.info && ws.info.repos.length > 0

/** Das gewählte Repo; bei „alle“ oder einem Repo, das es nicht mehr gibt, keins. */
export function chosenRepo(info: WorkspaceInfo, sel: string): RepoEntry | undefined {
  return sel === ALL ? undefined : info.repos.find(r => r.path === sel)
}

/** Ordner des Repos auf dem Rechner. */
export const repoDir = (root: string, path: string) => `${root.replace(/[\\/]+$/, '')}/${path}`

/** Was vor jeden Pfad eines Repos gehört, damit der Verweis vom Arbeitsordner aus stimmt. */
export const prefixOf = (path: string) => (path ? `${path}/` : '')

/** Verweis auf Datei und Zeile vom Arbeitsordner aus (`@file:<repo>/<pfad>:<zeile>`). */
export const refIn =
  (prefix: string) =>
  (t: Target): string =>
    refOf({ ...t, path: prefix + t.path })

/**
 * Commit-Anweisung vom Arbeitsordner aus: Die Pfade darin gelten im Repo, also steht das Repo davor
 * (wie beim Prompt des Changelogs); im Repo selbst unverändert.
 */
export const instructionIn = (prefix: string, text: string): string =>
  prefix ? `Im Repo ${prefix.replace(/\/+$/, '')}: ${text}` : text

/**
 * Einträge der Auswahl: „alle“, dann jedes wählbare Repo, auf die Suche passend (Groß- und
 * Kleinschreibung egal). Das gewählte bleibt immer drin.
 */
export function repoOptions(info: WorkspaceInfo, sel: string, search: string): { value: string; label: string }[] {
  const q = str(search).toLowerCase()
  const fits = (r: RepoEntry) => r.path === sel || !q || r.name.toLowerCase().includes(q)
  return [{ value: ALL, label: ALL_LABEL }, ...info.repos.filter(r => r.path && fits(r)).map(r => ({ value: r.path, label: r.name }))]
}

/**
 * Worüber die Summe geht, z. B. „Summe über 3 Repos“; weitere Worktrees eines Repos zählen nicht
 * mit, sonst stünde dasselbe Projekt mehrfach darin.
 */
export function sumTitle(info: WorkspaceInfo): string {
  const extra = info.repos.filter(r => r.worktreeOf).length
  const n = info.repos.length - extra
  const base = `Summe über ${n} ${n === 1 ? 'Repo' : 'Repos'}`
  return extra ? `${base} (ohne ${extra} ${extra === 1 ? 'weiteren Worktree' : 'weitere Worktrees'})` : base
}

/** Zusatz zu einem Repo, das ein weiterer Worktree ist. */
export const worktreeNote = (r: RepoEntry) => (r.worktreeOf ? `Worktree von ${r.worktreeOf}, nicht in der Summe` : '')

/** Kennzahlen als Zeile, z. B. „4 Vorhaben · 2 Features“. */
export const kpiLine = (kpis: readonly Kpi[]) => kpis.map(kpiText).join(' · ')

/** Hinweis, wenn Repos in der Summe fehlen (Grenzfall „keine lesbare Übersicht“). */
export function missingNote(info: WorkspaceInfo): string {
  if (!info.missing.length) return ''
  return `Ohne ${info.missing.join(', ')}: ${info.missing.length === 1 ? 'dieses Repo hat' : 'diese Repos haben'} keine lesbare Übersicht.`
}

/** Die Übersicht bei „alle“ als reiner Text, für Oberflächen ohne Bereich. */
export function workspaceText(info: WorkspaceInfo): string {
  const note = missingNote(info)
  return [
    `${sumTitle(info)}: ${kpiLine(info.kpis)}`,
    ...(note ? [note] : []),
    '',
    ...info.repos.map(r => `${r.name}: ${[r.problem || kpiLine(r.kpis), worktreeNote(r)].filter(Boolean).join(' · ')}`),
  ].join('\n')
}
