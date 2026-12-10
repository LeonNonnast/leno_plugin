// Arbeitsordner mit mehreren Repos (Feature multi-repo): die Auswahl oben rechts und was die
// Reiter bei „alle“ zeigen. Start zeigt die Summe der Kennzahlen und jedes Repo mit seinen
// Kennzahlen; ein Klick wählt das Repo. Die übrigen Reiter sagen, dass sie ein Repo brauchen.

import type { ElementTable, RenderElement } from 'claude-code'

import type { WorkspaceInfo } from '../../types'
import { INBOX_KPI, inboxKpiText } from '../inbox'
import { kpiLabel } from '../model'
import { ALL_HINT, SEARCH_FROM, kpiLine, missingNote, repoOptions, sumTitle, worktreeNote } from '../workspace'

/** Auswahl der Repos und „alle“; ab SEARCH_FROM Repos mit Suchfeld darüber. */
export function repoPicker(
  ui: ElementTable,
  info: WorkspaceInfo,
  sel: string,
  search: string,
  choose: (path: string) => void,
  find: (text: string) => void,
): RenderElement {
  const { Box, Input, Select } = ui
  return (
    <Box key="repo-picker" flexDirection="column" alignItems="flex-end" flexShrink={0}>
      {info.repos.length >= SEARCH_FROM ? (
        <Input key="repo-search" label="Repo suchen" placeholder="Name" value={search} onInput={v => find(v)} onSubmit={v => find(v)} />
      ) : null}
      <Select key="repo" label="Repo" options={repoOptions(info, sel, search)} value={sel} onSelect={v => choose(v)} />
    </Box>
  )
}

/** Inhalt eines Reiters bei „alle“. */
export function allRepos(ui: ElementTable, info: WorkspaceInfo, tab: string, choose: (path: string) => void): RenderElement {
  const { Box, Button, Text } = ui
  if (tab !== 'start') return <Text dimColor wrap="wrap">{ALL_HINT}</Text>
  const note = missingNote(info)
  return (
    <Box flexDirection="column">
      <Text dimColor>{sumTitle(info)}</Text>
      <Box flexDirection="row" gap={2} flexWrap="wrap" marginBottom={1}>
        {info.kpis.map(k =>
          k.key === INBOX_KPI ? (
            <Text key={`kpi-${k.key}`}>{inboxKpiText(k.value)}</Text>
          ) : (
            <Text key={`kpi-${k.key}`}>
              <Text bold>{String(k.value)}</Text> {kpiLabel(k)}
            </Text>
          ),
        )}
      </Box>
      {note ? (
        <Text key="missing" color="warning" wrap="wrap">
          {note}
        </Text>
      ) : null}
      <Box key="repos" flexDirection="column" marginTop={note ? 1 : 0} marginBottom={1}>
        <Text bold>Repos</Text>
        {info.repos.map((r, n) => {
          const line = (
            <Text wrap="truncate-end">
              <Text bold>{`  ${r.name}`}</Text>
              {r.problem ? <Text color="warning">{`  ${r.problem}`}</Text> : <Text dimColor>{`  ${kpiLine(r.kpis)}`}</Text>}
              {r.worktreeOf ? <Text dimColor>{`  · ${worktreeNote(r)}`}</Text> : null}
            </Text>
          )
          const path = r.path
          return path ? (
            <Button key={`repo-${path}`} plain onPress={() => choose(path)}>
              {line}
            </Button>
          ) : (
            <Box key={`repo-unsafe-${n}`}>{line}</Box>
          )
        })}
      </Box>
      <Text dimColor wrap="wrap">Klick auf ein Repo wählt es; dann zeigen alle Reiter dieses Repo.</Text>
    </Box>
  )
}
