// Reiter „Arbeit“ als reines Modell (Feature feature-tree): je Feature ein Baum mit den Gruppen
// „Kriterien“, „Fragen und Entscheidungen“ und „Tasks“, alles Übrige unter „ohne Feature“, darunter
// die Prüfmeldungen. Liest nur, was parseObjects aus `leno objects --json` geholt hat; Fortschritt
// und offene Fragen rechnet leno aus (Felder progress, open), hier werden sie nur angeordnet.
// Keine Engine-Imports.

import type { Bar, Target, TreeNode, Work, WorkFilter } from '../types'
import type { FilesRun } from './files'
import { featureText, intentStatus, isRunning, lenoOldFor, refOf, safePath, str, taskStatus } from './model'
import type { Item, Objects } from './model'

export type { Bar, TreeNode, Work, WorkFilter }

/** Wie die Objekte zusammenhängen; steht über dem Reiter. */
export const CHAIN = 'Konzept → Feature → Akzeptanzkriterium ← Task ← Intent → Commits; Entscheidungen (ADRs) wirken quer auf alle.'

/** Kennung, die `leno adr accept` annimmt; alles andere wird nicht ausgeführt. */
export const ADR_ID = /^ADR-[0-9]+$/
/** Kennung, deren Details `leno show` liefert: Entscheidung oder Intent. */
export const SHOW_ID = /^(ADR|I)-[0-9]+$/

/** Bezeichnungen der Gruppen. */
export const NO_FEATURE = 'ohne Feature'
export const CRITERIA = 'Kriterien'
export const QUESTIONS = 'Fragen und Entscheidungen'
export const TASKS = 'Tasks'
export const FINDINGS = 'Prüfmeldungen'
export const NOTHING_OPEN = 'nichts offen'
/** Hinweis bei einem Intent, der hier nur Kriterien abdeckt (Vorschlag, offen). */
export const COVERS_ONLY = 'deckt hier nur Kriterien ab'

/** Status, bei dem eine Entscheidung angenommen werden kann. */
const PROPOSED = 'vorgeschlagen'
/** Angenommene, abgelehnte und ersetzte Entscheidungen sind entschieden; erledigt erst ohne offene Fragen. */
const isSettled = (status: string) => /^(angenommen|abgelehnt|ersetzt)/.test(status)
/** Abgelehnte oder ersetzte Entscheidungen: ihre offenen Fragen sind erledigt. */
const isClosedAdr = (status: string) => /^(abgelehnt|ersetzt)/.test(status)
const isClosed = (status: string) => status === 'done' || status === 'cancelled'

const at = (i: Item, line = i.line): { target?: Target } => (i.path ? { target: { path: i.path, line } } : {})
const keyOf = (i: Item) => `${i.type}:${i.id}`
const byId = (a: Item, b: Item) => a.id.localeCompare(b.id)
/** Objekt-Schlüssel ohne Teil: intent:I-0004#T1 → intent:I-0004. */
const base = (k: string) => k.split('#')[0] ?? k

/** Balken aus Blöcken, z. B. ███░░░░░░░ für 3 von 10. */
export function barOf(covered: number, total: number, width = 10): string {
  if (total <= 0) return ''
  const full = Math.round((Math.min(Math.max(covered, 0), total) / total) * width)
  return '█'.repeat(full) + '░'.repeat(width - full)
}

/** Je Feature: abgedeckt von gesamt, „keine Kriterien“ oder „unbekannt“. */
export function barsOf(o: Objects): Bar[] {
  return o.items
    .filter(i => i.type === 'feature')
    .map(f => {
      const b = { key: `feature:${f.id}`, text: featureText(f), ...at(f) }
      if (f.criteria.length === 0) return { ...b, covered: null, total: 0, note: 'keine Kriterien' }
      const p = f.progress
      if (!p) return { ...b, covered: null, total: f.criteria.length, note: 'unbekannt: noch kein Task nennt ein Kriterium' }
      return { ...b, covered: p.covered.length, total: p.total, note: `${p.covered.length} von ${p.total} Kriterien abgedeckt` }
    })
}

type NodeInput = Omit<TreeNode, 'children' | 'isOpenAtStart' | 'tone'> & Partial<Pick<TreeNode, 'children' | 'isOpenAtStart' | 'tone'>>

/** Knoten mit Vorgaben; Erledigtes steht ausgegraut da (AC-06). */
function node(n: NodeInput): TreeNode {
  return { children: [], isOpenAtStart: false, ...n, tone: n.isDone ? 'dim' : (n.tone ?? 'normal') }
}

/** Gruppe mit ihren Einträgen; ohne Einträge keine Gruppe. Erledigt, wenn alles darin erledigt ist. */
function group(parent: string, part: string, text: string, children: TreeNode[], note?: string): TreeNode[] {
  if (children.length === 0) return []
  const open = children.filter(c => !c.isDone).length
  return [
    node({
      key: `${parent}/${part}`,
      kind: 'group',
      text,
      note: note ?? (open ? `${open} offen` : 'alles erledigt'),
      isDone: open === 0,
      children,
      // Offen beim Öffnen: laufende Arbeit und Entscheidungen, die auf Annahme warten.
      isOpenAtStart: children.some(c => c.isOpenAtStart || c.accept !== undefined),
    }),
  ]
}

function questionNode(i: Item, q: Item['open'][number], parent: string, isDone: boolean): TreeNode {
  return node({
    key: `${parent}/q:${q.line}`,
    kind: 'question',
    text: q.text,
    note: /^Offen:/.test(q.text) ? 'offene Fachfrage' : 'ungeklärter Vorschlag',
    isDone,
    hasDetails: true,
    ...at(i, q.line),
  })
}

function adrNode(a: Item, parent: string): TreeNode {
  const key = `${parent}/adr:${a.id}`
  const proposed = a.status === PROPOSED
  const questions = a.open.map(q => questionNode(a, q, key, isClosedAdr(a.status)))
  return node({
    key,
    kind: 'adr',
    text: `${a.id} ${a.title}`,
    note: a.status || 'ohne Status',
    // Angenommen mit offener Frage bleibt offen (AC-07: „Offen“ blendet nur Erledigtes aus).
    isDone: isSettled(a.status) && questions.every(q => q.isDone),
    tone: proposed ? 'warning' : 'normal',
    hasDetails: true,
    ...(SHOW_ID.test(a.id) ? { show: a.id } : {}),
    ...(proposed && ADR_ID.test(a.id) ? { accept: a.id } : {}),
    ...at(a),
    children: questions,
  })
}

function taskNode(i: Item, t: Item['tasks'][number], parent: string): TreeNode {
  return node({ key: `${parent}/task:${t.id}`, kind: 'task', text: `${t.id} ${t.title}`, note: taskStatus(t.status), isDone: isClosed(t.status), ...at(i, t.line) })
}

function intentNode(i: Item, parent: string, coversOnly = false): TreeNode {
  const key = `${parent}/intent:${i.id}`
  const finished = i.tasks.filter(t => t.status === 'done').length
  const counted = i.tasks.length - i.tasks.filter(t => t.status === 'cancelled').length
  return node({
    key,
    kind: 'intent',
    text: `${i.id} ${i.title}`,
    note: [intentStatus(i.status), `${finished} von ${counted} Tasks erledigt`, coversOnly ? COVERS_ONLY : ''].filter(Boolean).join(' · '),
    isDone: isClosed(i.status),
    hasDetails: true,
    ...(SHOW_ID.test(i.id) ? { show: i.id } : {}),
    ...at(i),
    children: i.tasks.map(t => taskNode(i, t, key)),
    isOpenAtStart: isRunning(i),
  })
}

/**
 * Die Arbeit als Baum je Feature (Feature feature-tree, AC-01 bis AC-05): je Feature die Gruppen
 * „Kriterien“, „Fragen und Entscheidungen“ (offene Fragen des Features und die Entscheidungen, auf
 * die es verweist, mit deren offenen Fragen darunter) und „Tasks“ (Intents, die das Feature mit
 * `feature:` nennen oder mit `covers:` eines seiner Kriterien abdecken, darunter ihre Tasks). Was zu
 * keinem Feature gehört, steht unter „ohne Feature“, die Prüfmeldungen in einer eigenen Gruppe
 * darunter. Aufgeklappt sind beim Öffnen die Features mit einem Intent in Arbeit oder in Prüfung.
 *
 * Schlüssel folgen dem Pfad (z. B. tree:feature:F-0012/questions/adr:ADR-0005), weil dieselbe
 * Entscheidung oder derselbe Intent unter mehreren Features steht.
 */
export function treeOf(o: Objects): TreeNode[] {
  const byKey = new Map(o.items.map(i => [keyOf(i), i]))
  const features = o.items.filter(i => i.type === 'feature')
  const featureKeys = new Set(features.map(keyOf))
  const bars = new Map(barsOf(o).map(b => [b.key, b]))
  const placed = new Set<string>()
  const items = (keys: string[], type: string) =>
    [...new Set(keys)]
      .map(k => byKey.get(k))
      .filter((i): i is Item => !!i && i.type === type)
      .sort(byId)

  const out: TreeNode[] = features.map(f => {
    const key = keyOf(f)
    const nodeKey = `tree:${key}`
    const implementing = items(o.relations.filter(r => r.kind === 'implements' && r.to === key).map(r => r.from), 'intent')
    // Ein Intent, der hier nur Kriterien abdeckt, steht auch hier, mit Hinweis (Vorschlag, offen).
    const covering = items(o.relations.filter(r => r.kind === 'covers' && base(r.to) === key).map(r => base(r.from)), 'intent').filter(
      i => !implementing.includes(i),
    )
    const adrs = items(o.relations.filter(r => r.kind === 'references' && r.from === key).map(r => r.to), 'adr')
    for (const x of [...implementing, ...covering, ...adrs]) placed.add(keyOf(x))
    const covered = new Set(f.progress?.covered ?? [])
    const criteria = f.criteria.map(c =>
      node({
        key: `${nodeKey}/criteria/${c.id}`,
        kind: 'criterion',
        text: `${c.id} ${c.text}`.trim(),
        note: covered.has(c.id) ? 'abgedeckt' : '',
        isDone: covered.has(c.id),
        ...at(f, c.line),
      }),
    )
    const bar = bars.get(key)!
    const intents = [
      ...implementing.map(i => intentNode(i, `${nodeKey}/tasks`)),
      ...covering.map(i => intentNode(i, `${nodeKey}/tasks`, true)),
    ].sort((a, b) => a.text.localeCompare(b.text))
    const children = [
      ...group(nodeKey, 'criteria', CRITERIA, criteria, bar.covered === null ? 'unbekannt' : `${bar.covered} von ${bar.total} abgedeckt`),
      ...group(nodeKey, 'questions', QUESTIONS, [
        ...f.open.map(q => questionNode(f, q, `${nodeKey}/questions`, false)),
        ...adrs.map(a => adrNode(a, `${nodeKey}/questions`)),
      ]),
      ...group(nodeKey, 'tasks', TASKS, intents),
    ]
    return node({
      key: nodeKey,
      kind: 'feature',
      text: featureText(f),
      note: bar.covered === null ? (bar.total === 0 ? 'keine Kriterien' : 'unbekannt') : `${bar.covered}/${bar.total}`,
      ...(bar.covered === null ? {} : { progress: { covered: bar.covered, total: bar.total } }),
      // Ohne Kriterien, Fragen und Intents ist ein Feature nicht erledigt, sondern noch leer.
      isDone: children.length > 0 && children.every(c => c.isDone),
      ...at(f),
      children,
      isOpenAtStart: [...implementing, ...covering].some(isRunning),
    })
  })

  const NONE = 'tree:none'
  const looseIntents = o.items.filter(i => i.type === 'intent' && !placed.has(keyOf(i)) && !hasFeature(o, i, featureKeys)).sort(byId)
  const looseAdrs = o.items.filter(i => i.type === 'adr' && !placed.has(keyOf(i))).sort(byId)
  const loose = [
    ...group(NONE, 'questions', QUESTIONS, looseAdrs.map(a => adrNode(a, `${NONE}/questions`))),
    ...group(NONE, 'tasks', TASKS, looseIntents.map(i => intentNode(i, `${NONE}/tasks`))),
  ]
  if (loose.length) {
    const count = (n: number, one: string, many: string) => (n ? `${n} ${n === 1 ? one : many}` : '')
    out.push(
      node({
        key: NONE,
        kind: 'none',
        text: NO_FEATURE,
        note: [count(looseIntents.length, 'Intent', 'Intents'), count(looseAdrs.length, 'Entscheidung', 'Entscheidungen')].filter(Boolean).join(', '),
        isDone: loose.every(c => c.isDone),
        children: loose,
        isOpenAtStart: looseIntents.some(isRunning),
      }),
    )
  }

  // Prüfmeldungen gehören zu keiner der drei Gruppen: eigene Gruppe unter dem Baum (Vorschlag, offen).
  const findings = o.findings.map((f, n) =>
    node({
      key: `tree:findings/${n}`,
      kind: 'finding',
      text: f.message,
      note: f.path ? (f.line ? `${f.path}:${f.line}` : f.path) : 'ohne Datei',
      isDone: false,
      ...(f.path ? { target: { path: f.path, line: f.line ?? 1 } } : {}),
    }),
  )
  if (findings.length) {
    out.push(node({ key: 'tree:findings', kind: 'findings', text: FINDINGS, note: `${findings.length}`, isDone: false, children: findings, isOpenAtStart: true }))
  }
  return out
}

/** Hat ein Intent ein Feature (über implements)? Sonst steht er unter „ohne Feature“. */
const hasFeature = (o: Objects, i: Item, features: Set<string>) =>
  o.relations.some(r => r.kind === 'implements' && r.from === keyOf(i) && features.has(r.to))

/**
 * Filter (AC-07): „Offen“ blendet Erledigtes aus und damit auch Features, Gruppen und „ohne
 * Feature“, in denen nichts mehr offen ist; „Alle“ zeigt alles, Erledigtes ausgegraut.
 */
export function filterTree(ns: TreeNode[], f: WorkFilter): TreeNode[] {
  if (f === 'all') return ns
  return ns.flatMap(n => {
    if (n.isDone) return []
    const children = filterTree(n.children, f)
    const isContainer = n.kind === 'feature' || n.kind === 'none' || n.kind === 'group' || n.kind === 'findings'
    // Ein Behälter, dessen Einträge alle ausgeblendet sind, entfällt; einer ohne Einträge (Feature
    // ohne Kriterien) bleibt als Zeile mit Hinweis stehen.
    return isContainer && n.children.length > 0 && children.length === 0 ? [] : [{ ...n, children }]
  })
}

/** Zeile oben im Reiter: welcher Filter gilt … */
export const filterLine = (f: WorkFilter) => (f === 'open' ? 'Filter: Offen – Erledigtes ausgeblendet.' : 'Filter: Alle – Erledigtes ausgegraut.')
/** … und wie man umschaltet (Knopf mit der Taste f). */
export const filterSwitch = (f: WorkFilter) => (f === 'open' ? 'alle zeigen' : 'nur Offenes')
export const nextFilter = (f: WorkFilter): WorkFilter => (f === 'open' ? 'all' : 'open')
/** Hinweis, wenn unter „Offen“ nichts mehr steht. */
export const NOTHING_OPEN_HINT = `${NOTHING_OPEN} · f zeigt alle`

export const workOf = (o: Objects): Work => ({ tree: treeOf(o) })

/** Anweisung, die „bearbeiten“ ins Eingabefeld legt. */
export const editOf = (ref: string) => `Bearbeite ${ref}`

/**
 * Verweis eines Eintrags: Datei und Zeile, ohne Datei (z. B. Prüfmeldung zum ganzen Repo) der
 * Text des Eintrags in Anführungszeichen.
 */
export const nodeRef = (n: Pick<TreeNode, 'target' | 'text'>, ref: (t: Target) => string = refOf) => (n.target ? ref(n.target) : `„${n.text}“`)

// ── Annehmen (Feature work-progress AC-04, feature-tree AC-13) ─────────────────

/** Fassung der Ausgabe von `leno adr accept --json`. */
export const ACCEPT_FORMAT = 'leno.adr-accept/1'

/**
 * Ergebnis von „annehmen“ für den Bereich: was leno geändert und geprüft hat und der nächste
 * Schritt; `instruction` ist die Commit-Anweisung, die der Knopf ins Eingabefeld legt (nur, wenn
 * kein Intent aktiv ist und leno einen kurzen Branch vorschlägt).
 */
export type Accepted = { notice: string; instruction?: string }

/** Längste Commit-Anweisung, die der Knopf übernimmt. */
export const INSTRUCTION_MAX = 1000

/**
 * Commit-Anweisung aus dem nächsten Schritt, nur wenn alles zu dieser Entscheidung passt: kurzer
 * Branch docs/<kennung>-accepted, Kennung wie angefragt, Pfad ohne Leerraum oder `..` (safePath),
 * begrenzte Länge. Sonst leer: Die Meldung erscheint, aber ohne Knopf; ein Dateiname mit Freitext
 * landet so nie als Anweisung im Chat.
 */
function instructionOf(id: string, o: Record<string, unknown>, next: Record<string, unknown> | undefined): string {
  if (next?.kind !== 'branch' || next.branch !== `docs/${id}-accepted` || o.id !== id || !safePath(o.path)) return ''
  const text = str(next.instruction)
  return text.length <= INSTRUCTION_MAX && text.includes(safePath(o.path)) ? text : ''
}

/**
 * Bewertet `leno adr accept <id> --json`. `undefined`: leno kennt `--json` hier noch nicht (Exit 2
 * oder keine lesbare Ausgabe); dann gilt die Textausgabe (acceptedText).
 */
export function judgeAccept(id: string, run: FilesRun): Accepted | undefined {
  if (run.kind !== 'done') return { notice: `${id} nicht angenommen: leno ließ sich nicht ausführen.` }
  if (run.exitCode === 2) return undefined
  let raw: unknown
  try {
    raw = JSON.parse(run.stdout)
  } catch {
    return undefined
  }
  if (typeof raw !== 'object' || raw === null || (raw as { format?: unknown }).format !== ACCEPT_FORMAT) return undefined
  const o = raw as Record<string, unknown>
  const message = str(o.message)
  // Abbruch: nichts geändert, keine Datei; die Meldung sagt warum.
  if (run.exitCode !== 0 && o.changed !== true && !str(o.path)) return { notice: `${id}: ${message || `beendet mit Fehler ${run.exitCode}`}` }
  const findings = (Array.isArray(o.findings) ? o.findings : [])
    .map(f => (typeof f === 'object' && f !== null ? (f as Record<string, unknown>) : {}))
    .map(f => [str(f.path) + (typeof f.line === 'number' && f.line > 0 ? `:${f.line}` : ''), str(f.message)].filter(Boolean).join(': '))
    .filter(Boolean)
  const check = findings.length ? `Prüfung: ${findings.length} Meldung(en): ${findings.join('; ')}` : 'Prüfung: keine Meldungen.'
  const next = typeof o.next === 'object' && o.next !== null ? (o.next as Record<string, unknown>) : undefined
  const step = next && str(next.text) ? ` · Weiter: ${str(next.text)}` : ''
  const instruction = instructionOf(id, o, next)
  return { notice: `${message}${message ? ' · ' : ''}${check}${step}`, ...(instruction ? { instruction } : {}) }
}

/** Ergebnis aus der Textausgabe eines leno, das `--json` bei `adr accept` noch nicht kennt. */
export function acceptedText(id: string, run: FilesRun): Accepted {
  if (run.kind !== 'done') return { notice: `${id} nicht angenommen: leno ließ sich nicht ausführen.` }
  if (run.exitCode === 2) return { notice: `${id} nicht angenommen: ${lenoOldFor('leno adr accept')}` }
  const lines = (run.exitCode === 0 ? run.stdout : `${run.stdout}\n${run.stderr}`).split('\n').map(str).filter(Boolean)
  const text = lines.join(' · ').replace(/^leno adr accept: /, '')
  return { notice: run.exitCode === 0 ? text : `${id}: ${text || `beendet mit Fehler ${run.exitCode}`}` }
}
