// Reiter „Worktrees“: was in jedem Worktree läuft, wie weit er von der Basis entfernt ist und ob er
// noch gebraucht wird (Feature worktrees-view). Gruppen aktiv, ruhend, erledigt; ein Klick legt einen
// Verweis auf den Worktree ins Eingabefeld.

import { headOf, worktreeGroups } from '../worktrees'
import type { Tab } from './tab'

const TONE = {
  normal: {},
  dim: { dimColor: true },
  warning: { color: 'warning' },
  success: { color: 'success' },
} as const

export const worktrees: Tab = {
  key: 'worktrees',
  label: 'Worktrees',
  withoutView: true,
  render: ({ ui, loaded, toChatWorktree }) => {
    const { Box, Button, Text } = ui
    const wt = loaded.worktrees
    if (!wt?.list) return <Text color="warning" wrap="wrap">{wt?.problem ?? 'Die Worktrees werden noch gelesen …'}</Text>
    const l = wt.list
    return (
      <Box flexDirection="column">
        <Text bold>{headOf(l)}</Text>
        {l.findings.map((f, n) => (
          <Text key={`wt-finding-${n}`} color="warning" wrap="wrap">{f}</Text>
        ))}
        {worktreeGroups(l, Date.now()).map(g => (
          <Box key={`group-${g.key}`} flexDirection="column" marginTop={1}>
            <Text bold>{g.title}</Text>
            {g.rows.map(r => {
              const line = (
                <Text {...TONE[r.tone ?? 'normal']} wrap="truncate-end">
                  {`  ${r.text}`}
                  {r.note ? <Text dimColor>{`  ${r.note}`}</Text> : null}
                </Text>
              )
              const dir = r.dir
              return dir ? (
                <Button key={`row-${r.key}`} plain onPress={() => toChatWorktree(dir)}>
                  {line}
                </Button>
              ) : (
                <Box key={`row-${r.key}`}>{line}</Box>
              )
            })}
          </Box>
        ))}
        <Box marginTop={1}>
          <Text dimColor>Klick auf eine Zeile legt einen Verweis auf den Worktree ins Eingabefeld.</Text>
        </Box>
      </Box>
    )
  },
}
