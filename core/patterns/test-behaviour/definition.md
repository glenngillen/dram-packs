# Test behaviour

Source ID `test-behaviour`; pattern `glenngillen/test-behaviour`; Checking the work, rung 9. Check observable behaviour that callers or users rely on. Intended recognition: model judgement. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. The judgement this pattern needs is described in [judge.md](judge.md), which the pinned CLI does not execute.

## Intent

**What it's for.** The person makes sure the checks cover what the change does, not just its code: contract tests, end-to-end checks, approved fixtures, recorded side effects.

**Why it matters.** Tests the agent writes after the code tend to check what the code does, not what callers need. A change can pass every one of them and still break someone downstream. A check written from the caller's side, or a recorded output the person has actually read, catches that before the change ships.

**What a recognition shows.** That on a change other systems or users rely on, the person asked for, wrote or reviewed a check of the behaviour itself, and it ran.

**Why the rules are drawn this way.**

- **Changes to APIs, outputs and user flows that callers rely on.** That is where a behaviour check adds something unit tests don't; pure refactors, docs and internal tooling nobody calls have no caller to protect. No such change reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **The person's deliberate act.** Behaviour checks the agent adds on its own, and implementation-only tests it writes after the code, aren't the person making sure the right thing is covered ([human intent only](../../reference/principles.md#human-intent-only)).
- **Classify what is checked, not the framework or label.** A test called "e2e" that asserts nothing relevant is a proxy; a unit-test tool can carry a genuine behaviour check ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Snapshots and recorded output count only when reviewed.** Regenerating them without reading the diff (for example with `-u`) approves whatever the code now does, which is the opposite of checking it.
- **The check must run.** A check requested but never run checked nothing. A failing run still shows the checking happened, but not that the change is correct.
- **Later stages need the result used.** Forming and Established count instances whose result was acted on (a failure fixed, a pass accepted), credited to the week that finished ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous needs behaviour checks running automatically.** A hook or CI the person or their team owns runs them without anyone remembering, and holds only while it covers the behaviour that changed ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- **Behaviour-changing** changes in the person's main sessions to an **API, output or user flow** that callers or users rely on: an endpoint's contract, an export format, emitted messages or emails, a CLI's output, a UI flow.
- Pure refactors with no observable change, documentation and internal tooling nobody calls are not applicable.
- A window with no behaviour-changing change is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs both:

1. **The person's deliberate act**: they **requested or wrote a behaviour-level check**, or **reviewed an approval fixture or snapshot**. Behaviour-level checks include:
   - **contract tests** against what clients expect (for example, an export's columns and types);
   - **end-to-end checks** of a user flow;
   - **recorded side effects** ("Record the emails it sends in the test and show me"), read by the person.
2. **Execution**: the check was then **run**, with its output linked to the request.

Completing evidence: the attributable request or check, and its run.

Classify **what is checked, not the framework name**. A unit-test tool can implement a genuine behaviour check; a test labelled "e2e" without assertions on relevant behaviour cannot substitute for behaviour coverage.

A **failing** behaviour test still proves the checking occurred; it does not prove the change satisfies the behaviour. It earns Seen for the act, not a claim that the change is correct.

## Exclusions

- **Implementation-only tests authored after the code** by the agent, asserting what the code does rather than what callers rely on.
- **Unreviewed snapshot updates**: regenerating snapshots or approval fixtures (for example running the suite with `-u`) without the person reading the diff.
- A test whose name or label says "e2e", "contract" or "integration" but asserts nothing relevant.
- A check requested but never run.
- Guided discussion without a requested or written, and executed, behaviour check.
- Behaviour checks the agent added spontaneously, without the person's request or review.

## Evidence

- **Cite** the person's request (quoted exactly) or the check they wrote, the check's relevant assertions, and its run output. For snapshots and approval fixtures, cite the person's review of the recorded output. At least one attributable person-authored citation is required ([attribution](../../reference/evidence.md#attribution-and-citations)).
- **Behaviour linkage**: the check must exercise the behaviour the change touched.
- **Ordering**: a check the person requested before or during the change counts; a test the agent wrote after the code without that request is the excluded case.
- **Evidence the pinned CLI does not supply**: classification of what a test asserts (behaviour or implementation); the person's review of recorded output or snapshot diffs; linkage between a request, the test written and its run; automatic check runs from hooks or CI.

## Progression

No threshold override; the default [stages](../../reference/progression.md#stages) apply, with [stage-dependent completion](../../reference/progression.md#stage-dependent-completion):

| Stage | For this pattern |
| --- | --- |
| Seen | The person's request or review of a behaviour check, followed by its run, inside the window. |
| Forming, Established | Instances whose behaviour check ran and whose result was used (a failure fixed, or a pass accepted), each credited to the week that finished. Established needs [`most`](../../reference/parameters.md#most) behaviour-changing changes. |
| Continuous | Relevant behaviour checks running automatically, in place, applied and holding (see [mechanism](#mechanism)). |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is behaviour checks that run automatically on the person's changes through a hook or CI they or their team own.

| Fact | For this pattern |
| --- | --- |
| In place | Hook or CI configuration that runs the relevant behaviour checks existed during the window, attributable to the person or their team. |
| Applied | It actually ran those checks on the person's behaviour-changing changes. |
| Held | The checks covered the behaviour changed, and their results were used before acceptance. |
| Not holding | A behaviour-changing change was accepted without them running, or broke a caller they should have covered, while they were in place. |
| Untested | In place, with no behaviour-changing change in the window. |

## Opportunities and coaching

- **Opportunity**: a change that **passed unit checks but broke a caller**. It cites a person-authored moment, such as the prompt accepting the change or the later report of the breakage ([opportunities](../../reference/evidence.md#opportunities)).
- Breakage after checks passed relates to the **Escapes** [outcome](../../reference/outcomes.md); it is not wired.
- **Coaching**: the [guide](guide.md) asks for one caller-side check on the next actual API or flow change.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/test-behaviour.yaml`.

- **Looks for**: prompts in which the person reports that a change the agent made broke a caller or user after its tests passed, and prompts asking again for a check from the caller's side because the agent's tests only mirrored the code it had just written. The breakage reports are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a caller-side testing rule for an instruction file, a command or skill that writes a contract, end-to-end or recorded-output check and shows recorded output for review instead of regenerating it, or a hook that runs the project's existing contract or end-to-end tests when those paths change. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: refactors, documentation and internal tooling; the agent's own failing tests fixed in place; breakages where the reply or calls show a caller-side check already ran and the cause was elsewhere; deliberate snapshot updates; and unattended or subagent work.
- **Signal**: usually `none`, so an item is closed by hand. `project` narrows it to one project. No signal counts "broke a caller after tests passed", so Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: HISTORY has no test contents, tool output or CI results, so the model cannot tell what a test asserts or whether a check ran; it relies on the person saying in a prompt that a caller broke. A breakage that surfaced only in production, CI or a teammate's report and never reached a prompt is invisible. Requested and run behaviour checks are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **A recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.
- **Behaviour and test semantics**: what a test asserts and whether it exercises the changed behaviour.
- **Person review evidence** for recorded outputs, snapshots and approval fixtures, including whether a snapshot diff was read.
- **Execution linkage** between a request, the check written and its run.
- **Automatic-check mechanism support**: hook and CI run records, and a stage engine that reaches `continuous`.
- **Guided-session markers**.

## Verify before relying on it

- On real history, items cite prompts where the person reports a caller or user breaking after tests passed, or asks for a caller-side check, not the agent's own red tests fixed in place.
- No item is proposed for refactors, documentation or internal tooling, or where SETUP already has a caller-side testing rule or contract-test hook that held.
- Each item's change is a concrete rule, command or hook with its file path; a hook names only tests the project already has.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
