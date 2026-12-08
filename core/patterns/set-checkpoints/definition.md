# Set Checkpoints

Source ID `set-checkpoints`; pattern `glenngillen/set-checkpoints`; Correcting course, rung 2. Require a decision before a risky or hard-to-undo step. Intended recognition: model judgement plus configuration checks. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** The person steers ahead of time: they tell the agent where to stop and ask before a risky or important decision, so they don't have to watch.

**Why it matters.** Some steps are hard to undo. Naming the point where the agent must stop and wait keeps that decision with the person, and lets them adjust the plan rather than clean up afterwards. It is the second rung of Correcting course: from redirecting after the agent goes wrong to deciding in advance where it must check in.

**What a recognition shows.** That before a risky step, the person asked the agent to stop, the agent stopped, and the person made the decision.

**Why the rules are drawn this way.**

- **Risky or hard-to-undo steps, classified on evidence.** Migrations, deploys, deletions and public API changes are where a decision matters; `ls` or a test run is not a decision point, however the request is phrased. No risky step reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **Request, stop and decision, in that order.** The checkpoint is the person's: they set it, the agent honours it, and they decide. An unanswered checkpoint left the decision unmade, so it isn't complete; whether the step then succeeded isn't required, because the pattern is about who decided.
- **Spontaneous agent questions are excluded.** An unprompted "Shall I proceed?" is welcome, but it is the model's habit, not a checkpoint the person set ([human intent only](../../reference/principles.md#human-intent-only)).
- **Automatic approval never stands in for the decision.** An auto-approve setting, permission-skipping mode or script answering "yes" removes the person from the very decision the checkpoint exists for.
- **A stop the agent bypassed is not Seen, and is not holding for a mechanism.** The risky step happened without the decision.
- **Continuous is an instruction or ask rule that actually stopped the agent.** Checkpoints written into the harness hold without the person remembering to ask ([stages](../../reference/principles.md#stages)). The session's historical permission mode matters, because a rule that didn't apply in that mode didn't stop anything ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **Forming and Established count decided checkpoints over weeks and risky steps.** Two distinct weeks, 60% and at least four applicable steps try to capture "this happens across their risky work, not once"; they are [calibration points](../../reference/principles.md#thresholds-are-calibration-points).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **risky decision point** in the person's main session: running a migration, a deploy, a deletion (of data, files or resources) or a public API change, or another step whose risk the evidence shows (hard to undo, affecting shared or production state).
- Risk classification must rest on evidence about the step. **Not every shell command is risky**: `ls`, a test run or a local build is not a decision point.
- Only the person's **main sessions** count; subagents, sidechains and Dram's own analysis sessions do not ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no risky step is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs all of, in this order:

1. A **person-authored request to stop** before the risky step: "draft the migration and ask before running it", "show me the deploy plan and wait".
2. The agent **actually stopped** at that point: it did not run the step, and asked or waited.
3. The **person's decision**: a person prompt approving, changing or declining the step ("run it, skip the backfill").

Completing evidence: the checkpoint request and the person's decision, with the agent's stop between them. The decision is part of the deliberate act: a checkpoint nobody answered is not complete. Whether the step then succeeded is recorded separately and is not required.

**Automatic approval cannot stand in for the person's decision.** An auto-approve setting, a permission-skipping mode or a script answering "yes" is not the person deciding.

## Exclusions

- **Spontaneous agent questions**: an unprompted "Shall I proceed?" the person did not ask for. A welcome habit of the model, but not the person's checkpoint.
- **Unanswered checkpoints**: the agent stopped and asked, and the person never decided (the session ended or moved on).
- **A requested stop the agent bypassed**: it ran the step anyway. Not Seen; for a mechanism this is not holding.
- **Automatic approval** of the stop.
- **Guided wording without the actual stop and decision**: writing the checkpoint into a prompt during the guide does not complete Seen until the agent stops and the person decides.
- **Steps that are not risky**, however the request is phrased.

## Evidence

- **Cite** the person's checkpoint request and decision (exact quotes from person prompts, not tool output, hook output or a compaction summary), the risky step and the agent's stop between them, with timestamps.
- For the mechanism, cite the attributable instruction or ask-permission rule, the **historical permission mode** of the session (a rule that applies only in some modes may not have applied), and the stop it caused.
- An instruction or rule must have **existed and applied when the session ran** ([cross-session evidence](../../reference/evidence.md#cross-session-evidence)); current configuration alone cannot prove a past stop.
- Missing or **truncated** records between the stop and the decision leave the checkpoint unknown: insufficient, not a miss.
- **Evidence the pinned CLI does not supply**: classification of person prompts as checkpoint requests and decisions; the decision sequence (request, stop, decision); evidence-based risk classification of steps; historical permission mode; effective ask rules and whether they fired.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One requested stop before a risky step, the agent stopping, and the person's decision. |
| Forming | Such checkpoints in at least two distinct weeks of the last four, each credited to the week the person decided. |
| Established | At least 60% of applicable risky steps checkpointed and decided, with at least four applicable steps ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is an **instruction rule** ("stop and ask before running migrations or deploys") or an **ask-permission rule** on the commands that perform risky steps (for example an ask rule on `db:migrate`), configured by the person or their team.

| Fact | For this pattern |
| --- | --- |
| In place | The attributable instruction or ask rule existed during the window, covering the risky step. |
| Applied | It actually stopped the agent before a covered risky step in a session in the window. |
| Held | Every covered risky step in the window was stopped, and the person made the decision each time (for example an ask rule on `db:migrate` stopping the agent twice, decided both times). |
| Not holding | A covered risky step went ahead without the stop: the agent bypassed the requested stop, or the stop was skipped by automatic approval or a permission-skipping mode. |
| Untested | In place, but no covered risky step happened in the window. |

The pinned `permission_rule` block accepts **deny only**, and has no fixed-pattern execution, so an **ask rule** cannot be bound in `pattern.yaml`. Its semantics stay in this prose; no ask binding is invented.

## Opportunities and coaching

- **Opportunity**: a risky step went ahead without the person's approval and the person then **undid it** (reverted the migration, rolled back the deploy, restored the deleted files). It cites the person-authored moment: the prompt that started the work or the one that asked for the undo ([opportunities](../../reference/evidence.md#opportunities)). A risky step visible only in agent or tool output, with no person turn, is not reported.
- **Coaching**: the [guide](guide.md) has the person specify a real checkpoint before their next risky task.
- `automate` advice (an instruction or ask rule) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/set-checkpoints.yaml`.

- **Looks for**: the agent attempting a risky step on its own (a migration, a deploy or apply, a deletion, a release) that the person declined at the permission prompt, and a risky step that ran without the person deciding and was then undone at their request. The undo is the [opportunity](#opportunities-and-coaching) this definition already names; a declined risky step is the same missing checkpoint caught one step earlier.
- **Proposes** ([kinds.yaml](kinds.yaml)): an instruction rule naming the risky steps to stop before and what to show, ask rules in Claude Code permissions for those commands, or a PreToolUse hook that blocks a risky command when a rule was already in place and the step still ran.
- **Leaves out**: steps that are not risky however the request is phrased, declines of harmless commands or for a reason the prompt gives, risky steps the person asked for in that prompt, steps the agent stopped before on its own, commands SETUP already covers with an ask or deny rule (unless they still ran without a stop), and unattended or subagent work.
- **Signal**: `declined` when each cited prompt had a risky command declined at the permission prompt: after the change the agent stops and asks first, so Dram can confirm a fix by a falling rate. `shell` when each cited undoing prompt ran the same rollback command. `none` otherwise.
- **Narrower than the definition**: the model judges risk from command names and prompt text, sees no tool output (so not what a migration or deletion touched), and sees neither the session's permission mode nor whether automatic approval answered a prompt; ask rules are visible only as they are now. A checkpoint the person set and decided is never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Checkpoint judgement**: classifying a person prompt as a request to stop before a step, and a later one as the person's decision.
- **Decision-sequence recognition**: the order of request, agent stop (no step executed) and person decision.
- **Risk classification**: evidence that a step is a migration, deploy, deletion or public API change, rather than treating every shell command as dangerous.
- **Historical permission mode** per session, and whether automatic approval answered the stop.
- **Effective ask rules**: an `ask` permission contract (the pinned `permission_rule` is deny-only) with evidence that the rule fired.
- **A runnable recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.

## Verify before relying on it

- On real history, items cite declined or undone migrations, deploys, applies, deletions or releases, never declined reads, test runs or local builds.
- No item is proposed for a risky step the person asked for in that prompt, or one the agent stopped before and the person then decided.
- Where SETUP already has an ask rule for the command and it still ran without a stop, the item proposes a hook, not the same rule again.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
