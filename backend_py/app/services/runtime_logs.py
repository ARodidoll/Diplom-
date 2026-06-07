from __future__ import annotations

import re
from threading import Lock


_MAX_LEN = 120_000
_logs_by_project: dict[str, str] = {}
_lock = Lock()
_ANSI_RE = re.compile(r"\x1b\[[0-?]*[ -/]*[@-~]")


def _sanitize_log_text(text: str) -> str:
    if not text:
        return ""
    cleaned = _ANSI_RE.sub("", text)
    # Remove carriage returns/backspaces from progress bars and keep readable lines.
    cleaned = cleaned.replace("\r", "\n").replace("\b", "")
    return cleaned


def set_log(project_id: str, text: str) -> None:
    text = _sanitize_log_text(text)
    with _lock:
        _logs_by_project[project_id] = text[-_MAX_LEN:]


def append_log(project_id: str, text: str) -> None:
    text = _sanitize_log_text(text)
    if not text:
        return
    with _lock:
        current = _logs_by_project.get(project_id, "")
        current += text
        if len(current) > _MAX_LEN:
            current = current[-_MAX_LEN:]
        _logs_by_project[project_id] = current


def get_log(project_id: str) -> str:
    with _lock:
        return _logs_by_project.get(project_id, "")
