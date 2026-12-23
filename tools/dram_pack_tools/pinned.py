"""The Dram release the pack is checked against: its own ``min_cli``.

The schema and block registry are read, never copied, from that release's tag
in a Dram CLI checkout. Whatever commit the checkout has checked out does not
matter, and nothing in it is changed. Nothing here invents a field or a block.
"""

from __future__ import annotations

import json
import os
import re
import subprocess
from dataclasses import dataclass
from pathlib import Path
from typing import Any

from .diagnostics import Diagnostic, PackContentError
from .readers import load_yaml

MANIFEST = Path(__file__).resolve().parents[2] / "core" / "pack.yaml"
DEFAULT_CHECKOUT = Path("/Volumes/Development/infracost/dram")
CHECKOUT_ENV = "DRAM_CLI_CHECKOUT"
SCHEMA_PATH = "internal/pack/schema.json"
BLOCKS_PATH = "internal/pack/blocks.json"
VERSION = re.compile(r"\d+\.\d+\.\d+")


@dataclass(frozen=True)
class Pinned:
    schema: dict[str, Any]
    registry: dict[str, Any]
    revision: str | None


def checkout_path() -> Path:
    return Path(os.environ.get(CHECKOUT_ENV, str(DEFAULT_CHECKOUT)))


def min_cli(manifest: Path = MANIFEST) -> str:
    """The oldest Dram release the pack says it needs."""
    version = load_yaml(manifest).get("min_cli")
    if not isinstance(version, str) or not VERSION.fullmatch(version):
        raise PackContentError([Diagnostic(str(manifest), "min-cli", f"min_cli must be major.minor.patch, not {version!r}")])
    return version


def _read_json(checkout: Path, tag: str, path: str) -> Any:
    source = f"{checkout}@{tag}:{path}"
    # The checkout may belong to another user; this only reads from it.
    cmd = ["git", "-c", "safe.directory=*", "-C", str(checkout), "show", f"refs/tags/{tag}:{path}"]
    out = subprocess.run(cmd, capture_output=True, text=True, encoding="utf-8")
    if out.returncode != 0:
        message = f"cannot read it (is the tag fetched?): {out.stderr.strip()}"
        raise PackContentError([Diagnostic(source, "pinned-missing", message)])
    try:
        return json.loads(out.stdout)
    except ValueError as err:
        raise PackContentError([Diagnostic(source, "pinned-invalid", f"not valid JSON: {err}")]) from None


def load_pinned(checkout: Path, version: str) -> Pinned:
    """Read ``schema.json`` and ``blocks.json`` as Dram ``version`` was released."""
    checkout, tag = Path(checkout), f"v{version}"
    schema = _read_json(checkout, tag, SCHEMA_PATH)
    registry = _read_json(checkout, tag, BLOCKS_PATH)
    if not isinstance(schema, dict) or not isinstance(schema.get("$defs"), dict):
        raise PackContentError([Diagnostic(f"{tag}:{SCHEMA_PATH}", "pinned-invalid", "schema has no $defs")])
    if not isinstance(registry, dict) or not isinstance(registry.get("blocks"), dict):
        raise PackContentError([Diagnostic(f"{tag}:{BLOCKS_PATH}", "pinned-invalid", "registry has no blocks")])
    return Pinned(schema=schema, registry=registry, revision=tag)
