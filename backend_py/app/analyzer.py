from __future__ import annotations

import json
import os
import re
from dataclasses import dataclass
from pathlib import Path


LANG_NODE = "Node.js"
LANG_PYTHON = "Python"
LANG_GO = "Go"
LANG_JAVA = "Java"
LANG_PHP = "PHP"

TYPE_FRONTEND = "frontend"
TYPE_BACKEND = "backend"
TYPE_WORKER = "worker"
TYPE_UNKNOWN = "unknown"

_SKIP_DIRS = {".git", "node_modules", "dist", "build", "target", ".venv", "venv"}


class AnalyzeError(Exception):
    pass


class UnsupportedLanguage(AnalyzeError):
    pass


class EmptyRepository(AnalyzeError):
    pass


@dataclass
class AnalyzeResult:
    language: str
    project_type: str
    port: int
    has_dockerfile: bool
    entrypoint: str
    app_dir: str


def _is_empty_repo(repo_path: Path) -> bool:
    try:
        entries = [p for p in repo_path.iterdir() if p.name != ".git"]
    except Exception:
        return True
    return len(entries) == 0


def _safe_read(path: Path, max_bytes: int = 2_000_000) -> str:
    try:
        data = path.read_bytes()
    except Exception:
        return ""
    if len(data) > max_bytes:
        data = data[:max_bytes]
    return data.decode("utf-8", errors="ignore")


def _detect_language_in_preferred_dir(repo_path: Path, preferred: str) -> tuple[str, str] | None:
    clean = preferred.strip().replace("\\", "/")
    clean = clean.removeprefix("./").strip("/")
    if not clean or ".." in clean:
        return None

    abs_dir = repo_path / clean
    if not abs_dir.is_dir():
        return None

    if (abs_dir / "package.json").exists():
        return clean, LANG_NODE
    if (abs_dir / "requirements.txt").exists():
        return clean, LANG_PYTHON
    if (abs_dir / "go.mod").exists():
        return clean, LANG_GO
    if (abs_dir / "pom.xml").exists():
        return clean, LANG_JAVA
    if (abs_dir / "composer.json").exists():
        return clean, LANG_PHP
    return None


def _load_package_json(path: Path) -> dict:
    try:
        return json.loads(_safe_read(path))
    except Exception:
        return {}


def _has_dep(pkg: dict, names: list[str]) -> bool:
    deps = pkg.get("dependencies") or {}
    dev_deps = pkg.get("devDependencies") or {}
    for name in names:
        if name in deps or name in dev_deps:
            return True
    return False


def _score_node_candidate(abs_dir: Path, rel_dir: str) -> int:
    score = 0
    rel_lower = rel_dir.lower().replace("\\", "/")

    for hint in ["frontend", "client", "web", "ui", "app"]:
        if hint in rel_lower:
            score += 18
            break

    for hint in ["example", "examples", "sample", "samples", "demo", "docs", "test", "tests"]:
        if hint in rel_lower:
            score -= 20
            break

    pkg = _load_package_json(abs_dir / "package.json")
    scripts = pkg.get("scripts") or {}

    if scripts.get("build"):
        score += 16
    if scripts.get("preview"):
        score += 14
    if scripts.get("dev"):
        score += 12
    if scripts.get("start"):
        score += 10

    if _has_dep(pkg, ["vue", "vite", "nuxt", "react", "next"]):
        score += 30
    if _has_dep(pkg, ["express", "koa", "fastify", "nest"]):
        score += 16

    if len(scripts) == 0:
        score -= 10

    return score


def _score_candidate(repo_path: Path, abs_dir: Path, rel_dir: str, lang: str, depth: int) -> int:
    score = 100 - depth * 3
    if rel_dir == ".":
        score += 10
    if lang == LANG_NODE:
        score += _score_node_candidate(abs_dir, rel_dir)
    return score


def _detect_project_root_and_language(repo_path: Path) -> tuple[str, str]:
    manifest_lang = {
        "package.json": LANG_NODE,
        "requirements.txt": LANG_PYTHON,
        "go.mod": LANG_GO,
        "pom.xml": LANG_JAVA,
        "composer.json": LANG_PHP,
    }

    candidates: list[tuple[int, int, str, str]] = []

    for root, dirs, files in os.walk(repo_path):
        dirs[:] = [d for d in dirs if d.lower() not in _SKIP_DIRS]
        root_path = Path(root)

        for f in files:
            lang = manifest_lang.get(f.lower())
            if not lang:
                continue
            try:
                rel = root_path.relative_to(repo_path)
                rel_str = "." if str(rel) == "." else str(rel).replace("\\", "/")
            except Exception:
                rel_str = "."

            depth = 0 if rel_str == "." else rel_str.count("/") + 1
            score = _score_candidate(repo_path, root_path, rel_str, lang, depth)
            candidates.append((score, -depth, rel_str, lang))

    if not candidates:
        return "", ""

    candidates.sort(reverse=True)
    _, _, app_dir, language = candidates[0]
    return app_dir, language


def _join_app_root(repo_path: Path, app_dir: str) -> Path:
    if not app_dir or app_dir == ".":
        return repo_path
    out = repo_path
    for part in app_dir.replace("\\", "/").split("/"):
        if not part or part == ".":
            continue
        out = out / part
    return out


def _has_file_named(root: Path, filename: str) -> bool:
    for current, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d.lower() not in {".git", "node_modules"}]
        if any(f.lower() == filename.lower() for f in files):
            return True
    return False


def _detect_project_type(repo_path: Path, app_dir: str, language: str) -> str:
    root = _join_app_root(repo_path, app_dir)

    if language == LANG_NODE:
        pkg_text = _safe_read(root / "package.json").lower()
        if any(x in pkg_text for x in ['"react"', '"vue"', '"vite"', '"nuxt"']):
            return TYPE_FRONTEND
        if '"express"' in pkg_text:
            return TYPE_BACKEND

    if _has_file_named(root, "main.go"):
        return TYPE_BACKEND

    req = _safe_read(root / "requirements.txt").lower()
    if "celery" in req:
        return TYPE_WORKER

    return TYPE_UNKNOWN


def _parse_exposed_port(dockerfile_path: Path) -> int | None:
    if not dockerfile_path.exists():
        return None
    pattern = re.compile(r"^\s*EXPOSE\s+([0-9]{2,5})", re.IGNORECASE)
    try:
        for line in dockerfile_path.read_text(encoding="utf-8", errors="ignore").splitlines():
            m = pattern.match(line.strip())
            if m:
                return int(m.group(1))
    except Exception:
        return None
    return None


def _has_process_env_port(root: Path) -> bool:
    for current, dirs, files in os.walk(root):
        dirs[:] = [d for d in dirs if d.lower() not in {"node_modules", ".git", "dist", "build"}]
        for f in files:
            ext = Path(f).suffix.lower()
            if ext not in {".js", ".ts", ".mjs", ".cjs"}:
                continue
            content = _safe_read(Path(current) / f).lower()
            if "process.env.port" in content:
                return True
    return False


def _detect_port(repo_path: Path, app_dir: str, language: str, project_type: str, has_dockerfile: bool) -> int:
    root = _join_app_root(repo_path, app_dir)

    if has_dockerfile:
        parsed = _parse_exposed_port(repo_path / "Dockerfile")
        if parsed is not None:
            return parsed

    if language == LANG_NODE:
        if _has_process_env_port(root):
            return 3000
        pkg = _safe_read(root / "package.json").lower()
        if '"vite"' in pkg:
            return 5173

    if project_type == TYPE_BACKEND:
        return 8080
    if project_type == TYPE_FRONTEND:
        return 5173 if language == LANG_NODE else 3000
    return 8080


def _detect_node_entrypoint(app_root: Path, app_dir: str, project_type: str, port: int) -> str:
    pkg = _load_package_json(app_root / "package.json")
    scripts = pkg.get("scripts") or {}

    prefix = "npm"
    if app_dir and app_dir != ".":
        prefix = f"npm --prefix '{app_dir}'"

    def has(name: str) -> bool:
        return bool(str(scripts.get(name, "")).strip())

    if project_type == TYPE_FRONTEND:
        if has("preview"):
            return f"{prefix} run preview -- --host 0.0.0.0 --port {port}"
        if has("serve"):
            return f"{prefix} run serve"
        if has("dev"):
            return f"{prefix} run dev -- --host 0.0.0.0 --port {port}"
        if has("start"):
            return f"{prefix} start"
        return f"{prefix} run dev"

    if has("start"):
        return f"{prefix} start"
    if has("serve"):
        return f"{prefix} run serve"
    if has("dev"):
        return f"{prefix} run dev"
    if has("preview"):
        return f"{prefix} run preview -- --host 0.0.0.0 --port {port}"
    return f"{prefix} start"


def _detect_entrypoint(repo_path: Path, app_dir: str, language: str, project_type: str, port: int) -> str:
    root = _join_app_root(repo_path, app_dir)
    if language == LANG_NODE:
        return _detect_node_entrypoint(root, app_dir, project_type, port)

    if language == LANG_PYTHON:
        for candidate in ["main.py", "app.py", "run.py", "server.py"]:
            if (root / candidate).exists():
                return f"python {candidate}"
        for p in root.glob("*.py"):
            return f"python {p.name}"
        return "python main.py"

    if language == LANG_GO:
        return "./app"
    if language == LANG_JAVA:
        return "java -jar app.jar"
    return ""


def analyze_with_preferred_app_dir(repo_path: str, preferred_app_dir: str) -> AnalyzeResult:
    path = Path(repo_path)
    if not path.exists() or not path.is_dir():
        raise AnalyzeError("repo path is required")

    if _is_empty_repo(path):
        raise EmptyRepository("empty repository")

    app_dir, language = _detect_project_root_and_language(path)

    preferred = _detect_language_in_preferred_dir(path, preferred_app_dir) if preferred_app_dir else None
    if preferred is not None:
        app_dir, language = preferred

    if not language:
        raise UnsupportedLanguage("unsupported language")

    project_type = _detect_project_type(path, app_dir, language)
    has_dockerfile = (path / "Dockerfile").exists()
    port = _detect_port(path, app_dir, language, project_type, has_dockerfile)
    entrypoint = _detect_entrypoint(path, app_dir, language, project_type, port)

    return AnalyzeResult(
        language=language,
        project_type=project_type,
        port=port,
        has_dockerfile=has_dockerfile,
        entrypoint=entrypoint,
        app_dir=app_dir,
    )
