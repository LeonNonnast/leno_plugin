// Ein Reiter des Bereichs „Projektübersicht“. Jeder Reiter steht in einer eigenen Datei und
// zeichnet nur seinen Inhalt; Reiterleiste, Tasten und Laden liegen in register.tsx.

import type { ElementTable, RenderElement } from 'claude-code'

import type { Builder, ChangelogState, FilesState, InboxNext, Loaded, ShowState, Target, TreeNode, WorkFilter, WorkflowsState } from '../../types'

export interface TabContext {
  /** Elemente der Oberfläche, auf der gezeichnet wird. */
  ui: ElementTable
  /** Was zuletzt aus leno gelesen wurde (mit Ansicht, außer bei Reitern mit `withoutView`). */
  loaded: Loaded
  /** Was zuletzt aus `leno files` gelesen wurde (null, solange noch nichts da ist). */
  files: FilesState | null
  /** Legt einen Verweis auf Datei und Zeile ins Eingabefeld des Chats. */
  toChat: (t: Target) => void
  /** Verweis auf Datei und Zeile, wie toChat ihn einfügt (im Arbeitsordner mit dem Ordner des Repos davor). */
  ref?: (t: Target) => string
  /** Ist ein aufklappbarer Eintrag (index: Platz in seiner Liste) aufgeklappt? */
  isOpen: (key: string, index: number) => boolean
  /** Klappt einen Eintrag auf oder zu. */
  toggle: (key: string, index: number) => void
  /** Ist ein Eintrag aufgeklappt? Ohne eigene Wahl gilt `atStart` (z. B. Baum im Reiter Arbeit). */
  isOpenOr: (key: string, atStart: boolean) => boolean
  /** Klappt einen Eintrag mit Vorgabe `atStart` auf oder zu. */
  toggleOr: (key: string, atStart: boolean) => void
  /** Hängt Text an das Eingabefeld an, ohne abzuschicken. */
  fill?: (text: string) => void
  /** Nimmt eine Entscheidung an (`leno adr accept <id>`) und lädt danach neu. */
  accept?: (id: string) => void
  /** Reiter Arbeit: geltender Filter und Umschalten (Knopf mit der Taste f). */
  filter: WorkFilter
  toggleFilter: () => void
  /** Reiter Arbeit: Details aus `leno show` je Kennung, ob die Details einer Zeile offen sind, auf- und zuklappen. */
  details: Record<string, ShowState>
  isDetailsOpen: (nodeKey: string) => boolean
  toggleDetails: (n: TreeNode) => void
  /** Ergebnis der letzten Aktion im Bereich, z. B. von „annehmen“. */
  notice?: string
  /** Nach „annehmen“ ohne aktiven Intent: Commit-Anweisung aus leno, die ein Knopf ins Eingabefeld legt. */
  instruction?: string
  /** Reiter Architektur: Weg der geöffneten Komponenten, öffnen und zurück. */
  arch: { path: readonly string[]; open: (key: string) => void; back: () => void }
  /** Legt einen Verweis auf den Ordner eines Worktrees ins Eingabefeld des Chats. */
  toChatWorktree: (dir: string) => void
  /** Was zuletzt aus `leno changelog` gelesen wurde (null, solange noch nichts da ist). */
  changelog?: ChangelogState | null
  /** Reiter „Eingang“: nächster Schritt für noch nicht committete Einträge (null: keiner). */
  inboxNext?: InboxNext | null
  /** Im Arbeitsordner der Ordner des Repos mit „/“ davor (für Pfade in Prompts), sonst leer. */
  prefix?: string
  /** Reiter „Abläufe“: Liste aus leno, was gewählt ist, und die Aktionen dazu. */
  flows?: FlowsApi
  /** Wechselt zu einem anderen Reiter (key wie in TABS), z. B. von der Kennzahl „Eingang“. */
  openTab?: (key: string) => void
}

/** Was der Reiter „Abläufe“ lesen und tun kann. Den Prompt setzt nur leno zusammen. */
export interface FlowsApi {
  data: WorkflowsState
  builder: Builder
  /** Ablauf wählen; Felder bekommen ihre Vorauswahl. */
  choose: (name: string) => void
  /** Zu einem Schritt gehen; die Vorschau fragt leno nach dem Prompt. */
  setStep: (n: number) => void
  setValue: (field: string, value: string) => void
  /** Wert eines Felds mit mehreren Möglichkeiten an- oder abwählen. */
  toggleValue: (field: string, value: string) => void
  toggleSkill: (name: string) => void
  addSkill: (name: string) => void
  toggleObject: (path: string) => void
  addObject: (path: string) => void
  /** Legt den Prompt der Vorschau ins Eingabefeld, ohne abzuschicken. */
  fill: () => void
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
