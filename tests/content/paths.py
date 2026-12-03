"""Locations of this repository's real content (read-only in tests)."""

from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
CATALOGUE = REPO / "tools" / "catalogue.yaml"
SPECS = REPO / "specs"
PACK = REPO / "core"
CORE_PATTERNS = PACK / "patterns"
DRAFTS = REPO / "drafts"
DRAFT_PATTERNS = DRAFTS / "patterns"


class _Patterns:
    """A catalogue pattern's directory, wherever it lives.

    Patterns the pinned CLI can bind to a block ship in ``core/patterns``;
    the rest are authored in ``drafts/patterns``, outside the packaged tree.
    ``PATTERNS / pid`` finds either, so content checks cover all 41.
    """

    parent = PACK

    def __truediv__(self, pid: str) -> Path:
        core = CORE_PATTERNS / pid
        draft = DRAFT_PATTERNS / pid
        return draft if draft.exists() and not core.exists() else core


PATTERNS = _Patterns()


def shipped(pid: str) -> bool:
    """Whether a catalogue pattern is in the packaged core/ tree."""
    return (CORE_PATTERNS / pid / "pattern.yaml").is_file()


def reference_prefix(pid: str) -> str:
    """How a pattern's Markdown links the pack's shared reference docs."""
    return "../../reference/" if shipped(pid) else "../../../core/reference/"
