/** Ziel eines Klicks: Datei (relativ zum Repo, geprüft) und Zeile. */
export type Target = { path: string; line: number }

export type Row = {
  key: string
  text: string
  note?: string
  tone?: 'normal' | 'dim' | 'warning' | 'success'
  indent?: number
  target?: Target
}

export type Group = { key: string; title: string; rows: Row[] }

export type Kpi = { key: string; label: string; value: number }

/** Teil einer Komponente: Unterkomponente (opens), Befehl, Programm oder Paket. */
export type ArchPart = { name: string; part: string; opens?: string; target?: Target }

/** Komponente für den Reiter „Architektur“; key ist component:<ordner>. */
export type ArchComponent = {
  key: string
  name: string
  /** client, cli, plugin, other */
  kind: string
  /** umgebende Komponente (key) oder leer */
  parent: string
  /** Rahmen: ohne eigene Art und ohne Manifest, umfasst nur andere Komponenten (z. B. smr) */
  frame: boolean
  parts: ArchPart[]
  /** Komponenten (key), die diese nutzt */
  uses: string[]
  target?: Target
}

export type Architecture = { components: ArchComponent[] }

/** Fertig aufbereitete Übersicht, wie Mod und VS-Code-Ansicht sie zeigen. */
export type View = {
  isPreview: boolean
  kpis: Kpi[]
  groups: Group[]
  /** Kurzfassung für die Statuszeile. */
  status: string
  /** Komponenten für den Reiter „Architektur“; fehlt, wenn leno keine Komponenten ausliest. */
  architecture?: Architecture
}

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  view?: View
  problem?: string
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': { loaded: Shaped<Loaded | null>; root: string; tab: number; arch: string[] }
  }
}
