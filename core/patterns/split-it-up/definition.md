# Split it up

Source ID `split-it-up`; pattern `glenngillen/split-it-up`; Delegation, rung 2. Delegate a side task intentionally. Intended recognition: model judgement combined with agent provenance. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** The person hands a side task to a subagent and keeps going.

**Why it matters.** Side tasks fill the main session's context with detail it does not need. Handing them to a subagent keeps the main conversation focused and brings back only the result.

**What a recognition shows.** That the person chose to delegate a side task, by asking for a subagent or by defining one their harness uses, and a subagent actually started for it.

**Why the rules are drawn this way.**

- **Only sessions that broke off to a side task and came back apply.** The pattern is about protecting a main task from a detour; work with no side task reports nothing ([applicable work](../../reference/principles.md#applicable-work)). Delegating the whole job is a different pattern ([Fan out](../fan-out/definition.md), [Hands off](../hands-off/definition.md)).
- **A person request, or a subagent the person defined.** Either is the person's intent: a request in the moment, or a definition written ahead of time ([human intent only](../../reference/principles.md#human-intent-only)).
- **Spontaneous built-in subagents and plugin agents without a request are excluded.** A subagent the agent starts on its own is the model's habit, and a third-party agent is not the person's own definition ([human intent only](../../reference/principles.md#human-intent-only)).
- **A subagent must actually start.** Asking for delegation while the main agent does the work itself is a request with no effect; the start is the completing evidence, and a Task call alone never proves intent or ownership ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Provenance from configuration, not names.** A person can name their own agent `explore`, so whether a subagent is built-in, plugin or person-defined must come from the configuration that existed at the time ([evidence for everything](../../reference/principles.md#evidence-for-everything)).
- **Later stages count delegations whose result came back.** A delegation that never returned its result didn't keep the main session going; this applies the shared [follow-through](../../reference/principles.md#follow-through) rule.
- **Continuous needs the person's subagents invoked through their instructions.** An instruction-file rule naming when to use an owned subagent makes delegation happen without remembering ([stages](../../reference/principles.md#stages)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- Applies to **main sessions that break off to a side task and return**: work that is not the session's main goal (updating snapshots, researching a library, fixing an unrelated flaky test) after which the main work continues.
- Only the person's **main sessions** count. **Subagent histories are not independent main sessions** for applicability or progression; they are evidence attached to their parent session ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no side task is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs one of:

1. **A person-requested subagent start**: a person prompt asks for a subagent (or "agent", "helper") to take the side task (for example "Use a subagent to update the snapshots"), **and** a subagent actually starts for it afterwards (a Task call or equivalent, linked to a child session).
2. **A person-defined subagent chosen**: the agent selects a subagent **the person (or their team) defined** (for example their own `test-writer`) for the side task, and it actually starts. The definition expresses the person's intent, so no per-request prompt is needed.

Completing evidence: the request (route 1) or the own-agent definition (route 2), and the subagent start.

## Exclusions

- **Unsolicited built-in subagents**: the agent spontaneously starting a built-in agent (for example Explore) with no person request is the model's habit, not the person's delegation.
- **Plugin agents without a delegation request**: a third-party or plugin-supplied agent is not the person's own definition, so it earns no ownership credit; it counts only through route 1.
- **Requests with no actual delegation**: "Do these in parallel" or "use a subagent" followed by the main agent doing the work itself, with no subagent start.
- **Task-call presence alone** never establishes intent or ownership.
- Main-task delegation that is really the whole job, with no main session returning, is not a side task (see [Fan out](../fan-out/definition.md) and [Hands off](../hands-off/definition.md) for other delegation).

## Evidence

- **Cite** the person's request (exact quote from a person prompt, not tool output, hook output or a compaction summary) or the own-agent definition with its attribution, and the subagent start (tool call and child-session link).
- Agent **provenance** must say whether the subagent is built-in, plugin-supplied, or person/team-defined; a name alone is not provenance (a person can define an agent called `explore`).
- **Evidence the pinned CLI does not supply**: request-to-delegation judgement; own/built-in/plugin agent provenance; parent-child session linkage as a detection input (Dram marks subagent sessions, but only for recommendations); side-task classification.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One intentional delegation of a side task with an actual subagent start. |
| Forming | Delegations whose subagent finished and returned its result to the main session, in at least two distinct weeks of the last four. Each is credited to the week the result returned. |
| Established | At least 60% of applicable side tasks delegated and returned, with at least four applicable cases ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

| Fact | For this pattern |
| --- | --- |
| In place | The person's own subagents and an instruction rule saying when to use them, attributable to the person or their team, existed during the window. |
| Applied | The rule actually led the agent to invoke one of those subagents for a side task in the window. |
| Held | Side tasks the rule covers went to the person's subagents and their results returned to the main session. |
| Not holding | The rule and subagents were in place, but side tasks the rule covers were still done in the main session. |
| Untested | Configured, but no covered side task arose in the window. |

## Opportunities and coaching

- **Opportunity**: the main session took on a distracting side task itself and the main work suffered (lost track, had to be restated, or was left unfinished). It cites the person-authored prompt that introduced the side task or restated the lost main goal ([opportunities](../../reference/evidence.md#opportunities)). Agent-only evidence is not reported.
- **Coaching**: the [guide](guide.md) asks the person for an actual side task and prompts delegation.
- `automate` advice (own subagents plus an instruction rule) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/split-it-up.yaml`.

- **Looks for**: a side task brought in during a session's main work (snapshot updates, library research, an unrelated flaky test) that the main agent did itself, with many Read, Grep or Bash calls and no Task call, while the context grew large, followed by the person restating the main work. It cites the prompts that brought in the side task, the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a subagent file for the side task that keeps coming up, a rule that sends such side tasks to a subagent and keeps only its result, or a command or skill with `context: fork` for a side task started by hand. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: side tasks whose answer already called Task, the session's main work, side tasks of one or two calls or that need the main session's context, and unattended or subagent work.
- **Signal**: `context` with a token floor (default 150000) when the cited side-task prompts ran in a main session whose context was already large, `compaction` when they pushed it into compaction; once side tasks go to a subagent those prompts run small, so Dram can confirm the fix by a falling rate. The floor measures the whole main session, so shorter sessions alone would also lower it.
- **Narrower than the definition**: whether a prompt is a side task is judged from its text. HISTORY shows Task calls by tool name but not whether a subagent is built in, from a plugin or the person's own, and not whether its result returned. Intentional delegations are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Attributable request recognition**: classifying a person prompt as asking for delegation, linked to the start that followed.
- **Agent provenance**: whether a started subagent is built-in, plugin-supplied, or person/team-defined, from configuration that existed when the session ran.
- **Parent-child session linkage usable by a pattern**, so subagent histories attach to their parent and are not counted as main sessions. Dram already marks subagent sessions (see below).
- **Side-task classification** and evidence the result returned to the main session.
- **Instruction-rule application** for the mechanism.
- **A recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.

## Verify before relying on it

- On real history, items cite prompts that brought in a side task done in the main session, not the main work or side tasks already handed to a subagent.
- Proposed subagent files are complete and give the subagent only the tools the side task needs.
- No item repeats a subagent and rule SETUP already has; where that rule is still broken, the item is a forked command rather than more wording.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
