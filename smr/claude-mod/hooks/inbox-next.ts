// Reiter „Eingang“ nach dem Erfassen (Feature inbox, AC-12, AC-13): der nächste Schritt für neue,
// noch nicht committete Einträge aus `leno note next --json` (Vertrag leno.note-next/1). leno
// committet nie; der Knopf legt die Commit-Anweisung nur ins Eingabefeld. Reines Modell.

import type { InboxNext } from '../types'
import type { FilesRun } from './files'
import { safePath, str } from './model'
import { INSTRUCTION_MAX } from './work'

export type { InboxNext }

/** Fassung der Ausgabe von `leno note next --json`. */
export const NOTE_NEXT_FORMAT = 'leno.note-next/1'

const NOTE_ID = /^N-[0-9]{4,}$/

/** Kurzer Branch, den leno für diese Einträge vorschlägt: docs/<erste>[-<letzte>]-inbox. */
export const inboxBranch = (ids: string[]) =>
  ids.length === 1 ? `docs/${ids[0]}-inbox` : `docs/${ids[0]}-${ids[ids.length - 1]}-inbox`

/**
 * Bewertet `leno note next --json`. null: nichts anstehend, leno kennt den Befehl nicht (Exit 2),
 * ließ sich nicht ausführen oder lieferte Unlesbares; dann zeigt der Reiter keinen Schritt.
 * Die Commit-Anweisung übernimmt der Knopf nur, wenn alles zu den Einträgen passt: Kennungen
 * N-xxxx, Pfade ohne Leerraum oder `..` (safePath), Branch wie von leno vorgeschlagen, jeder Pfad
 * in der Anweisung, begrenzte Länge. Sonst steht der Schritt ohne Knopf da.
 */
export function judgeInboxNext(run: FilesRun): InboxNext | null {
  if (run.kind !== 'done' || run.exitCode !== 0 || run.isTruncated) return null
  let raw: unknown
  try {
    raw = JSON.parse(run.stdout)
  } catch {
    return null
  }
  if (typeof raw !== 'object' || raw === null || (raw as { format?: unknown }).format !== NOTE_NEXT_FORMAT) return null
  const o = raw as Record<string, unknown>
  const next = typeof o.next === 'object' && o.next !== null ? (o.next as Record<string, unknown>) : undefined
  const notes = (Array.isArray(o.notes) ? o.notes : []).map(n => (typeof n === 'object' && n !== null ? (n as Record<string, unknown>) : {}))
  const text = str(next?.text)
  if (!next || !text || notes.length === 0) return null
  const ids = notes.map(n => str(n.id))
  const paths = notes.map(n => safePath(n.path))
  const isSound = ids.every(id => NOTE_ID.test(id)) && paths.every(Boolean)
  const instruction = str(next.instruction)
  const isButton =
    isSound &&
    next.kind === 'branch' &&
    next.branch === inboxBranch(ids) &&
    instruction.length > 0 &&
    instruction.length <= INSTRUCTION_MAX &&
    paths.every(p => instruction.includes(p))
  return { ids: isSound ? ids : [], text, ...(isButton ? { instruction } : {}) }
}

/** Kopf der Zeile im Reiter: welche Einträge noch nicht committet sind. */
export const inboxNextHead = (ids: string[]): string =>
  ids.length === 0 ? 'Neue Einträge sind noch nicht committet.' : `Noch nicht committet: ${ids.join(', ')}.`
