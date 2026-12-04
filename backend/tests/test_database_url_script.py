"""deploy/database-url.sh percent-encodes the password into DATABASE_URL."""

import subprocess
import sys
from pathlib import Path
from urllib.parse import unquote, urlsplit

import pytest

SCRIPT = Path(__file__).resolve().parents[2] / "deploy" / "database-url.sh"


def _build(env: dict[str, str]) -> str:
    # Run the script's own python3 lookup against this interpreter.
    shim = Path(sys.executable).parent
    out = subprocess.run(  # noqa: S603
        ["sh", "-c", f'. "{SCRIPT}"; build_database_url; printf %s "${{DATABASE_URL:-}}"'],  # noqa: S607
        env={"PATH": f"{shim}:/usr/bin:/bin", **env},
        capture_output=True,
        text=True,
        check=True,
    )
    return out.stdout


BASE = {
    "OPENFLAKE_DB_HOST": "of-postgres",
    "OPENFLAKE_DB_USER": "openflake",
    "OPENFLAKE_DB_NAME": "openflake",
}


@pytest.mark.skipif(not SCRIPT.exists(), reason="deploy/ not available")
@pytest.mark.parametrize("password", ["p@ss:word", "a/b#c%d?e", "plain-hex0123"])
def test_password_is_encoded_and_round_trips(password: str):
    url = _build({**BASE, "POSTGRES_PASSWORD": password})
    parts = urlsplit(url)
    assert parts.hostname == "of-postgres"
    assert parts.port == 5432
    assert parts.path == "/openflake"
    assert unquote(parts.password or "") == password
    if password == "p@ss:word":
        assert url == "postgresql+asyncpg://openflake:p%40ss%3Aword@of-postgres:5432/openflake"


@pytest.mark.skipif(not SCRIPT.exists(), reason="deploy/ not available")
def test_existing_database_url_is_left_alone():
    url = _build(
        {**BASE, "POSTGRES_PASSWORD": "x", "DATABASE_URL": "postgresql+asyncpg://u:p@h/d"}
    )
    assert url == "postgresql+asyncpg://u:p@h/d"


@pytest.mark.skipif(not SCRIPT.exists(), reason="deploy/ not available")
def test_nothing_set_without_host():
    assert _build({"POSTGRES_PASSWORD": "x"}) == ""
