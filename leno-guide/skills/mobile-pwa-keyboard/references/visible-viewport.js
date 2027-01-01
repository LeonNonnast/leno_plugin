// Sichtbarer Bereich über der Bildschirmtastatur, ohne Framework.
// Startwert: mehr als Browserleisten brauchen, weniger als übliche Tastaturen; Querformat auf kleinen Geräten ungeprüft.
// Grenzen: Wird das Fenster bei fokussiertem Feld kleiner (geteilter Bildschirm) oder nach dem Drehen
// die Tastatur geschlossen, kann keyboard kurz falsch sein. Nur bei (pointer: coarse) verwenden.
export const KEYBOARD_MIN = 150

const TEXT_TYPES = ['text', 'search', 'email', 'url', 'tel', 'password', 'number']
export const isTextEntry = (el) =>
  (el instanceof HTMLTextAreaElement && !el.readOnly && !el.disabled) ||
  (el instanceof HTMLInputElement && TEXT_TYPES.includes(el.type) && !el.readOnly && !el.disabled) ||
  (el instanceof HTMLElement && el.isContentEditable)

/** Ruft onChange({ top, height, keyboard }) auf. Liefert die Funktion zum Abmelden. */
export function watchVisibleViewport(onChange) {
  const vv = window.visualViewport
  if (!vv) return () => {}
  let full = 0
  let covered = 0
  let width = document.documentElement.clientWidth
  const update = () => {
    // Mal Zoom: Aufziehen mit zwei Fingern verkleinert den Bereich auch ohne Tastatur.
    const height = vv.height * vv.scale
    const typing = isTextEntry(document.activeElement)
    const nextWidth = document.documentElement.clientWidth
    // Gedreht: die alte volle Höhe gilt nicht mehr, eine offene Tastatur bleibt offen.
    if (nextWidth !== width) full = covered > KEYBOARD_MIN ? height + covered : 0
    width = nextWidth
    // innerHeight, wenn nur der sichtbare Bereich schrumpft; die größte gesehene Höhe, wenn das Fenster mitschrumpft.
    const now = Math.max(height, window.innerHeight)
    full = typing ? Math.max(full, now) : now
    covered = full - height
    onChange({ top: Math.max(0, vv.offsetTop), height: vv.height, keyboard: typing && covered > KEYBOARD_MIN })
  }
  // Ohne focusout bliebe keyboard wahr, wenn der Bereich nach dem Schließen hängen bleibt. Verzögert,
  // damit der Wechsel von Feld zu Feld nicht flackert.
  let timer
  const left = () => { clearTimeout(timer); timer = setTimeout(update) }
  update()
  const targets = [[vv, 'resize', update], [vv, 'scroll', update], [document, 'focusin', update], [document, 'focusout', left]]
  for (const [target, type, run] of targets) target.addEventListener(type, run)
  return () => {
    clearTimeout(timer)
    for (const [target, type, run] of targets) target.removeEventListener(type, run)
  }
}
