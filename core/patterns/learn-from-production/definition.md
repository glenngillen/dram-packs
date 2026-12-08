# Learn from production

Source ID `learn-from-production`; pattern `glenngillen/learn-from-production`; Checking the work, rung 11. Turn actual production signals into agent fixes with a regression check. Intended recognition: model judgement. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** Signals from running software (errors, alerts, logs, SLOs) feed agent work directly, so the harness learns from what got through.

**Why it matters.** A bug report in the person's own words loses detail the alert already had. Giving the agent the actual signal, and asking for a check that fails on it, means the fix comes with something that stops the same problem coming back. In Checking the work, this closes the loop: a problem that escaped every earlier check becomes a new check.

**What a recognition shows.** That the person started a production fix from the real signal and the fix added a check that would catch the problem next time.

**Why the rules are drawn this way.**

- **Work on production services.** Production signals only exist where code runs in production; no such fix work reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **The actual signal, not a paraphrase.** "Fix the bug in payments" loses the detail the intent depends on, so a generic request without the signal doesn't count.
- **A new preventive check that exercises the failure.** Learning from what got through means something now catches it. Rerunning existing tests, or adding an unrelated test in the same change, adds nothing; whether the check exercises the failure is a model judgement ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)).
- **The person's request, or a trigger they or their team own.** An agent starting itself on production data isn't the person's habit. A triggered fix still needs a person-authored moment (their review or merge), because every recognition and opportunity cites one ([human intent only](../../reference/principles.md#human-intent-only), [evidence for everything](../../reference/principles.md#evidence-for-everything)).
- **Credited when the check finishes.** A request whose check lands later is credited to the window where the check finished ([follow-through](../../reference/principles.md#follow-through)). Two distinct weeks and "fewer than four is not assessable" try to capture repeated practice rather than one fix; they are [calibration points](../../reference/principles.md#thresholds-are-calibration-points).
- **Continuous is an owned alert or error trigger that holds.** It starts fix work without the person remembering, and holds only when its fixes add a check and the problem doesn't recur ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)). Automated triggers come after Scope permissions for the unattended run ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)).
- **Production signals stay local and fixtures are synthetic.** Signals are the person's case content and may be sensitive; the pack never fetches logs or connects to services ([private by default](../../reference/principles.md#private-by-default)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- The pattern applies to **work on production services**: fixing behaviour of code that runs in production, where production signals exist.
- A window with no production-service fix work is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs both:

1. **An actual production signal supplied to the agent**: the person's request carries a real alert, error, stack trace, log excerpt or SLO breach (redacted as needed), not a paraphrase such as "fix the bug in payments"; or an owned trigger (configured by the person or their team) started the fix from that signal, with the person's review or merge of the fix as the person-authored citation (scenario pos-3).
2. **A preventive check in the fix**: the change includes a new check (typically a regression test reproducing the failure) that would catch the same problem next time, and it was run.

Completing evidence: the person request carrying the signal (or, for an owned trigger, the trigger provenance plus the person's review or merge of the fix) and the new check. The fix-to-check relation is a model judgement: does the check exercise the failure the signal shows?

Completion follows the [stage-dependent rule](../../reference/progression.md#stage-dependent-completion). A request inside the window whose check lands after it is credited to the window where the check finished.

## Exclusions

- **Generic bug requests without the signal** ("Fix the bug in payments").
- **Fixes without a new preventive check**, including fixes that only rerun existing tests.
- A check that does not exercise the failure in the signal (for example an unrelated test added in the same change).
- **An agent starting itself** on production data; only the person's request or a person/team-configured trigger supplies the intentional action.
- A **guided explanation** of an alert without supplying the signal and creating the preventive check.
- Dram's own analysis sessions.

## Evidence

- **Cite**, for a person request, the person-authored request carrying the signal (quoted exactly, redacted) and the new check with its run.
- **Cite**, for an owned trigger, the trigger provenance (configuration attributable to the person or team, and the run record carrying the signal), the new check with its run, and at least one attributable person-authored moment for that fix, such as the person's review or merge approval. Without a person-authored moment a triggered fix is neither recognized nor an opportunity.
- Opportunities cite the person's request that started the production fix, or, for an owned trigger, the trigger provenance and the person-authored prompt that accepted or merged the fix ([opportunities](../../reference/evidence.md#opportunities)).
- **Attribution**: for a triggered fix, the trigger configuration must be attributable to the person or their team. A trigger supplies the intentional action through that configuration; an agent starting itself does not.
- **Privacy**: production signals stay on the person's machine as case content ([privacy](../../reference/evidence.md#privacy)). This pack never fetches production logs, connects to error services or commits production credentials or real incident content. All fixtures are synthetic.
- **Evidence the pinned CLI does not supply**: whether text in a request is an actual production signal (signal provenance); fix-to-check judgement; trigger configuration and run provenance for headless fixes; whether a service is a production service.

## Progression

Default [stages](../../reference/progression.md#stages), with stage-dependent completion:

| Stage | For this pattern |
| --- | --- |
| Seen | One production fix started from a supplied signal whose change added a preventive check. |
| Forming | Such fixes in two distinct weeks of the last four, each credited to the week its check finished and was kept. |
| Established | At least [`most`](../../reference/parameters.md#most) of production fixes over the last four weeks. Fewer than four is not assessable, which is not a miss. |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is a person- or team-configured alert or error trigger that starts agent fix work automatically.

| Fact | For this pattern |
| --- | --- |
| In place | An error-tracker or alert trigger, attributable to the person or team, configured to start agent fix work during the window. |
| Applied | It fired on a production signal and started a fix session in the window. |
| Held | The fixes it started included a regression check that would catch the problem next time, and the problem did not recur on applicable later work. |
| Not holding | It fired, but fixes shipped without a preventive check, or the same production problem recurred after a fix it started. |
| Untested | A trigger in place that never fired in the window. |

## Opportunities and coaching

- **Opportunity**: a production fix that added no regression check, citing the person-authored request that started it, or, when an owned trigger started it, the trigger provenance and the person-authored prompt that accepted or merged the fix (scenario neg-9). Truncated or missing change evidence is insufficient, not an opportunity.
- **Coaching**: the [guide](guide.md) asks the person to use a real, redacted production error from their own work and to request a reproducing test before the fix. It never fetches production data or connects to services.
- `automate` advice (a configured trigger) is offered only after the [automation gate](../../reference/progression.md#automation-gate), and after Scope permissions for the unattended run ([safety prerequisites](../../reference/progression.md#safety-prerequisites)).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/learn-from-production.yaml`.

- **Looks for**: prompts that paste a production error, alert, stack trace or log excerpt and ask for a fix, whose answer edited source files with no test file written and no test run, and the same production error pasted again after an earlier fix. These fixes without a regression check are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a reproduce-first rule for an instruction file, or a command or skill (such as `/prod-fix`) that takes the redacted signal and runs reproduce, fail, fix, pass in that order. Each item is sent to the agent as a setup change, so a habit on its own is never proposed. A prompt rule keeps the pasted signal out of the item's own text.
- **Leaves out**: errors from the person's own local run, build or test suite; fixes whose calls wrote a test file and ran tests; prompts that only ask to explain an error; bug requests in words with no pasted signal; and unattended or subagent work, so fixes started by a trigger are not covered.
- **Signal**: usually `none`, so an item is closed by hand. `project` narrows it to one service. No signal counts "fixed without a regression check", so Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: whether pasted text came from production is judged from its wording (an error tracker, a production host, "in prod"); nothing verifies its provenance. Whether a check was added is judged from the reply or prompt saying a test was written, and from test commands; Edit and Write calls carry no file paths in HISTORY, not from what the test asserts or whether it exercises the failure. A paraphrased request cannot be told from a development bug, so the "give the agent the actual signal" half of the habit is not proposed. The history, including any pasted signal, goes only to the person's own agent CLI. Fixes started from a signal with a preventive check are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **A recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.
- **Production-signal provenance**: whether request text is an actual alert, error, log or SLO signal.
- **Change and check linkage**: the files changed by the fix, the new check, and its execution result.
- **Trigger and run evidence**: which headless fix sessions a configured alert or error trigger started, and whose trigger it was.
- **Production-service classification** of repositories or services.
- **A runnable block**: none in the pinned registry expresses the above; only `tool_call_matches` and `tool_call_sequence` run.

## Verify before relying on it

- On real history, items cite prompts carrying a pasted production signal, not errors from local tests, builds or type checks.
- No item is proposed for fixes whose calls wrote a test file and ran the tests, or where SETUP already has a reproduce-first rule or command that held.
- Item text names the kind of error without quoting the pasted signal.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- How is a "production service" identified?
  - evidence: The source applies the pattern to work on production services but gives no classification rule.
  - options: Person-declared repositories; repositories with deployment configuration; model judgement from the signal itself.
  - location: core/patterns/learn-from-production/definition.md / Applicable work
