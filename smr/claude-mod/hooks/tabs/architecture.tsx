// Reiter „Architektur“ (Feature architecture-view): immer genau zwei Ebenen. Oben die Gruppen nach
// Art mit Pfeilen für ihre Beziehungen, darunter je Gruppe ihre Komponenten, bei nur einer Komponente
// deren Teile. Eine Komponente mit Teilen lässt sich öffnen (Enter oder Klick); sie steht dann oben,
// ihre Teile darunter. Zurück führt Backspace oder „zurück“ zur vorigen Ansicht. Ein Klick auf
// einen Eintrag ohne › (oder auf die oberste Zeile) legt einen Verweis auf seine Datei ins Eingabefeld.

import { archLevel } from '../model'
import type { Tab } from './tab'

export const architecture: Tab = {
  key: 'architecture',
  label: 'Architektur',
  render: ({ ui, loaded, toChat, arch }) => {
    const { Box, Button, Text } = ui
    const level = archLevel(loaded.view!.architecture, arch.path)
    if (level.upper.length === 0 && level.lower.length === 0) {
      return <Text dimColor wrap="wrap">{level.hint ?? ''}</Text>
    }
    return (
      <Box flexDirection="column">
        <Box key="arch-upper" flexDirection="column" marginBottom={1}>
          {level.upper.map(u => {
            const t = u.target
            const line = (
              <Text bold wrap="truncate-end">
                {u.text}
              </Text>
            )
            return t ? (
              <Button key={`arch-up-${u.key}`} plain onPress={() => toChat(t)}>
                {line}
              </Button>
            ) : (
              <Box key={`arch-up-${u.key}`}>{line}</Box>
            )
          })}
        </Box>
        {level.lower.map(s => (
          <Box key={`arch-sec-${s.key}`} flexDirection="column" marginBottom={1}>
            <Text>{s.title}</Text>
            {s.entries.length === 0 ? <Text dimColor>{`  ${level.hint ?? 'keine Teile'}`}</Text> : null}
            {s.entries.map(en => {
              const line = (
                <Text wrap="truncate-end">
                  {`  ${en.text}${en.opens ? ' ›' : ''}`}
                  <Text dimColor>{`  ${en.note}`}</Text>
                </Text>
              )
              const opens = en.opens
              const t = en.target
              if (opens) {
                return (
                  <Button key={`arch-${en.key}`} plain onPress={() => arch.open(opens)}>
                    {line}
                  </Button>
                )
              }
              return t ? (
                <Button key={`arch-${en.key}`} plain onPress={() => toChat(t)}>
                  {line}
                </Button>
              ) : (
                <Box key={`arch-${en.key}`}>{line}</Box>
              )
            })}
          </Box>
        ))}
        {level.opened ? (
          <Button key="arch-back" label="← zurück" hotkey="z" plain dimColor onPress={() => arch.back()} />
        ) : null}
        <Text dimColor>
          {level.opened
            ? 'Enter oder Klick öffnet einen Teil mit ›; Backspace oder z geht zurück. Klick auf die oberste Zeile oder einen Teil ohne › legt einen Verweis ins Eingabefeld.'
            : 'Enter oder Klick öffnet eine Komponente mit ›. Klick auf einen Eintrag ohne › legt einen Verweis ins Eingabefeld.'}
        </Text>
      </Box>
    )
  },
}
