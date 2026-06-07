from typing import Any
import base64
import tempfile
import zipfile
from pathlib import Path
from urllib.parse import quote, urlparse
from datetime import datetime, timezone
import re

import httpx
from fastapi import APIRouter, HTTPException, Request, status
from fastapi.responses import JSONResponse

from app.analyzer import EmptyRepository, UnsupportedLanguage, analyze_with_preferred_app_dir
from app.auth import require_user_id
from app.config import Settings
from app.crypto import CryptoError, decrypt_access_token, encrypt_access_token
from app.db import db
from app.services.deploy_service import deploy_project, rollback_deployment
from app.services.metrics_service import collect_and_store_project_metrics
from app.services.runtime_logs import get_log

router = APIRouter(prefix="/api")


def _parse_github_repo(repo_url: str) -> tuple[str, str]:
    u = urlparse(repo_url.strip())
    if "github.com" not in (u.netloc or ""):
        raise ValueError("unsupported repository host")
    clean_path = (u.path or "").removesuffix(".git").strip("/")
    parts = clean_path.split("/")
    if len(parts) < 2 or not parts[0] or not parts[1]:
        raise ValueError("invalid github repository url")
    return parts[0], parts[1]


async def _probe_runtime_urls(urls: list[str]) -> tuple[bool, str | None, int | None, str | None]:
    last_err = "runtime_probe_failed"
    for url in urls:
        target = (url or "").strip()
        if not target:
            continue
        try:
            async with httpx.AsyncClient(timeout=4.0, follow_redirects=True) as client:
                response = await client.get(target)
            # Any non-5xx response confirms that the service process is reachable.
            if response.status_code < 500:
                return True, target, int(response.status_code), None
            return False, target, int(response.status_code), f"http_{response.status_code}"
        except Exception as exc:
            last_err = str(exc)
            continue
    return False, None, None, last_err


def _normalize_tags(raw: Any) -> list[str]:
    if not isinstance(raw, list):
        return []
    out: list[str] = []
    seen: set[str] = set()
    for item in raw:
        tag = str(item or "").strip().lower()
        if not tag:
            continue
        tag = re.sub(r"[^a-z0-9_-]", "", tag)
        if not tag:
            continue
        if len(tag) > 32:
            tag = tag[:32]
        if tag in seen:
            continue
        seen.add(tag)
        out.append(tag)
        if len(out) >= 10:
            break
    return out


async def _download_repo_archive(repo_url: str, default_branch: str | None, access_token: str, dest_dir: Path) -> Path:
    owner, repo_name = _parse_github_repo(repo_url)
    if default_branch:
        archive_url = f"https://api.github.com/repos/{owner}/{repo_name}/zipball/{default_branch}"
    else:
        archive_url = f"https://api.github.com/repos/{owner}/{repo_name}/zipball"

    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {access_token}",
    }

    async with httpx.AsyncClient(timeout=60.0, follow_redirects=True) as client:
        resp = await client.get(archive_url, headers=headers)

    if resp.status_code in {401, 403, 404}:
        raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="private_repo_no_access")
    if resp.status_code < 200 or resp.status_code >= 300:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="clone_failed")

    zip_path = dest_dir / "repo.zip"
    zip_path.write_bytes(resp.content)

    extract_dir = dest_dir / "repo"
    extract_dir.mkdir(parents=True, exist_ok=True)

    try:
        with zipfile.ZipFile(zip_path, "r") as zf:
            zf.extractall(extract_dir)
    except Exception:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="clone_failed")

    subdirs = [p for p in extract_dir.iterdir() if p.is_dir()]
    if len(subdirs) == 1:
        return subdirs[0]
    return extract_dir


def _tree_items_for_path(tree_items: list[dict[str, Any]], target_path: str) -> list[dict[str, Any]]:
    """Build a direct child listing for target_path from a recursive Git tree payload."""
    prefix = f"{target_path}/" if target_path else ""
    by_name: dict[str, dict[str, Any]] = {}

    for item in tree_items:
        raw_path = str(item.get("path") or "").strip("/")
        if not raw_path:
            continue

        if target_path:
            if not raw_path.startswith(prefix):
                continue
            remainder = raw_path[len(prefix) :]
        else:
            remainder = raw_path

        if not remainder:
            continue

        if "/" in remainder:
            child_name = remainder.split("/", 1)[0]
            child_path = f"{prefix}{child_name}" if prefix else child_name
            by_name[child_name] = {
                "path": child_path,
                "name": child_name,
                "type": "dir",
                "size": 0,
            }
            continue

        child_name = remainder
        child_type = "dir" if str(item.get("type") or "") == "tree" else "file"
        by_name[child_name] = {
            "path": raw_path,
            "name": child_name,
            "type": child_type,
            "size": int(item.get("size") or 0) if child_type == "file" else 0,
        }

    items = list(by_name.values())
    items.sort(key=lambda x: (0 if x["type"] == "dir" else 1, x["name"].lower()))
    return items


@router.get("/me")
async def me(request: Request) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        row = await conn.fetchrow(
            "SELECT id, username, email FROM users WHERE id = $1",
            user_id,
        )
    if row is None:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unauthorized")

    return {"id": str(row["id"]), "username": row["username"], "email": row["email"]}


@router.get("/projects")
async def list_projects(request: Request) -> list[dict[str, Any]]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    query = """
    SELECT id, repo_name, repo_url, default_branch, environment, tags, app_dir, deploy_mode, remote_auth_type,
           remote_host, remote_port, remote_user, remote_password, remote_private_key,
           language, project_type, detected_port, has_dockerfile, dockerfile_pr_url,
           image_tag, production_url, analysis_completed_at, created_at
    FROM projects
    WHERE user_id = $1
    ORDER BY created_at DESC
    """
    async with db.acquire() as conn:
        rows = await conn.fetch(query, user_id)

    items: list[dict[str, Any]] = []
    for r in rows:
        deploy_mode = r["deploy_mode"] or "local_k8s"
        remote_auth_type = r["remote_auth_type"] or "password"
        base_configured = bool(r["remote_host"] and r["remote_user"])
        if remote_auth_type == "private_key":
            remote_configured = base_configured and bool(r["remote_private_key"])
        else:
            remote_configured = base_configured and bool(r["remote_password"])

        items.append(
            {
                "id": str(r["id"]),
                "repo_name": r["repo_name"],
                "repo_url": r["repo_url"],
                "default_branch": r["default_branch"],
                "environment": (r["environment"] or "production"),
                "tags": list(r["tags"] or []),
                "app_dir": r["app_dir"],
                "deploy_mode": deploy_mode,
                "remote_auth_type": remote_auth_type,
                "remote_host": r["remote_host"],
                "remote_port": r["remote_port"],
                "remote_user": r["remote_user"],
                "remote_configured": remote_configured,
                "language": r["language"],
                "project_type": r["project_type"],
                "detected_port": r["detected_port"],
                "has_dockerfile": r["has_dockerfile"],
                "dockerfile_pr_url": r["dockerfile_pr_url"],
                "image_tag": r["image_tag"],
                "production_url": r["production_url"],
                "analysis_completed_at": r["analysis_completed_at"].isoformat() if r["analysis_completed_at"] else None,
                "created_at": r["created_at"].isoformat() if r["created_at"] else None,
            }
        )
    return items


@router.post("/projects", status_code=201)
async def create_project(request: Request, payload: dict[str, Any]) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    repo_name = str(payload.get("repo_name", "")).strip()
    repo_url = str(payload.get("repo_url", "")).strip()
    default_branch = payload.get("default_branch")
    if not repo_name or not repo_url:
        raise HTTPException(status_code=400, detail="bad_request")

    query = """
    INSERT INTO projects (user_id, repo_name, repo_url, default_branch)
    VALUES ($1, $2, $3, $4)
    RETURNING id, repo_name, repo_url, default_branch, environment, tags, created_at
    """
    async with db.acquire() as conn:
        row = await conn.fetchrow(query, user_id, repo_name, repo_url, default_branch)

    return {
        "id": str(row["id"]),
        "repo_name": row["repo_name"],
        "repo_url": row["repo_url"],
        "default_branch": row["default_branch"],
        "environment": row["environment"] or "production",
        "tags": list(row["tags"] or []),
        "created_at": row["created_at"].isoformat() if row["created_at"] else None,
    }


@router.patch("/projects/{project_id}/metadata")
async def update_project_metadata(request: Request, project_id: str, payload: dict[str, Any]) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    environment = str(payload.get("environment") or "production").strip().lower()
    if environment not in {"production", "staging", "dev"}:
        raise HTTPException(status_code=400, detail="invalid_environment")

    tags = _normalize_tags(payload.get("tags"))

    async with db.acquire() as conn:
        updated = await conn.fetchrow(
            """
            UPDATE projects
            SET environment = $1,
                tags = $2
            WHERE id = $3 AND user_id = $4
            RETURNING id, repo_name, repo_url, default_branch, environment, tags, app_dir, deploy_mode, remote_auth_type,
                      remote_host, remote_port, remote_user, language, project_type, detected_port,
                      has_dockerfile, dockerfile_pr_url, image_tag, production_url, analysis_completed_at, created_at
            """,
            environment,
            tags,
            project_id,
            user_id,
        )
    if updated is None:
        raise HTTPException(status_code=404, detail="not_found")

    return {
        "id": str(updated["id"]),
        "repo_name": updated["repo_name"],
        "repo_url": updated["repo_url"],
        "default_branch": updated["default_branch"],
        "environment": updated["environment"] or "production",
        "tags": list(updated["tags"] or []),
        "app_dir": updated["app_dir"],
        "deploy_mode": updated["deploy_mode"] or "local_k8s",
        "remote_auth_type": updated["remote_auth_type"] or "password",
        "remote_host": updated["remote_host"],
        "remote_port": updated["remote_port"],
        "remote_user": updated["remote_user"],
        "language": updated["language"],
        "project_type": updated["project_type"],
        "detected_port": updated["detected_port"],
        "has_dockerfile": updated["has_dockerfile"],
        "dockerfile_pr_url": updated["dockerfile_pr_url"],
        "image_tag": updated["image_tag"],
        "production_url": updated["production_url"],
        "analysis_completed_at": updated["analysis_completed_at"].isoformat() if updated["analysis_completed_at"] else None,
        "created_at": updated["created_at"].isoformat() if updated["created_at"] else None,
    }


@router.delete("/projects/{project_id}", status_code=204)
async def delete_project(request: Request, project_id: str) -> None:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        result = await conn.execute("DELETE FROM projects WHERE id = $1 AND user_id = $2", project_id, user_id)
    if result.endswith("0"):
        raise HTTPException(status_code=404, detail="not_found")


@router.post("/projects/{project_id}/deploy-target")
async def update_deploy_target(request: Request, project_id: str, payload: dict[str, Any]) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    mode = str(payload.get("deploy_mode", "local_k8s")).strip().lower() or "local_k8s"
    if mode not in {"local_k8s", "remote_ssh"}:
        raise HTTPException(status_code=400, detail="invalid_deploy_mode")

    app_dir_raw = str(payload.get("app_dir", "")).strip().replace("\\", "/")
    app_dir = app_dir_raw.strip("/") or None
    if app_dir and (".." in app_dir or len(app_dir) > 255):
        raise HTTPException(status_code=400, detail="invalid_app_dir")

    remote_auth_type = str(payload.get("remote_auth_type", "password")).strip().lower() or "password"
    if remote_auth_type not in {"password", "private_key"}:
        raise HTTPException(status_code=400, detail="invalid_remote_auth_type")

    remote_host = (str(payload.get("remote_host", "")).strip() or None) if mode == "remote_ssh" else None
    remote_user = (str(payload.get("remote_user", "")).strip() or None) if mode == "remote_ssh" else None
    remote_port = int(payload.get("remote_port") or 22) if mode == "remote_ssh" else None
    remote_password = (str(payload.get("remote_password", "")).strip() or None) if mode == "remote_ssh" else None
    remote_private_key = (str(payload.get("remote_private_key", "")).strip() or None) if mode == "remote_ssh" else None
    remote_key_passphrase = (str(payload.get("remote_key_passphrase", "")).strip() or None) if mode == "remote_ssh" else None

    if mode == "remote_ssh":
        if not remote_host or not remote_user:
            raise HTTPException(status_code=400, detail="remote_credentials_required")
        if remote_auth_type == "password" and not remote_password:
            raise HTTPException(status_code=400, detail="remote_credentials_required")
        if remote_auth_type == "private_key" and not remote_private_key:
            raise HTTPException(status_code=400, detail="remote_private_key_required")

    if mode == "remote_ssh":
        if remote_password:
            try:
                remote_password = encrypt_access_token(remote_password, settings.access_token_enc_key)
            except CryptoError:
                raise HTTPException(status_code=500, detail="encryption_failed")
        if remote_private_key:
            try:
                remote_private_key = encrypt_access_token(remote_private_key, settings.access_token_enc_key)
            except CryptoError:
                raise HTTPException(status_code=500, detail="encryption_failed")
        if remote_key_passphrase:
            try:
                remote_key_passphrase = encrypt_access_token(remote_key_passphrase, settings.access_token_enc_key)
            except CryptoError:
                raise HTTPException(status_code=500, detail="encryption_failed")

    update_q = """
    UPDATE projects
    SET deploy_mode = $1,
        app_dir = $2,
        remote_auth_type = $3,
        remote_host = $4,
        remote_port = $5,
        remote_user = $6,
        remote_password = $7,
        remote_private_key = $8,
        remote_key_passphrase = $9
    WHERE id = $10 AND user_id = $11
    """
    async with db.acquire() as conn:
        result = await conn.execute(
            update_q,
            mode,
            app_dir,
            remote_auth_type,
            remote_host,
            remote_port,
            remote_user,
            remote_password,
            remote_private_key,
            remote_key_passphrase,
            project_id,
            user_id,
        )
        if result.endswith("0"):
            raise HTTPException(status_code=404, detail="not_found")

        row = await conn.fetchrow(
            """
            SELECT id, repo_name, repo_url, default_branch, environment, tags, app_dir, deploy_mode, remote_auth_type,
                   remote_host, remote_port, remote_user, language, project_type, detected_port,
                   has_dockerfile, dockerfile_pr_url, image_tag, production_url, analysis_completed_at, created_at
            FROM projects
            WHERE id = $1 AND user_id = $2
            """,
            project_id,
            user_id,
        )

    return {
        "id": str(row["id"]),
        "repo_name": row["repo_name"],
        "repo_url": row["repo_url"],
        "default_branch": row["default_branch"],
        "environment": row["environment"] or "production",
        "tags": list(row["tags"] or []),
        "app_dir": row["app_dir"],
        "deploy_mode": row["deploy_mode"],
        "remote_auth_type": row["remote_auth_type"],
        "remote_host": row["remote_host"],
        "remote_port": row["remote_port"],
        "remote_user": row["remote_user"],
        "language": row["language"],
        "project_type": row["project_type"],
        "detected_port": row["detected_port"],
        "has_dockerfile": row["has_dockerfile"],
        "dockerfile_pr_url": row["dockerfile_pr_url"],
        "image_tag": row["image_tag"],
        "production_url": row["production_url"],
        "analysis_completed_at": row["analysis_completed_at"].isoformat() if row["analysis_completed_at"] else None,
        "created_at": row["created_at"].isoformat() if row["created_at"] else None,
    }


@router.post("/projects/{project_id}/analyze")
async def analyze(request: Request, project_id: str) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        project = await conn.fetchrow(
            """
            SELECT id, repo_url, default_branch, app_dir
            FROM projects
            WHERE id = $1 AND user_id = $2
            """,
            project_id,
            user_id,
        )
        if project is None:
            raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="not_found")

        encrypted_token = await conn.fetchval("SELECT access_token FROM users WHERE id = $1", user_id)

    if not encrypted_token:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unauthorized")

    try:
        access_token = decrypt_access_token(str(encrypted_token), settings.access_token_enc_key)
    except CryptoError:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    with tempfile.TemporaryDirectory(prefix="diplom-analyze-") as tmp:
        repo_root = await _download_repo_archive(
            str(project["repo_url"]),
            project["default_branch"],
            access_token,
            Path(tmp),
        )
        preferred_app_dir = str(project["app_dir"] or "").strip()
        try:
            result = analyze_with_preferred_app_dir(str(repo_root), preferred_app_dir)
        except UnsupportedLanguage:
            raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail="unsupported_language")
        except EmptyRepository:
            raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail="empty_repository")
        except HTTPException:
            raise
        except Exception:
            raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="analysis_failed")

    warning_code = ""
    warning_details = ""
    dockerfile_generated = False
    pr_url: str | None = None

    if not result.has_dockerfile:
        warning_code = "dockerfile_pr_not_implemented"
        warning_details = "analysis completed, but Dockerfile PR creation is not yet implemented in Python backend"

    async with db.acquire() as conn:
        await conn.execute(
            """
            UPDATE projects
            SET language = $1,
                project_type = $2,
                detected_port = $3,
                has_dockerfile = $4,
                dockerfile_pr_url = $5,
                app_dir = $6,
                analysis_completed_at = NOW()
            WHERE id = $7 AND user_id = $8
            """,
            result.language,
            result.project_type,
            int(result.port),
            bool(result.has_dockerfile),
            pr_url,
            (result.app_dir if result.app_dir.strip() else None),
            project_id,
            user_id,
        )

    resp: dict[str, Any] = {
        "language": result.language,
        "project_type": result.project_type,
        "port": result.port,
        "app_dir": result.app_dir,
        "dockerfile_generated": dockerfile_generated,
        "has_dockerfile": result.has_dockerfile,
        "pr_url": pr_url,
    }
    if warning_code:
        resp["warning_code"] = warning_code
        resp["warning_details"] = warning_details
    return resp


@router.post("/projects/{project_id}/deploy")
async def deploy(request: Request, project_id: str) -> JSONResponse:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)
    code, payload = await deploy_project(settings, user_id, project_id)
    return JSONResponse(status_code=code, content=payload)


@router.get("/projects/{project_id}/deployments")
async def project_deployments(request: Request, project_id: str) -> list[dict[str, Any]]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        exists = await conn.fetchval("SELECT 1 FROM projects WHERE id = $1 AND user_id = $2", project_id, user_id)
        if not exists:
            raise HTTPException(status_code=404, detail="not_found")

        rows = await conn.fetch(
            """
            SELECT id, project_id, status, version, image_tag, commit_sha, namespace, url,
                   health_status, rollback_reason, auto_rollback, created_at, completed_at
            FROM deployments
            WHERE project_id = $1
            ORDER BY created_at DESC
            """,
            project_id,
        )

    return [
        {
            "id": str(r["id"]),
            "project_id": str(r["project_id"]),
            "status": r["status"],
            "version": r["version"],
            "image_tag": r["image_tag"],
            "commit_sha": r["commit_sha"],
            "namespace": r["namespace"],
            "url": r["url"],
            "health_status": r["health_status"],
            "rollback_reason": r["rollback_reason"],
            "auto_rollback": bool(r["auto_rollback"]),
            "created_at": r["created_at"].isoformat() if r["created_at"] else None,
            "completed_at": r["completed_at"].isoformat() if r["completed_at"] else None,
        }
        for r in rows
    ]


@router.get("/projects/{project_id}/runtime")
async def project_runtime(request: Request, project_id: str) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        project = await conn.fetchrow(
            """
            SELECT id, production_url, remote_host, remote_port, detected_port
            FROM projects
            WHERE id = $1 AND user_id = $2
            """,
            project_id,
            user_id,
        )
        if project is None:
            raise HTTPException(status_code=404, detail="not_found")

        deployment = await conn.fetchrow(
            """
            SELECT status, health_status, url
            FROM deployments
            WHERE project_id = $1
            ORDER BY created_at DESC
            LIMIT 1
            """,
            project_id,
        )

    probe_urls: list[str] = []
    if project["production_url"]:
        probe_urls.append(str(project["production_url"]))
    if deployment and deployment["url"] and str(deployment["url"]) not in probe_urls:
        probe_urls.append(str(deployment["url"]))

    remote_host = str(project["remote_host"] or "").strip()
    port = int(project["detected_port"] or project["remote_port"] or 0)
    if remote_host and port > 0:
        candidate = f"http://{remote_host}:{port}"
        if candidate not in probe_urls:
            probe_urls.append(candidate)

    running, target_url, http_status, err = await _probe_runtime_urls(probe_urls)

    deploy_status = str(deployment["status"]) if deployment else None
    deploy_health = str(deployment["health_status"]) if deployment and deployment["health_status"] else None

    if running:
        state = "running"
    elif deploy_status in {"deploying"}:
        state = "unknown"
    elif deploy_status in {"healthy", "degraded", "failed", "rolled_back"}:
        state = "stopped"
    else:
        state = "unknown"

    return {
        "state": state,
        "running": running,
        "target_url": target_url,
        "http_status": http_status,
        "reason": err,
        "deployment_status": deploy_status,
        "deployment_health": deploy_health,
        "checked_at": datetime.now(timezone.utc).isoformat(),
    }


@router.get("/projects/{project_id}/health")
async def project_health(request: Request, project_id: str) -> dict[str, Any]:
    return await project_runtime(request, project_id)


@router.get("/projects/{project_id}/metrics")
async def project_metrics(request: Request, project_id: str, limit: int = 40) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    # Best-effort on-demand sampling so dashboard metrics are not permanently zero.
    await collect_and_store_project_metrics(settings, user_id, project_id)

    async with db.acquire() as conn:
        exists = await conn.fetchval("SELECT 1 FROM projects WHERE id = $1 AND user_id = $2", project_id, user_id)
        if not exists:
            raise HTTPException(status_code=404, detail="not_found")

        rows = await conn.fetch(
            """
            SELECT cpu_usage, memory_usage, request_rate, error_rate, latency_p95_ms, pod_restarts, created_at
            FROM metrics
            WHERE project_id = $1
            ORDER BY created_at DESC
            LIMIT $2
            """,
            project_id,
            max(1, min(limit, 200)),
        )

    samples = [
        {
            "cpu_usage": float(r["cpu_usage"]),
            "memory_usage": float(r["memory_usage"]),
            "request_rate": float(r["request_rate"]),
            "error_rate": float(r["error_rate"]),
            "latency_p95_ms": float(r["latency_p95_ms"]),
            "pod_restarts": int(r["pod_restarts"]),
            "timestamp": r["created_at"].isoformat(),
        }
        for r in reversed(rows)
    ]

    latest = samples[-1] if samples else {
        "cpu_usage": 0.0,
        "memory_usage": 0.0,
        "request_rate": 0.0,
        "error_rate": 0.0,
        "latency_p95_ms": 0.0,
        "pod_restarts": 0,
        "timestamp": None,
    }

    return {
        "cpu_usage": latest["cpu_usage"],
        "memory_usage": latest["memory_usage"],
        "request_rate": latest["request_rate"],
        "error_rate": latest["error_rate"],
        "latency_p95_ms": latest["latency_p95_ms"],
        "pod_restarts": latest["pod_restarts"],
        "updated_at": latest["timestamp"],
        "samples": samples,
    }


@router.get("/projects/{project_id}/logs")
async def project_logs(request: Request, project_id: str) -> dict[str, str]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        exists = await conn.fetchval("SELECT 1 FROM projects WHERE id = $1 AND user_id = $2", project_id, user_id)
        if not exists:
            raise HTTPException(status_code=404, detail="not_found")

    runtime_log = get_log(project_id)
    if runtime_log.strip():
        return {
            "logs": runtime_log,
            "note": "live deploy logs",
        }

    return {
        "logs": "",
        "note": "python backend migration in progress: use legacy Go runtime for live deploy logs",
    }


@router.post("/deployments/{deployment_id}/rollback")
async def rollback(request: Request, deployment_id: str) -> JSONResponse:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)
    code, payload = await rollback_deployment(user_id, deployment_id)
    return JSONResponse(status_code=code, content=payload)


@router.get("/github/repos")
async def repos(request: Request) -> list[dict[str, Any]]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        encrypted_token = await conn.fetchval("SELECT access_token FROM users WHERE id = $1", user_id)

    if not encrypted_token:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unauthorized")

    try:
        access_token = decrypt_access_token(str(encrypted_token), settings.access_token_enc_key)
    except CryptoError:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    repos_out: list[dict[str, Any]] = []
    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {access_token}",
    }

    try:
        async with httpx.AsyncClient(timeout=10.0) as client:
            for page in range(1, 11):
                resp = await client.get(
                    "https://api.github.com/user/repos",
                    params={"per_page": 100, "sort": "updated", "page": page},
                    headers=headers,
                )
                if resp.status_code < 200 or resp.status_code >= 300:
                    raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

                items = resp.json()
                if not isinstance(items, list):
                    raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

                for r in items:
                    if not isinstance(r, dict):
                        continue
                    repos_out.append(
                        {
                            "name": r.get("name"),
                            "full_name": r.get("full_name"),
                            "clone_url": r.get("clone_url"),
                            "default_branch": r.get("default_branch"),
                            "repo_url": r.get("html_url"),
                            "private": bool(r.get("private", False)),
                        }
                    )

                if len(items) < 100:
                    break
    except HTTPException:
        raise
    except Exception:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

    return repos_out


@router.get("/projects/{project_id}/files")
async def project_files(request: Request, project_id: str, path: str = "", ref: str | None = None) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    async with db.acquire() as conn:
        project = await conn.fetchrow(
            "SELECT repo_url, default_branch FROM projects WHERE id = $1 AND user_id = $2",
            project_id,
            user_id,
        )
        encrypted_token = await conn.fetchval("SELECT access_token FROM users WHERE id = $1", user_id)

    if project is None:
        raise HTTPException(status_code=404, detail="not_found")
    if not encrypted_token:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unauthorized")

    try:
        access_token = decrypt_access_token(str(encrypted_token), settings.access_token_enc_key)
    except CryptoError:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    owner, repo_name = _parse_github_repo(str(project["repo_url"]))
    target_ref = (str(ref).strip() if ref else str(project["default_branch"] or "").strip())
    target_path = str(path or "").strip().strip("/")

    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {access_token}",
    }

    encoded_path = "/".join(quote(seg, safe="") for seg in target_path.split("/") if seg)
    url = f"https://api.github.com/repos/{owner}/{repo_name}/contents/{encoded_path}"
    params = {"ref": target_ref} if target_ref else None

    try:
        async with httpx.AsyncClient(timeout=15.0) as client:
            resp = await client.get(url, headers=headers, params=params)
    except Exception:
        return {
            "path": target_path,
            "ref": target_ref,
            "items": [],
        }

    items: list[dict[str, Any]] = []
    if 200 <= resp.status_code < 300:
        raw = resp.json()
        items_raw = raw if isinstance(raw, list) else []
        for it in items_raw:
            if not isinstance(it, dict):
                continue
            raw_type = str(it.get("type") or "")
            items.append(
                {
                    "path": it.get("path") or "",
                    "name": it.get("name") or "",
                    "type": "dir" if raw_type == "dir" else "file",
                    "size": int(it.get("size") or 0) if raw_type != "dir" else 0,
                }
            )
        items.sort(key=lambda x: (0 if x["type"] == "dir" else 1, x["name"].lower()))
    else:
        # Fallback for large/deep directories where /contents may fail.
        tree_ref = quote(target_ref or "HEAD", safe="")
        tree_url = f"https://api.github.com/repos/{owner}/{repo_name}/git/trees/{tree_ref}"
        tree_params = {"recursive": "1"}
        try:
            async with httpx.AsyncClient(timeout=25.0) as client:
                tree_resp = await client.get(tree_url, headers=headers, params=tree_params)
            if 200 <= tree_resp.status_code < 300:
                payload = tree_resp.json()
                tree_items_raw = payload.get("tree") if isinstance(payload, dict) else None
                if isinstance(tree_items_raw, list):
                    items = _tree_items_for_path(tree_items_raw, target_path)
                else:
                    items = []
            else:
                items = []
        except Exception:
            items = []

    return {
        "path": target_path,
        "ref": target_ref,
        "items": items,
    }


@router.get("/projects/{project_id}/file-content")
async def project_file_content(request: Request, project_id: str, path: str, ref: str | None = None) -> dict[str, Any]:
    settings: Settings = request.app.state.settings
    user_id = require_user_id(request, settings.jwt_secret)

    if not str(path or "").strip():
        raise HTTPException(status_code=400, detail="path_required")

    async with db.acquire() as conn:
        project = await conn.fetchrow(
            "SELECT repo_url, default_branch FROM projects WHERE id = $1 AND user_id = $2",
            project_id,
            user_id,
        )
        encrypted_token = await conn.fetchval("SELECT access_token FROM users WHERE id = $1", user_id)

    if project is None:
        raise HTTPException(status_code=404, detail="not_found")
    if not encrypted_token:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unauthorized")

    try:
        access_token = decrypt_access_token(str(encrypted_token), settings.access_token_enc_key)
    except CryptoError:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    owner, repo_name = _parse_github_repo(str(project["repo_url"]))
    target_ref = (str(ref).strip() if ref else str(project["default_branch"] or "").strip())
    target_path = str(path or "").strip().strip("/")

    headers = {
        "Accept": "application/vnd.github+json",
        "Authorization": f"Bearer {access_token}",
    }

    encoded_path = "/".join(quote(seg, safe="") for seg in target_path.split("/") if seg)
    url = f"https://api.github.com/repos/{owner}/{repo_name}/contents/{encoded_path}"
    params = {"ref": target_ref} if target_ref else None

    try:
        async with httpx.AsyncClient(timeout=20.0) as client:
            resp = await client.get(url, headers=headers, params=params)
    except Exception:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

    if resp.status_code < 200 or resp.status_code >= 300:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

    raw = resp.json()
    if not isinstance(raw, dict) or str(raw.get("type") or "") != "file":
        raise HTTPException(status_code=400, detail="not_a_file")

    content_raw = str(raw.get("content") or "")
    encoding = str(raw.get("encoding") or "")
    if encoding != "base64":
        raise HTTPException(status_code=400, detail="unsupported_encoding")

    try:
        decoded = base64.b64decode(content_raw, validate=False)
    except Exception:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="content_decode_failed")

    max_bytes = 256 * 1024
    truncated = len(decoded) > max_bytes
    if truncated:
        decoded = decoded[:max_bytes]

    try:
        text = decoded.decode("utf-8")
    except UnicodeDecodeError:
        text = decoded.decode("utf-8", errors="replace")

    return {
        "path": target_path,
        "ref": target_ref,
        "content": text,
        "truncated": truncated,
    }
