"""Mint an ephemeral GitHub App installation token without third-party dependencies."""
import base64
import json
import os
import subprocess
import sys
import tempfile
import time
import urllib.request


def b64url(data):
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode("ascii")


def sign_rs256(message, pem_key):
    fd, path = tempfile.mkstemp(prefix="dub-app-key-", suffix=".pem")
    try:
        os.chmod(path, 0o600)
        with os.fdopen(fd, "w", encoding="utf-8") as handle:
            handle.write(pem_key)
        return subprocess.check_output(
            ["openssl", "dgst", "-sha256", "-sign", path],
            input=message,
        )
    finally:
        if os.path.exists(path):
            os.unlink(path)


def build_jwt(app_id, pem_key, now=None):
    current = int(time.time() if now is None else now)
    header = b64url(json.dumps({"alg": "RS256", "typ": "JWT"}, separators=(",", ":")).encode("utf-8"))
    payload = b64url(
        json.dumps(
            {"iat": current - 60, "exp": current + 540, "iss": str(app_id)},
            separators=(",", ":"),
        ).encode("utf-8")
    )
    signing_input = f"{header}.{payload}".encode("ascii")
    signature = b64url(sign_rs256(signing_input, pem_key))
    return f"{header}.{payload}.{signature}"


def _request_json(url, jwt, method="GET", body=None):
    headers = {
        "Authorization": f"Bearer {jwt}",
        "Accept": "application/vnd.github+json",
        "X-GitHub-Api-Version": "2022-11-28",
        "User-Agent": "dub-release-bot",
    }
    data = None
    if body is not None:
        data = json.dumps(body).encode("utf-8")
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    with urllib.request.urlopen(req, timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8"))


def mint_token(app_id, pem_key, repository, api_url="https://api.github.com"):
    if not app_id or not pem_key or "/" not in repository:
        raise ValueError("DUB_APP_ID, DUB_APP_PRIVATE_KEY, and owner/repo GITHUB_REPOSITORY are required")
    base = api_url.rstrip("/")
    token_jwt = build_jwt(app_id, pem_key)
    installation = _request_json(f"{base}/repos/{repository}/installation", token_jwt)
    installation_id = installation.get("id")
    if not installation_id:
        raise RuntimeError("GitHub App installation ID missing from response")
    access = _request_json(
        f"{base}/app/installations/{installation_id}/access_tokens",
        token_jwt,
        method="POST",
        body={},
    )
    token = access.get("token")
    if not token:
        raise RuntimeError("GitHub App installation token missing from response")
    return token


def main():
    token = mint_token(
        os.environ.get("DUB_APP_ID", ""),
        os.environ.get("DUB_APP_PRIVATE_KEY", ""),
        os.environ.get("GITHUB_REPOSITORY", ""),
        os.environ.get("GITHUB_API_URL", "https://api.github.com"),
    )
    sys.stdout.write(token)


if __name__ == "__main__":
    main()
