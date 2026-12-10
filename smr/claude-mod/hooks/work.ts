// Reiter „Arbeit“ als reines Modell (Feature work-progress): Fortschritt je Feature und die Liste
// „Zu erledigen“. Liest nur, was parseObjects aus `leno objects --json` geholt hat; den Fortschritt
// rechnet leno aus (Feld progress), hier wird er nur dargestellt. Keine Engine-Imports.

import type { Bar, Target, Todo, Work } from '../types'
import { intentStatus, isRunning, refOf, taskStatus } from './model'
import type { Item, Objects } from './model'

export type { Bar, Todo, Work }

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
      const base = { key: `feature:${f.id}`, text: f.title, ...at(f) }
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

export const workOf = (o: Objects): Work => ({ bars: barsOf(o), todo: todoOf(o) })

/** Anweisung, die „bearbeiten“ ins Eingabefeld legt. */
export const editOf = (ref: string) => `Bearbeite ${ref}`

/**
 * Verweis eines Eintrags: Datei und Zeile, ohne Datei (z. B. Prüfmeldung zum ganzen Repo) der
 * Text des Eintrags in Anführungszeichen.
 */
export const todoRef = (d: Todo, ref: (t: Target) => string = refOf) => (d.target ? ref(d.target) : `„${d.text}“`)
