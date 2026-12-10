// Reines Modell des Reiters „Dateien“. Keine Engine-Imports, nur relative und Typ-Imports.
//
// Liest die Ausgabe von `leno files --json` (Vertrag leno.files/1, smr/contract/files.md) defensiv
// und hält fest, was zuletzt galt: die Liste, ob sie veraltet ist, und welche Zeilen gerade
// aufleuchten. Feature: docs/features/F-0003-files-view.md.

import type { FileChange, FileRow, FilesState } from '../types'
import { safePath, str } from './model'

export type { FileChange, FileRow, FilesState }

/** Vertrag, den dieses Modell liest. */
export const FILES_FORMAT = 'leno.files/1'

/** So viele Zeilen holt der Mod höchstens; die Gesamtzahl kommt trotzdem mit. */
export const FILES_LIMIT = 50

/** So lange leuchtet eine Zeile, die sich gerade geändert hat (Vorschlag, offen). */
export const FLASH_MS = 2000

/** So lange sammelt der Mod Schreibvorgänge, bevor er einmal neu liest. */
export const SETTLE_MS = 250

/** Wie lange leno files brauchen darf. */
export const FILES_TIMEOUT_MS = 10000

/** Zeichen je Art (Vorschlag, offen; dieselben wie in `leno files`). */
export const SYMBOL: Record<FileChange, string> = { added: '+', modified: 'M', deleted: '−', renamed: 'R' }

const CHANGES = new Set<string>(['added', 'modified', 'deleted', 'renamed'])

export interface FileList {
  isRepo: boolean
  /** Gesamtzahl, auch wenn `files` gekürzt ist. */
  count: number
  files: FileRow[]
}

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)

/** Liest die Ausgabe von leno files. Einträge ohne zulässigen Pfad oder bekannte Art entfallen. */
export function parseFiles(text: string): { list?: FileList; problem?: string } {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'kein gültiges JSON' }
  }
  if (!isObj(raw) || typeof raw.format !== 'string') return { problem: 'unbekanntes Format' }
  if (raw.format !== FILES_FORMAT) {
    return raw.format.startsWith('leno.files/')
      ? { problem: `neuere Fassung der Daten (${str(raw.format)}), bitte den Mod aktualisieren` }
      : { problem: 'unbekanntes Format' }
  }
  const files: FileRow[] = []
  for (const f of Array.isArray(raw.files) ? raw.files : []) {
    if (!isObj(f) || typeof f.change !== 'string' || !CHANGES.has(f.change)) continue
    const path = safePath(f.path)
    // Pfad unzulässig: als Text zeigen, aber ohne Klickziel. Ein Pfad mit `/` am Ende ist ein Ordner
    // (verschachteltes Repo): kein Verweis auf Datei und Zeile.
    const shown = path || str(f.path)
    if (!shown) continue
    const isFolder = /[\\/]$/.test(path)
    const row: FileRow = { path: shown, change: f.change as FileChange, isClickable: !!path && !isFolder && f.change !== 'deleted' }
    if (f.change === 'renamed') row.from = str(f.from)
    files.push(row)
  }
  const count = typeof raw.count === 'number' && Number.isInteger(raw.count) && raw.count >= files.length ? raw.count : files.length
  return { list: { isRepo: raw.isRepo !== false, count, files } }
}

/** Wie der Aufruf von `leno files --json` ausging. */
export type FilesRun =
  | { kind: 'absent' }
  | { kind: 'timeout' }
  | { kind: 'done'; exitCode: number; stdout: string; stderr: string; isTruncated: boolean }

/** Fehlt leno oder kennt es `files` noch nicht. */
export const FILES_LENO_MISSING =
  'Für die geänderten Dateien braucht es leno mit dem Befehl „leno files“. leno fehlt hier oder ist zu alt. Einrichten: im Ordner cli des Marketplace „go install ./cmd/leno“, danach neu laden.'

/** Beurteilt die Antwort von leno: Liste oder Grund, warum es keine gibt. */
export function judgeFiles(r: FilesRun): { list: FileList } | { problem: string } {
  const problem = (why: string) => ({ problem: `Die geänderten Dateien ließen sich nicht lesen: ${why}.` })
  if (r.kind === 'absent') return { problem: FILES_LENO_MISSING }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === 2) return { problem: FILES_LENO_MISSING }
  if (r.exitCode !== 0) {
    const why = str(r.stderr).replace(/^leno:\s*/, '')
    return problem(why || `beendet mit Fehler ${r.exitCode}`)
  }
  if (r.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseFiles(r.stdout)
  return parsed.list ? { list: parsed.list } : problem(parsed.problem ?? 'unbekanntes Format')
}

const keyOf = (f: FileRow) => `${f.change}:${f.from ?? ''}:${f.path}`

/**
 * Nächster Stand nach einem Lauf. Aufleuchten: Zeilen, die neu sind oder ihre Art geändert haben,
 * und Dateien, die der Agent seit dem letzten Lauf geschrieben hat. Beim ersten Lauf leuchtet
 * nichts. Ohne Liste bleibt die letzte sichtbar und gilt als veraltet.
 */
export function nextFiles(prev: FilesState | null, verdict: { list: FileList } | { problem: string }, touched: readonly string[]): FilesState {
  if ('problem' in verdict) {
    return prev?.files
      ? { ...prev, problem: verdict.problem, isStale: true, flash: [] }
      : { isRepo: true, count: 0, problem: verdict.problem, isStale: false, flash: [] }
  }
  const { list } = verdict
  let flash: string[] = []
  if (prev?.files) {
    const before = new Set(prev.files.map(keyOf))
    const wrote = new Set(touched)
    flash = list.files.filter(f => !before.has(keyOf(f)) || wrote.has(f.path)).map(f => f.path)
  }
  return { files: list.files, isRepo: list.isRepo, count: list.count, isStale: false, flash }
}

/** Pfad einer geschriebenen Datei (absolut) relativ zur Wurzel des Repos; außerhalb leer. */
export function relativeTo(root: string, file: unknown): string {
  if (typeof file !== 'string' || !root) return ''
  const base = root.replace(/[\\/]+$/, '')
  const norm = file.replace(/\\/g, '/')
  const prefix = `${base.replace(/\\/g, '/')}/`
  return norm.startsWith(prefix) ? safePath(norm.slice(prefix.length)) : ''
}

/** Zeilentext: Zeichen und Pfad, bei Umbenennung alter und neuer Pfad. */
export const fileText = (f: FileRow) => `${SYMBOL[f.change]} ${f.change === 'renamed' && f.from ? `${f.from} → ${f.path}` : f.path}`
