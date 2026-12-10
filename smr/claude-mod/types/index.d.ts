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

/** Ein Eintrag im Reiter „Eingang“ (Feature inbox), aufbereitet aus einem Objekt vom Typ `note`. */
export type InboxRow = {
  key: string
  /** Kennung, z. B. N-0003. */
  id: string
  /** Art, Herkunft und Bezug in Alltagssprache, z. B. „Feedback · Agent · zu leno validate“. */
  head: string
  /** Text des Eintrags auf einer Zeile. */
  text: string
  /** Ergebnis bzw. Grund fürs Verwerfen; leer bei neuen Einträgen. */
  result: string
  target?: Target
}

/** Einträge eines Status, neue zuerst. */
export type InboxGroup = { key: string; title: string; rows: InboxRow[] }

/** Inhalt des Reiters „Eingang“; `isKnown` ist false, wenn leno den Eingang noch nicht ausliest. */
export type Inbox = { isKnown: boolean; fresh: number; groups: InboxGroup[] }

/**
 * Nächster Schritt für neue, noch nicht committete Einträge im Eingang aus `leno note next --json`
 * (Feature inbox, AC-13): Kennungen, Schritt in einer Zeile und, ohne aktiven Intent, die
 * Commit-Anweisung für den Knopf. null im Zustand heißt: nichts anstehend oder leno kennt es nicht.
 */
export type InboxNext = { ids: string[]; text: string; instruction?: string }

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
  /** Reiter „Eingang“: Einträge nach Status. */
  inbox?: Inbox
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

/** Ein Punkt eines Changelog-Eintrags. */
export type ChangelogItem = { key: string; text: string; section: string; target?: Target }

/** Ein Eintrag des Changelogs (`##`-Abschnitt), neueste oben. */
export type ChangelogEntry = { key: string; title: string; items: ChangelogItem[]; target?: Target }

/** Ein Commit mit Kennung und erster Zeile. */
export type ChangelogCommit = { hash: string; subject: string }

/** Commits eines Intents, die noch nicht im Changelog stehen; `intent` leer heißt „ohne Intent“. */
export type ChangelogGroup = {
  key: string
  intent: string
  title: string
  /** false: Den Intent gibt es nicht (mehr). */
  isKnown: boolean
  status: string
  count: number
  commits: ChangelogCommit[]
  /** Intent-Datei als Verweis im Prompt. */
  target?: Target
}

/** Was `leno changelog --json` geliefert hat (Vertrag leno.changelog/1). */
export type ChangelogData = {
  /** Changelog-Datei relativ zum Repo. */
  path: string
  exists: boolean
  since: ChangelogCommit | null
  count: number
  isLimited: boolean
  groups: ChangelogGroup[]
  notes: string[]
  entries: ChangelogEntry[]
  findings: { key: string; text: string; target?: Target }[]
}

/** Was der Reiter „Changelog“ zuletzt gelesen hat; beides, wenn ein späteres Lesen fehlschlug. */
export type ChangelogState = { data?: ChangelogData; problem?: string }

/** Ein Feld eines Ablaufs aus `leno workflows --json` (leno.workflows/1), geprüft. */
export type WorkflowField = {
  name: string
  label: string
  kind: 'line' | 'text' | 'choice' | 'feature' | 'intent' | 'task' | 'note' | 'execution' | 'branch'
  /** Schritt im Reiter „Abläufe“. */
  step: 'select' | 'kind' | 'execution' | 'finish'
  isRequired: boolean
  isMultiple: boolean
  default: string
  /** Möglichkeiten (choice, execution, Auswahl aus leno). */
  options: { value: string; label: string }[]
  /** Warum eine Auswahl aus leno leer ist (z. B. keine offenen Tasks). */
  hint: string
}

/** Ein Ablauf des Workflow-Builders. */
export type Workflow = {
  name: string
  title: string
  description: string
  /** Repo-eigener Ablauf (sonst aus dem Leno Guide). */
  isOwn: boolean
  path: string
  /** Setzt etwas um: Abschluss-Standard im Prompt. */
  isImplementing: boolean
  fields: WorkflowField[]
  skills: string[]
  objects: string[]
}

/** Ein verfügbarer Skill aus `leno skills --json`. */
export type SkillInfo = { name: string; description: string; from: string }

/** Reiter „Abläufe“: die Liste aus leno oder der Grund, warum es keine gibt. */
export type WorkflowsState = {
  list?: Workflow[]
  skills?: SkillInfo[]
  /** Prüfmeldungen zu repo-eigenen Abläufen, mit Datei und Zeile. */
  findings: string[]
  problem?: string
}

/** Ein Skill oder eine Datei im Kontext, an- oder abgewählt. */
export type Pick = { name: string; isOn: boolean }

/** Vorschau: der Prompt aus `leno workflow render` mit Hinweisen, oder die Meldung von leno. */
/** Vorschau; `request` kennzeichnet den Lauf von `leno workflow render`, der sie füllen darf. */
export type Preview = { prompt?: string; notes: string[]; problem?: string; isLoading?: boolean; request?: number }

/** Was im Reiter „Abläufe“ gerade gewählt ist. */
export type Builder = {
  /** Name des Ablaufs; leer, solange keiner gewählt ist. */
  name: string
  /** Schritt (Index in den Schritten des Ablaufs). */
  step: number
  values: Record<string, string>
  /** Kontext; null heißt: wie der Ablauf ihn vorauswählt. */
  skills: Pick[] | null
  objects: Pick[] | null
  preview?: Preview
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': {
      loaded: Shaped<Loaded | null>
      files: Shaped<FilesState | null>
      place: Shaped<Place | null>
      workspace: Shaped<WorkspaceState | null>
      changelog: Shaped<ChangelogState | null>
      /** Reiter „Eingang“: nächster Schritt für noch nicht committete Einträge. */
      inboxNext: Shaped<InboxNext | null>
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
      /** Reiter „Abläufe“: Liste aus leno und was gerade gewählt ist. */
      workflows: Shaped<WorkflowsState | null>
      builder: Shaped<Builder>
    }
  }
}
