from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from app.config import load_settings
from app.db import db
from app.routers import api, auth, system


@asynccontextmanager
async def lifespan(app: FastAPI):
    settings = load_settings()
    app.state.settings = settings
    await db.connect(settings)
    async with db.acquire() as conn:
        await conn.execute(
            """
            ALTER TABLE IF EXISTS projects
              ADD COLUMN IF NOT EXISTS environment VARCHAR(32) NOT NULL DEFAULT 'production',
              ADD COLUMN IF NOT EXISTS tags TEXT[] NOT NULL DEFAULT '{}'
            """
        )
    try:
        yield
    finally:
        await db.close()


app = FastAPI(lifespan=lifespan)
settings = load_settings()

app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.frontend_origins,
    allow_origin_regex=(
        r"^(https?://(localhost|127\.0\.0\.1)(:\d+)?"
        r"|chrome-extension://[a-z]{32}"
        r"|moz-extension://[0-9a-fA-F-]+)$"
    ),
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(system.router)
app.include_router(auth.router)
app.include_router(api.router)
