# Right-size it

Source ID `right-size-it`; pattern `glenngillen/right-size-it`; Economics, rung 1. Intentionally choose a lighter model for routine work. Intended recognition: model judgement combined with model provenance. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

**Identity.** This pattern is **model selection**. It is not the built-in IaC pattern `infracost/right-size-it` (infrastructure resource sizing). The two load side by side because the pinned loader scopes pattern IDs by organisation ([compatibility](../../reference/compatibility.md#identity)). Findings, history and progress of `infracost/right-size-it` are **never** reused for `glenngillen/right-size-it`, and vice versa.

## Intent

**What it's for.** The person picks a lighter model for work that doesn't need the premium one, and keeps the premium one for hard problems.

**Why it matters.** Routine edits rarely need the most capable model. Choosing a lighter one for them, on purpose and before the work starts, keeps the premium model for the work that needs it. It is the first rung of Economics: getting the same results for less.

**What a recognition shows.** That the person deliberately chose a tier below their usual one for routine work, and real work was then done on it.

**Why the rules are drawn this way.**

- **Routine work, judged on evidence.** Renames, docstrings, formatting, version bumps and simple fixes are the original spec's examples; work outside the list isn't assumed non-routine, because classifying it is a judgement that must be justified ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)). No routine work reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **"Lighter" is relative to the person's usual model, and is a fact.** The pattern is about a choice, so someone who always uses a lighter model made none. When the usual model or a model's tier is unknown, the work is unassessed rather than guessed ([missing is not low](../../reference/principles.md#missing-is-not-low)).
- **The person's choice, before the work.** Automatic fallback after a limit and ordinary lighter subagents picked by the harness aren't the person choosing ([human intent only](../../reference/principles.md#human-intent-only)).
- **Edits must follow on the lighter tier.** A switch with no work after it saved nothing and showed nothing; the first edit is the completing evidence. Whether that work was kept and passed its checks belongs to [Let the harness carry it](../harness-carries-it/definition.md).
- **Continuous is model choice in the harness.** A lighter default with deliberate escalation, premium planning with lighter execution, or an owned command or subagent pinned to a lighter model does it without the person remembering ([stages](../../reference/principles.md#stages)). An owned pinned subagent is the person's harness, unlike a built-in one.
- **Forming and Established count choices over weeks and routine tasks.** Two distinct weeks, 60% and at least four applicable tasks try to capture a regular habit rather than a one-off switch; they are [calibration points](../../reference/principles.md#thresholds-are-calibration-points).
- **Separate from IaC resource sizing.** The two share a name but measure different things; per the recorded identity decision this pattern is `glenngillen/right-size-it` and never reuses `infracost/right-size-it` findings. Cost copy uses only measured cost and makes no savings claim ([evidence for everything](../../reference/principles.md#evidence-for-everything)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A session (or stretch of one) doing **routine work** as defined by [`routine_work`](../../reference/parameters.md#routine_work): renames, docstrings, formatting, version bumps and simple fixes. Work outside that list is not automatically non-routine; classifying it is a judgement the recognizer must justify with evidence.
- Only the person's **main sessions** count ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- The person's **usual model** is the reference for "lighter". How the usual model is determined is unresolved (see [open questions](#open-questions)); when it is unknown, or the tier of a model is unknown, the work is **unassessed**. No averaging rule is invented to fill the gap.
- A window with no routine work is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs all of, in this order:

1. **A person-selected lower tier**: before the routine work begins, the person chose a model below their usual tier, with a model command (for example `/model sonnet` when they usually use Opus), a launch flag or a setting they changed.
2. **Real work on that tier**: the agent then made edits for the routine work on the lighter model.

Completing evidence: the person's model command, launch flag or setting, and the **first edit** made on the lower tier. A model switch with **no edits** afterwards does not complete Seen.

## Exclusions

- **Normal use of the usual model**, even when that model is a lighter one: a person who always uses Sonnet and uses Sonnet made no choice.
- **Automatic fallback** after a usage limit or error (for example the harness falling back from one model to another): not the person's act.
- **Ordinary lighter-model subagents** chosen by the harness or a built-in agent. A lighter **owned** subagent or command pinned to a lighter model is a [mechanism](#mechanism), not ordinary Seen evidence.
- **A switch without edits**: choosing a model and doing no work on it.
- **Guided discussion** about models without the choice and the work.
- Anything learned from IaC resource sizing (`infracost/right-size-it`).

## Evidence

- **Cite** the person's model command, launch flag or setting change (exact quote, from a person prompt or attributable configuration) and the first edit on the lower tier.
- **Model provenance per turn**: which model served each turn and why (person choice, configuration, fallback, subagent).
- **Usual model**: the person's normal tier in the period, from facts the CLI supplies; never a guess.
- **Pricing tier** of each model, so "lighter" is a fact rather than a name match. Unknown tiers are unassessed.
- **Evidence the pinned CLI does not supply**: routine-work classification (model judgement), attribution of a model change to the person versus fallback, usual-model facts, pricing tiers as recognition inputs and linkage of edits to the model that made them. The recommendation system's `model` and `model-switch` signals are related inputs, not this whole recognition contract.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One deliberate lighter-tier choice followed by edits on it. |
| Forming | Such choices in at least two distinct weeks of the last four, each credited to the week its routine work finished on the lighter tier. |
| Established | At least 60% of applicable routine tasks done on a deliberately chosen lighter tier, with at least four applicable tasks ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)). Whether lighter work was kept and passed its checks is [Let the harness carry it](../harness-carries-it/definition.md), not this pattern.

## Mechanism

Any one of: a **lighter default with explicit hard-task escalation**, **premium planning with lighter execution**, or an **owned command or subagent pinned to a lighter model** (for example the person's own `docs-writer` subagent pinned to a lighter model).

| Fact | For this pattern |
| --- | --- |
| In place | The attributable configuration (default model setting, owned command or subagent definition with a pinned lighter model) existed during the window. |
| Applied | Routine work actually ran through it in the window (for example `docs-writer` invoked twice). |
| Held | That routine work ran on the lighter tier and harder work was escalated deliberately. |
| Not holding | Routine work kept running on the premium tier despite the mechanism, the pinned command or subagent was bypassed for routine work, or lighter runs were routinely finished on the premium tier after failing. |
| Untested | Configured but not used for routine work in the window. |

An ordinary lighter subagent the person did not define is excluded from Seen and is not a mechanism; an owned pinned one is explicitly allowed as a mechanism.

## Opportunities and coaching

- **Opportunity**: a long stretch of routine work ran on the person's premium usual model. It cites the person-authored prompt that started the routine work ([opportunities](../../reference/evidence.md#opportunities)). An unknown usual model or tier yields no opportunity.
- Cost copy, if any, uses only measured API-priced cost where the CLI supplies it ([outcomes](../../reference/outcomes.md#rules)); it makes no savings, allocation or subscription-billing claim.
- **Coaching**: the [guide](guide.md) has the person pick a real routine task, choose a lighter model and switch back if the work turns out to need it.
- `automate` advice (a lighter default or a pinned owned subagent) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/right-size-it.yaml`.

- **Looks for**: prompts asking for routine work (renames, docstrings, formatting, version bumps, simple fixes) that ran on the person's premium model and changed files, recurring across sessions while SETUP has no lighter default or pinned lighter command, or while SETUP sets a high effort for everything. These are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a slash command or skill for the routine work with a lighter model in its front matter, a lighter default model with a note on when to switch to the premium one, or a command that runs routine work at a lower effort on the same model. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: work that is not plainly routine, prompts that changed no files, people whose usual model is already lighter, model switches the person did not ask for, lighter attempts redone on the premium model, and subagent or unattended work.
- **Signal**: `model` with the premium model's id, which counts the cited routine prompts and falls when they move to the lighter model; `reprices` figures the saving from `from_model` and `to_model`. A pinned subagent would not move the signal, since the prompt that calls it still runs on the session's model, so the kinds name commands and skills, whose front matter sets the model for the turn. `model-switch` and `project` are also offered. No signal counts effort, so a lower-effort item uses `reduces-work` and is closed by hand.
- **Narrower than the definition**: HISTORY gives the model per prompt and spend by model but no pricing tier, no effort (SETUP has only the current setting), no stated usual model and no reason for a switch, so "premium", "usual" and "routine" are the model's judgement from model ids and prompt text. Deliberate lighter choices are never credited: Seen, Forming, Established and Continuous are not reported. Nothing here comes from `infracost/right-size-it`.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Model-choice provenance**: person command, launch flag or setting versus fallback, subagent or default.
- **Usual-model facts** for the person over the period.
- **Pricing tiers** for models, as a recognition input.
- **Routine-work classification** (model judgement against [`routine_work`](../../reference/parameters.md#routine_work)).
- **Edit linkage**: which model made each edit.
- **Owned subagent/command definitions** with their pinned model, and their invocation records.
- **A runnable recognition judge**: [judge.md](judge.md) is now the propose prompt and recognizes nothing.
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite routine prompts that changed files on a premium model, never design or debugging work, and never a person whose usual model is already lighter.
- No item cites work the harness moved to another model on its own, or lighter attempts that were then redone on the premium model.
- Each item's `from_model` is the model the cited prompts ran on and its `to_model` is lighter, and the change pins that model in a command or skill rather than a subagent.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- How is the person's "usual model" determined?
  - evidence: The spec says "usual model" and unknown tiers need established CLI semantics, not an invented averaging rule; no such semantics exist at `80ec856`.
  - options: The most-used model by turns over the previous four weeks; the configured default model at session time; leave unassessed until the CLI supplies a fact.
  - location: core/patterns/right-size-it/definition.md / Applicable work
