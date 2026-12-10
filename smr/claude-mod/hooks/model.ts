// Reines Modell der Projektübersicht. Keine Engine-Imports – wird auch von smr/vscode gebündelt.
// Erlaubt sind nur relative Imports und Typ-Imports (ein Test prüft das). Die Datei liegt im
// Mod-Ordner, weil der Plugin-Cache von Claude Code nur diesen Ordner mitnimmt.
//
// Liest die Ausgabe von `leno objects --json` (Vertrag leno.objects/1) und `leno overview --json`
// (Vertrag leno.overview/1, beide smr/contract/README.md) defensiv und baut daraus Kennzahlen,
// Gruppen und die Startseite. Die Oberflächen lesen keine Markdown-Dateien;
// erkannt, ausgelesen und verknüpft wird nur in leno.

import type { ConceptCard, ConceptPart, Group, Kpi, Row, StartPage, Target, View } from '../types'

export type { ConceptCard, ConceptPart, Group, Kpi, Row, StartPage, Target, View }

/** Vertrag, den dieses Modell liest. */
export const FORMAT = 'leno.objects/1'

export interface Task { id: string; title: string; status: string; line: number }
export interface Criterion { id: string; line: number; text: string; isProposal: boolean }
export interface Finding { path: string; line: number | null; kind: string; message: string }
export interface Relation { kind: string; from: string; to: string }
export interface Section { name: string; line: number; text: string }
export interface Idea { text: string; problem: string; goal: string; line: number }
/** Ungeklärter Vorschlag oder offene Fachfrage in einer Datei (Feature, ADR). */
export interface OpenQuestion { line: number; text: string }
/** Fortschritt eines Features: abgedeckte Kriterien und alle; null heißt unbekannt. */
export interface Progress { covered: string[]; total: number }

export interface Item {
  type: string
  id: string
  title: string
  /** Relativer, geprüfter Pfad; leer, wenn der gelieferte Pfad unzulässig war (dann kein Klickziel). */
  path: string
  line: number
  status: string
  /** Feature: erster Absatz von „Verhalten und Nutzen“. */
  story: string
  criteria: Criterion[]
  tasks: Task[]
  /** Konzept: Idee aus Problem und Ziel (leer, wenn beides fehlt). */
  idea: Idea
  /** Konzept: Abschnitte mit Text; Zeilen bleiben erhalten. */
  sections: Section[]
  /** Konzept: warum die Datei nicht ausgelesen werden konnte; sonst leer. */
  message: string
  /** Feature: Fortschritt aus leno; null, solange kein Task ein Kriterium nennt. */
  progress: Progress | null
  /** Feature, ADR: ungeklärte Vorschläge. */
  open: OpenQuestion[]
}

export interface Objects {
  /** Typen, die leno ausliest; nur für sie gibt es Kennzahlen. */
  types: string[]
  items: Item[]
  relations: Relation[]
  findings: Finding[]
  /** Nur für die Vorschau der VS-Code-Ansicht (previewOf). */
  isPreview: boolean
}

export interface ParseResult {
  objects?: Objects
  /** Warum die Daten unbrauchbar sind, in Alltagssprache. */
  problem?: string
}

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])
const obj = (v: unknown): Obj => (isObj(v) ? v : {})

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

/** Mehrzeiliger Text: je Zeile wie `str`, leere Zeilen entfallen. */
export function lines(v: unknown): string[] {
  return typeof v === 'string' ? v.split('\n').map(str).filter(l => l !== '') : []
}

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

const TYPE_ID = /^[a-z][a-z0-9-]*$/

function itemOf(o: Obj): Item | undefined {
  const type = str(o.type)
  const id = str(o.id) || str(o.title)
  if (!TYPE_ID.test(type) || !id) return undefined
  const idea = obj(o.idea)
  return {
    type,
    id,
    title: str(o.title) || id,
    path: safePath(o.path),
    line: num(o.line),
    status: str(o.status),
    story: str(o.story),
    criteria: arr(o.criteria).filter(isObj).map(c => ({ id: str(c.id), line: num(c.line), text: str(c.text), isProposal: c.isProposal === true })),
    tasks: arr(o.tasks).filter(isObj).map(t => ({ id: str(t.id), title: str(t.title), status: str(t.status), line: num(t.line) })),
    idea: { text: str(idea.text), problem: str(idea.problem), goal: str(idea.goal), line: num(idea.line) },
    message: str(o.message),
    sections: arr(o.sections).filter(isObj).map(s => ({
      name: str(s.name),
      line: num(s.line),
      text: typeof s.text === 'string' ? lines(s.text).join('\n') : '',
    })),
    progress: progressOf(o.progress),
    open: arr(o.open).filter(isObj).map(q => ({ line: num(q.line), text: str(q.text) })).filter(q => q.text),
  }
}

/** Fortschritt aus leno: nur mit ganzer Zahl `total` ab 0, sonst unbekannt (null). */
function progressOf(v: unknown): Progress | null {
  if (!isObj(v) || typeof v.total !== 'number' || !Number.isInteger(v.total) || v.total < 0) return null
  const covered = [...new Set(arr(v.covered).map(str).filter(Boolean))]
  return { covered: covered.slice(0, v.total), total: v.total }
}

/** Liest die Objektausgabe. Objekte ohne Typ oder Namen entfallen. */
export function parseObjects(text: string): ParseResult {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'Die Übersicht ließ sich nicht lesen.' }
  }
  return objectsOf(raw)
}

function objectsOf(raw: unknown): ParseResult {
  if (!isObj(raw) || typeof raw.format !== 'string') return { problem: 'Die Daten haben ein unbekanntes Format.' }
  if (raw.format !== FORMAT) {
    // Neuere Fassung des Vertrags: lieber ein Hinweis als falsche Daten.
    return raw.format.startsWith('leno.objects/')
      ? { problem: `leno liefert eine neuere Fassung der Daten (${str(raw.format)}), die diese Ansicht noch nicht kennt. Bitte die Ansicht aktualisieren.` }
      : { problem: 'Die Daten haben ein unbekanntes Format.' }
  }
  const items: Item[] = []
  for (const o of arr(raw.objects)) {
    const item = isObj(o) ? itemOf(o) : undefined
    if (item) items.push(item)
  }
  const relations = arr(raw.relations).filter(isObj).map(r => ({ kind: str(r.kind), from: str(r.from), to: str(r.to) }))
  const findings = arr(raw.findings).filter(isObj).map(f => ({
    path: safePath(f.path),
    line: typeof f.line === 'number' ? num(f.line) : null,
    kind: str(f.kind),
    message: str(f.message),
  }))
  const types = arr(raw.types).map(str).filter(t => TYPE_ID.test(t))
  return { objects: { types, items, relations, findings, isPreview: false } }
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

/** Fehlt leno oder kennt es `objects` noch nicht. */
export const LENO_MISSING =
  'Für die Übersicht braucht es leno mit dem Befehl „leno overview“. leno fehlt hier oder ist zu alt. Einrichten: im Ordner cli des Marketplace „go install ./cmd/leno“, danach neu laden.'

/**
 * Fehlt leno oder kennt es `objects` noch nicht: `fallback`. Antwortet leno, aber nicht
 * brauchbar, wird das mit Grund gemeldet.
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
  if (parsed.problem === 'Die Übersicht ließ sich nicht lesen.') return problem('kein gültiges JSON')
  if (parsed.problem === 'Die Daten haben ein unbekanntes Format.') return problem('unbekanntes Format')
  return { problem: parsed.problem ?? LENO_PROBLEM }
}

// Übergang: Die VS-Code-Ansicht liest noch eine Vorschau-Datei, wenn leno fehlt (smr/vscode/src/load.ts).
// Die Datei gibt es nicht mehr; ohne sie zeigt die Ansicht NO_DATA. Entfällt, wenn die Ansicht umgestellt wird.
export const PREVIEW_PATH = 'smr/contract/objects.preview.json'
/** Vorschau-Datei: immer als Vorschau gekennzeichnet. */
export function previewOf(text: string): ParseResult {
  const r = parseObjects(text)
  return r.objects ? { objects: { ...r.objects, isPreview: true } } : { problem: 'Die Vorschau ließ sich nicht lesen.' }
}

export const NO_DATA = 'Hier gibt es noch keine Übersicht. Sie entsteht, sobald leno die Objekte des Repos liefert.'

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

/**
 * Kennzahlen je Typ: nur für Typen, die leno ausliest (sonst keine Kennzahl statt 0). Für Intents
 * zählt die offene Arbeit, nicht alle Intents (Feature object-model, AC-10).
 */
const KPI: { type: string; label: string; count: (o: Objects) => number }[] = [
  { type: 'concept', label: 'Vorhaben', count: o => o.items.filter(i => i.type === 'concept').length },
  { type: 'feature', label: 'Features', count: o => o.items.filter(i => i.type === 'feature').length },
  { type: 'adr', label: 'Entscheidungen', count: o => o.items.filter(i => i.type === 'adr').length },
  { type: 'intent', label: 'offene Arbeit', count: o => o.items.filter(isOpenIntent).length },
]

export function kpisOf(o: Objects): Kpi[] {
  return [
    ...KPI.filter(k => o.types.includes(k.type)).map(k => ({ key: k.type, label: k.label, value: k.count(o) })),
    { key: 'findings', label: 'Prüfmeldungen', value: o.findings.length },
  ]
}

const done = (i: Item) => i.tasks.filter(t => t.status === 'done').length
const counted = (i: Item) => i.tasks.filter(t => t.status !== 'cancelled').length
const keyOf = (i: Item) => `${i.type}:${i.id}`

export function viewOf(o: Objects): View {
  const by = (t: string) => o.items.filter(i => i.type === t)
  const at = (i: Item, line = i.line): { target?: Target } => (i.path ? { target: { path: i.path, line } } : {})
  const byKey = new Map(o.items.map(i => [keyOf(i), i]))

  const concepts: Row[] = by('concept').map(c => ({
    key: `concept:${c.id}`,
    text: c.title,
    note: c.idea.text || c.story || 'Ziel noch nicht beschrieben',
    ...at(c),
  }))

  const features: Row[] = by('feature').map(f => {
    const linked = o.relations
      .filter(r => r.kind === 'implements' && r.to === keyOf(f))
      .map(r => byKey.get(r.from))
      .filter((i): i is Item => !!i && isOpenIntent(i))
      .map(i => `${i.id} (${intentStatus(i.status)})`)
    const more = linked.length ? ` · dazu: ${linked.join(', ')}` : ''
    return { key: `feature:${f.id}`, text: f.title, note: `${f.criteria.length} Kriterien${more}`, ...at(f) }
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

  const has = (t: string) => o.types.includes(t)
  const groups: Group[] = [
    ...(has('concept') ? [{ key: 'concepts', title: 'Vorhaben', rows: concepts }] : []),
    ...(has('feature') ? [{ key: 'features', title: 'Features', rows: features }] : []),
    ...(has('adr') ? [{ key: 'adrs', title: 'Entscheidungen', rows: adrs }] : []),
    ...(has('intent') ? [{ key: 'work', title: 'Offene Arbeit', rows: work }] : []),
    ...(hints.length ? [{ key: 'hints', title: 'Prüfmeldungen', rows: hints }] : []),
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

/** Referenz für das Eingabefeld des Chats (Format vorläufig, siehe Feature object-model). */
export const refOf = (t: Target) => `@file:${t.path}:${t.line}`

/** Wert und Bezeichnung einer Kennzahl, bei 1 in der Einzahl (z. B. „1 offene Entscheidung“). */
export const kpiLabel = (k: Kpi): string => (k.value === 1 && k.labelOne ? k.labelOne : k.label)
export const kpiText = (k: Kpi): string => `${k.value} ${kpiLabel(k)}`

/** Die Übersicht als reiner Text, für Oberflächen ohne Bereich. */
export function plainText(v: View): string {
  return [
    v.kpis.map(kpiText).join(' · '),
    ...v.groups.flatMap(g => ['', g.title, ...g.rows.map(r => `${'  '.repeat(r.indent ?? 0)}${r.text}${r.note ? ` – ${r.note}` : ''}`)]),
  ].join('\n')
}

// ── Startseite (leno overview, Feature overview-start) ───────────────────────

/** Vertrag der Startseite. */
export const OVERVIEW_FORMAT = 'leno.overview/1'

export interface OverviewResult {
  start?: StartPage
  objects?: Objects
  problem?: string
}

const KPI_KEY = /^[a-z][a-z0-9_-]*$/

/** Abschnitte, die jedes Konzept auf der Startseite zeigt (nach der Idee). */
const CONCEPT_PARTS = ['Vision', 'Mission', 'Strategie'] as const

/** Ein Konzept als aufklappbare Karte: Idee, Vision, Mission, Strategie; Fehlendes als Hinweis. */
export function cardOf(c: Item): ConceptCard {
  const at = (line: number): { target?: Target } => (c.path ? { target: { path: c.path, line } } : {})
  const card = { key: `concept:${c.id}`, title: c.title, place: c.path || c.id, ...at(c.line || 1) }
  // Grenzfall „Konzept nicht lesbar“: Eintrag mit Meldung statt Abschnitten.
  if (c.message) return { ...card, parts: [{ key: 'message', label: 'Nicht lesbar', lines: [], hint: c.message, ...at(c.line || 1) }] }
  const { problem, goal } = c.idea
  // Kürzt die Idee „Problem“, führt ein eigenes Klickziel zum vollen Text (Ziel: Klick auf die Idee).
  const problemAt = c.sections.find(x => x.name === 'Problem')
  const links =
    problem.endsWith('…') && goal && problemAt && c.path
      ? [{ key: 'problem', label: 'Problem ganz lesen', target: { path: c.path, line: problemAt.line } }]
      : []
  const missing = !problem && !goal ? 'Problem und Ziel fehlen noch' : !problem ? 'Problem fehlt noch' : !goal ? 'Ziel fehlt noch' : ''
  const idea: ConceptPart = {
    key: 'idea',
    label: 'Idee',
    lines: c.idea.text ? [c.idea.text] : [],
    ...(missing ? { hint: missing } : {}),
    ...(c.idea.text ? at(c.idea.line) : at(c.line)),
    ...(links.length ? { links } : {}),
  }
  const parts = CONCEPT_PARTS.map((name): ConceptPart => {
    const s = c.sections.find(x => x.name === name)
    const text = s ? lines(s.text) : []
    return {
      key: name.toLowerCase(),
      label: name,
      lines: text,
      ...(text.length ? {} : { hint: s ? 'Abschnitt ist leer' : 'Abschnitt fehlt noch' }),
      ...at(s ? s.line : c.line),
    }
  })
  return { ...card, parts: [idea, ...parts] }
}

/** Liest die Ausgabe von `leno overview --json`: Kennzahlen, Konzepte und die Objekte. */
export function parseOverview(text: string): OverviewResult {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'Die Übersicht ließ sich nicht lesen.' }
  }
  if (!isObj(raw) || typeof raw.format !== 'string') return { problem: 'Die Daten haben ein unbekanntes Format.' }
  if (raw.format !== OVERVIEW_FORMAT) {
    return raw.format.startsWith('leno.overview/')
      ? { problem: `leno liefert eine neuere Fassung der Daten (${str(raw.format)}), die diese Ansicht noch nicht kennt. Bitte die Ansicht aktualisieren.` }
      : { problem: 'Die Daten haben ein unbekanntes Format.' }
  }
  const inner = objectsOf(raw.objects)
  if (!inner.objects) return { problem: inner.problem }
  const kpis: Kpi[] = arr(raw.kpis)
    .filter(isObj)
    .filter(k => KPI_KEY.test(str(k.key)) && typeof k.value === 'number' && Number.isInteger(k.value) && k.value >= 0)
    .map(k => ({ key: str(k.key), label: str(k.label) || str(k.key), ...(str(k.labelOne) ? { labelOne: str(k.labelOne) } : {}), value: k.value as number }))
  const concepts: ConceptCard[] = []
  for (const c of arr(raw.concepts)) {
    const item = isObj(c) ? itemOf(c) : undefined
    if (item && item.type === 'concept') concepts.push(cardOf(item))
  }
  return { start: { kpis, concepts }, objects: inner.objects }
}

export type OverviewVerdict = { start: StartPage; objects: Objects } | { fallback: true } | { problem: string }

/** Wie judgeLeno, für `leno overview --json`. */
export function judgeOverview(r: LenoRun): OverviewVerdict {
  const problem = (why: string) => ({ problem: `${LENO_PROBLEM} (${why}).` })
  if (r.kind === 'absent') return { fallback: true }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === UNKNOWN_COMMAND) return { fallback: true }
  if (r.exitCode !== 0) return problem(`beendet mit Fehler ${r.exitCode}`)
  if (r.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseOverview(r.stdout)
  if (parsed.start && parsed.objects) return { start: parsed.start, objects: parsed.objects }
  if (parsed.problem === 'Die Übersicht ließ sich nicht lesen.') return problem('kein gültiges JSON')
  if (parsed.problem === 'Die Daten haben ein unbekanntes Format.') return problem('unbekanntes Format')
  return { problem: parsed.problem ?? LENO_PROBLEM }
}

/** Hinweis, wenn das Repo noch kein Konzept hat. */
export const NO_CONCEPT = 'Noch kein Vorhaben beschrieben. Anlegen mit „leno new concept“ im Repo.'

/** Ist ein Konzept aufgeklappt? Ohne eigene Wahl nur das oberste. */
export const isExpanded = (chosen: Readonly<Record<string, boolean>>, key: string, index: number): boolean =>
  chosen[key] ?? index === 0
