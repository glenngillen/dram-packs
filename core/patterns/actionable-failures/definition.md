# Make failures actionable

Source ID `actionable-failures`; pattern `glenngillen/actionable-failures`; Checking the work, rung 4. Feed failures back with enough detail for the agent to fix the problem. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The person's checks report failures in a way the agent can act on: the failing rule, where, and how to fix it, fed straight back to the agent.

**Why it matters.** An agent can only fix what it can see. A failure that reaches it with the rule, the place and the expected fix gets fixed in one step; a bare "lint failed", or output written somewhere the agent never reads, leads to repeated attempts.

**What a recognition shows.** That a check the person or their team configured failed during agent work, its output reached the agent with enough detail to act on, and the agent fixed the named problem in its next step.

**Why the rules are drawn this way.**

- **The feedback path must be owned.** A linter the agent chose to run on its own is not the person's harness ([human intent only](../../reference/principles.md#human-intent-only)). Whether a hook is configured and returns its output is a fact, so code checks it ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)).
- **The agent must visibly receive the failure.** Output in the person's terminal, CI or a log elsewhere cannot be acted on by the agent, which is the whole point of feeding it back.
- **The output must say what to do.** The rule, the location or the expected fix. A bare exit code or "lint failed" is the problem the pattern coaches on, not a recognition. Formatter-only hooks feed nothing back.
- **A linked fix in the agent's next step.** The fix is what shows the feedback was actionable. Any edit after an error is not enough: it must touch what the failure named. The source alternates between "next step" and "next turn", and no wider window is invented that would let a delayed, unrelated fix count ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)). Failures fed back and ignored are excluded.
- **A quiet hook proves nothing.** Configured with no failure in the window is untested, never held ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **Later stages credit the week the fix finished.** Forming counts instances by the week the fix finished, per the recorded completion decision ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous is hooks or lint rules with fix guidance, holding.** It holds when the agent fixes the named problem in its next step; feedback it never received, too vague to act on, or ignored is a not-holding finding ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **A guided setup reaches Seen only with a real failure and fix.** Configuring the hook is not the pattern working ([guided sessions reach Seen only](../../reference/principles.md#guided-sessions-reach-seen-only)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **repository with agent-run hooks or checks**: hooks, lint rules or checks that run during the agent's work in the person's sessions (for example a post-edit hook, a pre-commit check run by the agent, or a lint command the harness runs).
- Applicable moments are **failures of those checks during agent work** in the person's main sessions ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no such repository, or no check failing during agent work, is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** requires all three, in order:

1. **An owned feedback path**: a hook or check the person or their team configured (repository or user-level settings, lint configuration or check scripts they maintain) that returns its failure output to the agent.
2. **Feedback the agent visibly received**: the failure output appears in the agent's context (for example as hook feedback or a tool result) and says what is wrong in enough detail to act on: the rule, the location, or the expected fix (for example "use the shared Button, see components/Button").
3. **A linked fix in the agent's next step**: the agent's next action changes the code to resolve the problem the failure named (for example replacing the ad hoc button with the shared `Button`).

Completing evidence: the attributable hook configuration, the fed-back failure as the agent received it, and the fixing change.

**Linking a fix** needs a reliable relationship between the named problem and the edit: the edit touches what the failure named and the re-run passes or no longer reports it. Any edit after an error is not enough. **Next step versus next turn**: the source wording alternates between "next step" and "next turn". The fix must be the agent's immediate response to that failure; no wider window is invented that would let a delayed, unrelated fix count (see [open questions](#open-questions)).

## Exclusions

- **Failure output the agent never saw**: a pre-commit failure in the person's terminal, CI output, or a hook that only writes logs elsewhere. Logs the agent does not receive cannot establish agent-visible feedback.
- **Failures fed back and ignored**: the agent continued without addressing them, or the person told it to skip them.
- **Uninformative output** the agent could only guess from ("lint failed", an exit code alone): that is the coaching trigger, not recognition.
- **Agent-initiated checks with no owned configuration**: the agent spontaneously running a linter it chose is not the person's harness.
- **Guided hook setup with no real failure and fix**: configuring the hook during the guide earns nothing until a real failure is fed back and fixed.
- **Formatter-only hooks** that silently rewrite files feed no failure back; they are not this pattern.

## Evidence

- **Cite** the hook or check configuration (attributable to the person or team), the failure output as delivered to the agent (quoted exactly), and the agent's next action that fixed it. At least one person-authored citation is required ([attribution](../../reference/evidence.md#attribution-and-citations)): the person's prompt that started the work, or their configuration where the evidence contract allows configuration to supply attribution.
- **Historical**: the configuration must have existed and applied when the session ran. Current settings alone cannot prove a past session's hook behaviour.
- **Command matching is not evidence**: a tool call named `eslint` is not proof the agent received actionable output or fixed what it named.
- **Evidence the pinned CLI does not supply**: hook execution records with status and output; whether that output was delivered into the agent's context; hook configuration history and attribution; a link between a named failure and the fixing edit.

## Progression

Uses the default [stages](../../reference/progression.md#stages) and [stage-dependent completion](../../reference/progression.md#stage-dependent-completion):

| Stage | For this pattern |
| --- | --- |
| Seen | One owned hook failure fed back and fixed in the agent's next step. |
| Forming | Such instances in at least two distinct weeks of the last four, each credited to the week its fix finished. |
| Established | Fed-back, fixed failures in at least 60% of applicable failures with at least four applicable cases ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided setup establishes Seen only, and only with a real failure and fix ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is hooks or lint rules with actionable fix guidance that return failures to the agent.

| Fact | For this pattern |
| --- | --- |
| In place | The owned hook or lint configuration existed during the window and is set to return failure output to the agent. |
| Applied | A check actually failed during agent work and its output was delivered to the agent. |
| Held | The agent fixed the named problem in its next step. |
| Not holding | The check failed during agent work but the agent did not receive the output; or received output too vague to act on and repeated the failing attempt; or received actionable feedback and ignored it or did not resolve the named problem in its next qualifying response (step or turn: see [open questions](#open-questions)), as in scenario `neg-2`. |
| Untested | Configured, but no failure occurred during agent work in the window. A quiet hook proves nothing. |

## Opportunities and coaching

- **Opportunity**: in an applicable repository, the agent made repeated attempts at the same failure because the error was uninformative or never reached it, or the failure reached it with actionable detail and the agent ignored it. It cites a person-authored moment, such as the prompt that started the work or the person's message pointing out the repeated failure ([opportunities](../../reference/evidence.md#opportunities)). Repeated attempts visible only in agent output, with no person-authored moment, are not reported.
- **Coaching**: the [guide](guide.md) has the person pick a real, frequently failing check and wire actionable feedback into their harness.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/actionable-failures.yaml`.

- **Looks for**: the same check command failing in consecutive prompts while the agent tries different fixes and its replies say the failure gave no detail, and the person supplying the rule the failure should have named, or reporting a failure the agent never saw. These repeated attempts are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a PostToolUse hook that runs the check and returns its full output to the agent, a change to the check script so failures print the rule, file, line and fix, or an instruction rule naming the fix for a failure that keeps recurring. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: failures fixed in the agent's next step, failures the person said to skip, commands that are not checks, formatters, retries inside one answer with no prompt from the person about them, and unattended or subagent work.
- **Signal**: `redo` with the failing check command (used in `pos-101`) counts reruns of the same check in nearby prompts and should fall once failures carry their fix; it also counts deliberate reruns after a real fix, so the rate is approximate. `tool-error` with the command fits when each cited prompt holds a failed run. `none` fits when the evidence is the person reporting failures the agent never saw.
- **Narrower than the definition**: HISTORY holds no tool output and no hook runs, so the model never reads the failure message: that it was uninformative is inferred from the agent's reply start and from the person supplying the detail. A hook that fed back a failure the agent then fixed leaves no trace, and no fix is linked to the failure it named. Fed-back, fixed failures are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Hook execution records**: which hook or check ran, its status and output, per session.
- **Feedback delivery**: whether the output entered the agent's context (versus a terminal or a log file).
- **Configuration attribution and history**: the hook configuration in effect when the session ran, and whose it is.
- **Fix linkage**: a deterministic relationship between the problem a failure named and the agent's next change, including a passing re-run.
- **Next-step boundary**: a defined boundary for "next step" (see [open questions](#open-questions)).
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite prompts where the same check failed again, or where the person supplied the detail or reported a failure the agent never saw; never a failure fixed in the next step.
- A `redo` or `tool-error` signal names the check command as the history shows it, and matches every cited prompt.
- No hook item is proposed where SETUP already has a hook returning that check's output; the item then targets the check's messages instead.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- Is the fix window the agent's next step (its next tool action) or its next turn?
  - evidence: The source alternates "next step" and "next turn"; both examples have the fix immediately follow the feedback, and the spec forbids a window that lets a delayed unrelated fix count.
  - options: The agent's next tool action after the feedback; the remainder of the agent's turn in which the feedback arrived; the next turn, requiring the edit to address the named problem.
  - location: core/patterns/actionable-failures/definition.md / Recognition
- What deterministic relationship proves an edit fixes the named failure?
  - evidence: The spec requires a reliable relationship, not any edit after an error; the fixture shape has no link between a failure and an edit.
  - options: Edit touches the named file or symbol and the re-run passes; re-run no longer reports the named rule; model judgement with cited failure and diff.
  - location: core/patterns/actionable-failures/definition.md / Recognition
