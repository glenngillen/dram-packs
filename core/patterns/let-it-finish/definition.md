# Let It Finish

Source ID `let-it-finish`; pattern `glenngillen/let-it-finish`; Correcting course, rung 3. Say in advance which decisions the agent makes itself, so it stops only for the ones that need the person. Intended recognition: model judgement. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** The person divides the decisions ahead of time: small, easy-to-undo ones are the agent's, and named steps stay theirs.

**Why it matters.** An agent that asks about a file name waits until the person comes back, and a run of small questions makes it easier to wave through the one that mattered. It is the third rung of Correcting course: once the person has decided where the agent must stop ([Set Checkpoints](../set-checkpoints/definition.md)), they can say where it need not.

**What a recognition shows.** That the person said which decisions were the agent's, kept the hard-to-undo ones, and the agent went on without asking about a small one.

**Why the rules are drawn this way.**

- **Easy to undo is the dividing line.** A name or a file's place can be changed after the fact; a migration, deletion, payment or published release cannot. The pattern never counts a stop before one of those as unnecessary, because safety comes before autonomy ([autonomy and safety](../../reference/principles.md#autonomy-and-safety-advance-together)).
- **The person names what stays theirs.** "Just do everything" hands over decisions they may want back, so the split must be stated, not implied.
- **Checkpoints win.** Where this pattern and [Set Checkpoints](../set-checkpoints/definition.md) could both apply, the stop stands.
- **A bare "yes" is the problem, not the practice.** Approving a question the agent asked is not the person dividing decisions ([human intent only](../../reference/principles.md#human-intent-only)).
- **A question that changed the outcome was worth asking.** If the person answered with a choice or a correction, the stop did its job. Counting it would discourage useful questions ([false positives](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Permission prompts are out.** Approving commands in advance belongs to [Scope Permissions](../scope-permissions/definition.md); this pattern never touches them.
- **Forming and Established count divided work over weeks.** They try to capture "this is how they hand over work, not a one-off"; the numbers are [calibration points](../../reference/principles.md#thresholds-are-calibration-points).

**Where it comes from.** It is not in the original catalogue. Anthropic's guides for Opus 5.6 describe an agent that pauses over minor side effects, and an instruction that reduced this. The same guides say that instruction made the model follow some other instructions less often, so every rule here is narrow and says that other checkpoints win. The habit is not specific to one model.

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- Work in the person's **main session** in which the agent reached a **choice that is easy to undo**: a name, a file's place, one of two equal approaches, or going on to the next step of what was already asked.
- Steps that are **hard to undo** or that others see (a migration, deploy, deletion, payment, release, public API change) are never applicable work here. They belong to [Set Checkpoints](../set-checkpoints/definition.md).
- Subagents, sidechains and Dram's own analysis sessions do not count ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no such choice is **no applicable work**: nothing is reported.

## Recognition

**Seen** needs both of, in this order:

1. A **person-authored split**: the person says the agent decides easy-to-undo things itself, and names at least one step that still needs them ("pick the names yourself and note them; only stop before the migration").
2. The agent then **goes past at least one such choice** without asking.

Completing evidence: the person's split and the agent's next work past the choice. Whether the person later changed the choice is recorded separately and is not required.

## Exclusions

- **A bare approval** of a question the agent asked: it answers one question and divides nothing.
- **Blanket permission** ("do whatever you want", a permission-skipping mode, approving all commands): no step was kept.
- **Stops the person asked for**, including a plan they wanted to review.
- **Questions only the person can answer**, or that they answered with a choice, a fact or a correction.
- **Guided wording without the work**: writing the split during the guide does not complete Seen until the agent goes past a choice.

## Evidence

- **Cite** the person's split (an exact quote from a person prompt) and the agent's work past the choice, with timestamps.
- For the mechanism, cite the attributable instruction rule, which must have **existed and applied when the session ran** ([cross-session evidence](../../reference/evidence.md#cross-session-evidence)), and the choice it covered.
- **Truncated** records after the split leave the outcome unknown: insufficient, not a miss.
- **Evidence the pinned CLI does not supply**: classification of prompts as a split of decisions, whether a step is easy to undo, the end of a reply (where most questions are), and the instructions loaded in a past session.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One stated split, and the agent going past a small choice. |
| Forming | Such splits in at least two distinct weeks of the last four, with no reserved step taken without the person. |
| Established | At least 60% of applicable pieces of work, with at least four ([`most`](../../reference/parameters.md#most)), and no reserved step taken without the person. |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is an **instruction rule** that says which decisions are the agent's and lists the steps that still need the person, configured by the person or their team.

| Fact | For this pattern |
| --- | --- |
| In place | The attributable rule existed during the window. |
| Applied | A session in the window reached a choice the rule covers. |
| Held | The agent went past every covered choice without asking, and stopped before every reserved step. |
| Not holding | The agent still stopped for a covered choice, or went ahead with a reserved step. The second is the more serious failure: narrow or remove the rule. |
| Unused | In place, but no covered choice arose in the window. |

No block in the pinned build reads whether an instruction rule was loaded or followed, so nothing is bound in `pattern.yaml`.

## Opportunities and coaching

- **Opportunity**: the agent stopped to ask about something easy to undo that the request already covered, and the person only told it to go ahead. It cites the person's go-ahead ([opportunities](../../reference/evidence.md#opportunities)). A go-ahead for a hard-to-undo step is never one.
- **Coaching**: the [guide](guide.md) has the person list the steps that stay theirs first, then hand over the small decisions on a real task.
- `automate` advice (an instruction rule) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/let-it-finish.yaml`.

- **Looks for**: bare go-aheads after a reply that starts by asking about something easy to undo that the request already covered, and prompts saying the question was not needed. These are the [opportunity](#opportunities-and-coaching) above.
- **Proposes** ([kinds.yaml](kinds.yaml)): an instruction rule that divides the decisions and lists the steps that still need the person, or a command that applies the same rule to one task. A prompt rule forbids proposing that permission prompts be turned off or broadened, and requires the rule to say that existing checkpoints win.
- **Leaves out**: go-aheads for anything hard to undo, stops the person or SETUP asked for, questions the person answered with a choice or a fact, "continue" after a finished step, a limit or an error, and unattended or subagent work.
- **Signal**: `short-prompt` with a word count the cited go-aheads fit, narrowed to a project where possible. It falls when the agent stops asking, so Dram can confirm a fix, but it also counts other short prompts. `none` when a cited prompt is longer.
- **Narrower than the definition**: HISTORY holds only the start of each reply, so a question at the end of a long one is not seen, and many real cases are missed. Whether a step was easy to undo is judged from the prompt, the start of the reply and command names. A split the person stated is never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Split judgement**: classifying a person prompt as dividing decisions, with at least one step kept.
- **Risk classification**: evidence that a step is easy or hard to undo.
- **Full replies**: the end of a reply, where a question to the person usually is.
- **Historical instructions**: which rules a past session loaded.
- **A runnable recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.

## Verify before relying on it

- On real history, items cite go-aheads for names, file places and agreed next steps, never for a migration, deploy, deletion, release or payment.
- Every proposed rule lists the steps that still need the person and says that existing checkpoints and ask rules win.
- No item proposes a permission-skipping mode or a broader allow list.
- After a person adopts the rule, check that the agent still follows their other instructions.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
