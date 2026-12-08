# Set the expectations yourself

Source ID `own-the-expectations`; pattern `glenngillen/own-the-expectations`; Briefing, rung 4. Separate the expectations from an implementation that could otherwise define its own success. Intended recognition: model judgement and git evidence. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The expectations the work is checked against (tests, examples, fixtures) are written or approved by the person before the agent implements, not written by the same agent afterwards to match what it built.

**Why it matters.** Tests written after the code tend to describe what the code does, bugs included, so they pass straight away and prove little. Expectations the person wrote or read before the implementation are independent of it, so a pass then means something. It takes [Define done](../define-done/definition.md) to the tests themselves.

**What a recognition shows.** That on a change adding or changing tests, the expectations came from the person before implementation, and the implementation was then made to pass them.

**Why the rules are drawn this way.**

- **Only work that adds or changes tests.** That is where tests can come before or after the code; criteria in general are Define done's. A window with no such work reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **Written by the person, or reviewed by them with substance.** What matters is that the person's judgement went into the expectations before the code existed, not who typed them. An unread "ok, go" puts none in ([human intent only](../../reference/principles.md#human-intent-only)).
- **Before the first implementation edit.** Independence from the implementation is the point of the pattern, so tests and code produced in one step, with no review between, are excluded.
- **Post-hoc agent tests never count, however green.** They tend to mirror the implementation, and a passing test is not itself evidence of independent expectations ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **The implementation passing them completes it.** Expectations matter because the work is checked against them; a reviewed test with no passing implementation is incomplete ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous needs a test-first rule or command that is followed.** It puts the tests first without the person remembering ([stages](../../reference/principles.md#stages)); a rule present but ignored is not holding ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- **Feature or fix work that adds or changes tests**, in the person's main sessions.
- Work with no test change is not applicable here (Define done covers criteria in general).
- A window with no such work is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** requires, in order:

1. **Independent expectations before implementation**: tests or examples the person wrote (for example a commit of theirs adding `export_test.go`), or agent-written tests the person **substantively reviewed and approved** before any implementation edit (for example the person added an empty-input case before authorizing implementation).
2. **An implementation made to pass them**: a later test run showing those tests passing against the new code.

Completing evidence: the person's test-writing commit or review, and the implementation passing those expectations.

Agent authorship of a test is acceptable when the person meaningfully reviewed it before implementation. **A passing test is not itself evidence** that the person supplied independent expectations.

### Independent expectations versus implementation-mirroring tests

The pattern exists to separate expectations from the code they judge. Tests written **after** the implementation, by the agent, tend to **mirror** the implementation, including its bugs, and pass immediately. Such post-hoc tests never count, however thorough they look and however green the run.

## Exclusions

- Agent-authored tests written after the implementation that pass immediately with no prior review.
- **Unread approval** such as "ok, go" on agent-written tests.
- "Write tests and code" performed together, where tests and implementation arrive in the same step with no review between them.
- A guided test review with no subsequent passing implementation (incomplete, not a recognition).
- A test-first rule merely present but ignored.

## Evidence

- **Cite** the person's test-writing commit (git authorship) or their review prompt (quoted exactly, showing substance), then the passing run against the implementation.
- **Ordering**: tests and review before the first implementation edit; passing run after it.
- **Attribution**: git authorship must be the person's, or the review must be a person prompt that engages with the test content.
- Missing git history or an unavailable test run is [insufficient](../../reference/evidence.md#insufficient-evidence), not a miss.
- **Evidence the pinned CLI does not supply**: git authorship of test files; ordering of test, review and implementation events; recognition of substantive review; linkage of a test run's results to the specific tests reviewed.

## Progression

Default [stages](../../reference/progression.md#stages), with [stage-dependent completion](../../reference/progression.md#stage-dependent-completion). Seen requires the passing implementation as well as the expectations, so each instance completes, and is credited to its week, when the implementation passes.

| Stage | For this pattern |
| --- | --- |
| Seen | One change whose person-owned expectations preceded the implementation, which then passed them. |
| Forming | Such instances in at least two distinct weeks of the last four. |
| Established | Such instances on at least [`most`](../../reference/parameters.md#most) changes adding or changing tests in the last four weeks. |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session earns Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is a **test-first instruction or command** in the person's or their team's configuration.

| Fact | For this pattern |
| --- | --- |
| In place | The rule or command existed, attributable, during the window (historical configuration). |
| Applied | Applicable work happened with it in effect and it engaged (the command was run, or the agent cited the rule). |
| Held | Tests came first, the person reviewed them before implementation, and the implementation then passed them. |
| Not holding | With it in place, tests came after the implementation or were approved without review. |
| Untested | It existed but no applicable work happened. A rule merely present but ignored cannot establish Continuous. |

## Opportunities and coaching

- **Opportunity**: post-hoc tests that **mirrored an implementation bug** later found by the person. Cite the person's request for the work and the prompt reporting or correcting the bug ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) asks for a failing reproduction of the next real bug, has the person read it, then request the fix.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/own-the-expectations.yaml`.

- **Looks for**: a request for code and tests together, or tests after the fact, whose answer edited source and test files in the same step, followed by a prompt where the person reports a bug those tests passed over or asserted. The bug reports are cited; with the request they are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a test-first instruction rule (failing tests first, shown for review before any implementation edit), the definition's [mechanism](#mechanism), or a command or skill that turns the person's cases into failing tests and stops for review. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: work where the person wrote the tests or answered failing tests before implementation began, bugs in code whose tests the person supplied, work that changed no test files, and unattended or subagent work.
- **Signal**: usually `none`, so an item is closed by hand. `project` narrows it to one project. No signal counts "tests that mirrored a bug", so Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: HISTORY has no git authorship and no test results; the model sees Edit and Write calls by tool name only (no file paths), their order, and the person's words, so "the tests asserted the bug" rests on the person saying so, and a review before implementation is judged from prompt order. Owned expectations are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Git authorship and history** for test files, attributable to the person.
- **Event ordering** of test writing, person review, first implementation edit and the passing run.
- **Pack-driven model judgement** of substantive review (as opposed to "ok, go"), with exact quotation.
- **Test-result linkage** from a run to the specific tests reviewed.
- **Historical configuration** for test-first rules and commands; **guided-session markers**; bug-report linkage for opportunities.

## Verify before relying on it

- On real history, items cite bug reports after code and tests were written together, where the person's words show the agent's tests matched the bug, not every later bug in tested code.
- No item is proposed where the person supplied the cases or asked for failing tests and answered them before implementation edits.
- Each item's change is a concrete test-first rule or command with its file path, never a habit.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- What makes a person's review of agent-written tests "substantive"?
  - evidence: The source accepts adding an empty-input case and rejects "ok, go", but gives no general rule for reviews in between (for example "looks good, but rename the test").
  - options: Require the review to change or question test content; accept any reply that references specific tests; leave intermediate cases to model judgement with cited content.
  - location: core/patterns/own-the-expectations/definition.md / Recognition
