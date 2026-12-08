# Fan out

Source ID `fan-out`; pattern `glenngillen/fan-out`; Delegation, rung 3. Run independent parts through parallel subagents and use their combined work. Intended recognition: model judgement. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** For work that splits cleanly (the same change in many places, independent investigations), the person has several subagents work in parallel and brings the results together.

**Why it matters.** Independent parts do not need to wait for each other. Running one subagent per part at the same time, then combining what they found, gets the whole picture in one pass. It only helps if the person uses the combined result.

**What a recognition shows.** That the person asked for parallel subagents across independent parts, they actually ran at the same time, and the combined result was used.

**Why the rules are drawn this way.**

- **Only work with several independent parts applies.** Fanning out needs parts that don't depend on each other's results. The three-part boundary (from a recorded decision, `several_parallel`) tries to capture "work that genuinely splits into several parts", not a pair and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Work below it reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **Parts need not edit files.** Independent investigations split as cleanly as repeated changes, which is in the source's intent.
- **A person request.** Parallel subagents the agent starts on its own are the model's habit, not the person's choice ([human intent only](../../reference/principles.md#human-intent-only)).
- **Actually concurrent, from run timings.** Subagents run one after another are not a fan-out, however many there are; concurrency is read from overlapping run intervals, not from the request's wording or the number of calls ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **The combined result must be used.** Parallel runs whose results are thrown away are effort with no effect, so use is the completing evidence, and later stages are credited to the week the result was used ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous needs a saved fan-out command or workflow.** An owned command that fans out makes it happen without remembering; it must actually run the parts concurrently and have its result used to hold ([stages](../../reference/principles.md#stages)).
- **Safety prerequisites shape the advice.** Parallel work multiplies what each subagent can do, so suggestions stay within scoped permissions, secret protection and destructive-command guards, and never suggest permission bypass ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- Applies to work with **several independent parts**: [`several_parallel`](../../reference/parameters.md#several_parallel), three or more parts (inclusive) that do not depend on each other's results (for example the same client update in each of four services, or three independent investigations).
- **Two parts do not meet** `several_parallel`; such work is not applicable here.
- Independent parts **need not edit files**: parallel investigations count, unlike [Two at once](../two-at-once/definition.md)'s explicit edit requirement.
- Only the person's **main sessions** count as the place the request is made; subagent histories are evidence attached to their parent ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no work of three or more independent parts is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs all of:

1. **A person request for parallel subagents** across the parts (for example "Use a subagent per service to update the client, then summarise"). Only person prompts count.
2. **Concurrent execution**: at least [`several_parallel`](../../reference/parameters.md#several_parallel) subagents actually running at overlapping times, from their start and end timestamps.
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

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One person-requested concurrent fan-out of three or more parts whose combined result was used. |
| Forming | Such fan-outs in at least two distinct weeks of the last four, each credited to the week its combined result was used. |
| Established | At least 60% of applicable multi-part work fanned out and used, with at least four applicable cases ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

No numeric stage requirement beyond these shared rules is added for safety; safety is a prerequisite for suggestions, not a stage here. A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

| Fact | For this pattern |
| --- | --- |
| In place | A saved command or workflow that fans out (for example `/audit-services`, running one subagent per service), attributable to the person or their team, existed during the window. |
| Applied | It was actually run on applicable work in the window. |
| Held | It ran the parts concurrently and the combined result was used. |
| Not holding | It was used, but the parts ran one after another, or the combined result was discarded. |
| Untested | Saved but never run in the window. |

## Opportunities and coaching

- **Opportunity**: independent repeated work (three or more parts) was done **serially** in one session. It cites the person-authored prompt that started the work ([opportunities](../../reference/evidence.md#opportunities)). Agent-only evidence is not reported.
- **Coaching**: the [guide](guide.md) asks the person to choose suitable real parts and request one subagent per part, with results brought together.
- **Safety prerequisites**: parallel and autonomous work multiplies whatever each subagent can do. Advice to fan out keeps the [Safety prerequisites](../../reference/progression.md#safety-prerequisites) explicit: subagents work within the person's existing scoped permissions ([Scope permissions](../scope-permissions/definition.md)), secrets protection ([Keep secrets out](../keep-secrets-out/definition.md)) and guards on destructive commands ([Guard destructive commands](../guard-destructive/definition.md)). Permission bypass is never suggested as a way to make fan-out smoother. No numeric stage requirement is invented for these prerequisites; the source gives none.
- `automate` advice (an owned fan-out command or workflow) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/fan-out.yaml`.

- **Looks for**: a prompt asking for the same change or investigation across three or more independent named parts that the agent worked through one after another with no Task call, the [opportunity](#opportunities-and-coaching) this definition already names; and parallel subagents whose background results finished and waited before the person asked for them to be found or combined.
- **Proposes** ([kinds.yaml](kinds.yaml)): a command or skill that starts one subagent per part in the same turn, waits for all of them and ends with one combined summary; a rule sending independent repeated work to parallel subagents; or a per-part subagent that returns a fixed-shape result. A prompt rule forbids proposing permission bypass, and proposals stay within the permissions SETUP already has. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: work with fewer than three parts, parts that depend on each other, prompts already fanned out and combined in the same reply, sequential steps of one change, and unattended or subagent work.
- **Signal**: `none` for serial work, so such an item is closed by hand. `background-unseen` (background work that finished at least 10 minutes before the next prompt) for results left waiting; a command that waits for its subagents and combines them leaves nothing waiting, so Dram can confirm that fix by a falling rate.
- **Narrower than the definition**: independence and the number of parts are judged from the prompt text. HISTORY shows Task calls but not subagent run intervals, so concurrency cannot be confirmed, and use of the combined result is inferred only from the next prompt. The safety prerequisites (scoped permissions, secrets, destructive-command guards) are not checked as pattern states before proposing. Person-requested fan-outs are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Independent-part judgement**, including the count of parts against `several_parallel`.
- **Concurrent subagent timing**: start and end of each child session, linked to the parent. Dram marks subagent sessions and background work, but not overlapping run intervals.
- **Result-use linkage**: evidence the combined output was brought together and used.
- **Workflow provenance**: whether a saved command or workflow is the person's or their team's, and that it caused the fan-out.
- **A recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.

## Verify before relying on it

- On real history, items cite prompts asking for the same work across three or more independent parts done serially, or the later prompts asking for waiting parallel results; not dependent steps or two-part work.
- With `background-unseen`, items cite the prompts after the results finished, not the prompts that started the subagents.
- No item proposes bypassing permission checks, and proposed commands stay within the permissions SETUP already has.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
