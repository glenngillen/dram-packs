# Let the harness carry it

Source ID `harness-carries-it`; pattern `glenngillen/harness-carries-it`; Economics, rung 3. Establish that a lighter model's routine work passes checks and survives. Intended recognition: code checks plus git evidence. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The person's guides and gates are good enough that a cheaper model does routine work reliably: it passes the gates and the changes are kept.

**Why it matters.** The person's checks, not the model name, decide whether routine work is good enough. Where gates run on every change, lighter-model work that passes them and is still in place two weeks later is as kept as any other. In Economics, this is the harness doing the work a bigger model would; it builds on [Right-size it](../right-size-it/definition.md) and on the gates from Checking the work.

**What a recognition shows.** That routine work done on a lighter model passed the repository's checks and survived, not just that a lighter model was used.

**Why the rules are drawn this way.**

- **Routine work on a lighter model, in a repository whose checks ran on the change.** Without gates there is nothing to judge whether the lighter model carried the work, so that is a Checking the work matter first. "Lighter" uses Right-size it's reference tier; unknown tiers are unassessed ([missing is not low](../../reference/principles.md#missing-is-not-low)). No such work reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **The person's model choice or their own pinned subagent or command.** Lighter work the person didn't route there isn't their harness carrying it ([human intent only](../../reference/principles.md#human-intent-only)).
- **Gates passed and the change kept.** Passing checks and a kept change are the evidence that work held up. A gate that didn't run proves nothing, and an estimated saving is not a kept change ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Kept means still in the default branch fourteen days later.** The window tries to capture "the change held up rather than being quietly replaced"; it is the shared [`kept_window`](../../reference/parameters.md#kept_window) and a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Younger changes are unassessed, and each instance is credited when its survival is established ([follow-through](../../reference/principles.md#follow-through)).
- **Finished on premium, or reverted, is excluded.** Then the lighter model did not carry the work. Failed lighter trials are never an opportunity for another lighter trial.
- **Coverage counts all routine work in gated repositories, premium included.** Measuring only lighter work would make coverage trivially complete, so Established and Continuous use the full set. "Most" (60%, at least four changes) tries to capture "routine work usually runs lighter"; it is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points).
- **Continuous needs coverage and a holding mechanism.** The original spec's Continuous is coverage alone; the pack also requires the routing configuration with its gates, because a high rate without a mechanism is Established ([stages](../../reference/principles.md#stages)).
- **No savings or billing claims.** Outcomes are shown as facts with their cases ([outcomes keep it honest](../../reference/principles.md#outcomes-keep-it-honest)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- **Routine work** ([`routine_work`](../../reference/parameters.md#routine_work): renames, docstrings, formatting, version bumps, simple fixes) done on a **lighter model** in the person's main sessions or through an owned pinned-lighter subagent or command.
- In a repository with **checks that run on the change**: [Checks by default](../checks-by-default/definition.md), [Gate "done"](../gate-done/definition.md), [Gate each step](../gate-each-step/definition.md) or [CI](../back-it-up-in-ci/definition.md) linked to the change.
- What makes a model "lighter" uses the reference tier of [Right-size it](../right-size-it/definition.md); that reference is unresolved (see [open questions](#open-questions)). Unknown tiers are unassessed.
- A window with no lighter routine work is **no applicable work**.
- **Two different sets.** The lighter routine work above is the **recognition subset**: only it can earn Seen or Forming. The **coverage denominator** used by Established and Continuous is **all routine work** in gated repositories in the window, whatever model ran it, including deliberate escalations to premium; otherwise filtering to lighter work would make coverage trivially 100%. The same exclusions apply to both sets: immature changes (younger than `kept_window`) and changes with unavailable git history are unassessed and left out of both, and routine work whose checks did not run is not counted in either.

## Recognition

**Seen** needs all of:

1. **Routine work on a lighter model**, attributable to the person (their model choice or their own pinned subagent or command).
2. **Linked gates passed**: the repository's checks or gates actually ran on that change and passed. A gate that did not run proves nothing; a quiet gate is neutral ([outcomes](../../reference/outcomes.md#rules)).
3. **Kept**: the change is still in the default branch [`kept_window`](../../reference/parameters.md#kept_window) (fourteen days) later.

Completing evidence: the session, the relevant gate runs and the kept change.

**Survival is a fourteen-day fact.** A change younger than fourteen days, or one whose git history is unavailable, is **unassessed**: neither recognized nor failed. A one-day revert measure is not fourteen-day survival. The pattern's Seen therefore completes when the kept window has passed, which can be after the window in which the work happened; the work and the survival are recorded with their own dates ([completion windows](../../reference/evidence.md#completion-windows)).

## Exclusions

- **No checks**: routine work on a lighter model in a repository whose checks did not run on the change.
- **Reverted or replaced** within fourteen days.
- **Finished on premium**: the lighter model failed and the person (or a fallback) finished the work on a premium model. That is not the lighter model carrying the work.
- **Savings estimates** in place of evidence: an estimated saving is not a kept change and cannot substitute for fourteen-day survival.
- **Guided trials** without later passing and kept evidence.

## Evidence

- **Cite** the session (with the person prompt starting the routine work), the gate runs linked to the change and their results, and the commit or merge that was still in the default branch fourteen days later.
- **Stable attribution across model switches**: which model made the change that was kept. A change partly made on a lighter model and finished on a premium one is finished on premium.
- **Evidence the pinned CLI does not supply**: routine-work classification, model tier per change, gate-to-change linkage, git survival over fourteen days and attribution of kept changes to sessions. The pinned registry's `reverted_within` measure is declared but not implemented and is not fourteen-day survival.

## Progression

Uses the [stages](../../reference/progression.md#stages) with the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule; every instance is credited to the week its fourteen-day survival was established.

| Stage | For this pattern |
| --- | --- |
| Seen | One lighter routine change that passed its linked gates and was kept fourteen days. |
| Forming | Such kept changes established in at least two distinct weeks of the last four. |
| Established | [Most](../../reference/parameters.md#most) of all routine changes in the coverage denominator (at least 60%, with at least four applicable changes, premium escalations included) ran lighter, passed and were kept. |
| Continuous | Most of all routine changes in the coverage denominator ran lighter, passed and were kept, **and** the [mechanism](#mechanism) is in place, applied and holding. Coverage alone is not enough. |

Immature changes are unassessed and count neither for nor against a stage.

## Mechanism

A mechanism of the person's own that sends routine work to a lighter model (a lighter default, or an owned command or subagent pinned lighter; see [Right-size it](../right-size-it/definition.md#mechanism)) **together with** the gates that judge it.

| Fact | For this pattern |
| --- | --- |
| In place | The routing configuration and the repository's gates existed during the window, attributable to the person or their team. |
| Applied | Routine work ran through the routing and the gates ran on it. |
| Held | Most such work passed its gates and was kept fourteen days. |
| Not holding | Lighter routine work routinely failed its checks and was finished on premium, or was reverted or replaced within fourteen days. |
| Untested | Configured but no routine work in the window. |

## Opportunities and coaching

- **Opportunity**: routine work ran on a premium model in a repository where effective gates ran on that work and could have judged a lighter model's result. It cites the person prompt that started the work ([opportunities](../../reference/evidence.md#opportunities)). Without effective gates there is no opportunity here; that is a Checking-the-work matter first.
- **Failed lighter trials are not an opportunity.** Work that the lighter model attempted, failed and that was finished on premium (neg-2, and repeatedly under a lighter default in neg-9) is evidence that the lighter model is not carrying that work, or that the mechanism is not holding. It never supports recommending another lighter trial; only premium work never tried on the lighter model, in a gated repository, can be an opportunity.
- Copy makes no savings or billing claim ([outcomes](../../reference/outcomes.md#rules)).
- **Coaching**: the [guide](guide.md) proposes a real routine task on a lighter model and lets the actual checks assess it.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/harness-carries-it.yaml`.

- **Looks for**: prompts asking for routine work that ran on a premium model and changed files, whose answer ran the repository's checks without a tool-error, or ran in a project whose SETUP has a check hook, recurring across sessions while SETUP has no lighter pinned command for that work. This is the [opportunity](#opportunities-and-coaching) this definition already names: premium routine work where effective gates could judge a lighter model's result.
- **Proposes** ([kinds.yaml](kinds.yaml)): a slash command or skill pinned to a lighter model whose instructions run the repository's existing checks and report a failure, or an instruction rule that sends named kinds of routine work to it. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: projects with no visible checks (a Checking-the-work matter first), lighter attempts that failed or were finished on the premium model (never a reason for another lighter trial), work that is not plainly routine, and subagent or unattended work.
- **Signal**: `model` with the premium model's id, which counts the cited prompts and falls when they move to the pinned lighter command; `reprices` figures the saving from `from_model` and `to_model`. A subagent would not move the signal, so the kinds name commands and skills.
- **Narrower than the definition**: the model sees check commands the agent ran and whether they errored, and check hooks in SETUP, but not hook runs, CI results or git history, so it cannot link gates to a change or know whether the change was kept for fourteen days. Gated, kept lighter work is never credited: Seen, Forming, Established and Continuous are not reported. This overlaps [Right-size it](../right-size-it/definition.md); what separates it is that items here need visible checks and propose a command that runs them.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Routine-work and tier facts** per change.
- **Gate-to-change linkage**: which gate runs covered which change, with results.
- **Git survival** over [`kept_window`](../../reference/parameters.md#kept_window), with immature changes reported unassessed.
- **Stable attribution across model switches**, including work finished on premium after a lighter failure.
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite premium routine prompts whose answers ran the repository's checks or ran under a check hook, never routine work in a project with no visible checks.
- No item cites lighter work that failed its checks or was finished on the premium model.
- Each item's command runs only check commands HISTORY or SETUP shows the repository already uses, and makes no savings claim beyond the repriced prompts.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- What is the reference tier for "lighter"?
  - evidence: The spec leaves the reference tier and routine work beyond the example list unresolved unless documented CLI contracts settle them; none does at `80ec856`.
  - options: Lighter than the person's usual model (as in Right-size it); lighter than the most capable model available to the person; leave unassessed until the CLI supplies tiers.
  - location: core/patterns/harness-carries-it/definition.md / Applicable work
