"""Allow one patch-level runtime change on top of the latest stable release."""
import os
import re
import subprocess
import sys

RUNTIME_MODULES = ("github.com/a-h/templ", "golang.org/x/mod", "golang.org/x/sys", "golang.org/x/text")
VERSION = r"(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"


def parse(value):
    match = re.fullmatch(VERSION, value)
    if not match:
        raise ValueError(f"Expected a stable version, got {value!r}")
    return tuple(map(int, match.groups()))


def check_patch(before, after, old_sum, new_sum):
    if len(before.splitlines()) != len(after.splitlines()):
        raise ValueError("Unexpected go.mod structure")
    changed = [(a, b) for a, b in zip(before.splitlines(), after.splitlines()) if a != b]
    if len(changed) != 1:
        raise ValueError("Expected one changed requirement")
    old, new = changed[0]
    kind, version = old.split()
    other, target = new.split()
    if kind != other or kind not in ("go", *RUNTIME_MODULES):
        raise ValueError("Dependency requires manual review")
    prefix = "" if kind == "go" else "v"
    if not all(v.startswith(prefix) for v in (version, target)):
        raise ValueError("Invalid module version")
    if kind == "go" and version.count(".") == 1:
        version += ".0"
    a, b = (parse(v[len(prefix):]) for v in (version, target))
    if a[:2] != b[:2] or a >= b:
        raise ValueError("Expected a patch upgrade")
    if kind == "go" and old_sum != new_sum:
        raise ValueError("Unexpected checksum changes")
    for left, right, v in [(old_sum, new_sum, version), (new_sum, old_sum, target)]:
        for line in set(left.splitlines()) - set(right.splitlines()):
            module, checksum_version, digest = line.split()
            if module != kind or checksum_version not in (v, v + "/go.mod") or not digest.startswith("h1:"):
                raise ValueError("Unrelated checksum change")


def git(*args):
    return subprocess.check_output(["git", *args], text=True).rstrip("\n")


def candidate(ref, latest):
    if ref.startswith("refs/tags/v"):
        parse(ref[11:])
        return ref[10:]
    if not latest.startswith("v"):
        raise ValueError("Missing stable release")
    major, minor, patch = parse(latest[1:])
    if ref != f"refs/heads/release/{major}.{minor}":
        raise ValueError("Only the latest maintenance line can publish automatically")
    if git("rev-parse", "HEAD^1") != git("rev-parse", latest + "^{commit}"):
        raise ValueError("Expected a single squash or merge on the latest release")
    changed = git("diff", "--name-only", "--no-renames", latest, "HEAD").splitlines()
    if changed not in (["go.mod"], ["go.mod", "go.sum"]):
        raise ValueError("Unexpected files")
    for path in changed:
        if any(not git("ls-tree", rev, path).startswith("100644 blob ") for rev in (latest, "HEAD")):
            raise ValueError("Expected ordinary module files")
    check_patch(*(git("show", f"{rev}:{path}") for path in ("go.mod", "go.sum") for rev in (latest, "HEAD")))
    return f"v{major}.{minor}.{patch + 1}"


if __name__ == "__main__":
    print(candidate(os.environ["GITHUB_REF"], sys.argv[1]))
