import contextlib
import io
import json
import os
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import claude_mengpo as m


class Sandbox(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name).resolve()
        self.base = self.home / ".claude"
        self.base.mkdir()
        env = {
            "HOME": str(self.home),
            "USERPROFILE": str(self.home),
            "CLAUDE_CONFIG_DIR": "",
            "LOCALAPPDATA": str(self.home / "local"),
            "APPDATA": str(self.home / "roaming"),
            "ProgramData": str(self.home / "system"),
        }
        env.update(dict.fromkeys(m.PROVIDERS, ""))
        self.start(patch.dict(os.environ, env))
        self.start(patch.object(Path, "home", return_value=self.home))
        self.auth = self.start(patch.object(m, "auth"))
        self.ps = self.start(patch.object(m, "ps", return_value=""))
        self.log = io.StringIO()
        self.start(contextlib.redirect_stdout(self.log))
        self.start(contextlib.redirect_stderr(self.log))

    def start(self, ctx):
        result = ctx.__enter__()
        self.addCleanup(ctx.__exit__, None, None, None)
        return result

    def put(self, name, value="fixture"):
        path = self.home / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(value, encoding="utf-8")
        return path

    def cli(self, args):
        return m.main(args.split())

    def test_reset_and_verify(self):
        files = [
            self.put(
                n,
                '{"knownAccounts":["private"],"projects":{"p":9007199254740993},'
                '"cachedFlags":true,"mcpServers":{},"oauthAccount":{}}',
            )
            for n in (
                ".claude.json",
                ".claude.json.backup",
                ".claude/.claude.json",
                ".claude/backups/.claude.json.backup.12",
            )
        ]
        creds = self.put(
            ".claude/.credentials.json", '{"claudeAiOauth":{},"other":"keep"}'
        )
        keep = [
            self.put(".claude/" + n)
            for n in [
                "settings.json",
                "skills/a",
                "history.jsonl",
                "projects/p",
                "backups/other",
                "CLAUDE.md",
            ]
        ]
        discard = [
            self.put(".claude/" + n)
            for n in [
                "cache/data",
                "debug/log",
                "daemon.log",
                "telemetry/item",
                "stats-cache.json",
            ]
        ]
        self.assertEqual(self.cli("reset"), 0)
        self.assertIn("knownAccounts", files[0].read_text())
        self.assertEqual(self.cli("verify reset"), 1)
        self.assertEqual(self.cli("reset --yes"), 0)
        for file in files:
            self.assertEqual(
                json.loads(file.read_bytes()),
                {"projects": {"p": 9007199254740993}, "mcpServers": {}},
            )
        self.assertEqual(json.loads(creds.read_bytes()), {"other": "keep"})
        self.assertTrue(all(p.read_text() == "fixture" for p in keep))
        self.assertTrue(all(not p.exists() for p in discard))
        self.assertEqual(self.cli("verify reset"), 0)
        self.assertEqual(self.cli("reset --yes"), 0)
        self.assertNotIn("private", self.log.getvalue())

    def test_invalid_config_before_modification(self):
        cache = self.put(".claude/cache/data")
        for invalid in ("not json", "[]", '{"a":1,"a":2}'):
            self.put(".claude/.credentials.json", invalid)
            with self.assertRaises(ValueError):
                self.cli("reset --yes")
            self.assertTrue(cache.exists())

    def test_custom_config_isolation(self):
        home = self.put(".claude.json", '{"knownAccounts":[]}')
        os.environ["CLAUDE_CONFIG_DIR"] = str(self.home / "alternative")
        cache = self.put("alternative/cache/data")
        with self.assertRaises(ValueError):
            self.cli("reset --yes")
        creds = self.put("alternative/.credentials.json", '{"claudeAiOauth":{}}')
        self.assertEqual(self.cli("reset --yes"), 0)
        self.assertFalse(creds.exists() or cache.exists())
        self.assertIn("knownAccounts", home.read_text())

    def test_changed_config(self):
        p = self.put(".claude.json", '{"oauthAccount":{}}')
        plan = m.code_plan(True)
        p.write_text('{"projects":{}}')
        with self.assertRaises(ValueError):
            plan[0].run()
        self.assertIn("projects", p.read_text())

    def test_links(self):
        protected = self.put("elsewhere/a")
        try:
            (self.base / "cache").symlink_to(protected.parent, target_is_directory=True)
        except OSError as exc:
            self.skipTest(str(exc))
        for action in ("clean --yes", "reset --yes"):
            with self.assertRaises(ValueError):
                self.cli(action)
        self.assertTrue(protected.exists())

    def test_light_clean(self):
        keep = self.put(".claude/cache/keep")
        known = self.put(".claude/cache/model-catalog/example.json")
        for action in ("clean", "switch", "logout", "scan"):
            self.assertEqual(self.cli(action), 0)
        self.auth.assert_not_called()
        self.assertTrue(known.exists())
        self.assertEqual(self.cli("verify"), 1)
        self.assertEqual(self.cli("switch --yes"), 0)
        self.assertEqual(
            [c.args[0] for c in self.auth.call_args_list], ["logout", "login"]
        )
        self.assertFalse(known.exists())
        self.assertTrue(keep.exists())
        self.assertEqual(self.cli("verify"), 0)

    def test_logout_failure(self):
        p = self.put(".claude/cache/changelog.md")
        self.auth.side_effect = subprocess.CalledProcessError(1, "test")
        with self.assertRaises(subprocess.CalledProcessError):
            self.cli("switch --yes")
        self.auth.assert_called_once_with("logout")
        self.assertTrue(p.exists())
        os.environ["ANTHROPIC_API_KEY"] = "fixture"
        with self.assertRaises(ValueError):
            self.cli("switch --yes")

    @patch.object(m.sys, "platform", "win32")
    def test_windows(self):
        data = self.put("local/Claude-Data/test")
        cli = self.put("local/claude-cli-nodejs/test")
        log = self.put("system/Claude/Logs/cowork-service.log")
        state = {"installed": True, "fail": True, "protocol": True}

        def ps(script):
            if "Remove-AppxPackage" in script:
                if state["fail"]:
                    raise ValueError("failed")
                state["installed"] = False
            elif "Get-AppxPackage" in script and state["installed"]:
                return "installed"
            elif "Remove-Item" in script:
                state["protocol"] = False
            elif "HKCU" in script and state["protocol"]:
                return "found"
            return ""

        self.ps.side_effect = ps
        self.assertEqual(self.cli("uninstall"), 0)
        self.assertTrue(state["installed"])
        self.assertEqual(self.cli("uninstall --yes"), 1)
        self.assertTrue(data.exists())
        state["fail"] = False
        self.assertEqual(self.cli("uninstall --yes"), 0)
        self.assertFalse(data.exists() or log.exists() or state["protocol"])
        self.assertTrue(cli.exists())
        self.assertEqual(self.cli("verify desktop"), 0)

    @patch.object(m.sys, "platform", "linux")
    def test_linux(self):
        path = self.put(".config/Claude/test")
        with self.assertRaises(ValueError):
            self.cli("uninstall --yes")
        self.assertTrue(path.exists())
        self.assertEqual(self.cli("desktop --yes"), 0)
        self.assertFalse(path.exists())

    def test_strict_arguments(self):
        for args in ("reset --y", "scan --yes", "verify reset --yes", "clean --force"):
            with self.assertRaises(SystemExit):
                self.cli(args)

    @patch.object(m.sys, "platform", "darwin")
    def test_mac(self):
        self.start(
            patch.object(m, "mac_app_dirs", return_value=(self.home / "Applications",))
        )
        meta = self.put("Applications/Claude.app/Contents/Info.plist")
        data = self.put("Library/Application Support/Claude/test")
        meta.write_bytes(m.plistlib.dumps({"CFBundleIdentifier": "other"}))
        with self.assertRaises(ValueError):
            self.cli("uninstall --yes")
        self.assertTrue(data.exists())
        meta.write_bytes(
            m.plistlib.dumps({"CFBundleIdentifier": "com.anthropic.claudefordesktop"})
        )
        self.assertEqual(self.cli("uninstall"), 0)
        self.assertTrue(meta.exists())
        self.assertEqual(self.cli("uninstall --yes"), 0)
        self.assertFalse(meta.exists() or data.exists())

    def test_permission_failure(self):
        data = self.put(".claude/debug/log")
        with patch.object(m.shutil, "rmtree", side_effect=PermissionError("denied")):
            self.assertEqual(self.cli("reset --yes"), 1)
        self.assertTrue(data.exists())
        self.assertIn("denied", self.log.getvalue())
