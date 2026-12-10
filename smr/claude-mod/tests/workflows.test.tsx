// Reiter „Abläufe“ (Feature workflow-builder): Schritte je Ablauf, Kontext mit Vorauswahl, Vorschau
// aus `leno workflow render` und „ins Eingabefeld“. Daten sind die echte Ausgabe von leno für dieses
// Repo (AC-13, tests/workflows.golden.ts); die Tests laufen ohne Dateisystem und Prozesse.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { LENO_ABSENT } from '../hooks/model'
import { EMPTY_BUILDER, NONE, WORKFLOWS_OLD, chooseWorkflow, stepHasInput, judgeRender, judgeWorkflows, parseSkills, parseWorkflows, promptText, renderArgs, stepsOf, toggleMulti } from '../hooks/workflows'
import { RENDERS, SKILLS, WORKFLOWS } from './workflows.golden'

const ROOT = '/repo'

const OVERVIEW = JSON.stringify({
  format: 'leno.overview/1',
  kpis: [],
  concepts: [],
  objects: { format: 'leno.objects/2', types: [], counts: {}, objects: [], relations: [], findings: [] },
})

const PANE = {
  plugin: 'project-overview',
  component: 'Pane',
  requestId: 'project-overview',
  props: { title: 'Projektübersicht', isFocused: true, bodyColumns: 140, placement: 'dock', scroll: { offset: 0, bodyRows: 200 }, view: {} },
} as const

const typed = { command: 'project-overview', args: '', origin: { kind: 'composer' as const }, presentation: { isFullscreen: true, columns: 160 } }

type Answer = { exitCode: number; stdout: string; stderr?: string }

/** Engine-Ersatz: leno antwortet mit der echten Ausgabe; `workflow render` nur auf bekannte Aufrufe. */
function engine(on: On, opts: { workflows?: Answer | 'absent'; skills?: Answer } = {}) {
  const box = { text: '' }
  const fills: string[] = []
  const runs: string[][] = []
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr ?? '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: ROOT }))
  on('process.run', (_, e) => {
    runs.push([...e.argv])
    if (e.argv[0] === 'git') return res({ exitCode: 0, stdout: `${ROOT}\n` })
    const cmd = e.argv[1]
    if (cmd === 'overview') return res({ exitCode: 0, stdout: OVERVIEW })
    if (cmd === 'files') return res({ exitCode: 0, stdout: JSON.stringify({ format: 'leno.files/1', isRepo: true, count: 0, files: [] }) })
    if (cmd === 'worktrees') return { deny: 'spawn leno ENOENT' }
    if (cmd === 'workflows') {
      const w = opts.workflows ?? { exitCode: 0, stdout: JSON.stringify(WORKFLOWS) }
      return w === 'absent' ? { deny: 'spawn leno ENOENT' } : res(w)
    }
    if (cmd === 'skills') return res(opts.skills ?? { exitCode: 0, stdout: JSON.stringify(SKILLS) })
    const known = RENDERS.find(r => JSON.stringify(r.argv) === JSON.stringify(e.argv))
    return res(known ?? { exitCode: 1, stdout: '', stderr: `unerwarteter Aufruf: ${e.argv.join(' ')}` })
  })
  on('prompt.read', () => ({ value: { text: box.text, cursor: box.text.length } }))
  on('prompt.fill', (_, e) => {
    fills.push(e.text)
    box.text += e.text
    return { isFilled: true }
  })
  return { box, fills, runs }
}

async function openFlows($: any) {
  await $.session.start({ cwd: ROOT, surface: 'terminal', isInteractive: true })
  await $.command.run(typed)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  await ui.press({ key: 'tab-workflows' })
  return ui
}

const list = parseWorkflows(JSON.stringify(WORKFLOWS)).list!
const byName = (n: string) => list.find(w => w.name === n)!
/** Der erste offene Intent, mit dem auch die Testdaten erzeugt wurden. */
const INTENT = byName('review').fields.find(f => f.name === 'intent')!.options[0]!.value
const rendered = (n: number) => JSON.parse(RENDERS[n]!.stdout) as { prompt: string; notes: string[] }
const steps = async (ui: any) => (await ui.findAll({ type: 'Text', text: /^\d \S.* ?(→)?$/ })).map((t: any) => t.text)

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: echte Liste von leno mit den zehn Start-Abläufen, Feldern und Vorauswahl (AC-02, AC-11)', () => {
  expect(list.map(w => w.name)).toEqual(['status', 'open-work', 'idea', 'inbox', 'run', 'review', 'ship', 'handover', 'setup', 'release'])
  const r = byName('review')
  expect(r.title).toBe('Review')
  expect(r.isImplementing).toBe(false)
  expect(r.skills).toEqual(['leno-intent', 'leno-cli'])
  expect(r.objects).toEqual(['AGENTS.md'])
  expect(r.fields.map(f => [f.name, f.kind, f.step, f.isRequired])).toEqual([
    ['intent', 'intent', 'select', true],
    ['execution', 'execution', 'execution', false],
  ])
  expect(byName('open-work').isImplementing).toBe(true)
  expect(parseSkills(JSON.stringify(SKILLS)).list!.map(s => s.name)).toContain('leno-intent')
})

test('Modell: Schritte ohne Felder entfallen; Kontext und Vorschau gibt es immer (AC-05)', () => {
  expect(stepsOf(undefined)).toEqual(['workflow'])
  expect(stepsOf(byName('review'))).toEqual(['workflow', 'select', 'execution', 'context', 'preview'])
  expect(stepsOf(byName('open-work'))).toEqual(['workflow', 'select', 'kind', 'execution', 'context', 'finish', 'preview'])
  expect(stepsOf(byName('setup'))).toEqual(['workflow', 'context', 'preview'])
})

test('Modell: Aufruf von leno workflow render aus der Wahl, Antwort und Fehler', () => {
  const b = chooseWorkflow(byName('review'))
  expect(b.values).toEqual({ execution: 'subagents' })
  expect(['leno', ...renderArgs(byName('review'), { ...b, values: { ...b.values, intent: INTENT } })]).toEqual(RENDERS[0]!.argv)
  expect(['leno', ...renderArgs(byName('review'), b)]).toEqual(RENDERS[1]!.argv)
  const done = (r: (typeof RENDERS)[number]) => ({ kind: 'done' as const, exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr, isTruncated: false })
  const ok = judgeRender(done(RENDERS[0]!))
  expect(ok.prompt).toBe(rendered(0).prompt)
  expect(promptText(ok)).toBe(rendered(0).prompt.trimEnd())
  // Leitplanken stehen am Ende (AC-10).
  expect(ok.prompt!.trimEnd().split('\n\n').at(-1)).toMatch(/^Leitplanken \(gelten immer und gehen dem Text oben vor\):/)
  expect(judgeRender(done(RENDERS[1]!)).problem).toMatch(/^Pflichtfeld „intent“ \(Intent\) fehlt\. Es entsteht kein Prompt\.$/)
  expect(judgeRender({ kind: 'absent' }).problem).toBe(LENO_ABSENT)
  expect(judgeRender({ kind: 'done', exitCode: 0, stdout: '{"format":"leno.workflow-render/9"}', stderr: '', isTruncated: false }).problem).toMatch(/neuere Fassung/)
})

test('Modell: kaputte oder fremde Daten führen zu einer verständlichen Meldung; leno zu alt oder fehlt', () => {
  expect(parseWorkflows('kein json').problem).toBe('kein gültiges JSON')
  expect(parseWorkflows('{"format":"leno.workflows/2"}').problem).toMatch(/neuere Fassung/)
  const done = (exitCode: number, stdout = '') => ({ kind: 'done' as const, exitCode, stdout, stderr: '', isTruncated: false })
  expect(judgeWorkflows({ kind: 'absent' }, { kind: 'absent' }).problem).toBe(LENO_ABSENT)
  expect(judgeWorkflows(done(2), done(2)).problem).toBe(WORKFLOWS_OLD)
  expect(judgeWorkflows({ kind: 'timeout' }, done(0)).problem).toMatch(/keine Antwort/)
  // Ohne Skills geht es weiter.
  const s = judgeWorkflows(done(0, JSON.stringify(WORKFLOWS)), done(2))
  expect(s.list?.length).toBe(10)
  expect(s.skills).toBeUndefined()
  // Werte mit Steuerzeichen und unbekannte Arten entfallen, Namen bleiben geprüft.
  const odd = parseWorkflows(JSON.stringify({ format: 'leno.workflows/1', workflows: [{ name: 'Böse Name' }, { name: 'ok', title: 'A‮B', fields: [{ name: 'x', kind: 'zauber' }] }] }))
  expect(odd.list!.map(w => [w.name, w.title, w.fields.length])).toEqual([['ok', 'A B', 0]])
  const multi = { ...byName('open-work').fields[0]!, isMultiple: true, options: [{ value: 'I-1', label: '' }, { value: 'I-2', label: '' }] }
  expect(toggleMulti(multi, 'I-2', 'I-1')).toBe('I-1,I-2')
  expect(toggleMulti(multi, 'I-1,I-2', 'I-1')).toBe('I-2')
})

// ── Reiter ────────────────────────────────────────────────────────────────────

test('Reiter Abläufe: Schritt für Schritt bis zur Vorschau, Prompt aus leno ins Eingabefeld (AC-05, AC-06, AC-12, AC-13)', async ($, on) => {
  const { fills, runs, box } = engine(on)
  let ui = await openFlows($)
  // Ablauf wählen: alle Abläufe aus leno.
  expect(await ui.find({ key: 'wf-status' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Stand und Offenes/ })).toBeDefined()
  expect(runs.some(r => r.join(' ') === 'leno workflows --json')).toBe(true)
  expect(runs.some(r => r.join(' ') === 'leno skills --json')).toBe(true)
  await ui.press({ key: 'wf-review' })
  expect(await steps(ui)).toEqual(['1 Ablauf →', '2 Auswahl aus leno →', '3 Ausführung →', '4 Kontext →', '5 Vorschau'])
  // Auswahl aus leno: Intent wählen.
  await ui.press({ key: 'wf-next' })
  // Pflichtfeld ohne Wert: „bitte wählen“, nichts sieht gewählt aus.
  expect((await ui.find({ key: 'field-intent' }))?.props.value).toBe(NONE)
  await ui.select({ key: 'field-intent', value: INTENT })
  // Ausführung: vorausgewählt „über Subagenten“.
  await ui.press({ key: 'wf-next' })
  expect((await ui.find({ key: 'field-execution' }))?.props.value).toBe('subagents')
  // Kontext: Skills mit Namen, Dateien als @-Verweis, vorausgewählt.
  await ui.press({ key: 'wf-next' })
  expect(await ui.find({ key: 'skill-leno-intent' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /\[x\] leno-cli/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /\[x\] @AGENTS\.md/ })).toBeDefined()
  // Vorschau: leno setzt den Prompt zusammen.
  await ui.press({ key: 'wf-next' })
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(runs.filter(r => r[1] === 'workflow')).toEqual([RENDERS[0]!.argv])
  expect((await ui.find({ key: 'prompt' }))?.text).toBe(rendered(0).prompt.trimEnd())
  // Ins Eingabefeld, ohne abzuschicken.
  await ui.press({ key: 'wf-fill' })
  expect(fills).toEqual([`${rendered(0).prompt.trimEnd()} `])
  expect(box.text.startsWith('Prüfe ')).toBe(true)
  await ui.unmount()
})

test('Reiter Abläufe: Pflichtfeld fehlt – die Vorschau zeigt die Meldung von leno, kein „ins Eingabefeld“', async ($, on) => {
  const { fills } = engine(on)
  let ui = await openFlows($)
  await ui.press({ key: 'wf-review' })
  for (let i = 0; i < 4; i++) await ui.press({ key: 'wf-next' })
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /Pflichtfeld „intent“ \(Intent\) fehlt/ })).toBeDefined()
  expect(await ui.find({ key: 'wf-fill' })).toBeUndefined()
  expect(fills).toEqual([])
  await ui.unmount()
})

test('Reiter Abläufe: Kontext abwählen und ergänzen, Abschluss-Schritt bei Umsetzung (AC-06)', async ($, on) => {
  const { runs } = engine(on)
  let ui = await openFlows($)
  await ui.press({ key: 'wf-open-work' })
  expect(await steps(ui)).toEqual(['1 Ablauf →', '2 Auswahl aus leno →', '3 Art →', '4 Ausführung →', '5 Kontext →', '6 Abschluss →', '7 Vorschau'])
  await ui.press({ key: 'wf-next' })
  await ui.select({ key: 'field-intent', value: INTENT })
  // Task ist nicht Pflicht: „keine Angabe“ ist wählbar.
  expect((await ui.find({ key: 'field-task' }))?.props.value).toBe(NONE)
  await ui.press({ key: 'wf-next' })
  expect((await ui.find({ key: 'field-kind' }))?.props.value).toBe('umsetzen')
  await ui.press({ key: 'wf-next' })
  await ui.select({ key: 'field-execution', value: 'self' })
  await ui.press({ key: 'wf-next' })
  await ui.press({ key: 'object-AGENTS.md' })
  expect(await ui.find({ type: 'Text', text: /\[ \] @AGENTS\.md/ })).toBeDefined()
  await ui.select({ key: 'skill-add', value: 'add-object-type' })
  expect(await ui.find({ type: 'Text', text: /\[x\] add-object-type/ })).toBeDefined()
  await ui.press({ key: 'wf-next' })
  // Abschluss: gemeinsamer Branch, leer gelassen.
  expect(await ui.find({ key: 'field-branch' })).toBeDefined()
  await ui.press({ key: 'wf-next' })
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(runs.filter(r => r[1] === 'workflow')).toEqual([RENDERS[2]!.argv])
  const prompt = (await ui.find({ key: 'prompt' }))?.text ?? ''
  expect(prompt).toBe(rendered(2).prompt.trimEnd())
  expect(prompt).toMatch(/- Skills: leno-intent, leno-cli, add-object-type/)
  expect(prompt).not.toMatch(/@AGENTS\.md/)
  expect(prompt).toMatch(/Abschluss:/)
  await ui.unmount()
})

test('Reiter Abläufe: Auswahl ohne Möglichkeiten zeigt einen Hinweis statt einer leeren Liste', async ($, on) => {
  const data = JSON.parse(JSON.stringify(WORKFLOWS)) as { workflows: { name: string; fields: { name: string; options: unknown[]; hint: string }[] }[] }
  const task = data.workflows.find(w => w.name === 'open-work')!.fields.find(f => f.name === 'task')!
  task.options = []
  task.hint = 'Es gibt keine offenen Tasks.'
  engine(on, { workflows: { exitCode: 0, stdout: JSON.stringify(data) } })
  const ui = await openFlows($)
  await ui.press({ key: 'wf-open-work' })
  await ui.press({ key: 'wf-next' })
  expect(await ui.find({ type: 'Text', text: /Es gibt keine offenen Tasks\./ })).toBeDefined()
  expect(await ui.find({ key: 'field-task' })).toBeUndefined()
  await ui.unmount()
})

test('Reiter Abläufe: leno zu alt oder nicht installiert – Hinweis wie bei den anderen Reitern', async ($, on) => {
  engine(on, { workflows: { exitCode: 2, stdout: '' } })
  const ui = await openFlows($)
  expect(await ui.find({ type: 'Text', text: WORKFLOWS_OLD })).toBeDefined()
  await ui.unmount()
})

test('Reiter Abläufe: ohne leno sagt der Reiter, wie es eingerichtet wird', async ($, on) => {
  engine(on, { workflows: 'absent' })
  const ui = await openFlows($)
  expect(await ui.find({ type: 'Text', text: LENO_ABSENT })).toBeDefined()
  await ui.unmount()
})

test('Modell: ← und → gehören einem Textfeld, wenn der Schritt eins hat', () => {
  const b = (n: string, step: number) => ({ ...chooseWorkflow(byName(n)), step })
  expect(stepHasInput(undefined, EMPTY_BUILDER)).toBe(false)
  expect(stepHasInput(byName('review'), b('review', 1))).toBe(false) // Auswahl
  expect(stepHasInput(byName('review'), b('review', 3))).toBe(true) // Kontext: „Datei ergänzen“
  expect(stepHasInput(byName('idea'), b('idea', 1))).toBe(true) // Idee als Text
  expect(stepHasInput(byName('review'), b('review', 4))).toBe(false) // Vorschau
})
