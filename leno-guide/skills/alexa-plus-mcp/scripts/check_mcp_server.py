#!/usr/bin/env python3
"""Prüft einen Remote-MCP-Server gegen die Anforderungen von Alexa+.

Aufruf: python3 check_mcp_server.py <MCP-URL> [--token-env NAME] [--runs N]

Prüft: 401 ohne Token und ohne Header WWW-Authenticate, Protected Resource Metadata
(RFC 9728), Metadaten des Authorization Servers mit PKCE S256, Latenz von `initialize`
(Ziel unter 500 ms). Ein Token liest das Skript nur aus der Umgebungsvariablen, die
--token-env nennt; es steht nie in der Befehlszeile und wird nie ausgegeben.

Exit-Code 0: alles erfüllt; 1: Abweichungen; 2: Aufruf falsch.
Nur Python-Standardbibliothek, ab Python 3.9.
"""
import json
import os
import sys
import time
import urllib.error
import urllib.request
from urllib.parse import urlsplit

LATENCY_MS = 500
INIT = json.dumps({
    'jsonrpc': '2.0', 'id': 1, 'method': 'initialize',
    'params': {'protocolVersion': '2025-11-25', 'capabilities': {},
               'clientInfo': {'name': 'alexa-check', 'version': '0'}},
}).encode()
HEADERS = {'Content-Type': 'application/json', 'Accept': 'application/json, text/event-stream',
           'User-Agent': 'alexa-plus-mcp-check'}


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


_OPENER = urllib.request.build_opener(_NoRedirect)


def request(url, data=None, headers=None, timeout=10):
    """Gibt (Status, Header, Body) zurück; HTTP-Fehler sind Antworten, keine Ausnahmen."""
    req = urllib.request.Request(url, data=data, headers=headers or {}, method='POST' if data else 'GET')
    try:
        with _OPENER.open(req, timeout=timeout) as resp:
            return resp.status, resp.headers, resp.read()
    except urllib.error.HTTPError as exc:
        with exc:
            return exc.code, exc.headers, exc.read()


def get_json(url):
    try:
        status, _, body = request(url)
    except (urllib.error.URLError, OSError):
        return None
    if status != 200:
        return None
    try:
        doc = json.loads(body)
    except ValueError:
        return None
    return doc if isinstance(doc, dict) else None


class Report:
    def __init__(self, out):
        self.out, self.failed = out, False

    def ok(self, text):
        print(f'  ok     {text}', file=self.out)

    def bad(self, text):
        self.failed = True
        print(f'  FEHLER {text}', file=self.out)

    def info(self, text):
        print(f'  info   {text}', file=self.out)


def check(url, token=None, runs=5, out=sys.stdout):
    """Führt alle Prüfungen aus und gibt True zurück, wenn alles erfüllt ist."""
    rep = Report(out)
    parts = urlsplit(url)
    origin = f'{parts.scheme}://{parts.netloc}'
    path = parts.path.rstrip('/')
    if parts.scheme != 'https':
        rep.info('keine HTTPS-URL – Alexa+ braucht HTTPS; nur für lokale Tests')

    print('1) POST initialize ohne Token', file=out)
    try:
        status, headers, _ = request(url, INIT, HEADERS)
    except (urllib.error.URLError, OSError) as exc:
        rep.bad(f'nicht erreichbar ({exc})')
        return False
    if status == 401:
        rep.ok('401')
    else:
        rep.bad(f'erwartet 401, bekam {status}')
    if headers.get('WWW-Authenticate') is not None:
        rep.bad('Header WWW-Authenticate vorhanden – Alexa+ erwartet keinen (references/server-requirements.md)')
    else:
        rep.ok('kein WWW-Authenticate')

    print('2) Protected Resource Metadata (RFC 9728)', file=out)
    prm = None
    candidates = [f'{origin}/.well-known/oauth-protected-resource{path}'] if path else []
    candidates.append(f'{origin}/.well-known/oauth-protected-resource')
    for candidate in candidates:
        prm = get_json(candidate)
        if prm is not None:
            rep.ok(candidate)
            break
    if prm is None:
        rep.bad('keine Protected Resource Metadata gefunden')
    else:
        rep.info(f'resource={prm.get("resource")!r} scopes_supported={prm.get("scopes_supported")!r}')
        if str(prm.get('resource', '')).rstrip('/') != url.rstrip('/'):
            rep.info('resource weicht von der MCP-URL ab – Alexa sendet die kanonische MCP-URL als resource')

    print('3) Metadaten des Authorization Servers', file=out)
    servers = (prm or {}).get('authorization_servers')
    if not isinstance(servers, list) or not servers:
        servers = [origin]
    issuer = urlsplit(str(servers[0]).rstrip('/'))
    as_path = issuer.path.rstrip('/')
    as_candidates = [f'{issuer.scheme}://{issuer.netloc}/.well-known/oauth-authorization-server{as_path}']
    if as_path:  # RFC 8414 setzt den Pfad dahinter; manche Server hängen den Well-known-Pfad an
        as_candidates.append(f'{issuer.scheme}://{issuer.netloc}{as_path}/.well-known/oauth-authorization-server')
    asm, as_url = None, as_candidates[0]
    for as_url in as_candidates:
        asm = get_json(as_url)
        if asm is not None:
            break
    if asm is None:
        rep.bad(f'nicht gefunden unter {" oder ".join(as_candidates)}')
    else:
        rep.ok(as_url)
        if 'S256' in (asm.get('code_challenge_methods_supported') or []):
            rep.ok('code_challenge_methods_supported enthält S256')
        else:
            rep.bad('code_challenge_methods_supported fehlt oder ohne S256 – Account Linking scheitert')
        if asm.get('registration_endpoint'):
            rep.info('registration_endpoint (DCR) vorhanden – Alexa+ nutzt ihn nicht; fester OAuth-Client nötig')

    print(f'4) Latenz ({runs}× initialize, Ziel unter {LATENCY_MS} ms)', file=out)
    headers = dict(HEADERS)
    if token:
        headers['Authorization'] = f'Bearer {token}'
    for _ in range(runs):
        start = time.perf_counter()
        try:
            status, _, _ = request(url, INIT, headers)
        except (urllib.error.URLError, OSError) as exc:
            rep.bad(f'Anfrage fehlgeschlagen ({exc})')
            continue
        ms = int((time.perf_counter() - start) * 1000)
        if token and status != 200:
            rep.info(f'mit Token Status {status} – Token gültig?')
        if ms < LATENCY_MS:
            rep.ok(f'{ms} ms')
        else:
            rep.bad(f'{ms} ms ≥ {LATENCY_MS}')
    if not token:
        rep.info('ohne Token gemessen (nur bis zur 401) – mit --token-env den echten Weg messen, tools/call einzeln')

    print('', file=out)
    print('Alle Prüfungen bestanden.' if not rep.failed else 'Es gibt Abweichungen (FEHLER).', file=out)
    return not rep.failed


def main(argv):
    args, token, runs = [], None, 5
    it = iter(argv)
    for arg in it:
        if arg == '--token-env':
            name = next(it, None)
            if not name:
                print(__doc__.strip())
                return 2
            token = os.environ.get(name)
            if not token:
                print(f'Umgebungsvariable {name} ist nicht gesetzt.')
                return 2
        elif arg == '--runs':
            value = next(it, '')
            if not value.isdigit() or int(value) < 1:
                print(__doc__.strip())
                return 2
            runs = int(value)
        elif arg.startswith('--'):
            print(__doc__.strip())
            return 2
        else:
            args.append(arg)
    if len(args) != 1 or urlsplit(args[0]).scheme not in ('http', 'https'):
        print(__doc__.strip())
        return 2
    return 0 if check(args[0], token, runs) else 1


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
