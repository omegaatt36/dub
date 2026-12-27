import base64
import json
import os
import unittest
from unittest.mock import patch

import github_app_token


class _FakeResponse:
    def __init__(self, payload):
        self._data = json.dumps(payload).encode("utf-8")

    def read(self):
        return self._data

    def __enter__(self):
        return self

    def __exit__(self, *args):
        return False


class GitHubAppTokenTest(unittest.TestCase):
    def test_build_jwt_structure(self):
        with patch("github_app_token.subprocess.check_output", return_value=b"sig") as mock_openssl:
            token = github_app_token.build_jwt("12345", "FAKE-PEM", now=1000)
        parts = token.split(".")
        self.assertEqual(len(parts), 3)
        pad = lambda s: s + "=" * (-len(s) % 4)
        header = json.loads(base64.urlsafe_b64decode(pad(parts[0])))
        payload = json.loads(base64.urlsafe_b64decode(pad(parts[1])))
        self.assertEqual(header, {"alg": "RS256", "typ": "JWT"})
        self.assertEqual(payload, {"iat": 940, "exp": 1540, "iss": "12345"})
        key_path = mock_openssl.call_args.args[0][-1]
        self.assertFalse(os.path.exists(key_path), "temporary PEM key must be removed")

    def test_mint_token_flow(self):
        seen = []

        def fake_urlopen(req, timeout=15):
            seen.append((req.method, req.full_url, req.get_header("Authorization")))
            if req.full_url.endswith("/installation"):
                return _FakeResponse({"id": 99})
            return _FakeResponse({"token": "ghs_ephemeral"})

        with patch("github_app_token.sign_rs256", return_value=b"sig"), patch(
            "github_app_token.urllib.request.urlopen", side_effect=fake_urlopen
        ):
            token = github_app_token.mint_token("42", "FAKE-PEM", "omegaatt36/dub")

        self.assertEqual(token, "ghs_ephemeral")
        self.assertEqual(len(seen), 2)
        self.assertEqual(seen[0][0], "GET")
        self.assertTrue(seen[0][1].endswith("/repos/omegaatt36/dub/installation"))
        self.assertEqual(seen[1][0], "POST")
        self.assertTrue(seen[1][1].endswith("/app/installations/99/access_tokens"))
        self.assertTrue(seen[0][2].startswith("Bearer "))

    def test_mint_token_validates_inputs(self):
        with self.assertRaises(ValueError):
            github_app_token.mint_token("", "PEM", "omegaatt36/dub")
        with self.assertRaises(ValueError):
            github_app_token.mint_token("1", "", "omegaatt36/dub")
        with self.assertRaises(ValueError):
            github_app_token.mint_token("1", "PEM", "invalid")

    def test_sign_rs256_cleans_temp_file_on_error(self):
        captured = {}

        def fail_openssl(cmd, input):
            captured["path"] = cmd[-1]
            self.assertEqual(os.stat(cmd[-1]).st_mode & 0o777, 0o600)
            raise RuntimeError("openssl failed")

        with patch("github_app_token.subprocess.check_output", side_effect=fail_openssl):
            with self.assertRaises(RuntimeError):
                github_app_token.sign_rs256(b"msg", "SECRET")
        self.assertFalse(os.path.exists(captured["path"]))
