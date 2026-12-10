#!/usr/bin/env python3
"""LeNo-Dateien aus Standard- oder Projektvorlagen anlegen (Standardbibliothek)."""
import argparse
from datetime import date
import json
from pathlib import Path
import re
import subprocess
import sys
import unicodedata

SKILLS = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(Path(__file__).resolve().parent))
from leno_common import DEFAULTS, TYPES, parse_intent, parse_yaml

# Art: Skill, Vorlage, Konfigurationsschlüssel, Standardpfad, ID-Präfix.
FILES = {
    'concept': ('leno-problem-value', 'concept.md', 'concept', 'CONCEPT.md', None),
    'feature': ('leno-core-function', 'feature.md', 'features_dir', 'docs/features', None),
    'trd': ('leno-tech-operations', 'trd.md', 'trd_dir', 'docs/trd', 'TRD'),
    'adr': ('leno-decisions', 'adr.md', 'adr_dir', 'docs/adr', 'ADR'),
    'intent': ('leno-intent', 'intent.md', 'intents_dir', 'docs/intents', 'I'),
    'readme': ('leno-usage-onboarding', 'readme.md', 'readme', 'README.md', None),
    'agents': ('leno-usage-onboarding', 'agents.md', 'agents', 'AGENTS.md', None),
    'changelog': ('leno-usage-onboarding', 'changelog.md', 'changelog', 'CHANGELOG.md', None),
}
TOKEN = re.compile(r'{{\s*([A-Za-z_][A-Za-z0-9_]*)\s*}}')


def project_root(explicit=None):
    if explicit:
        root = Path(explicit).resolve()
        if not root.is_dir():
            raise ValueError(f'Projektverzeichnis fehlt: {root}')
        return root
    result = subprocess.run(['git', 'rev-parse', '--show-toplevel'], capture_output=True, text=True)
    return Path(result.stdout.strip()).resolve() if result.returncode == 0 else Path.cwd().resolve()


def contained(root, value):
    if not isinstance(value, str) or not value.strip() or Path(value).is_absolute():
        raise ValueError(f'Pfad muss relativ zum Projekt sein: {value!r}')
    path = root / value
    if not path.resolve().is_relative_to(root):
        raise ValueError(f'Pfad verlässt das Projekt: {value}')
    return path


def mapping(value, label):
    if not isinstance(value, dict):
        raise ValueError(f'{label} muss eine YAML-Map sein.')
    return value


def config_for(root, kind):
    path = root / 'leno.yaml'
    cfg = mapping(parse_yaml(path.read_text(encoding='utf-8')), 'leno.yaml') if path.exists() else {}
    files = mapping(cfg.get('files', {}), 'files')
    unknown = files.keys() - FILES.keys() - {'values'}
    if unknown:
        raise ValueError(f'Unbekannte Dateitypen in files: {", ".join(sorted(unknown))}')
    spec = mapping(files.get(kind, {}), f'files.{kind}')
    if spec.keys() - {'template', 'values'}:
        raise ValueError(f'files.{kind} erlaubt nur template und values; Ablage über die Pfadschlüssel konfigurieren.')
    values = dict(mapping(files.get('values', {}), 'files.values'))
    values.update(mapping(spec.get('values', {}), f'files.{kind}.values'))
    return cfg, spec, values


def slugify(title):
    text = unicodedata.normalize('NFKD', title).encode('ascii', 'ignore').decode().lower()
    return re.sub(r'[^a-z0-9]+', '-', text).strip('-')


def create(args):
    root = project_root(args.root)
    skill, template_name, key, default, prefix = FILES[args.kind]
    cfg, spec, custom = config_for(root, args.kind)
    title = args.title if args.title is not None else str(custom.get('project', root.name))
    if not title.strip() or '\n' in title or '\r' in title:
        raise ValueError('--title muss eine nichtleere einzelne Zeile sein.')
    if (prefix or args.kind == 'feature') and args.title is None:
        raise ValueError('Für diesen Dateityp ist --title erforderlich.')
    if prefix:
        if not args.id or not re.fullmatch(re.escape(prefix) + r'-\d{4,}', args.id):
            raise ValueError(f'--id mit Format {prefix}-0001 ist erforderlich.')
    elif args.id:
        raise ValueError('--id gilt nur für intent, adr und trd.')
    slug = args.slug or slugify(title)
    if not re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)*', slug):
        raise ValueError('--slug muss aus Kleinbuchstaben, Ziffern und Bindestrichen bestehen.')
    base = contained(root, cfg.get(key, DEFAULTS.get(key, default)))
    if prefix or args.kind == 'feature':
        if prefix and base.exists() and any(p.name == f'{args.id}.md' or p.name.startswith(f'{args.id}-') for p in base.glob('*.md')):
            raise ValueError(f'ID {args.id} existiert bereits in {base}.')
        target = base / (f'{args.id}-{slug}.md' if prefix else f'{slug}.md')
    else:
        target = base
    if not target.resolve().is_relative_to(root):
        raise ValueError('Zieldatei verlässt das Projekt.')
    if target.exists() or target.is_symlink():
        raise ValueError(f'Datei existiert bereits; vorhandene Datei bearbeiten: {target}')
    template = (contained(root, spec['template']) if 'template' in spec
                else SKILLS / skill / 'templates' / template_name)
    values = {'project': root.name, 'date': date.today().isoformat(), **custom}
    for entry in args.values:
        name, sep, value = entry.partition('=')
        if not sep or not re.fullmatch(r'[A-Za-z_][A-Za-z0-9_]*', name):
            raise ValueError('--set erwartet name=wert.')
        values[name] = value
    # Identität kommt ausschließlich aus den geprüften Argumenten.
    values.update(title=title, id=args.id or '', slug=slug, type=args.type)
    values['title_yaml'] = json.dumps(title, ensure_ascii=False)
    if 'template' not in spec and not template.is_file():
        reason = (f'Skill {skill} fehlt' if not (SKILLS / skill).is_dir()
                  else f'Vorlage {template_name} im Skill {skill} fehlt')
        raise ValueError(f'Für „{args.kind}“ gibt es in diesem Plugin noch keine Vorlage '
                         f'({reason}); keine Datei angelegt.')
    source = template.read_text(encoding='utf-8')
    missing = set(TOKEN.findall(source)) - values.keys()
    if missing:
        raise ValueError(f'Vorlagenwerte fehlen: {", ".join(sorted(missing))}; mit --set ergänzen.')
    if any(not isinstance(v, (str, int, float)) for v in values.values()):
        raise ValueError('Vorlagenwerte müssen einfache Skalare sein.')
    content = TOKEN.sub(lambda match: str(values[match.group(1)]), source)
    if args.kind == 'intent':
        data, errors = parse_intent(content, str(target))
        if errors:
            raise ValueError('Ungültige Intent-Vorlage: ' + '; '.join(errors))
        if data.get('id') != args.id or data.get('type') != args.type or data.get('status') != 'planned':
            raise ValueError('Intent-Vorlage muss ID, Typ und status: planned übernehmen.')
    # Vor dem Anlegen kodieren: ein Kodierfehler darf keine leere Datei hinterlassen.
    data = content.encode('utf-8')
    target.parent.mkdir(parents=True, exist_ok=True)
    handle = target.open('xb')
    try:
        with handle:
            handle.write(data)
    except BaseException:
        # Nur die eben exklusiv angelegte Datei entfernen; der Originalfehler bleibt erhalten.
        try:
            target.unlink()
        except OSError:
            pass
        raise
    print(json.dumps({'path': str(target), 'kind': args.kind, 'template': str(template)}, ensure_ascii=False))


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('kind', choices=FILES)
    parser.add_argument('--root', help='Projektwurzel; Standard: Git-Wurzel oder Arbeitsverzeichnis')
    parser.add_argument('--title')
    parser.add_argument('--id', help='I-0001, ADR-0001 oder TRD-0001')
    parser.add_argument('--slug', help='Optionaler Dateiname ohne ID und Endung')
    parser.add_argument('--type', choices=TYPES, default='feature', help='Intent-Typ')
    parser.add_argument('--set', dest='values', action='append', default=[], metavar='NAME=WERT')
    args = parser.parse_args(argv)
    try:
        create(args)
        return 0
    except (OSError, ValueError) as error:
        print(f'LENO create: {error}', file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())
