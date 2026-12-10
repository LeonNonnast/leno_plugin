// Reiter „Changelog“ (Feature changelog-view): oben „Noch nicht im Changelog“ je Intent, darunter
// die Einträge aus dem Changelog, neueste zuerst. Ein Klick auf eine Gruppe legt einen Prompt zum
// Ergänzen ins Eingabefeld, ein Klick auf einen Eintrag oder Punkt einen Verweis auf seine Zeile.
// Laden und Neu laden steuert register.tsx; gelesen wird nur, solange dieser Reiter offen ist.

import { groupText, pendingHead, promptOf } from '../changelog'
import { refOf } from '../model'
import type { Tab } from './tab'

export const changelog: Tab = {
  key: 'changelog',
  label: 'Changelog',
  withoutView: true,
  render: ({ ui, changelog: s, toChat, fill, ref = refOf, prefix = '' }) => {
    const { Box, Button, Text } = ui
    if (!s) return <Text dimColor>Lese den Changelog …</Text>
    const d = s.data
    if (!d) return <Text color="warning" wrap="wrap">{s.problem}</Text>
    const toPrompt = (text: string) => (fill ? fill(text) : undefined)
    return (
      <Box flexDirection="column">
        {s.problem ? (
          <Text key="stale" color="warning" wrap="wrap">{`Stand veraltet. ${s.problem}`}</Text>
        ) : null}
        <Text bold>Noch nicht im Changelog</Text>
        <Text dimColor wrap="wrap">{`  ${pendingHead(d)}`}</Text>
        {d.groups.length === 0 && d.notes.length === 0 ? <Text dimColor>  Alles steht im Changelog.</Text> : null}
        {d.groups.map(g => {
          const { text, note } = groupText(g)
          return (
            <Button key={`row-${g.key}`} plain onPress={() => toPrompt(promptOf(d, g, ref, prefix))}>
              <Text wrap="truncate-end" color={g.intent && !g.isKnown ? 'warning' : undefined}>
                {`  ${text}`}
                <Text dimColor>{`  ${note}`}</Text>
              </Text>
            </Button>
          )
        })}
        {d.notes.map((n, i) => (
          <Text key={`note-${i}`} dimColor wrap="wrap">{`  ${n}`}</Text>
        ))}
        {d.groups.length > 0 ? (
          <Text dimColor wrap="wrap">
            {d.exists
              ? '  Klick auf eine Gruppe legt einen Prompt zum Ergänzen ins Eingabefeld; abgeschickt wird erst mit Enter.'
              : `  Klick auf eine Gruppe schlägt vor, ${d.path} anzulegen; abgeschickt wird erst mit Enter.`}
          </Text>
        ) : null}

        <Box flexDirection="column" marginTop={1}>
          <Text bold>{`Einträge in ${d.path}`}</Text>
          {!d.exists ? <Text dimColor wrap="wrap">{`  Es gibt noch kein ${d.path}.`}</Text> : null}
          {d.exists && d.entries.length === 0 ? <Text dimColor>  noch keine Einträge</Text> : null}
          {d.entries.map(e => {
            const head = <Text bold wrap="truncate-end">{`  ${e.title}`}</Text>
            const target = e.target
            return (
              <Box key={`entry-${e.key}`} flexDirection="column">
                {target ? (
                  <Button key={`row-${e.key}`} plain onPress={() => toChat(target)}>
                    {head}
                  </Button>
                ) : (
                  <Box key={`row-${e.key}`}>{head}</Box>
                )}
                {e.items.map(it => {
                  const line = (
                    <Text wrap="wrap">
                      {it.section ? <Text dimColor>{`    ${it.section}: `}</Text> : '    · '}
                      {it.text}
                    </Text>
                  )
                  const t = it.target
                  return t ? (
                    <Button key={`row-${it.key}`} plain onPress={() => toChat(t)}>
                      {line}
                    </Button>
                  ) : (
                    <Box key={`row-${it.key}`}>{line}</Box>
                  )
                })}
              </Box>
            )
          })}
        </Box>
        {d.findings.length > 0 ? (
          <Box flexDirection="column" marginTop={1}>
            <Text bold>Prüfmeldungen</Text>
            {d.findings.map(f => {
              const line = <Text color="warning" wrap="wrap">{`  ${f.text}`}</Text>
              const t = f.target
              return t ? (
                <Button key={`row-${f.key}`} plain onPress={() => toChat(t)}>
                  {line}
                </Button>
              ) : (
                <Box key={`row-${f.key}`}>{line}</Box>
              )
            })}
          </Box>
        ) : null}
        {d.entries.length > 0 ? (
          <Box marginTop={1}>
            <Text dimColor>Klick auf einen Eintrag legt einen Verweis auf seine Zeile ins Eingabefeld.</Text>
          </Box>
        ) : null}
      </Box>
    )
  },
}
