// Reiter „Dateien“: die geänderten Dateien des Repos aus `leno files --json` (Feature files-view).
// Eine Zeile je Datei mit Zeichen und Pfad; was sich gerade geändert hat, leuchtet kurz auf; ein
// Klick legt einen Verweis ins Eingabefeld. Laden, Neu laden und Aufleuchten steuert register.tsx.

import { fileText } from '../files'
import type { Tab } from './tab'

export const files: Tab = {
  key: 'files',
  label: 'Dateien',
  render: ({ ui, files: s, toChat }) => {
    const { Box, Button, Text } = ui
    if (!s) return <Text dimColor>Lese die geänderten Dateien …</Text>
    if (!s.files) return <Text color="warning" wrap="wrap">{s.problem ?? 'Die geänderten Dateien ließen sich nicht lesen.'}</Text>
    if (!s.isRepo) return <Text dimColor wrap="wrap">Hier gibt es kein Git-Repo. Geänderte Dateien zeigt dieser Reiter nur in einem Repo.</Text>

    const lit = new Set(s.flash)
    const rest = s.count - s.files.length
    return (
      <Box flexDirection="column">
        <Text>
          <Text bold>{String(s.count)}</Text> {s.count === 1 ? 'geänderte Datei' : 'geänderte Dateien'}
        </Text>
        {s.isStale ? (
          <Text key="stale" color="warning" wrap="wrap">{`Stand veraltet. ${s.problem ?? ''}`.trim()}</Text>
        ) : null}
        <Box flexDirection="column" marginTop={1}>
          {s.count === 0 ? <Text dimColor>  keine Änderungen</Text> : null}
          {s.files.map(f => {
            const isLit = lit.has(f.path)
            const line = (
              <Text wrap="truncate-end" bold={isLit} color={isLit ? 'success' : undefined} dimColor={!isLit && f.change === 'deleted'}>
                {`  ${fileText(f)}`}
              </Text>
            )
            return f.isClickable ? (
              <Button key={`file-${f.path}`} plain onPress={() => toChat({ path: f.path, line: 1 })}>
                {line}
              </Button>
            ) : (
              <Box key={`file-${f.path}`}>{line}</Box>
            )
          })}
          {rest > 0 ? <Text dimColor>{`  … und ${rest} weitere`}</Text> : null}
        </Box>
        {s.count > 0 ? <Text dimColor>Klick auf eine Zeile legt einen Verweis ins Eingabefeld.</Text> : null}
      </Box>
    )
  },
}
