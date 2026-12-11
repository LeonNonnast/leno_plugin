// Reiter „Abläufe“ (Feature workflow-builder): Schritte je Ablauf, Kontext mit Vorauswahl, Vorschau
// aus `leno workflow render` und „ins Eingabefeld“. Daten sind die echte Ausgabe von leno für dieses
// Repo (AC-13, tests/workflows.golden.ts); die Tests laufen ohne Dateisystem und Prozesse.

import { expect, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { LENO_ABSENT } from '../hooks/model'
import { EMPTY_BUILDER, NONE, WORKFLOWS_OLD, chooseWorkflow, optionsOf, stepHasInput, judgeRender, judgeWorkflows, parseSkills, parseWorkflows, promptText, renderArgs, stepsOf, toggleMulti, withValue } from '../hooks/workflows'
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
function engine(on: On, opts: { workflows?: Answer | 'absent'; skills?: Answer; renderGate?: (n: number) => Promise<void> } = {}) {
  let renders = 0
  const box = { text: '' }
  const fills: string[] = []
  const runs: string[][] = []
  const res = (r: Answer) => ({ value: { exitCode: r.exitCode, stdout: r.stdout, stderr: r.stderr ?? '', isStdoutTruncated: false, isStderrTruncated: false } })
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('ui.open', () => ({ value: { isPlaced: true } as never }))
  on('ui.status', () => ({ value: undefined }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.cwd', () => ({ value: ROOT }))
  on('process.run', async (_, e) => {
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
    if (opts.renderGate) await opts.renderGate(renders++)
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
/** Der erste und zweite offene Intent, mit denen auch die Testdaten erzeugt wurden. */
const INTENT = byName('review').fields.find(f => f.name === 'intent')!.options[0]!.value
const SECOND = byName('open-work').fields.find(f => f.name === 'intent')!.options[1]!.value
const rendered = (n: number) => JSON.parse(RENDERS[n]!.stdout) as { prompt: string; notes: string[] }
const steps = async (ui: any) => (await ui.findAll({ type: 'Text', text: /^\d \S.* ?(→)?$/ })).map((t: any) => t.text)

// ── Modell ────────────────────────────────────────────────────────────────────

test('Modell: echte Liste von leno mit den zehn Start-Abläufen und den fünf Phasen, Feldern und Vorauswahl (AC-02, AC-11)', () => {
  expect(list.map(w => w.name)).toEqual(['status', 'open-work', 'idea', 'inbox', 'run', 'review', 'ship', 'handover', 'setup', 'release', 'discover', 'define', 'ideate', 'prototype', 'test'])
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
  // Mehrere Intents mit gemeinsamem Branch sind wählbar (AC-08).
  expect(byName('open-work').fields.find(f => f.name === 'intent')!.isMultiple).toBe(true)
  expect(byName('ship').fields.find(f => f.name === 'intent')!.isMultiple).toBe(true)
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
  // Feld mit Vorgabe, aber leer: ausdrücklich leer an leno, sonst nähme leno die Vorgabe.
  const ow = byName('open-work')
  const cleared = renderArgs(ow, { ...chooseWorkflow(ow), values: { intent: INTENT, kind: '', execution: '' } })
  expect(cleared.slice(0, 9)).toEqual(['workflow', 'render', 'open-work', '--set', `intent=${INTENT}`, '--set', 'kind=', '--set', 'execution='])
  // Ein Feld ohne Vorgabe fehlt, wenn es leer ist.
  expect(cleared).not.toContain('task=')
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
  expect(s.list?.length).toBe(15)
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
  expect(await steps(ui)).toEqual(['1 Ablauf →', '2 Auswahl →', '3 Ausführung →', '4 Kontext →', '5 Vorschau'])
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
  expect(await steps(ui)).toEqual(['1 Ablauf →', '2 Auswahl →', '3 Art →', '4 Ausführung →', '5 Kontext →', '6 Abschluss →', '7 Vorschau'])
  await ui.press({ key: 'wf-next' })
  await ui.press({ key: `multi-intent-${INTENT}` })
  // Task ist nicht Pflicht: „keine Angabe“ ist wählbar. Hat der Intent gerade keine offenen
  // Tasks (z. B. zur Prüfung), steht statt der Auswahl ein Hinweis; so hängt der Test nicht am Stand.
  const openTasks = byName('open-work').fields.find(f => f.name === 'task')!.options.some(o => o.value.startsWith(`${INTENT}/`))
  if (openTasks) expect((await ui.find({ key: 'field-task' }))?.props.value).toBe(NONE)
  else expect(await ui.find({ key: 'field-task' })).toBeUndefined()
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

test('Reiter Abläufe: gewählter Intent ohne offene Tasks zeigt einen Hinweis statt nur „keine Angabe“', async ($, on) => {
  // Echte Daten: ein offener Intent, zu dem es keine offenen Tasks gibt (z. B. einer zur Prüfung).
  // Gibt es gerade keinen, kommt einer dazu; so hängt der Test nicht am Stand der Arbeit.
  const data = structuredClone(WORKFLOWS)
  const raw = data.workflows.find(w => w.name === 'open-work')!
  const rawTasks = raw.fields.find(f => f.name === 'task')!.options.map(o => o.value)
  const rawIntents = raw.fields.find(f => f.name === 'intent')!.options
  if (rawIntents.every(o => rawTasks.some(t => t.startsWith(`${o.value}/`)))) rawIntents.push({ value: 'I-9999', label: 'I-9999 Zur Prüfung · in Prüfung' })
  const ow = parseWorkflows(JSON.stringify(data)).list!.find(w => w.name === 'open-work')!
  const tasks = ow.fields.find(f => f.name === 'task')!.options.map(o => o.value)
  const bare = ow.fields.find(f => f.name === 'intent')!.options.map(o => o.value).find(i => !tasks.some(t => t.startsWith(`${i}/`)))
  expect(bare).toBeDefined()
  engine(on, { workflows: { exitCode: 0, stdout: JSON.stringify(data) } })
  const ui = await openFlows($)
  await ui.press({ key: 'wf-open-work' })
  await ui.press({ key: 'wf-next' })
  expect(await ui.find({ key: 'field-task' })).toBeDefined()
  await ui.press({ key: `multi-intent-${bare}` })
  expect(await ui.find({ type: 'Text', text: /Der gewählte Intent hat keine offenen Tasks; hier gibt es nichts zu wählen\./ })).toBeDefined()
  expect(await ui.find({ key: 'field-task' })).toBeUndefined()
  // Ein zweiter Intent mit offenen Tasks bringt die Auswahl zurück.
  const withTasks = ow.fields.find(f => f.name === 'intent')!.options.map(o => o.value).find(i => tasks.some(t => t.startsWith(`${i}/`)))!
  await ui.press({ key: `multi-intent-${withTasks}` })
  expect(await ui.find({ key: 'field-task' })).toBeDefined()
  await ui.unmount()
})

test('Reiter Abläufe: Art „planen“ – Vorschau ohne Abschluss und ohne „Fertig“-Leitplanke', async ($, on) => {
  const { runs } = engine(on)
  let ui = await openFlows($)
  await ui.press({ key: 'wf-open-work' })
  await ui.press({ key: 'wf-next' })
  await ui.press({ key: `multi-intent-${INTENT}` })
  await ui.press({ key: 'wf-next' })
  await ui.select({ key: 'field-kind', value: 'planen' })
  for (let i = 0; i < 4; i++) await ui.press({ key: 'wf-next' })
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(runs.filter(r => r[1] === 'workflow')).toEqual([RENDERS[5]!.argv])
  const prompt = (await ui.find({ key: 'prompt' }))?.text ?? ''
  expect(prompt).toBe(rendered(5).prompt.trimEnd())
  expect(prompt).toMatch(/Art: planen\./)
  expect(prompt).toMatch(/- planen: das Vorgehen beschreiben/)
  expect(prompt).not.toMatch(/Abschluss:/)
  expect(prompt).not.toMatch(/„Fertig“ heißt/)
  expect(prompt).not.toMatch(/Umsetzung, Test, Review und Doku laufen getrennt/)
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

test('Modell: Tasks nur aus den gewählten Intents; ein unpassender Task fällt beim Wechsel weg', () => {
  const ow = byName('open-work')
  const task = ow.fields.find(f => f.name === 'task')!
  const all = task.options.map(o => o.value)
  expect(all.some(v => !v.startsWith(`${INTENT}/`))).toBe(true)
  const b = withValue(ow, chooseWorkflow(ow), 'intent', INTENT)
  expect(optionsOf(ow, b, task).map(o => o.value)).toEqual(all.filter(v => v.startsWith(`${INTENT}/`)))
  // Ohne gewählten Intent: alle offenen Tasks.
  expect(optionsOf(ow, chooseWorkflow(ow), task).map(o => o.value)).toEqual(all)
  const other = all.find(v => !v.startsWith(`${INTENT}/`))!
  const withTask = withValue(ow, chooseWorkflow(ow), 'task', other)
  expect(withValue(ow, withTask, 'intent', INTENT).values.task).toBe('')
  expect(withValue(ow, withTask, 'intent', `${INTENT},${other.split('/')[0]}`).values.task).toBe(other)
})

test('Reiter Abläufe: Feld mit Vorgabe bietet kein „keine Angabe“ an (sonst nähme leno die Vorgabe)', async ($, on) => {
  engine(on)
  const ui = await openFlows($)
  await ui.press({ key: 'wf-open-work' })
  await ui.press({ key: 'wf-next' })
  // Task hat keine Vorgabe: „keine Angabe“ bleibt.
  expect((await ui.find({ key: 'field-task' }))?.props.options.some((o: any) => o.label === '– keine Angabe –')).toBe(true)
  await ui.press({ key: 'wf-next' })
  const kind = await ui.find({ key: 'field-kind' })
  expect(kind?.props.value).toBe('umsetzen')
  expect(kind?.props.options.map((o: any) => o.value)).toEqual(['planen', 'umsetzen', 'prüfen'])
  await ui.unmount()
})

test('Reiter Abläufe: mehrere Intents mit gemeinsamem Branch; Tasks nur aus den gewählten Intents (AC-08)', async ($, on) => {
  const { runs } = engine(on)
  let ui = await openFlows($)
  await ui.press({ key: 'wf-open-work' })
  await ui.press({ key: 'wf-next' })
  await ui.press({ key: `multi-intent-${INTENT}` })
  await ui.press({ key: `multi-intent-${SECOND}` })
  expect(await ui.find({ type: 'Text', text: new RegExp(`\\[x\\] ${INTENT} `) })).toBeDefined()
  const tasks = ((await ui.find({ key: 'field-task' }))?.props.options ?? []).map((o: any) => o.value).filter((v: string) => v !== NONE)
  expect(tasks.length).toBeGreaterThan(0)
  expect(tasks.every((v: string) => v.startsWith(`${INTENT}/`) || v.startsWith(`${SECOND}/`))).toBe(true)
  for (let i = 0; i < 4; i++) await ui.press({ key: 'wf-next' })
  await ui.input({ key: 'field-branch', text: 'feature/sammel', kind: 'change' })
  await ui.press({ key: 'wf-next' })
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(runs.filter(r => r[1] === 'workflow')).toEqual([RENDERS[4]!.argv])
  const prompt = (await ui.find({ key: 'prompt' }))?.text ?? ''
  expect(prompt).toBe(rendered(4).prompt.trimEnd())
  expect(prompt).toMatch(/Ein gemeinsamer Branch `feature\/sammel` für alle gewählten Intents\./)
  await ui.unmount()
})

test('Reiter Abläufe: ein älterer Lauf von leno überschreibt die neuere Vorschau nicht', async ($, on) => {
  const gates: (() => void)[] = []
  const settle = () => new Promise(r => setTimeout(r, 30))
  const { runs } = engine(on, { renderGate: n => new Promise<void>(r => (gates[n] = r)) })
  let ui = await openFlows($)
  await ui.press({ key: 'wf-review' })
  await ui.press({ key: 'wf-next' })
  await ui.select({ key: 'field-intent', value: INTENT })
  for (let i = 0; i < 3; i++) await ui.press({ key: 'wf-next' })
  await settle()
  // Erster Lauf läuft noch; zurück zur Ausführung, „selbst“ wählen, wieder zur Vorschau.
  await ui.press({ key: 'wf-back' })
  await ui.press({ key: 'wf-back' })
  await ui.select({ key: 'field-execution', value: 'self' })
  await ui.press({ key: 'wf-next' })
  await ui.press({ key: 'wf-next' })
  await settle()
  expect(runs.filter(r => r[1] === 'workflow').map(r => r.join(' '))).toEqual([RENDERS[0]!.argv.join(' '), RENDERS[3]!.argv.join(' ')])
  // Der alte Lauf endet zuerst: Die Vorschau wartet weiter auf den neuen.
  gates[0]!()
  await settle()
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ key: 'prompt' })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /Setze den Prompt zusammen/ })).toBeDefined()
  gates[1]!()
  await settle()
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect((await ui.find({ key: 'prompt' }))?.text).toBe(rendered(3).prompt.trimEnd())
  expect(rendered(3).prompt).toMatch(/Ausführung: selbst/)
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

// ── Ablauf „Eingang abarbeiten“ (Feature inbox, AC-08, AC-09) ────────────────

test('Modell: Ablauf „Eingang abarbeiten“ wählt neue Einträge aus leno, setzt etwas um', () => {
  const w = byName('inbox')
  expect(w.title).toBe('Eingang abarbeiten')
  expect(w.isImplementing).toBe(true)
  const notes = w.fields.find(f => f.name === 'notes')!
  expect([notes.kind, notes.step, notes.isMultiple]).toEqual(['note', 'select', true])
  expect(notes.options.length).toBeGreaterThan(0)
  expect(notes.options.every(o => /^N-\d{4}$/.test(o.value))).toBe(true)
  expect(stepsOf(w)).toEqual(['workflow', 'select', 'context', 'preview'])
})

test('Reiter Abläufe: „Eingang abarbeiten“ – Eintrag wählen, Prompt mit Status im selben Commit und Push nur mit Zustimmung', async ($, on) => {
  const { runs, fills } = engine(on)
  const note = byName('inbox').fields.find(f => f.name === 'notes')!.options[0]!.value
  const n = RENDERS.findIndex(r => r.argv.includes('inbox'))
  expect(n).toBeGreaterThanOrEqual(0)
  let ui = await openFlows($)
  await ui.press({ key: 'wf-inbox' })
  await ui.press({ key: 'wf-next' })
  await ui.press({ key: `multi-notes-${note}` })
  await ui.press({ key: 'wf-next' })
  expect(await ui.find({ type: 'Text', text: /\[x\] leno-guide/ })).toBeDefined()
  await ui.press({ key: 'wf-next' })
  await ui.unmount()
  ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(runs.filter(r => r[1] === 'workflow')).toEqual([RENDERS[n]!.argv])
  const prompt = rendered(n).prompt
  for (const part of ['`status: übernommen`', '`status: erledigt`', 'im selben Commit wie die Korrektur', '`status: verworfen`', 'Gepusht wird nur, wenn es einen Remote gibt und ich ausdrücklich zustimme']) {
    expect(prompt).toContain(part)
  }
  expect(prompt).toContain(`${note} „`)
  await ui.press({ key: 'wf-fill' })
  expect(fills).toEqual([`${prompt.trimEnd()} `])
  await ui.unmount()
})
