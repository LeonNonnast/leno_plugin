// Reiter „Arbeit“ (Feature feature-tree): oben die Kette der Objekte, darunter je Feature ein Baum
// mit den Gruppen „Kriterien“, „Fragen und Entscheidungen“ und „Tasks“, alles Übrige unter „ohne
// Feature“ und darunter die Prüfmeldungen. Erledigtes steht ausgegraut da.
//
// Das Zeichen links (▸ zu, ▾ offen) klappt per Klick oder Enter; ein Klick auf den Text legt einen
// Verweis ins Eingabefeld. Beim Öffnen sind die Features offen, an denen gerade gearbeitet wird.
// Bricht eine Zeile um, steht die Fortsetzung unter dem Text; Balken und Zahl stehen in einem
// eigenen Block rechts und bleiben zusammen. Abgeschickt wird nie.

import type { RenderElement } from 'claude-code'

import type { TreeNode } from '../../types'
import { CHAIN, barOf, nodeRef } from '../work'
import type { Tab, TabContext } from './tab'

const NODE_TONE: Record<NonNullable<TreeNode['tone']>, { dimColor?: boolean; color?: string }> = {
  normal: {},
  dim: { dimColor: true },
  warning: { color: 'warning' },
  success: { color: 'success' },
}

/** Zeilen, die nur andere Zeilen zusammenfassen: Feature, Gruppe, „ohne Feature“, Prüfmeldungen. */
const isHead = (n: TreeNode) => n.kind === 'feature' || n.kind === 'none' || n.kind === 'findings' || n.kind === 'group'

/** Eine Zeile des Baums und, wenn sie offen ist, ihre Unterzeilen. */
function treeRows(c: TabContext, n: TreeNode, depth: number): RenderElement[] {
  const { Box, Button, Text } = c.ui
  const hasChildren = n.children.length > 0
  const isOpen = hasChildren && c.isOpenOr(n.key, n.isOpenAtStart)
  const label = (
    <Text {...NODE_TONE[n.tone ?? 'normal']} bold={isHead(n)} wrap="wrap">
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
  const toggle = () => c.toggleOr(n.key, n.isOpenAtStart)
  const fill = c.fill
  // Gruppen klappen auch über den Text; Einträge mit Datei legen einen Verweis ins Eingabefeld,
  // Prüfmeldungen ohne Datei ihren Text.
  const press =
    n.kind === 'group' || n.kind === 'none' || n.kind === 'findings'
      ? toggle
      : t
        ? () => c.toChat(t)
        : n.kind === 'finding' && fill
          ? () => fill(nodeRef(n, c.ref))
          : undefined
  return [
    <Box key={`tree-${n.key}`} flexDirection="row" gap={1} paddingLeft={depth * 2}>
      <Box flexShrink={0} width={1}>
        {hasChildren ? (
          <Button key={`toggle-${n.key}`} plain onPress={toggle}>
            <Text>{isOpen ? '▾' : '▸'}</Text>
          </Button>
        ) : (
          <Text> </Text>
        )}
      </Box>
      <Box flexShrink={1} flexGrow={1}>
        {press ? (
          <Button key={`row-${n.key}`} plain onPress={press}>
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
    const { ui, loaded, notice } = c
    const { Box, Text } = ui
    const tree = loaded.work?.tree ?? []
    return (
      <Box flexDirection="column">
        <Text dimColor wrap="wrap">{CHAIN}</Text>

        <Box flexDirection="column" marginTop={1}>
          {tree.length === 0 ? <Text dimColor>  keine Features</Text> : null}
          {tree.flatMap(n => treeRows(c, n, 0))}
        </Box>

        {notice ? (
          <Box marginTop={1}>
            <Text wrap="wrap">{notice}</Text>
          </Box>
        ) : null}
        <Text dimColor wrap="wrap">
          ▸ und ▾ klappen auf und zu. Klick auf einen Eintrag legt einen Verweis ins Eingabefeld, abgeschickt wird erst von dir.
        </Text>
      </Box>
    )
  },
}
