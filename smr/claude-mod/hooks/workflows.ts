// Reines Modell des Reiters „Abläufe“ (Feature workflow-builder). Keine Engine-Imports, nur
// relative Imports und Typ-Imports.
//
// Liest `leno workflows --json` (leno.workflows/1) und `leno skills --json` (leno.skills/1)
// defensiv, bestimmt die Schritte eines Ablaufs, baut den Aufruf von `leno workflow render` und
// liest dessen Antwort (leno.workflow-render/1). Den Prompt setzt allein leno zusammen; hier wird
// nur gewählt und angezeigt.

import type { Builder, Pick, Preview, SkillInfo, Workflow, WorkflowField, WorkflowsState } from '../types'
import { LENO_ABSENT, lenoOldFor, safePath, str } from './model'
import type { FilesRun } from './files'

export type { Builder, Pick, Preview, SkillInfo, Workflow, WorkflowField, WorkflowsState }

export const WORKFLOWS_FORMAT = 'leno.workflows/1'
export const SKILLS_FORMAT = 'leno.skills/1'
export const RENDER_FORMAT = 'leno.workflow-render/1'

/** Wie lange `leno workflow render` brauchen darf. */
export const RENDER_TIMEOUT_MS = 10000

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const arr = (v: unknown): unknown[] => (Array.isArray(v) ? v : [])
/** Steuerzeichen außer Zeilenumbruch und Tab, dazu Zeilentrenn- und Richtungszeichen. */
const CONTROL_KEEP_LINES = new RegExp('[\\u0000-\\u0008\\u000b-\\u001f\\u007f-\\u009f\\u200e\\u200f\\u2028\\u2029\\u202a-\\u202e\\u2066-\\u2069]', 'g')
/** Text mit Zeilen (Prompt): diese Zeichen werden zu Leerzeichen, Zeilen bleiben. */
const multiline = (v: unknown): string => (typeof v === 'string' ? v.replace(/\r\n/g, '\n').replace(CONTROL_KEEP_LINES, ' ') : '')
/** Namen von Feldern, Abläufen und Skills: dieselben Regeln wie in leno. */
const NAME = /^[A-Za-z0-9][A-Za-z0-9._:/-]*$/

const KINDS = ['line', 'text', 'choice', 'feature', 'intent', 'task', 'note', 'execution', 'branch'] as const
const STEPS = ['select', 'kind', 'execution', 'finish'] as const

/** leno kennt `workflows` noch nicht; fehlt leno ganz, gilt LENO_ABSENT. */
export const WORKFLOWS_OLD = lenoOldFor('leno workflows')

function newer(format: unknown, prefix: string): string | undefined {
  return typeof format === 'string' && format.startsWith(prefix) ? `neuere Fassung der Daten (${str(format)}), bitte die Ansicht aktualisieren` : undefined
}

function parseField(v: unknown): WorkflowField | undefined {
  if (!isObj(v)) return undefined
  const name = str(v.name)
  const kind = KINDS.find(k => k === v.kind)
  if (!NAME.test(name) || !kind) return undefined
  const step = STEPS.find(s => s === v.step) ?? 'select'
  const options = arr(v.options)
    .filter(isObj)
    .map(o => ({ value: typeof o.value === 'string' ? o.value : '', label: str(o.label) || str(o.value) }))
    .filter(o => o.value !== '' && o.label !== '')
  return {
    name,
    label: str(v.label) || name,
    kind,
    step,
    isRequired: v.required === true,
    isMultiple: v.multiple === true,
    default: typeof v.default === 'string' ? v.default : '',
    options,
    hint: str(v.hint),
  }
}

/** Liest `leno workflows --json`. Abläufe ohne gültigen Namen entfallen. */
export function parseWorkflows(text: string): { list?: Workflow[]; findings?: string[]; problem?: string } {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'kein gültiges JSON' }
  }
  if (!isObj(raw) || raw.format !== WORKFLOWS_FORMAT) return { problem: (isObj(raw) && newer(raw.format, 'leno.workflows/')) || 'unbekanntes Format' }
  const list: Workflow[] = []
  for (const w of arr(raw.workflows)) {
    if (!isObj(w)) continue
    const name = str(w.name)
    if (!/^[a-z][a-z0-9-]*$/.test(name)) continue
    list.push({
      name,
      title: str(w.title) || name,
      description: str(w.description),
      isOwn: w.origin === 'repo',
      path: safePath(w.path),
      isImplementing: w.implements === true,
      fields: arr(w.fields).map(parseField).filter((f): f is WorkflowField => !!f),
      skills: arr(w.skills).map(str).filter(s => NAME.test(s)),
      objects: arr(w.objects).map(safePath).filter(Boolean),
    })
  }
  const findings = arr(raw.findings)
    .filter(isObj)
    .map(f => {
      const where = safePath(f.path)
      const line = typeof f.line === 'number' && Number.isInteger(f.line) && f.line > 0 ? `:${f.line}` : ''
      return `${where ? `${where}${line}: ` : ''}${str(f.message)}`
    })
    .filter(Boolean)
  return { list, findings }
}

/** Liest `leno skills --json`; doppelte Namen erscheinen einmal. */
export function parseSkills(text: string): { list?: SkillInfo[]; problem?: string } {
  let raw: unknown
  try {
    raw = JSON.parse(text)
  } catch {
    return { problem: 'kein gültiges JSON' }
  }
  if (!isObj(raw) || raw.format !== SKILLS_FORMAT) return { problem: (isObj(raw) && newer(raw.format, 'leno.skills/')) || 'unbekanntes Format' }
  const seen = new Set<string>()
  const list: SkillInfo[] = []
  for (const s of arr(raw.skills)) {
    if (!isObj(s)) continue
    const name = str(s.name)
    if (!NAME.test(name) || seen.has(name)) continue
    seen.add(name)
    list.push({ name, description: str(s.description), from: str(s.plugin) || (s.origin === 'repo' ? 'dieses Repo' : '') })
  }
  return { list }
}

/** Wie die Aufrufe von `leno workflows --json` und `leno skills --json` ausgingen. */
export function judgeWorkflows(wf: FilesRun, sk: FilesRun): WorkflowsState {
  const problem = (why: string) => ({ problem: `leno hat keine lesbare Liste der Abläufe geliefert (${why}).`, findings: [] })
  if (wf.kind === 'absent') return { problem: LENO_ABSENT, findings: [] }
  if (wf.kind === 'timeout') return problem('keine Antwort in der erwarteten Zeit')
  if (wf.exitCode === 2) return { problem: WORKFLOWS_OLD, findings: [] }
  if (wf.exitCode !== 0) return problem(`beendet mit Fehler ${wf.exitCode}`)
  if (wf.isTruncated) return problem('Ausgabe zu groß')
  const parsed = parseWorkflows(wf.stdout)
  if (!parsed.list) return problem(parsed.problem ?? 'unbekanntes Format')
  // Ohne Liste der Skills geht es weiter; der Kontext kann dann nur Vorausgewähltes zeigen.
  const skills = sk.kind === 'done' && sk.exitCode === 0 && !sk.isTruncated ? parseSkills(sk.stdout).list : undefined
  return { list: parsed.list, findings: parsed.findings ?? [], ...(skills ? { skills } : {}) }
}

// ── Schritte ──────────────────────────────────────────────────────────────────

export type StepKey = 'workflow' | 'select' | 'kind' | 'execution' | 'context' | 'finish' | 'preview'

export const STEP_LABEL: Record<StepKey, string> = {
  workflow: 'Ablauf',
  select: 'Auswahl',
  kind: 'Art',
  execution: 'Ausführung',
  context: 'Kontext',
  finish: 'Abschluss',
  preview: 'Vorschau',
}

/** Schritte eines Ablaufs in fester Reihenfolge; ein Schritt ohne Feld entfällt (AC-05). */
export function stepsOf(w: Workflow | undefined): StepKey[] {
  if (!w) return ['workflow']
  const has = (s: WorkflowField['step']) => w.fields.some(f => f.step === s)
  return [
    'workflow',
    ...(has('select') ? (['select'] as const) : []),
    ...(has('kind') ? (['kind'] as const) : []),
    ...(has('execution') ? (['execution'] as const) : []),
    'context',
    ...(has('finish') ? (['finish'] as const) : []),
    'preview',
  ]
}

/** Hat der aktuelle Schritt ein Textfeld? Dann gehören ← und → dem Feld, nicht dem Reiterwechsel. */
export function stepHasInput(w: Workflow | undefined, b: Builder): boolean {
  const steps = stepsOf(w)
  const step = steps[Math.min(Math.max(b.step, 0), steps.length - 1)]
  if (!w || !step) return false
  if (step === 'context') return true
  return w.fields.some(f => f.step === step && (f.kind === 'line' || f.kind === 'text' || f.kind === 'branch'))
}

/** Leerer Baukasten: noch kein Ablauf gewählt. */
export const EMPTY_BUILDER: Builder = { name: '', step: 0, values: {}, skills: null, objects: null }

/** Ablauf wählen: Felder mit Vorauswahl, Kontext wie im Ablauf vorgesehen. */
export function chooseWorkflow(w: Workflow): Builder {
  const values: Record<string, string> = {}
  for (const f of w.fields) if (f.default) values[f.name] = f.default
  return { name: w.name, step: 0, values, skills: null, objects: null }
}

/** Skills im Kontext: vorausgewählte (an), danach ergänzte. */
export const skillPicks = (w: Workflow, b: Builder): Pick[] => b.skills ?? w.skills.map(name => ({ name, isOn: true }))
export const objectPicks = (w: Workflow, b: Builder): Pick[] => b.objects ?? w.objects.map(name => ({ name, isOn: true }))

/** Schaltet einen Eintrag an oder aus. */
export const togglePick = (list: Pick[], name: string): Pick[] => list.map(p => (p.name === name ? { ...p, isOn: !p.isOn } : p))

/** Ergänzt einen Eintrag (an); ist er schon da, wird er angeschaltet. */
export function addPick(list: Pick[], name: string): Pick[] {
  const n = name.trim()
  if (!n) return list
  return list.some(p => p.name === n) ? list.map(p => (p.name === n ? { ...p, isOn: true } : p)) : [...list, { name: n, isOn: true }]
}

/** Werte eines Felds mit mehreren Möglichkeiten (durch Komma getrennt). */
export const multiValues = (v: string | undefined): string[] => (v ?? '').split(',').map(s => s.trim()).filter(Boolean)

/** Schaltet einen Wert eines Felds mit mehreren Möglichkeiten an oder aus; Reihenfolge der Möglichkeiten. */
export function toggleMulti(f: WorkflowField, v: string | undefined, value: string): string {
  const now = new Set(multiValues(v))
  if (now.has(value)) now.delete(value)
  else now.add(value)
  return f.options.map(o => o.value).filter(x => now.has(x)).join(',')
}

/** Kennungen der gewählten Intents (Felder der Art `intent`). */
export function chosenIntents(w: Workflow, b: Builder): string[] {
  return w.fields.filter(f => f.kind === 'intent').flatMap(f => multiValues(b.values[f.name]))
}

/**
 * Möglichkeiten eines Felds: Tasks nur aus den gewählten Intents, damit der Prompt sich nicht
 * widerspricht; ohne gewählten Intent alle offenen Tasks.
 */
export function optionsOf(w: Workflow, b: Builder, f: WorkflowField): WorkflowField['options'] {
  const intents = chosenIntents(w, b)
  if (f.kind !== 'task' || intents.length === 0) return f.options
  return f.options.filter(o => intents.some(i => o.value.startsWith(`${i}/`)))
}

/** Setzt einen Wert; ein gewählter Task, der zu keinem gewählten Intent mehr gehört, fällt weg. */
export function withValue(w: Workflow, b: Builder, field: string, value: string): Builder {
  const next: Builder = { ...b, values: { ...b.values, [field]: value } }
  for (const f of w.fields) {
    if (f.kind !== 'task' || !next.values[f.name]) continue
    const allowed = new Set(optionsOf(w, next, f).map(o => o.value))
    next.values[f.name] = multiValues(next.values[f.name]).filter(v => allowed.has(v)).join(',')
  }
  return next
}

/** Aufruf von `leno workflow render` für den Baukasten; gleiche Wahl, gleicher Aufruf. */
export function renderArgs(w: Workflow, b: Builder): string[] {
  const args = ['workflow', 'render', w.name]
  for (const f of w.fields) {
    const v = (b.values[f.name] ?? '').trim()
    // Ein Feld mit Vorgabe, das leer ist, geht ausdrücklich leer an leno; sonst nähme leno die Vorgabe.
    if (v) args.push('--set', `${f.name}=${b.values[f.name]}`)
    else if (f.default) args.push('--set', `${f.name}=`)
  }
  const on = (l: Pick[]) => l.filter(p => p.isOn).map(p => p.name).join(',')
  args.push('--skills', on(skillPicks(w, b)), '--objects', on(objectPicks(w, b)), '--json')
  return args
}

/** Antwort von `leno workflow render --json`: Prompt und Hinweise, sonst die Meldung von leno. */
export function judgeRender(r: FilesRun): Preview {
  if (r.kind === 'absent') return { notes: [], problem: LENO_ABSENT }
  if (r.kind === 'timeout') return { notes: [], problem: 'leno hat den Prompt nicht rechtzeitig geliefert.' }
  if (r.exitCode === 2) return { notes: [], problem: lenoOldFor('leno workflow render') }
  if (r.exitCode !== 0) {
    const msg = str(r.stderr).replace(/^leno workflow render: /, '')
    return { notes: [], problem: msg || `leno ist mit Fehler ${r.exitCode} beendet.` }
  }
  let raw: unknown
  try {
    raw = JSON.parse(r.stdout)
  } catch {
    return { notes: [], problem: 'leno hat keinen lesbaren Prompt geliefert (kein gültiges JSON).' }
  }
  if (!isObj(raw) || raw.format !== RENDER_FORMAT || typeof raw.prompt !== 'string') {
    return { notes: [], problem: `leno hat keinen lesbaren Prompt geliefert (${(isObj(raw) && newer(raw.format, 'leno.workflow-render/')) || 'unbekanntes Format'}).` }
  }
  return { prompt: multiline(raw.prompt), notes: arr(raw.notes).map(str).filter(Boolean) }
}

/** Was „ins Eingabefeld“ einfügt: der Prompt ohne Leerzeilen am Ende. */
export const promptText = (p: Preview): string => (p.prompt ?? '').replace(/\s+$/, '')

/**
 * Hinweis, wenn ein Auswahlfeld keine Möglichkeiten hat (statt leerer Liste). Leer kann die Liste
 * auch erst durch die Wahl werden: Tasks nur aus den gewählten Intents.
 */
export function noOptions(w: Workflow, b: Builder, f: WorkflowField): string | undefined {
  if (optionsOf(w, b, f).length > 0) return undefined
  if (f.options.length === 0) return f.hint || 'Hier gibt es nichts zur Auswahl.'
  return chosenIntents(w, b).length === 1
    ? 'Der gewählte Intent hat keine offenen Tasks; hier gibt es nichts zu wählen.'
    : 'Die gewählten Intents haben keine offenen Tasks; hier gibt es nichts zu wählen.'
}

/** Wert „keine Angabe“ in einer Auswahl, die nicht Pflicht ist. */
export const NONE = '(keine)'
