# Checks by default

Source ID `checks-by-default`; pattern `glenngillen/checks-by-default`; Checking the work, rung 3. Recognize checks that run because the person's harness asks for them. Intended recognition: configuration checks combined with model judgement. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** The agent runs the project's fast checks (tests, types, lint) after it changes code without being asked each time, because the person's instructions tell it to.

**Why it matters.** Asking for checks every time depends on remembering. An instruction rule or hook that says "after changing code, run these" makes the agent check its own work by default, which moves checking from the person ([Prove it](../prove-it/definition.md)) into the harness.

**What a recognition shows.** That a check ran after an edit because a rule or hook the person or their team owns asked for it, not because the person asked this time and not because the model happened to.

**Why the rules are drawn this way.**

- **The check must be caused by the person's rule or hook.** The agent running tests unprompted is the model's habit, not the person's harness; when a guide the person wrote tells it to, it is ([human intent only](../../reference/principles.md#human-intent-only)). Rules from third-party templates or auto-memory the person never adopted are excluded for the same reason.
- **The rule must have been in place and loaded when the session ran.** A rule added afterwards cannot have caused that session's check, and today's configuration cannot prove what a past session loaded ([evidence for everything](../../reference/principles.md#evidence-for-everything)).
- **No fresh person prompt between the edit and the check.** If the person asked, that is [Prove it](../prove-it/definition.md); the point here is not being asked each time.
- **A relevant check after an edit.** A check before the edit, or an unrelated command, does not show the rule working after a change.
- **Configuration alone is never enough.** A rule or hook with no check run, or a rule the agent ignored, is not Seen: presence is not completing evidence ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)). A rule in place that wasn't followed is a not-holding finding ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **Execution, not passing, completes Seen.** The rule worked as a trigger even if the check failed. Holding is stricter: a directed check left failed and unresolved is not holding, and a missing result leaves holding unassessed ([missing is not low](../../reference/principles.md#missing-is-not-low)).
- **Coverage is over repositories with checks.** A scratch folder with nothing to run is not counted against the person ([applicable work](../../reference/principles.md#applicable-work)).
- **Continuous needs every applicable repository covered and the rule followed.** Coverage alone is not enough; it must hold where it applied ([stages](../../reference/principles.md#stages)).
- **A guided setup reaches Seen only once a later session follows the rule** ([guided sessions reach Seen only](../../reference/principles.md#guided-sessions-reach-seen-only)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **session is applicable** when it is one of the person's **main sessions** that **changed code**, in a **repository with relevant checks** (tests, type checks, lint or build that apply to the changed code).
- **Coverage is over applicable repositories**, not every directory on the machine: a scratch folder with no checks is not counted against.
- A window with no code-changing session in a repository with checks is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs, in this order:

1. An **instruction rule or hook** directing checks after changes (for example a `CLAUDE.md` line "after editing Go files, run `make test`", or a PostToolUse hook running `tsc --noEmit` after edits), **attributable** to the person or their team, and **in place and loaded when the session ran**.
2. A **code edit** in the session.
3. A **relevant check executing after that edit** (`make test`, `tsc`, `ruff check .`, ...) **without a fresh person prompt** asking for it between the edit and the check.

Completing evidence: the attributable rule or hook and the resulting check execution. The check ran because the harness asked, not because the person asked this time (that is [Prove it](../prove-it/definition.md)) and not because the model happened to.

**Execution is not passing.** A check that ran and failed is recorded honestly; the rule worked as a trigger, so it still counts for Seen. Mere execution cannot establish that an unresolved violation held: a directed check left failed and unresolved when the session ended is a [not-holding](#mechanism) case, and a missing check result leaves holding unassessed.

## Exclusions

- **Spontaneous model habits**: the agent ran tests with no instruction or hook asking it to.
- **Rules never followed**: a rule in place whose sessions changed code without the check running (that is the not-holding case, not Seen).
- **Configuration with no execution**: a hook or rule configured, but no check ran in any session.
- A check run because the **person asked in a fresh prompt**: that is Prove it, even when a rule also exists.
- A rule **added after the session**: current configuration cannot prove it caused that session's check. The rule must have existed and applied **when the session ran** (historical instruction resolution).
- A check that ran **before** the edit, or an irrelevant command (for example `git status`).
- Rules from third-party templates or auto-memory the person never adopted (not attributable).

## Evidence

- **Cite** the rule or hook (file path and quoted line, or hook definition) attributable to the person or team, its presence when the session ran, the edit, and the check's tool call with its output. Keep the edit and check order and confirm no person prompt intervened.
- **Historical**: instruction and hook configuration must be resolved as of the session, not from today's files ([cross-session evidence](../../reference/evidence.md#cross-session-evidence)).
- **Missing or truncated** session records or configuration history are insufficient, never a miss.
- **Evidence the pinned CLI does not supply**: historical instruction and hook resolution per session; hook run records (declared hook checks do not execute in the fixed-pattern engine); check-kind classification; prompt/edit/check ordering; which repositories have relevant checks; model judgement linking a check to the rule that directed it.

## Progression

Overrides of the [stages](../../reference/progression.md#stages):

| Stage | For this pattern |
| --- | --- |
| Seen | One code-changing session where an owned rule or hook caused a check after an edit. |
| Forming | Such sessions in at least two distinct weeks of the last four. |
| Established | At least 60% of applicable code-changing sessions, with at least four applicable sessions ([`most`](../../reference/parameters.md#most)). |
| Continuous | The rule or hook in **every applicable repository** and followed in the window, **and** the shared [mechanism](#mechanism) requirement. Coverage alone is not enough. |

A guided session establishes Seen only, and only once a later session follows the rule ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is the after-change check rule or hook itself.

| Fact | For this pattern |
| --- | --- |
| In place | The rule (in a loaded instruction file) or hook existed, attributable to the person or team, when the session ran. |
| Applied | A code-changing session loaded the rule or the hook fired after an edit. |
| Held | The directed check ran after edits, without prompting, in every applicable repository's code-changing sessions, and no directed check was left failed and unresolved when the session ended. Execution alone does not establish holding. |
| Not holding | While in place and applied, a code-changing session ended with no directed check after the last edit, **or** a directed check ran, failed and remained unresolved when the session ended. |
| Untested | In place, but no code-changing session in that repository in the window. |
| Unassessed | The check ran but its result is missing or truncated: insufficient evidence for held or not holding. Seen still rests on the execution. |

## Opportunities and coaching

- **Opportunity**: code-changing sessions ending without any check after the last edit, in a repository with checks. It cites a person-authored moment, such as the prompt that started the work or accepted the result ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) asks the person to add their real test or type-check commands to their instructions with an after-change requirement.
- `automate` advice (coverage everywhere, or a user-level rule) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/checks-by-default.yaml`.

- **Looks for**: code-changing answers in a project whose history shows check commands, with no check after the edit, followed by the person asking for those checks by hand; or a rule in SETUP asking for checks that the history shows not being followed, where a hook is proposed instead of more wording. The unchecked sessions are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): an instruction rule naming the project's checks (the commands the person asked for in the history) to run after changing code, or a PostToolUse hook on Edit or Write that runs them and returns failures. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: projects with no check commands in the history, answers where the agent checked unprompted, requests before any edit, documentation-only changes, and unattended or subagent work.
- **Signal**: usually `none`, so an item is closed by hand; `project` narrows it to one project. `tool-error` on the check command is offered only for a hook item whose cited prompts are person-requested runs that failed. No signal counts "checks only when asked": after an instruction rule the agent runs the same commands itself, so neither `shell` nor `redo` would fall.
- **Narrower than the definition**: SETUP is today's configuration with no history or attribution, so the model cannot tell whether a rule was in place and loaded when a session ran, or whose it is. Hook runs are not in HISTORY, so a PostToolUse hook that does run checks leaves no trace there; the model must read SETUP's hooks before proposing one. Which projects have checks is inferred from commands in the history. The pattern overlaps with [Prove it](../prove-it/definition.md): here the cue is the same commands asked for by hand, there a request for proof after "done". Rule-caused checks are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Historical instruction resolution**: which instruction files and rules each session loaded, with their content at the time.
- **Hook configuration history and run records**: whether a hook was in place and fired after an edit.
- **Prompt/edit/check ordering**: a check after an edit with no intervening person prompt.
- **Check-kind classification** and **repository coverage**: which repositories have relevant checks.
- **Causation judgement**: linking the check to the rule or hook that directed it.
- **A recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.

## Verify before relying on it

- On real history, items cite the person's prompts asking for checks by hand after a code change; never projects with no check commands, or requests made before any edit.
- Each item names the exact commands the person asked for, in the project they were asked for in.
- No instruction item is proposed where SETUP already has an after-change rule; where that rule is not followed, the item is a hook, and none is proposed where SETUP already has a PostToolUse hook running the check.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

