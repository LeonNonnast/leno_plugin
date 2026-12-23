# Winterschnee

Effekt zum Skill [ui-delight](../SKILL.md); die gemeinsamen Regeln gelten.

## Zeitfenster

1. Dezember bis letzter Februartag, in Schaltjahren also bis 29. Februar. Weil nur ganze Monate zählen, braucht es keine Schaltjahrrechnung:

```js
export const inSnowSeason = (date) => {
  const month = date.getMonth() + 1;
  return month === 12 || month <= 2;
};
```

Grenztests (`node --test`, Monate zählen in `Date` ab 0):

```js
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { inSnowSeason } from './snow.js';

test('Schneefenster', () => {
  assert.equal(inSnowSeason(new Date(2026, 10, 30, 23, 59)), false); // 30.11.
  assert.equal(inSnowSeason(new Date(2026, 11, 1)), true);
  assert.equal(inSnowSeason(new Date(2026, 11, 31)), true);
  assert.equal(inSnowSeason(new Date(2027, 0, 1)), true);
  assert.equal(inSnowSeason(new Date(2027, 1, 28, 23, 59)), true);
  assert.equal(inSnowSeason(new Date(2028, 1, 29)), true);
  assert.equal(inSnowSeason(new Date(2027, 2, 1)), false);
});
```

## Aussehen und Verhalten

Kleine runde Punkte (Radius 1 bis 2,8 px), halbdurchsichtig weiß, fallen langsam mit leichtem Pendeln. Nur auf dunklem oder schwarzem Hintergrund und nur im dunklen Theme. Die Menge wächst mit der Fläche, höchstens 160.

## Umsetzung

`snow.js`, ohne Abhängigkeiten. Voraussetzung für die Ebene (`z-index: -1`) steht im Skill.

```js
export const inSnowSeason = (date) => {
  const month = date.getMonth() + 1;
  return month === 12 || month <= 2;
};

export function startSnow({
  isDarkTheme,                        // () => boolean
  onThemeChange = () => () => {},     // (callback) => unsubscribe
  isEnabled = () => true,             // Schalter „Effekte“
  now = () => new Date(),
  host = document.body,
}) {
  const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');
  const canvas = document.createElement('canvas');
  canvas.setAttribute('aria-hidden', 'true');
  canvas.style.cssText =
    'position:fixed;inset:0;width:100%;height:100%;z-index:-1;pointer-events:none';
  const ctx = canvas.getContext('2d');
  let flakes = [], frame = 0, last = 0, width = 0, height = 0, ratio = 0;
  let stopped = false;

  const newFlake = (y) => ({
    x: Math.random() * width,
    y,
    r: 1 + Math.random() * 1.8,
    speed: 18 + Math.random() * 30,   // px je Sekunde
    phase: Math.random() * Math.PI * 2,
  });

  function resize() {
    ratio = window.devicePixelRatio || 1;
    width = canvas.clientWidth;
    height = canvas.clientHeight;
    canvas.width = Math.round(width * ratio);
    canvas.height = Math.round(height * ratio);
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    const count = Math.min(160, Math.round((width * height) / 12000));
    flakes = Array.from({ length: count }, () => newFlake(Math.random() * height));
  }

  function draw(time) {
    if ((window.devicePixelRatio || 1) !== ratio) resize();
    const seconds = Math.min((time - last) / 1000, 0.05); // keine Sprünge nach Pausen
    last = time;
    ctx.clearRect(0, 0, width, height);
    ctx.fillStyle = 'rgba(255, 255, 255, 0.55)';
    flakes.forEach((flake, i) => {
      flake.y += flake.speed * seconds;
      flake.x += Math.sin(time / 1500 + flake.phase) * 8 * seconds;
      if (flake.y > height + flake.r) flakes[i] = newFlake(-flake.r);
      ctx.beginPath();
      ctx.arc(flake.x, flake.y, flake.r, 0, Math.PI * 2);
      ctx.fill();
    });
    frame = requestAnimationFrame(draw);
  }

  function pause() {
    cancelAnimationFrame(frame);
    frame = 0;
  }

  // Einzige Stelle, die entscheidet, ob es schneit.
  function sync() {
    if (stopped) return;
    const active =
      inSnowSeason(now()) && isDarkTheme() && isEnabled() && !reducedMotion.matches;
    if (!active) {
      pause();
      canvas.remove();
      return;
    }
    if (!canvas.isConnected) {
      host.prepend(canvas);
      resize();
    }
    if (document.hidden) {
      pause();
    } else if (!frame) {
      last = performance.now();
      frame = requestAnimationFrame(draw);
    }
  }

  const onResize = () => canvas.isConnected && resize();
  window.addEventListener('resize', onResize);
  document.addEventListener('visibilitychange', sync);
  reducedMotion.addEventListener('change', sync);
  const unsubscribe = onThemeChange(sync);
  const timer = setInterval(sync, 60 * 60 * 1000); // Saisonende in lang offenen Tabs
  sync();

  return {
    sync, // aufrufen, wenn der Schalter „Effekte“ wechselt
    stop() {
      stopped = true;
      pause();
      canvas.remove();
      clearInterval(timer);
      unsubscribe();
      window.removeEventListener('resize', onResize);
      document.removeEventListener('visibilitychange', sync);
      reducedMotion.removeEventListener('change', sync);
    },
  };
}
```

Einbinden, hier mit einer Klasse `dark` am Wurzelelement als Beispiel für die Theme-Erkennung:

```js
const root = document.documentElement;
const snow = startSnow({
  isDarkTheme: () => root.classList.contains('dark'),
  onThemeChange: (callback) => {
    const observer = new MutationObserver(callback);
    observer.observe(root, { attributes: true, attributeFilter: ['class'] });
    return () => observer.disconnect();
  },
});
// beim Abbau der Ansicht: snow.stop();
```

## Prüfen

- Dunkles Theme, Datum im Fenster (`now: () => new Date(2027, 0, 15)`): Es schneit hinter Text und Schaltflächen.
- Wechsel ins helle Theme, reduzierte Bewegung oder Schalter aus: kein Canvas im DOM.
- Tab wechseln und zurück: keine Häufung, keine Sprünge.
