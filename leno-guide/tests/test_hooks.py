import json
import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
HOOKS = ROOT / 'hooks' / 'hooks.json'
SYSTEM_PATH = '/usr/bin:/bin'


def commands(event):
    data = json.loads(HOOKS.read_text(encoding='utf-8'))
    return [(group.get('matcher'), h) for group in data['hooks'][event] for h in group['hooks']]


class Hooks(unittest.TestCase):
    """Agenten-Hooks des Plugins (Feature intent-workflow, AC-06 und AC-09)."""

    def test_events_and_calls(self):
        data = json.loads(HOOKS.read_text(encoding='utf-8'))
        self.assertEqual(set(data['hooks']), {'SessionStart', 'PreToolUse'})
        [(_, start)] = commands('SessionStart')
        self.assertIn('"$L" intent hook session-start', start['command'])
        [(matcher, write)] = commands('PreToolUse')
        self.assertEqual(set(matcher.split('|')), {'Edit', 'Write', 'MultiEdit', 'NotebookEdit'})
        self.assertIn('"$L" intent hook pre-write', write['command'])
        for _, h in commands('SessionStart') + commands('PreToolUse'):
            self.assertEqual(h['type'], 'command')
            self.assertNotIn('PLUGIN_ROOT', h['command'])

    def run_hook(self, command, path, cwd=None, extra_env=None):
        # Eigenes HOME ohne go/bin und ohne GOBIN/GOPATH, damit ein installiertes leno nicht mitspielt.
        with tempfile.TemporaryDirectory() as home:
            env = {k: v for k, v in os.environ.items() if k not in ('GOBIN', 'GOPATH')}
            env.update({'PATH': path, 'HOME': home, **(extra_env or {})})
            return subprocess.run([shutil.which('sh'), '-c', command], input='{}', env=env, cwd=cwd,
                                  capture_output=True, text=True)

    def repo(self, root, with_config):
        subprocess.run(['git', 'init', '-q', root], check=True)
        if with_config:
            Path(root, 'leno.yaml').write_text('mode: strict\n', encoding='utf-8')

    @unittest.skipUnless(shutil.which('sh') and shutil.which('git'), 'sh oder git fehlt')
    @unittest.skipIf(shutil.which('leno', path=SYSTEM_PATH), 'leno liegt im System-PATH')
    def test_without_leno_warns_only_at_start_in_leno_repo(self):
        # Fehlt leno, meldet nur der Sitzungsstart das, und nur in einem Repo mit leno.yaml;
        # das Schreiben bleibt still frei (Vorschlag, offen).
        with tempfile.TemporaryDirectory() as root:
            self.repo(root, with_config=True)
            [(_, start)] = commands('SessionStart')
            run = self.run_hook(start['command'], SYSTEM_PATH, cwd=root)
            self.assertEqual(run.returncode, 0, run.stderr)
            out = json.loads(run.stdout)
            self.assertIn('leno nicht gefunden', out['systemMessage'])
            self.assertNotIn('hookSpecificOutput', out)
            [(_, write)] = commands('PreToolUse')
            run = self.run_hook(write['command'], SYSTEM_PATH, cwd=root)
            self.assertEqual((run.returncode, run.stdout, run.stderr), (0, '', ''))

    @unittest.skipUnless(shutil.which('sh') and shutil.which('git'), 'sh oder git fehlt')
    @unittest.skipIf(shutil.which('leno', path=SYSTEM_PATH), 'leno liegt im System-PATH')
    def test_without_leno_silent_outside_leno_repo(self):
        with tempfile.TemporaryDirectory() as plain, tempfile.TemporaryDirectory() as no_git:
            self.repo(plain, with_config=False)
            for cwd in (plain, no_git):
                for event in ('SessionStart', 'PreToolUse'):
                    for _, h in commands(event):
                        with self.subTest(event=event, git=cwd == plain):
                            run = self.run_hook(h['command'], SYSTEM_PATH, cwd=cwd)
                            self.assertEqual((run.returncode, run.stdout, run.stderr), (0, '', ''))

    @unittest.skipUnless(shutil.which('sh'), 'sh fehlt')
    @unittest.skipIf(shutil.which('leno', path=SYSTEM_PATH), 'leno liegt im System-PATH')
    def test_finds_leno_from_go_install(self):
        # Wie der Mod: ohne leno im PATH zuerst $GOBIN, dann das erste $GOPATH/bin, dann ~/go/bin.
        answer = '{"systemMessage": "aus go install"}'
        for where in ('GOBIN', 'GOPATH', 'HOME'):
            with tempfile.TemporaryDirectory() as base:
                bin_dir = Path(base, 'go', 'bin') if where == 'HOME' else Path(base, 'bin')
                bin_dir.mkdir(parents=True)
                fake = bin_dir / 'leno'
                fake.write_text(f"#!/bin/sh\ncat >/dev/null; printf '%s\\n' '{answer}'\n", encoding='utf-8')
                fake.chmod(0o755)
                extra = {'GOBIN': {'GOBIN': str(bin_dir)},
                         'GOPATH': {'GOPATH': base + os.pathsep + '/nirgends'},
                         'HOME': {'HOME': base}}[where]
                for event in ('SessionStart', 'PreToolUse'):
                    for _, h in commands(event):
                        with self.subTest(where=where, event=event):
                            run = self.run_hook(h['command'], SYSTEM_PATH, extra_env=extra)
                            self.assertEqual(run.returncode, 0, run.stderr)
                            self.assertEqual(json.loads(run.stdout), json.loads(answer))

    def run_with_fake_leno(self, command, body):
        with tempfile.TemporaryDirectory() as bin_dir:
            fake = Path(bin_dir) / 'leno'
            fake.write_text('#!/bin/sh\n' + body + '\n', encoding='utf-8')
            fake.chmod(0o755)
            return self.run_hook(command, bin_dir + os.pathsep + SYSTEM_PATH)

    @unittest.skipUnless(shutil.which('sh'), 'sh fehlt')
    def test_exit_2_does_not_block(self):
        # Exit 2 hieße für Claude Code „blockieren“; leno liefert 2 bei Aufruffehlern
        # (älteres leno ohne `intent hook`) und bei Abstürzen. Dann warnen und durchlassen.
        for event in ('SessionStart', 'PreToolUse'):
            for _, h in commands(event):
                with self.subTest(event=event):
                    run = self.run_with_fake_leno(h['command'], 'echo "unbekannter Intent-Befehl" >&2; exit 2')
                    self.assertEqual(run.returncode, 0, run.stderr)
                    out = json.loads(run.stdout)
                    self.assertIn('leno zu alt oder abgestürzt', out['systemMessage'])
                    self.assertNotIn('hookSpecificOutput', out)

    @unittest.skipUnless(shutil.which('sh'), 'sh fehlt')
    def test_passes_leno_answer_and_exit_through(self):
        answer = '{"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny"}}'
        for event in ('SessionStart', 'PreToolUse'):
            for _, h in commands(event):
                with self.subTest(event=event):
                    run = self.run_with_fake_leno(h['command'], f"cat >/dev/null; printf '%s\\n' '{answer}'")
                    self.assertEqual(run.returncode, 0, run.stderr)
                    self.assertEqual(json.loads(run.stdout), json.loads(answer))
                    run = self.run_with_fake_leno(h['command'], 'echo kaputt >&2; exit 1')
                    self.assertEqual((run.returncode, run.stdout), (1, ''))
                    self.assertIn('kaputt', run.stderr)


if __name__ == '__main__':
    unittest.main()
