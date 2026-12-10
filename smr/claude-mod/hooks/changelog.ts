// Reines Modell des Reiters „Changelog“. Keine Engine-Imports, nur relative und Typ-Imports.
//
// Liest die Ausgabe von `leno changelog --json` (Vertrag leno.changelog/1, smr/contract/README.md)
// defensiv: die Einträge des Changelogs und „Noch nicht im Changelog“ je Intent. Den Prompt, den ein
// Klick auf eine Gruppe ins Eingabefeld legt, baut der Mod hier aus bereinigten Texten (str).
// Feature: docs/features/F-0011-changelog-view.md.

import type { ChangelogCommit, ChangelogData, ChangelogEntry, ChangelogGroup, ChangelogState, Target } from '../types'
import { LENO_ABSENT, intentStatus, lenoOldFor, num, refOf, safePath, str } from './model'
import type { LenoRun } from './model'

export type { ChangelogData, ChangelogEntry, ChangelogGroup, ChangelogState }

/** Vertrag, den dieses Modell liest. */
export const CHANGELOG_FORMAT = 'leno.changelog/1'

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])
const count = (v: unknown): number => (typeof v === 'number' && Number.isInteger(v) && v >= 0 ? v : 0)
/** Kennung eines Intents, wie die Commit-Prüfung sie erkennt. */
const INTENT_ID = /^I-[0-9]+$/
/** Commit-Kennung: nur Hexadezimalzeichen. */
const HASH = /^[0-9a-f]{4,64}$/

/** Ziel eines Klicks, nur mit gültigem Pfad. */
const targetOf = (path: unknown, line: unknown): { target?: Target } => {
  const p = safePath(path)
  return p ? { target: { path: p, line: num(line) } } : {}
}

const commitOf = (v: unknown): ChangelogCommit | null =>
  isObj(v) && typeof v.hash === 'string' && HASH.test(v.hash) ? { hash: v.hash, subject: str(v.subject) } : null

/** Liest die Ausgabe von `leno changelog --json`. */
export function parseChangelog(text: string): { data?: ChangelogData; problem?: string } {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'kein gültiges JSON' }
  }
  if (!isObj(raw) || typeof raw.format !== 'string') return { problem: 'unbekanntes Format' }
  if (raw.format !== CHANGELOG_FORMAT) {
    return raw.format.startsWith('leno.changelog/')
      ? { problem: `neuere Fassung der Daten (${str(raw.format)}), bitte die Ansicht aktualisieren` }
      : { problem: 'unbekanntes Format' }
  }
  const path = safePath(raw.path) || 'CHANGELOG.md'
  const entries: ChangelogEntry[] = arr(raw.entries)
    .filter(isObj)
    .map((e, n) => ({
      key: `entry:${n}`,
      title: str(e.title) || str(e.id),
      ...targetOf(e.path, e.line),
      items: arr(e.items)
        .filter(isObj)
        .map((it, m) => ({ key: `entry:${n}:${m}`, text: str(it.text), section: str(it.section), ...targetOf(e.path, it.line) }))
        .filter(it => it.text),
    }))
    .filter(e => e.title)
  const p = isObj(raw.pending) ? raw.pending : {}
  const groups: ChangelogGroup[] = []
  for (const g of arr(p.groups)) {
    if (!isObj(g)) continue
    // Eine Kennung, die nicht wie ein Intent aussieht, zeigt der Reiter nicht als Gruppe eines Intents.
    // Groß geschrieben wie in den Intents, auch wenn ein älteres leno sie so liefert, wie sie im Commit steht.
    const intent = g.intent === null || g.intent === undefined ? '' : str(g.intent).toUpperCase()
    if (intent && !INTENT_ID.test(intent)) continue
    const isKnown = !!intent && g.isKnown === true
    groups.push({
      key: intent ? `group:${intent}` : 'group:none',
      intent,
      title: isKnown ? str(g.title) : '',
      isKnown,
      status: isKnown ? str(g.status) : '',
      count: count(g.count),
      commits: arr(g.commits).map(commitOf).filter((c): c is ChangelogCommit => c !== null),
      ...(isKnown ? targetOf(g.path, g.line) : {}),
    })
  }
  const findings = arr(raw.findings)
    .filter(isObj)
    .map((f, n) => ({ key: `finding:${n}`, text: str(f.message), ...targetOf(f.path, f.line) }))
    .filter(f => f.text)
  return {
    data: {
      path,
      exists: raw.exists === true,
      since: commitOf(p.since),
      count: count(p.count),
      isLimited: p.isLimited === true,
      groups,
      notes: arr(p.notes).map(str).filter(Boolean),
      entries,
      findings,
    },
  }
}

/** leno kennt `changelog` noch nicht; fehlt leno ganz, gilt LENO_ABSENT. */
export const CHANGELOG_OLD = lenoOldFor('leno changelog')

/** Wie der Aufruf von `leno changelog --json` ausging, als Daten oder Hinweis. */
export function judgeChangelog(r: LenoRun): { data?: ChangelogData; problem?: string } {
  const problem = (why: string) => ({ problem: `leno hat keinen lesbaren Changelog geliefert (${why}).` })
  if (r.kind === 'absent') return { problem: LENO_ABSENT }
  if (r.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (r.exitCode === 2) return { problem: CHANGELOG_OLD }
  if (r.exitCode !== 0) return problem(`beendet mit Fehler ${r.exitCode}`)
  if (r.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseChangelog(r.stdout)
  return parsed.data ? parsed : problem(parsed.problem ?? 'unbekanntes Format')
}

/**
 * Neuer Stand des Reiters: neue Daten ersetzen alles; schlägt ein späteres Lesen fehl, bleiben die
 * zuletzt gelesenen Daten stehen, und der Grund steht dabei.
 */
export function nextChangelog(prev: ChangelogState | null, now: { data?: ChangelogData; problem?: string }): ChangelogState {
  if (now.data) return { data: now.data }
  return prev?.data ? { data: prev.data, problem: now.problem } : { problem: now.problem ?? LENO_ABSENT }
}

const commits = (n: number) => `${n} Commit${n === 1 ? '' : 's'}`
const short = (h: string) => h.slice(0, 7)

/**
 * Kopfzeile von „Noch nicht im Changelog“, z. B. „3 Commits seit abc1234“. Ist die Zahl begrenzt,
 * sind es mehr („mehr als 200 Commits“), wie in der Textausgabe von `leno changelog`.
 */
export function pendingHead(d: ChangelogData): string {
  const since = d.since ? `seit ${short(d.since.hash)} (${d.since.subject})` : 'seit Beginn'
  return `${d.isLimited ? `mehr als ${d.count} Commits` : commits(d.count)} ${since}`
}

/** Zeile einer Gruppe: Kennung und Titel, dahinter Status, Anzahl und letzter Commit. */
export function groupText(g: ChangelogGroup): { text: string; note: string } {
  if (!g.intent) return { text: 'ohne Intent', note: [commits(g.count), g.commits[0]?.subject ? `zuletzt: ${g.commits[0].subject}` : ''].filter(Boolean).join(' · ') }
  const text = g.isKnown && g.title ? `${g.intent} ${g.title}` : g.intent
  const parts = [g.isKnown ? (g.status ? intentStatus(g.status) : '') : 'Intent nicht gefunden', commits(g.count)]
  if (g.commits[0]?.subject) parts.push(`zuletzt: ${g.commits[0].subject}`)
  return { text, note: parts.filter(Boolean).join(' · ') }
}

/**
 * Prompt, den ein Klick auf eine Gruppe ins Eingabefeld legt (abgeschickt wird erst mit Enter).
 * `ref` macht aus der Intent-Datei einen Verweis, `prefix` steht im Arbeitsordner vor dem Pfad des
 * Changelogs. Gibt es noch kein Changelog, schlägt er vor, es anzulegen (AC-05).
 */
export function promptOf(d: ChangelogData, g: ChangelogGroup, ref: (t: Target) => string = refOf, prefix = ''): string {
  const file = `${prefix}${d.path}`
  const verb = d.exists ? `Ergänze ${file} um` : `Lege ${file} an und ergänze`
  if (!g.intent) {
    const since = d.since ? ` seit ${short(d.since.hash)}` : ''
    // „den Commit“ bei einem, sonst „die 3 Commits“.
    const what = g.count === 1 ? 'den Commit' : `die ${commits(g.count)}`
    return `${verb} ${what} ohne Intent${since}`
  }
  if (!g.isKnown) return `${verb} ${g.intent} (Intent nicht gefunden)`
  const title = g.title ? ` (${g.title})` : ''
  return `${verb} ${g.intent}${title}${g.target ? ` ${ref(g.target)}` : ''}`
}
