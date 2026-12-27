"""Track vendored htmx.min.js in SPDX SBOMs and query OSV for known CVEs."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys
import urllib.request

HTMX_SPDX_ID = "SPDXRef-Package-npm-htmx.org"


def read_htmx_pin(taskfile_path="build/Taskfile.yml"):
    text = Path(taskfile_path).read_text(encoding="utf-8")
    ver_match = re.search(r"^\s*HTMX_VERSION:\s*([0-9]+\.[0-9]+\.[0-9]+)\s*$", text, re.MULTILINE)
    sha_match = re.search(r"^\s*HTMX_SHA256:\s*([0-9a-f]{64})\s*$", text, re.MULTILINE)
    if not ver_match or not sha_match:
        raise ValueError("HTMX_VERSION or HTMX_SHA256 missing in build/Taskfile.yml")
    return ver_match.group(1), sha_match.group(1)


def verify_vendor_sha(vendor_path, expected_sha):
    actual = hashlib.sha256(Path(vendor_path).read_bytes()).hexdigest()
    if actual != expected_sha:
        raise ValueError(f"htmx.min.js SHA-256 mismatch: expected {expected_sha}, got {actual}")
    return actual


def inject_spdx(spdx_path, taskfile_path="build/Taskfile.yml", vendor_path="web/static/js/htmx.min.js"):
    version, expected_sha = read_htmx_pin(taskfile_path)
    verify_vendor_sha(vendor_path, expected_sha)
    path = Path(spdx_path)
    doc = json.loads(path.read_text(encoding="utf-8"))
    packages = doc.setdefault("packages", [])
    packages[:] = [pkg for pkg in packages if pkg.get("SPDXID") != HTMX_SPDX_ID]
    packages.append(
        {
            "name": "htmx.org",
            "SPDXID": HTMX_SPDX_ID,
            "versionInfo": version,
            "supplier": "NOASSERTION",
            "downloadLocation": f"https://unpkg.com/htmx.org@{version}/dist/htmx.min.js",
            "filesAnalyzed": False,
            "checksums": [{"algorithm": "SHA256", "checksumValue": expected_sha}],
            "licenseConcluded": "NOASSERTION",
            "licenseDeclared": "0BSD",
            "copyrightText": "NOASSERTION",
            "externalRefs": [
                {
                    "referenceCategory": "PACKAGE-MANAGER",
                    "referenceType": "purl",
                    "referenceLocator": f"pkg:npm/htmx.org@{version}",
                }
            ],
        }
    )
    rels = doc.setdefault("relationships", [])
    root_id = "SPDXRef-DOCUMENT"
    for pkg in packages:
        spdx_id = pkg.get("SPDXID", "")
        if spdx_id.startswith("SPDXRef-DocumentRoot-File-"):
            root_id = spdx_id
            break
    rels[:] = [rel for rel in rels if rel.get("relatedSpdxElement") != HTMX_SPDX_ID]
    rels.append(
        {
            "spdxElementId": root_id,
            "relatedSpdxElement": HTMX_SPDX_ID,
            "relationshipType": "CONTAINS",
        }
    )
    path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")


def check_osv(version, osv_url="https://api.osv.dev/v1/query"):
    body = json.dumps({"package": {"name": "htmx.org", "ecosystem": "npm"}, "version": version}).encode("utf-8")
    req = urllib.request.Request(
        osv_url,
        data=body,
        headers={"Content-Type": "application/json", "User-Agent": "dub-security-check"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=15) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    vulns = data.get("vulns") or []
    if vulns:
        for vuln in vulns:
            vid = vuln.get("id", "unknown")
            summary = vuln.get("summary", "")
            print(f"::error::htmx.org@{version} vulnerability: {vid} {summary}", file=sys.stderr)
        return 3
    return 0


def main(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("spdx", nargs="?", help="Path to SPDX JSON document to augment")
    parser.add_argument("--taskfile", default="build/Taskfile.yml")
    parser.add_argument("--vendor", default="web/static/js/htmx.min.js")
    parser.add_argument("--check-osv", action="store_true")
    args = parser.parse_args(argv)

    version, expected_sha = read_htmx_pin(args.taskfile)
    verify_vendor_sha(args.vendor, expected_sha)
    if args.check_osv:
        return check_osv(version)
    if not args.spdx:
        parser.error("spdx path is required unless --check-osv is specified")
    inject_spdx(args.spdx, args.taskfile, args.vendor)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
