---
id: I-0041
type: bugfix           # feature | bugfix | refactoring | docs | patch
title: 'Modulpfad der CLI auf das Repo leno_plugin umstellen'
status: review
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: go.mod, Importe und README nennen den Modulpfad des vorhandenen Repos
    duties: [test, changelog, docs:cli/README.md]
    covers: []
    status: done
---

## Bezug und Änderung
`cli/go.mod` nannte `github.com/LeonNonnast/my-plugins/cli`; dieses Repo gibt es nicht, deshalb ließ sich `leno` nicht aus dem Modul installieren (Voraussetzung für Cloud-Umgebungen). Neu: `github.com/LeonNonnast/leno_plugin/cli`. Prüfung: Build und Tests der CLI.

## Offene Arbeitsfragen
`go install …@latest` wird erst nach Merge und einem Tag `cli/vX.Y.Z` möglich; beides ist nicht Teil dieses Stands.
