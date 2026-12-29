#!/bin/sh
# Ruft `leno office hook <ereignis> [--agent <name>]` auf. Ohne leno, ohne
# Einrichtung oder bei jedem Fehler: still, Exit 0 – ein Hook blockiert nie.
# Nur der Weck-Hook (wake) meldet sich mit Exit 2 und seiner Zeile auf stderr.
# Nur absolute Pfade: Ein relativer führte zu einem Programm aus dem Repo.
L=$(command -v leno 2>/dev/null)
case $L in /*) ;; *) L= ;; esac
if [ -z "$L" ]; then
  g=${GOPATH%%:*}
  for d in "$GOBIN" "${g:+$g/bin}" "$HOME/go/bin"; do
    case $d in /*) if [ -x "$d/leno" ]; then L="$d/leno"; break; fi ;; esac
  done
fi
[ -n "$L" ] || exit 0

if [ "$1" = wake ]; then
  # Eigener Exit-Code 10: Ein altes leno endet bei unbekanntem Befehl mit 2.
  msg=$("$L" office hook "$@" 2>&1 >/dev/null)
  if [ $? -eq 10 ]; then printf '%s\n' "$msg" >&2; exit 2; fi
  exit 0
fi
"$L" office hook "$@" 2>/dev/null
exit 0
