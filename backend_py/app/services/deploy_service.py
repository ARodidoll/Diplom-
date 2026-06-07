from __future__ import annotations

import json
import shutil
import socket
import subprocess
import tempfile
import zipfile
import time
import io
import logging
import re
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlparse

import httpx
from fastapi import status

from app.config import Settings
from app.crypto import CryptoError, decrypt_access_token
from app.db import db
from app.services.runtime_logs import append_log, set_log


logging.getLogger("paramiko").setLevel(logging.ERROR)


_TRANSIENT_DOCKER_ERRORS = (
    "no such host",
    "tls handshake timeout",
    "i/o timeout",
    "context canceled",
    "temporary failure in name resolution",
)


def _parse_github_repo(repo_url: str) -> tuple[str, str]:
    u = urlparse(repo_url.strip())
    if "github.com" not in (u.netloc or ""):
        raise ValueError("unsupported repository host")
    clean_path = (u.path or "").removesuffix(".git").strip("/")
    parts = clean_path.split("/")
    if len(parts) < 2 or not parts[0] or not parts[1]:
        raise ValueError("invalid github repository url")
    return parts[0], parts[1]


async def _download_repo_archive(repo_url: str, default_branch: str | None, access_token: str, dest_dir: Path) -> tuple[int, str | None, Path | None]:
    try:
        owner, repo_name = _parse_github_repo(repo_url)
    except Exception:
        return status.HTTP_400_BAD_REQUEST, "bad_repo_url", None

    if default_branch:
        archive_url = f"https://api.github.com/repos/{owner}/{repo_name}/zipball/{default_branch}"
    else:
        archive_url = f"https://api.github.com/repos/{owner}/{repo_name}/zipball"

    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {access_token}",
    }

    try:
        async with httpx.AsyncClient(timeout=60.0, follow_redirects=True) as client:
            resp = await client.get(archive_url, headers=headers)
    except Exception as exc:
        return status.HTTP_502_BAD_GATEWAY, f"clone_failed: network error reaching GitHub API: {exc}", None

    if resp.status_code in {401, 403}:
        return status.HTTP_403_FORBIDDEN, "private_repo_no_access: GitHub token invalid or missing repo access", None
    if resp.status_code == 404:
        return status.HTTP_404_NOT_FOUND, f"clone_failed: repository not found ({archive_url})", None
    if resp.status_code < 200 or resp.status_code >= 300:
        return status.HTTP_502_BAD_GATEWAY, f"clone_failed: GitHub API returned HTTP {resp.status_code}", None

    zip_path = dest_dir / "repo.zip"
    zip_path.write_bytes(resp.content)

    extract_dir = dest_dir / "repo"
    extract_dir.mkdir(parents=True, exist_ok=True)

    try:
        with zipfile.ZipFile(zip_path, "r") as zf:
            zf.extractall(extract_dir)
    except Exception as exc:
        return status.HTTP_502_BAD_GATEWAY, f"clone_failed: zip extraction failed: {exc}", None

    subdirs = [p for p in extract_dir.iterdir() if p.is_dir()]
    if len(subdirs) == 1:
        return status.HTTP_200_OK, None, subdirs[0]
    return status.HTTP_200_OK, None, extract_dir


def _sanitize_slug(name: str) -> str:
    s = "".join(ch.lower() if ch.isalnum() else "-" for ch in name.strip())
    while "--" in s:
        s = s.replace("--", "-")
    s = s.strip("-")
    if len(s) > 50:
        s = s[:50].strip("-")
    return s or "app"


def _normalize_app_dir(v: str | None) -> str:
    s = (v or "").strip().replace("\\", "/")
    s = s.removeprefix("./").strip("/")
    if not s or ".." in s:
        return ""
    return s


def _patch_node_dockerfile_prefix(repo_root: Path, app_dir: str) -> None:
    app = _normalize_app_dir(app_dir)
    if not app:
        return
    dockerfile = repo_root / "Dockerfile"
    if not dockerfile.exists():
        return
    try:
        text = dockerfile.read_text(encoding="utf-8", errors="ignore")
    except Exception:
        return

    # Align stale/generated Dockerfiles with selected project subdirectory.
    replaced = re.sub(r"--prefix\s+['\"][^'\"]+['\"]", f"--prefix '{app}'", text)
    if replaced != text:
        dockerfile.write_text(replaced, encoding="utf-8")


def _node_dockerfile_base_override(repo_root: Path) -> str:
    dockerfile = repo_root / "Dockerfile"
    if not dockerfile.exists():
        return ""
    try:
        text = dockerfile.read_text(encoding="utf-8", errors="ignore")
    except Exception:
        return ""

    # Vite 7+ projects fail on node:18; upgrade runtime base for remote build.
    if re.search(r"(?im)^\s*from\s+node:18(?:[^\s]*)", text):
        return "node:22-alpine"
    return ""


def _is_transient_docker_error(output: str) -> bool:
    low = output.lower()
    return any(mark in low for mark in _TRANSIENT_DOCKER_ERRORS)


def _run_docker_with_retry(repo_root: Path, args: list[str], timeout_seconds: int, op_label: str) -> tuple[bool, str | None]:
    last_output = ""
    for attempt in range(1, 4):
        try:
            proc = subprocess.run(
                ["docker", *args],
                cwd=str(repo_root),
                capture_output=True,
                text=True,
                timeout=max(30, timeout_seconds),
                check=False,
            )
        except FileNotFoundError:
            return False, "docker_cli_not_found"
        except subprocess.TimeoutExpired:
            last_output = f"{op_label} timed out"
            if attempt < 3:
                time.sleep(attempt * 2)
                continue
            return False, last_output
        except Exception as exc:
            return False, f"{op_label} failed: {exc}"

        if proc.returncode == 0:
            return True, None

        output = (proc.stdout or "") + "\n" + (proc.stderr or "")
        last_output = output.strip()[:1200]
        if attempt < 3 and _is_transient_docker_error(output):
            time.sleep(attempt * 2)
            continue
        return False, f"{op_label} failed: {last_output}"

    return False, f"{op_label} failed: {last_output}" if last_output else f"{op_label} failed"


def _validate_local_k8s_runtime_config(settings: Settings) -> tuple[bool, str | None]:
    if settings.deploy_mock:
        return True, None
    if not settings.container_registry:
        return False, "registry_not_configured"
    if not settings.gitops_repo_url:
        return False, "gitops_remote_not_configured"
    if not settings.gitops_auth_token:
        return False, "gitops_token_not_configured"
    if not settings.argocd_server_url or not settings.argocd_auth_token:
        return False, "argocd_not_configured"
    if shutil.which("docker") is None:
        return False, "deploy_failed: docker_cli_not_found"
    return True, None


def _decode_secret_maybe_encrypted(raw_value: str | None, enc_key: str) -> str:
    value = (raw_value or "").strip()
    if not value:
        return ""
    try:
        return decrypt_access_token(value, enc_key)
    except Exception:
        return value


def _ensure_tcp_reachable(host: str, port: int, timeout_seconds: float = 8.0) -> tuple[bool, str | None]:
    try:
        with socket.create_connection((host, port), timeout=timeout_seconds):
            return True, None
    except Exception as exc:
        return False, f"tcp_connect_failed ({host}:{port}): {exc}"


def _probe_ssh_banner(host: str, port: int, timeout_seconds: float = 3.0) -> tuple[bool, str | None]:
    try:
        with socket.create_connection((host, port), timeout=timeout_seconds) as sock:
            sock.settimeout(timeout_seconds)
            data = sock.recv(256)
            if not data:
                return False, "ssh server accepted TCP but did not send protocol banner"
            banner = data.decode("utf-8", errors="ignore").strip()
            if not banner.startswith("SSH-"):
                return False, f"non-ssh banner received: {banner[:80]}"
            return True, None
    except socket.timeout:
        return False, "ssh banner timeout"
    except Exception as exc:
        return False, f"ssh banner probe failed: {exc}"


def _is_remote_http_reachable(host: str, port: int, timeout_seconds: float = 5.0) -> tuple[bool, str | None]:
    try:
        with socket.create_connection((host, port), timeout=timeout_seconds):
            return True, None
    except Exception as exc:
        return False, f"http endpoint is not reachable from deploy runner ({host}:{port}): {exc}"


def _shell_quote(v: str) -> str:
    return "'" + v.replace("'", "'\"'\"'") + "'"


def _load_private_key_paramiko(paramiko_mod: object, private_key: str, passphrase: str | None):
    key_stream = io.StringIO(private_key)
    password = passphrase if passphrase else None
    key_classes = [
        getattr(paramiko_mod, "RSAKey", None),
        getattr(paramiko_mod, "Ed25519Key", None),
        getattr(paramiko_mod, "ECDSAKey", None),
    ]
    last_err: Exception | None = None
    for key_cls in key_classes:
        if key_cls is None:
            continue
        try:
            key_stream.seek(0)
            return key_cls.from_private_key(key_stream, password=password)
        except Exception as exc:
            last_err = exc
    if last_err:
        raise last_err
    raise RuntimeError("ssh_private_key_invalid")


def _deploy_remote_ssh(
    *,
    project_id: str,
    repo_url: str,
    default_branch: str | None,
    github_token: str,
    remote_host: str,
    remote_port: int,
    remote_user: str,
    remote_auth_type: str,
    remote_password_raw: str,
    remote_private_key_raw: str,
    remote_key_passphrase_raw: str,
    detected_port: int,
    access_token_enc_key: str,
    node_run_override_args: list[str] | None = None,
    dockerfile_node_base_override: str | None = None,
) -> tuple[bool, dict]:
    set_log(project_id, "[remote] starting remote deploy\n")
    ok, tcp_err = _ensure_tcp_reachable(remote_host, remote_port)
    if not ok:
        append_log(project_id, f"[remote] tcp preflight failed: {tcp_err}\n")
        return False, {"error": "remote_deploy_failed", "details": f"remote_deploy_failed: {tcp_err}"}

    try:
        import paramiko  # type: ignore
    except Exception:
        return False, {
            "error": "remote_deploy_failed",
            "details": "remote_deploy_failed: python package 'paramiko' is required for remote_ssh deploy",
        }

    try:
        owner, repo_name = _parse_github_repo(repo_url)
    except Exception:
        return False, {"error": "bad_repo_url"}

    branch = (default_branch or "").strip() or "main"
    app_port = detected_port if detected_port > 0 else 8080
    run_override_args = node_run_override_args or []
    run_override_cmd = ""
    if run_override_args:
        run_override_cmd = " " + " ".join(_shell_quote(x) for x in run_override_args)
    dockerfile_node_base = (dockerfile_node_base_override or "").strip()
    container_name = "app-" + project_id.replace("-", "").lower()
    home_dir = "/root" if remote_user.strip().lower() == "root" else f"/home/{remote_user.strip()}"
    app_dir = f"{home_dir}/diplom/apps/{project_id.replace('-', '').lower()}"
    auth_repo_url = f"https://oauth2:{github_token}@github.com/{owner}/{repo_name}.git"

    password = _decode_secret_maybe_encrypted(remote_password_raw, access_token_enc_key)
    private_key = _decode_secret_maybe_encrypted(remote_private_key_raw, access_token_enc_key)
    key_passphrase = _decode_secret_maybe_encrypted(remote_key_passphrase_raw, access_token_enc_key)

    banner_ok, banner_err = _probe_ssh_banner(remote_host, remote_port)
    if not banner_ok:
        append_log(project_id, f"[remote] ssh banner error: {banner_err}\n")
        return False, {
            "error": "remote_deploy_failed",
            "details": (
                "remote_deploy_failed: ssh_connect_failed: "
                + str(banner_err)
                + "; check that OpenSSH server is running on target and port 22 is mapped to sshd"
            ),
        }

    client = None
    last_connect_error = "ssh_connect_failed"
    for attempt in range(1, 4):
        append_log(project_id, f"[remote] ssh connect attempt {attempt}/3\n")
        c = paramiko.SSHClient()
        c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
        try:
            if remote_auth_type == "private_key":
                pkey = _load_private_key_paramiko(paramiko, private_key, key_passphrase)
                c.connect(
                    hostname=remote_host,
                    port=remote_port,
                    username=remote_user,
                    pkey=pkey,
                    timeout=25,
                    banner_timeout=45,
                    auth_timeout=25,
                    look_for_keys=False,
                    allow_agent=False,
                )
            else:
                c.connect(
                    hostname=remote_host,
                    port=remote_port,
                    username=remote_user,
                    password=password,
                    timeout=25,
                    banner_timeout=45,
                    auth_timeout=25,
                    look_for_keys=False,
                    allow_agent=False,
                )
            client = c
            append_log(project_id, "[remote] ssh connection established\n")
            break
        except Exception as exc:
            msg = str(exc)
            low = msg.lower()
            if "error reading ssh protocol banner" in low:
                last_connect_error = (
                    "ssh_connect_failed: Error reading SSH protocol banner "
                    "(target accepted TCP but did not complete SSH handshake)"
                )
            elif "authentication" in low or "auth" in low:
                last_connect_error = "ssh_connect_failed: authentication failed"
            else:
                last_connect_error = f"ssh_connect_failed: {msg}"
            try:
                c.close()
            except Exception:
                pass
            if attempt < 3:
                time.sleep(attempt * 1.2)

    if client is None:
        return False, {"error": "remote_deploy_failed", "details": f"remote_deploy_failed: {last_connect_error}"}

    script = "\n".join(
        [
            "set -e",
            "echo '[remote] preparing docker access'",
            f"SUDO_PASS={_shell_quote(password)}",
            # ── auto-install docker if missing ──────────────────────────────
            (
                "if ! command -v docker >/dev/null 2>&1; then "
                "  echo '[remote] docker not found, attempting auto-install'; "
                "  INSTALLED=0; "
                "  _sudo() { "
                "    if [ -n \"$SUDO_PASS\" ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S \"$@\"; "
                "    else sudo -n \"$@\"; fi; "
                "  }; "
                # try get.docker.com (fastest, works on Ubuntu/Debian/CentOS/Fedora/RHEL)
                "  if command -v curl >/dev/null 2>&1; then "
                "    _sudo sh -c 'curl -fsSL https://get.docker.com | sh' 2>/dev/null && INSTALLED=1 || true; "
                "  fi; "
                # fallback: apt
                "  if [ \"$INSTALLED\" != '1' ] && command -v apt-get >/dev/null 2>&1; then "
                "    _sudo apt-get update -qq 2>/dev/null && _sudo apt-get install -y docker.io 2>/dev/null && INSTALLED=1 || true; "
                "  fi; "
                # fallback: dnf/yum
                "  if [ \"$INSTALLED\" != '1' ] && command -v dnf >/dev/null 2>&1; then "
                "    _sudo dnf install -y docker 2>/dev/null && INSTALLED=1 || true; "
                "  fi; "
                "  if [ \"$INSTALLED\" != '1' ] && command -v yum >/dev/null 2>&1; then "
                "    _sudo yum install -y docker 2>/dev/null && INSTALLED=1 || true; "
                "  fi; "
                # check result
                "  if ! command -v docker >/dev/null 2>&1; then "
                "    echo docker_not_installed >&2; "
                "    echo 'Hint: install Docker manually: https://docs.docker.com/engine/install/' >&2; "
                "    exit 1; "
                "  fi; "
                # enable + start service, add user to group
                "  _sudo systemctl enable docker >/dev/null 2>&1 || true; "
                "  _sudo systemctl start docker >/dev/null 2>&1 || true; "
                "  _sudo usermod -aG docker \"$USER\" 2>/dev/null || true; "
                "  echo '[remote] docker installed successfully'; "
                "fi"
            ),
            # ── docker access mode detection ────────────────────────────────
            "if docker info >/dev/null 2>&1; then DOCKER_MODE='plain'; "
            "elif sg docker -c 'docker info' >/dev/null 2>&1; then DOCKER_MODE='sg'; "
            "elif [ -n \"$SUDO_PASS\" ] && printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker info >/dev/null 2>&1; then DOCKER_MODE='sudo_pass'; "
            "elif sudo -n docker info >/dev/null 2>&1; then DOCKER_MODE='sudo_nopass'; "
            "elif [ -n \"$SUDO_PASS\" ] && printf '%s\\n' \"$SUDO_PASS\" | su root -c 'docker info' >/dev/null 2>&1; then DOCKER_MODE='su_root'; "
            "else "
            "  echo '[remote] docker not accessible, trying to add user to docker group'; "
            "  ADDED_TO_GROUP=0; "
            "  if [ -n \"$SUDO_PASS\" ]; then "
            "    printf '%s\\n' \"$SUDO_PASS\" | sudo -S usermod -aG docker \"$USER\" 2>/dev/null && ADDED_TO_GROUP=1 || true; "
            "  fi; "
            "  if [ \"$ADDED_TO_GROUP\" != '1' ]; then "
            "    sudo -n usermod -aG docker \"$USER\" 2>/dev/null && ADDED_TO_GROUP=1 || true; "
            "  fi; "
            "  if [ \"$ADDED_TO_GROUP\" != '1' ] && [ -n \"$SUDO_PASS\" ]; then "
            "    printf '%s\\n' \"$SUDO_PASS\" | su root -c \"usermod -aG docker $USER\" 2>/dev/null && ADDED_TO_GROUP=1 || true; "
            "  fi; "
            "  if [ \"$ADDED_TO_GROUP\" = '1' ]; then "
            "    echo '[remote] added to docker group, retrying with sg docker'; "
            "    if sg docker -c 'docker info' >/dev/null 2>&1; then DOCKER_MODE='sg'; "
            "    else echo docker_permission_denied >&2; echo 'Hint: re-run deploy — group change was applied but needs new session' >&2; exit 1; fi; "
            "  else "
            "    echo docker_permission_denied >&2; "
            "    echo 'Hint: SSH user has no docker access. On the server run: sudo usermod -aG docker $USER && newgrp docker' >&2; exit 1; "
            "  fi; "
            "fi",
            # normalize sg/su_root: wrap docker calls transparently
            (
                "if [ \"$DOCKER_MODE\" = 'sg' ]; then "
                "docker() { local _da; printf -v _da '%q ' \"$@\"; sg docker -c \"docker $_da\"; }; "
                "DOCKER_MODE='plain'; "
                "echo '[remote] using sg docker wrapper'; "
                "elif [ \"$DOCKER_MODE\" = 'su_root' ]; then "
                "docker() { local _da; printf -v _da '%q ' \"$@\"; printf '%s\\n' \"$SUDO_PASS\" | su root -c \"docker $_da\"; }; "
                "DOCKER_MODE='plain'; "
                "echo '[remote] using su root wrapper for docker'; "
                "fi"
            ),
            f"mkdir -p {_shell_quote(app_dir)}",
            "echo '[remote] syncing repository'",
            (
                f"if [ -d {_shell_quote(app_dir + '/.git')} ]; then "
                f"git -C {_shell_quote(app_dir)} fetch --all && "
                f"git -C {_shell_quote(app_dir)} reset --hard {_shell_quote('origin/' + branch)}; "
                f"else rm -rf {_shell_quote(app_dir)} && git clone --branch {_shell_quote(branch)} "
                f"{_shell_quote(auth_repo_url)} {_shell_quote(app_dir)}; fi"
            ),
            f"cd {_shell_quote(app_dir)}",
            (
                f"if [ -n {_shell_quote(dockerfile_node_base)} ] && [ -f Dockerfile ]; then "
                "if grep -E -qi '^\\s*FROM\\s+node:18' Dockerfile; then "
                f"sed -i -E 's|^\\s*FROM\\s+node:[^[:space:]]+|FROM {dockerfile_node_base}|I' Dockerfile; "
                f"echo '[remote] patched Dockerfile base image to {dockerfile_node_base}'; "
                "fi; "
                "fi"
            ),
            "echo '[remote] building container image'",
            (
                "build_ok=0; "
                "build_dns_err=0; "
                "for attempt in 1 2 3; do "
                "build_flags=''; "
                "if [ \"$attempt\" -ge 2 ]; then build_flags='--network=host'; fi; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then "
                f"build_out=$(docker build $build_flags -t {_shell_quote(container_name + ':latest')} . 2>&1) && build_ok=1 && echo \"$build_out\" && break || true; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"build_out=$(printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker build $build_flags -t {_shell_quote(container_name + ':latest')} . 2>&1) && build_ok=1 && echo \"$build_out\" && break || true; "
                "else "
                f"build_out=$(sudo -n docker build $build_flags -t {_shell_quote(container_name + ':latest')} . 2>&1) && build_ok=1 && echo \"$build_out\" && break || true; fi; "
                "echo \"$build_out\"; "
                "echo \"$build_out\" | grep -qi 'EAI_AGAIN\|temporary failure in name resolution\|getaddrinfo' && build_dns_err=1 || true; "
                "sleep $((attempt*2)); "
                "done; "
                "if [ \"$build_ok\" != '1' ]; then "
                "if [ \"$build_dns_err\" = '1' ]; then echo docker_build_failed_dns_resolution >&2; "
                "echo 'Hint: fix DNS on remote host (resolv.conf, systemd-resolved, Docker daemon DNS) or allow outbound 53/443' >&2; "
                "fi; "
                "echo docker_build_failed >&2; exit 1; fi"
            ),
            (
                "container_port=$("
                f"if [ \"$DOCKER_MODE\" = 'plain' ]; then docker image inspect {_shell_quote(container_name + ':latest')} --format '{{{{range $k, $v := .Config.ExposedPorts}}}}{{{{$k}}}}{{{{end}}}}'; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker image inspect {_shell_quote(container_name + ':latest')} --format '{{{{range $k, $v := .Config.ExposedPorts}}}}{{{{$k}}}}{{{{end}}}}'; "
                "else "
                f"sudo -n docker image inspect {_shell_quote(container_name + ':latest')} --format '{{{{range $k, $v := .Config.ExposedPorts}}}}{{{{$k}}}}{{{{end}}}}'; fi"
                "); "
                "container_port=${container_port%%/*}; "
                f"if [ -z \"$container_port\" ]; then container_port={_shell_quote(str(app_port))}; fi; "
                "echo \"[remote] port mapping ${container_port}->"
                f"{str(app_port)}\""
            ),
            (
                "echo '[remote] restarting container'; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then "
                f"docker rm -f {_shell_quote(container_name)} >/dev/null 2>&1 || true; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker rm -f {_shell_quote(container_name)} >/dev/null 2>&1 || true; "
                "else "
                f"sudo -n docker rm -f {_shell_quote(container_name)} >/dev/null 2>&1 || true; fi"
            ),
            (
                "echo '[remote] opening firewall for app port (best effort)'; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then "
                f"if command -v ufw >/dev/null 2>&1; then ufw allow {str(app_port)}/tcp >/dev/null 2>&1 || true; fi; "
                f"if command -v firewall-cmd >/dev/null 2>&1; then firewall-cmd --add-port={str(app_port)}/tcp --permanent >/dev/null 2>&1 || true; firewall-cmd --reload >/dev/null 2>&1 || true; fi; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"if command -v ufw >/dev/null 2>&1; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S ufw allow {str(app_port)}/tcp >/dev/null 2>&1 || true; fi; "
                f"if command -v firewall-cmd >/dev/null 2>&1; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S firewall-cmd --add-port={str(app_port)}/tcp --permanent >/dev/null 2>&1 || true; printf '%s\\n' \"$SUDO_PASS\" | sudo -S firewall-cmd --reload >/dev/null 2>&1 || true; fi; "
                "else "
                f"if command -v ufw >/dev/null 2>&1; then sudo -n ufw allow {str(app_port)}/tcp >/dev/null 2>&1 || true; fi; "
                f"if command -v firewall-cmd >/dev/null 2>&1; then sudo -n firewall-cmd --add-port={str(app_port)}/tcp --permanent >/dev/null 2>&1 || true; sudo -n firewall-cmd --reload >/dev/null 2>&1 || true; fi; "
                "fi"
            ),
            (
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then "
                f"docker run -d --name {_shell_quote(container_name)} --restart unless-stopped "
                f"-p {_shell_quote(str(app_port))}:$container_port {_shell_quote(container_name + ':latest')}{run_override_cmd} >/dev/null; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker run -d --name {_shell_quote(container_name)} --restart unless-stopped "
                f"-p {_shell_quote(str(app_port))}:$container_port {_shell_quote(container_name + ':latest')}{run_override_cmd} >/dev/null; "
                "else "
                f"sudo -n docker run -d --name {_shell_quote(container_name)} --restart unless-stopped "
                f"-p {_shell_quote(str(app_port))}:$container_port {_shell_quote(container_name + ':latest')}{run_override_cmd} >/dev/null; fi"
            ),
            (
                "sleep 2; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then "
                f"status=$(docker ps --filter name=^/{container_name}$ --format '{{{{.Status}}}}'); "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"status=$(printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker ps --filter name=^/{container_name}$ --format '{{{{.Status}}}}'); "
                "else "
                f"status=$(sudo -n docker ps --filter name=^/{container_name}$ --format '{{{{.Status}}}}'); fi; "
                "if [ -z \"$status\" ]; then "
                "echo docker_container_not_running >&2; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then docker logs --tail 60 " + _shell_quote(container_name) + " >&2 || true; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker logs --tail 60 " + _shell_quote(container_name) + " >&2 || true; "
                "else sudo -n docker logs --tail 60 " + _shell_quote(container_name) + " >&2 || true; fi; "
                "exit 1; fi"
            ),
            (
                "echo '[remote] waiting for HTTP readiness'; "
                "health_ok=0; "
                "for i in $(seq 1 60); do "
                "if command -v curl >/dev/null 2>&1; then "
                f"if curl -fsS --max-time 3 http://127.0.0.1:{str(app_port)}/ >/dev/null 2>&1 || "
                f"curl -fsS --max-time 3 http://127.0.0.1:{str(app_port)}/health >/dev/null 2>&1 || "
                f"curl -fsS --max-time 3 http://127.0.0.1:{str(app_port)}/healthz >/dev/null 2>&1; then health_ok=1; break; fi; "
                "elif command -v wget >/dev/null 2>&1; then "
                f"if wget -q -T 3 -O /dev/null http://127.0.0.1:{str(app_port)}/ || "
                f"wget -q -T 3 -O /dev/null http://127.0.0.1:{str(app_port)}/health || "
                f"wget -q -T 3 -O /dev/null http://127.0.0.1:{str(app_port)}/healthz; then health_ok=1; break; fi; "
                "else "
                f"if (echo > /dev/tcp/127.0.0.1/{str(app_port)}) >/dev/null 2>&1; then health_ok=1; break; fi; "
                "fi; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then "
                f"if docker logs --tail 120 {_shell_quote(container_name)} 2>/dev/null | grep -E -q 'App running at:|Compiled successfully|ready in|Local:|Network:'; then health_ok=1; break; fi; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then "
                f"if printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker logs --tail 120 {_shell_quote(container_name)} 2>/dev/null | grep -E -q 'App running at:|Compiled successfully|ready in|Local:|Network:'; then health_ok=1; break; fi; "
                "else "
                f"if sudo -n docker logs --tail 120 {_shell_quote(container_name)} 2>/dev/null | grep -E -q 'App running at:|Compiled successfully|ready in|Local:|Network:'; then health_ok=1; break; fi; "
                "fi; "
                "sleep 2; "
                "done; "
                "if [ \"$health_ok\" != '1' ]; then "
                "echo http_health_check_failed >&2; "
                "if [ \"$DOCKER_MODE\" = 'plain' ]; then docker logs --tail 100 " + _shell_quote(container_name) + " >&2 || true; "
                "elif [ \"$DOCKER_MODE\" = 'sudo_pass' ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker logs --tail 100 " + _shell_quote(container_name) + " >&2 || true; "
                "else sudo -n docker logs --tail 100 " + _shell_quote(container_name) + " >&2 || true; fi; "
                "exit 1; fi"
            ),
            f"git -C {_shell_quote(app_dir)} rev-parse --short HEAD",
        ]
    )

    try:
        stdin, stdout, stderr = client.exec_command(f"bash -lc {_shell_quote(script)}", timeout=900)
        _ = stdin
        out_chunks: list[str] = []
        err_chunks: list[str] = []
        ch = stdout.channel
        while True:
            if ch.recv_ready():
                chunk = ch.recv(4096).decode("utf-8", errors="ignore")
                out_chunks.append(chunk)
                append_log(project_id, chunk)
            if ch.recv_stderr_ready():
                chunk_err = ch.recv_stderr(4096).decode("utf-8", errors="ignore")
                err_chunks.append(chunk_err)
                append_log(project_id, chunk_err)
            if ch.exit_status_ready():
                break
            time.sleep(0.2)

        while ch.recv_ready():
            chunk = ch.recv(4096).decode("utf-8", errors="ignore")
            out_chunks.append(chunk)
            append_log(project_id, chunk)
        while ch.recv_stderr_ready():
            chunk_err = ch.recv_stderr(4096).decode("utf-8", errors="ignore")
            err_chunks.append(chunk_err)
            append_log(project_id, chunk_err)

        out = "".join(out_chunks)
        err = "".join(err_chunks)
        exit_status = ch.recv_exit_status()
        if exit_status != 0:
            details = (err or out or "remote command failed").strip()[:1200]
            append_log(project_id, f"\n[remote] deploy failed: {details}\n")
            return False, {"error": "remote_deploy_failed", "details": f"remote_deploy_failed: {details}"}
    except Exception as exc:
        append_log(project_id, f"\n[remote] deploy exception: {exc}\n")
        return False, {"error": "remote_deploy_failed", "details": f"remote_deploy_failed: {exc}"}
    finally:
        client.close()

    commit_sha = ""
    for line in reversed([line.strip() for line in out.splitlines()]):
        if line:
            commit_sha = line[:64]
            break

    append_log(project_id, "\n[remote] deploy completed successfully\n")

    return True, {
        "status": "healthy",
        "namespace": "remote",
        "url": f"http://{remote_host}:{app_port}",
        "image_tag": f"{container_name}:latest",
        "commit_sha": commit_sha or None,
    }


def _python_repo_uses_tkinter(repo_path: Path) -> bool:
    for p in repo_path.rglob("*.py"):
        parts_lower = {part.lower() for part in p.parts}
        if ".git" in parts_lower or "venv" in parts_lower or ".venv" in parts_lower or "__pycache__" in parts_lower:
            continue
        text = p.read_text(encoding="utf-8", errors="ignore").lower()
        if "import tkinter" in text or "from tkinter import" in text:
            return True
    return False


def _node_has_run_script(repo_path: Path) -> bool:
    package_json = repo_path / "package.json"
    if not package_json.exists():
        return True
    try:
        data = json.loads(package_json.read_text(encoding="utf-8", errors="ignore"))
        scripts = data.get("scripts") or {}
    except Exception:
        return False
    for name in ("start", "preview", "dev", "serve"):
        if str(scripts.get(name, "")).strip():
            return True
    return False


def _node_runtime_override_args(repo_path: Path, app_port: int) -> list[str]:
    package_json = repo_path / "package.json"
    if not package_json.exists():
        return []
    try:
        data = json.loads(package_json.read_text(encoding="utf-8", errors="ignore"))
        scripts = data.get("scripts") or {}
    except Exception:
        return []

    if str(scripts.get("start", "")).strip():
        return []

    for fallback in ("serve", "dev", "preview"):
        if str(scripts.get(fallback, "")).strip():
            return ["npm", "run", fallback, "--", "--host", "0.0.0.0", "--port", str(app_port)]
    return []


async def _get_commit_sha(repo_url: str, default_branch: str | None, access_token: str) -> str | None:
    try:
        owner, repo_name = _parse_github_repo(repo_url)
    except Exception:
        return None

    branch = (default_branch or "").strip() or "HEAD"
    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {access_token}",
    }
    url = f"https://api.github.com/repos/{owner}/{repo_name}/commits/{branch}"
    try:
        async with httpx.AsyncClient(timeout=15.0) as client:
            resp = await client.get(url, headers=headers)
        if resp.status_code < 200 or resp.status_code >= 300:
            return None
        body = resp.json()
        sha = str(body.get("sha", "")).strip()
        return sha[:40] if sha else None
    except Exception:
        return None


async def deploy_project(settings: Settings, user_id: str, project_id: str) -> tuple[int, dict]:
    set_log(project_id, "[deploy] deploy started\n")
    append_log(project_id, "[deploy] loading project settings\n")
    async with db.acquire() as conn:
        project = await conn.fetchrow(
            """
            SELECT id, repo_name, repo_url, default_branch, deploy_mode, remote_auth_type,
                 remote_host, remote_port, remote_user, remote_password, remote_private_key, remote_key_passphrase,
                 app_dir, language, project_type, detected_port
            FROM projects
            WHERE id = $1 AND user_id = $2
            """,
            project_id,
            user_id,
        )
        if project is None:
            append_log(project_id, "[deploy] project not found\n")
            return status.HTTP_404_NOT_FOUND, {"error": "not_found"}

        encrypted_token = await conn.fetchval("SELECT access_token FROM users WHERE id = $1", user_id)

    if not encrypted_token:
        append_log(project_id, "[deploy] unauthorized: no user token\n")
        return status.HTTP_401_UNAUTHORIZED, {"error": "unauthorized"}

    try:
        access_token = decrypt_access_token(str(encrypted_token), settings.access_token_enc_key)
    except CryptoError:
        append_log(project_id, "[deploy] token decrypt failed\n")
        return status.HTTP_500_INTERNAL_SERVER_ERROR, {"error": "internal_error"}

    append_log(project_id, "[deploy] downloading repository archive\n")
    with tempfile.TemporaryDirectory(prefix="diplom-deploy-") as tmp:
        code, err, repo_root = await _download_repo_archive(
            str(project["repo_url"]),
            project["default_branch"],
            access_token,
            Path(tmp),
        )
        if err:
            append_log(project_id, f"[deploy] repository download failed: {err}\n")
            return code, {"error": err}

        append_log(project_id, "[deploy] validating Dockerfile and project type\n")
        if repo_root is None or not (repo_root / "Dockerfile").exists():
            append_log(project_id, "[deploy] Dockerfile not found\n")
            return status.HTTP_400_BAD_REQUEST, {"error": "dockerfile_not_found"}

        language = str(project["language"] or "").strip().lower()
        app_dir = str(project["app_dir"] or "")
        detected_port = int(project["detected_port"] or 8080)
        node_run_override_args: list[str] = []
        dockerfile_node_base_override = ""
        if language == "python" and _python_repo_uses_tkinter(repo_root):
            append_log(project_id, "[deploy] tkinter GUI app is not deployable\n")
            return status.HTTP_400_BAD_REQUEST, {"error": "gui_app_not_supported"}
        if language == "node.js" and not _node_has_run_script(repo_root):
            append_log(project_id, "[deploy] node run script missing\n")
            return status.HTTP_400_BAD_REQUEST, {"error": "node_start_script_missing"}
        if language == "node.js":
            _patch_node_dockerfile_prefix(repo_root, app_dir)
            dockerfile_node_base_override = _node_dockerfile_base_override(repo_root)
            if dockerfile_node_base_override:
                append_log(project_id, f"[deploy] docker base override selected: {dockerfile_node_base_override}\n")
            node_run_override_args = _node_runtime_override_args(repo_root, detected_port)
            if node_run_override_args:
                append_log(project_id, f"[deploy] node runtime override selected: {' '.join(node_run_override_args)}\n")

        deploy_mode = str(project["deploy_mode"] or "local_k8s").strip().lower() or "local_k8s"
        append_log(project_id, f"[deploy] mode selected: {deploy_mode}\n")
        commit_sha = await _get_commit_sha(str(project["repo_url"]), project["default_branch"], access_token)
        warning_code: str | None = None
        warning_details: str | None = None

        if deploy_mode == "remote_ssh":
            append_log(project_id, "[deploy] entering remote SSH flow\n")
            auth_type = str(project["remote_auth_type"] or "password").strip().lower() or "password"
            remote_host = str(project["remote_host"] or "").strip()
            remote_user = str(project["remote_user"] or "").strip()
            remote_port = int(project["remote_port"] or 22)
            if not remote_host or not remote_user:
                return status.HTTP_400_BAD_REQUEST, {"error": "remote_target_not_configured"}
            if auth_type == "private_key":
                if not str(project["remote_private_key"] or "").strip():
                    return status.HTTP_400_BAD_REQUEST, {"error": "remote_target_not_configured"}
            else:
                if not str(project["remote_password"] or "").strip():
                    return status.HTTP_400_BAD_REQUEST, {"error": "remote_target_not_configured"}

            ok_remote, remote_payload = _deploy_remote_ssh(
                project_id=str(project["id"]),
                repo_url=str(project["repo_url"]),
                default_branch=project["default_branch"],
                github_token=access_token,
                remote_host=remote_host,
                remote_port=remote_port,
                remote_user=remote_user,
                remote_auth_type=auth_type,
                remote_password_raw=str(project["remote_password"] or ""),
                remote_private_key_raw=str(project["remote_private_key"] or ""),
                remote_key_passphrase_raw=str(project["remote_key_passphrase"] or ""),
                detected_port=detected_port,
                access_token_enc_key=settings.access_token_enc_key,
                node_run_override_args=node_run_override_args,
                dockerfile_node_base_override=dockerfile_node_base_override,
            )
            if not ok_remote:
                append_log(project_id, "[deploy] remote flow failed\n")
                return status.HTTP_502_BAD_GATEWAY, remote_payload

            image_tag = str(remote_payload.get("image_tag") or f"app-{str(project['id']).replace('-', '').lower()}:latest")
            namespace = str(remote_payload.get("namespace") or "remote")
            url = str(remote_payload.get("url") or f"http://{remote_host}:{detected_port if detected_port > 0 else remote_port}")
            deployment_status = str(remote_payload.get("status") or "healthy")
            health_status = "healthy"
            if remote_payload.get("commit_sha"):
                commit_sha = str(remote_payload["commit_sha"])

            public_ok, public_err = _is_remote_http_reachable(remote_host, detected_port if detected_port > 0 else remote_port)
            if not public_ok:
                warning_code = "external_http_unreachable"
                warning_details = (
                    "external_http_unreachable: "
                    + str(public_err)
                    + "; ensure firewall/security-group allows inbound TCP and port forwarding for this app"
                )
                append_log(project_id, f"[deploy] warning: {warning_details}\n")
                health_status = "degraded"
        else:
            append_log(project_id, "[deploy] entering local_k8s flow\n")
            ok, config_error = _validate_local_k8s_runtime_config(settings)
            if not ok:
                if config_error in {
                    "registry_not_configured",
                    "gitops_remote_not_configured",
                    "gitops_token_not_configured",
                    "argocd_not_configured",
                }:
                    append_log(project_id, f"[deploy] config error: {config_error}\n")
                    return status.HTTP_400_BAD_REQUEST, {"error": config_error}
                append_log(project_id, f"[deploy] runtime error: {config_error}\n")
                return status.HTTP_502_BAD_GATEWAY, {"error": "deploy_failed", "details": str(config_error)}

            try:
                owner, repo_name = _parse_github_repo(str(project["repo_url"]))
            except Exception:
                return status.HTTP_400_BAD_REQUEST, {"error": "bad_repo_url"}
            ts = int(datetime.now(timezone.utc).timestamp())
            image_tag = f"{settings.container_registry.rstrip('/')}/{owner.lower()}/{repo_name.lower()}:{ts}"
            append_log(project_id, f"[deploy] image tag: {image_tag}\n")

            if not settings.deploy_mock:
                append_log(project_id, "[deploy] docker build started\n")
                ok_build, build_err = _run_docker_with_retry(
                    repo_root,
                    ["build", "-t", image_tag, "."],
                    settings.deploy_timeout_seconds,
                    "docker build",
                )
                if not ok_build:
                    append_log(project_id, f"[deploy] docker build failed: {build_err}\n")
                    return status.HTTP_502_BAD_GATEWAY, {"error": "deploy_failed", "details": build_err or "docker build failed"}

                append_log(project_id, "[deploy] docker push started\n")
                ok_push, push_err = _run_docker_with_retry(
                    repo_root,
                    ["push", image_tag],
                    settings.deploy_timeout_seconds,
                    "docker push",
                )
                if not ok_push:
                    append_log(project_id, f"[deploy] docker push failed: {push_err}\n")
                    return status.HTTP_502_BAD_GATEWAY, {"error": "deploy_failed", "details": push_err or "docker push failed"}
                append_log(project_id, "[deploy] docker push completed\n")

            project_slug = _sanitize_slug(str(project["repo_name"] or "app"))
            namespace = f"project-{str(project['id']).lower().replace('_', '-')}"
            url = f"http://{project_slug}.platform.local"
            deployment_status = "deploying"
            health_status = "deploying"

            append_log(project_id, "[deploy] writing deployment record\n")
        async with db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO deployments (
                    project_id, status, version, image_tag, commit_sha, namespace, url,
                    health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback
                )
                VALUES ($1, $2, NULL, $3, $4, $5, $6, $7, NULL, NULL, NULL, NULL, FALSE)
                """,
                project["id"],
                deployment_status,
                image_tag,
                commit_sha,
                namespace,
                url,
                health_status,
            )

            await conn.execute(
                """
                UPDATE projects
                SET image_tag = $1,
                    production_url = $2
                WHERE id = $3 AND user_id = $4
                """,
                image_tag,
                url,
                project["id"],
                user_id,
            )

        append_log(project_id, "[deploy] deployment request accepted\n")
        payload = {"status": deployment_status, "namespace": namespace, "url": url}
        if warning_code:
            payload["warning_code"] = warning_code
            payload["warning_details"] = warning_details
        return status.HTTP_200_OK, payload


async def rollback_deployment(user_id: str, deployment_id: str) -> tuple[int, dict]:
    reason = "manual rollback requested"
    now = datetime.now(timezone.utc)

    async with db.acquire() as conn:
        target = await conn.fetchrow(
            """
            SELECT d.id, d.project_id, d.version, d.image_tag, d.commit_sha, d.namespace, d.url,
                   d.gitops_commit, d.argocd_app
            FROM deployments d
            JOIN projects p ON p.id = d.project_id
            WHERE d.id = $1 AND p.user_id = $2
            """,
            deployment_id,
            user_id,
        )
        if target is None:
            return status.HTTP_404_NOT_FOUND, {"error": "not_found"}

        await conn.execute(
            """
            UPDATE deployments
            SET status = 'rolled_back', rollback_reason = $1, auto_rollback = FALSE, completed_at = $2
            WHERE id = $3
            """,
            reason,
            now,
            deployment_id,
        )

        await conn.execute(
            """
            INSERT INTO deployments (
                project_id, status, version, image_tag, commit_sha, namespace, url,
                health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback
            )
            VALUES ($1, 'rolled_back', $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, FALSE)
            """,
            target["project_id"],
            target["version"],
            target["image_tag"],
            target["commit_sha"],
            target["namespace"],
            target["url"],
            "rollback_triggered",
            target["gitops_commit"],
            target["argocd_app"],
            target["id"],
            reason,
        )

    return status.HTTP_200_OK, {"status": "rollback_started"}
