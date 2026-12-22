"""Shared read-only access to the schema of the pack's minimum Dram release."""

from __future__ import annotations

import pytest

from dram_pack_tools.pinned import checkout_path, load_pinned, min_cli


@pytest.fixture(scope="session")
def pinned():
    checkout = checkout_path()
    if not (checkout / ".git").exists():
        pytest.skip(f"Dram CLI checkout not found at {checkout} (set DRAM_CLI_CHECKOUT); schema checks not run")
    return load_pinned(checkout, min_cli())
