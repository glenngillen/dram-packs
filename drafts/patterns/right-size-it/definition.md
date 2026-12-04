# Right-size it

Source ID `right-size-it`; pattern `glenngillen/right-size-it`; Economics, rung 1. Intentionally choose a lighter model for routine work. Intended detection: model judgement combined with model provenance.

Shared rules: [evidence](../../../core/reference/evidence.md), [parameters](../../../core/reference/parameters.md), [progression](../../../core/reference/progression.md), [outcomes](../../../core/reference/outcomes.md), [authoring and readiness](../../../core/reference/authoring.md). This file states only what is specific to this pattern. The intended judge prompt is [judge.md](judge.md) (authoring prose; not executed by the pinned CLI).

**Identity.** This pattern is **model selection**. It is not the built-in IaC pattern `infracost/right-size-it` (infrastructure resource sizing). The two load side by side because the pinned loader scopes pattern IDs by organisation ([compatibility](../../../core/reference/compatibility.md#identity)). Findings, history and progress of `infracost/right-size-it` are **never** reused for `glenngillen/right-size-it`, and vice versa.

## Intent

**What it's for.** The person picks a lighter model for work that doesn't need the premium one, and keeps the premium one for hard problems.

**Why it matters.** Routine edits rarely need the most capable model. Choosing a lighter one for them, on purpose and before the work starts, keeps the premium model for the work that needs it. It is the first rung of Economics: getting the same results for less.

**What a recognition shows.** That the person deliberately chose a tier below their usual one for routine work, and real work was then done on it.

**Why the rules are drawn this way.**

- **Routine work, judged on evidence.** Renames, docstrings, formatting, version bumps and simple fixes are the original spec's examples; work outside the list isn't assumed non-routine, because classifying it is a judgement that must be justified ([code checks facts; a model judges the rest](../../../core/reference/principles.md#code-checks-facts-a-model-judges-the-rest)). No routine work reports nothing ([applicable work](../../../core/reference/principles.md#applicable-work)).
- **"Lighter" is relative to the person's usual model, and is a fact.** The pattern is about a choice, so someone who always uses a lighter model made none. When the usual model or a model's tier is unknown, the work is unassessed rather than guessed ([missing is not low](../../../core/reference/principles.md#missing-is-not-low)).
- **The person's choice, before the work.** Automatic fallback after a limit and ordinary lighter subagents picked by the harness aren't the person choosing ([human intent only](../../../core/reference/principles.md#human-intent-only)).
- **Edits must follow on the lighter tier.** A switch with no work after it saved nothing and showed nothing; the first edit is the completing evidence. Whether that work was kept and passed its checks belongs to [Let the harness carry it](../harness-carries-it/definition.md).
- **Continuous is model choice in the harness.** A lighter default with deliberate escalation, premium planning with lighter execution, or an owned command or subagent pinned to a lighter model does it without the person remembering ([stages](../../../core/reference/principles.md#stages)). An owned pinned subagent is the person's harness, unlike a built-in one.
- **Forming and Established count choices over weeks and routine tasks.** Two distinct weeks, 60% and at least four applicable tasks try to capture a regular habit rather than a one-off switch; they are [calibration points](../../../core/reference/principles.md#thresholds-are-calibration-points).
- **Separate from IaC resource sizing.** The two share a name but measure different things; per the recorded identity decision this pattern is `glenngillen/right-size-it` and never reuses `infracost/right-size-it` findings. Cost copy uses only measured cost and makes no savings claim ([evidence for everything](../../../core/reference/principles.md#evidence-for-everything)).

## Status

**Disabled** (`enabled: false`). Readiness: authored; structurally valid on the pinned CLI; **not evaluable**. Every case in `eval/cases.jsonl` is reported unevaluable.

## Applicable work

- A session (or stretch of one) doing **routine work** as defined by [`routine_work`](../../../core/reference/parameters.md#routine_work): renames, docstrings, formatting, version bumps and simple fixes. Work outside that list is not automatically non-routine; classifying it is a judgement the recognizer must justify with evidence.
- Only the person's **main sessions** count ([evidence](../../../core/reference/evidence.md#what-counts-as-the-persons-work)).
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

No override of the [stages](../../../core/reference/progression.md#stages) beyond the [stage-dependent completion](../../../core/reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One deliberate lighter-tier choice followed by edits on it. |
| Forming | Such choices in at least two distinct weeks of the last four, each credited to the week its routine work finished on the lighter tier. |
| Established | At least 60% of applicable routine tasks done on a deliberately chosen lighter tier, with at least four applicable tasks ([`most`](../../../core/reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../../core/reference/progression.md#guided-sessions)). Whether lighter work was kept and passed its checks is [Let the harness carry it](../harness-carries-it/definition.md), not this pattern.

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

- **Opportunity**: a long stretch of routine work ran on the person's premium usual model. It cites the person-authored prompt that started the routine work ([opportunities](../../../core/reference/evidence.md#opportunities)). An unknown usual model or tier yields no opportunity.
- Cost copy, if any, uses only measured API-priced cost where the CLI supplies it ([outcomes](../../../core/reference/outcomes.md#rules)); it makes no savings, allocation or subscription-billing claim.
- **Coaching**: the [guide](guide.md) has the person pick a real routine task, choose a lighter model and switch back if the work turns out to need it.
- `automate` advice (a lighter default or a pinned owned subagent) is offered only after the [automation gate](../../../core/reference/progression.md#automation-gate).

## Why disabled

The pinned CLI (revision `bdea6f6`) runs only `tool_call_matches` and `tool_call_sequence`. Neither can tell a person's choice from a fallback, know the usual model, classify routine work or link edits to the model that made them. A model-name match would count usual-model use and automatic fallbacks, which the definition excludes.

## Missing capabilities

- **Model-choice provenance**: person command, launch flag or setting versus fallback, subagent or default.
- **Usual-model facts** for the person over the period.
- **Pricing tiers** for models, as a recognition input.
- **Routine-work classification** (model judgement against [`routine_work`](../../../core/reference/parameters.md#routine_work)).
- **Edit linkage**: which model made each edit.
- **Owned subagent/command definitions** with their pinned model, and their invocation records.
- **A runnable model judge**: [judge.md](judge.md) is not executed.
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

**Already computed by Dram, but not usable for detection** (rechecked at `dd4ca25`): the model per prompt and per job run, model switches and spend by model (`model`, `model-switch` signals). These reach only the `propose` recommendation block, as signals it may cite or as text in its no-tools HISTORY and SETUP input. A pattern's `detection.code` and `applies_to` accept only check blocks, so none of this can drive recognition yet.

## Verify before enabling

- Usual Opus, person `/model sonnet`, then docstring edits is recognized; usual Sonnet simply using Sonnet is rejected.
- An owned lighter `docs-writer` used twice is preserved as Continuous evidence; an automatic Opus fallback after a limit is rejected.
- A model switch without edits does not complete Seen.
- Guided discussion without the choice and work earns nothing.
- Loaded beside the built-in IaC pack, `glenngillen/right-size-it` and `infracost/right-size-it` do not collide and share no history.
- Unknown usual model or tier is unassessed.
- Every case in `eval/cases.jsonl` runs (none unevaluable) and passes on the enabling CLI build.

## Open questions

- How is the person's "usual model" determined?
  - evidence: The spec says "usual model" and unknown tiers need established CLI semantics, not an invented averaging rule; no such semantics exist at `bdea6f6`.
  - options: The most-used model by turns over the previous four weeks; the configured default model at session time; leave unassessed until the CLI supplies a fact.
  - location: core/patterns/right-size-it/definition.md / Applicable work
