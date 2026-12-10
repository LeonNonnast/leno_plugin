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

/** Kennzahl; `labelOne` ist die Einzahl für den Wert 1 (fehlt sie, gilt `label`). */
export type Kpi = { key: string; label: string; labelOne?: string; value: number }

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

/** Ein Teil eines Konzepts auf der Startseite (Idee, Vision, Mission, Strategie). */
export type ConceptPart = {
  key: string
  label: string
  /** Text des Teils, je Zeile; leer, wenn er fehlt. */
  lines: string[]
  /** Kurzer Hinweis, wenn etwas fehlt (statt leerer Fläche). */
  hint?: string
  target?: Target
  /** Weitere Klickziele, z. B. der volle Text von „Problem“, wenn die Idee ihn kürzt. */
  links?: { key: string; label: string; target: Target }[]
}

/** Ein Konzept als aufklappbare Karte der Startseite. */
export type ConceptCard = {
  key: string
  title: string
  /** Ort im Repo (Pfad der Datei). */
  place: string
  parts: ConceptPart[]
  target?: Target
}

/** Startseite aus `leno overview --json`: Kennzahlen und Konzepte in Anzeigereihenfolge. */
export type StartPage = {
  kpis: Kpi[]
  concepts: ConceptCard[]
}

/** Ein Feature mit seinem Fortschritt (Reiter „Arbeit“). */
export type Bar = {
  key: string
  text: string
  /** Abgedeckte Kriterien; null, wenn es keine Kriterien gibt oder der Fortschritt unbekannt ist. */
  covered: number | null
  total: number
  note: string
  target?: Target
}

/**
 * Eine Zeile im Baum des Reiters „Arbeit“ (Feature feature-tree): Feature, Gruppe („Kriterien“,
 * „Fragen und Entscheidungen“, „Tasks“), Kriterium, offene Frage, Entscheidung, Intent, Task, die
 * Gruppe „ohne Feature“ oder die Prüfmeldungen.
 */
export type TreeNode = {
  key: string
  kind: 'feature' | 'none' | 'group' | 'criterion' | 'question' | 'adr' | 'intent' | 'task' | 'findings' | 'finding'
  text: string
  /** Status oder Fortschritt in Alltagssprache. */
  note: string
  /** Feature mit bekanntem Fortschritt: abgedeckte und alle Kriterien (für den Balken). */
  progress?: { covered: number; total: number }
  tone?: 'normal' | 'dim' | 'warning' | 'success'
  target?: Target
  children: TreeNode[]
  /** Beim Öffnen aufgeklappt: Features, Gruppen und Intents, an denen gerade gearbeitet wird. */
  isOpenAtStart: boolean
  /** Erledigt: steht ausgegraut da, der Filter „Offen“ blendet es aus. */
  isDone: boolean
  /** Ein Klick auf den Text klappt Details auf (Entscheidung, Intent, offene Frage). */
  hasDetails?: boolean
  /** Kennung, deren Details `leno show` liefert (Entscheidung, Intent). */
  show?: string
  /** Kennung des ADRs, das „annehmen“ annimmt; nur bei vorgeschlagenen Entscheidungen. */
  accept?: string
}

/** Filter des Reiters „Arbeit“: nur Offenes oder alles. */
export type WorkFilter = 'open' | 'all'

/** Abschnitt der Details aus `leno show` (Vertrag leno.show/1), je Zeile geprüft. */
export type ShowSection = { name: string; lines: string[] }
export type ShowTask = { id: string; title: string; status: string; covers: string[]; duties: string[] }
export type ShowIntent = { branches: string[]; done: number; total: number; tasks: ShowTask[] }
/** Details einer Entscheidung, eines Intents oder eines Features aus `leno show --json`. */
export type ShowDetails = {
  type: string
  id: string
  title: string
  status: string
  target?: Target
  sections: ShowSection[]
  intent?: ShowIntent
}
/** Was der Mod zu einer Kennung weiß: Details, „wird gelesen“ oder warum es keine gibt. */
export type ShowState = { details?: ShowDetails; isLoading?: boolean; isMissing?: boolean; problem?: string }

/** Inhalt des Reiters „Arbeit“. */
export type Work = { tree: TreeNode[] }

/** Ein Worktree aus `leno worktrees --json` (Vertrag leno.worktrees/1), geprüft. */
export type Worktree = {
  /** Absoluter Ordner; leer, wenn er als Klickziel unzulässig ist. */
  path: string
  /** leno hat einen Ordner geliefert, er taugt aber nicht als Klickziel (z. B. Leerzeichen). */
  isPathRejected: boolean
  name: string
  isMain: boolean
  isMissing: boolean
  branch: string | null
  ahead: number | null
  behind: number | null
  changedFiles: number | null
  lastCommit: { subject: string; time: string } | null
  state: 'active' | 'dormant' | 'done'
  reason: string
}

export type WorktreeList = {
  base: string
  baseFound: boolean
  worktrees: Worktree[]
  findings: string[]
}

/** Reiter „Worktrees“: die Liste oder der Grund, warum es keine gibt. */
export type Worktrees = {
  list?: WorktreeList
  problem?: string
}

/** Ein Repo eines Arbeitsordners aus `leno overview --workspace --json` (leno.workspace/1), geprüft. */
export type RepoEntry = {
  name: string
  /** Ordner relativ zum Arbeitsordner, Wert der Auswahl; leer, wenn das Repo nicht wählbar ist. */
  path: string
  kpis: Kpi[]
  /** Warum es keine Übersicht gibt; sonst leer. */
  problem: string
  /** Name des Repos, zu dem dieser Ordner als weiterer Worktree gehört; dann nicht in der Summe. Sonst leer. */
  worktreeOf: string
}

/** Ein Arbeitsordner mit seinen Repos und der Summe der Kennzahlen. */
export type WorkspaceInfo = {
  name: string
  repos: RepoEntry[]
  kpis: Kpi[]
  /** Repos, die in der Summe fehlen. */
  missing: string[]
  /** Hinweis zum ganzen Ordner, z. B. wenn er keine Repos enthält. */
  message: string
}

/**
 * Was der Mod über den Arbeitsordner weiß: Repos, nichts (kein Arbeitsordner) oder ein Hinweis.
 * Beides zugleich, wenn ein späteres Lesen fehlschlug: Dann gilt die zuletzt gelesene Liste weiter.
 */
export type WorkspaceState = { info?: WorkspaceInfo; problem?: string }

/** Wo die Sitzung läuft: Wurzel des Repos oder, ohne Git, der Arbeitsordner. */
export type Place = { root: string; isRepo: boolean }

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  /** Hinweis zu leno selbst, z. B. dass es nicht im PATH liegt; die Daten sind trotzdem da. */
  lenoNote?: string
  /** Bei „alle“ im Arbeitsordner: Es gibt nur die Summe (aus WorkspaceState), keine Ansicht eines Repos. */
  isAll?: boolean
  view?: View
  start?: StartPage
  work?: Work
  problem?: string
  worktrees?: Worktrees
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
    'project-overview': {
      loaded: Shaped<Loaded | null>
      files: Shaped<FilesState | null>
      place: Shaped<Place | null>
      workspace: Shaped<WorkspaceState | null>
      /** Gewähltes Repo (Ordner) im Arbeitsordner; leer heißt „alle“. */
      repo: string
      /** Suche über der Auswahl der Repos. */
      repoSearch: string
      tab: number
      expanded: Record<string, boolean>
      notice: string
      /** Commit-Anweisung nach „annehmen“ ohne aktiven Intent; leer, wenn es keine gibt. */
      instruction: string
      arch: string[]
      /** Filter des Reiters „Arbeit“; gilt, solange der Bereich offen ist. */
      filter: WorkFilter
      /** Details aus `leno show` je Kennung; gelten bis zum nächsten Neuladen. */
      details: Shaped<Record<string, ShowState>>
    }
  }
}
