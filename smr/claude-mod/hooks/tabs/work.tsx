// Reiter „Arbeit“: oben die Kette der Objekte, darunter die Arbeit als Baum Feature → Intent → Task
// mit den Entscheidungen beim Feature und allem Übrigen unter „ohne Feature“ (Feature
// nested-overview), darunter die Liste „Zu erledigen“ (Feature work-progress).
//
// Im Baum klappt das Zeichen links (▸ zu, ▾ offen) per Klick oder Enter; ein Klick auf den Text legt
// einen Verweis ins Eingabefeld. Beim Öffnen sind genau die Features offen, an denen gerade
// gearbeitet wird. Bricht eine Zeile um, steht die Fortsetzung unter dem Text; Balken und Zahl
// stehen in einem eigenen Block rechts und bleiben zusammen. In der Liste sitzt rechts „annehmen“
// (Entscheidung) oder „bearbeiten“ (alles andere). Abgeschickt wird nie.

import type { RenderElement } from 'claude-code'

import type { TreeNode } from '../../types'
import { CHAIN, NOTHING_TO_DO, barOf, editOf, todoRef } from '../work'
import type { Tab, TabContext } from './tab'

const TONE = {
  decision: { color: 'warning' },
  task: {},
  proposal: {},
  finding: { dimColor: true },
} as const

const NODE_TONE: Record<NonNullable<TreeNode['tone']>, { dimColor?: boolean; color?: string }> = {
  normal: {},
  dim: { dimColor: true },
  warning: { color: 'warning' },
  success: { color: 'success' },
}

/** Eine Zeile des Baums und, wenn sie offen ist, ihre Unterzeilen. */
function treeRows(c: TabContext, n: TreeNode, depth: number): RenderElement[] {
  const { Box, Button, Text } = c.ui
  const hasChildren = n.children.length > 0
  const isOpen = hasChildren && c.isOpenOr(n.key, n.isOpenAtStart)
  const isHead = n.kind === 'feature' || n.kind === 'none'
  const label = (
    <Text {...NODE_TONE[n.tone ?? 'normal']} bold={isHead} wrap="wrap">
      {n.text}
      {!n.progress && n.note ? (
        <Text dimColor bold={false}>
          {`  ${n.note}`}
        </Text>
      ) : null}
    </Text>
  )
  const t = n.target
  const p = n.progress
  return [
    <Box key={`tree-${n.key}`} flexDirection="row" gap={1} paddingLeft={depth * 2}>
      <Box flexShrink={0} width={1}>
        {hasChildren ? (
          <Button key={`toggle-${n.key}`} plain onPress={() => c.toggleOr(n.key, n.isOpenAtStart)}>
            <Text>{isOpen ? '▾' : '▸'}</Text>
          </Button>
        ) : (
          <Text> </Text>
        )}
      </Box>
      <Box flexShrink={1} flexGrow={1}>
        {t ? (
          <Button key={`row-${n.key}`} plain onPress={() => c.toChat(t)}>
            {label}
          </Button>
        ) : (
          label
        )}
      </Box>
      {p ? (
        <Box key={`bar-${n.key}`} flexShrink={0}>
          <Text wrap="truncate-end">
            <Text color="success">{barOf(p.covered, p.total)}</Text>
            <Text dimColor>{` ${n.note}`}</Text>
          </Text>
        </Box>
      ) : null}
    </Box>,
    ...(isOpen ? n.children.flatMap(ch => treeRows(c, ch, depth + 1)) : []),
  ]
}

export const work: Tab = {
  key: 'work',
  label: 'Arbeit',
  render: c => {
    const { ui, loaded, toChat, ref, fill, accept, notice } = c
    const { Box, Button, Text } = ui
    const w = loaded.work ?? { bars: [], todo: [], tree: [] }
    return (
      <Box flexDirection="column">
        <Text dimColor wrap="wrap">{CHAIN}</Text>

        <Box flexDirection="column" marginTop={1}>
          <Text bold>Features und Arbeit</Text>
          {w.tree.length === 0 ? <Text dimColor>  keine Features</Text> : null}
          {w.tree.flatMap(n => treeRows(c, n, 0))}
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
            // Ohne Datei legt der Klick den Text des Eintrags ins Eingabefeld.
            const press = t ? () => toChat(t) : fill ? () => fill(todoRef(d, ref)) : undefined
            return (
              <Box key={`todo-${d.key}`} flexDirection="row" justifyContent="space-between" gap={1}>
                <Box flexShrink={1}>
                  {press ? (
                    <Button key={`row-${d.key}`} plain onPress={press}>
                      {line}
                    </Button>
                  ) : (
                    line
                  )}
                </Box>
                {id && accept ? (
                  <Button key={`accept-${d.key}`} label="annehmen" plain onPress={() => accept(id)} />
                ) : fill ? (
                  <Button key={`edit-${d.key}`} label="bearbeiten" plain dimColor onPress={() => fill(editOf(todoRef(d, ref)))} />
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
          ▸ und ▾ klappen auf und zu. Klick auf einen Eintrag legt einen Verweis ins Eingabefeld. „bearbeiten“ legt eine fertige Anweisung dazu, abgeschickt wird erst von dir. „annehmen“ setzt die Entscheidung auf angenommen.
        </Text>
      </Box>
    )
  },
}
