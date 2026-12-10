"""Shared read-only access to the CLI compatibility source."""

from __future__ import annotations

import pytest

from dram_pack_tools.pinned import checkout_path, checkout_revision, load_pinned


def pytest_report_header(config):
    checkout = checkout_path()
    return f"dram cli checkout: {checkout} at {checkout_revision(checkout) or 'an unknown revision'}"


@pytest.fixture(scope="session")
def pinned():
    """The schema and registry of the CLI checkout that is present, whatever revision it is on."""
    checkout = checkout_path()
    if not (checkout / "internal/pack/schema.json").is_file():
        pytest.skip(f"Dram CLI checkout not found at {checkout} (set DRAM_CLI_CHECKOUT); schema checks not run")
    return load_pinned(checkout, checkout_revision(checkout))
