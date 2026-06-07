from contextlib import asynccontextmanager
from typing import AsyncIterator

import asyncpg

from app.config import Settings


class DB:
    def __init__(self) -> None:
        self.pool: asyncpg.Pool | None = None

    async def connect(self, settings: Settings) -> None:
        self.pool = await asyncpg.create_pool(dsn=settings.database_url, min_size=1, max_size=10)

    async def close(self) -> None:
        if self.pool is not None:
            await self.pool.close()
            self.pool = None

    @asynccontextmanager
    async def acquire(self) -> AsyncIterator[asyncpg.Connection]:
        if self.pool is None:
            raise RuntimeError("database pool is not initialized")
        async with self.pool.acquire() as conn:
            yield conn


db = DB()
