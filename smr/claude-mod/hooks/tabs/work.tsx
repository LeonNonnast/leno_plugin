// Reiter „Arbeit“ (Feature work-progress): Kette der Objekte, Fortschritt je Feature und die Liste
// „Zu erledigen“. Ein Klick auf einen Eintrag legt einen Verweis ins Eingabefeld; rechts davon
// „annehmen“ (Entscheidung) oder „bearbeiten“ (alles andere). Abgeschickt wird nie.

import { refOf } from '../model'
import { CHAIN, NOTHING_TO_DO, barOf, editOf } from '../work'
import type { Tab } from './tab'

const TONE = {
  decision: { color: 'warning' },
  task: {},
  proposal: {},
  finding: { dimColor: true },
} as const

export const work: Tab = {
  key: 'work',
  label: 'Arbeit',
  render: ({ ui, loaded, toChat, fill, accept, notice }) => {
    const { Box, Button, Text } = ui
    const w = loaded.work ?? { bars: [], todo: [] }
    return (
      <Box flexDirection="column">
        <Text dimColor wrap="wrap">{CHAIN}</Text>

        <Box flexDirection="column" marginTop={1}>
          <Text bold>Fortschritt je Feature</Text>
          {w.bars.length === 0 ? <Text dimColor>  keine Features</Text> : null}
          {w.bars.map(b => {
            const line = (
              <Text wrap="truncate-end" dimColor={b.covered === null}>
                {`  ${b.text}  `}
                {b.covered === null ? null : <Text color="success">{barOf(b.covered, b.total)}</Text>}
                <Text dimColor>{`  ${b.note}`}</Text>
              </Text>
            )
            const t = b.target
            return t ? (
              <Button key={`bar-${b.key}`} plain onPress={() => toChat(t)}>
                {line}
              </Button>
            ) : (
              <Box key={`bar-${b.key}`}>{line}</Box>
            )
          })}
        </Box>

        <Box flexDirection="column" marginTop={1}>
          <Text bold>{`Zu erledigen (${w.todo.length})`}</Text>
          {w.todo.length === 0 ? <Text dimColor>{`  ${NOTHING_TO_DO}`}</Text> : null}
          {w.todo.map(d => {
            const line = (
              <Text {...TONE[d.kind]} wrap="truncate-end">
                {`  ${d.text}`}
                <Text dimColor>{`  ${d.note}`}</Text>
              </Text>
            )
            const t = d.target
            const id = d.accept
            return (
              <Box key={`todo-${d.key}`} flexDirection="row" justifyContent="space-between" gap={1}>
                <Box flexShrink={1}>
                  {t ? (
                    <Button key={`row-${d.key}`} plain onPress={() => toChat(t)}>
                      {line}
                    </Button>
                  ) : (
                    line
                  )}
                </Box>
                {id && accept ? (
                  <Button key={`accept-${d.key}`} label="annehmen" plain onPress={() => accept(id)} />
                ) : !id && t && fill ? (
                  <Button key={`edit-${d.key}`} label="bearbeiten" plain dimColor onPress={() => fill(editOf(refOf(t)))} />
                ) : null}
              </Box>
            )
          })}
        </Box>

        {notice ? (
          <Box marginTop={1}>
            <Text wrap="wrap">{notice}</Text>
          </Box>
        ) : null}
        <Text dimColor wrap="wrap">
          Klick auf einen Eintrag legt einen Verweis ins Eingabefeld. „bearbeiten“ legt eine fertige Anweisung dazu, abgeschickt wird erst von dir. „annehmen“ setzt die Entscheidung auf angenommen.
        </Text>
      </Box>
    )
  },
}
