// Reiter „Eingang“ (Feature inbox): Ideen, Feedback und Fehler aus dem Eingang des Repos, nach
// Status, neue zuerst. Quelle sind die Objekte vom Typ `note` aus `leno overview --json`; der Mod
// liest keine Markdown-Dateien. Reines Modell ohne Engine-Imports.

import type { Inbox, InboxGroup, InboxRow } from '../types'
import type { Item, Objects } from './model'

export type { Inbox, InboxGroup, InboxRow }

/** Status in Anzeigereihenfolge mit Überschrift; Unbekanntes steht danach unter „anderer Status“. */
const STATUS: { key: string; title: string }[] = [
  { key: 'neu', title: 'Neu' },
  { key: 'übernommen', title: 'Übernommen' },
  { key: 'erledigt', title: 'Erledigt' },
  { key: 'verworfen', title: 'Verworfen' },
]
// Die deutschen Werte liefert ein älteres leno.
const KIND: Record<string, string> = { idea: 'Idee', feedback: 'Feedback', bug: 'Fehler', idee: 'Idee', fehler: 'Fehler' }
const FROM: Record<string, string> = { human: 'Mensch', mensch: 'Mensch', agent: 'Agent' }

/** Leerer Eingang: wie man den ersten Eintrag anlegt. */
export const INBOX_EMPTY =
  'Noch keine Einträge. Festhalten mit „leno note add --kind idea --about <ziel> \"Text\"“ (Art: idea, feedback oder bug; Bezug z. B. ein Pfad, F-0003 oder mod).'

/** Ein leno, das den Eingang noch nicht ausliest. */
export const INBOX_OLD =
  'leno ist zu alt: Es kennt den Eingang („leno note add“) noch nicht. Aktualisieren: im Ordner cli des Marketplace „go install ./cmd/leno“, danach neu laden.'

export const INBOX_HINT =
  'Klick auf einen Eintrag legt einen Verweis ins Eingabefeld. Abarbeiten: Reiter „Abläufe“, Ablauf „Eingang abarbeiten“.'

/** Schlüssel der Kennzahl „neue Einträge im Eingang“ in leno.overview/1. */
export const INBOX_KPI = 'inbox'

/** Text der Kennzahl auf der Startseite (AC-06). */
export const inboxKpiText = (fresh: number): string => `Eingang: ${fresh} neu`

function rowOf(i: Item): InboxRow {
  const n = i.note ?? { kind: '', from: '', about: '', date: '', text: '', result: '' }
  const head = [KIND[n.kind] ?? (n.kind || 'ohne Art'), FROM[n.from] ?? (n.from || 'Mensch'), n.about ? `zu ${n.about}` : 'ohne Bezug']
  return {
    key: `note:${i.id}`,
    id: i.id,
    head: head.join(' · '),
    text: n.text || i.title,
    result: n.result,
    ...(i.path ? { target: { path: i.path, line: i.line } } : {}),
  }
}

/** Einträge nach Status: neu, übernommen, erledigt, verworfen, dann Unbekanntes; je Status jüngste Kennung zuerst. */
export function inboxOf(o: Objects): Inbox {
  const notes = o.items.filter(i => i.type === 'note')
  const byId = (a: Item, b: Item) => b.id.localeCompare(a.id)
  const known = new Set(STATUS.map(s => s.key))
  const groups: InboxGroup[] = STATUS.map(s => ({
    key: s.key,
    title: s.title,
    rows: notes.filter(i => i.status === s.key).sort(byId).map(rowOf),
  }))
  const other = notes.filter(i => !known.has(i.status)).sort(byId)
  if (other.length) groups.push({ key: 'other', title: 'Anderer Status', rows: other.map(rowOf) })
  return {
    isKnown: o.types.includes('note'),
    fresh: notes.filter(i => i.status === 'neu').length,
    groups: groups.filter(g => g.rows.length > 0),
  }
}
