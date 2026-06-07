from __future__ import annotations

import io
import re
from typing import Any

from app.config import Settings
from app.crypto import decrypt_access_token
from app.db import db


def _shell_quote(value: str) -> str:
    return "'" + value.replace("'", "'\"'\"'") + "'"


def _decode_secret_maybe_encrypted(raw_value: str | None, enc_key: str) -> str:
    value = (raw_value or "").strip()
    if not value:
        return ""
    try:
        return decrypt_access_token(value, enc_key)
    except Exception:
        return value


def _parse_cpu_percent(value: str) -> float:
    cleaned = (value or "").strip().replace("%", "")
    try:
        return float(cleaned)
    except Exception:
        return 0.0


def _parse_mem_to_mib(value: str) -> float:
    # Example: "123.4MiB / 1.9GiB"
    left = (value or "").split("/")[0].strip()
    match = re.match(r"^([0-9]+(?:\.[0-9]+)?)\s*([A-Za-z]+)$", left)
    if not match:
        return 0.0

    amount = float(match.group(1))
    unit = match.group(2).lower()

    if unit in {"mib", "mb"}:
        return amount
    if unit in {"gib", "gb"}:
        return amount * 1024.0
    if unit in {"kib", "kb"}:
        return amount / 1024.0
    if unit in {"b"}:
        return amount / (1024.0 * 1024.0)
    return 0.0


def _parse_restart_count(value: str) -> int:
    cleaned = (value or "").strip()
    try:
        return int(cleaned)
    except Exception:
        return 0


def _extract_stats(raw_stats_line: str) -> tuple[float, float]:
    # format: "12.34%|123.4MiB / 1.0GiB"
    parts = raw_stats_line.split("|", 1)
    if len(parts) != 2:
        return 0.0, 0.0
    return _parse_cpu_percent(parts[0]), _parse_mem_to_mib(parts[1])


def _load_private_key_paramiko(paramiko_mod: Any, private_key: str, passphrase: str | None):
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


def _ssh_exec(client: Any, command: str) -> tuple[int, str, str]:
    stdin, stdout, stderr = client.exec_command(command, timeout=20)
    _ = stdin
    out = stdout.read().decode("utf-8", errors="ignore")
    err = stderr.read().decode("utf-8", errors="ignore")
    code = stdout.channel.recv_exit_status()
    return code, out, err


def _docker_read_stats_over_ssh(client: Any, container_name: str, sudo_password: str) -> tuple[float, float, int] | None:
    stats_cmd = f"docker stats --no-stream --format '{{{{.CPUPerc}}}}|{{{{.MemUsage}}}}' {_shell_quote(container_name)}"
    inspect_cmd = f"docker inspect -f '{{{{.State.Running}}}}|{{{{.RestartCount}}}}' {_shell_quote(container_name)}"

    attempts = [
        f"{stats_cmd} 2>/dev/null",
        f"sudo -n {stats_cmd} 2>/dev/null",
    ]
    if sudo_password:
        attempts.append(
            f"printf '%s\\n' {_shell_quote(sudo_password)} | sudo -S -p '' {stats_cmd} 2>/dev/null"
        )

    stats_line = ""
    for cmd in attempts:
        code, out, _ = _ssh_exec(client, cmd)
        if code == 0 and out.strip():
            stats_line = out.strip().splitlines()[-1].strip()
            break

    if not stats_line:
        return None

    inspect_attempts = [
        f"{inspect_cmd} 2>/dev/null",
        f"sudo -n {inspect_cmd} 2>/dev/null",
    ]
    if sudo_password:
        inspect_attempts.append(
            f"printf '%s\\n' {_shell_quote(sudo_password)} | sudo -S -p '' {inspect_cmd} 2>/dev/null"
        )

    inspect_raw = ""
    for cmd in inspect_attempts:
        code, out, _ = _ssh_exec(client, cmd)
        if code == 0 and out.strip() != "":
            inspect_raw = out.strip().splitlines()[-1].strip()
            break

    if not inspect_raw:
        return None

    inspect_parts = inspect_raw.split("|", 1)
    running = str(inspect_parts[0] if inspect_parts else "").strip().lower() == "true"
    if not running:
        return None

    restart_raw = inspect_parts[1] if len(inspect_parts) > 1 else "0"

    cpu, mem = _extract_stats(stats_line)
    restarts = _parse_restart_count(restart_raw)
    return cpu, mem, restarts


async def collect_and_store_project_metrics(settings: Settings, user_id: str, project_id: str) -> None:
    async with db.acquire() as conn:
        project = await conn.fetchrow(
            """
            SELECT id, deploy_mode, remote_auth_type, remote_host, remote_port, remote_user,
                   remote_password, remote_private_key, remote_key_passphrase
            FROM projects
            WHERE id = $1 AND user_id = $2
            """,
            project_id,
            user_id,
        )
        if project is None:
            return

    if str(project["deploy_mode"] or "").strip().lower() != "remote_ssh":
        return

    remote_host = str(project["remote_host"] or "").strip()
    remote_user = str(project["remote_user"] or "").strip()
    remote_port = int(project["remote_port"] or 22)
    auth_type = str(project["remote_auth_type"] or "password").strip().lower()

    if not remote_host or not remote_user:
        return

    password = _decode_secret_maybe_encrypted(str(project["remote_password"] or ""), settings.access_token_enc_key)
    private_key = _decode_secret_maybe_encrypted(str(project["remote_private_key"] or ""), settings.access_token_enc_key)
    key_passphrase = _decode_secret_maybe_encrypted(str(project["remote_key_passphrase"] or ""), settings.access_token_enc_key)

    try:
        import paramiko  # type: ignore
    except Exception:
        return

    container_name = "app-" + str(project_id).replace("-", "").lower()

    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    try:
        if auth_type == "private_key":
            if not private_key:
                return
            pkey = _load_private_key_paramiko(paramiko, private_key, key_passphrase)
            client.connect(
                hostname=remote_host,
                port=remote_port,
                username=remote_user,
                pkey=pkey,
                timeout=15,
                banner_timeout=20,
                auth_timeout=15,
                look_for_keys=False,
                allow_agent=False,
            )
        else:
            if not password:
                return
            client.connect(
                hostname=remote_host,
                port=remote_port,
                username=remote_user,
                password=password,
                timeout=15,
                banner_timeout=20,
                auth_timeout=15,
                look_for_keys=False,
                allow_agent=False,
            )

        stats = _docker_read_stats_over_ssh(client, container_name, password)
        if stats is None:
            return

        cpu_usage, memory_usage, restarts = stats

        async with db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO metrics (project_id, cpu_usage, memory_usage, request_rate, error_rate, latency_p95_ms, pod_restarts)
                VALUES ($1, $2, $3, 0, 0, 0, $4)
                """,
                project_id,
                float(cpu_usage),
                float(memory_usage),
                int(restarts),
            )
    except Exception:
        return
    finally:
        try:
            client.close()
        except Exception:
            pass
