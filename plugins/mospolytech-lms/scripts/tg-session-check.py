#!/usr/bin/env python3
# Checks that the Telegram session telegram-mcp uses is still signed in. setup.sh runs it inside
# telegram-mcp's own environment (uv run --directory <telegram-mcp> python <this file>), so
# telethon and python-dotenv come from there; .env is read from the current directory.
# Exit codes: 0 signed in; 3 not signed in (no session, revoked, logged out elsewhere);
# 4 could not check (network, Telegram unreachable) - the caller must not treat it as a bad session.
import asyncio
import os
import sys

from dotenv import load_dotenv
from telethon import TelegramClient, errors
from telethon.sessions import StringSession

SIGNED_OUT = tuple(
    getattr(errors, name)
    for name in (
        "AuthKeyUnregisteredError",
        "AuthKeyInvalidError",
        "AuthKeyDuplicatedError",
        "SessionRevokedError",
        "SessionExpiredError",
        "UserDeactivatedError",
        "UserDeactivatedBanError",
    )
    if hasattr(errors, name)
)


async def check() -> int:
    load_dotenv(os.path.join(os.getcwd(), ".env"))
    api_id = os.getenv("TELEGRAM_API_ID", "")
    api_hash = os.getenv("TELEGRAM_API_HASH", "")
    session = os.getenv("TELEGRAM_SESSION_STRING", "")
    if not (api_id.isdigit() and api_hash and session):
        return 3
    try:
        string_session = StringSession(session)
    except Exception:
        return 3
    client = TelegramClient(string_session, int(api_id), api_hash, receive_updates=False)
    try:
        await asyncio.wait_for(client.connect(), 30)
        authorized = await asyncio.wait_for(client.is_user_authorized(), 30)
        return 0 if authorized else 3
    except SIGNED_OUT:
        return 3
    except Exception as e:  # network and everything else: unknown, not "signed out"
        print(f"{type(e).__name__}: {e}", file=sys.stderr)
        return 4
    finally:
        try:
            await client.disconnect()
        except Exception:
            pass


if __name__ == "__main__":
    sys.exit(asyncio.run(check()))
