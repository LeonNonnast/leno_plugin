// Reiter „Start“: Startseite der Projektübersicht (Feature overview-start). Oben die Kennzahlen aus
// `leno overview`, darunter alle Vorhaben (Konzepte) als auf- und zuklappbare Karten mit Idee,
// Vision, Mission und Strategie; das oberste ist beim Öffnen aufgeklappt. Darunter vorerst die
// übrigen Gruppen der Übersicht, bis die Reiter Arbeit (I-0006) und weitere sie übernehmen.

import type { ConceptCard, Row } from '../../types'
import { withFilesKpi } from '../files'
import { INBOX_KPI, inboxKpiText } from '../inbox'
import { NO_CONCEPT, kpiLabel } from '../model'
import type { Tab, TabContext } from './tab'

const TONE: Record<NonNullable<Row['tone']>, { dimColor?: boolean; color?: string }> = {
  normal: {},
  dim: { dimColor: true },
  warning: { color: 'warning' },
  success: { color: 'success' },
}

function card(c: TabContext, k: ConceptCard, index: number) {
  const { Box, Button, Text } = c.ui
  const isOpen = c.isOpen(k.key, index)
  return (
    <Box key={`card-${k.key}`} flexDirection="column" marginBottom={isOpen ? 1 : 0}>
      <Button key={`concept-${k.key}`} plain onPress={() => c.toggle(k.key, index)}>
        <Text wrap="truncate-end">
          <Text>{isOpen ? '▾ ' : '▸ '}</Text>
          <Text bold>{k.title}</Text>
          <Text dimColor>{`  ${k.place}`}</Text>
        </Text>
      </Button>
      {isOpen
        ? k.parts.map(p => {
            const body = (
              <Box flexDirection="column" paddingLeft={2}>
                <Text bold>{p.label}</Text>
                {p.lines.map((l, n) => (
                  <Text key={`line-${n}`} wrap="wrap">{`  ${l}`}</Text>
                ))}
                {p.hint ? <Text dimColor>{`  ${p.hint}`}</Text> : null}
              </Box>
            )
            const t = p.target
            const part = t ? (
              <Button key={`part-${k.key}-${p.key}`} plain onPress={() => c.toChat(t)}>
                {body}
              </Button>
            ) : (
              <Box key={`part-${k.key}-${p.key}`}>{body}</Box>
            )
            if (!p.links?.length) return part
            return (
              <Box key={`partbox-${k.key}-${p.key}`} flexDirection="column">
                {part}
                {p.links.map(l => (
                  <Button key={`link-${k.key}-${p.key}-${l.key}`} plain onPress={() => c.toChat(l.target)}>
                    <Text dimColor>{`    → ${l.label}`}</Text>
                  </Button>
                ))}
              </Box>
            )
          })
        : null}
    </Box>
  )
}

export const start: Tab = {
  key: 'start',
  label: 'Start',
  render: c => {
    const { Box, Button, Text } = c.ui
    const v = c.loaded.view!
    const concepts = c.loaded.start?.concepts ?? []
    return (
      <Box flexDirection="column">
        <Box flexDirection="row" gap={2} flexWrap="wrap" marginBottom={1}>
          {withFilesKpi(v.kpis, c.files).map(k =>
            // Eingang: „Eingang: n neu“, ein Klick öffnet den Reiter „Eingang“ (Feature inbox, AC-06).
            k.key === INBOX_KPI ? (
              <Button key={`kpi-${k.key}`} plain onPress={() => c.openTab?.('inbox')}>
                <Text color={k.value > 0 ? 'warning' : undefined}>{inboxKpiText(k.value)}</Text>
              </Button>
            ) : (
              <Text key={`kpi-${k.key}`}>
                <Text bold>{String(k.value)}</Text> {kpiLabel(k)}
              </Text>
            ),
          )}
        </Box>
        <Box key="concepts" flexDirection="column" marginBottom={1}>
          <Text bold>Vorhaben</Text>
          {concepts.length === 0 ? <Text dimColor wrap="wrap">{`  ${NO_CONCEPT}`}</Text> : null}
          {concepts.map((k, n) => card(c, k, n))}
        </Box>
        {v.groups
          .filter(g => g.key !== 'concepts')
          .map(g => (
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
                  <Button key={`row-${r.key}`} plain onPress={() => c.toChat(t)}>
                    {line}
                  </Button>
                ) : (
                  <Box key={`row-${r.key}`}>{line}</Box>
                )
              })}
            </Box>
          ))}
        <Text dimColor wrap="wrap">Klick auf ein Vorhaben klappt es auf oder zu; Klick auf einen Abschnitt oder eine Zeile legt einen Verweis ins Eingabefeld.</Text>
      </Box>
    )
  },
}
