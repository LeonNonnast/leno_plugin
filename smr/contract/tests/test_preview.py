"""Die Vorschau entspricht dem, was gen_preview.py aus den aktuellen Dateien erzeugt."""
import importlib.util
import json
import sys
import unittest
from pathlib import Path

sys.dont_write_bytecode = True
HERE = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('gen_preview', HERE / 'gen_preview.py')
gen = importlib.util.module_from_spec(spec)
spec.loader.exec_module(gen)


class PreviewTest(unittest.TestCase):
    def test_preview_is_current(self):
        self.assertEqual((HERE / 'objects.preview.json').read_text(encoding='utf-8'), gen.build(),
                         'Vorschau veraltet: python3 smr/contract/gen_preview.py ausführen.')

    def test_paths_are_relative(self):
        data = json.loads(gen.build())
        for o in data['objects']:
            self.assertFalse(o['path'].startswith('/') or '..' in o['path'].split('/'), o['path'])

    def test_preview_flag(self):
        self.assertTrue(json.loads(gen.build())['isPreview'])


if __name__ == '__main__':
    unittest.main()
