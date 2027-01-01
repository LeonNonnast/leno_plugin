// Wischen und langes Drücken für eine Zeile, ohne Framework.
// Dazu gehören selection.css und an der Zeile: touch-action: pan-y pinch-zoom.
// Werte sind erprobte Startwerte, keine Norm.
export const AXIS_LOCK = 12 // px Weg, bevor die Richtung feststeht
export const AXIS_RATIO = 1.5 // so viel stärker waagerecht als senkrecht
export const THRESHOLD = 72 // px, ab hier löst Loslassen aus
export const REACH = 120 // px, weiter folgt die Zeile nicht
export const HOLD_MS = 500
export const HOLD_SLOP = 8 // px, die der Finger beim Halten wandern darf
// Links und Felder behalten Verhalten und Menü des Browsers; data-no-gesture nimmt weitere Teile aus.
const OWN = 'a[href], input, textarea, select, label, [data-no-gesture]'

/**
 * row darf selbst kein Link und kein Feld sein; Knöpfe darin stören nicht.
 * right, left: Aktion beim Wischen; fehlt eine, bewegt sich die Zeile dorthin nicht.
 * menu({ x, y }): langes Drücken oder Rechtsklick an dieser Stelle; dieselben Aktionen müssen auch ohne Geste erreichbar sein.
 * render({ offset, armed }): Zeile verschieben und zeigen, was Loslassen auslöst.
 */
export function rowGestures(row, { right, left, menu, render }) {
  let drag = null
  let timer
  let menuOpened = false
  let swallowClick = false

  const settle = () => {
    clearTimeout(timer)
    drag = null
    row.removeAttribute('data-holding')
    render({ offset: 0, armed: false })
  }
  const openMenu = (at) => {
    if (menuOpened) return
    menuOpened = true
    swallowClick = true
    settle()
    menu(at)
  }
  const travel = (dx) => Math.max(left ? -REACH : 0, Math.min(right ? REACH : 0, dx))

  const on = {
    pointerdown(e) {
      // Ein zweiter Finger heißt Zoomen: laufendes Wischen und Halten abbrechen.
      if (!e.isPrimary) { if (drag) settle(); return }
      swallowClick = false
      menuOpened = false
      if (e.pointerType === 'mouse' || e.target.closest(OWN)) return
      drag = { id: e.pointerId, x: e.clientX, y: e.clientY, axis: null }
      if (!menu) return
      row.setAttribute('data-holding', '')
      const at = { x: e.clientX, y: e.clientY }
      clearTimeout(timer)
      timer = setTimeout(() => openMenu(at), HOLD_MS)
    },
    pointermove(e) {
      if (drag?.id !== e.pointerId) return
      const dx = e.clientX - drag.x
      const dy = e.clientY - drag.y
      const way = Math.max(Math.abs(dx), Math.abs(dy))
      if (way > HOLD_SLOP) { clearTimeout(timer); row.removeAttribute('data-holding') }
      if (!drag.axis && way >= AXIS_LOCK) {
        drag.axis = Math.abs(dx) > Math.abs(dy) * AXIS_RATIO ? 'x' : 'y'
        // Erst jetzt und nur einmal, sonst nimmt die Zeile dem Scrollen den Finger weg.
        if (drag.axis === 'x') row.setPointerCapture(e.pointerId)
      }
      if (drag.axis !== 'x') return
      swallowClick = true
      const offset = travel(dx)
      render({ offset, armed: Math.abs(offset) >= THRESHOLD })
    },
    pointerup(e) {
      if (drag?.id !== e.pointerId) return
      const offset = drag.axis === 'x' ? travel(e.clientX - drag.x) : 0
      settle()
      if (offset >= THRESHOLD) right()
      else if (offset <= -THRESHOLD) left()
    },
    pointercancel(e) {
      if (drag?.id === e.pointerId) settle()
    },
    lostpointercapture(e) {
      // Das Ereignis steigt auch von Kindern auf.
      if (e.target === row && drag?.id === e.pointerId) settle()
    },
    contextmenu(e) {
      // Android schickt es beim langen Drücken, iOS Safari nicht; beides öffnet höchstens einmal.
      if (!menu || e.target.closest(OWN)) return
      e.preventDefault()
      openMenu({ x: e.clientX, y: e.clientY })
    },
    keydown() {
      // Nach langem Drücken kommt nicht immer ein Klick: die Tastatur darf nicht verschluckt werden.
      swallowClick = false
      menuOpened = false
    },
    click(e) {
      // detail ist 0, wenn Tastatur oder Bildschirmleser auslösen.
      if (!swallowClick || e.detail === 0) return
      swallowClick = false
      e.preventDefault()
      e.stopPropagation()
    },
  }
  for (const [type, handler] of Object.entries(on)) row.addEventListener(type, handler, true)
  return () => {
    settle()
    for (const [type, handler] of Object.entries(on)) row.removeEventListener(type, handler, true)
  }
}

/**
 * Das Menü erscheint unter dem Finger, der noch liegt. Der Klick seines Loslassens darf weder
 * einen Eintrag wählen noch das Menü schließen. layer umfasst Menü und Hintergrund.
 */
export function ignoreReleaseClick(layer) {
  let pressed = false
  const down = () => { pressed = true }
  const click = (e) => {
    if (pressed || e.detail === 0) return
    e.preventDefault()
    e.stopPropagation()
  }
  document.addEventListener('pointerdown', down, true)
  layer.addEventListener('click', click, true)
  return () => {
    document.removeEventListener('pointerdown', down, true)
    layer.removeEventListener('click', click, true)
  }
}
