# Write it down

Source ID `write-it-down`; pattern `glenngillen/write-it-down`; Guides, rung 2. Turn a corrected convention into instructions instead of repeating it. Intended recognition: model judgement, with instruction-file diffs and later-session evidence. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec. Related: [Give it instructions](../give-it-instructions/definition.md) (the file exists and loads) and Fix the harness (broader, below).

## Intent

**What it's for.** When the person corrects a convention, they get it written into the agent's instructions instead of repeating it.

**Why it matters.** A correction made in a prompt lasts one session. Written into the instruction file, it reaches every later session, so the person stops repeating it and the agent stops guessing. Guides are how one correction becomes permanent ([groups](../../reference/principles.md#groups)); this pattern builds on [Give it instructions](../give-it-instructions/definition.md), and [Fix the harness](../fix-the-harness/definition.md) is its wider form.

**What a recognition shows.** That at the person's own request, a convention they corrected became a rule in an instruction file the agent loads.

**Why the rules are drawn this way.**

- **Corrections of a convention or preference, not one-off defects.** Only something that applies beyond the current change is worth carrying into later sessions. A window with no convention correction reports nothing ([applicable work](../../reference/principles.md#applicable-work)).
- **At the person's request.** The agent editing instruction files on its own initiative, or writing auto-memory for itself, is not the person building their harness ([human intent only](../../reference/principles.md#human-intent-only)).
- **A substantive, persisted addition.** "Remember this" with no file edit, or a typo fix, carries nothing into later sessions; the word "remember" or a `#` in a transcript is not proof ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Later stages need the rule kept and applied.** Seen credits the request and the edit promptly; Forming and Established count only rules that stayed in the file and were applied in later relevant work, following the recorded decision on stage-dependent completion ([follow-through](../../reference/principles.md#follow-through)).
- **Continuous is the rule holding.** Once the rule works, the person stops correcting, so the evidence becomes the rule applied and held ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)). Silence in unrelated sessions is not held, and an unused rule is untested.
- **The rule must have been loaded when the later session ran.** Today's file cannot show what a past session had ([evidence for everything](../../reference/principles.md#evidence-for-everything)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **correction of a convention or preference**: the person tells the agent how this project or this person does something ("we use tabs", "never run migrations locally", "use pnpm"). It applies beyond the current change.
- **Not applicable**: a correction of a one-off defect ("that variable name is misspelled", "the test on line 40 is wrong"). Fixing a bug is not a convention.
- Corrections are person prompts in main sessions. Tool results, hook output and compaction summaries are not person prompts ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no convention correction is **no applicable work**: nothing is reported.

## Recognition

**Seen** needs both, in order:

1. **The person's deliberate request** to persist the rule: asking the agent to record it ("We use tabs. Add that to CLAUDE.md"), a person-entered `#` memory entry (for example `# never run migrations locally`), or the person running `/init`.
2. **A substantive instruction-file addition** that followed: a rule actually written to an instruction file the agent loads (repository or user-level), stating the convention.

Completing evidence: the person's request or command, and the instruction edit (the diff adding the rule). A transcript containing the word "remember" or a `#` character is not proof; the persisted change is.

## Exclusions

- **Unprompted agent instruction edits**, for example the agent rewriting `CLAUDE.md` during a refactor without the person asking.
- **Typo-only or formatting-only edits** to an instruction file.
- **"Remember this" without a persisted change**: "Remember to use tabs" followed by no instruction-file edit.
- **One-off defect corrections**, even if written down.
- **Auto-memory the agent writes for itself** without the person's request.
- A **guided answer** that describes a convention without requesting or persisting it.

## Evidence

- **Cite** the person-authored request (quoted exactly) or the person's `#`/`/init` command, and the instruction-file edit with the added rule quoted.
- **Attribution**: the request must be a person prompt; the edit must follow it and be traceable to it. An edit with no attributable person request is not recognized.
- **Historical**: for held evidence, the rule must have existed in the instruction file and been loaded **when the later session ran**. Current configuration alone does not prove a past session had it.
- **Evidence the pinned CLI does not supply to a pattern**: person command provenance (Dram's history records slash commands such as `/init` per prompt, but only for recommendations, and has no record of `#` memory entries); instruction-file diffs linked to the request; classification of a correction as convention versus defect; which instruction files later sessions loaded; later corrections of the same convention.

## Progression

Default [stages](../../reference/progression.md#stages) with [stage-dependent completion](../../reference/progression.md#stage-dependent-completion):

| Stage | For this pattern |
| --- | --- |
| Seen | The person's request plus the substantive addition, inside the window. |
| Forming, Established | Instances whose rule was **kept** in the instruction file (not reverted) and applied in later relevant work; credited to the week that follow-through finished. Established uses [`most`](../../reference/parameters.md#most) of convention corrections. |
| Continuous | The [mechanism](#mechanism) below in place, applied and held. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is the persisted rule itself: an instruction the agent loads that carries the convention into later sessions without the person.

| Fact | For this pattern |
| --- | --- |
| In place | The rule exists in an instruction file attributable to the person (or their team), during the window. |
| Applied | A later session did work the rule covers and loaded the file containing it. |
| Held | In that later relevant work the agent followed the rule and the person did not correct the same convention again. |
| Not holding | The person corrected the same convention again in relevant work while the rule was in place and loaded. |
| Untested | The rule is in place but no later session did relevant work. An unused rule is in place but untested, not held. |

**Mere absence of later activity is not proof** that the rule held. Silence in unrelated sessions is not a before/after comparison ([mechanisms](../../reference/evidence.md#mechanisms-in-place-applied-held)).

## Opportunities and coaching

- **Opportunity**: the **same convention corrected in two sessions** with no persisted rule, **or** the same convention corrected again in relevant work while the persisted rule was in place and loaded (not holding). A missing rule and a rule that did not hold are distinct findings. Missing historical loading evidence is insufficient, not an opportunity. It cites the person's second correcting prompt ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) asks what the person keeps correcting and has them request a persistent instruction.
- The outcome to watch is **Corrections** ([outcomes](../../reference/outcomes.md)); no improvement is claimed without observed data.
- **Fix the harness is broader**: it requires a prior recurring correction and demonstrated prevention, and may use checks or gates as well as instructions. A Write it down recognition does not automatically earn Fix the harness.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/write-it-down.yaml`.

- **Looks for**: the same convention corrected in two or more sessions with no rule for it in SETUP; "remember this" requests whose answer edited no instruction file; and conventions SETUP already states that the person still corrected (not holding). It cites the prompts whose answer broke the convention when a command shows the breach, otherwise the correcting prompts: the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a rule for the project's or user-level instruction file, quoted; a hook that blocks the breach of a rule SETUP already has; or a command that writes a stated convention into the instruction file. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: corrections of one-off defects, conventions corrected in one session only or not corrected again, instruction edits the agent made on its own initiative, and unattended or subagent work.
- **Signal**: `shell` or `tool` with the command the agent ran in breach, when the convention is about a command: it counts the breaches and should fall once the rule is in place, so Dram can confirm the fix by a falling rate. A convention seen only in the person's words has no structural test, so `none`, and the item is closed by hand.
- **Narrower than the definition**: SETUP is the instruction files when Dram runs, with no history or diffs, and nothing shows which files a session loaded: a rule added after the cited corrections looks as if it was there, so "not holding" cannot be told from "added since". `#` memory entries are not in HISTORY, and matching corrections to the same convention is the model's judgement from prompt text. Persisted rules are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Person command provenance**: whether a `#` memory entry, `/init` or request was typed by the person. Slash-command runs are already recorded (see below); `#` entries are not.
- **Instruction diffs**: the content added to an instruction file, linked to the request that caused it.
- **Correction recognition**: a judged classification of a person prompt as a convention correction, and matching of later corrections to the same convention.
- **Historical instruction loading** in later sessions, and the rule's presence at that time.
- **A recognition judge**: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person.

## Verify before relying on it

- On real history, items cite corrections of one convention across sessions (or the prompts that broke it), not one-off defect fixes or different conventions grouped together.
- With a `shell` or `tool` signal, the signal matches the agent's breach in the cited prompts, never the corrected command it ran afterwards.
- No new-rule item is proposed for a convention SETUP already states; there the change is an enforcing hook, given in full.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- How is a later correction matched to "the same convention" for not-holding and for the two-session coaching trigger?
  - evidence: The source requires the specific rule to hold without renewed correction, but defines no matching rule between differently worded corrections.
  - options: Model judgement citing both corrections and the rule; exact rule-text matching (too strict).
  - location: core/patterns/write-it-down/definition.md / Mechanism
