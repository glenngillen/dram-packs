# Give it instructions

Source ID `give-it-instructions`; pattern `glenngillen/give-it-instructions`; Guides, rung 1. Recognize useful instructions loaded in repositories the person regularly uses. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The repositories the person works in have an instruction file the agent reads, with the conventions it needs.

**Why it matters.** An agent starts every session knowing nothing about the project. Without instructions it guesses how to build and test, and drifts from conventions the person then has to repeat in prompts or correct after the fact. An instruction file is the first and cheapest guide: written once, it applies to every session. It is the foundation the rest of Guides builds on (Write it down adds to it, Keep it lean keeps it useful).

**What a recognition shows.** That the agent actually started work in a regularly used repository with the person's meaningful instructions in context, not just that a file exists.

**Why the rules are drawn this way.**

- **Loaded, not merely present.** A file the agent never reads changes nothing; recognising file existence would credit a pattern that isn't working ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Non-trivial content.** A heading or untouched template gives the agent nothing to follow, so it is not a guide.
- **Auto-memory and unreviewed agent-written files are excluded.** Notes the agent writes for itself are not instructions the person gave ([human intent only](../../reference/principles.md#human-intent-only)). A generated file the person reviewed and kept is theirs.
- **Repositories the person regularly uses.** The pattern is about the places the person actually works; a repository visited once is not where a missing file costs them. The three-session boundary tries to capture "regularly works here" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points), not a derived number. Only the person's main sessions count, because subagents and Dram's own sessions are not the person working there.
- **Continuous needs every applicable repository, or a maintained user-level file.** Coverage everywhere the person works is what makes it hold without remembering ([stages](../../reference/principles.md#stages)). The four-week refresh exists because a file written once and forgotten goes stale as the project changes; the interval is a calibration point.
- **No applicable repository reports nothing.** Someone whose work never returns to the same repository isn't marked down ([applicable work](../../reference/principles.md#applicable-work)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **repository is applicable** when it has **at least three** of the person's sessions in the window. Two sessions do not make it applicable; three do.
- Only **main sessions** the person started count toward the three. Subagent sessions, sidechains and Dram's own analysis sessions do not ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no applicable repository is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen**: in an applicable repository, the agent **actually read** a **non-trivial** instruction file in a session:

- `CLAUDE.md`, `AGENTS.md`, or an agent rules file (for example a rules directory the agent loads alongside `AGENTS.md`);
- with real content: build or test commands, or conventions the agent should follow.

Completing evidence: the instruction content (quoted from what was loaded) and the session in which it was loaded. Filename existence alone is never evidence.

"Non-trivial" has **no deterministic rule yet** (see [parameters](../../reference/parameters.md#unresolved-classification)). The catalogue settles two ends: a `CLAUDE.md` with build commands and conventions is non-trivial; a file containing only `# Project` is not. No byte count or line count stands in for the rule.

## Exclusions

- Heading-only files (for example `# Project` alone).
- Empty files.
- Template-only files: generated or copied scaffolding whose sections were never filled in.
- **Claude Code auto-memory**: notes the agent writes for itself are not instructions the person gave.
- Conventions repeated in prompts when no instruction file exists: that is the problem this pattern coaches on, not a recognition (and is Write it down's territory once a file exists).
- A file created during a guided session that was never reviewed or never loaded in a session.

## Evidence

- **Cite** the attributable instruction content and its use: the loaded file's path, a quoted excerpt of its meaningful content, and the session that loaded it.
- **Attribution**: a repository file committed to the repository, or a user-level file in the person's configuration. A file the agent wrote unreviewed is not attributable to the person.
- **Historical**: the file must have existed and been loaded **when the session ran**. Current configuration alone cannot prove a past session read it, and a modification time alone does not prove a substantive refresh.
- **Evidence the pinned CLI (`80ec856`) does not supply**: which instruction files a session loaded; their content at the time; instruction-file history per repository; per-repository session counts over the window.

## Progression

Draft overrides of the [stages](../../reference/progression.md#pattern-specific-overrides):

| Stage | For this pattern |
| --- | --- |
| Seen | One applicable repository with loaded, non-trivial instructions. |
| Forming | Present in **two or more** applicable repositories. |
| Established | Present in [`most`](../../reference/parameters.md#most) applicable repositories: at least 60%, with at least four applicable repositories. With fewer than four, Established is not assessable, which is not a miss. |
| Continuous | Every applicable repository covered, **or** a user-level instruction file applying everywhere that was **updated in the last four weeks**, **and** the [mechanism](#mechanism) applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is instruction coverage that loads without the person: repository instruction files in every applicable repository, or a maintained user-level instruction file.

| Fact | For this pattern |
| --- | --- |
| In place | The repository files or user-level file existed, attributable to the person or their team, during the window. |
| Applied | Sessions in applicable repositories actually loaded them. |
| Held | Every applicable repository's sessions started with meaningful instructions; for a user-level file, it was substantively updated in the last four weeks. |
| Not holding | Sessions in an applicable repository ran without loading meaningful instructions while they were in place (for example, an agent that does not read that file). |
| Untested | A user-level file in place with no applicable session in the window. |

**Stale** is distinct from not holding: a user-level file loaded everywhere but not updated in the last four weeks still earns Seen, but not Continuous. Whether an update is "substantive" needs the refresh rule below; modification time alone does not prove it.

## Opportunities and coaching

- **Opportunity**: an applicable repository, frequently used, whose sessions loaded no meaningful instructions. It cites a person-authored moment from that repository, such as a prompt repeating a convention or starting work there ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) suggests generating a starting file (for example with `/init` where the agent supports it), then having the person review it and add the convention they most often correct.
- `automate` advice (a maintained user-level file) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/give-it-instructions.yaml`. The former binding to `repo_file_matches` (an instruction file is present) was dropped with the move to `propose`: a model-only pattern runs no code checks and names no mechanisms. Instead the judge reads the instruction files SETUP lists for the account and each project, as they are now, and counts the person's sessions per project from HISTORY.

- **Looks for**: a project with at least three of the person's sessions in HISTORY for which SETUP shows no instruction file with real content, where the agent did not know a project fact (it ran the wrong build or test command and it failed, or used the wrong package manager) or the person typed the same project facts again. Those prompts are cited; they are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a new CLAUDE.md or AGENTS.md for that project, in full, with the commands and conventions the history shows, or a user-level instruction file for facts repeated across projects. Each item is sent to the agent as a setup change; a generic template or a heading is never proposed.
- **Leaves out**: projects SETUP already covers with real instructions (missing rules there are [Write it down](../write-it-down/definition.md)'s), projects with fewer than three sessions, facts about the current change only, commands that failed for real reasons, and unattended or subagent work.
- **Signal**: `tool-error` with the wrong command, restricted to the project, when the agent kept running a command that failed; it counts the guesses and should fall once the file exists, so Dram can confirm the fix by a falling rate. `shell` fits a wrong command that did not fail. Otherwise `project` or `none`, and the item is closed by hand.
- **Narrower than the definition**: SETUP is the configuration when Dram runs, not when each session ran, and nothing shows which files a session loaded: a file the agent in use does not read looks like coverage, and one added since the cited sessions makes an item stale. The three-session boundary and "non-trivial" are the model's reading of HISTORY and SETUP, not code checks. Loaded instructions are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Instruction load evidence**: which instruction files (repository, nested and user-level) each session loaded, with their content at the time.
- **Instruction resolution and provenance**: which files the agent in use reads, and whether a file is the person's, a template, auto-memory or agent-written.
- **Repository/session aggregation**: per-repository counts of the person's main sessions in the window, excluding subagents and Dram's analysis sessions.
- **File history**: instruction-file content over time, for historical loading and the four-week refresh.
- **A deterministic non-trivial rule**, confirmed by a person (see [open questions](#open-questions)).
- **A runnable check** that reads per-session instruction loading. A presence check such as `repo_file_matches` (declared, not run in `detection.code` at `80ec856`, and no longer bound here) would not express loading even once it runs.

## Verify before relying on it

- On real history, items name a project with at least three of the person's sessions in HISTORY and no instruction file with real content in SETUP, and cite prompts from that project only.
- Cited prompts show the agent missing a project fact (a wrong command that failed, a fact the person repeated), not a command that failed for real reasons.
- The proposed file's content comes from the history (commands and conventions actually used), never a generic template; no item is proposed for a project SETUP already covers.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- What deterministic rule makes an instruction file non-trivial rather than heading-only or template-only?
  - evidence: The catalogue rejects `# Project` alone and accepts build commands and conventions, but gives no general rule; the requirements forbid an arbitrary byte count.
  - options: Confirm a content rule (for example, at least one command or convention line outside headings and unchanged template text); make it a model judgement with cited content.
  - location: core/patterns/give-it-instructions/definition.md / Recognition
- What counts as a substantive refresh of a user-level instruction file for Continuous?
  - evidence: The source requires an update in the last four weeks; modification time alone does not prove a substantive change.
  - options: Any content change beyond whitespace; a change a person authored or reviewed; a change adding or revising a rule.
  - location: core/patterns/give-it-instructions/definition.md / Mechanism
