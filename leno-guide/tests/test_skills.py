import importlib.util
import re
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SKILLS = sorted((ROOT / 'skills').glob('*/SKILL.md'))
COMMON = ROOT / 'skills' / 'leno-guide' / 'scripts' / 'leno_common.py'

# Skills, die bereits in dieses Plugin übernommen sind. Bei jeder Übernahme ergänzen.
MIGRATED = {'leno-problem-value', 'leno-core-function', 'leno-intent', 'leno-setup', 'leno-cli', 'leno-guide',
            'leno-discover', 'leno-define', 'leno-ideate', 'leno-prototype', 'leno-test'}
# Technische Skills (I-0024 bis I-0028, I-0031, I-0033, I-0034, I-0035, I-0036, I-0037, I-0038, I-0039, I-0040, I-0044, I-0052, I-0054, I-0055, I-0056, I-0057, I-0061): allgemeines Wissen, ohne Kunden, Arbeitgeberprojekte oder interne Paketnamen.
MARKETING = {'marketing', 'content-marketing', 'social-media', 'community-building', 'seo', 'geo', 'ai-visibility'}
TECHNICAL = {'agent-runtime-copilot-sdk', 'agent-ui-protocols', 'claude-connector-listing', 'alexa-plus-mcp', 'claude-widgets',
             'mcp-public-docs', 'admin-view', 'healthz-live-commit', 'clean-code', 'docs-as-skills',
             'llm-evals', 'llm-judge', 'component-spec', 'unslop-design', 'ui-delight', 'brand-identity',
             'first-run-wizard', 'payment-integration', 'mobile-pwa', 'mobile-pwa-gestures', 'mobile-pwa-layers', 'mobile-pwa-keyboard',
             'mobile-pwa-push', 'interactive-calculator', 'chat-voice-patterns',
             'apple-design', 'apple-design-navigation', 'apple-design-system', 'apple-design-craft'} | MARKETING
# Guides (I-0058, I-0060): sammeln Skills zu einem Vorhaben, Vorlage docs-as-skills/references/guide-template.md.
GUIDES = {'guide-agent-loop', 'guide-agent-connector', 'guide-payment',
          'guide-mobile-dev', 'guide-design-awards', 'guide-sales-marketing', 'guide-community'}
# Form eines Verweises auf einen Skill: im selben Ordner als relativer Link, sonst als URL oder als Name mit Ort.
SIBLING = r'\[(?P<label>[\w-]+)\]\(\.\./(?P<name>[\w-]+)/SKILL\.md\)'
ELSEWHERE = r'(?:\[[^\]]+\]\(https://[^)\s]+\)|`[\w:-]+` \([^)]+\))'
# Verweis-Skills (I-0032): keine eigenen Anweisungen, laden einen fremden Skill von einem festgehaltenen Commit.
REFERENCE_SKILLS = {'ci-optimization': 'robinmanuelthiel/agent-skills', 'setup-agent-environment': 'robinmanuelthiel/agent-skills',
            'youtube-transcript-downloader': 'robinmanuelthiel/agent-skills'}
# Phasen-Skills nach Design Thinking (Feature design-phases).
PHASES = ('leno-discover', 'leno-define', 'leno-ideate', 'leno-prototype', 'leno-test')
# Verweise auf Dateien, die erst mit einem noch fehlenden Skill kommen. Nur hier eintragen,
# was wirklich folgt; jeder andere fehlende Verweis lässt den Test scheitern.
PENDING_REFS = set()
# Links aus dem Plugin-Ordner hinaus. Nur das README des Plugins, das man im Repo liest, darf das.
EXTERNAL_LINKS = {
    ('README.md', '../docs/features/F-0005-intent-workflow.md'),
    ('README.md', '../README.md'),
    ('README.md', '../docs/inbox/N-0004-pruefen-ob-codex-die-hooks-des-plugins.md'),
}


def relative_links(path):
    targets = re.findall(r'\]\(([^)#\s]+)(?:#[^)]*)?\)', path.read_text(encoding='utf-8'))
    return [ref for ref in targets if '://' not in ref]


class Skills(unittest.TestCase):
    def test_expected_skills_present(self):
        self.assertEqual({p.parent.name for p in SKILLS}, MIGRATED | TECHNICAL | GUIDES | set(REFERENCE_SKILLS))

    def test_technical_skills_name_sources(self):
        # Technische Skills nennen ihre Quellen mit Prüfdatum, damit exakte Namen nachprüfbar bleiben.
        for name in sorted(TECHNICAL):
            with self.subTest(skill=name):
                text = (ROOT / 'skills' / name / 'SKILL.md').read_text(encoding='utf-8')
                self.assertIn('\n## Quellen\n', text)
                self.assertRegex(text.split('\n## Quellen\n', 1)[1], r'Geprüft am \d{4}-\d{2}-\d{2}')

    def test_related_skills(self):
        # Jeder Skill nennt im Abschnitt „Verwandte Skills“ ein bis fünf andere Skills (I-0058), je Zeile Verweis
        # und Halbsatz; im Leno Guide mindestens einer aus dem Plugin. Der Abschnitt steht vor den Quellen bzw. der
        # Übergabe, sonst am Ende. Gilt auch für die Skills des Repos und von leno-office.
        repo = ROOT.parent
        others = sorted((repo / '.agents' / 'skills').glob('*/SKILL.md')) + sorted((repo / 'leno-office' / 'skills').glob('*/SKILL.md'))
        self.assertGreaterEqual(len(others), 4)
        in_repo = r'\[(?P<label>[\w-]+)\]\((?P<path>(?:\.\./)+[\w./-]+/SKILL\.md)\)'
        for path in SKILLS + others:
            own = path in SKILLS
            with self.subTest(skill=str(path.relative_to(repo))):
                text = path.read_text(encoding='utf-8')
                self.assertEqual(text.count('\n## Verwandte Skills\n'), 1)
                body, _, rest = text.split('\n## Verwandte Skills\n', 1)[1].partition('\n## ')
                lines = body.strip().split('\n')
                self.assertTrue(1 <= len(lines) <= 5)
                found = []
                for line in lines:
                    match = re.fullmatch(r'- ' + (SIBLING if own else in_repo) + r': \S.*', line)
                    if match is None:
                        self.assertRegex(line, r'^- ' + ELSEWHERE + r': \S')
                        continue
                    target = (path.parent / (f"../{match['name']}/SKILL.md" if own else match['path'])).resolve()
                    self.assertTrue(target.is_file(), line)
                    self.assertEqual(match['label'], target.parent.name)
                    self.assertNotEqual(target, path.resolve())
                    found.append(target)
                self.assertEqual(len(found), len(set(found)))
                if own:
                    self.assertTrue(found, 'kein Skill aus dem Plugin')
                self.assertIn(rest.split('\n', 1)[0], ('', 'Quellen', 'Übergabe'))

    def test_lists_contain_every_skill(self):
        # Die Übersicht in leno-guide ist der Index der Skills (I-0058): jeder Skill steht dort in genau einer
        # Tabellenzeile; README des Plugins und AGENTS.md nennen jeden technischen Skill, Guide und Verweis-Skill.
        guide = (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8')
        self.assertEqual(sorted(re.findall(r'^\| `([\w-]+)` \|', guide, re.M)),
                         sorted({p.parent.name for p in SKILLS} - {'leno-guide'}))
        for path in (ROOT / 'README.md', ROOT.parent / 'AGENTS.md'):
            text = path.read_text(encoding='utf-8')
            for name in sorted(TECHNICAL | GUIDES | set(REFERENCE_SKILLS)):
                with self.subTest(file=path.name, skill=name):
                    self.assertIn(f'`{name}`', text)

    def test_guides_follow_template(self):
        # Guides (I-0058) haben die Abschnitte der Vorlage und ordnen mindestens drei vorhandene Skills,
        # je Schritt genau einen, fortlaufend nummeriert; das Präfix guide- tragen nur sie.
        names = {p.parent.name for p in SKILLS}
        self.assertEqual({n for n in names if n.startswith('guide-')}, GUIDES)
        template = (ROOT / 'skills' / 'docs-as-skills' / 'references' / 'guide-template.md').read_text(encoding='utf-8')
        block = re.search(r'^```markdown\n(.*?)^```$', template, re.M | re.S).group(1)
        wanted = re.findall(r'^## (.+)$', block, re.M)
        self.assertIn('Reihenfolge', wanted)
        for name in sorted(GUIDES):
            with self.subTest(guide=name):
                text = (ROOT / 'skills' / name / 'SKILL.md').read_text(encoding='utf-8')
                self.assertEqual(re.findall(r'^## (.+)$', text, re.M), wanted)
                order = text.split('\n## Reihenfolge\n', 1)[1].split('\n## ', 1)[0]
                steps = re.findall(r'^\| (\d+) \| (.+?) \| \S', order, re.M)
                self.assertEqual([int(n) for n, _ in steps], list(range(1, len(steps) + 1)))
                linked = []
                for _, skill in steps:
                    match = re.fullmatch(SIBLING, skill)
                    if match is None:
                        # Skill aus einem anderen Plugin oder Repo: URL oder Name mit Ort.
                        self.assertRegex(skill, '^' + ELSEWHERE + '$')
                        continue
                    self.assertEqual(match['label'], match['name'])
                    linked.append(match['name'])
                self.assertEqual(len(linked), len(set(linked)))
                self.assertGreaterEqual(len(linked), 3)
                self.assertLessEqual(set(linked), names - GUIDES)

    def test_marketing_index_reaches_skills(self):
        # F-0020, AC-06. Dem Einstieg im installierten Plugin bis zu den Marketing-Skills folgen.
        guide = ROOT / 'skills' / 'leno-guide' / 'SKILL.md'
        index = guide.parent / 'references' / 'marketing.md'

        def links(path):
            return {(path.parent / ref).resolve() for ref in relative_links(path)}

        self.assertIn(index, links(guide))
        self.assertIn(index, links(ROOT / 'README.md'))
        destinations = links(index)
        for name in sorted(MARKETING):
            with self.subTest(skill=name):
                self.assertIn(ROOT / 'skills' / name / 'SKILL.md', destinations)

    def test_marketing_invocation_in_readme_and_index(self):
        index = ROOT / 'skills' / 'leno-guide' / 'references' / 'marketing.md'
        for entry in (ROOT / 'README.md', index):
            with self.subTest(entry=entry.relative_to(ROOT)):
                text = entry.read_text(encoding='utf-8')
                self.assertIn('`/leno-guide:marketing`', text)
                self.assertIn('`$leno-guide:marketing`', text)
                self.assertIn('`/skills`', text)

    def test_campaign_template_reachable_from_index_and_skills(self):
        skills = ROOT / 'skills'
        campaign = skills / 'social-media' / 'references' / 'campaign.md'
        for start in (skills / 'leno-guide' / 'references' / 'marketing.md',
                      skills / 'marketing' / 'SKILL.md',
                      skills / 'content-marketing' / 'SKILL.md', skills / 'social-media' / 'SKILL.md'):
            with self.subTest(entry=start.relative_to(ROOT)):
                self.assertIn(campaign, {(start.parent / ref).resolve() for ref in relative_links(start)})
        blocks = re.findall(r'^```text\n(.*?)^```$', campaign.read_text(encoding='utf-8'), re.M | re.S)
        self.assertTrue(any(block.strip() for block in blocks), 'Kein kopierbarer Startprompt')

    def test_external_skills_pin_one_commit(self):
        # Jeder Verweis-Skill lädt seinen gleichnamigen Upstream-Skill nur von dem Commit, der in
        # references/external-skills.md für sein Repo steht, nennt Quellen mit Prüfdatum und verlinkt die Regeln.
        table = (ROOT / 'skills' / 'leno-guide' / 'references' / 'external-skills.md').read_text(encoding='utf-8')
        pins = dict(re.findall(r'^\| \[([\w.-]+/[\w.-]+)\]\([^)]+\) \|[^|]+\|[^|]+\| `([0-9a-f]{40})` \|', table, re.M))
        for name, repo in sorted(REFERENCE_SKILLS.items()):
            with self.subTest(skill=name):
                self.assertIn(repo, pins)
                text = (ROOT / 'skills' / name / 'SKILL.md').read_text(encoding='utf-8')
                self.assertIn('`../leno-guide/references/external-skills.md`', text)
                self.assertIn(f'https://raw.githubusercontent.com/{repo}/{pins[repo]}/skills/{name}/SKILL.md', text)
                self.assertEqual(set(re.findall(r'github(?:usercontent)?\.com/' + re.escape(repo) + r'/(?:(?:tree|blob)/)?([0-9a-f]{40})', text)),
                                 {pins[repo]})
                self.assertNotRegex(text, re.escape(repo) + r'/(?:(?:tree|blob)/)?(?:main|master)/')
                self.assertRegex(text.split('\n## Quellen\n', 1)[1], r'Geprüft am \d{4}-\d{2}-\d{2}')
                self.assertIn(f'`{name}`', table)

    def test_skill_set_learnings(self):
        # Lernfunktion der Skill-Sets (I-0055, I-0061): Jeder Skill des Sets liest das Log und führt zur
        # Lernschleife; jeder Eintrag hat Datum, die vier Zeilen in fester Form und verweist auf einen Skill des Sets. Neueste zuerst.
        for base in ('mobile-pwa', 'apple-design'):
            skills = {n for n in TECHNICAL if n == base or n.startswith(base + '-')}
            for name in sorted(skills):
                with self.subTest(skill=name):
                    text = (ROOT / 'skills' / name / 'SKILL.md').read_text(encoding='utf-8')
                    self.assertIn('references/learnings.md)', text)
                    self.assertIn('\n## Lernschleife\n' if name == base else f'../{base}/SKILL.md#lernschleife', text)
            log = (ROOT / 'skills' / base / 'references' / 'learnings.md').read_text(encoding='utf-8')
            entries = re.split(r'^### ', log.split('\n## Einträge\n', 1)[1], flags=re.M)[1:]
            self.assertTrue(entries)
            dates = []
            for entry in entries:
                head, body = entry.split('\n', 1)
                with self.subTest(entry=head):
                    self.assertRegex(head, r'^\d{4}-\d{2}-\d{2} – \S')
                    dates.append(head[:10])
                    lines = body.strip().split('\n')
                    self.assertEqual(len(lines), 4)
                    self.assertRegex(lines[0], r'^- \*\*Gezeigt:\*\* \S')
                    rule = re.fullmatch(r'- \*\*Regel:\*\* \S.* → \[([\w-]+)\]\((\S+)\)', lines[1])
                    self.assertIsNotNone(rule)
                    self.assertIn(rule[1], skills)
                    self.assertEqual(rule[2], '../SKILL.md' if rule[1] == base else f'../../{rule[1]}/SKILL.md')
                    self.assertRegex(lines[2], r'^- \*\*Nachweis:\*\* (Gerät|Emulation|Doku|Bericht) – \S')
                    self.assertRegex(lines[3], r'^- \*\*Stand:\*\* (gültig$|(zu prüfen|überholt) – \S)')
            self.assertEqual(dates, sorted(dates, reverse=True))

    def test_review_skills_link_feedback_rule(self):
        # Skills, die zu einem Review führen, verlinken den plattformneutralen Grundsatz (I-0030),
        # statt ihn zu wiederholen; der Connector-Skill führt dazu ein Learnings-Log.
        rule = ROOT / 'skills' / 'leno-guide' / 'references' / 'review-feedback.md'
        self.assertTrue(rule.is_file())
        self.assertIn('references/review-feedback.md', (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8'))
        for name in ('claude-connector-listing', 'alexa-plus-mcp', 'mcp-public-docs', 'claude-widgets'):
            with self.subTest(skill=name):
                text = (ROOT / 'skills' / name / 'SKILL.md').read_text(encoding='utf-8')
                self.assertIn('../leno-guide/references/review-feedback.md', text)
        log = ROOT / 'skills' / 'claude-connector-listing' / 'references' / 'review-learnings.md'
        self.assertRegex(log.read_text(encoding='utf-8'), r'(?m)^## \d{4}-\d{2}-\d{2} – ')

    def test_frontmatter(self):
        for path in SKILLS:
            with self.subTest(skill=path.parent.name):
                head = path.read_text(encoding='utf-8').split('---', 2)[1]
                self.assertRegex(head, r'(?m)^name: ' + re.escape(path.parent.name) + r'$')
                self.assertRegex(head, r'(?m)^description: \S')

    def test_referenced_files_exist(self):
        for path in SKILLS:
            text = path.read_text(encoding='utf-8')
            refs = set(re.findall(r'`((?:\.\./leno-[a-z-]+/)?(?:references|templates)/[^`]+)`', text))
            # Skriptpfade auch innerhalb von Befehlen, z. B. `python3 ../leno-guide/scripts/create.py concept`.
            refs |= {r.rstrip('.') for r in re.findall(
                r'(?<![\w./-])((?:\.\./leno-[a-z-]+/)?scripts/[\w./-]+\.(?:py|sh))', text)}
            for ref in sorted(refs):
                if ref in PENDING_REFS:
                    continue
                with self.subTest(skill=path.parent.name, ref=ref):
                    self.assertTrue((path.parent / ref).is_file())
            self.assertNotIn('PLUGIN_ROOT', text)

    def test_checklist_covers_every_skill(self):
        # Checkliste MUST / SHOULD / COULD (I-0033): jede Zeile hat eine eindeutige ID, eine Stufe und
        # eine Quelle; jeder Skill steht in mindestens einer Zeile als Quelle (Repo-Skill add-skill).
        path = ROOT / 'skills' / 'leno-guide' / 'references' / 'checklist.md'
        text = path.read_text(encoding='utf-8')
        rows = re.findall(r'^\| ([A-Z]-\d{2}) \| ([A-Z]+) \| (.+) \| (.+) \|$', text, re.M)
        self.assertTrue(rows)
        ids = [row[0] for row in rows]
        self.assertEqual(len(ids), len(set(ids)), 'doppelte ID in der Checkliste')
        cited = set()
        for ident, level, requirement, source in rows:
            with self.subTest(row=ident):
                self.assertIn(level, ('MUST', 'SHOULD', 'COULD'))
                self.assertTrue(requirement.strip() and source.strip())
                # Jede Zeile hat eine nachprüfbare Quelle: Link im Plugin oder Datei im Repo des Plugins.
                self.assertTrue(re.search(r'\]\([^)]+\.md\)', source) or 'im Repo my-plugins: `' in source)
                cited |= set(re.findall(r'\(\.\./\.\./([a-z0-9-]+)/SKILL\.md\)', source))
                if '(../SKILL.md)' in source:
                    cited.add('leno-guide')
        for section in re.findall(r'^## ([A-Z]) – ', text, re.M):
            levels = [level for ident, level, _, _ in rows if ident.startswith(section + '-')]
            with self.subTest(section=section):
                order = {'MUST': 0, 'SHOULD': 1, 'COULD': 2}
                self.assertEqual(levels, sorted(levels, key=order.get), 'Zeilen nach Stufe einsortieren')
        self.assertEqual({p.parent.name for p in SKILLS} - cited, set(), 'Skill ohne Zeile in der Checkliste')
        self.assertIn('references/checklist.md', (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8'))

    def test_calculator_template_is_self_contained(self):
        # interactive-calculator (I-0057): Die Vorlage lädt nichts nach und gibt erfundene Zahlen nicht als echte aus.
        text = (ROOT / 'skills' / 'interactive-calculator' / 'references' / 'template.html').read_text(encoding='utf-8')
        self.assertNotRegex(text, r'https?://|\bsrc=|<link\b|@import|url\(|\bfetch\(|\bimport\b')
        self.assertIn('const EXAMPLE=true;', text)
        self.assertIn('Beispielzahlen', text)
        facts = re.search(r'const FACTS=\{(.+?)\};', text, re.S).group(1)
        self.assertEqual(facts.count('value:'), facts.count("source:'Beispiel"))
        shares = re.findall(r'\bshare:(\d+)', re.search(r'const PLANS=\[(.+?)\];', text, re.S).group(1))
        self.assertEqual(sum(map(int, shares)), 100)

    def test_brand_methods_consistent(self):
        # brand-identity (I-0038): jede Methode hat eine eindeutige ID und alle fünf Felder, der erzeugte
        # Index ist aktuell, und jede irgendwo im Skill genannte ID gibt es.
        base = ROOT / 'skills' / 'brand-identity'
        spec = importlib.util.spec_from_file_location('build_index', base / 'scripts' / 'build_index.py')
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        refs = base / 'references'
        others = {'index', 'checklist', 'case-perplexity', 'brand-template'}
        self.assertEqual({p.stem for p in refs.glob('*.md')}, set(module.CHAPTERS) | others)
        known = []
        for chapter in module.CHAPTERS:
            found = module.methods(chapter)[1]
            with self.subTest(chapter=chapter):
                self.assertGreaterEqual(len(found), 5)
                prefix = found[0][0].split('-')[0]
                self.assertEqual([ident for ident, _, _ in found], [f'{prefix}-{n:02d}' for n in range(1, len(found) + 1)])
            for ident, name, fields in found:
                known.append(ident)
                with self.subTest(method=ident):
                    self.assertTrue(name)
                    self.assertEqual(tuple(fields), module.FIELDS)
        self.assertEqual(len(known), len(set(known)), 'doppelte Methoden-ID')
        for path in sorted(base.glob('**/*.md')):
            with self.subTest(file=path.name):
                self.assertEqual(set(re.findall(r'\b[A-Z]{3}-\d{2}\b', path.read_text(encoding='utf-8'))) - set(known), set())
        self.assertEqual(module.main(['--check']), 0, 'Index veraltet: scripts/build_index.py ausführen')
        links = re.findall(r'\[([A-Z]{3}-\d{2})\]\(([\w-]+\.md)#([^)]+)\)', (refs / 'index.md').read_text(encoding='utf-8'))
        self.assertEqual([ident for ident, _, _ in links], known)
        # Der Einstieg nach Frage führt zu jedem Kapitel und jeder weiteren Datei.
        intro = (refs / 'index.md').read_text(encoding='utf-8').split(module.MARKER, 1)[0]
        self.assertEqual(set(re.findall(r'\]\(([\w-]+)\.md\)', intro)), (set(module.CHAPTERS) | others) - {'index'})
        for ident, file, target in links:
            with self.subTest(link=ident):
                # Anker unabhängig vom Skript bilden wie GitHub: klein, ohne Satzzeichen, Leerzeichen als Bindestrich.
                heads = re.findall(r'(?m)^### (.+)$', (refs / file).read_text(encoding='utf-8'))
                slugs = [''.join(c for c in head.lower() if c.isalnum() or c in ' -_').replace(' ', '-') for head in heads]
                self.assertEqual(slugs.count(target), 1)
                self.assertTrue(target.startswith(ident.lower() + '-'))
        for line in re.findall(r'(?m)^- \[ \] .+$', (refs / 'checklist.md').read_text(encoding='utf-8')):
            with self.subTest(item=line):
                self.assertRegex(line, r'^- \[ \] \*\*(MUST|SHOULD|COULD)\*\* .+\((?:[A-Z]{3}-\d{2}(?:, )?)+\)\.$')

    def test_setup_uses_leno_not_python(self):
        # leno-setup beschreibt die Einrichtung über leno (ADR-0004, I-0001 T7) und
        # verweist für Aufrufe auf leno-cli; die Python-Prüfung nennt es nur beim Umstieg.
        text = (ROOT / 'skills' / 'leno-setup' / 'SKILL.md').read_text(encoding='utf-8')
        self.assertNotIn('python3', text)
        self.assertNotIn('scripts/leno_check.py', text)
        self.assertIn('../leno-cli/SKILL.md', text)
        for name in ('leno-intent', 'leno-setup'):
            with self.subTest(skill=name):
                self.assertNotIn('python3', (ROOT / 'skills' / name / 'SKILL.md').read_text(encoding='utf-8'))

    def test_markdown_links_resolve(self):
        # Relative Links in Skills und Referenzen zeigen auf vorhandene Dateien.
        for path in sorted((ROOT / 'skills').glob('**/*.md')):
            for ref in relative_links(path):
                with self.subTest(file=str(path.relative_to(ROOT)), ref=ref):
                    self.assertTrue((path.parent / ref).exists())

    def test_links_stay_in_plugin(self):
        # Installiert wird nur der Ordner leno-guide/; Links darüber hinaus zeigen dann ins Leere.
        # Hintergrund aus dem Repo nennen Skills als Text „im Repo my-plugins: `pfad`“.
        found = set()
        for path in sorted(ROOT.glob('**/*.md')):
            for ref in relative_links(path):
                target = (path.parent / ref).resolve()
                if ROOT not in target.parents and target != ROOT:
                    found.add((str(path.relative_to(ROOT)), ref))
        self.assertEqual(found, EXTERNAL_LINKS)

    def test_contracts_listed_in_plugin(self):
        # Jeder Vertrag, den leno-cli nennt, steht in references/contracts.md mit seinem Befehl.
        cli = (ROOT / 'skills' / 'leno-cli' / 'SKILL.md').read_text(encoding='utf-8')
        contracts = (ROOT / 'skills' / 'leno-cli' / 'references' / 'contracts.md').read_text(encoding='utf-8')
        for name in re.findall(r'\[([^\]]+)\]\(references/contracts\.md\)', cli):
            for single in re.findall(r'leno\.[a-z-]+/\d+', name):
                with self.subTest(contract=single):
                    self.assertIn(f'| `{single}` |', contracts)

    def test_commands_only_in_leno_cli(self):
        # Befehlsreferenz an einem Ort (Feature object-model, AC-11): andere Skills nennen
        # keine leno-Aufrufe und kein create.py, sondern verlinken leno-cli.
        call = re.compile(r'`leno (new|objects|validate|template|intent|check|setup|adr)\b|create\.py')
        for path in SKILLS:
            if path.parent.name == 'leno-cli':
                continue
            with self.subTest(skill=path.parent.name):
                self.assertIsNone(call.search(path.read_text(encoding='utf-8')))
        cli = (ROOT / 'skills' / 'leno-cli' / 'SKILL.md').read_text(encoding='utf-8')
        for cmd in ('objects', 'validate', 'new', 'template', 'intent status', 'intent next-id', 'intent new', 'intent current',
                    'intent guard', 'intent hook', 'setup', 'check commit-msg', 'check range', 'adr accept', 'note add', 'note next'):
            with self.subTest(cmd=cmd):
                self.assertIn(f'`leno {cmd}', cli)

    def test_pending_refs_are_still_missing(self):
        # Sobald eine ausstehende Datei existiert, gehört sie aus PENDING_REFS entfernt.
        for ref in PENDING_REFS:
            with self.subTest(ref=ref):
                self.assertFalse((ROOT / 'skills' / 'leno-guide' / ref).is_file())

    def test_listed_perspectives_exist(self):
        text = (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8')
        for name in re.findall(r'^\| `(leno-[a-z-]+)` \|', text, re.M):
            with self.subTest(skill=name):
                self.assertTrue((ROOT / 'skills' / name / 'SKILL.md').is_file())

    def test_phase_skills_follow_frame(self):
        # Feature design-phases, AC-02 und AC-03: jeder Phasen-Skill nennt je Prinzip die Umsetzung,
        # ohne den Text der Prinzipien aus leno-guide zu kopieren, dazu Methoden, Determinismen,
        # Ergebnis und Wiedereinstieg, und endet mit der Übergabe weiter / zurück / stop.
        guide = (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8')
        stance = guide.split('\n## Haltung\n', 1)[1].split('\n## ', 1)[0]
        principles = re.findall(r'^\d+\. \*\*([^*]+):\*\* (.+)$', stance, re.M)
        self.assertEqual(len(principles), 7)
        for phase in PHASES:
            path = ROOT / 'skills' / phase / 'SKILL.md'
            text = path.read_text(encoding='utf-8')
            with self.subTest(skill=phase):
                self.assertIn('../leno-guide/SKILL.md', text)
                for name, explanation in principles:
                    self.assertRegex(text, r'(?m)^\| ' + re.escape(name) + r' \| \S')
                    self.assertNotIn(explanation, text)
                headings = re.findall(r'^## (.+)$', text, re.M)
                for heading in ('Einordnen und Wiedereinstieg', 'Rahmen nach den sieben Prinzipien', 'Methoden',
                                'Determinismen', 'Ergebnis', 'Grenzen', 'Übergabe'):
                    self.assertIn(heading, headings)
                self.assertEqual(headings[-1], 'Übergabe')
                handover = text.split('\n## Übergabe\n', 1)[1]
                for word in ('weiter', 'zurück', 'stop'):
                    self.assertIn(f'**{word}', handover.replace('**weiter / abschließen', '**weiter'))
                self.assertTrue((path.parent / 'references' / 'methods.md').is_file())

    def test_guide_tells_agent_to_report_hindrances(self):
        # Feature inbox, AC-05: der Agent hält Behinderungen durch Leno selbst fest
        # (--from agent), ohne Projektinhalte, und nennt sie in der Abschlussmeldung.
        text = (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8')
        for part in ('`--from agent`', 'Abschlussmeldung', 'keine Dateinamen, Pfade, Kunden- oder Projektnamen', '../leno-cli/SKILL.md'):
            with self.subTest(part=part):
                self.assertIn(part, text.replace('Keine Dateinamen', 'keine Dateinamen'))

    def test_shared_parts_exist_only_in_leno_common(self):
        script = (ROOT / 'skills' / 'leno-setup' / 'scripts' / 'leno_check.py').read_text(encoding='utf-8')
        for name in ('def parse_yaml', 'def frontmatter', 'def parse_intent', 'DEFAULTS = {', 'VERSION = '):
            with self.subTest(part=name):
                self.assertNotIn(name, script)
                self.assertIn(name, COMMON.read_text(encoding='utf-8'))


if __name__ == '__main__':
    unittest.main()
