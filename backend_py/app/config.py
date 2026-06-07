import os
from dataclasses import dataclass
from typing import List


@dataclass
class Settings:
    port: int
    database_url: str
    jwt_secret: str
    jwt_ttl_hours: int
    access_token_enc_key: str
    frontend_origin: str
    frontend_origins: List[str]
    cookie_secure: bool
    github_client_id: str
    github_client_secret: str
    github_redirect_url: str
    deploy_mock: bool
    deploy_timeout_seconds: int
    container_registry: str
    gitops_repo_url: str
    gitops_auth_token: str
    argocd_server_url: str
    argocd_auth_token: str



def load_settings() -> Settings:
    frontend_origin = os.getenv("FRONTEND_ORIGIN", "http://localhost:5173")
    frontend_origins_raw = os.getenv("FRONTEND_ORIGINS", "")
    frontend_origins = [o.strip() for o in frontend_origins_raw.split(",") if o.strip()]
    if frontend_origin and frontend_origin not in frontend_origins:
        frontend_origins.append(frontend_origin)

    return Settings(
        port=int(os.getenv("BACKEND_PORT", "8080")),
        database_url=os.getenv("DATABASE_URL", "postgres://diplom:diplom@postgres:5432/diplom?sslmode=disable"),
        jwt_secret=os.getenv("JWT_SECRET", "change_me_please_32+_chars"),
        jwt_ttl_hours=int(os.getenv("JWT_TTL_HOURS", "24")),
        access_token_enc_key=os.getenv("ACCESS_TOKEN_ENC_KEY", ""),
        frontend_origin=frontend_origin,
        frontend_origins=frontend_origins,
        cookie_secure=os.getenv("COOKIE_SECURE", "false").lower() == "true",
        github_client_id=os.getenv("GITHUB_CLIENT_ID", ""),
        github_client_secret=os.getenv("GITHUB_CLIENT_SECRET", ""),
        github_redirect_url=os.getenv("GITHUB_REDIRECT_URL", ""),
        deploy_mock=os.getenv("DEPLOY_MOCK", "false").lower() == "true",
        deploy_timeout_seconds=int(os.getenv("DEPLOY_TIMEOUT_SECONDS", "180")),
        container_registry=os.getenv("CONTAINER_REGISTRY", "").strip(),
        gitops_repo_url=os.getenv("GITOPS_REPO_URL", "").strip(),
        gitops_auth_token=os.getenv("GITOPS_AUTH_TOKEN", "").strip(),
        argocd_server_url=os.getenv("ARGOCD_SERVER_URL", "").strip(),
        argocd_auth_token=os.getenv("ARGOCD_AUTH_TOKEN", "").strip(),
    )
