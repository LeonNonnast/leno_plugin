import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
REPO = ROOT.parent


def load(path):
    return json.loads(path.read_text(encoding='utf-8'))


class Plugin(unittest.TestCase):
    """Manifeste und Marketplace-Einträge (I-0001 T8, Feature intent-workflow AC-06 und AC-09)."""

    def test_manifests_agree(self):
        # Claude Code und Codex beschreiben dasselbe Plugin; geteilte Angaben laufen nicht auseinander.
        claude = load(ROOT / '.claude-plugin' / 'plugin.json')
        codex = load(ROOT / '.codex-plugin' / 'plugin.json')
        self.assertEqual(claude['name'], 'leno-guide')
        for key in ('name', 'version', 'description', 'author', 'license'):
            with self.subTest(key=key):
                self.assertEqual(codex[key], claude[key])
        self.assertEqual(codex['skills'], './skills/')

    def test_hooks_loaded_by_convention(self):
        # Claude Code lädt hooks/hooks.json selbst; ein zweiter Verweis im Manifest würde sie doppelt laden.
        self.assertNotIn('hooks', load(ROOT / '.claude-plugin' / 'plugin.json'))
        self.assertTrue((ROOT / 'hooks' / 'hooks.json').is_file())

    def test_claude_marketplace_lists_plugin(self):
        market = load(REPO / '.claude-plugin' / 'marketplace.json')
        [entry] = [p for p in market['plugins'] if p['name'] == 'leno-guide']
        self.assertEqual((REPO / entry['source']).resolve(), ROOT)

    def test_codex_marketplace_lists_plugin(self):
        market = load(REPO / '.agents' / 'plugins' / 'marketplace.json')
        claude = load(REPO / '.claude-plugin' / 'marketplace.json')
        self.assertEqual(market['name'], claude['name'])
        [entry] = [p for p in market['plugins'] if p['name'] == 'leno-guide']
        self.assertEqual(entry['source']['source'], 'local')
        self.assertEqual((REPO / entry['source']['path']).resolve(), ROOT)


if __name__ == '__main__':
    unittest.main()
