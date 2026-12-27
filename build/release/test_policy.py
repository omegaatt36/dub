import unittest
from unittest.mock import patch

from policy import candidate, check_patch


class PolicyTest(unittest.TestCase):
    def test_tag(self):
        self.assertEqual(candidate("refs/tags/v1.2.3", ""), "v1.2.3")
        for tag in ["v1.0.0-beta", "v01.2.0", "v1.2", "v1.2.3/other"]:
            with self.assertRaises(ValueError):
                candidate("refs/tags/" + tag, "")

    def test_runtime_patch(self):
        check_patch("go 1.27", "go 1.27.6", "", "")
        check_patch("go 1.27.5", "go 1.27.6", "", "")
        dep = "golang.org/x/sys "
        check_patch(dep+"v0.51.0", dep+"v0.51.1", dep+"v0.51.0 h1:a", dep+"v0.51.1 h1:b")

    def test_reject(self):
        for before, after, checksum in [
            ("go 1.27.5", "go 1.28.0", ""), ("go 1.27.5", "go 1.27.4", ""),
            ("go 1.27.5", "go 1.27.6", "extra v1.2.3 h1:a"),
            ("go 1.27.5", "go 1.27.6\nreplace foo => bar", ""),
            ("github.com/wailsapp/wails/v3 v3.1.0", "github.com/wailsapp/wails/v3 v3.1.1", "")
        ]:
            with self.assertRaises(ValueError):
                check_patch(before, after, "", checksum)

    @patch("policy.git")
    def test_maintenance(self, git):
        ref = "refs/heads/release/0.6"
        with self.assertRaises(ValueError):
            candidate(ref, "v0.7.0")
        git.side_effect = ["a", "b"]
        with self.assertRaises(ValueError):
            candidate(ref, "v0.6.9")
        git.side_effect = ["a", "a", "go.mod\nmain.go"]
        with self.assertRaises(ValueError):
            candidate(ref, "v0.6.9")
        git.side_effect = ["a", "a", "go.mod", "100644 blob a", "100644 blob b",
                           "go 1.27.5", "go 1.27.6", "", ""]
        self.assertEqual(candidate(ref, "v0.6.9"), "v0.6.10")
