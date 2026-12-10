// Reines Modell des Reiters „Worktrees“. Keine Engine-Imports, nur relative Imports und Typ-Imports.
//
// Liest die Ausgabe von `leno worktrees --json` (Vertrag leno.worktrees/1, smr/contract/README.md)
// defensiv und baut daraus die Gruppen des Reiters und die Kennzahl „aktive Worktrees“. Zustände
// und Begründungen kommen fertig aus leno; hier wird nur angezeigt.

import type { Kpi, Row, Worktree, WorktreeList, Worktrees } from '../types'
import { str } from './model'
import type { LenoRun } from './model'

export type { Worktree, WorktreeList, Worktrees }

/** Zeile des Reiters; `dir` ist der Ordner als Klickziel. */
export type WorktreeRow = Row & { dir?: string }
export type WorktreeGroup = { key: string; title: string; rows: WorktreeRow[] }

/** Vertrag, den dieses Modell liest. */
export const WORKTREES_FORMAT = 'leno.worktrees/1'

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])
const count = (v: unknown): number | null => (typeof v === 'number' && Number.isInteger(v) && v >= 0 ? v : null)
const STATES = ['active', 'dormant', 'done'] as const

/**
 * Ordner eines Worktrees als Klickziel: nur absolut (`/…` oder Laufwerk), ohne `..`, ohne Leerraum
 * und Steuerzeichen. Sonst leer (kein Ziel). Die Regel steht im Vertrag leno.worktrees/1.
 */
export function safeDir(v: unknown): string {
  if (typeof v !== 'string' || v.length > 1000) return ''
  if (!/^(\/|[A-Za-z]:\/)/.test(v)) return ''
  if (/[\s\u0000-\u001f\u007f-\u009f\u200e\u200f\u2028\u2029\u202a-\u202e\u2066-\u2069]/.test(v)) return ''
  if (v.split('/').some(seg => seg === '..')) return ''
  return v
}

export interface WorktreesParse {
  list?: WorktreeList
  problem?: string
}

/** Liest die Worktree-Ausgabe. Einträge ohne Namen entfallen. */
export function parseWorktrees(text: string): WorktreesParse {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'kein gültiges JSON' }
  }
  if (!isObj(raw) || typeof raw.format !== 'string') return { problem: 'unbekanntes Format' }
  if (raw.format !== WORKTREES_FORMAT) {
    return raw.format.startsWith('leno.worktrees/')
      ? { problem: `neuere Fassung der Daten (${str(raw.format)}), bitte die Ansicht aktualisieren` }
      : { problem: 'unbekanntes Format' }
  }
  const worktrees: Worktree[] = []
  for (const w of arr(raw.worktrees)) {
    if (!isObj(w)) continue
    const name = str(w.name)
    const state = STATES.find(s => s === w.state)
    if (!name || !state) continue
    const c = isObj(w.lastCommit) ? w.lastCommit : null
    const path = safeDir(w.path)
    worktrees.push({
      path,
      isPathRejected: !path && typeof w.path === 'string' && w.path !== '',
      name,
      isMain: w.isMain === true,
      isMissing: w.isMissing === true,
      branch: typeof w.branch === 'string' ? str(w.branch) || null : null,
      ahead: count(w.ahead),
      behind: count(w.behind),
      changedFiles: count(w.changedFiles),
      lastCommit: c ? { subject: str(c.subject), time: str(c.time) } : null,
      state,
      reason: str(w.reason),
    })
  }
  const findings = arr(raw.findings).filter(isObj).map(f => str(f.message)).filter(Boolean)
  return { list: { base: str(raw.base) || 'main', baseFound: raw.baseFound !== false, worktrees, findings } }
}

/** Fehlt leno oder kennt es `worktrees` noch nicht. */
export const WORKTREES_MISSING =
  'Für die Worktrees braucht es leno mit dem Befehl „leno worktrees“. leno fehlt hier oder ist zu alt. Einrichten: im Ordner cli des Marketplace „go install ./cmd/leno“, danach neu laden.'

/** Wie der Aufruf von `leno worktrees --json` ausging, als Liste oder Hinweis. */
export function judgeWorktrees(r: LenoRun): WorktreesParse {
  const problem = (why: string) => ({ problem: `leno hat keine lesbare Liste der Worktrees geliefert (${why}).` })
  if (r.kind === 'absent') return { problem: WORKTREES_MISSING }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === 2) return { problem: WORKTREES_MISSING }
  if (r.exitCode !== 0) return problem(`beendet mit Fehler ${r.exitCode}`)
  if (r.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseWorktrees(r.stdout)
  return parsed.list ? parsed : problem(parsed.problem ?? 'unbekanntes Format')
}

const STATE_TITLE: Record<Worktree['state'], string> = { active: 'Aktiv', dormant: 'Ruhend', done: 'Erledigt' }
const STATE_TONE: Record<Worktree['state'], Row['tone']> = { active: 'normal', dormant: 'dim', done: 'success' }

/** Zeitabstand in Alltagssprache, z. B. „vor 3 Stunden“. */
export function ago(iso: string, now: number): string {
  const t = Date.parse(iso)
  if (!Number.isFinite(t)) return ''
  const min = Math.max(0, Math.round((now - t) / 60000))
  if (min < 1) return 'gerade eben'
  if (min < 60) return `vor ${min} Minute${min === 1 ? '' : 'n'}`
  const h = Math.round(min / 60)
  if (h < 48) return `vor ${h} Stunde${h === 1 ? '' : 'n'}`
  return `vor ${Math.round(h / 24)} Tagen`
}

/** Hinweis an Zeilen, deren Ordner kein Klickziel ist. */
export const NOT_CLICKABLE = 'nicht klickbar: Leerzeichen oder ungewöhnliche Zeichen im Ordnerpfad'

function noteOf(w: Worktree, now: number): string {
  const parts: string[] = []
  if (w.isMissing) parts.push('Ordner fehlt')
  parts.push(w.ahead !== null && w.behind !== null ? `${w.ahead} vor, ${w.behind} zurück` : 'Abstand unbekannt')
  if (w.changedFiles !== null) parts.push(`${w.changedFiles} offene Datei${w.changedFiles === 1 ? '' : 'en'}`)
  if (w.lastCommit) parts.push(`${ago(w.lastCommit.time, now)}: ${w.lastCommit.subject}`.replace(/^: /, ''))
  if (w.reason) parts.push(w.reason)
  if (w.isPathRejected) parts.push(NOT_CLICKABLE)
  return parts.join(' · ')
}

/** Kopfzeile des Reiters: Basis und Anzahl je Zustand. */
export function headOf(l: WorktreeList): string {
  const n = (s: Worktree['state']) => l.worktrees.filter(w => w.state === s).length
  return `Basis ${l.base} · ${n('active')} aktiv, ${n('dormant')} ruhend, ${n('done')} erledigt`
}

/** Gruppen des Reiters: aktiv, ruhend, erledigt; leere Gruppen entfallen. */
export function worktreeGroups(l: WorktreeList, now: number): WorktreeGroup[] {
  return STATES.map(s => ({
    key: `worktrees-${s}`,
    title: STATE_TITLE[s],
    rows: l.worktrees
      .map((w, n) => ({ w, n }))
      .filter(({ w }) => w.state === s)
      .map(({ w, n }) => ({
        // Gültige Ordner sind eindeutig; ohne Ordner macht die Stelle in der Liste den Schlüssel eindeutig.
        key: w.path ? `worktree:${w.path}` : `worktree:${n}:${w.name}`,
        // Ohne Branch unterscheidet erst der Ordnername gleich aussehende Zeilen.
        text: `${w.branch ?? `kein Branch (${w.name})`}${w.isMain ? ' (Haupt-Worktree)' : ''}`,
        note: noteOf(w, now),
        tone: w.isMissing ? 'warning' : STATE_TONE[s],
        ...(w.path ? { dir: w.path } : {}),
      })),
  })).filter(g => g.rows.length > 0)
}

/** Kennzahl der Startseite (Feature worktrees-view, AC-06). */
export function activeKpi(l: WorktreeList): Kpi {
  return { key: 'worktrees', label: 'aktive Worktrees', value: l.worktrees.filter(w => w.state === 'active').length }
}

/** Verweis für das Eingabefeld (Format vorläufig, wie `@file:` in model.ts). */
export const worktreeRef = (dir: string) => `@worktree:${dir}`

/** Was der Mod für den Reiter speichert: die Liste oder der Grund, warum es keine gibt. */
export function worktreesOf(r: WorktreesParse): Worktrees {
  return r.list ? { list: r.list } : { problem: r.problem ?? WORKTREES_MISSING }
}
