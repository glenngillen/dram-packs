"""Released Dram CLIs themselves load, show and evaluate the pack.

Every test runs against the pack's minimum release and the latest one, built by
``scripts/build-dram.sh``; skipped, with the reason, when they are not built. ``pack eval`` must be green: every propose case
passes against its recorded answer, and every recognition case is reported
unevaluable, never counted as a pass.
"""

from __future__ import annotations

import json
import shutil
import subprocess

import pytest

from dram_pack_tools.catalogue import coverage, load_catalogue
from dram_pack_tools.pack import block_refs
from dram_pack_tools.pinned import min_cli
from dram_pack_tools.readers import load_jsonl, load_yaml
from tests.content.paths import CATALOGUE, PACK, PATTERNS, REPO

pytestmark = pytest.mark.content



@pytest.fixture(scope="module", params=["min", "latest"])
def run(request):
    dram = REPO / ".tmp" / f"dram-{request.param}"
    if not dram.is_file():
        pytest.skip(f"no Dram build at {dram}; run scripts/build-dram.sh. Loader checks not run")

    def call(*args):
        return subprocess.run([str(dram), *args], cwd=REPO, capture_output=True, text=True, timeout=120)

    return call


@pytest.fixture(scope="module")
def authored():
    return coverage(load_catalogue(CATALOGUE), PATTERNS).authored


def test_the_minimum_build_is_min_cli_and_enforces_it(tmp_path):
    dram = REPO / ".tmp" / "dram-min"
    if not dram.is_file():
        pytest.skip(f"no Dram build at {dram}; run scripts/build-dram.sh. Loader checks not run")
    version = min_cli()
    out = subprocess.run([str(dram), "version"], capture_output=True, text=True, timeout=120)
    assert out.stdout.split()[:2] == ["dram", version], "stale or unversioned build; run scripts/build-dram.sh"
    major, minor, patch = version.split(".")
    newer = f"{major}.{minor}.{int(patch) + 1}"
    shutil.copytree(PACK, tmp_path / "core")
    manifest = tmp_path / "core" / "pack.yaml"
    manifest.write_text(manifest.read_text(encoding="utf-8").replace(f"min_cli: {version}", f"min_cli: {newer}"), encoding="utf-8")
    out = subprocess.run([str(dram), "pack", "validate", str(tmp_path / "core")], capture_output=True, text=True, timeout=120)
    assert out.returncode != 0 and f"needs CLI {newer}" in out.stdout + out.stderr


def test_cli_validates_the_index_and_pack(run, authored):
    out = run("pack", "validate", ".")
    assert out.returncode == 0, out.stderr
    assert "1 pack offered" in out.stdout
    assert f"glenngillen/core                  0.3.0  {len(authored)} pattern" in out.stdout


def test_cli_shows_every_pattern_enabled_with_its_propose_block(run, authored):
    out = run("pack", "show", "--dir", "core", "--json")
    assert out.returncode == 0, out.stderr
    [pack] = json.loads(out.stdout)
    assert pack["id"] == "glenngillen/core"
    shown = {p["id"]: p for p in pack["patterns"]}
    assert sorted(shown) == sorted(f"glenngillen/{p}" for p in authored)
    for pid in authored:
        p = shown[f"glenngillen/{pid}"]
        assert p["enabled"] is True and p["status"] == "preview", pid
        named = [(r.field, r.name) for r in block_refs(load_yaml(PATTERNS / pid / "pattern.yaml"))]
        assert [(b["field"], b["name"]) for b in p["blocks"] if not b["field"].startswith("effects")] == named, pid


def test_cli_eval_passes_every_propose_case_and_runs_no_recognition_case(run, authored):
    out = run("pack", "eval", "core", "--json")
    report = json.loads(out.stdout)
    cases = {p: load_jsonl(PATTERNS / p / "eval" / "cases.jsonl") for p in authored}
    runs = sum(isinstance(c["expect"], dict) for cs in cases.values() for c in cs)
    total = sum(len(cs) for cs in cases.values())
    assert out.returncode == 0, out.stdout[-2000:]
    assert (report["passed"], report["failed"], report["errors"]) == (runs, 0, 0)
    assert report["unevaluable"] == total - runs
    assert not report.get("unheld")


@pytest.fixture
def installed_state(tmp_path):
    """A throwaway state directory holding the pack as `dram pack install` lays it out.

    No network fetch happens: the tree is copied to ``<state>/packs/<id>`` and
    recorded in ``packs.json``, the two things Dram's ``registry.Dirs`` reads. The repo is the one the pack would really come from, because trust
    is decided by it; sha and digest are synthetic and unchecked for installs.
    """
    state = tmp_path / "state"
    shutil.copytree(PACK, state / "packs" / "glenngillen" / "core")
    record = {"id": "glenngillen/core", "repo": "github.com/glenngillen/dram-packs", "ref": "main", "sha": "0" * 40, "digest": "test", "version": "0.3.0", "installed": "2026-12-08T00:00:00Z"}
    (state / "packs.json").write_text(json.dumps({"registries": [], "installed": [record]}))
    return state


@pytest.fixture
def built_in(run, tmp_path):
    """The packs this release carries itself, as shown with nothing installed."""
    empty = tmp_path / "empty-state"
    empty.mkdir()
    packs = _show(run, empty)
    assert packs and all(p.startswith("infracost/") for p in packs)
    return packs


def _show(run, state, *extra):
    out = run("--state-dir", str(state), "pack", "show", "--json", "--blocks", *extra)
    assert out.returncode == 0, out.stderr
    return {p["id"]: p for p in json.loads(out.stdout)}


def test_cli_leaves_the_pack_out_until_the_person_opts_in(run, built_in, installed_state):
    """glenngillen/dram-packs is outside the allow-list, so an installed copy is
    skipped, with the command that opts in, rather than run."""
    out = run("--state-dir", str(installed_state), "pack", "show", "--json")
    assert out.returncode == 0, out.stderr
    assert sorted(p["id"] for p in json.loads(out.stdout)) == sorted(built_in)
    assert "not an allowed source" in out.stderr and "dram pack trust glenngillen/core" in out.stderr


def test_cli_loads_the_pack_beside_the_built_in_packs_once_trusted(run, built_in, installed_state):
    trusted = run("--state-dir", str(installed_state), "pack", "trust", "glenngillen/core")
    assert trusted.returncode == 0, trusted.stderr
    out = run("--state-dir", str(installed_state), "pack", "list", "--json")
    assert out.returncode == 0, out.stderr
    assert sorted(p["id"] for p in json.loads(out.stdout)) == sorted(["glenngillen/core", *built_in])
    packs = _show(run, installed_state)
    assert sorted(packs) == sorted(["glenngillen/core", *built_in])
    assert packs["glenngillen/core"]["trust"] == "unverified"
    pattern_ids = [q["id"] for p in packs.values() for q in p["patterns"]]
    assert len(pattern_ids) == len(set(pattern_ids)), "fully qualified pattern IDs collide"
    assert len(packs["glenngillen/core"]["patterns"]) == len(list(PATTERNS.iterdir()))


def test_loading_the_pack_leaves_built_in_packs_unchanged(run, built_in, installed_state):
    assert run("--state-dir", str(installed_state), "pack", "trust", "glenngillen/core").returncode == 0
    beside = _show(run, installed_state)
    for pid, alone in built_in.items():
        assert beside[pid] == alone, f"{pid} changed when glenngillen/core was loaded"
