import base64
import secrets
from datetime import datetime, timedelta, timezone
from urllib.parse import urlencode

import httpx
import jwt
from fastapi import APIRouter, HTTPException, Request, Response, status
from fastapi.responses import RedirectResponse

from app.config import Settings
from app.crypto import CryptoError, encrypt_access_token
from app.db import db

router = APIRouter()

_OAUTH_STATE_COOKIE = "oauth_state"
_SESSION_COOKIE = "session"


@router.get("/auth/github/login")
async def github_login(request: Request) -> Response:
    settings: Settings = request.app.state.settings
    if not settings.github_client_id or not settings.github_redirect_url:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    state = base64.urlsafe_b64encode(secrets.token_bytes(32)).decode("utf-8").rstrip("=")
    query = urlencode(
        {
            "client_id": settings.github_client_id,
            "redirect_uri": settings.github_redirect_url,
            "state": state,
            "scope": "read:user user:email repo",
        }
    )

    resp = RedirectResponse(url=f"https://github.com/login/oauth/authorize?{query}", status_code=status.HTTP_302_FOUND)
    resp.set_cookie(
        key=_OAUTH_STATE_COOKIE,
        value=state,
        max_age=10 * 60,
        path="/",
        secure=settings.cookie_secure,
        httponly=True,
        samesite="lax",
    )
    return resp


@router.get("/auth/github/callback")
async def github_callback(request: Request) -> Response:
    settings: Settings = request.app.state.settings

    code = (request.query_params.get("code") or "").strip()
    state = (request.query_params.get("state") or "").strip()
    if not code or not state:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail="bad_request")

    expected_state = request.cookies.get(_OAUTH_STATE_COOKIE)
    if not expected_state or expected_state != state:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail="invalid_state")

    if not settings.github_client_id or not settings.github_client_secret or not settings.github_redirect_url:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    try:
        async with httpx.AsyncClient(timeout=20.0) as client:
            token_resp = await client.post(
                "https://github.com/login/oauth/access_token",
                data={
                    "client_id": settings.github_client_id,
                    "client_secret": settings.github_client_secret,
                    "code": code,
                    "redirect_uri": settings.github_redirect_url,
                },
                headers={"Accept": "application/json", "Content-Type": "application/x-www-form-urlencoded"},
            )
            if token_resp.status_code < 200 or token_resp.status_code >= 300:
                raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_oauth_failed")

            token_body = token_resp.json()
            access_token = str(token_body.get("access_token", "")).strip()
            if not access_token:
                raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_oauth_failed")

            gh_user_resp = await client.get(
                "https://api.github.com/user",
                headers={"Accept": "application/vnd.github+json", "Authorization": f"Bearer {access_token}"},
            )
            if gh_user_resp.status_code < 200 or gh_user_resp.status_code >= 300:
                raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

            gh_user = gh_user_resp.json()
            github_id = gh_user.get("id")
            username = gh_user.get("login")
            email = gh_user.get("email")
            if not github_id or not username:
                raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

            if not email:
                email_resp = await client.get(
                    "https://api.github.com/user/emails",
                    headers={"Accept": "application/vnd.github+json", "Authorization": f"Bearer {access_token}"},
                )
                if 200 <= email_resp.status_code < 300:
                    email_items = email_resp.json()
                    if isinstance(email_items, list):
                        primary_verified = next(
                            (
                                item.get("email")
                                for item in email_items
                                if isinstance(item, dict) and item.get("primary") and item.get("verified") and item.get("email")
                            ),
                            None,
                        )
                        fallback_verified = next(
                            (
                                item.get("email")
                                for item in email_items
                                if isinstance(item, dict) and item.get("verified") and item.get("email")
                            ),
                            None,
                        )
                        email = primary_verified or fallback_verified
    except HTTPException:
        raise
    except Exception:
        raise HTTPException(status_code=status.HTTP_502_BAD_GATEWAY, detail="github_api_failed")

    try:
        encrypted_token = encrypt_access_token(access_token, settings.access_token_enc_key)
    except CryptoError:
        raise HTTPException(status_code=status.HTTP_500_INTERNAL_SERVER_ERROR, detail="internal_error")

    upsert_query = """
    INSERT INTO users (github_id, username, email, access_token)
    VALUES ($1, $2, $3, $4)
    ON CONFLICT (github_id) DO UPDATE
    SET username = EXCLUDED.username,
        email = EXCLUDED.email,
        access_token = EXCLUDED.access_token
    RETURNING id, username
    """
    async with db.acquire() as conn:
        user_row = await conn.fetchrow(upsert_query, int(github_id), str(username), email, encrypted_token)

    now = datetime.now(timezone.utc)
    payload = {
        "user_id": str(user_row["id"]),
        "username": str(user_row["username"]),
        "sub": str(user_row["id"]),
        "iat": int(now.timestamp()),
        "exp": int((now + timedelta(hours=settings.jwt_ttl_hours)).timestamp()),
    }
    session_token = jwt.encode(payload, settings.jwt_secret, algorithm="HS256")

    redirect = RedirectResponse(url=f"{settings.frontend_origin}/dashboard", status_code=status.HTTP_302_FOUND)
    redirect.delete_cookie(key=_OAUTH_STATE_COOKIE, path="/")
    redirect.set_cookie(
        key=_SESSION_COOKIE,
        value=session_token,
        max_age=settings.jwt_ttl_hours * 3600,
        path="/",
        secure=settings.cookie_secure,
        httponly=True,
        samesite="lax",
    )
    return redirect


@router.post("/auth/logout", status_code=204)
async def logout(request: Request, response: Response) -> Response:
    settings: Settings = request.app.state.settings
    response.delete_cookie(key=_SESSION_COOKIE, path="/", secure=settings.cookie_secure, httponly=True, samesite="lax")
    return response
