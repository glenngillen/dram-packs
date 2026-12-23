"""Build each pattern's ``propose`` recommendation files from one spec.

Every pattern in the pack recommends through Dram's ``propose`` block: a
model reads the person's history with no tools, proposes setup changes, and
Dram's code keeps only the items whose citations clear the evidence bar. The
files that block needs are repetitive and must agree with each other, so they
are generated from ``authoring/propose/<pattern>.yaml``:

* ``judge.md``     the pack-authored prompt, with every placeholder the CLI fills
* ``kinds.yaml``   what an item may be
* ``effects.yaml`` how the CLI figures an item's saving
* ``writes.yaml``  the answer's schema
* ``agents.md``    what the agents support, from ``tools/templates/agents.md``
* ``pattern.yaml`` its header comment, ``enabled``, ``version``, ``detection``,
  ``verify`` and ``confirm``; everything else in it is left as written
* ``eval/``        one fixture and one recorded model answer per propose case,
  and those cases (``pos-101``, ``neg-101`` and on) at the top of ``cases.jsonl``; the recognition cases already
  there are kept, marked unevaluable

A recorded answer is written by hand, so a case tests Dram's parse and verify
stages (citations, the evidence bar, the signal, the vocabulary, the no-grade
rule), never the model's judgement. ``check`` reports any generated file that
differs from what the spec builds.

    python -m dram_pack_tools.propose build [pattern ...]
    python -m dram_pack_tools.propose check
"""

from __future__ import annotations

import copy
import json
import re
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Any

import yaml

REPO = Path(__file__).resolve().parents[2]
SPECS = REPO / "authoring" / "propose"
PATTERNS = REPO / "core" / "patterns"
AGENTS_TEMPLATE = REPO / "tools" / "templates" / "agents.md"

# The CLI's effects (internal/blocks/propose/kinds.go) and the savings block
# each names. An effect whose help names a signal is offered only with it.
EFFECTS: dict[str, dict[str, Any]] = {
    "removes-turns": {"block": "saved_turns"},
    "reprices": {"block": "repriced_calls", "requires": ["from_model", "to_model"]},
    "shrinks-context": {"block": "trimmed_context", "signal": "context"},
    "avoids-rebuilds": {"block": "avoided_rebuilds", "signal": "cache-rebuild"},
    "reduces-work": {"block": "shared_reduction", "requires": ["share"]},
}
SIGNALS = {
    "skill", "tool", "shell", "tool-error", "declined", "background-unseen", "followup-changes-files",
    "model", "model-switch", "context", "compaction", "cache-rebuild", "job", "project", "short-prompt",
    "command-only", "redo", "none",
}
TAGS = {"instructions", "skill", "script", "config", "model"}
WINDOW_END = datetime(2026, 11, 20, tzinfo=timezone.utc)
FIRST_DAY = datetime(2026, 11, 10, 9, 0, tzinfo=timezone.utc)
CASE_OFFSET = 100  # propose cases are pos-101, neg-101, ...: Dram requires pos-N/neg-N ids
GENERATED_NOTE = "Generated from authoring/propose/{pid}.yaml by tools/dram_pack_tools/propose.py; edit the spec, then rebuild."


class SpecError(ValueError):
    pass


def load_spec(pid: str) -> dict[str, Any]:
    path = SPECS / f"{pid}.yaml"
    spec = yaml.safe_load(path.read_text(encoding="utf-8"))
    if spec.get("pattern") != pid:
        raise SpecError(f"{path}: pattern must be {pid}")
    for key in ("goal", "look_for", "leave_out", "setup", "kinds", "may_cite", "effects", "cases"):
        if not spec.get(key):
            raise SpecError(f"{path}: {key} is required")
    for s in spec["may_cite"]:
        name = next(iter(s)) if isinstance(s, dict) else s
        if name not in SIGNALS:
            raise SpecError(f"{path}: may_cite {name} is not a signal the CLI counts")
    for e in spec["effects"]:
        if e not in EFFECTS:
            raise SpecError(f"{path}: effect {e} is not one the CLI figures")
        need = EFFECTS[e].get("signal")
        if need and need not in _signal_names(spec):
            raise SpecError(f"{path}: effect {e} needs the {need} signal in may_cite")
    for k in spec["kinds"]:
        if k.get("tag") not in TAGS:
            raise SpecError(f"{path}: kind {k.get('id')} needs a tag from {sorted(TAGS)}")
    return spec


def _signal_names(spec: dict[str, Any]) -> list[str]:
    return [next(iter(s)) if isinstance(s, dict) else s for s in spec["may_cite"]]


# --- prompt -----------------------------------------------------------------

def _bullets(items: list[str]) -> str:
    return "\n".join(f"- {_flat(i)}" for i in items)


def _flat(text: str) -> str:
    return " ".join(str(text).split())


def judge(spec: dict[str, Any], name: str) -> str:
    jobs = "job" in _signal_names(spec)
    labels = '"S3:p5" for a prompt' + (', "J2" for an unattended job' if jobs else "")
    attended = (
        "- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works."
    )
    hint = f"\n  {_flat(spec['signal_hint'])}" if spec.get("signal_hint") else ""
    extra = "".join(f"\n- {_flat(r)}" for r in spec.get("rules", []))
    return f"""You are reviewing one person's recent use of AI coding agents for one way of working, **{name}**: {_flat(spec['goal'])}

{_flat(spec.get('why', ''))}

You get:
{{{{inputs}}}}

Find where this way of working was missing and a change to their setup would have helped:
{_bullets(spec['look_for'])}

Leave out:
{_bullets(spec['leave_out'])}
{attended}

What in SETUP already carries it: {_flat(spec['setup'])} Read SETUP before proposing.

Propose changes of these kinds only:
{{{{kinds}}}}

{{{{agents}}}}

Rules:
- Each item is sent to their agent as "Make this change to my AI agent setup". So every item is one change to a file, setting, hook, skill, command or script that makes this way of working happen without the person having to remember it. Never propose a habit on its own.
- HISTORY shows each shell command only as its program and subcommand ("git push", "npm run", "cat") and each tool only by name; arguments, flags and file paths are not shown. Rely on a file, flag or full command only where the prompt or the start of the reply names it.
- Back every item with at least {{{{min_occurrences}}}} occurrences across at least {{{{min_sessions}}}} sessions, cited by label: {labels}. Cite every prompt you rely on, each one that shows the problem. Cite only prompts shown individually: a summary line stands for prompts that cannot be cited.
- At most {{{{max}}}} items, the most useful first. Each item is one change to one file or setting. Merge only proposals that are the same change.
- Do not propose what SETUP already has unless you are changing it. Where a rule they wrote is still being broken, propose a hook or command that enforces it rather than more wording. Set "existing" to the skill or command name, or the instruction file path, the change edits; else "".
- Be exact. For a change to an existing file, quote what to add or replace in it. For anything new, give the file's full content or the exact config, and name the file path.
- Give a "signal": a structural test that counts the problem as it happens now, in the cited history, without reading anyone's words; after the change it should match less, which is how the change is confirmed. It must match the cited prompts today, never a command, skill or file the change would create. A command value matches the start of the command as it ran, so name a longer one than HISTORY shows only where the prompt or reply text gives it. Types:
{{{{signals}}}}{hint}
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{{{effects}}}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.{extra}
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
""".replace("\n\n\n", "\n\n")


# --- small files ------------------------------------------------------------

def _yaml(header: str, data: Any) -> str:
    body = yaml.safe_dump(data, sort_keys=False, allow_unicode=True, width=100)
    return f"# {header}\n{body}"


def kinds_yaml(spec, pid) -> str:
    kinds = [{"id": k["id"], "tag": k["tag"], "help": _flat(k["help"])} for k in spec["kinds"]]
    return _yaml(f"What a proposed item may be. Listed in the prompt in this order. {GENERATED_NOTE.format(pid=pid)}", {"kinds": kinds})


def effects_yaml(spec, pid) -> str:
    out = []
    for e in spec["effects"]:
        one = {"id": e, "block": EFFECTS[e]["block"]}
        if "requires" in EFFECTS[e]:
            one["requires"] = list(EFFECTS[e]["requires"])
        if "signal" in EFFECTS[e]:
            one["signal"] = EFFECTS[e]["signal"]
        out.append(one)
    return _yaml(f"How code works out what an item saves; each names a savings block in the CLI. {GENERATED_NOTE.format(pid=pid)}", {"effects": out})


def writes_yaml(spec, pid) -> str:
    fields = {
        "title": {"max_length": 80},
        "unit": {"max_length": 80},
        "problem": {"max_length": 400},
        "change": {"max_length": 3000},
        "kind": {"one_of": "kinds"},
        "effect": {"one_of": "effects"},
        "signal": {"one_of": "may_cite", "with": ["value", "project"]},
        "citations": {"list": True},
        "share": {"integer": True, "min": 0, "max": 100},
        "same_as": {},
        "existing": {},
        "from_model": {},
        "to_model": {},
        "forks": {},
    }
    return _yaml(
        f"The fields the model writes for each item, and their limits: the answer's schema. {GENERATED_NOTE.format(pid=pid)}",
        {"items": {"max": spec.get("max_items", 3), "fields": fields}},
    )


def model_block(spec) -> dict[str, Any]:
    return {
        "block": "propose",
        "prompt": "judge.md",
        "agents": "agents.md",
        "input": ["current", "setup", "history"],
        "window_days": spec.get("window_days", 14),
        "max_items": spec.get("max_items", 3),
        "kinds": "kinds.yaml",
        "effects": "effects.yaml",
        "may_cite": spec["may_cite"],
    }


# --- pattern.yaml -----------------------------------------------------------

_TOP = re.compile(r"^([a-z_]+):")


def _split_top(text: str) -> tuple[list[str], list[tuple[str, list[str]]]]:
    """Leading comment lines, then (key, lines) per top-level key."""
    lines = text.splitlines()
    i = 0
    while i < len(lines) and (lines[i].startswith("#") or not lines[i].strip()):
        i += 1
    blocks: list[tuple[str, list[str]]] = []
    for line in lines[i:]:
        m = _TOP.match(line)
        if m:
            blocks.append((m.group(1), [line]))
        elif blocks:
            blocks[-1][1].append(line)
    return lines[:i], blocks


def _drop_sub(lines: list[str], key: str) -> list[str]:
    """Remove a two-space-indented key and its body from a top-level block."""
    out, skipping = [], False
    for line in lines:
        if line.startswith(f"  {key}:"):
            skipping = True
            continue
        if skipping and (line.startswith("   ") or not line.strip()):
            continue
        skipping = False
        out.append(line)
    return out


def pattern_yaml(text: str, spec: dict[str, Any], pid: str, name: str, group_name: str, rung: int) -> str:
    _, blocks = _split_top(text)
    header = [
        f"# {name} ({group_name}, rung {rung}). Full definition: definition.md.",
        "#",
        "# Recommends through Dram's propose block. A model reads the person's",
        "# history with no tools and proposes setup changes that make this way of",
        "# working the default (judge.md, kinds.yaml); Dram keeps only items whose",
        "# cited prompts clear the verify bar. It does not credit the person when",
        "# they already work this way: Seen, Forming and Established are not",
        "# reported. See definition.md, Detection.",
        f"# detection, verify, confirm, enabled and version: {GENERATED_NOTE.format(pid=pid)}",
    ]
    rendered: dict[str, list[str]] = {}
    order: list[str] = []
    for key, lines in blocks:
        while lines and not lines[-1].strip():
            lines.pop()
        if key in ("detection", "verify", "confirm"):
            continue
        if key == "continuous":
            lines = _drop_sub(lines, "mechanisms")
        if key == "enabled":
            lines = ["enabled: true"]
        if key == "version":
            lines = [f"version: {spec.get('version', 2)}"]
        rendered[key] = lines
        order.append(key)
    gen: list[str] | None = yaml.safe_dump(
        {
            "detection": {"model": model_block(spec)},
            "verify": {"min_occurrences": 3, "min_sessions": 2},
            "confirm": {"after_sessions": 3, "fixed_when_rate_falls_by_percent": 50, "reopen_when": "rate_not_falling"},
        },
        sort_keys=False,
        width=100,
    ).rstrip("\n").split("\n")
    out = header[:]
    for key in order:
        lines = rendered[key]
        if key == "seen" and gen is not None:
            out += [""] + gen + [""]
            gen = None
        if len(lines) > 1:
            out += [""] + lines + [""]
        else:
            out += lines
    if gen is not None:
        out += [""] + gen
    text = "\n".join(out).strip("\n") + "\n"
    return re.sub(r"\n{3,}", "\n\n", text)


# --- fixtures ---------------------------------------------------------------

def _ts(t: datetime) -> str:
    return t.strftime("%Y-%m-%dT%H:%M:%SZ")


def _call(c: Any) -> str:
    if isinstance(c, str):
        return c
    (tool, arg), = c.items()
    if tool == "bash":
        return "Bash " + json.dumps({"command": arg})
    if tool in ("edit", "write", "read"):
        return tool.capitalize() + " " + json.dumps({"file_path": arg})
    if tool == "skill":
        return "Skill " + json.dumps({"skill": arg})
    return f"{tool} " + json.dumps(arg if isinstance(arg, dict) else {"input": arg})


def fixture(history: list[dict[str, Any]]) -> dict[str, Any]:
    sessions, evidence, usage, rebuilds = [], [], [], []
    for n, s in enumerate(history, start=1):
        sid = s.get("id", f"s{n}")
        start = FIRST_DAY + timedelta(days=s.get("day", n - 1), hours=s.get("hour", 0))
        meta: dict[str, Any] = {
            "session_id": sid,
            "source": s.get("source", "claude"),
            # Not /home: Dram looks these invented paths up, and macOS sends every
            # lookup under /home to the automounter, which made an eval take minutes.
            "cwd": s.get("cwd", "/Users/dana/code/orchard-api"),
            "root": s.get("root", "/Users/dana/.claude"),
            "git_branches": [s.get("branch", "main")],
        }
        if s.get("headless"):
            meta["entrypoint"] = "sdk-cli"
        if s.get("subagent"):
            meta["subagent"] = True
        ids: list[str] = []
        t = start
        for p, turn in enumerate(s["turns"], start=1):
            t = start + timedelta(minutes=turn.get("minute", (p - 1) * 30))
            pid_ = f"{sid}-p{p}"
            if turn.get("background_done_minutes_before"):
                # A finished background task arrives as a non-prompt user record.
                done = t - timedelta(minutes=int(turn["background_done_minutes_before"]))
                evidence.append({"id": f"{pid_}-task", "role": "user", "ref": None, "text": "<task-notification>", "timestamp": _ts(done), "task": {"status": "completed"}})
                ids.append(f"{pid_}-task")
            e: dict[str, Any] = {"id": pid_, "role": "user", "prompt": True, "ref": None, "text": str(turn.get("prompt", "")), "timestamp": _ts(t)}
            if turn.get("invocation"):
                e["invocation"] = turn["invocation"]
            evidence.append(e)
            ids.append(pid_)
            k = 0
            for c in turn.get("calls", []):
                k += 1
                at = t + timedelta(seconds=20 * k)
                cid = f"{sid}-p{p}-c{k}"
                call = _call(c)
                evidence.append({"id": cid, "role": "tool_call", "ref": None, "text": call, "timestamp": _ts(at)})
                ids.append(cid)
                outcome = None
                for kind in ("errors", "declined"):
                    if k in turn.get(kind, []):
                        outcome = kind
                if outcome:
                    rid = f"{cid}-r"
                    r = {"id": rid, "role": "tool_result", "ref": None, "text": f"CALL: {call}\nRESULT: " + ("command failed" if outcome == "errors" else "The user declined this tool call."), "timestamp": _ts(at + timedelta(seconds=5))}
                    r["tool_error" if outcome == "errors" else "rejected"] = True
                    evidence.append(r)
                    ids.append(rid)
            if turn.get("compaction"):
                cid = f"{sid}-p{p}-compact"
                evidence.append({"id": cid, "role": "context_event", "ref": None, "text": "compacted", "timestamp": _ts(t + timedelta(seconds=15)), "context_signal": {"kind": "compaction"}})
                ids.append(cid)
            if turn.get("reply"):
                rid = f"{sid}-p{p}-a"
                evidence.append({"id": rid, "role": "assistant", "ref": None, "text": str(turn["reply"]), "timestamp": _ts(t + timedelta(seconds=20 * k + 10))})
                ids.append(rid)
            u = turn.get("usage") or s.get("usage")
            if u:
                tokens = int(turn.get("tokens", u.get("input_tokens", 20000)))
                model = turn.get("model", u.get("model", "claude-sonnet-4-5"))
                if turn.get("cache_rebuild"):
                    rebuilds.append({
                        "at": _ts(t + timedelta(seconds=10)), "cause": turn["cache_rebuild"], "extra_high_usd": "0.40",
                        "idle_minutes": 90 if turn["cache_rebuild"] == "idle" else 0, "model": model,
                        "session_id": sid, "source": meta["source"], "tokens": tokens, "usage_id": f"{sid}-p{p}-u",
                    })
                usage.append({
                    "basis": "reported", "id": f"{sid}-p{p}-u", "model": model, "native": {}, "ref": None,
                    "session_id": sid, "source": meta["source"], "timestamp": _ts(t + timedelta(seconds=10)),
                    "tokens": {"input_tokens": tokens, "output_tokens": 800, "total_tokens": tokens + 800},
                })
        sessions.append({
            "meta": meta,
            "title": s.get("title", f"Session {n}"),
            "tokens": {},
            "work_records": [{"id": f"{sid}-w", "intent": "", "tokens": None, "evidence_ids": ids}],
        })
    activity: dict[str, Any] = {"window": {"start": _ts(WINDOW_END - timedelta(days=14)), "end": _ts(WINDOW_END)}, "sessions": sessions}
    if rebuilds:
        activity["cache_rebuilds"] = {"avoidable_high_usd": "0", "rebuilds": rebuilds, "spend_high_usd": "0"}
    return {
        "activity": activity,
        "evidence": evidence,
        "usage": usage,
    }


ANSWER_DEFAULTS = {
    "same_as": "", "kind": "", "title": "", "unit": "", "problem": "", "change": "", "existing": "",
    "effect": "removes-turns", "from_model": "", "to_model": "", "citations": [],
    "signal": {"type": "none", "value": "", "project": ""}, "share": 0, "forks": "",
}


def answer(items: list[dict[str, Any]]) -> dict[str, Any]:
    out = []
    for i in items:
        one = copy.deepcopy(ANSWER_DEFAULTS)
        one.update({k: v for k, v in i.items() if k != "signal"})
        sig = i.get("signal", "none")
        if isinstance(sig, str):
            sig = {"type": sig}
        one["signal"] = {"type": sig.get("type", "none"), "value": str(sig.get("value", "")), "project": sig.get("project", "")}
        for k in ("title", "problem", "change", "unit"):
            one[k] = _flat(one[k]) if k != "change" else str(one[k]).strip()
        out.append(one)
    return {"items": out}


def _json(data: Any) -> str:
    return json.dumps(data, indent=2, ensure_ascii=False) + "\n"


def eval_files(spec: dict[str, Any], old_cases: list[dict[str, Any]]) -> dict[str, str]:
    files: dict[str, str] = {}
    histories: dict[str, list] = {}
    lines: list[str] = []
    for c in spec["cases"]:
        polarity, _, n = c["id"].partition("-")
        cid = f"{polarity}-{CASE_OFFSET + int(n)}"
        hist = c.get("history") or histories[c["same_history_as"]]
        histories[c["id"]] = hist
        name = c.get("fixture", c["id"])
        files[f"eval/fixtures/{name}.json"] = _json(fixture(hist))
        files[f"eval/fixtures/{name}.answer.json"] = _json(answer(c["answer"]))
        exp = c["expect"]
        expect = {"proposes": "nothing"} if exp == "nothing" else {"proposes": {"kind": exp["kind"], "signal": exp["signal"]}}
        lines.append(json.dumps({"id": cid, "packet": f"fixtures/{name}.json", "expect": expect, "why": _flat(c["why"])}, ensure_ascii=False))
    reason = (
        "a recognition case: this pattern recommends through propose, which proposes setup changes "
        "and never credits the person with Seen, Forming or Established, so no recognition case can run"
    )
    for c in old_cases:
        if isinstance(c.get("expect"), dict):
            continue
        c = dict(c)
        c["unevaluable"] = reason
        lines.append(json.dumps(c, ensure_ascii=False))
    files["eval/cases.jsonl"] = "\n".join(lines) + "\n"
    return files


# --- whole pattern ----------------------------------------------------------

def _catalogue_entry(pid: str) -> tuple[str, str, int]:
    """The pattern's shown name, its group's name and its rung."""
    pdir = PATTERNS / pid
    manifest = yaml.safe_load((pdir / "pattern.yaml").read_text(encoding="utf-8"))
    name = yaml.safe_load((pdir / "text.yaml").read_text(encoding="utf-8"))["name"]
    groups = yaml.safe_load((REPO / "core" / "groups.yaml").read_text(encoding="utf-8"))["groups"]
    group = next(g["name"] for g in groups if g["id"] == manifest["group"])
    return name, group, int(manifest["rung"])


def built(pid: str) -> dict[str, str]:
    spec = load_spec(pid)
    name, group_name, rung = _catalogue_entry(pid)
    pdir = PATTERNS / pid
    old_cases = [json.loads(l) for l in (pdir / "eval" / "cases.jsonl").read_text(encoding="utf-8").splitlines() if l.strip()]
    files = {
        "judge.md": judge(spec, name),
        "kinds.yaml": kinds_yaml(spec, pid),
        "effects.yaml": effects_yaml(spec, pid),
        "writes.yaml": writes_yaml(spec, pid),
        "agents.md": AGENTS_TEMPLATE.read_text(encoding="utf-8"),
        "pattern.yaml": pattern_yaml((pdir / "pattern.yaml").read_text(encoding="utf-8"), spec, pid, name, group_name, rung),
    }
    files.update(eval_files(spec, old_cases))
    return files


def build(pids: list[str]) -> None:
    for pid in pids:
        pdir = PATTERNS / pid
        files = built(pid)
        fixtures = pdir / "eval" / "fixtures"
        if fixtures.exists():
            for f in fixtures.iterdir():
                if f"eval/fixtures/{f.name}" not in files:
                    f.unlink()
        for rel, body in files.items():
            path = pdir / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(body, encoding="utf-8")
        print(f"built {pid}: {len(files)} files")


def stale(pid: str) -> list[str]:
    pdir = PATTERNS / pid
    out = []
    for rel, body in built(pid).items():
        path = pdir / rel
        if not path.is_file() or path.read_text(encoding="utf-8") != body:
            out.append(f"{pid}/{rel}")
    return out


def specified() -> list[str]:
    return sorted(p.stem for p in SPECS.glob("*.yaml"))


def main(argv: list[str]) -> int:
    cmd, *pids = argv or ["check"]
    pids = pids or specified()
    if cmd == "build":
        build(pids)
        return 0
    if cmd == "check":
        bad = [s for pid in pids for s in stale(pid)]
        for s in bad:
            print(f"stale: {s}")
        return 1 if bad else 0
    print(__doc__)
    return 2


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
