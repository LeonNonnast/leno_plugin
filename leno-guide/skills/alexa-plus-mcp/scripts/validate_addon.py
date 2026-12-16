#!/usr/bin/env python3
"""Prüft addon.json eines Alexa+-Add-ons gegen die Feldregeln des MCP QuickStart.

Aufruf: python3 validate_addon.py <addon.json> [--fetch]

--fetch lädt jedes Bild und vergleicht die echten Maße (PNG, JPEG, WebP) mit `size`.
Platzhalter wie `<Name …>` und `example.com` melden Warnungen.

Exit-Code 0: keine Fehler (Warnungen möglich); 1: Fehler; 2: Aufruf falsch oder Datei
fehlt bzw. ist kein JSON. Nur Python-Standardbibliothek, ab Python 3.9.
"""
import json
import re
import struct
import sys
import urllib.error
import urllib.request
from pathlib import Path

ICON_SIZES = {'72x72', '64x64', '88x88', '126x126', '180x180', '241x241'}
IMG_EXT = re.compile(r'\.(png|jpe?g|webp)(\?.*)?$', re.I)
OTHER_EXT = re.compile(r'/[^/?#]+\.[A-Za-z0-9]{2,5}(\?.*)?$')
PLACEHOLDER = re.compile(r'<[^<>]+>')


class Result:
    def __init__(self):
        self.errors, self.warnings, self.images = [], [], []

    def err(self, text):
        self.errors.append(text)

    def warn(self, text):
        self.warnings.append(text)


def _obj(value):
    """Objekt oder leeres Objekt, damit falsche Typen zu Befunden statt zu Abstürzen führen."""
    return value if isinstance(value, dict) else {}


def _list(value):
    return value if isinstance(value, list) else []


def _https(r, url, where):
    if not isinstance(url, str) or not url.startswith('https://'):
        r.err(f'{where}: muss eine HTTPS-URL sein ({url!r})')
        return False
    if re.search(r'//([^/]*\.)?example\.(com|org|net)(/|$)', url):
        r.warn(f'{where}: Platzhalter example.com')
    return True


def _text(r, value, limit, where):
    if not isinstance(value, str) or not value.strip():
        r.err(f'{where}: fehlt oder ist leer')
        return
    if len(value) > limit:
        r.err(f'{where}: {len(value)} Zeichen > {limit}')
    if PLACEHOLDER.search(value):
        r.warn(f'{where}: Platzhalter nicht ausgefüllt')


def _image(r, entry, where, size=None):
    if not isinstance(entry, dict):
        r.err(f'{where}: muss ein Objekt sein')
        return
    uri = entry.get('uri')
    if _https(r, uri, where) and not IMG_EXT.search(uri):
        ext = OTHER_EXT.search(uri)
        if ext:
            r.err(f'{where}: Format muss PNG, JPG, JPEG oder WEBP sein ({uri})')
        else:
            r.warn(f'{where}: URL ohne Bildendung – Format mit --fetch prüfen ({uri})')
    if size and entry.get('size') != size:
        r.err(f'{where}: size muss {size} sein, ist {entry.get("size")!r}')
    alt = entry.get('altText')
    if alt is not None:
        _text(r, alt, 250, f'{where}.altText')
    r.images.append((uri, entry.get('size'), where))


def check(data):
    """Prüft das geladene addon.json und gibt ein Result zurück."""
    r = Result()
    if not isinstance(data, dict):
        r.err('addon.json muss ein Objekt sein')
        return r
    if data.get('manifestVersion') != '1.0':
        r.err('manifestVersion muss "1.0" sein')
    sl = _obj(data.get('storeListing'))
    countries = sl.get('distributionCountries')
    if not isinstance(countries, list) or not countries or not all(isinstance(c, str) and re.fullmatch(r'[A-Z]{2}', c) for c in countries):
        r.err('storeListing.distributionCountries: Liste von Ländercodes nötig, z. B. ["US"]')
    locales = _obj(sl.get('locales'))
    if not locales:
        r.err('storeListing.locales fehlt')
    for loc, entry in locales.items():
        p = f'locales.{loc}'
        entry = _obj(entry)
        if entry.get('default') != 'DEFAULT':
            r.warn(f'{p}.default: laut Doku "DEFAULT"')
        name = _obj(entry.get('name'))
        _text(r, name.get('value'), 30, f'{p}.name.value')
        spoken = name.get('spokenForm')
        if spoken is not None:
            spoken = _obj(spoken)
            if spoken.get('format') != 'ipa':
                r.err(f'{p}.name.spokenForm.format muss "ipa" sein')
            _text(r, spoken.get('value'), 200, f'{p}.name.spokenForm.value')
        _text(r, entry.get('shortDescription'), 123, f'{p}.shortDescription')
        _text(r, entry.get('fullDescription'), 4000, f'{p}.fullDescription')
        phrases = _list(entry.get('examplePhrases'))
        if not 3 <= len(phrases) <= 4:
            r.err(f'{p}.examplePhrases: 3 bis 4 nötig, sind {len(phrases)}')
        for i, phrase in enumerate(phrases):
            _text(r, phrase, 200, f'{p}.examplePhrases[{i}]')
        pc = _obj(entry.get('privacyAndCompliance'))
        for key in ('privacyPolicyUrl', 'termsOfUseUrl'):
            _https(r, pc.get(key), f'{p}.privacyAndCompliance.{key}')
        media = _obj(entry.get('mediaAssets'))
        icons = _obj(media.get('icons'))
        for theme, required in (('light', True), ('dark', False)):
            items = _list(icons.get(theme))
            if not items and not required:
                continue
            sizes = [i.get('size') for i in items if isinstance(i, dict)]
            if set(sizes) != ICON_SIZES or len(items) != 6:
                missing = sorted(ICON_SIZES - set(sizes))
                extra = sorted(s for s in set(sizes) - ICON_SIZES if s)
                r.err(f'{p}.mediaAssets.icons.{theme}: genau die sechs Größen nötig, fehlend {missing}, zu viel {extra}')
            for i, item in enumerate(items):
                _image(r, item, f'{p}.mediaAssets.icons.{theme}[{i}]')
        carousel = _list(media.get('carouselImages'))
        if not carousel:
            r.err(f'{p}.mediaAssets.carouselImages: mindestens ein Bild (600x900) nötig')
        for i, item in enumerate(carousel):
            _image(r, item, f'{p}.mediaAssets.carouselImages[{i}]', '600x900')
        for i, item in enumerate(_list(media.get('bannerImages'))):
            _image(r, item, f'{p}.mediaAssets.bannerImages[{i}]', '1200x600')
    integrations = _list(data.get('integrations'))
    if not any(isinstance(x, dict) and x.get('type') == 'MCP' for x in integrations):
        r.err('integrations: Eintrag mit type "MCP" fehlt')
    for i, item in enumerate(integrations):
        if not isinstance(item, dict):
            r.err(f'integrations[{i}]: muss ein Objekt sein')
            continue
        endpoint = _obj(_obj(_obj(item.get('config')).get('endpoints')).get('default'))
        if endpoint.get('type') != 'HTTPS':
            r.err(f'integrations[{i}].config.endpoints.default.type muss "HTTPS" sein')
        _https(r, endpoint.get('uri'), f'integrations[{i}].config.endpoints.default.uri')
    return r


def image_size(data):
    """Breite und Höhe aus dem Kopf eines PNG-, JPEG- oder WebP-Bilds, sonst None."""
    if data[:8] == b'\x89PNG\r\n\x1a\n' and data[12:16] == b'IHDR':
        return struct.unpack('>II', data[16:24])
    if data[:2] == b'\xff\xd8':
        i = 2
        while i + 9 < len(data):
            if data[i] != 0xFF:
                i += 1
                continue
            marker = data[i + 1]
            if marker in (0xD8, 0x01) or 0xD0 <= marker <= 0xD7 or marker == 0xFF:
                i += 1 if marker == 0xFF else 2
                continue
            length = struct.unpack('>H', data[i + 2:i + 4])[0]
            if 0xC0 <= marker <= 0xCF and marker not in (0xC4, 0xC8, 0xCC):
                h, w = struct.unpack('>HH', data[i + 5:i + 9])
                return w, h
            i += 2 + length
        return None
    if data[:4] == b'RIFF' and data[8:12] == b'WEBP':
        chunk = data[12:16]
        if chunk == b'VP8X':
            w = int.from_bytes(data[24:27], 'little') + 1
            h = int.from_bytes(data[27:30], 'little') + 1
            return w, h
        if chunk == b'VP8 ' and data[23:26] == b'\x9d\x01\x2a':
            w, h = struct.unpack('<HH', data[26:30])
            return w & 0x3FFF, h & 0x3FFF
        if chunk == b'VP8L' and data[20] == 0x2F:
            b = int.from_bytes(data[21:25], 'little')
            return (b & 0x3FFF) + 1, ((b >> 14) & 0x3FFF) + 1
    return None


def fetch_images(r, timeout=15):
    for uri, size, where in r.images:
        if not isinstance(uri, str) or not uri.startswith('https://'):
            continue
        try:
            req = urllib.request.Request(uri, headers={'User-Agent': 'addon-validator'})
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                data = resp.read(1 << 20)
        except Exception as exc:  # noqa: BLE001 – jede Ursache ist ein Befund
            if isinstance(exc, urllib.error.HTTPError):
                exc.close()
            r.err(f'{where}: nicht abrufbar ({exc})')
            continue
        dims = image_size(data)
        if dims is None:
            r.warn(f'{where}: Bildmaße nicht lesbar')
        elif size and f'{dims[0]}x{dims[1]}' != size:
            r.err(f'{where}: Bild ist {dims[0]}x{dims[1]}, angegeben {size}')


def main(argv):
    paths = [a for a in argv if not a.startswith('--')]
    if len(paths) != 1 or any(a.startswith('--') and a != '--fetch' for a in argv):
        print(__doc__.strip())
        return 2
    path = Path(paths[0])
    try:
        data = json.loads(path.read_text(encoding='utf-8'))
    except FileNotFoundError:
        print(f'Datei fehlt: {path}')
        return 2
    except json.JSONDecodeError as exc:
        print(f'Kein gültiges JSON: {path}: {exc}')
        return 2
    r = check(data)
    if '--fetch' in argv:
        fetch_images(r)
    for w in r.warnings:
        print('WARNUNG', w)
    for e in r.errors:
        print('FEHLER ', e)
    print('OK – addon.json ist gültig.' if not r.errors else f'{len(r.errors)} Fehler.')
    return 1 if r.errors else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
