"""Try a single runtime patch in an isolated release checkout."""
import os
from pathlib import Path
import subprocess

from policy import check_patch, RUNTIME_MODULES


def audit(scanner, env):
    status = subprocess.run([scanner, "./..."], env=env, check=False).returncode
    if status not in (0, 3):
        return status
    darwin_env = dict(env, GOOS="darwin", CGO_ENABLED="0")
    darwin_status = subprocess.run([scanner, "./internal/...", "./app/..."], env=darwin_env, check=False).returncode
    if darwin_status not in (0, 3):
        return darwin_status
    if status == 0 and darwin_status == 0:
        return 0
    return 3


def repair(scanner, old_go, latest_go):
    mod, sums = Path("go.mod"), Path("go.sum")
    before, checksums = mod.read_text(), sums.read_text()
    for module in ["go", *RUNTIME_MODULES]:
        mod.write_text(before)
        sums.write_text(checksums)
        env = dict(os.environ, GOTOOLCHAIN=latest_go if module == "go" else old_go)
        if module == "go":
            if latest_go == old_go:
                continue
            subprocess.run(["go", "mod", "edit", "-go=" + latest_go[2:]], env=env, check=True)
        else:
            subprocess.run(["go", "get", module + "@patch"], env=env, check=True)
            subprocess.run(["go", "mod", "tidy"], env=env, check=True)
        try:
            check_patch(before, mod.read_text(), checksums, sums.read_text())
        except ValueError:
            continue
        status = audit(scanner, env)
        if status == 0:
            check_patch(before, mod.read_text(), checksums, sums.read_text())
            return module
        if status != 3:
            raise RuntimeError("Could not verify the patch")
    mod.write_text(before)
    sums.write_text(checksums)
    raise RuntimeError("No single approved patch resolved all findings. Review the stable release.")


if __name__ == "__main__":
    runner = Path(os.environ["RUNNER_TEMP"])
    module = repair(str(runner / "check"), os.environ["OLD_GO"], os.environ["LATEST_GO"])
    print("Verified patch for", module)
    (runner / "maintenance.patch").write_bytes(
        subprocess.check_output(["git", "diff", "HEAD", "--", "go.mod", "go.sum"])
    )
