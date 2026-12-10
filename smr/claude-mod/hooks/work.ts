// Reiter „Arbeit“ als reines Modell (Feature work-progress): Fortschritt je Feature und die Liste
// „Zu erledigen“. Liest nur, was parseObjects aus `leno objects --json` geholt hat; den Fortschritt
// rechnet leno aus (Feld progress), hier wird er nur dargestellt. Keine Engine-Imports.

import type { Bar, Target, Todo, TreeNode, Work } from '../types'
import { featureText, intentStatus, isRunning, refOf, taskStatus } from './model'
import type { Item, Objects } from './model'

export type { Bar, Todo, TreeNode, Work }

/** Wie die Objekte zusammenhängen; steht über dem Reiter. */
export const CHAIN = 'Konzept → Feature → Akzeptanzkriterium ← Task ← Intent → Commits; Entscheidungen (ADRs) wirken quer auf alle.'

export const NOTHING_TO_DO = 'nichts zu erledigen'

/** Kennung, die `leno adr accept` annimmt; alles andere wird nicht ausgeführt. */
export const ADR_ID = /^ADR-[0-9]+$/

/** Status, bei dem eine Entscheidung angenommen werden kann. */
const PROPOSED = 'vorgeschlagen'
/** Abgelehnte oder ersetzte Entscheidungen: keine offenen Vorschläge mehr daraus. */
const isClosed = (status: string) => /^(abgelehnt|ersetzt)/.test(status)

const TYPE_LABEL: Record<string, string> = { feature: 'Feature', adr: 'Entscheidung' }

const at = (i: Item, line = i.line): { target?: Target } => (i.path ? { target: { path: i.path, line } } : {})
const placeOf = (t?: Target) => (t ? `${t.path}:${t.line}` : 'ohne Datei')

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
      const base = { key: `feature:${f.id}`, text: featureText(f), ...at(f) }
      if (f.criteria.length === 0) return { ...base, covered: null, total: 0, note: 'keine Kriterien' }
      const p = f.progress
      if (!p) return { ...base, covered: null, total: f.criteria.length, note: 'unbekannt: noch kein Task nennt ein Kriterium' }
      return { ...base, covered: p.covered.length, total: p.total, note: `${p.covered.length} von ${p.total} Kriterien abgedeckt` }
    })
}

/**
 * „Zu erledigen“: vorgeschlagene Entscheidungen, offene Tasks laufender Intents, ungeklärte
 * Vorschläge und Prüfmeldungen, je mit Ort.
 */
export function todoOf(o: Objects): Todo[] {
  const out: Todo[] = []
  for (const a of o.items.filter(i => i.type === 'adr' && i.status === PROPOSED)) {
    const t = at(a)
    out.push({
      key: `decision:${a.id}`,
      kind: 'decision',
      text: `${a.id} ${a.title}`,
      note: `Entscheidung vorgeschlagen · ${placeOf(t.target)}`,
      ...t,
      ...(ADR_ID.test(a.id) ? { accept: a.id } : {}),
    })
  }
  for (const i of o.items.filter(isRunning)) {
    for (const task of i.tasks.filter(x => x.status === 'open' || x.status === 'in_progress')) {
      const t = at(i, task.line)
      out.push({
        key: `task:${i.id}/${task.id}`,
        kind: 'task',
        text: `${i.id}/${task.id} ${task.title}`,
        note: `Task ${taskStatus(task.status)} (Intent ${intentStatus(i.status)}) · ${placeOf(t.target)}`,
        ...t,
      })
    }
  }
  for (const i of o.items.filter(x => (x.type === 'feature' || x.type === 'adr') && !isClosed(x.status))) {
    for (const q of i.open) {
      const t = at(i, q.line)
      out.push({
        key: `proposal:${i.type}:${i.id}:${q.line}`,
        kind: 'proposal',
        text: q.text,
        note: `${/^Offen:/.test(q.text) ? 'offene Fachfrage' : 'ungeklärter Vorschlag'} in ${TYPE_LABEL[i.type]} ${i.id} · ${placeOf(t.target)}`,
        ...t,
      })
    }
  }
  o.findings.forEach((f, n) => {
    const target = f.path ? { path: f.path, line: f.line ?? 1 } : undefined
    out.push({
      key: `finding:${n}`,
      kind: 'finding',
      text: f.message,
      note: `Prüfmeldung · ${f.path ? (f.line ? `${f.path}:${f.line}` : f.path) : 'ohne Datei'}`,
      ...(target ? { target } : {}),
    })
  })
  return out
}

const ADR_TONE = (status: string): TreeNode['tone'] => (status === 'vorgeschlagen' ? 'warning' : status === 'angenommen' ? 'success' : 'normal')
const keyOf = (i: Item) => `${i.type}:${i.id}`
const byId = (a: Item, b: Item) => a.id.localeCompare(b.id)

/** Bezeichnung der Gruppe für alles ohne Feature. */
export const NO_FEATURE = 'ohne Feature'
const NONE_KEY = 'tree:none'

// Schlüssel im Baum folgen dem Pfad (z. B. tree:feature:F-0012/adr:ADR-0005), weil dieselbe
// Entscheidung unter mehreren Features steht und alle Zeilen eine flache Liste bilden.

function taskNode(i: Item, t: Item['tasks'][number], parent: string): TreeNode {
  return {
    key: `${parent}/task:${t.id}`,
    kind: 'task',
    text: `${t.id} ${t.title}`,
    note: taskStatus(t.status),
    tone: t.status === 'in_progress' ? 'normal' : t.status === 'open' ? 'normal' : 'dim',
    ...at(i, t.line),
    children: [],
    isOpenAtStart: false,
  }
}

/** „3 erledigt, 2 abgebrochen“: abgeschlossene Tasks, erledigte und abgebrochene getrennt gezählt. */
export function closedText(done: number, cancelled: number): string {
  return [done ? `${done} erledigt` : '', cancelled ? `${cancelled} abgebrochen` : ''].filter(Boolean).join(', ')
}

function intentNode(i: Item, parent: string): TreeNode {
  const key = `${parent}/intent:${i.id}`
  const isClosedTask = (s: string) => s === 'done' || s === 'cancelled'
  const open = i.tasks.filter(t => !isClosedTask(t.status)).map(t => taskNode(i, t, key))
  const closed = i.tasks.filter(t => isClosedTask(t.status)).map(t => taskNode(i, t, key))
  const finished = i.tasks.filter(t => t.status === 'done').length
  const cancelled = i.tasks.filter(t => t.status === 'cancelled').length
  const counted = i.tasks.length - cancelled
  // Abgeschlossene Tasks stehen zusammengefasst als „n erledigt, m abgebrochen“ (Vorschlag, offen).
  const children = closed.length
    ? [...open, { key: `${key}/done`, kind: 'done' as const, text: closedText(finished, cancelled), note: '', tone: 'dim' as const, children: closed, isOpenAtStart: false }]
    : open
  return {
    key,
    kind: 'intent',
    text: `${i.id} ${i.title}`,
    note: `${intentStatus(i.status)} · ${finished} von ${counted} Tasks erledigt`,
    tone: isRunning(i) ? 'normal' : 'dim',
    ...at(i),
    children,
    isOpenAtStart: isRunning(i),
  }
}

function adrNode(a: Item, parent: string): TreeNode {
  return {
    key: `${parent}/adr:${a.id}`,
    kind: 'adr',
    text: `${a.id} ${a.title}`,
    note: a.status || 'ohne Status',
    tone: ADR_TONE(a.status),
    ...at(a),
    children: [],
    isOpenAtStart: false,
  }
}

/**
 * Die Arbeit als Baum (Feature nested-overview): Features mit ihren Intents (`implements`) und den
 * Entscheidungen, auf die sie verweisen (`references`); darunter die Tasks der Intents. Intents
 * und Entscheidungen ohne Feature stehen in der Gruppe „ohne Feature“. Aufgeklappt sind beim Öffnen
 * genau die Features mit einem Intent in Arbeit oder in Prüfung.
 */
export function treeOf(o: Objects): TreeNode[] {
  const byKey = new Map(o.items.map(i => [keyOf(i), i]))
  const features = o.items.filter(i => i.type === 'feature')
  const featureKeys = new Set(features.map(keyOf))
  const bars = new Map(barsOf(o).map(b => [b.key, b]))
  const placed = new Set<string>()
  const related = (kind: string, from: (f: string) => boolean, to: (t: string) => boolean) =>
    o.relations.filter(r => r.kind === kind && from(r.from) && to(r.to))
  const out: TreeNode[] = features.map(f => {
    const key = keyOf(f)
    const intents = related('implements', () => true, t => t === key)
      .map(r => byKey.get(r.from))
      .filter((i): i is Item => !!i && i.type === 'intent')
      .sort(byId)
    const adrs = related('references', x => x === key, () => true)
      .map(r => byKey.get(r.to))
      .filter((a): a is Item => !!a && a.type === 'adr')
      .sort(byId)
    for (const x of [...intents, ...adrs]) placed.add(keyOf(x))
    const bar = bars.get(key)!
    const node = `tree:${key}`
    return {
      key: node,
      kind: 'feature',
      text: featureText(f),
      note: bar.covered === null ? (bar.total === 0 ? 'keine Kriterien' : 'unbekannt') : `${bar.covered}/${bar.total}`,
      ...(bar.covered === null ? {} : { progress: { covered: bar.covered, total: bar.total } }),
      tone: bar.covered === null ? 'dim' : 'normal',
      ...at(f),
      children: [...intents.map(i => intentNode(i, node)), ...adrs.map(a => adrNode(a, node))],
      isOpenAtStart: intents.some(isRunning),
    }
  })
  const loose = [
    ...o.items.filter(i => i.type === 'intent' && !placed.has(keyOf(i)) && !hasFeature(o, i, featureKeys)).sort(byId).map(i => intentNode(i, NONE_KEY)),
    ...o.items.filter(i => i.type === 'adr' && !placed.has(keyOf(i))).sort(byId).map(a => adrNode(a, NONE_KEY)),
  ]
  if (loose.length) {
    const intents = loose.filter(n => n.kind === 'intent').length
    const adrs = loose.length - intents
    out.push({
      key: NONE_KEY,
      kind: 'none',
      text: NO_FEATURE,
      note: [intents ? `${intents} ${intents === 1 ? 'Intent' : 'Intents'}` : '', adrs ? `${adrs} ${adrs === 1 ? 'Entscheidung' : 'Entscheidungen'}` : ''].filter(Boolean).join(', '),
      tone: 'dim',
      children: loose,
      isOpenAtStart: loose.some(n => n.isOpenAtStart),
    })
  }
  return out
}

/** Steht ein Intent schon unter einem Feature? (über implements; sonst „ohne Feature“) */
const hasFeature = (o: Objects, i: Item, features: Set<string>) =>
  o.relations.some(r => r.kind === 'implements' && r.from === keyOf(i) && features.has(r.to))

export const workOf = (o: Objects): Work => ({ bars: barsOf(o), todo: todoOf(o), tree: treeOf(o) })

/** Anweisung, die „bearbeiten“ ins Eingabefeld legt. */
export const editOf = (ref: string) => `Bearbeite ${ref}`

/**
 * Verweis eines Eintrags: Datei und Zeile, ohne Datei (z. B. Prüfmeldung zum ganzen Repo) der
 * Text des Eintrags in Anführungszeichen.
 */
export const todoRef = (d: Todo, ref: (t: Target) => string = refOf) => (d.target ? ref(d.target) : `„${d.text}“`)
