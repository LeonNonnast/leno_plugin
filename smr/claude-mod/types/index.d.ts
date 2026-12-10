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

/** Fertig aufbereitete Übersicht, wie Mod und VS-Code-Ansicht sie zeigen. */
export type View = {
  isPreview: boolean
  kpis: Kpi[]
  groups: Group[]
  /** Kurzfassung für die Statuszeile. */
  status: string
}

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  view?: View
  problem?: string
}

/** Art einer Änderung nach leno.files/1. */
export type FileChange = 'added' | 'modified' | 'deleted' | 'renamed'

/** Eine geänderte Datei im Reiter „Dateien“. */
export type FileRow = {
  /** Pfad relativ zum Repo (nur Anzeige, wenn nicht klickbar). */
  path: string
  /** Alter Pfad bei Umbenennung. */
  from?: string
  change: FileChange
  /** Ein Klick legt einen Verweis ins Eingabefeld (nicht bei gelöschten oder unzulässigen Pfaden). */
  isClickable: boolean
}

/** Was der Reiter „Dateien“ zuletzt gelesen hat. */
export type FilesState = {
  /** Letzte gelesene Liste (höchstens so viele, wie der Mod holt); fehlt, solange keine gelesen wurde. */
  files?: FileRow[]
  /** false: kein Git-Repo. */
  isRepo: boolean
  /** Gesamtzahl der geänderten Dateien. */
  count: number
  /** Grund, warum der letzte Lauf keine Liste brachte. */
  problem?: string
  /** Die Liste stammt aus einem früheren Lauf. */
  isStale: boolean
  /** Pfade, die gerade aufleuchten. */
  flash: string[]
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': { loaded: Shaped<Loaded | null>; files: Shaped<FilesState | null>; root: string; tab: number }
  }
}
