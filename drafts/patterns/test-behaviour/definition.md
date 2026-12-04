# Test behaviour

Source ID `test-behaviour`; pattern `glenngillen/test-behaviour`; Checking the work, rung 9. Check observable behaviour that callers or users rely on. Intended detection: model judgement.

Shared rules: [evidence](../../../core/reference/evidence.md), [parameters](../../../core/reference/parameters.md), [progression](../../../core/reference/progression.md), [outcomes](../../../core/reference/outcomes.md), [authoring and readiness](../../../core/reference/authoring.md). This file states only what is specific to this pattern. The judgement this pattern needs is described in [judge.md](judge.md), which the pinned CLI does not execute.

## Intent

**What it's for.** The person makes sure the checks cover what the change does, not just its code: contract tests, end-to-end checks, approved fixtures, recorded side effects.

**Why it matters.** Tests the agent writes after the code tend to check what the code does, not what callers need. A change can pass every one of them and still break someone downstream. A check written from the caller's side, or a recorded output the person has actually read, catches that before the change ships.

**What a recognition shows.** That on a change other systems or users rely on, the person asked for, wrote or reviewed a check of the behaviour itself, and it ran.

**Why the rules are drawn this way.**

- **Changes to APIs, outputs and user flows that callers rely on.** That is where a behaviour check adds something unit tests don't; pure refactors, docs and internal tooling nobody calls have no caller to protect. No such change reports nothing ([applicable work](../../../core/reference/principles.md#applicable-work)).
- **The person's deliberate act.** Behaviour checks the agent adds on its own, and implementation-only tests it writes after the code, aren't the person making sure the right thing is covered ([human intent only](../../../core/reference/principles.md#human-intent-only)).
- **Classify what is checked, not the framework or label.** A test called "e2e" that asserts nothing relevant is a proxy; a unit-test tool can carry a genuine behaviour check ([false positives are worse than misses](../../../core/reference/principles.md#false-positives-are-worse-than-misses)).
- **Snapshots and recorded output count only when reviewed.** Regenerating them without reading the diff (for example with `-u`) approves whatever the code now does, which is the opposite of checking it.
- **The check must run.** A check requested but never run checked nothing. A failing run still shows the checking happened, but not that the change is correct.
- **Later stages need the result used.** Forming and Established count instances whose result was acted on (a failure fixed, a pass accepted), credited to the week that finished ([follow-through](../../../core/reference/principles.md#follow-through)).
- **Continuous needs behaviour checks running automatically.** A hook or CI the person or their team owns runs them without anyone remembering, and holds only while it covers the behaviour that changed ([prevention](../../../core/reference/principles.md#prevention-when-success-removes-the-signal)).

## Status

**Disabled** (`enabled: false`). Readiness: authored; structurally valid on the pinned CLI; **not evaluable**. Every case in `eval/cases.jsonl` is reported unevaluable.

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

- **Cite** the person's request (quoted exactly) or the check they wrote, the check's relevant assertions, and its run output. For snapshots and approval fixtures, cite the person's review of the recorded output. At least one attributable person-authored citation is required ([attribution](../../../core/reference/evidence.md#attribution-and-citations)).
- **Behaviour linkage**: the check must exercise the behaviour the change touched.
- **Ordering**: a check the person requested before or during the change counts; a test the agent wrote after the code without that request is the excluded case.
- **Evidence the pinned CLI does not supply**: classification of what a test asserts (behaviour or implementation); the person's review of recorded output or snapshot diffs; linkage between a request, the test written and its run; automatic check runs from hooks or CI.

## Progression

No threshold override; the default [stages](../../../core/reference/progression.md#stages) apply, with [stage-dependent completion](../../../core/reference/progression.md#stage-dependent-completion):

| Stage | For this pattern |
| --- | --- |
| Seen | The person's request or review of a behaviour check, followed by its run, inside the window. |
| Forming, Established | Instances whose behaviour check ran and whose result was used (a failure fixed, or a pass accepted), each credited to the week that finished. Established needs [`most`](../../../core/reference/parameters.md#most) behaviour-changing changes. |
| Continuous | Relevant behaviour checks running automatically, in place, applied and holding (see [mechanism](#mechanism)). |

A guided session establishes Seen only ([guided sessions](../../../core/reference/progression.md#guided-sessions)).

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

- **Opportunity**: a change that **passed unit checks but broke a caller**. It cites a person-authored moment, such as the prompt accepting the change or the later report of the breakage ([opportunities](../../../core/reference/evidence.md#opportunities)).
- Breakage after checks passed relates to the **Escapes** [outcome](../../../core/reference/outcomes.md); it is not wired.
- **Coaching**: the [guide](guide.md) asks for one caller-side check on the next actual API or flow change.
- `automate` advice is offered only after the [automation gate](../../../core/reference/progression.md#automation-gate).

## Why disabled

Recognition needs model judgement about what a test checks and whether the person requested or reviewed it, plus execution linkage. The pinned CLI (revision `bdea6f6`) runs no pack-authored judge and no block that sees either. Matching a test command, a file name or an "e2e" label would substitute a weaker definition, which the pack must not do.

## Missing capabilities

- **Pack-authored model judgement**: [judge.md](judge.md) is not executed by the pinned CLI.
- **Behaviour and test semantics**: what a test asserts and whether it exercises the changed behaviour.
- **Person review evidence** for recorded outputs, snapshots and approval fixtures, including whether a snapshot diff was read.
- **Execution linkage** between a request, the check written and its run.
- **Automatic-check mechanism support**: hook and CI run records, and a stage engine that reaches `continuous`.
- **Guided-session markers**.

**Already computed by Dram, but not usable for detection** (rechecked at `dd4ca25`): whether the answer changed files, per prompt. These reach only the `propose` recommendation block, as signals it may cite or as text in its no-tools HISTORY and SETUP input. A pattern's `detection.code` and `applies_to` accept only check blocks, so none of this can drive recognition yet.

## Verify before enabling

- A requested export contract test against client expectations, when run, is recognized; agent unit tests alone after implementation are rejected.
- "Record the emails it sends in the test and show me", with review and execution, is recognized; unreviewed snapshot `-u` updates are rejected.
- A test labelled "e2e" without relevant assertions is not behaviour coverage.
- A unit-test tool implementing a genuine behaviour check is recognized.
- Guided discussion without a requested or written, executed behaviour check is not recognized.
- Unused, held and not-holding mechanism cases produce distinct results.
- Every case in `eval/cases.jsonl` runs (none unevaluable) and passes on the enabling CLI build.
