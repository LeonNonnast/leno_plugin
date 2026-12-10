// Reines Modell der Projektübersicht. Keine Engine-Imports – wird auch von smr/vscode gebündelt.
// Erlaubt sind nur relative Imports und Typ-Imports (ein Test prüft das). Die Datei liegt im
// Mod-Ordner, weil der Plugin-Cache von Claude Code nur diesen Ordner mitnimmt.
//
// Liest die Objektausgabe (smr/contract/README.md) defensiv und baut daraus Kennzahlen und
// Gruppen. Die Oberflächen lesen keine Markdown-Dateien; erkannt und ausgelesen wird nur in leno.

import type { Group, Kpi, Row, Target, View } from '../types'

export type { Group, Kpi, Row, Target, View }

export type ObjectType = 'concept' | 'feature' | 'adr' | 'intent'

export interface Task { id: string; title: string; status: string; line: number }
export interface Criterion { id: string; line: number; text: string; isProposal: boolean }
export interface Finding { path: string; line: number | null; kind: string; message: string }

export interface Item {
  type: ObjectType
  id: string
  title: string
  /** Relativer, geprüfter Pfad; leer, wenn der gelieferte Pfad unzulässig war (dann kein Klickziel). */
  path: string
  line: number
  summary: string
  status: string
  tasks: Task[]
  criteria: Criterion[]
  progress: { covered: number; total: number; isKnown: boolean }
  intents: string[]
  feature: string | null
}

export interface Objects {
  isPreview: boolean
  items: Item[]
  findings: Finding[]
}

export interface ParseResult {
  objects?: Objects
  /** Warum die Daten unbrauchbar sind, in Alltagssprache. */
  problem?: string
}

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])

// Steuerzeichen, Zeilentrenner und Richtungszeichen: würden die Anzeige verschieben oder fälschen.
const CONTROL_CHARS = '\\u0000-\\u001f\\u007f-\\u009f\\u200e\\u200f\\u2028\\u2029\\u202a-\\u202e\\u2066-\\u2069'
const CONTROL_ALL = new RegExp(`[${CONTROL_CHARS}]`, 'g')
const UNSAFE_IN_PATH = new RegExp(`[\\s:${CONTROL_CHARS}]`)

/** Text für die Anzeige: ohne Steuerzeichen, auf eine Zeile zusammengezogen. */
export function str(v: unknown): string {
  return typeof v === 'string' ? v.replace(CONTROL_ALL, ' ').replace(/\s+/g, ' ').trim() : ''
}

/** Zeilennummer: nur ganze Zahlen ab 1, sonst 1. */
export function num(v: unknown): number {
  return typeof v === 'number' && Number.isInteger(v) && v >= 1 ? v : 1
}

const count = (v: unknown) => (typeof v === 'number' && Number.isInteger(v) && v >= 0 ? v : 0)

/**
 * Pfad als Klickziel: nur relativ zum Repo, ohne `..`, ohne führendes `/`, `\` oder `~`, ohne
 * Laufwerk oder Doppelpunkt, ohne Leerraum und Steuerzeichen. Sonst leer (kein Ziel).
 */
export function safePath(v: unknown): string {
  if (typeof v !== 'string' || v === '' || v.length > 1000) return ''
  if (UNSAFE_IN_PATH.test(v) || /^[\\/~]/.test(v)) return ''
  if (v.split(/[\\/]/).some(seg => seg === '..')) return ''
  return v
}

const TYPES: readonly ObjectType[] = ['concept', 'feature', 'adr', 'intent']

/** Liest die Objektausgabe. Unbekannte Typen und Objekte ohne Namen entfallen. */
export function parseObjects(text: string): ParseResult {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'Die Übersicht ließ sich nicht lesen.' }
  }
  if (!isObj(raw) || typeof raw.format !== 'string' || !raw.format.startsWith('leno-objects/')) {
    return { problem: 'Die Daten haben ein unbekanntes Format.' }
  }
  const items: Item[] = []
  for (const o of arr(raw.objects)) {
    if (!isObj(o)) continue
    const type = str(o.type) as ObjectType
    const id = str(o.id) || str(o.title)
    if (!TYPES.includes(type) || !id) continue
    const p = isObj(o.progress) ? o.progress : {}
    items.push({
      type,
      id,
      title: str(o.title) || id,
      path: safePath(o.path),
      line: num(o.line),
      summary: str(o.summary),
      status: str(o.status),
      tasks: arr(o.tasks).filter(isObj).map(t => ({ id: str(t.id), title: str(t.title), status: str(t.status), line: num(t.line) })),
      criteria: arr(o.criteria).filter(isObj).map(c => ({ id: str(c.id), line: num(c.line), text: str(c.text), isProposal: c.isProposal === true })),
      progress: { covered: count(p.covered), total: count(p.total), isKnown: p.isKnown === true },
      intents: arr(o.intents).map(str).filter(Boolean),
      feature: safePath(o.feature) || null,
    })
  }
  const findings = arr(raw.findings).filter(isObj).map(f => ({
    path: safePath(f.path),
    line: typeof f.line === 'number' ? num(f.line) : null,
    kind: str(f.kind),
    message: str(f.message),
  }))
  return { objects: { isPreview: raw.isPreview === true, items, findings } }
}

// ── Antwort von leno beurteilen ───────────────────────────────────────────────

/** Wie der Aufruf von `leno objects --json` ausging. */
export type LenoRun =
  | { kind: 'absent' }
  | { kind: 'timeout' }
  | { kind: 'done'; exitCode: number; stdout: string; isTruncated: boolean }

export type LenoVerdict = { objects: Objects } | { fallback: true } | { problem: string }

/** Exit-Code von leno für einen unbekannten Befehl (cli/cmd/leno/main.go). */
const UNKNOWN_COMMAND = 2

/** Wie lange leno für die Übersicht brauchen darf. */
export const LENO_TIMEOUT_MS = 10000

export const LENO_PROBLEM = 'leno hat keine lesbare Übersicht geliefert'

/**
 * Fehlt leno oder kennt es `objects` noch nicht, gilt die Vorschau. Antwortet leno, aber nicht
 * brauchbar, wird das sichtbar gemeldet und nicht still durch die Vorschau ersetzt.
 */
export function judgeLeno(r: LenoRun): LenoVerdict {
  const problem = (why: string) => ({ problem: `${LENO_PROBLEM} (${why}).` })
  if (r.kind === 'absent') return { fallback: true }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === UNKNOWN_COMMAND) return { fallback: true }
  if (r.exitCode !== 0) return problem(`beendet mit Fehler ${r.exitCode}`)
  if (r.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseObjects(r.stdout)
  if (parsed.objects) return { objects: parsed.objects }
  return problem(parsed.problem === 'Die Übersicht ließ sich nicht lesen.' ? 'kein gültiges JSON' : 'unbekanntes Format')
}

/** Vorschau-Datei: immer als Vorschau gekennzeichnet. */
export function previewOf(text: string): ParseResult {
  const r = parseObjects(text)
  return r.objects ? { objects: { ...r.objects, isPreview: true } } : { problem: 'Die Vorschau ließ sich nicht lesen.' }
}

export const PREVIEW_PATH = 'smr/contract/objects.preview.json'
export const NO_DATA = 'Hier gibt es noch keine Übersicht. Sie entsteht, sobald leno die Objekte des Repos liefert.'
export const PREVIEW_NOTE = 'Vorschau: Diese Daten stammen noch nicht von leno, sondern aus einer vorab erzeugten Datei. Echte Daten folgen, sobald leno sie liefert.'

// ── Anzeige ───────────────────────────────────────────────────────────────────

const INTENT_STATUS: Record<string, string> = {
  planned: 'geplant',
  in_progress: 'in Arbeit',
  review: 'in Prüfung',
  done: 'erledigt',
  cancelled: 'abgebrochen',
}
const TASK_STATUS: Record<string, string> = { open: 'offen', in_progress: 'in Arbeit', done: 'erledigt', cancelled: 'abgebrochen' }

export const intentStatus = (s: string) => INTENT_STATUS[s] ?? s
export const taskStatus = (s: string) => TASK_STATUS[s] ?? s
/** In Arbeit oder in Prüfung: Grundlage der Statuszeile. */
export const isRunning = (i: Item) => i.type === 'intent' && (i.status === 'in_progress' || i.status === 'review')
/** Offene Arbeit: geplant, in Arbeit oder in Prüfung. */
export const isOpenIntent = (i: Item) => i.type === 'intent' && (i.status === 'planned' || isRunning(i))
const isOpenTask = (t: Task) => t.status === 'open' || t.status === 'in_progress'

export function kpisOf(o: Objects): Kpi[] {
  const n = (t: ObjectType) => o.items.filter(i => i.type === t).length
  return [
    { key: 'concept', label: 'Vorhaben', value: n('concept') },
    { key: 'feature', label: 'Features', value: n('feature') },
    { key: 'adr', label: 'Entscheidungen', value: n('adr') },
    { key: 'intent', label: 'offene Arbeit', value: o.items.filter(isOpenIntent).length },
    { key: 'findings', label: 'Hinweise', value: o.findings.length },
  ]
}

const done = (i: Item) => i.tasks.filter(t => t.status === 'done').length
const counted = (i: Item) => i.tasks.filter(t => t.status !== 'cancelled').length

export function viewOf(o: Objects): View {
  const by = (t: ObjectType) => o.items.filter(i => i.type === t)
  const at = (i: Item, line = i.line): { target?: Target } => (i.path ? { target: { path: i.path, line } } : {})
  const statusById = new Map(by('intent').map(i => [i.id, i.status]))

  const concepts: Row[] = by('concept').map(c => ({
    key: `concept:${c.id}`,
    text: c.title,
    note: c.summary || 'Ziel noch nicht beschrieben',
    ...at(c),
  }))

  const features: Row[] = by('feature').map(f => {
    const progress = f.progress.isKnown
      ? `${f.progress.covered} von ${f.progress.total} Kriterien erledigt`
      : `${f.progress.total} Kriterien · Fortschritt noch unbekannt`
    const linked = f.intents.map(id => {
      const s = statusById.get(id)
      return s ? `${id} (${intentStatus(s)})` : id
    })
    const more = linked.length ? ` · dazu: ${linked.join(', ')}` : ''
    return { key: `feature:${f.id}`, text: f.title, note: progress + more, ...at(f) }
  })

  const adrs: Row[] = by('adr').map(a => ({
    key: `adr:${a.id}`,
    text: `${a.id} ${a.title}`,
    note: a.status || 'ohne Status',
    tone: a.status === 'vorgeschlagen' ? 'warning' : a.status === 'angenommen' ? 'success' : 'normal',
    ...at(a),
  }))

  const work: Row[] = []
  for (const i of by('intent').filter(isOpenIntent)) {
    work.push({
      key: `intent:${i.id}`,
      text: `${i.id} ${i.title}`,
      note: `${intentStatus(i.status)} · ${done(i)} von ${counted(i)} Schritten erledigt`,
      ...at(i),
    })
    for (const t of i.tasks.filter(isOpenTask)) {
      work.push({
        key: `task:${i.id}/${t.id}`,
        text: `${t.id} ${t.title}`,
        note: taskStatus(t.status),
        tone: t.status === 'in_progress' ? 'normal' : 'dim',
        indent: 1,
        ...at(i, t.line),
      })
    }
  }

  const hints: Row[] = o.findings.map((f, n) => ({
    key: `finding:${n}`,
    text: f.message,
    note: f.path ? (f.line ? `${f.path}:${f.line}` : f.path) : 'ohne Datei',
    tone: f.kind === 'error' ? 'warning' : 'dim',
    ...(f.path ? { target: { path: f.path, line: f.line ?? 1 } } : {}),
  }))

  const groups: Group[] = [
    { key: 'concepts', title: 'Vorhaben', rows: concepts },
    { key: 'features', title: 'Features', rows: features },
    { key: 'adrs', title: 'Entscheidungen', rows: adrs },
    { key: 'work', title: 'Offene Arbeit', rows: work },
    ...(hints.length ? [{ key: 'hints', title: 'Hinweise', rows: hints }] : []),
  ]

  return { isPreview: o.isPreview, kpis: kpisOf(o), groups, status: statusOf(o) }
}

/** Statuszeile: was in Arbeit oder Prüfung ist, sonst ein kurzer Hinweis. */
export function statusOf(o: Objects): string {
  const running = o.items.filter(isRunning)
  const pre = o.isPreview ? 'Vorschau · ' : ''
  if (running.length === 0) return `${pre}nichts in Arbeit`
  const first = running[0]!
  const more = running.length > 1 ? ` (+${running.length - 1})` : ''
  return `${pre}${first.id} · ${done(first)}/${counted(first)} Schritte${more}`
}

/** Referenz für das Eingabefeld des Chats (Format vorläufig, siehe Feature object-adapters). */
export const refOf = (t: Target) => `@file:${t.path}:${t.line}`

/** Die Übersicht als reiner Text, für Oberflächen ohne Bereich. */
export function plainText(v: View): string {
  return [
    ...(v.isPreview ? [PREVIEW_NOTE] : []),
    v.kpis.map(k => `${k.value} ${k.label}`).join(' · '),
    ...v.groups.flatMap(g => ['', g.title, ...g.rows.map(r => `${'  '.repeat(r.indent ?? 0)}${r.text}${r.note ? ` – ${r.note}` : ''}`)]),
  ].join('\n')
}
