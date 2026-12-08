# Hand it off

Source ID `hand-it-off`; pattern `glenngillen/hand-it-off`; Context, rung 2. Carry decisions from a long session into a genuinely fresh one. Intended recognition: paired-session model judgement plus mechanism checks. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The person carries what matters out of a long session into a fresh one, instead of continuing or compacting.

**Why it matters.** A long conversation fills the agent's context, and compaction can drop earlier decisions. A short written handoff keeps what matters: what was decided, where the work stands and what comes next. A fresh session that starts from it has the decisions without the noise, which keeps the agent sharp and cheap.

**What a recognition shows.** That a long session's state was written down at the person's request or by their own harness, and a genuinely fresh session then actually started from it.

**Why the rules are drawn this way.**

- **Only long sessions are applicable.** A handoff is worth it when the context has grown enough to degrade. More than 150,000 tokens, or any compaction, tries to capture "the session got long enough to lose focus or drop decisions"; it comes from a recorded decision and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Unknown context size is insufficient, not short ([missing is not low](../../reference/principles.md#missing-is-not-low)).
- **The next session must be genuinely fresh, confirmed by the record.** Resume, continue and compaction keep or shrink the same long context, which is exactly what the pattern replaces. An unconfirmed fresh or resumed flag is not enough to recognize ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **The handoff is the person's.** It was written at their request or by a hook or command they own; a handoff an agent workflow wrote unasked is not their act ([human intent only](../../reference/principles.md#human-intent-only)).
- **The fresh session's first prompt must use it.** Writing a handoff carries nothing until a session starts from it, so the fresh use is the completing evidence. A first prompt naming an unrelated file, or a handoff never used, is not a recognition: a filename match would accept both.
- **Same repository, within 24 hours.** The pairing tries to capture "the next session is picking up the same work". The 24-hour window is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). If retention removed the earlier session, the pair is unassessable, not a miss ([missing is not low](../../reference/principles.md#missing-is-not-low)).
- **Forming and Established need the fresh session to continue from the handoff.** Seen credits the first use; later stages count only instances where the agent acted on the handoff's decisions rather than re-deriving them, credited to the week that finished, per a recorded decision ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous is an owned PreCompact or Stop hook, or saved command, that writes the handoff.** It makes the handoff happen without remembering; it holds when the next fresh session starts from what it wrote, and a hook that writes handoffs nobody uses is a not-holding finding ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **long session**: [`long_session`](../../reference/parameters.md#long_session), meaning context over [`large_context_tokens`](../../reference/parameters.md#large_context_tokens) (strictly more than 150,000 tokens) **or** any compaction. Exactly 150,000 tokens with no compaction is not long.
- Only the person's **main sessions** count; subagents, sidechains and Dram's analysis sessions do not.
- Unknown context size with no compaction record is **insufficient**, not "short" and not a miss.

## Recognition

**Seen**: a cross-session pairing, per [`handoff_pairing`](../../reference/parameters.md#handoff_pairing):

1. The **previous main session in the same repository** was long, and it **wrote a handoff** (a file such as `NOTES.md` or `HANDOFF.md`, or a state summary in its output) at the person's request or through the person's owned hook or command.
2. A **genuinely fresh** main session in the same repository began **within 24 hours** after that session ended.
3. The fresh session's **first person prompt** references that handoff (for example "Read NOTES.md and continue") or pastes its state summary, and the session uses it.

Completing evidence: the prior session's handoff-writing event and the fresh session's first person prompt. The source proposes pairing the prior session's last three turns with the new session's first two as the judged evidence.

"Genuinely fresh" means a new session, confirmed by the session record. **Resume** or **continue** (for example `claude --continue`) is not fresh: it reloads the long context. An unconfirmed fresh/resumed flag is insufficient for recognition.

The 24-hour window is elapsed time from the prior session's end, not calendar days: a fresh session the next morning, 15 hours later, is inside it.

## Exclusions

- **Resume or continue** of the long session.
- **Compaction alone**: it shrinks the same session; it is not a handoff to a fresh one.
- **Unrelated named files**: a fresh session that mentions a file the prior session wrote but starts an unrelated task.
- **A handoff never used**: written but no fresh session started from it (including a guided handoff with no fresh use).
- A pairing across different repositories, or with a prior session that ended more than 24 hours before.
- A handoff written by an agent workflow nobody asked for, unless it came from the person's owned hook or command.

## Evidence

- **Cite** the handoff-writing event (the person's request or the owned hook's run, and the written content) and the fresh session's first person prompt (exact quotation).
- **Attribution**: the request or the hook/command must be the person's or their team's. The first prompt of the fresh session is the person-authored citation.
- **Cross-session**: see [cross-session evidence](../../reference/evidence.md#cross-session-evidence). If privacy or retention removed the prior session, the relationship is **unassessable**, not a miss.
- **Evidence the pinned CLI does not supply**: paired-session evidence across sessions in a repository with end and start times; fresh-versus-resumed provenance; which file a session wrote and which file a later session read; hook execution records and their configuration history. Existing recommendation context signals are related inputs, not the complete recognizer.

## Progression

Default [stages](../../reference/progression.md#stages) apply, with [stage-dependent completion](../../reference/progression.md#stage-dependent-completion):

| Stage | For this pattern |
| --- | --- |
| Seen | One qualifying fresh session whose first prompt used the prior session's handoff. |
| Forming, Established | Instances whose follow-through finished: the fresh session continued the work from the handoff (the agent acted on its decisions rather than re-deriving them). Credited to the week that finished. Established uses [`most`](../../reference/parameters.md#most) of applicable long sessions followed by more work in the same repository. |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

Writing a handoff is not by itself an instance: the fresh use completes it. A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is an owned **PreCompact or Stop hook, or a saved command**, that writes a handoff when a session gets long or ends.

| Fact | For this pattern |
| --- | --- |
| In place | The hook or command existed in the person's or team's configuration during the window. |
| Applied | It ran on a long session (the hook fired, or the person invoked the command) and wrote a handoff. |
| Held | The next fresh session in the same repository, within the pairing window, started from that handoff. |
| Not holding | It ran, but the next session resumed the long one or started without the handoff. |
| Untested | In place, but no long session occurred, or it never fired. |

The source's mechanism example: a PreCompact hook writes `HANDOFF.md`, and the next session's first prompt reads it.

## Opportunities and coaching

- **Opportunity**: a long or compacted session that **lost an earlier decision** (the agent contradicted or re-asked something decided before compaction), or that was resumed instead of handed off. It cites a person-authored moment, such as the prompt correcting the lost decision or the prompt resuming the session ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) asks the person to request a handoff, then start a fresh session from it.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/hand-it-off.yaml`.

- **Looks for**: a long session on one piece of work (prompts sent with a large context, or compacted) where the agent lost an earlier decision and the person had to restate it, or where the person carried the long session on ("continue") and then repeated a decision. These restating prompts are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a command or skill that writes a handoff file and tells the person to start a fresh session from it, a PreCompact hook that writes or updates it before compaction, or an instruction rule that offers a handoff when the context grows long.
- **Leaves out**: sessions that never grew long, prompts with no context size shown and no compaction before them, long sessions followed by unrelated work (that is Clear between tasks), work that already went on from a handoff the person asked for, and unattended or subagent work.
- **Signal**: `context` (default floor 150,000 tokens) when each cited prompt was sent with a large context: after the change, the work goes on in fresh sessions with small ones, so Dram can confirm a fix by a falling rate. `compaction` when each cited prompt was compacted. Effect `shrinks-context`.
- **Narrower than the definition**: the model sees no file reads or writes beyond tool names, so it cannot link a handoff one session wrote to the next session's first prompt, and HISTORY does not say whether a session was new or resumed beyond the prompt text ("continue"). Lost decisions are judged from the person's restatements. Handoffs that were used are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Paired-session evidence**: the previous main session in the same repository, its end time and last turns, with the next session's start time and first turns.
- **Fresh-session provenance**: whether a session was new, resumed or continued, as a confirmed fact.
- **Context and compaction facts as a detection input**, to apply `long_session`. Dram already computes both (see [Detection](#detection)); a pattern cannot use them yet.
- **File write/read linkage** across sessions: the handoff the first session wrote and the second session read.
- **Hook execution records** (PreCompact, Stop) and command invocations, with configuration history and attribution.
- **Judge execution and verification** of pack-authored judgement; only `tool_call_matches` and `tool_call_sequence` run in the pinned build.

## Verify before relying on it

- On real history, items cite prompts in long or compacted sessions that restate a decision the agent lost, or carry a long session on, never ordinary follow-up prompts in a short session.
- No item is proposed where the work already went on from a handoff the person asked for, or where the next task was unrelated.
- `context` is named only when every cited prompt was sent above the floor, and `compaction` only when every cited prompt was compacted.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
