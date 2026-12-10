// Reiter „Arbeit“ (Feature feature-tree): oben die Kette der Objekte, darunter je Feature ein Baum
// mit den Gruppen „Kriterien“, „Fragen und Entscheidungen“ und „Tasks“, alles Übrige unter „ohne
// Feature“ und darunter die Prüfmeldungen. Erledigtes steht ausgegraut da; der Filter „Offen“
// blendet es aus, „Alle“ zeigt es (Knopf mit der Taste f).
//
// Das Zeichen links (▸ zu, ▾ offen) klappt per Klick oder Enter. Ein Klick auf den Text einer
// Entscheidung, eines Intents oder einer offenen Frage klappt darunter die Details auf (aus `leno
// show`), mit den Knöpfen [annehmen] (nur vorgeschlagene Entscheidung), [bearbeiten] und [@ in den
// Chat]; nur dieser legt den Verweis ins Eingabefeld. Ein Klick auf ein Kriterium, einen Task oder
// ein Feature legt wie bisher einen Verweis ins Eingabefeld. Beim Öffnen sind die Features offen, an
// denen gerade gearbeitet wird. Bricht eine Zeile um, steht die Fortsetzung unter dem Text; Balken
// und Zahl stehen in einem eigenen Block rechts und bleiben zusammen. Abgeschickt wird nie.

import type { RenderElement } from 'claude-code'

import type { TreeNode } from '../../types'
import { NOT_DESCRIBED, SHOW_LOADING, detailLines, questionLines } from '../show'
import type { DetailLine } from '../show'
import { CHAIN, NOTHING_OPEN_HINT, barOf, editOf, filterLine, filterSwitch, filterTree, nodeRef } from '../work'
import { instructionIn } from '../workspace'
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
      : n.hasDetails
        ? () => c.toggleDetails(n)
        : t
          ? () => c.toChat(t)
          : n.kind === 'finding' && fill
            ? () => fill(nodeRef(n, c.ref))
            : undefined
  const hasDetailsOpen = !!n.hasDetails && c.isDetailsOpen(n.key)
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
    ...(hasDetailsOpen ? [detailsBox(c, n, depth + 1)] : []),
    ...(isOpen ? n.children.flatMap(ch => treeRows(c, ch, depth + 1)) : []),
  ]
}

/** Zeilen der Details: aus `leno show` (Entscheidung, Intent) oder aus dem Baum (offene Frage). */
function linesOf(c: TabContext, n: TreeNode): { lines: DetailLine[]; isMissing: boolean } {
  if (n.kind === 'question') return { lines: questionLines(n.text, n.target), isMissing: false }
  const s = n.show ? c.details[n.show] : undefined
  if (!s || s.isLoading) return { lines: [{ text: SHOW_LOADING, isDim: true }], isMissing: false }
  if (s.details) return { lines: detailLines(s.details), isMissing: false }
  return { lines: [{ text: s.problem ?? NOT_DESCRIBED, isDim: true }], isMissing: !!s.isMissing }
}

/**
 * Details unter einer Zeile mit den Knöpfen (AC-08 bis AC-10): [annehmen] nur bei einer
 * vorgeschlagenen Entscheidung, [bearbeiten] und [@ in den Chat]; kennt leno die Kennung nicht,
 * bleibt nur [@ in den Chat].
 */
function detailsBox(c: TabContext, n: TreeNode, depth: number): RenderElement {
  const { Box, Button, Text } = c.ui
  const { lines, isMissing } = linesOf(c, n)
  const ref = nodeRef(n, c.ref)
  const t = n.target
  const fill = c.fill
  const toChat = t ? () => c.toChat(t) : fill ? () => fill(ref) : undefined
  const accept = n.accept && c.accept && !isMissing ? c.accept : undefined
  const id = n.accept
  return (
    <Box key={`details-${n.key}`} flexDirection="column" paddingLeft={depth * 2 + 2} marginBottom={1}>
      {lines.map((l, k) => (
        <Text key={`details-${n.key}-${k}`} bold={l.isHead} dimColor={l.isDim} wrap="wrap">
          {l.text}
        </Text>
      ))}
      <Box flexDirection="row" gap={2} flexWrap="wrap">
        {accept && id ? <Button key={`accept-${n.key}`} label="annehmen" plain onPress={() => accept(id)} /> : null}
        {fill && !isMissing ? <Button key={`edit-${n.key}`} label="bearbeiten" plain dimColor onPress={() => fill(editOf(ref))} /> : null}
        {toChat ? <Button key={`ref-${n.key}`} label="@ in den Chat" plain dimColor onPress={toChat} /> : null}
      </Box>
    </Box>
  )
}

export const work: Tab = {
  key: 'work',
  label: 'Arbeit',
  render: c => {
    const { ui, loaded, notice, instruction, fill, filter } = c
    const { Box, Button, Text } = ui
    const all = loaded.work?.tree ?? []
    const tree = filterTree(all, filter)
    return (
      <Box flexDirection="column">
        <Text dimColor wrap="wrap">{CHAIN}</Text>
        <Box marginTop={1} flexDirection="row" gap={2} flexWrap="wrap">
          <Text>{filterLine(filter)}</Text>
          <Button key="filter" label={filterSwitch(filter)} hotkey="f" plain dimColor onPress={c.toggleFilter} />
        </Box>

        <Box flexDirection="column" marginTop={1}>
          {all.length === 0 ? <Text dimColor>  keine Features</Text> : tree.length === 0 ? <Text dimColor>{`  ${NOTHING_OPEN_HINT}`}</Text> : null}
          {tree.flatMap(n => treeRows(c, n, 0))}
        </Box>

        {notice ? (
          <Box marginTop={1} flexDirection="column">
            <Text wrap="wrap">{notice}</Text>
            {instruction && fill ? (
              <Button key="commit-instruction" label="Commit-Anweisung in den Chat" plain onPress={() => fill(instructionIn(c.prefix ?? '', instruction))} />
            ) : null}
          </Box>
        ) : null}
        <Text dimColor wrap="wrap">
          ▸ und ▾ klappen auf und zu. Klick auf eine Entscheidung, einen Intent oder eine offene Frage zeigt die Details; dort legt „@ in den Chat“ den Verweis ins Eingabefeld, „bearbeiten“ eine fertige Anweisung, „annehmen“ setzt die Entscheidung auf angenommen und nennt den nächsten Schritt; ohne aktiven Intent legt „Commit-Anweisung in den Chat“ die Anweisung dafür ins Eingabefeld. Klick auf ein Kriterium oder einen Task legt einen Verweis ins Eingabefeld. Abgeschickt wird erst von dir.
        </Text>
      </Box>
    )
  },
}
