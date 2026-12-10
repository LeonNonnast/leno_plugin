// Details im Reiter „Arbeit“ (Feature feature-tree): liest die Ausgabe von `leno show <kennung>
// --json` (Vertrag leno.show/1, smr/contract/README.md) defensiv und macht daraus Zeilen für die
// Anzeige. Der Mod parst kein Markdown; Abschnitte, Tasks und Branches kommen fertig aus leno.
// Keine Engine-Imports.

import type { FilesRun } from './files'
import { lenoOldFor, num, safePath, str } from './model'
import type { Target } from './model'
import type { ShowDetails, ShowIntent, ShowSection, ShowState, ShowTask } from '../types'

export const SHOW_FORMAT = 'leno.show/1'

/** Wie lange `leno show` brauchen darf. */
export const SHOW_TIMEOUT_MS = 10000

export type { ShowDetails, ShowIntent, ShowSection, ShowState, ShowTask }

export const SHOW_LOADING = 'Lese die Details …'
export const SHOW_OLD = lenoOldFor('leno show')
export const NOT_DESCRIBED = 'nicht beschrieben'
export const NO_BRANCH = 'kein Branch'

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])
const strs = (v: unknown): string[] => arr(v).map(str).filter(Boolean)
/** Zahl ab 0, sonst 0. */
const count = (v: unknown): number => (typeof v === 'number' && Number.isInteger(v) && v >= 0 ? v : 0)
/** Mehrzeiliger Text: je Zeile ohne Steuerzeichen; leere Zeilen am Rand entfallen, mehrere als eine. */
function textLines(v: unknown): string[] {
  if (typeof v !== 'string') return []
  const out: string[] = []
  for (const l of v.split('\n').map(str)) {
    if (l === '' && (out.length === 0 || out[out.length - 1] === '')) continue
    out.push(l)
  }
  while (out.length && out[out.length - 1] === '') out.pop()
  return out
}

/** Bewertet einen Lauf von `leno show <kennung> --json`. */
export function judgeShow(run: FilesRun): ShowState {
  if (run.kind === 'absent') return { problem: 'leno ließ sich nicht ausführen.' }
  if (run.kind === 'timeout') return { problem: 'leno hat für die Details zu lange gebraucht.' }
  if (run.exitCode === 2) return { problem: SHOW_OLD }
  if (run.isTruncated) return { problem: 'Die Details sind zu groß.' }
  let raw: unknown
  try {
    raw = JSON.parse(run.stdout)
  } catch {
    return { problem: `leno hat keine lesbaren Details geliefert${run.exitCode ? ` (Fehler ${run.exitCode})` : ''}.` }
  }
  if (!isObj(raw) || raw.format !== SHOW_FORMAT) return { problem: 'leno liefert die Details in einer neueren Fassung; leno oder den Mod aktualisieren.' }
  if (raw.found !== true) return { isMissing: true, problem: `nicht gefunden${str(raw.message) ? `: ${str(raw.message)}` : ''}` }
  const path = safePath(raw.path)
  const intent = isObj(raw.intent) ? raw.intent : undefined
  return {
    details: {
      type: str(raw.type),
      id: str(raw.id),
      title: str(raw.title),
      status: str(raw.status),
      ...(path ? { target: { path, line: num(raw.line) } } : {}),
      sections: arr(raw.sections)
        .filter(isObj)
        .map(s => ({ name: str(s.name), lines: textLines(s.text) }))
        .filter(s => s.name),
      ...(intent
        ? {
            intent: {
              branches: strs(intent.branches),
              done: count(intent.done),
              total: count(intent.total),
              tasks: arr(intent.tasks)
                .filter(isObj)
                .map(t => ({ id: str(t.id), title: str(t.title), status: str(t.status), covers: strs(t.covers), duties: strs(t.duties) }))
                .filter(t => t.id),
            },
          }
        : {}),
    },
  }
}

const INTENT_STATUS: Record<string, string> = { planned: 'geplant', in_progress: 'in Arbeit', review: 'in Prüfung', done: 'erledigt', cancelled: 'abgebrochen' }
const TASK_STATUS: Record<string, string> = { open: 'offen', in_progress: 'in Arbeit', done: 'erledigt', cancelled: 'abgebrochen' }

/** Eine Zeile der Details; `isHead` für Überschriften, `isDim` für Leeres und Erledigtes. */
export type DetailLine = { text: string; isHead?: boolean; isDim?: boolean }

/**
 * Zeilen der Details (AC-09): bei einer Entscheidung Status und die Abschnitte (Kontext, Optionen,
 * Entscheidung, Folgen), bei einem Intent Stand, Branch, die Abschnitte (Ziel steht in „Bezug und
 * Änderung“) und die Tasks mit Status, abgedeckten Kriterien und Pflichten. Ein fehlender oder
 * leerer Abschnitt steht als „nicht beschrieben“ da.
 */
export function detailLines(d: ShowDetails): DetailLine[] {
  const out: DetailLine[] = []
  const i = d.intent
  if (i) {
    out.push({ text: `Stand: ${INTENT_STATUS[d.status] ?? (d.status || 'ohne Status')} · ${i.done} von ${i.total} Tasks erledigt` })
    out.push({ text: `Branch: ${i.branches.length ? i.branches.join(', ') : NO_BRANCH}` })
  } else out.push({ text: `Status: ${d.status || 'ohne Status'}` })
  for (const s of d.sections) {
    out.push({ text: s.name, isHead: true })
    if (s.lines.length === 0) out.push({ text: NOT_DESCRIBED, isDim: true })
    else out.push(...s.lines.map(text => ({ text })))
  }
  if (i) {
    out.push({ text: 'Tasks', isHead: true })
    if (i.tasks.length === 0) out.push({ text: 'keine Tasks', isDim: true })
    for (const t of i.tasks) {
      const parts = [`${t.id} ${t.title}`, TASK_STATUS[t.status] ?? t.status]
      if (t.covers.length) parts.push(`deckt ${t.covers.join(', ')}`)
      parts.push(t.duties.length ? `Pflichten: ${t.duties.join(', ')}` : 'keine Pflichten')
      out.push({ text: parts.join(' · '), isDim: t.status === 'done' || t.status === 'cancelled' })
    }
  }
  return out
}

/** Details einer offenen Frage: der ganze Satz und wo er steht. */
export const questionLines = (text: string, t?: Target): DetailLine[] => [{ text }, { text: `steht in ${t ? `${t.path}:${t.line}` : 'keiner Datei'}`, isDim: true }]
