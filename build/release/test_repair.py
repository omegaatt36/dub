import os
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import patch

from repair import repair


class RepairTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.addCleanup(os.chdir, os.getcwd())
        os.chdir(temp.name)
        self.reset_module()
        Path("go.sum").write_text("")

    def fake(self, cmd, **kwargs):
        mod = Path("go.mod")
        if cmd[:3] == ["go", "mod", "edit"]:
            mod.write_text(mod.read_text().replace("1.27.5", "1.27.6"))
        elif cmd == ["go", "get", "golang.org/x/sys@patch"]:
            mod.write_text(mod.read_text().replace("v0.51.0", "v0.51.1"))
        elif cmd[0] == "check":
            self.checks.append((tuple(cmd[1:]), kwargs.get("env", {}).get("GOOS")))
            return SimpleNamespace(returncode=next(self.results))

    def test_toolchain(self):
        self.checks = []
        self.results = iter([0, 0])
        with patch("repair.subprocess.run", self.fake):
            self.assertEqual(repair("check", "go1.27.5", "go1.27.6"), "go")
        self.assertEqual(self.checks, [(("./...",), None), (("./internal/...", "./app/..."), "darwin")])

    def test_darwin_finding_blocks_incomplete_patch(self):
        self.checks = []
        self.results = iter([0, 3, 0, 0])
        with patch("repair.subprocess.run", self.fake):
            self.assertEqual(repair("check", "go1.27.5", "go1.27.6"), "golang.org/x/sys")
        self.assertIn("go 1.27.5", Path("go.mod").read_text())

    def test_module_only(self):
        self.checks = []
        self.results = iter([3, 0, 0, 0])
        with patch("repair.subprocess.run", self.fake):
            self.assertEqual(repair("check", "go1.27.5", "go1.27.6"), "golang.org/x/sys")
        self.assertIn("go 1.27.5", Path("go.mod").read_text())

    def test_no_fix_or_scanner_error(self):
        for results in [[3, 0, 3, 0], [1]]:
            self.checks = []
            self.results = iter(results)
            self.reset_module()
            with patch("repair.subprocess.run", self.fake), self.assertRaises(RuntimeError):
                repair("check", "go1.27.5", "go1.27.6")

    def reset_module(self):
        Path("go.mod").write_text("go 1.27.5\nrequire (\n\tgolang.org/x/sys v0.51.0\n)\n")
