# Hands off

Source ID `hands-off`; pattern `glenngillen/hands-off`; Delegation, rung 4. Run a trusted owned workflow unattended and use its output. Intended recognition: code facts combined with model judgement. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** The person runs work they trust without watching it, and uses what it produces.

**Why it matters.** A command the person has run by hand several times, with the same kind of result, is a candidate to run without watching. Handing it off only helps if they use the output, and it should run unattended only with narrowly scoped permissions, never with permission checks switched off.

**What a recognition shows.** That an owned workflow the person already knew well ran unattended, launched by the person or their own schedule, and its output was actually used.

**Why the rules are drawn this way.**

- **Only owned commands already run interactively three times apply.** The pattern is about handing off work the person trusts, and trust comes from having watched it run. The three-run boundary tries to capture "familiar enough to hand off" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Without such a command, nothing is reported ([applicable work](../../reference/principles.md#applicable-work)).
- **Owned commands or skills only.** Ad-hoc headless prompts, built-in and plugin commands are not work the person built and trusts, so they are not applicable ([human intent only](../../reference/principles.md#human-intent-only)).
- **Unattended means headless or not watched.** The `unattended_gap` boundary (15 minutes of agent work without a person prompt) tries to capture "the person wasn't watching it" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points).
- **Launched by the person or their own trigger.** Software running an agent on its own behalf is not the person's work, even when it runs their command ([human intent only](../../reference/principles.md#human-intent-only)).
- **The output must be used.** An unattended run whose output is discarded or redone by hand delivered nothing, so use is the completing evidence, judged from later evidence and credited to the window in which it happened ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous needs a configured schedule or trigger.** That is what makes the run happen without the person; it holds only while its output keeps being used ([prevention: when success removes the signal](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **Not suggested until Scope permissions is Seen for unattended runs.** An unattended run can break more with nobody watching, so the safeguard comes first, and only for that kind of run ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)). The opportunity uses a separate count (three or more sessions, a [calibration point](../../reference/principles.md#thresholds-are-calibration-points)) to capture "this has become a regular, watched routine".

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- An **owned command or skill** (one the person or their team defined: a custom slash command, skill or saved workflow) that the person has **already run interactively at least three times** (three interactive runs, in any number of sessions) before the run being assessed. That history is what makes the workflow familiar enough to hand off.
- Built-in commands, third-party or plugin commands and ad-hoc prompts are not owned workflows and are not applicable.
- Only the person's **main sessions** count toward the interactive history; subagents, sidechains and Dram's own analysis sessions do not ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no owned command run interactively at least three times is **no applicable work**: nothing is reported, not a miss.

Keep two counts distinct:

| Count | Used for |
| --- | --- |
| At least **three interactive runs** of the owned command | Applicability: the command is familiar enough for an unattended run to be assessed. |
| The command repeated interactively across **three or more sessions** | The coaching trigger (see [opportunities](#opportunities-and-coaching)). Three runs in one session meet applicability but not this trigger. |

## Recognition

**Seen** needs all of:

1. **An applicable owned command or skill** (above), with its ownership attributable to the person or their team's configuration.
2. **An unattended run** of it, as defined by [`unattended_gap`](../../reference/parameters.md#unattended_gap): a headless run, or an interactive run with at least 15 minutes (inclusive) of continued agent work without a person prompt ([completion windows](../../reference/evidence.md#completion-windows)).
3. **A person-authored launch**: the person started the run, or a schedule or trigger the person or their team configured started it. A launch by software acting on its own behalf (a third-party service or bot running an agent for its own purposes) is not automatically the person's work.
4. **The output actually used**: the produced notes published, labels applied, a branch merged, a report acted on. Use is judged from later evidence, not from the run finishing.

Completing evidence: the run's **first prompt** (the command invocation that started it) and the **output's actual use**. The run alone, without use, is not completion. Use that happens after the window closes is credited to the window in which it happened, not silently back to the run ([completion windows](../../reference/evidence.md#completion-windows)).

## Exclusions

- **Ad-hoc headless prompts** (for example `claude -p "summarise this file"`): not an owned workflow, so not applicable.
- **Interactive runs** of the owned command with no qualifying unattended work: the person watched it, which is the applicability history, not this pattern.
- **Discarded output**: an unattended run whose result was never used, or was redone by hand.
- **Launches by software acting on its own behalf**, even if it runs the person's command.
- An owned command run unattended **before** it reached three interactive runs: not yet applicable, so neither Seen nor a miss.
- **Guided setup** without a qualifying unattended run whose output was used.

## Evidence

- **Cite** the run's first prompt (exact quote of the invocation, from a person prompt or an attributable configured trigger) and the evidence that its output was used (the later person prompt, commit, merge or publish step).
- **Applicability history**: the three earlier interactive runs, with their session IDs and timestamps.
- **Ownership**: the command's definition, attributable to the person or their team, existing when the runs happened. Current configuration alone cannot prove what existed then ([cross-session evidence](../../reference/evidence.md#cross-session-evidence)).
- **Run scope**: whether the run was headless or met `unattended_gap`, and the permission scope it ran under. Run scope is kept so the Scope permissions prerequisite can be checked for unattended work specifically.
- Missing, truncated or excluded run records, or an unknown later use, are [insufficient](../../reference/evidence.md#insufficient-evidence): unassessed, never a miss.
- **Evidence the pinned CLI does not supply**: owned-command provenance; per-command interactive run counts as a detection input; continued-work timing without person prompts; launch provenance (person, configured trigger or software acting for itself); output-use linkage across sessions and repositories.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One unattended run of an applicable owned command whose output was used. |
| Forming | Such runs in at least two distinct weeks of the last four, each credited to the week its output was used. |
| Established | At least 60% of applicable owned-command runs in the window ran unattended with output used, with at least four applicable runs ([`most`](../../reference/parameters.md#most)). |
| Continuous | A configured schedule or trigger, in place, applied and holding (see [mechanism](#mechanism)). |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is a **schedule or trigger the person or their team configured** that runs the owned workflow unattended.

| Fact | For this pattern |
| --- | --- |
| In place | The attributable schedule or trigger existed during the window, pointing at an owned command or skill. |
| Applied | It actually ran the workflow in the window. |
| Held | Its output was used each time it produced something (labels applied, notes published, findings acted on). |
| Not holding | It ran while in place but its output went unused, was redone by hand, or its failures were left unacted on. |
| Untested | Configured but did not run in the window. |

A high share of unattended runs alone is not Continuous: the configured trigger must be in place, applied and holding ([mechanisms](../../reference/evidence.md#mechanisms-in-place-applied-held)).

## Opportunities and coaching

- **Prerequisite.** This suggestion is offered **only after Scope permissions is at least Seen specifically for unattended work** ([safety prerequisites](../../reference/progression.md#safety-prerequisites)). Seen for Scope permissions on interactive sessions only does not satisfy it. The pinned `requires` field takes bare pattern IDs and cannot say "Seen, for unattended runs", so it is not used to encode a weaker version; the requirement stays here in prose. A missing prerequisite **suppresses the suggestion only**: evidence collection for this and other patterns continues.
- **Opportunity**: an owned command repeated interactively across **three or more sessions**, with the person watching each run and the prerequisite met. It cites the person-authored prompt invoking the command in the latest of those sessions ([opportunities](../../reference/evidence.md#opportunities)). Three runs inside one session do not trigger it.
- **Coaching**: the [guide](guide.md) has the person choose a sufficiently familiar owned command, inspect its scoped permissions, then request an unattended run and use its output. It never suggests permission bypass.
- `automate` advice (a configured schedule or trigger) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/hands-off.yaml`.

- **Looks for**: a command or skill defined in SETUP (not built in or from a plugin) run by hand in three or more sessions, with the same kind of result each time and the next prompt only taking that result on, the [opportunity](#opportunities-and-coaching) this definition already names. It cites the prompts that ran the command.
- **Proposes** ([kinds.yaml](kinds.yaml)): a script that runs the command headless with an allowlist of only the tools it uses, with a limit that stops the run, a closing report (done, not done, needs the person) and the cron line or CI schedule for the person to install, or permission rules scoped to the command, first when SETUP has none. A prompt rule forbids proposing that permission checks be skipped. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: built-in and plugin commands and ad-hoc prompts; commands whose runs the person corrected or redid, or that need decisions part way through; commands an unattended job already runs; recurring maintenance chores, which [Schedule the clean-up](../schedule-the-clean-up/definition.md) covers; and subagent work.
- **Signal**: `skill` with the command's name, which counts the runs started by hand today; once the command runs unattended those fall, so Dram can confirm the fix by a falling rate. `none` otherwise.
- **Narrower than the definition**: ownership is judged from SETUP as it is now, not as it was when the runs happened. The prerequisite that Scope permissions is Seen for unattended work is not checked: the model sees only today's permission rules, so each item carries its own scoped permissions instead. Unattended timing against `unattended_gap`, launch provenance and use of the output are not visible. Used unattended runs are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Owned-workflow provenance**: whether a command or skill is the person's or their team's, as configured when it ran.
- **Interactive run history** per owned command, with session boundaries, to apply the three-run applicability and three-session coaching counts separately.
- **Unattended classification usable by a pattern**: Dram already flags headless sessions and unattended runs (see below); continued-agent-work timing against `unattended_gap` is not computed.
- **Launch provenance**: person, configured trigger, or software acting on its own behalf.
- **Output-use linkage**: connecting a run's output to its later use (publish, label, merge, acted-on report) across sessions.
- **Run-scoped prerequisite enforcement**: checking Scope permissions Seen for unattended work before suggesting.
- **A recognition judge** for output use: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person. Nothing reaches the `continuous` stage.

## Verify before relying on it

- On real history, items cite hand runs of a command defined in SETUP in three or more sessions, not built-in or plugin commands, ad-hoc prompts, or runs the person corrected.
- Every proposed unattended run carries permissions scoped to the command and none skips permission checks; because the Scope permissions prerequisite is not checked, review that those permissions are narrow enough.
- With the `skill` signal, the rate counts only runs you start by hand: Dram files a headless session under its unattended jobs before it builds attended sessions (`internal/blocks/history/digest.go`, checked at `80ec856`), so it falls once the command runs unattended. Confirm that on real history.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
