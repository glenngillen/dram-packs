# Fan out

Source ID `fan-out`; pattern `glenngillen/fan-out`; Delegation, rung 3. Run independent parts through parallel subagents and use their combined work. Intended detection: model judgement.

Shared rules: [evidence](../../../core/reference/evidence.md), [parameters](../../../core/reference/parameters.md), [progression](../../../core/reference/progression.md), [authoring and readiness](../../../core/reference/authoring.md). This file states only what is specific to this pattern. The intended judge prompt is [judge.md](judge.md) (authoring prose; not executed by the pinned CLI).

## Intent

**What it's for.** For work that splits cleanly (the same change in many places, independent investigations), the person has several subagents work in parallel and brings the results together.

**Why it matters.** Independent parts do not need to wait for each other. Running one subagent per part at the same time, then combining what they found, gets the whole picture in one pass. It only helps if the person uses the combined result.

**What a recognition shows.** That the person asked for parallel subagents across independent parts, they actually ran at the same time, and the combined result was used.

**Why the rules are drawn this way.**

- **Only work with several independent parts applies.** Fanning out needs parts that don't depend on each other's results. The three-part boundary (from a recorded decision, `several_parallel`) tries to capture "work that genuinely splits into several parts", not a pair and is a [calibration point](../../../core/reference/principles.md#thresholds-are-calibration-points). Work below it reports nothing ([applicable work](../../../core/reference/principles.md#applicable-work)).
- **Parts need not edit files.** Independent investigations split as cleanly as repeated changes, which is in the source's intent.
- **A person request.** Parallel subagents the agent starts on its own are the model's habit, not the person's choice ([human intent only](../../../core/reference/principles.md#human-intent-only)).
- **Actually concurrent, from run timings.** Subagents run one after another are not a fan-out, however many there are; concurrency is read from overlapping run intervals, not from the request's wording or the number of calls ([false positives are worse than misses](../../../core/reference/principles.md#false-positives-are-worse-than-misses)).
- **The combined result must be used.** Parallel runs whose results are thrown away are effort with no effect, so use is the completing evidence, and later stages are credited to the week the result was used ([follow-through](../../../core/reference/principles.md#follow-through)).
- **Continuous needs a saved fan-out command or workflow.** An owned command that fans out makes it happen without remembering; it must actually run the parts concurrently and have its result used to hold ([stages](../../../core/reference/principles.md#stages)).
- **Safety prerequisites shape the advice.** Parallel work multiplies what each subagent can do, so suggestions stay within scoped permissions, secret protection and destructive-command guards, and never suggest permission bypass ([autonomy and safety advance together](../../../core/reference/principles.md#autonomy-and-safety-advance-together)).

## Status

**Disabled** (`enabled: false`). Readiness: authored; structurally valid on the pinned CLI; **not evaluable**. Every case in `eval/cases.jsonl` is reported unevaluable.

## Applicable work

- Applies to work with **several independent parts**: [`several_parallel`](../../../core/reference/parameters.md#several_parallel), three or more parts (inclusive) that do not depend on each other's results (for example the same client update in each of four services, or three independent investigations).
- **Two parts do not meet** `several_parallel`; such work is not applicable here.
- Independent parts **need not edit files**: parallel investigations count, unlike [Two at once](../two-at-once/definition.md)'s explicit edit requirement.
- Only the person's **main sessions** count as the place the request is made; subagent histories are evidence attached to their parent ([evidence](../../../core/reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no work of three or more independent parts is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs all of:

1. **A person request for parallel subagents** across the parts (for example "Use a subagent per service to update the client, then summarise"). Only person prompts count.
2. **Concurrent execution**: at least [`several_parallel`](../../../core/reference/parameters.md#several_parallel) subagents actually running at overlapping times, from their start and end timestamps.
3. **Use of the combined result**: the subagents' results were brought together and used (summarised and acted on, merged, applied to the next step).

Completing evidence: the request and the **used combined result**, with the subagent starts and timings.

## Exclusions

- **A single subagent**, however large its task.
- **Sequential fan-out**: subagents run one after another do not satisfy concurrency, even when there are three or more.
- **Discarded parallel results**: results thrown away or never brought together and used.
- Parallel subagents the agent started without the person's request or an owned workflow (the model's own habit).
- Exactly two parallel subagents: below `several_parallel`.

## Evidence

- **Cite** the person's request (exact quote from a person prompt, not tool output, hook output or a compaction summary), each subagent start with its timestamps, and the moment the combined result was used.
- Concurrency rests on **overlapping run intervals** of the child sessions, not on the request wording or the number of Task calls.
- **Evidence the pinned CLI does not supply**: independent-part judgement; concurrent subagent timing from child sessions; result-use linkage; workflow provenance for the mechanism.

## Progression

No override of the [stages](../../../core/reference/progression.md#stages) beyond the [stage-dependent completion](../../../core/reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One person-requested concurrent fan-out of three or more parts whose combined result was used. |
| Forming | Such fan-outs in at least two distinct weeks of the last four, each credited to the week its combined result was used. |
| Established | At least 60% of applicable multi-part work fanned out and used, with at least four applicable cases ([`most`](../../../core/reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

No numeric stage requirement beyond these shared rules is added for safety; safety is a prerequisite for suggestions, not a stage here. A guided session establishes Seen only ([guided sessions](../../../core/reference/progression.md#guided-sessions)).

## Mechanism

| Fact | For this pattern |
| --- | --- |
| In place | A saved command or workflow that fans out (for example `/audit-services`, running one subagent per service), attributable to the person or their team, existed during the window. |
| Applied | It was actually run on applicable work in the window. |
| Held | It ran the parts concurrently and the combined result was used. |
| Not holding | It was used, but the parts ran one after another, or the combined result was discarded. |
| Untested | Saved but never run in the window. |

## Opportunities and coaching

- **Opportunity**: independent repeated work (three or more parts) was done **serially** in one session. It cites the person-authored prompt that started the work ([opportunities](../../../core/reference/evidence.md#opportunities)). Agent-only evidence is not reported.
- **Coaching**: the [guide](guide.md) asks the person to choose suitable real parts and request one subagent per part, with results brought together.
- **Safety prerequisites**: parallel and autonomous work multiplies whatever each subagent can do. Advice to fan out keeps the [Safety prerequisites](../../../core/reference/progression.md#safety-prerequisites) explicit: subagents work within the person's existing scoped permissions ([Scope permissions](../scope-permissions/definition.md)), secrets protection ([Keep secrets out](../../../core/patterns/keep-secrets-out/definition.md)) and guards on destructive commands ([Guard destructive commands](../../../core/patterns/guard-destructive/definition.md)). Permission bypass is never suggested as a way to make fan-out smoother. No numeric stage requirement is invented for these prerequisites; the source gives none.
- `automate` advice (an owned fan-out command or workflow) is offered only after the [automation gate](../../../core/reference/progression.md#automation-gate).

## Why disabled

Recognition needs model judgement that the parts were independent and that the person asked for parallel subagents, plus concurrency from child-session timing and evidence the combined result was used. The pinned CLI (revision `bdea6f6`) runs only `tool_call_matches` and `tool_call_sequence`; counting Task calls cannot tell concurrent from sequential runs or used from discarded results, so a fixed-pattern approximation must not stand in for it.

## Missing capabilities

- **Independent-part judgement**, including the count of parts against `several_parallel`.
- **Concurrent subagent timing**: start and end of each child session, linked to the parent. Dram marks subagent sessions and background work, but not overlapping run intervals.
- **Result-use linkage**: evidence the combined output was brought together and used.
- **Workflow provenance**: whether a saved command or workflow is the person's or their team's, and that it caused the fan-out.
- **A runnable model judge**: [judge.md](judge.md) is not executed.

**Already computed by Dram, but not usable for detection** (rechecked at `dd4ca25`): which sessions are subagents; background work that finished before a prompt (`background-unseen` signal). These reach only the `propose` recommendation block, as signals it may cite or as text in its no-tools HISTORY and SETUP input. A pattern's `detection.code` and `applies_to` accept only check blocks, so none of this can drive recognition yet.

## Verify before enabling

- "Use a subagent per service to update the client, then summarise" with concurrent work used is recognized; one subagent is rejected.
- A used `/audit-services` workflow fanning out per service is mechanism evidence; parallel results thrown away are rejected.
- Sequential subagents do not satisfy concurrency; two parallel subagents do not meet `several_parallel`.
- Guided requests without parallel execution and result use are incomplete.
- Every case in `eval/cases.jsonl` runs (none unevaluable) and passes on the enabling CLI build.
