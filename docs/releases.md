# Release operations

## Enable maintenance

The first stable tag must contain these workflows and scripts. The existing v0.6.9 tag predates them.
Use a reviewed commit with an explicit Go patch version. Prepare any urgent fix for an older tag separately.

1. Protect `main`, `release/*`, and `v*` tags. Limit tag creation to maintainers and the release workflow.
2. Enable dependency review and Dependabot security updates. Create the `security-patch` label.
3. Require both OS test jobs, the browser job, and dependency review for maintenance patches.
4. Configure the `release` environment. Allow protected maintenance branches and release tags.
5. Publish the reviewed baseline with a stable `vMAJOR.MINOR.PATCH` tag.
6. Create `release/MAJOR.MINOR` at that exact tag. Keep feature work on `main`.
7. Set the Actions secret `DUB_PATCH_TOKEN` for a dedicated bot restricted to this repository.
   The bot needs contents and pull request write access, including permission to apply the label.
   Do not give the bot permission to bypass branch protection.
8. Run **Stable security maintenance** manually. Check its logs before you enable automatic merging or publication.
9. To allow automatic merging, enable repository auto-merge and set `DUB_AUTO_MERGE=true`.
10. To allow automatic publication, set `DUB_AUTO_RELEASE=true`. Environment approval rules still apply.

Use repository variables for both switches. Leave both unset for manual review and tag creation.
A separate token lets bot pushes trigger CI. Rotate it before expiry.

## Security updates

Daily CI checks the default branch on macOS and Linux. Stable maintenance checks the latest release source on Linux.
The stable check uses the toolchain from the release's go.mod. It cannot determine the exact contents of an older binary.

After a finding, the job tries a Go patch and then individual patches for templ, x/mod, x/sys, and x/text.
It tests each change against the original release. Only a single patch that clears the check can generate a PR.
The job fails if no patch qualifies. Review the failure in Actions and prepare a manual fix.
Wails, tool dependencies, transitive changes, and minor or major upgrades require manual review.
Dependabot manages routine updates separately.

The bot targets the maintenance branch only when it still points to the latest release.
Merge by squash or merge commit. The release job verifies the merged PR, label, branch, parent commit, and file changes.
A manual maintenance PR with the same label and eligible changes can also trigger publication.
After release, apply the fix to main. For a new minor version, create a new maintenance branch.

## Verify the release

Release runs CI against the candidate commit. Each builder checks the extracted binary, architecture, and embedded metadata.
The macOS builder checks both bundle versions and the ad-hoc signature. The Linux builder tests the per-user installer.
The commit timestamp supplies the build date. Local builds default to 0.0.0 unless you set `DUB_VERSION`.
Set `DUB_COMMIT` and `DUB_BUILD_DATE` to include local build metadata.

The release contains two DMGs, two Linux archives, two Debian packages, a Finder archive, and four SPDX inventories.
Each inventory describes one Go binary. It excludes system libraries and external resources that Syft cannot identify.
GitHub attests the files before publication. The job checks SHA-256 digests before and after publication.
These attestations do not provide Apple notarization.

Download all assets into an empty directory. For example, replace the sample tag with the published version.

```sh
gh release download v0.7.0 --repo omegaatt36/dub
shasum -a 256 -c SHA256SUMS.txt
gh attestation verify Dub-darwin-arm64.dmg --repo omegaatt36/dub
```

## Recover from a failed release

- If packaging fails, inspect the matrix job. Fix the cause before you retry.
- If a draft upload fails, rerun the failed job. It checks the tag commit and replaces draft assets only.
- If publication succeeds but verification fails, check the public files against the attestation and original digests.
- If a release is defective, disable both switches. Mark the last verified release as latest after review.
- Publish a new patch for the correction. Never move a published tag.
- Before downgrading Dub, resolve any pending rename journal with a compatible version. Preserve the journal and temporary files.
