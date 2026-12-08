# Clear between tasks

Source ID `clear-between-tasks`; pattern `glenngillen/clear-between-tasks`; Context, rung 1. Reset working memory when changing to unrelated work. Intended recognition: model judgement anchored on a genuine clear event. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The person clears context when switching to unrelated work, so the new task doesn't carry the old one.

**Why it matters.** Everything earlier in a session stays in the agent's context. When the next task is unrelated, that history is noise: it costs tokens and can pull the agent towards decisions that belonged to the old task. Keeping working memory relevant keeps the agent sharp and cheap.

**What a recognition shows.** That the person deliberately reset the agent's working memory at a real switch of task, after enough work on the old task for its context to matter.

**Why the rules are drawn this way.**

- **A genuine `/clear` by the person.** Compaction summarizes the old task into the context rather than removing it, and resume or continue brings it back, so neither does what the pattern is for. Opening a new session is excluded from Seen by the original spec; reason not recorded. It does count as the mechanism holding, because there it is the person's own rule being followed. A clear by the agent or by software is not the person's act ([human intent only](../../reference/principles.md#human-intent-only)).
- **Only after substantial work.** An early clear leaves little old context to carry, so it is not the moment the pattern is about. Six person prompts tries to capture "enough work on the old task that its context would weigh on the new one"; it comes from a recorded decision and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Only the person's prompts count, because tool output, hook output and compaction summaries are not the person working.
- **The next prompt must start unrelated work.** A clear followed by more of the same task is not a switch, and the intent is about switching. Whether two tasks are related is a judgement, so a model makes it and must cite the prompts on either side ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)).
- **Forming and Established need the new task to proceed from the cleared context.** Seen credits the clear promptly; later stages count only clears whose new task went ahead without being steered back to the old one, credited to the week that finished, per a recorded decision ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous is an owned rule or command that scopes sessions to one task.** Remembering to clear every time is Established; a rule the agent follows makes it hold without remembering ([stages](../../reference/principles.md#stages)). Once it is in place, a switch that started from a clean context is credit, and one that started on top of the old context is a not-holding finding ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **A session that stays on one task reports nothing.** Someone whose sessions rarely change task isn't marked down ([applicable work](../../reference/principles.md#applicable-work)).
- **A guided discussion earns nothing on its own.** Only a real clear followed by real unrelated work counts ([guided sessions reach Seen only](../../reference/principles.md#guided-sessions-reach-seen-only)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **main session that moves to unrelated work after substantial work** on an earlier task. Substantial work is [`substantial_work_prompts`](../../reference/parameters.md#substantial_work_prompts): at least six of the person's prompts on the prior task (inclusive). Five prompts are not substantial; six are.
- Person prompts exclude tool results, hook output, command output and compaction summaries ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)). Subagent turns never count.
- A session that stays on one task, or a switch after fewer than six prompts, is **no applicable work** for this pattern: nothing is reported, not a miss.

## Recognition

**Seen**: in one main session, after at least six person prompts on a task,

1. the person ran **`/clear`** (a genuine clear event in the session record), and
2. the person's **next prompt started unrelated work**: a different problem, not a continuation, sub-step or follow-up of the prior task.

Completing evidence: the clear record and the next person prompt, both inside the window. Relatedness is a model judgement ([judge](judge.md)); it must cite the prompts it relies on.

Four different events are kept apart:

| Event | Counts as the Seen clear? |
| --- | --- |
| `/clear` run by the person | Yes, when the other conditions hold. |
| **Compaction** (manual or automatic) | No. It summarizes the old task into the context rather than removing it. |
| **Resume** or continue of an earlier session | No. It brings the earlier context back. |
| **Opening a genuinely fresh session** | No for Seen: it is not a clear inside a session. It is relevant only to the [mechanism](#mechanism), where an owned rule may start new tasks in fresh sessions. |

## Exclusions

- **Early clears**: `/clear` after fewer than six person prompts on the prior task (for example after two).
- **Clear followed by the same task**: the next prompt continues the same ticket, file or bug.
- **Compaction**, **resume/continue**, and simply **opening a new session**, as above.
- A clear run by the agent or by software acting on its own behalf, not by the person.
- A guided discussion about clearing with no clear followed by unrelated work.

## Evidence

- **Cite** the `/clear` record and the person's next prompt (exact quotation). Cite at least one prior-task prompt to show the earlier task and its length.
- **Attribution**: the clear and the next prompt are the person's. For Continuous, the scoping rule or command must be the person's or their team's, and must have existed when the session ran.
- **Evidence the pinned CLI does not supply to a pattern**: clear events distinguished from resume and new-session creation (Dram's history marks `/clear` and compaction, but only for its recommendation block); person-prompt counts per task segment; a task-relatedness judgement over the prompts on either side of the clear; historical instruction or command configuration and evidence that sessions followed it. Existing `/clear` summaries alone do not establish the definition.

## Progression

Default [stages](../../reference/progression.md#stages) apply, with [stage-dependent completion](../../reference/progression.md#stage-dependent-completion):

| Stage | For this pattern |
| --- | --- |
| Seen | One qualifying clear followed by an unrelated person prompt. |
| Forming, Established | Qualifying clears whose follow-through finished: the unrelated task actually proceeded from the cleared context (the agent worked on it without being steered back to the old task). Credited to the week that follow-through finished. Established uses [`most`](../../reference/parameters.md#most) of applicable task switches. |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is a **command or instruction rule the person owns that scopes each session to one task** (for example an instruction to start unrelated work from a clean context, or a saved command that writes a short summary and asks the person to clear).

| Fact | For this pattern |
| --- | --- |
| In place | The rule or command existed, attributable to the person or their team, during the window. |
| Applied | A session reached an unrelated task switch after substantial work while the rule was loaded or the command was run. |
| Held | That switch started from a cleared or genuinely fresh context, as the rule asks. Here a fresh session **does** count, because it is the rule being followed, not the Seen act. |
| Not holding | With the rule in place and applied, an unrelated task still started on top of the earlier task's context. |
| Untested | The rule in place with no applicable task switch in the window. |

## Opportunities and coaching

- **Opportunity**: an unrelated task that inherited a large prior context: at least six person prompts on one task, then a person prompt starting unrelated work without a clear. It cites that person prompt ([opportunities](../../reference/evidence.md#opportunities)), with the problem where recorded (for example, the agent applied the old task's decision to the new one).
- **Coaching**: the [guide](guide.md) asks the person to clear before their next real switch of task.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/clear-between-tasks.yaml`.

- **Looks for**: at least six of the person's prompts on one task, then a prompt starting unrelated work in the same episode with no `/clear` between, sent with a large context, especially where the agent carried the old task's files or decisions into the new one. The switching prompt is the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): an instruction rule that has the agent notice a switch to unrelated work, summarize anything the new task needs and suggest `/clear`, or a command or skill the person runs at the end of a task that does the same and stops.
- **Leaves out**: switches after fewer than six prompts, continuations of the same task, new episodes after `/clear` and first prompts of new sessions, prompts with no context size shown (unless the agent visibly carried the old task over), and unattended or subagent work.
- **Signal**: `context` (default floor 150,000 tokens) when the cited switching prompts were each sent with a large context, and `compaction` when each was compacted. These count large contexts rather than switches as such: a long same-task session matches too, so a falling rate confirms the fix only loosely. `none` when context size is not shown.
- **Narrower than the definition**: the model judges task relatedness and the six-prompt stretch from prompt text, and sees `/clear` only as an episode break. Clears are never credited: Seen, Forming, Established and Continuous are not reported. The definition's rule about opening a new session for the mechanism cannot be checked, since SETUP is current only.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Clear-event records usable by a pattern**, distinct from compaction, resume/continue and new-session creation, attributed to the person. Dram already splits sessions at `/clear` and compaction (see [Detection](#detection)), but not for detection.
- **Person-prompt counting per task segment**, excluding tool results, hook output and compaction summaries.
- **Task-relatedness judgement** across the clear, with cited prompts, executed by the CLI's verifier.
- **Historical configuration** of instruction rules and commands, and evidence that a session followed them.
- **A runnable block**: only `tool_call_matches` and `tool_call_sequence` run in the pinned build; neither sees slash-command clears or relatedness.

## Verify before relying on it

- On real history, items cite prompts that start genuinely unrelated work after a long stretch on another task, never a next step of the same task.
- No item cites a prompt that opens a new episode after `/clear` or opens a new session.
- `context` is named only when every cited prompt was sent above the floor; a long same-task session belongs to Hand it off, not here.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- How broad must "unrelated" be: is a different bug in the same file unrelated work?
  - evidence: The source examples (ticket to export bug, CSS to date bug) are clearly different problems; the spec gives no rule for near-neighbours.
  - options: Treat a different problem statement as unrelated regardless of files; require a different area of the codebase; leave it to the judge with cited prompts.
  - location: core/patterns/clear-between-tasks/definition.md / Recognition
