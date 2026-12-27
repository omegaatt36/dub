import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import sbom_vendor


class _FakeResponse:
    def __init__(self, payload):
        self._data = json.dumps(payload).encode("utf-8")

    def read(self):
        return self._data

    def __enter__(self):
        return self

    def __exit__(self, *args):
        return False


class SbomVendorTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.vendor = self.root / "htmx.min.js"
        self.vendor.write_bytes(b"htmx-contents")
        self.digest = hashlib.sha256(b"htmx-contents").hexdigest()
        self.taskfile = self.root / "Taskfile.yml"
        self.taskfile.write_text(f"vars:\n  HTMX_VERSION: 4.0.0\n  HTMX_SHA256: {self.digest}\n")
        self.spdx = self.root / "dub.spdx.json"
        self.spdx.write_text(
            json.dumps(
                {
                    "spdxVersion": "SPDX-2.3",
                    "packages": [{"name": "dub", "SPDXID": "SPDXRef-DocumentRoot-File-dub"}],
                    "relationships": [],
                }
            )
        )

    def test_inject_spdx_is_idempotent(self):
        sbom_vendor.inject_spdx(self.spdx, self.taskfile, self.vendor)
        sbom_vendor.inject_spdx(self.spdx, self.taskfile, self.vendor)
        doc = json.loads(self.spdx.read_text())
        htmx = [pkg for pkg in doc["packages"] if pkg["name"] == "htmx.org"]
        self.assertEqual(len(htmx), 1)
        self.assertEqual(htmx[0]["versionInfo"], "4.0.0")
        self.assertEqual(htmx[0]["checksums"][0]["checksumValue"], self.digest)
        self.assertEqual(htmx[0]["externalRefs"][0]["referenceLocator"], "pkg:npm/htmx.org@4.0.0")
        rels = [rel for rel in doc["relationships"] if rel["relatedSpdxElement"] == sbom_vendor.HTMX_SPDX_ID]
        self.assertEqual(len(rels), 1)
        self.assertEqual(rels[0]["spdxElementId"], "SPDXRef-DocumentRoot-File-dub")

    def test_rejects_sha_mismatch(self):
        self.vendor.write_bytes(b"tampered")
        with self.assertRaises(ValueError):
            sbom_vendor.inject_spdx(self.spdx, self.taskfile, self.vendor)

    def test_check_osv_reports_vulns(self):
        with patch("sbom_vendor.urllib.request.urlopen", return_value=_FakeResponse({})):
            self.assertEqual(sbom_vendor.check_osv("4.0.0"), 0)
        with patch(
            "sbom_vendor.urllib.request.urlopen",
            return_value=_FakeResponse({"vulns": [{"id": "GHSA-test", "summary": "xss"}]}),
        ):
            self.assertEqual(sbom_vendor.check_osv("4.0.0"), 3)
