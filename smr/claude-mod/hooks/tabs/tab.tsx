// Ein Reiter des Bereichs „Projektübersicht“. Jeder Reiter steht in einer eigenen Datei und
// zeichnet nur seinen Inhalt; Reiterleiste, Tasten und Laden liegen in register.tsx.

import type { ElementTable, RenderElement } from 'claude-code'

import type { FilesState, Loaded, Target } from '../../types'

export interface TabContext {
  /** Elemente der Oberfläche, auf der gezeichnet wird. */
  ui: ElementTable
  /** Was zuletzt aus leno gelesen wurde (immer mit Ansicht, sonst zeichnet register.tsx den Hinweis). */
  loaded: Loaded
  /** Was zuletzt aus `leno files` gelesen wurde (null, solange noch nichts da ist). */
  files: FilesState | null
  /** Legt einen Verweis auf Datei und Zeile ins Eingabefeld des Chats. */
  toChat: (t: Target) => void
}

export interface Tab {
  key: string
  label: string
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
