"""Type-safe asynchronous exponential backoff retry decorator."""

from __future__ import annotations

import asyncio
from collections.abc import Awaitable, Callable
from functools import wraps
from typing import ParamSpec, TypeVar

P = ParamSpec("P")
R = TypeVar("R")


def async_retry(
    retries: int = 3,
    backoff: float = 1.5,
    initial_delay: float = 1.0,
) -> Callable[[Callable[P, Awaitable[R]]], Callable[P, Awaitable[R]]]:
    """Retries transient ConnectionError / TimeoutError calls with exponential backoff."""

    def decorator(func: Callable[P, Awaitable[R]]) -> Callable[P, Awaitable[R]]:
        @wraps(func)
        async def wrapper(*args: P.args, **kwargs: P.kwargs) -> R:
            delay = initial_delay
            attempts = max(1, retries)
            for attempt in range(attempts):
                try:
                    return await func(*args, **kwargs)
                except (ConnectionError, TimeoutError) as exc:
                    if attempt == attempts - 1:
                        raise exc
                    await asyncio.sleep(delay)
                    delay *= backoff
            raise RuntimeError("Unreachable")

        return wrapper

    return decorator
