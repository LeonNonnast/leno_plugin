import copy
import io
import json
import struct
import subprocess
import sys
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / 'skills' / 'alexa-plus-mcp'
VALIDATE = SKILL / 'scripts' / 'validate_addon.py'
CHECK = SKILL / 'scripts' / 'check_mcp_server.py'
TEMPLATE = SKILL / 'references' / 'addon.template.json'
EXAMPLE = Path(__file__).resolve().parent / 'fixtures' / 'addon-example.json'
sys.path.insert(0, str(VALIDATE.parent))
import check_mcp_server  # noqa: E402
import validate_addon  # noqa: E402


def run(*args):
    return subprocess.run([sys.executable, *map(str, args)], capture_output=True, text=True)


class ValidateAddon(unittest.TestCase):
    def setUp(self):
        self.example = json.loads(EXAMPLE.read_text(encoding='utf-8'))

    def locale(self, data):
        return data['storeListing']['locales']['en-US']

    def errors(self, data):
        return validate_addon.check(data).errors

    def test_template_is_valid_with_warnings(self):
        result = run(VALIDATE, TEMPLATE)
        self.assertEqual(result.returncode, 0, result.stdout)
        self.assertIn('Platzhalter nicht ausgefüllt', result.stdout)
        self.assertIn('Platzhalter example.com', result.stdout)

    def test_example_is_valid_without_warnings(self):
        result = run(VALIDATE, EXAMPLE)
        self.assertEqual(result.returncode, 0, result.stdout)
        self.assertEqual(validate_addon.check(self.example).warnings, [])

    def test_broken_example_fails(self):
        data = copy.deepcopy(self.example)
        self.locale(data)['name']['value'] = 'n' * 31
        broken = EXAMPLE.parent / 'addon-broken.tmp.json'
        broken.write_text(json.dumps(data), encoding='utf-8')
        try:
            result = run(VALIDATE, broken)
        finally:
            broken.unlink()
        self.assertEqual(result.returncode, 1)
        self.assertIn('name.value: 31 Zeichen > 30', result.stdout)

    def test_usage_missing_file_and_invalid_json(self):
        self.assertEqual(run(VALIDATE).returncode, 2)
        self.assertEqual(run(VALIDATE, 'fehlt.json').returncode, 2)
        self.assertEqual(run(VALIDATE, ROOT / 'README.md').returncode, 2)

    def test_rules(self):
        cases = [
            (lambda d: d.update(manifestVersion='2.0'), 'manifestVersion'),
            (lambda d: d['storeListing'].update(distributionCountries=['usa']), 'distributionCountries'),
            (lambda d: self.locale(d).update(shortDescription='s' * 124), 'shortDescription: 124 Zeichen'),
            (lambda d: self.locale(d).update(fullDescription='f' * 4001), 'fullDescription: 4001 Zeichen'),
            (lambda d: self.locale(d).update(examplePhrases=['a', 'b']), 'examplePhrases: 3 bis 4'),
            (lambda d: self.locale(d).update(examplePhrases=['a', 'b', 'c', 'd', 'e']), 'examplePhrases: 3 bis 4'),
            (lambda d: self.locale(d)['examplePhrases'].__setitem__(0, 'p' * 201), 'examplePhrases[0]: 201'),
            (lambda d: self.locale(d)['privacyAndCompliance'].update(privacyPolicyUrl='http://x.test/p'), 'HTTPS-URL'),
            (lambda d: self.locale(d)['mediaAssets']['icons']['light'].pop(), "fehlend ['241x241']"),
            (lambda d: self.locale(d)['mediaAssets']['icons'].update(dark=[{'size': '72x72', 'uri': 'https://a.test/i.png'}]),
             'icons.dark'),
            (lambda d: self.locale(d)['mediaAssets']['icons']['light'][0].update(uri='https://a.test/i.gif'), 'Format'),
            (lambda d: self.locale(d)['mediaAssets'].update(carouselImages=[]), 'mindestens ein Bild'),
            (lambda d: self.locale(d)['mediaAssets']['carouselImages'][0].update(size='900x600'), 'size muss 600x900'),
            (lambda d: self.locale(d)['mediaAssets']['carouselImages'][0].update(altText='a' * 251), 'altText: 251'),
            (lambda d: self.locale(d)['mediaAssets'].update(
                bannerImages=[{'uri': 'https://a.test/b.png', 'size': '600x300'}]), 'size muss 1200x600'),
            (lambda d: d.update(integrations=[]), 'type "MCP" fehlt'),
            (lambda d: d['integrations'][0]['config']['endpoints']['default'].update(type='HTTP'), 'muss "HTTPS"'),
        ]
        for change, expected in cases:
            with self.subTest(expected=expected):
                data = copy.deepcopy(self.example)
                change(data)
                self.assertTrue(any(expected in e for e in self.errors(data)), self.errors(data))

    def test_wrong_types_are_findings_not_crashes(self):
        for change in (lambda d: d.update(storeListing='x'),
                       lambda d: d['storeListing'].update(locales=['en-US'], distributionCountries='US'),
                       lambda d: self.locale(d).update(name='x', examplePhrases='abc', mediaAssets=[]),
                       lambda d: self.locale(d)['name'].update(spokenForm='x'),
                       lambda d: d['integrations'][0].update(config='x')):
            data = copy.deepcopy(self.example)
            change(data)
            self.assertTrue(self.errors(data))

    def test_image_url_without_extension_warns(self):
        data = copy.deepcopy(self.example)
        self.locale(data)['mediaAssets']['carouselImages'][0]['uri'] = 'https://cdn.test/img?id=1'
        result = validate_addon.check(data)
        self.assertEqual(result.errors, [])
        self.assertTrue(any('ohne Bildendung' in w for w in result.warnings))

    def test_default_locale_marker_warns(self):
        data = copy.deepcopy(self.example)
        del self.locale(data)['default']
        self.assertTrue(any('default' in w for w in validate_addon.check(data).warnings))

    def test_unknown_option_is_usage_error(self):
        self.assertEqual(run(VALIDATE, EXAMPLE, '--fetchh').returncode, 2)

    def test_image_sizes_from_headers(self):
        png = b'\x89PNG\r\n\x1a\n' + struct.pack('>I', 13) + b'IHDR' + struct.pack('>II', 600, 900) + b'\x08\x06\x00\x00\x00'
        self.assertEqual(validate_addon.image_size(png), (600, 900))
        jpeg = (b'\xff\xd8' + b'\xff\xe0' + struct.pack('>H', 16) + b'JFIF\x00' + b'\x00' * 9
                + b'\xff\xc0' + struct.pack('>HBHH', 17, 8, 72, 64) + b'\x03' + b'\x00' * 9)
        self.assertEqual(validate_addon.image_size(jpeg), (64, 72))
        vp8x = b'RIFF' + b'\x00' * 4 + b'WEBP' + b'VP8X' + b'\x0a\x00\x00\x00' + b'\x00' * 4 \
            + (1199).to_bytes(3, 'little') + (599).to_bytes(3, 'little')
        self.assertEqual(validate_addon.image_size(vp8x), (1200, 600))
        bits = (241 - 1) | ((241 - 1) << 14)
        vp8l = b'RIFF' + b'\x00' * 4 + b'WEBP' + b'VP8L' + b'\x00' * 4 + b'\x2f' + bits.to_bytes(4, 'little')
        self.assertEqual(validate_addon.image_size(vp8l), (241, 241))
        self.assertIsNone(validate_addon.image_size(b'GIF89a'))


class _Handler(BaseHTTPRequestHandler):
    alexa_ready = True
    issuer_path = ''

    def log_message(self, *args):
        pass

    def _json(self, doc):
        body = json.dumps(doc).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        self.rfile.read(int(self.headers.get('Content-Length', 0)))
        self.send_response(401)
        if not self.alexa_ready:
            self.send_header('WWW-Authenticate', 'Bearer resource_metadata="x"')
        self.send_header('Content-Length', '0')
        self.end_headers()

    def do_GET(self):
        base = f'http://{self.headers["Host"]}'
        if self.path == '/.well-known/oauth-protected-resource/mcp':
            self._json({'resource': base + '/mcp', 'authorization_servers': [base + self.issuer_path]})
        elif self.path == '/.well-known/oauth-authorization-server' + self.issuer_path:
            methods = ['S256'] if self.alexa_ready else ['plain']
            self._json({'issuer': base, 'code_challenge_methods_supported': methods,
                        'registration_endpoint': base + '/register'})
        else:
            self.send_response(404)
            self.send_header('Content-Length', '0')
            self.end_headers()


class CheckMcpServer(unittest.TestCase):
    def serve(self, ready, issuer_path=''):
        handler = type('Handler', (_Handler,), {'alexa_ready': ready, 'issuer_path': issuer_path})
        server = HTTPServer(('127.0.0.1', 0), handler)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        return f'http://127.0.0.1:{server.server_port}/mcp'

    def test_ready_server_passes(self):
        out = io.StringIO()
        self.assertTrue(check_mcp_server.check(self.serve(True), runs=2, out=out), out.getvalue())
        text = out.getvalue()
        self.assertIn('kein WWW-Authenticate', text)
        self.assertIn('enthält S256', text)
        self.assertIn('registration_endpoint (DCR)', text)

    def test_issuer_with_path_uses_rfc8414_location(self):
        out = io.StringIO()
        self.assertTrue(check_mcp_server.check(self.serve(True, '/realms/demo'), runs=1, out=out), out.getvalue())
        self.assertIn('/.well-known/oauth-authorization-server/realms/demo', out.getvalue())

    def test_claude_style_server_fails(self):
        out = io.StringIO()
        self.assertFalse(check_mcp_server.check(self.serve(False), runs=1, out=out))
        text = out.getvalue()
        self.assertIn('Header WWW-Authenticate vorhanden', text)
        self.assertIn('ohne S256', text)

    def test_usage(self):
        self.assertEqual(run(CHECK).returncode, 2)
        self.assertEqual(run(CHECK, 'keine-url').returncode, 2)
        self.assertEqual(run(CHECK, 'https://a.test/mcp', '--token-env', 'LENO_TEST_UNSET_TOKEN').returncode, 2)


if __name__ == '__main__':
    unittest.main()
