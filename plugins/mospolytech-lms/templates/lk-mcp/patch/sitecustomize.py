# mospolytech-lms: fix for automatic re-login in mospolytech-mcp 1.0.1 (setup.sh lk auto).
#
# The server signs in again (LK_AUTO_RELOGIN) only when it decides that the portal rejected the
# session. Its check (auth._is_auth_failure) expects lk_api.php to answer a dead token with
# "400 and an empty body" (as observed 2026-10-07). Now the portal answers
# 400 {"error":"Invalid token"}, so the server takes it for "portal unavailable", serves its cache
# and never signs in again. This also accepts that body. The rest is upstream's logic: the token is
# re-checked with getUser before the session is dropped and the server signs in again.
#
# Python imports it at startup through PYTHONPATH (see docker-compose.yaml). If the upstream code
# changes shape, nothing is patched and the server runs as shipped.
import sys

try:
    from mospolytech_mcp import auth as _auth

    _upstream = _auth._is_auth_failure
    _APIError = _auth.APIError

    def _is_auth_failure(exc):
        if _upstream(exc):
            return True
        return (
            isinstance(exc, _APIError)
            and getattr(exc, "op", None) == "lk_api"
            and getattr(exc, "status_code", None) == 400
            and "invalid token" in str(getattr(exc, "body", "") or "").lower()
        )

    _auth._is_auth_failure = _is_auth_failure
    print("mospolytech-lms: relogin patch applied", file=sys.stderr)
except Exception as exc:  # never break the server
    print(f"mospolytech-lms: relogin patch not applied: {exc!r}", file=sys.stderr)
