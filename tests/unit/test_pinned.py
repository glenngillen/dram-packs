"""Reading the minimum release's schema and block registry from a checkout's tags."""

from __future__ import annotations

import json
import subprocess

import pytest

from dram_pack_tools.diagnostics import PackContentError
from dram_pack_tools.pinned import load_pinned, min_cli
from tests.helpers.tree import write_tree

SCHEMA = "internal/pack/schema.json"
BLOCKS = "internal/pack/blocks.json"


def git(repo, *args):
    identity = ["-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"]
    subprocess.run(["git", *identity, "-C", str(repo), *args], check=True, capture_output=True)


def release(repo, tag, schema, blocks):
    if not (repo / ".git").exists():
        git(repo, "init")
    write_tree(repo, {SCHEMA: schema, BLOCKS: blocks})
    git(repo, "add", ".")
    git(repo, "commit", "-m", tag)
    git(repo, "tag", tag)


def valid(name):
    return json.dumps({"$defs": {name: {}}}), json.dumps({"blocks": {name: {"kind": "check", "params": {}}}})


def test_load_pinned_reads_the_named_release_whatever_is_checked_out(tmp_path):
    release(tmp_path, "v0.1.0", *valid("old"))
    release(tmp_path, "v0.2.0", *valid("new"))
    write_tree(tmp_path, {SCHEMA: "uncommitted"})
    p = load_pinned(tmp_path, "0.1.0")
    assert list(p.schema["$defs"]) == ["old"] and list(p.registry["blocks"]) == ["old"]
    assert p.revision == "v0.1.0"


def test_load_pinned_reports_a_missing_checkout_or_tag(tmp_path):
    release(tmp_path, "v0.1.0", *valid("x"))
    for checkout, version in ((tmp_path / "nowhere", "0.1.0"), (tmp_path, "9.9.9")):
        with pytest.raises(PackContentError) as err:
            load_pinned(checkout, version)
        assert err.value.diagnostics[0].code == "pinned-missing"


@pytest.mark.parametrize("schema, blocks", [('{"$defs": {}}', "{}"), ("{}", '{"blocks": {}}'), ("not json", "{}")])
def test_load_pinned_rejects_an_unusable_schema_or_registry(tmp_path, schema, blocks):
    release(tmp_path, "v0.1.0", schema, blocks)
    with pytest.raises(PackContentError) as err:
        load_pinned(tmp_path, "0.1.0")
    assert err.value.diagnostics[0].code == "pinned-invalid"


def test_min_cli_is_read_from_the_manifest(tmp_path):
    write_tree(tmp_path, {"pack.yaml": "id: a/b\nmin_cli: 1.2.3\n"})
    assert min_cli(tmp_path / "pack.yaml") == "1.2.3"


@pytest.mark.parametrize("line", ["", "min_cli: 0.1\n", "min_cli: v0.1.0\n", "min_cli: 0.1.0-preview.4\n"])
def test_min_cli_must_be_a_full_release_version(tmp_path, line):
    write_tree(tmp_path, {"pack.yaml": "id: a/b\n" + line})
    with pytest.raises(PackContentError) as err:
        min_cli(tmp_path / "pack.yaml")
    assert err.value.diagnostics[0].code == "min-cli"
