// Reiter „Eingang“ (Feature inbox): Ideen, Feedback und Fehler nach Status, neue zuerst; je Zeile
// Art, Herkunft, Bezug und Text. Ein Klick legt einen Verweis auf den Eintrag ins Eingabefeld.
// Sind Einträge noch nicht committet, steht oben der nächste Schritt aus `leno note next` und, ohne
// aktiven Intent, der Knopf „Commit-Anweisung in den Chat“ (AC-13); abgeschickt wird nie.

import { INBOX_EMPTY, INBOX_HINT, INBOX_OLD } from '../inbox'
import { inboxNextHead } from '../inbox-next'
import { instructionIn } from '../workspace'
import type { Tab } from './tab'

export const inbox: Tab = {
  key: 'inbox',
  label: 'Eingang',
  render: c => {
    const { Box, Button, Text } = c.ui
    const d = c.loaded.inbox
    const next = c.inboxNext
    const fill = c.fill
    if (!d || !d.isKnown) return <Text color="warning" wrap="wrap">{INBOX_OLD}</Text>
    const total = d.groups.reduce((n, g) => n + g.rows.length, 0)
    return (
      <Box flexDirection="column">
        <Text dimColor>{total === 0 ? 'Eingang' : `${total} ${total === 1 ? 'Eintrag' : 'Einträge'}, ${d.fresh} neu`}</Text>
        {total === 0 ? <Text dimColor wrap="wrap">{`  ${INBOX_EMPTY}`}</Text> : null}
        {next ? (
          <Box flexDirection="column" marginTop={1}>
            <Text color="warning" wrap="wrap">{`${inboxNextHead(next.ids)} Weiter: ${next.text}`}</Text>
            {next.instruction && fill ? (
              <Button key="inbox-commit-instruction" label="Commit-Anweisung in den Chat" plain onPress={() => fill(instructionIn(c.prefix ?? '', next.instruction!))} />
            ) : null}
          </Box>
        ) : null}
        {d.groups.map(g => (
          <Box key={`group-${g.key}`} flexDirection="column" marginTop={1}>
            <Text bold>{`${g.title} (${g.rows.length})`}</Text>
            {g.rows.map(r => {
              const body = (
                <Box flexDirection="column">
                  <Text wrap="truncate-end">
                    <Text bold>{`  ${r.id}`}</Text>
                    <Text dimColor>{`  ${r.head}`}</Text>
                  </Text>
                  <Text wrap="wrap">{`    ${r.text}`}</Text>
                  {r.result ? <Text dimColor wrap="wrap">{`    → ${r.result}`}</Text> : null}
                </Box>
              )
              const t = r.target
              return t ? (
                <Button key={`row-${r.key}`} plain onPress={() => c.toChat(t)}>
                  {body}
                </Button>
              ) : (
                <Box key={`row-${r.key}`}>{body}</Box>
              )
            })}
          </Box>
        ))}
        {total > 0 ? (
          <Box marginTop={1}>
            <Text dimColor wrap="wrap">{INBOX_HINT}</Text>
          </Box>
        ) : null}
      </Box>
    )
  },
}
