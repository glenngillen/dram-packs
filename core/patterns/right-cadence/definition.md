# Check at the right cadence

Source ID `right-cadence`; pattern `glenngillen/right-cadence`; Economics, rung 4. Match check frequency to the work and model without removing the final quality gate. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** Checks run as often as the model needs: after every edit for lighter models, with a final gate enough for the most capable ones. A harness heavier than the work needs adds cost for no gain.

**Why it matters.** Per-step checks help most where mistakes are more likely; on some work they may run often and catch little. Matching their cadence to the model is the last rung of Economics, and it only makes sense once both step checks and a final gate are in place, so every change is still checked before it is done.

**What a recognition shows.** That the person configured different step-check cadences for lighter and premium work, both ran as configured, and the final gate stayed on for both.

**Why the rules are drawn this way.**

- **Repositories with both step checks and a final gate, used with more than one model tier.** Without both kinds of check there is no cadence to choose, and with one tier there is nothing to differentiate. Anything else reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **Person-configured differentiation.** The configuration must be the person's or their team's ([human intent only](../../reference/principles.md#human-intent-only)), confirmed from what the harness actually supports rather than assumed syntax ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)).
- **Both paths observed running.** Configuration with only one path seen is a proxy for differentiation, not evidence of it ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **The final gate must stay.** The intent relies on a final gate being enough for the most capable models; reducing step checks only makes sense while every change is still checked before "done". Removing the final gate, or having no checks at all, is never credited as efficiency.
- **The same heavy checks everywhere is neutral, not wrong.** It isn't this pattern, but nothing says those checks are worthless; quiet checks don't prove quality and no model is assumed beyond checking ([outcomes keep it honest](../../reference/principles.md#outcomes-keep-it-honest)). Any reduction is the person's decision.
- **Continuous is the configuration applying to all applicable work, with the final gate.** Escapes past the final gate count as not holding and are shown as outcomes, not hidden ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **Forming and Established count both paths over weeks and sessions.** Two distinct weeks, 60% and at least four applicable sessions try to capture a cadence that is actually in use rather than tried once; they are [calibration points](../../reference/principles.md#thresholds-are-calibration-points).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A repository with **both** per-step checks ([Gate each step](../gate-each-step/definition.md)) **and** a final gate ([Gate "done"](../gate-done/definition.md)), where the person's work in the window used **more than one model tier** (for example a premium main session and lighter subagents).
- A repository with only one tier in use, or without both kinds of check, is **no applicable work** for this pattern.

## Recognition

**Seen** needs all of:

1. **Person-configured differentiation**: configuration attributable to the person or their team runs step checks on **lighter** work and reduced or skipped step checks on **premium** work (for example per-edit type checks in a lighter subagent's definition, and only the Stop gate in the premium main session).
2. **Both observed model paths**: the lighter path ran its step checks, and the premium path ran with its reduced cadence, each as configured, in the window. **Only one observed path is insufficient.**
3. **The final gate preserved**: the final gate stayed in place and ran on work from both tiers.

Completing evidence: the configuration and the runs under both variants.

How a harness lets checks differ by model (a subagent's own hooks, a model-conditioned setting or something else) must be confirmed from its actual supported configuration. This pattern does not assume any specific syntax.

## Exclusions

- **The same heavy checks at every edit on every model** (for example the full suite after every edit everywhere): not differentiated, so not this pattern. It is not wrong either; it is neutral here.
- **No checks at all**: never praised as efficiency. Removing checks is not a cadence.
- **Removing the final gate** to save time.
- **Configuration with only one path observed**, or configured but unused.
- **Guided review** of cadence without configured and observed differentiated runs.

## Evidence

- **Cite** the attributable configuration and at least one run under each variant (lighter path with step checks, premium path with its reduced cadence), plus the final gate's runs.
- **Historical**: the configuration must have existed and applied when the sessions ran.
- **Never infer** that premium models are infallible or that quiet gates prove quality ([outcomes](../../reference/outcomes.md#rules)). Escapes past the final gate are reported beside the pattern as outcomes, not hidden.
- **Evidence the pinned CLI does not supply**: model-conditioned configuration, hook execution records with the model they ran under, check kind and cost per run, and coverage of both tiers.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One repository with both observed model paths running as configured and the final gate kept. |
| Forming | Both paths observed in at least two distinct weeks of the last four. |
| Established | The configured cadence observed in at least 60% of applicable sessions, with at least four ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) applies to all applicable work, with the final gate, in place, applied and holding. |

## Mechanism

The differentiated cadence configuration together with the final gate.

| Fact | For this pattern |
| --- | --- |
| In place | The model-conditioned step checks and the final gate existed during the window, attributable to the person or their team. |
| Applied | Work on both tiers ran under it. |
| Held | All applicable work ran with its configured cadence, both paths were observed, and the final gate ran on work from both tiers. |
| Not holding | Work on one tier ran with the other tier's cadence, the final gate was removed or skipped, or problems the reduced checks would have caught escaped past the final gate. |
| Untested | Configured but only one tier used, or no applicable work. |

## Opportunities and coaching

- **Opportunity**: heavy step checks running on premium work after every edit and catching nothing in the window, in a repository with a final gate. It cites the person-authored prompt that started that work ([opportunities](../../reference/evidence.md#opportunities)). Copy is **neutral**: it reports what ran and what it caught beside the outcomes, and never says those checks are worthless or that the premium model does not need them.
- Repositories with no checks yield no opportunity here; that is Checking the work first.
- **Coaching**: the [guide](guide.md) shows the actual check runs and explains the trade-off. Any reduction is the person's decision and preserves final checking.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/right-cadence.yaml`.

- **Looks for**: prompts on a premium model whose answer ran the full test suite or another heavy check after edit after edit, with every run passing and the full check also run (by the agent, or by a Stop hook in SETUP) before the answer ended; or a PostToolUse hook in SETUP running the full suite on every edit in a project worked mostly on a premium model with a final gate. This is the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): an instruction rule to run only targeted checks after each edit and the full check once before finishing (more for a risky change), a change to a per-edit hook that keeps a Stop hook running the full suite, or a script that runs a slow suite's independent parts at the same time, still running every test. The final gate is never removed. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: any prompt where a check failed (the checks caught something), lighter-model work, projects with no final gate, and fast targeted checks.
- **Signal**: `none`, so an item is closed by hand. `project` narrows it to one project. A shell signal matches a prompt whether the check ran once or after every edit, so it would not fall after the change, and hook runs are not in HISTORY; Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: the pattern is about cadences that differ by model, configured and observed on both paths. The model sees check commands the agent ran and the hooks configured now, but no hook runs, no model per hook run and no configuration history, so it can only propose a lighter cadence for premium work; it never sees the lighter path run. The change direction is fewer step checks, which the definition leaves to the person: items say what ran and that it passed, never that the checks are worthless. Differentiated cadences are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Model-conditioned configuration** facts, including whether the harness supports it.
- **Hook execution records** with the model each ran under, the check kind and its duration or cost.
- **Coverage of both tiers** per repository, and the final gate's runs on each.
- **Configuration history and attribution**.
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite premium prompts with the same heavy check run after several edits and passing each time, never a prompt where a check failed or lighter-model work.
- No item is proposed where neither SETUP nor the answers show a final full check, and no item removes or weakens the final gate.
- Item wording reports what ran and that it passed, and never says the checks are worthless or that a premium model needs no checks.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
