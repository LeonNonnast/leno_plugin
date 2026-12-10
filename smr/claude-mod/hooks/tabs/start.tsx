// Reiter „Start“: Kennzahlen und Gruppen der Übersicht. Wird mit I-0005 (overview-start) zur Startseite.

import type { Row } from '../../types'
import type { Tab } from './tab'

const TONE: Record<NonNullable<Row['tone']>, { dimColor?: boolean; color?: string }> = {
  normal: {},
  dim: { dimColor: true },
  warning: { color: 'warning' },
  success: { color: 'success' },
}

export const start: Tab = {
  key: 'start',
  label: 'Start',
  render: ({ ui, loaded, toChat }) => {
    const { Box, Button, Text } = ui
    const v = loaded.view!
    return (
      <Box flexDirection="column">
        <Box flexDirection="row" gap={2} flexWrap="wrap" marginBottom={1}>
          {v.kpis.map(k => (
            <Text key={`kpi-${k.key}`}>
              <Text bold>{String(k.value)}</Text> {k.label}
            </Text>
          ))}
        </Box>
        {v.groups.map(g => (
          <Box key={`group-${g.key}`} flexDirection="column" marginBottom={1}>
            <Text bold>{g.title}</Text>
            {g.rows.length === 0 ? <Text dimColor>  nichts</Text> : null}
            {g.rows.map(r => {
              const line = (
                <Text {...TONE[r.tone ?? 'normal']} wrap="truncate-end">
                  {'  '.repeat((r.indent ?? 0) + 1) + r.text}
                  {r.note ? <Text dimColor>{`  ${r.note}`}</Text> : null}
                </Text>
              )
              const t = r.target
              return t ? (
                <Button key={`row-${r.key}`} plain onPress={() => toChat(t)}>
                  {line}
                </Button>
              ) : (
                <Box key={`row-${r.key}`}>{line}</Box>
              )
            })}
          </Box>
        ))}
        <Text dimColor>Klick auf eine Zeile legt einen Verweis ins Eingabefeld.</Text>
      </Box>
    )
  },
}
