// Reiter „Abläufe“ (Feature workflow-builder): baut einen Auftrag an den Agenten per Klick zusammen.
// Schritt für Schritt: Ablauf → Auswahl aus leno → Art → Ausführung → Kontext → Abschluss →
// Vorschau; ein Schritt ohne Feld entfällt. Den Prompt setzt `leno workflow render` zusammen, die
// Vorschau zeigt ihn ganz. „ins Eingabefeld“ legt ihn nur ins Eingabefeld; abgeschickt wird erst
// mit Enter.

import type { RenderElement } from 'claude-code'

import type { Workflow, WorkflowField } from '../../types'
import { NONE, STEP_LABEL, multiValues, noOptions, objectPicks, optionsOf, promptText, skillPicks, stepsOf } from '../workflows'
import type { StepKey } from '../workflows'
import type { FlowsApi, Tab, TabContext } from './tab'

/** Ein Feld mit dem passenden Eingabeelement. */
function field(c: TabContext, f: FlowsApi, w: Workflow, fd: WorkflowField): RenderElement {
  const { Box, Button, Input, Select, Text } = c.ui
  const v = f.builder.values[fd.name] ?? ''
  const label = `${fd.label}${fd.isRequired ? ' (Pflicht)' : ''}`
  const isChoice = fd.kind === 'choice' || fd.kind === 'execution' || fd.kind === 'feature' || fd.kind === 'intent' || fd.kind === 'task' || fd.kind === 'note'
  const opts = optionsOf(w, f.builder, fd)
  const empty = isChoice ? noOptions(w, f.builder, fd) : undefined
  if (empty) {
    return (
      <Box key={`fieldbox-${fd.name}`} flexDirection="column">
        <Text bold>{label}</Text>
        <Text color="warning" wrap="wrap">{`  ${empty}`}</Text>
      </Box>
    )
  }
  if (isChoice && fd.isMultiple) {
    const on = new Set(multiValues(v))
    return (
      <Box key={`fieldbox-${fd.name}`} flexDirection="column">
        <Text bold>{label}</Text>
        {opts.map(o => (
          <Button key={`multi-${fd.name}-${o.value}`} plain onPress={() => f.toggleValue(fd.name, o.value)}>
            <Text wrap="truncate-end">{`  ${on.has(o.value) ? '[x]' : '[ ]'} ${o.label}`}</Text>
          </Button>
        ))}
      </Box>
    )
  }
  if (isChoice) {
    // Ohne Wert steht „bitte wählen“ da, damit nichts gewählt aussieht, was nicht gewählt ist.
    // Ein Feld mit Vorgabe hat kein „keine Angabe“: leno nähme sonst die Vorgabe.
    const isSet = opts.some(o => o.value === v)
    const mustPick = fd.isRequired || !!fd.default
    const none = mustPick ? (isSet ? [] : [{ value: NONE, label: '– bitte wählen –' }]) : [{ value: NONE, label: '– keine Angabe –' }]
    const options = [...none, ...opts]
    return (
      <Box key={`fieldbox-${fd.name}`} flexDirection="column">
        <Select key={`field-${fd.name}`} label={label} options={options} value={isSet ? v : NONE} onSelect={x => f.setValue(fd.name, x === NONE ? '' : x)} />
      </Box>
    )
  }
  return (
    <Box key={`fieldbox-${fd.name}`} flexDirection="column">
      <Input
        key={`field-${fd.name}`}
        label={label}
        placeholder={fd.kind === 'branch' ? 'z. B. feature/sammel' : ''}
        value={v}
        rows={fd.kind === 'text' ? 4 : 1}
        submitLabel="übernehmen"
        onInput={x => f.setValue(fd.name, x)}
        onSubmit={x => f.setValue(fd.name, x)}
      />
    </Box>
  )
}

/** Schritt „Kontext“: Skills mit Namen, Dateien als @-Verweis; abwählen und ergänzen (AC-06). */
function context(c: TabContext, f: FlowsApi, w: Workflow): RenderElement {
  const { Box, Button, Input, Select, Text } = c.ui
  const skills = skillPicks(w, f.builder)
  const objects = objectPicks(w, f.builder)
  const known = new Set((f.data.skills ?? []).map(s => s.name))
  const more = (f.data.skills ?? []).filter(s => !skills.some(p => p.name === s.name))
  return (
    <Box flexDirection="column">
      <Text bold>Skills</Text>
      {skills.length === 0 ? <Text dimColor>  keine</Text> : null}
      {skills.map(p => (
        <Button key={`skill-${p.name}`} plain onPress={() => f.toggleSkill(p.name)}>
          <Text wrap="truncate-end">
            {`  ${p.isOn ? '[x]' : '[ ]'} ${p.name}`}
            {f.data.skills && !known.has(p.name) ? <Text color="warning">{'  nicht installiert'}</Text> : null}
          </Text>
        </Button>
      ))}
      {more.length > 0 ? (
        <Select
          key="skill-add"
          label="Skill ergänzen"
          options={[{ value: NONE, label: '– wählen –' }, ...more.map(s => ({ value: s.name, label: s.from ? `${s.name} (${s.from})` : s.name }))]}
          value={NONE}
          onSelect={x => (x === NONE ? undefined : f.addSkill(x))}
        />
      ) : null}
      <Box marginTop={1}>
        <Text bold>Dateien</Text>
      </Box>
      {objects.length === 0 ? <Text dimColor>  keine</Text> : null}
      {objects.map(p => (
        <Button key={`object-${p.name}`} plain onPress={() => f.toggleObject(p.name)}>
          <Text wrap="truncate-end">{`  ${p.isOn ? '[x]' : '[ ]'} @${p.name}`}</Text>
        </Button>
      ))}
      <Input key="object-add" label="Datei ergänzen" placeholder="Pfad im Repo, z. B. docs/adr/ADR-0007-workflow-templates.md" value="" submitLabel="ergänzen" onSubmit={x => f.addObject(x)} />
      <Text dimColor wrap="wrap">Genannt wird nur der Name bzw. @Datei; der Inhalt wird nicht kopiert.</Text>
    </Box>
  )
}

function preview(c: TabContext, f: FlowsApi): RenderElement {
  const { Box, Button, Text } = c.ui
  const p = f.builder.preview
  if (!p || p.isLoading) return <Text dimColor>Setze den Prompt zusammen …</Text>
  return (
    <Box flexDirection="column">
      {p.notes.map((n, i) => (
        <Text key={`note-${i}`} color="warning" wrap="wrap">{`Hinweis: ${n}`}</Text>
      ))}
      {p.problem ? <Text color="warning" wrap="wrap">{p.problem}</Text> : null}
      {p.prompt ? (
        <Box key="prompt" flexDirection="column" marginTop={p.notes.length ? 1 : 0} borderStyle="round" paddingX={1}>
          <Text wrap="wrap">{promptText(p)}</Text>
        </Box>
      ) : null}
      {p.prompt ? (
        <Box flexDirection="row" gap={2} marginTop={1}>
          <Button key="wf-fill" label="ins Eingabefeld" onPress={() => f.fill()} />
          <Text dimColor wrap="wrap">Abgeschickt wird erst, wenn du Enter drückst.</Text>
        </Box>
      ) : null}
    </Box>
  )
}

function stepBody(c: TabContext, f: FlowsApi, w: Workflow, step: StepKey): RenderElement {
  const { Box, Text } = c.ui
  if (step === 'context') return context(c, f, w)
  if (step === 'preview') return preview(c, f)
  const fields = w.fields.filter(fd => fd.step === step)
  return (
    <Box flexDirection="column" gap={1}>
      {fields.map(fd => field(c, f, w, fd))}
      {fields.length === 0 ? <Text dimColor>Hier gibt es nichts einzustellen.</Text> : null}
    </Box>
  )
}

/** Schritt „Ablauf“: alle Abläufe; der gewählte ist markiert. */
function chooser(c: TabContext, f: FlowsApi): RenderElement {
  const { Box, Button, Text } = c.ui
  const list = f.data.list ?? []
  return (
    <Box flexDirection="column">
      {list.map(w => (
        <Button key={`wf-${w.name}`} plain onPress={() => f.choose(w.name)}>
          <Text wrap="wrap">
            <Text bold={w.name === f.builder.name}>{`${w.name === f.builder.name ? '› ' : '  '}${w.title}`}</Text>
            <Text dimColor>{`  ${w.description}${w.isOwn ? ' (eigener Ablauf des Repos)' : ''}`}</Text>
          </Text>
        </Button>
      ))}
      {f.data.findings.map((m, i) => (
        <Text key={`wf-finding-${i}`} color="warning" wrap="wrap">{m}</Text>
      ))}
    </Box>
  )
}

export const workflows: Tab = {
  key: 'workflows',
  label: 'Abläufe',
  withoutView: true,
  render: c => {
    const { Box, Button, Text } = c.ui
    const f = c.flows
    if (!f) return <Text dimColor>Lese die Abläufe …</Text>
    if (!f.data.list) return <Text color="warning" wrap="wrap">{f.data.problem ?? 'Lese die Abläufe …'}</Text>
    const w = f.data.list.find(x => x.name === f.builder.name)
    const steps = stepsOf(w)
    const at = Math.min(Math.max(f.builder.step, 0), steps.length - 1)
    const step = steps[at]!
    return (
      <Box flexDirection="column">
        <Box flexDirection="row" gap={1} flexWrap="wrap">
          {steps.map((s, i) => (
            <Text key={`step-${s}`} bold={i === at} dimColor={i !== at}>
              {`${i + 1} ${STEP_LABEL[s]}${i < steps.length - 1 ? ' →' : ''}`}
            </Text>
          ))}
        </Box>
        <Box flexDirection="column" marginTop={1}>
          <Text bold>{w && step !== 'workflow' ? `${STEP_LABEL[step]} · ${w.title}` : 'Welcher Ablauf?'}</Text>
          {step === 'workflow' ? chooser(c, f) : stepBody(c, f, w!, step)}
        </Box>
        <Box flexDirection="row" gap={2} marginTop={1}>
          {at > 0 ? <Button key="wf-back" label="zurück" plain onPress={() => f.setStep(at - 1)} /> : null}
          {w && at < steps.length - 1 ? <Button key="wf-next" label={at === steps.length - 2 ? 'zur Vorschau' : 'weiter'} onPress={() => f.setStep(at + 1)} /> : null}
          {!w ? <Text dimColor>Wähle einen Ablauf; dann führt der Reiter Schritt für Schritt bis zur Vorschau.</Text> : null}
        </Box>
      </Box>
    )
  },
}
