// Reines Modell der Projektübersicht. Keine Engine-Imports – wird auch von smr/vscode gebündelt.
// Erlaubt sind nur relative Imports und Typ-Imports (ein Test prüft das). Die Datei liegt im
// Mod-Ordner, weil der Plugin-Cache von Claude Code nur diesen Ordner mitnimmt.
//
// Liest die Ausgabe von `leno objects --json` (Vertrag leno.objects/2, auch noch /1) und `leno overview --json`
// (Vertrag leno.overview/1, beide smr/contract/README.md) defensiv und baut daraus Kennzahlen,
// Gruppen und die Startseite. Die Oberflächen lesen keine Markdown-Dateien;
// erkannt, ausgelesen und verknüpft wird nur in leno.

import type { ArchComponent, ArchPart, Architecture, ConceptCard, ConceptPart, Group, Kpi, Row, StartPage, Target, View } from '../types'
import { INBOX_KPI, inboxKpiText } from './inbox'

export type { ArchComponent, ArchPart, Architecture, ConceptCard, ConceptPart, Group, Kpi, Row, StartPage, Target, View }

/** Vertrag, den dieses Modell liest; /1 nur, solange ein älteres leno ihn liefert (Feature-ID dort = Name). */
export const FORMAT = 'leno.objects/2'
const FORMATS = new Set([FORMAT, 'leno.objects/1'])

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
/** Kind einer Komponente (Vertrag: children[] einer component). */
export interface Child { name: string; part: string; path: string; component: string }

export interface Item {
  type: string
  id: string
  title: string
  /** Feature: Name ohne Kennung (leno.objects/2); leer, wenn leno ihn nicht liefert. */
  slug: string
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
  /** Komponente: Art (client, cli, plugin, other), umgebende Komponente (ID), Manifest, Kinder. */
  kind: string
  parent: string
  manifest: string
  children: Child[]
  /** Eintrag im Eingang (Typ note, Feature inbox); fehlt bei anderen Typen. */
  note?: NoteFields
}

/** Angaben eines Eintrags im Eingang, wie leno sie liefert (Vertrag: Typ note). */
export interface NoteFields { kind: string; from: string; about: string; date: string; text: string; result: string }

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

/** Eine Zeile mit Einrückung: Steuerzeichen werden Leerzeichen, der führende Leerraum bleibt, rechts gekürzt. */
export function indentedLine(v: unknown): string {
  return typeof v === 'string' ? v.replace(CONTROL_ALL, ' ').trimEnd() : ''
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
    slug: type === 'feature' ? str(o.slug) : '',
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
    kind: type === 'component' ? str(o.kind) : '',
    parent: type === 'component' ? str(o.parent) : '',
    manifest: type === 'component' ? str(o.manifest) : '',
    children:
      type === 'component'
        ? arr(o.children).filter(isObj).map(c => ({ name: str(c.name), part: str(c.part), path: safePath(c.path), component: str(c.component) })).filter(c => c.name)
        : [],
    ...(type === 'note'
      ? { note: { kind: str(o.kind), from: str(o.from), about: str(o.about), date: str(o.date), text: str(o.text), result: str(o.result) } }
      : {}),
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
  if (!FORMATS.has(raw.format)) {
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

/** Warum es keine Daten gibt: leno fehlt (`absent`) oder kennt den Befehl noch nicht (`old`). */
export type LenoMissing = 'absent' | 'old'

export type LenoVerdict = { objects: Objects } | { fallback: true; why: LenoMissing } | { problem: string }

/** Exit-Code von leno für einen unbekannten Befehl (cli/cmd/leno/main.go). */
const UNKNOWN_COMMAND = 2

/** Wie lange leno für die Übersicht brauchen darf. */
export const LENO_TIMEOUT_MS = 10000

export const LENO_PROBLEM = 'leno hat keine lesbare Übersicht geliefert'

/** leno fehlt: weder im PATH noch dort, wo `go install` es ablegt (Feature nested-overview, AC-07). */
export const LENO_ABSENT =
  'leno ist nicht installiert. Die Übersicht braucht leno. Einrichten: im Ordner cli des Marketplace „go install ./cmd/leno“, danach neu laden.'

/** leno ist da, kennt den nötigen Befehl aber noch nicht (Exit-Code 2). */
export const lenoOldFor = (command: string): string =>
  `leno ist zu alt: Es kennt „${command}“ noch nicht. Aktualisieren: im Ordner cli des Marketplace „go install ./cmd/leno“, danach neu laden.`

export const LENO_OLD = lenoOldFor('leno overview')

/** Hinweis zum fehlenden leno, je nach Grund – nie beides in einem Satz. */
export const lenoMissing = (why: LenoMissing): string => (why === 'old' ? LENO_OLD : LENO_ABSENT)

/**
 * leno liegt nicht im PATH, aber dort, wo `go install` es ablegt; der Mod nutzt es von dort (AC-06).
 * `dir` ist der Ordner, z. B. /home/leon/go/bin.
 */
export const lenoNotInPath = (dir: string): string =>
  `leno liegt nicht im PATH, sondern in ${dir}; die Übersicht nutzt es von dort. Damit es auch in der Shell geht: in ~/.bashrc oder ~/.zshrc „export PATH="${dir}:$PATH"“ ergänzen und die Shell neu starten.`

/** Ein leno im PATH ist zu alt, in `dir` liegt ein anderes (Vorschlag, offen). */
export const lenoOldWithOther = (dir: string): string =>
  `${LENO_OLD} In ${dir} liegt ein weiteres leno; damit es gilt, ${dir} im PATH vor den anderen Ordnern nennen.`

/**
 * Fehlt leno oder kennt es `objects` noch nicht: `fallback`. Antwortet leno, aber nicht
 * brauchbar, wird das mit Grund gemeldet.
 */
export function judgeLeno(r: LenoRun): LenoVerdict {
  const problem = (why: string) => ({ problem: `${LENO_PROBLEM} (${why}).` })
  if (r.kind === 'absent') return { fallback: true, why: 'absent' }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === UNKNOWN_COMMAND) return { fallback: true, why: 'old' }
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

/** Feature-Kennung wie F-0003 (Feature feature-ids); vor der Umstellung heißt ein Feature nach seinem Namen. */
export const FEATURE_ID = /^F-[0-9]{4,}$/

/** Anzeige eines Features: Kennung vor dem Titel, ohne Kennung nur der Titel. */
export const featureText = (f: Item): string => (FEATURE_ID.test(f.id) ? `${f.id} ${f.title}` : f.title)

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
    return { key: `feature:${f.id}`, text: featureText(f), note: `${f.criteria.length} Kriterien${more}`, ...at(f) }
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

  const architecture = architectureOf(o)
  return { isPreview: o.isPreview, kpis: kpisOf(o), groups, status: statusOf(o), ...(architecture ? { architecture } : {}) }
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
/** Eine Kennzahl als Text; der Eingang heißt überall „Eingang: n neu“ (Feature inbox, AC-06). */
export const kpiText = (k: Kpi): string => (k.key === INBOX_KPI ? inboxKpiText(k.value) : `${k.value} ${kpiLabel(k)}`)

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
  return { start: { kpis: kpisFrom(raw.kpis), concepts: conceptsFrom(raw.concepts) }, objects: inner.objects }
}

/** Kennzahlen aus leno (Feld `kpis`); ohne gültigen Wert entfallen sie, statt 0 zu zeigen. */
export function kpisFrom(v: unknown): Kpi[] {
  return arr(v)
    .filter(isObj)
    .filter(k => KPI_KEY.test(str(k.key)) && typeof k.value === 'number' && Number.isInteger(k.value) && k.value >= 0)
    .map(k => ({ key: str(k.key), label: str(k.label) || str(k.key), ...(str(k.labelOne) ? { labelOne: str(k.labelOne) } : {}), value: k.value as number }))
}

/** Konzepte aus leno (Feld `concepts`) als Karten der Startseite. */
export function conceptsFrom(v: unknown): ConceptCard[] {
  const concepts: ConceptCard[] = []
  for (const c of arr(v)) {
    const item = isObj(c) ? itemOf(c) : undefined
    if (item && item.type === 'concept') concepts.push(cardOf(item))
  }
  return concepts
}

export type OverviewVerdict = { start: StartPage; objects: Objects } | { fallback: true; why: LenoMissing } | { problem: string }

/** Wie judgeLeno, für `leno overview --json`. */
export function judgeOverview(r: LenoRun): OverviewVerdict {
  const problem = (why: string) => ({ problem: `${LENO_PROBLEM} (${why}).` })
  if (r.kind === 'absent') return { fallback: true, why: 'absent' }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === UNKNOWN_COMMAND) return { fallback: true, why: 'old' }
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

// ── Architektur in zwei Ebenen (Feature architecture-view) ────────────────────

/** Gruppen der obersten Ebene in fester Reihenfolge; unbekannte Arten danach, alphabetisch. */
const KIND_GROUP: Record<string, string> = { client: 'Clients', cli: 'CLI', plugin: 'Plugins', other: 'Sonstiges' }
const KIND_ONE: Record<string, string> = { client: 'Client', cli: 'CLI', plugin: 'Plugin', other: 'Sonstiges' }
const KIND_ORDER = ['client', 'cli', 'plugin']
/** Teile einer Komponente: Name eines Teils und der Mehrzahl (für „CLI (Befehle)“). */
const PART: Record<string, { one: string; many: string }> = {
  component: { one: 'Komponente', many: 'Komponenten' },
  command: { one: 'Befehl', many: 'Befehle' },
  program: { one: 'Programm', many: 'Programme' },
  package: { one: 'Paket', many: 'Pakete' },
}
const kindGroup = (k: string) => KIND_GROUP[k] ?? (k || 'Sonstiges')
const kindOne = (k: string) => KIND_ONE[k] ?? (k || 'Sonstiges')
const kindRank = (k: string) => {
  const i = KIND_ORDER.indexOf(k)
  return i >= 0 ? i : k === 'other' || !k ? 99 : 50
}

/** Komponenten mit Beziehungen, wie leno sie liefert; fehlt, wenn leno keine Komponenten ausliest. */
export function architectureOf(o: Objects): Architecture | undefined {
  if (!o.types.includes('component')) return undefined
  const comps = o.items.filter(i => i.type === 'component')
  const keys = new Set(comps.map(keyOf))
  const uses = o.relations.filter(r => r.kind === 'uses' && keys.has(r.from) && keys.has(r.to))
  const components: ArchComponent[] = comps.map(c => {
    const key = keyOf(c)
    const parts: ArchPart[] = c.children.map(ch => ({
      name: ch.name,
      part: ch.part,
      ...(ch.component && keys.has(`component:${ch.component}`) ? { opens: `component:${ch.component}` } : {}),
      ...(ch.path ? { target: { path: ch.path, line: 1 } } : {}),
    }))
    const kind = c.kind || 'other'
    return {
      key,
      name: c.title,
      kind,
      parent: c.parent && keys.has(`component:${c.parent}`) ? `component:${c.parent}` : '',
      // Ein Ordner ohne eigene Art und ohne Manifest, der nur andere Komponenten umfasst
      // (z. B. smr), ist Rahmen und bildet oben keine eigene Gruppe (Vorschlag, offen).
      frame: kind === 'other' && !c.manifest && parts.length > 0 && parts.every(p => p.part === 'component'),
      parts,
      uses: [...new Set(uses.filter(r => r.from === key).map(r => r.to))],
      ...(c.path ? { target: { path: c.path, line: c.line } } : {}),
    }
  })
  return { components }
}

/** Ein Eintrag einer Ebene: öffnet eine Komponente (opens) oder ist ein Teil ohne weitere Teile. */
export interface ArchEntry {
  key: string
  text: string
  note: string
  /** Komponente, die sich öffnen lässt (hat Teile). */
  opens?: string
  target?: Target
}

/** Ein Abschnitt der unteren Ebene. */
export interface ArchSection { key: string; title: string; entries: ArchEntry[] }

/** Genau zwei Ebenen: oben Gruppen mit Pfeilen bzw. die geöffnete Komponente, darunter ihre Teile. */
export interface ArchLevel {
  /** Geöffnete Komponente; leer auf der obersten Ebene. */
  opened: string
  /** Obere Ebene: je Zeile Gruppen mit Pfeil oder die geöffnete Komponente und ihre Beziehungen. */
  upper: { key: string; text: string; target?: Target }[]
  /** Untere Ebene. */
  lower: ArchSection[]
  /** Hinweis statt Inhalt, z. B. „keine Komponenten erkannt“. */
  hint?: string
}

export const ARCH_NONE = 'Keine Komponenten erkannt. Eine Komponente ist ein Ordner mit CONCEPT.md oder einem Manifest (plugin.json, package.json, go.mod).'
export const ARCH_UNKNOWN = 'leno liefert noch keine Komponenten. Bitte leno aktualisieren: im Ordner cli des Marketplace „go install ./cmd/leno“.'
export const ARCH_NO_PARTS = 'keine Teile'

const partsNote = (c: ArchComponent) => {
  if (c.parts.length === 0) return ARCH_NO_PARTS
  const kinds = [...new Set(c.parts.map(p => p.part))]
  if (kinds.length === 1) {
    const p = PART[kinds[0]!]
    if (p) return `${c.parts.length} ${c.parts.length === 1 ? p.one : p.many}`
  }
  return `${c.parts.length} Teile`
}

/** Was in Klammern hinter einer Gruppe steht: die Namen, bei nur einer Komponente deren Teile. */
const groupNote = (cs: ArchComponent[]) => {
  if (cs.length !== 1) return cs.map(c => c.name).join(', ')
  const c = cs[0]!
  const kinds = [...new Set(c.parts.map(p => p.part))]
  const p = kinds.length === 1 ? PART[kinds[0]!] : undefined
  if (p) return c.parts.length === 1 ? p.one : p.many
  return c.name
}

function partEntries(c: ArchComponent, byKey: Map<string, ArchComponent>): ArchEntry[] {
  return c.parts.map((p, n) => {
    const sub = p.opens ? byKey.get(p.opens) : undefined
    const note = sub ? `${kindOne(sub.kind)} · ${partsNote(sub)}` : (PART[p.part]?.one ?? p.part)
    return {
      key: `${c.key}#${n}`,
      text: p.name,
      note,
      ...(sub && sub.parts.length > 0 ? { opens: sub.key } : {}),
      ...(p.target ? { target: p.target } : {}),
    }
  })
}

/**
 * Die Ebene zu einem Weg geöffneter Komponenten (zuletzt geöffnete zuletzt). Einträge, die es nicht
 * mehr gibt, entfallen; bleibt keiner, gilt die oberste Ebene.
 */
export function archLevel(a: Architecture | undefined, path: readonly string[]): ArchLevel {
  if (!a) return { opened: '', upper: [], lower: [], hint: ARCH_UNKNOWN }
  const byKey = new Map(a.components.map(c => [c.key, c]))
  const open = [...path].reverse().find(k => byKey.has(k))
  if (open) return openedLevel(byKey.get(open)!, a, byKey)
  if (a.components.length === 0) return { opened: '', upper: [], lower: [], hint: ARCH_NONE }

  // Oben: die Komponenten, die direkt im Repo oder nur in Rahmen liegen, nach Art. Rahmen bilden
  // keine eigene Gruppe; Komponenten in einer sichtbaren Komponente stehen erst, wenn man sie öffnet.
  const underFrames = (k: string): boolean => {
    if (!k) return true
    const p = byKey.get(k)
    return !!p && p.frame && underFrames(p.parent)
  }
  const shown = a.components.filter(c => !c.frame && underFrames(c.parent))
  const isShown = new Set(shown.map(c => c.key))
  const kinds = [...new Set(shown.map(c => c.kind))].sort((x, y) => kindRank(x) - kindRank(y) || x.localeCompare(y))
  // Wofür eine Komponente oben steht: sich selbst, ein Rahmen für seine Komponenten, eine
  // verschachtelte Komponente für die sichtbare, in der sie liegt.
  const standsFor = (k: string, seen = new Set<string>()): string[] => {
    if (isShown.has(k)) return [k]
    const c = byKey.get(k)
    if (!c || seen.has(k)) return []
    seen.add(k)
    if (c.frame) return c.parts.flatMap(p => (p.opens ? standsFor(p.opens, seen) : []))
    return c.parent ? standsFor(c.parent, seen) : []
  }
  const label = (k: string) => {
    const cs = shown.filter(c => c.kind === k)
    return `${kindGroup(k)} (${groupNote(cs)})`
  }
  const arrows: [string, string][] = []
  for (const c of a.components) {
    for (const from of standsFor(c.key)) {
      const f = byKey.get(from)!.kind
      for (const t of c.uses.flatMap(u => standsFor(u))) {
        const to = byKey.get(t)!.kind
        if (to === f) continue
        if (!arrows.some(([x, y]) => x === f && y === to)) arrows.push([f, to])
      }
    }
  }
  arrows.sort((x, y) => kindRank(x[0]) - kindRank(y[0]) || kindRank(x[1]) - kindRank(y[1]))
  const inArrow = new Set(arrows.flat())
  const upper = [
    ...arrows.map(([f, t]) => ({ key: `arrow:${f}>${t}`, text: `${label(f)} → ${label(t)}` })),
    ...kinds.filter(k => !inArrow.has(k)).map(k => ({ key: `group:${k}`, text: label(k) })),
  ]
  const lower: ArchSection[] = kinds.map(k => {
    const cs = shown.filter(c => c.kind === k)
    if (cs.length === 1) {
      const c = cs[0]!
      return { key: `group:${k}`, title: `${kindGroup(k)} · ${c.name}`, entries: partEntries(c, byKey) }
    }
    return {
      key: `group:${k}`,
      title: kindGroup(k),
      entries: cs.map(c => ({
        key: c.key,
        text: c.name,
        note: partsNote(c),
        ...(c.parts.length > 0 ? { opens: c.key } : {}),
        ...(c.target ? { target: c.target } : {}),
      })),
    }
  })
  return { opened: '', upper, lower }
}

function openedLevel(c: ArchComponent, a: Architecture, byKey: Map<string, ArchComponent>): ArchLevel {
  const name = (k: string) => byKey.get(k)?.name ?? k
  const usedBy = a.components.filter(x => x.uses.includes(c.key)).map(x => x.name)
  const upper = [
    { key: `open:${c.key}`, text: `${c.name} (${kindOne(c.kind)})`, ...(c.target ? { target: c.target } : {}) },
    ...(c.uses.length ? [{ key: 'uses', text: `→ nutzt ${c.uses.map(name).join(', ')}` }] : []),
    ...(usedBy.length ? [{ key: 'used-by', text: `← genutzt von ${usedBy.join(', ')}` }] : []),
  ]
  const entries = partEntries(c, byKey)
  return {
    opened: c.key,
    upper,
    lower: [{ key: 'parts', title: 'Teile', entries }],
    ...(entries.length === 0 ? { hint: ARCH_NO_PARTS } : {}),
  }
}

/** Weg nach dem Öffnen: nur Komponenten mit Teilen; sonst bleibt alles, wie es ist. */
export function archOpen(a: Architecture | undefined, path: readonly string[], key: string): string[] {
  const keys = new Set((a?.components ?? []).map(c => c.key))
  const kept = path.filter(k => keys.has(k))
  const c = a?.components.find(x => x.key === key)
  if (!c || c.parts.length === 0) return kept
  return [...kept, key]
}

/**
 * Weg nach „zurück“: auf der obersten Ebene bleibt er leer. Komponenten, die es nach dem
 * Neu laden nicht mehr gibt, fallen vorher weg, damit jedes Zurück sichtbar wirkt.
 */
export const archBack = (a: Architecture | undefined, path: readonly string[]): string[] => {
  const keys = new Set((a?.components ?? []).map(c => c.key))
  return path.filter(k => keys.has(k)).slice(0, -1)
}
