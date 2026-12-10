// Ein Reiter des Bereichs „Projektübersicht“. Jeder Reiter steht in einer eigenen Datei und
// zeichnet nur seinen Inhalt; Reiterleiste, Tasten und Laden liegen in register.tsx.

import type { ElementTable, RenderElement } from 'claude-code'

import type { Loaded, Target } from '../../types'

export interface TabContext {
  /** Elemente der Oberfläche, auf der gezeichnet wird. */
  ui: ElementTable
  /** Was zuletzt aus leno gelesen wurde (mit Ansicht, außer bei Reitern mit `withoutView`). */
  loaded: Loaded
  /** Legt einen Verweis auf Datei und Zeile ins Eingabefeld des Chats. */
  toChat: (t: Target) => void
  /** Legt einen Verweis auf den Ordner eines Worktrees ins Eingabefeld des Chats. */
  toChatWorktree: (dir: string) => void
}

export interface Tab {
  key: string
  label: string
  /** Zeichnet auch ohne Objektansicht, z. B. wenn nur `leno objects` scheitert. */
  withoutView?: boolean
  render: (c: TabContext) => RenderElement
}

/** Platzhalter für einen Reiter, dessen Inhalt mit einem eigenen Intent folgt. */
export function placeholder(c: TabContext, what: string, intent: string): RenderElement {
  const { Box, Text } = c.ui
  return (
    <Box flexDirection="column">
      <Text dimColor wrap="wrap">{`${what} folgt (${intent}).`}</Text>
    </Box>
  )
}
