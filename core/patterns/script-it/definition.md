# Script it

Source ID `script-it`; pattern `glenngillen/script-it`; Guides, rung 5. Use deterministic tooling for mechanical edits instead of repeating manual agent edits. Intended recognition: judgement combined with execution and configuration evidence. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** For mechanical changes, the person has the agent use or build a deterministic tool (a codemod, a scaffolding script, a language server, a formatter) instead of editing by hand, so the result is exact and repeatable.

**Why it matters.** An agent editing forty files one by one is slow and can drift between files. A script makes the same change everywhere, is easy to review once, and can be run again.

**What a recognition shows.** That the person asked for, or configured, a deterministic tool, and running it is what made a mechanical change.

**Why the rules are drawn this way.**

- **Mechanical changes across many files.** That is where hand edits drift and a tool's exactness pays. Whether a change is mechanical is a model judgement citing the change. "Many" has no recognition threshold; ten files is only a coaching trigger, trying to capture "enough identical hand edits to be worth pointing out", and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). A window with no such change reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **The person requested or configured the tool.** A throwaway script the agent wrote on its own, or a tool it discovered, is the agent's initiative ([human intent only](../../reference/principles.md#human-intent-only)).
- **The tool's run made the change.** A script written but never run, run on nothing, or merely present does not make the result exact or repeatable ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)). The same is true for later stages, which count only instances whose run made the change ([follow-through](../../reference/principles.md#follow-through)).
- **Files edited one by one are excluded, even when identical.** That is the hand editing the pattern replaces.
- **Continuous needs a saved script or wrapper that is reused.** Saved in the repository, the next change of that kind goes through it without remembering ([stages](../../reference/principles.md#stages)); the same change made by hand while it was in place is not holding ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **mechanical change across many files**: renames, API migrations, boilerplate, import rewrites. Whether a change is mechanical is a model judgement citing the change.
- "Many" has **no recognition threshold**. Ten files is the source's **coaching trigger** ([`many_files_coach`](../../reference/parameters.md#many_files_coach)): coaching only, not recognition. It never earns or denies recognition and is not a universal definition of "many".
- A window with no mechanical multi-file change is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen**: for an applicable change, either

1. the person **requested** a script, codemod or tool ("write a codemod for the API rename and run it on src/"; "use the scaffold script to add the new endpoint") and its **execution actually made the change**; or
2. the person **configured** a language or MCP tool (for example a code-intelligence rename tool) and the agent **subsequently used it** to make the change.

Completing evidence: the person's request or configuration, and the tool execution that made the change, linked to the resulting edits.

## Exclusions

- **Unprompted throwaway scripts**: the agent deciding by itself to write a one-off script is spontaneous agent behaviour.
- Scripts **written but never run**, or run on nothing.
- Many files **edited individually** by the agent, even with identical edits.
- A tool the agent **discovered** on its own: agent discovery does not establish person configuration.
- Guided discussion of a script without the person's requested execution.
- A script's existence alone: it does not establish deterministic behaviour, correct changes or reuse.

## Evidence

- **Cite** the person's request (exact quote) or the attributable configuration, and the tool execution with the edits it produced.
- **Attribution**: a person prompt requesting the tool, or tool configuration in the person's user or repository settings.
- **Historical**: tool configuration must have existed when the session ran.
- **Evidence the pinned CLI does not supply**: linkage from a tool execution to the file edits it produced; tool provenance (person-configured or agent-discovered); a mechanical-change judgement; repeat-execution history of a saved script.

## Progression

Default [stages](../../reference/progression.md#stages), with [stage-dependent completion](../../reference/progression.md#stage-dependent-completion): Seen counts the person's request with the run that made the change; Forming and Established count only instances whose run made the change, credited to the week it finished. A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is a **repository-saved script or command wrapper** for a recurring kind of mechanical change.

| Fact | For this pattern |
| --- | --- |
| In place | The script or wrapper existed in the repository during the window, attributable to the person or their team. |
| Applied | It was reused on a mechanical change in the window. |
| Held | Applicable mechanical changes of that kind went through it rather than file-by-file edits. |
| Not holding | The same kind of change was made by hand file by file while it was in place. |
| Untested | In place, with no applicable change in the window. |

## Opportunities and coaching

- **Opportunity**: a mechanical change made by editing files individually, citing the person's prompt that started it ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching trigger**: the same mechanical edit made by hand across [`many_files_coach`](../../reference/parameters.md#many_files_coach) (ten or more) files. Below ten files, coaching is not triggered, but that is not a recognition and not a statement that the change was not mechanical.
- The [guide](guide.md) asks for a script on the person's next real rename or migration and encourages them to review it before it runs.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/script-it.yaml`.

- **Looks for**: a request for a mechanical change across many files (a rename, an API migration, an import rewrite, the same boilerplate) answered by a long run of Edit calls one file at a time, with no script, codemod or rename tool run; and the same kind of change or the same scaffolding steps coming back. The requesting prompts are cited; they are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): an instruction rule to write, show and run a codemod; a script saved in the repository for a recurring change (the definition's [mechanism](#mechanism)); or the configuration of a language server or code-intelligence tool for renames. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: changes whose edits need different judgement per file, changes to a few files, answers that already ran a script or tool, and unattended or subagent work.
- **Signal**: usually `none`, so an item is closed by hand; `redo` or `shell` with the repeated scaffolding command when the same steps run each time. Neither counts file-by-file edits, so for the main case Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: HISTORY shows tool names and command heads, not file paths or diffs, so "mechanical" is judged from the request text and the run of Edit calls; the model cannot link a script run to the edits it made, or tell a configured tool from one the agent found. No file-count threshold is applied ([`many_files_coach`](../../reference/parameters.md#many_files_coach) is not used). Scripted changes are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Execution-to-edit linkage**: which file changes a script or tool run produced.
- **Tool provenance**: person-configured language/MCP tools versus agent discovery, at the time of the session.
- **Mechanical-change judgement**, citing the change.
- **Request attribution**: linking the person's prompt to the script that ran.
- **Repeat-execution history** for saved scripts across sessions.
- **A runnable judge and checks**: only `tool_call_matches` and `tool_call_sequence` run, and neither expresses request, provenance or edit linkage.

## Verify before relying on it

- On real history, items cite requests whose edits were the same change made file after file, not refactors whose edits differ.
- No item is proposed where the answer already ran a script, codemod, formatter or rename tool.
- A saved-script item gives the script in full, for a kind of change seen more than once.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
