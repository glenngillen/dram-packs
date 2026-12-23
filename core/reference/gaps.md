# Gaps

Every gap between what this pack is for, what its patterns need to observe, and what Dram lets a pack do, in one place. Checked against Dram 0.1.0, the pack's minimum release, on 2026-12-23; costs were measured on 2026-12-08 at `80ec856`. Each pattern's `definition.md` has its own detail (Detection, Missing capabilities); [readiness](readiness.md) lists where suggestions rest on weak evidence; [compatibility](compatibility.md) records the checks behind these claims.

Four layers, used throughout:

- **Intent**: what the framework is for ([principles](principles.md)).
- **Measure**: the facts a pattern's definition needs to judge it.
- **Possible**: what a pack can do at 0.1.0. Every pattern runs through Dram's `propose` block: a model reads SETUP and HISTORY with no tools and proposes setup changes, which Dram verifies.
- **Gap**: the difference, and the Dram change that would close it.

## Intent against what runs

| Intent | What we want to measure | Possible at 0.1.0 | Gap | Would close it |
| --- | --- | --- | --- | --- |
| Recognize what the person does well (Seen) | The person's act, quoted from their own prompt, inside the window | `propose` proposes changes; it never credits the person | **No pattern recognizes.** A person who already works this way sees nothing, or, for Prove it, gets the suggestion because of the very prompts the definition credits | A recognition mode for `propose`: an answer that names a pattern and stage, cites a prompt and quotes it exactly, with a verifier that rejects the whole recognition on a fabricated citation or changed quote |
| Show progress over time (Forming, Established) | Instances across weeks, each credited to the week its follow-through finished | Not judged for any pattern, code or model | No progression at all | Stage logic over stored recognitions, with completion windows |
| Credit a mechanism that holds (Continuous) | The mechanism in place at the time, applied in the window, and holding | Three mechanism blocks over configuration as it is **now**, for **code-checked** patterns only | Model patterns get no mechanism; nothing reads configuration as it was, or whether a hook ran or blocked | Mechanisms for model patterns; configuration history per session; hook and pre-commit run records |
| Point out missed moments (opportunities) | The missed moment, cited from person-authored evidence | An item needs 3 cited prompts across 2 sessions in 14 days; labels name only attended person prompts; a fabricated citation is dropped | Close for repeated problems; a single clear miss never qualifies, and an item is a setup change, not the moment itself | Per-pattern evidence bar (already configurable: `verify`), and an item type for a moment |
| Coach the next step | The pattern's own `next_step`, `advice`, guide and fix prompt | An item carries the model's title, problem and change, the pattern's `preview_note`, and the fix prompt "Make this change to my AI agent setup" | **A habit cannot be an item**, so each pattern proposes the setup change that carries it. The authored `next_step`, `advice`, `interrupt`, `fix_prompt` and guide are never shown with an item | A per-kind fix prompt, or none, so a habit item makes sense; show the pattern's copy and guide beside its items |
| Confirm a fix worked | The problem's rate falling after the change | Dram confirms by a structural signal's rate. 29 of 42 patterns offer one; several count the problem only approximately ([readiness](readiness.md#where-suggestions-rest-on-weak-evidence)) | 13 patterns can only be closed by hand: Brief it, Define done, Evidence, not claims, Isolate the run, Learn from production, Set the expectations yourself, Prove it, Check at the right cadence, Save it, Second opinion, Steer, don't stop, Test behaviour, Two at once | Signals over judged events (a correction, a reopened task), or a judged re-check after the change |
| Measure outcomes | Five outcome measures ([outcomes](outcomes.md)) | `reverted_within` and `repeat_correction` are declared; no CLI code uses them | None measured | Implement the outcome blocks |
| Keep safety ahead of autonomy | Safety patterns Seen before autonomy suggestions | Patterns cannot read each other's state; specs put safety rules in each prompt | Hands off, Fan out, Two at once and Sandbox autonomy cannot check their prerequisites | Cross-pattern state a pattern can read |
| Judge every case | Each case run by `dram pack eval` | Recorded model answers replayed through parse and verify | Tests Dram's verification, never the prompt. Fixtures cannot carry SETUP or command-only sessions | A live evaluation mode that calls the model on fixtures; SETUP in fixtures |
| Cost proportionate to value | A refresh that fits the budget | One call per pattern per account, on the most capable model by default ([cost](#cost)) | About $2.72 per pattern per refresh on one machine, against $5 per 30 days for added packs | A shared call for patterns that read the same input; data before the prompt so it can be cached; a pack-chosen model |
| No grades, local, untrusted packs contained | No grade words; nothing leaves the machine but the model call; packs sandboxed | Enforced: grade words rejected, model call with tools off, unverified label, trust opt-in | Grade words are matched as whole words, so "ranks" passes | Match inflections |

## What the judge can see

| Visible | Visible only in part | Collected by Dram but not given to packs | Not recorded by Dram |
| --- | --- | --- | --- |
| Prompt text (redacted, summarised when history is long); the start of each reply; per-prompt wait, spend, context size and model; flags (changes-files, skill runs, cache rebuild and cause, tool-error and declined counts, model switch, compaction); background work that sat finished; unattended jobs grouped by opening request; spend totals; SETUP as it is now | Shell commands as program and subcommand only (`git push`, `npm run`, `cat`); tools by name only (`Edit`, `Read`, `Task`, `ExitPlanMode`); `/clear` and compaction as episode breaks | Command arguments, flags and file paths; tool output; full replies; commits a session made and how many lines survive (`internal/tasks/git_acceptance.go`); paired-session handoff packets (#63); workflow correction tags; interruptions (recognised while parsing, then dropped) | Hook and pre-commit runs; CI runs and merges; permission mode and approvals; plan mode (beyond the tool name); configuration as it was per session; which instruction files a session loaded; worktree, clone, container or VM; who wrote a command, skill or subagent, and when; what launched an unattended run; pricing tier of a model for the judge; local secret locations |

## Facts the patterns need

| Fact | Status at 0.1.0 | Patterns that need it |
| --- | --- | --- |
| Command arguments, flags, file paths | Collected; HISTORY shows command heads and tool names only | Keep secrets out, Guard destructive commands, Back it up in CI, Set the expectations yourself, Learn from production, Script it, Point, don't paste, Plan first (files per change), Hand it off |
| Tool output and full replies | Collected; only the start of each reply is given | Prove it, Evidence, not claims, Make failures actionable, Define done, Test behaviour, Gate "done", Gate each step, Checks by default, Steer, don't stop |
| Git authorship, commits, survival | Commits and surviving lines computed at collection; not given | Set the expectations yourself, Keep it lean, Let the harness carry it, Schedule the clean-up, Back it up in CI, Second opinion |
| Hook and pre-commit run records | Not recorded | Checks by default, Make failures actionable, Gate "done", Gate each step, Check at the right cadence, Hand it off, Let the harness carry it |
| CI and pre-commit configuration | Read only by the `ci_runs` mechanism, for code patterns; not in SETUP | Back it up in CI, Gate each step, Gate "done" |
| CI runs and merge paths | Not recorded | Back it up in CI, Let the harness carry it, Test behaviour, Learn from production |
| Permission mode, approvals, ask decisions | Not recorded | Scope permissions, Guard destructive commands, Set checkpoints, Sandbox autonomy, Plan first, Hands off |
| Plan mode | Only an `ExitPlanMode` tool call by name | Plan first |
| Configuration as it was, effective settings per session | SETUP is current only, with no precedence | Give it instructions, Write it down, Keep it lean, Fix the harness, Reuse your harness, Checks by default, Keep secrets out, Guard destructive commands, Scope permissions, Clear between tasks, Plan first, Set the expectations yourself |
| Which instruction files a session loaded | Not recorded | Give it instructions, Write it down, Keep it lean, Checks by default, Point, don't paste |
| Provenance of commands, skills, subagents | Names and run counts only | Save it, Reuse your harness, Split it up, Right-size it, Second opinion, Hands off, Script it |
| Execution environment | Not recorded | Isolate the run, Two at once, Sandbox autonomy, Hands off |
| Session linkage: handoffs, resume or new, subagent intervals | Handoff packets internal; subagent sessions marked but not linked or timed for packs | Hand it off, Clear between tasks, Mind the cache, Split it up, Fan out, Two at once, Size it |
| Interruptions | Recognised while parsing, then dropped | Steer, don't stop |
| Launch provenance of unattended runs | Headless sessions grouped as jobs; what launched them is unknown | Schedule the clean-up, Hands off, Sandbox autonomy |
| Model pricing tier, usual model | The price catalog has a tier; the judge sees model ids only | Right-size it, Let the harness carry it, Check at the right cadence |
| Production-signal provenance | Pasted text only | Learn from production |
| Secret locations, local redaction findings | Not recorded | Keep secrets out |
| Task boundaries and classification (routine, risky, mechanical, side task) | Judged by the model from prompt text | Brief it, Define done, Size it, Clear between tasks, Script it, Right-size it, Split it up, Set checkpoints |

## Judgement and verification

- **No recognition mode.** `propose` answers only with recommendation items; see the first table.
- **Citations are dropped, not rejected.** An item survives a fabricated citation if the rest still clear the bar ([verification](verification.md)).
- **No quotes.** Items quote nothing, so no changed-quote rule applies; code-checked findings clear a mismatched quote and still count (#57).
- **Signals only in `propose`.** The 18 signals cannot drive `detection.code` or `applies_to`, so no pattern can combine a signal with a code check.
- **Grade words** are matched as whole words: "ranks" passes.

## Delivery

- **Fixed fix prompt**: every item is sent as "Make this change to my AI agent setup", which rules out habit items.
- **Pattern copy not shown**: only `preview_note` reaches an item. `summary`, `next_step`, `advice`, `interrupt`, `fix_prompt` and the guide do not. The generated-pattern report slots (`none_yet`, `empty`, `stale`, `cited`) are accepted by the schema and read by no code.
- **Guided sessions**: no host marks a guided session, so guide completion cannot be told apart.

## Cost

- **Model**: Claude accounts use `claude-opus-5-5` by default ("the most capable, since the call reads two weeks of history"; `defaultModels` in `propose.go`), priced at $4 per million input tokens and $20 per million output. Codex accounts use the model their `config.toml` sets. A pack cannot choose the model, only lower the effort; the person can set `agents.claude.recommend_model`.
- **Reservation**: each call is reserved at an estimate that budgets 24,000 output tokens ($0.48 on Opus) plus the whole input at the uncached price, and settled at what it cost. Budget gating uses the reservation.
- **Input**: for the main Claude account on this machine, about 98,000 input tokens before any session (SETUP and the history totals) and 159,000 with the sessions, so about $1.51 a call. Across four accounts, about $2.72 per pattern; 41 patterns, about $111 per refresh. The built-in recommendations pattern costs about the same as one of ours.
- **No reuse across patterns**: each call puts the pattern's prompt first and the shared SETUP and HISTORY after it, in a separate agent process, so 41 calls send the same 250,000 tokens 41 times. Putting the shared data first would let all but the first call read it from the prompt cache, at a twentieth of the input price on Opus.
- **Cheaper models and prompt order**, modelled from the same estimate (Dram's token counts, the catalog's prices, about 5,000 pattern-specific tokens per call, 24,000 output tokens reserved). "History first" assumes the shared SETUP and HISTORY come before the pattern's prompt and are read from the prompt cache by every call after the first in a refresh; Dram does not do this today, and its estimate and budget do not model caching. Each tier pairs a Claude model with a Codex model, across this machine's four accounts.

  | Per refresh, 41 patterns | Prompt first (today) | History first | One call per group, history first |
  | --- | --- | --- | --- |
  | Premium: Opus 5.5, `gpt-6.1-sol` | $121.60 | $66.26 | $15.02 |
  | Mid: Sonnet 5.5, `gpt-6.1-terra` | $60.80 | $33.13 | $7.51 |
  | Small: Haiku 5.5, `gpt-6-luna` | $10.13 | $4.87 | $1.13 |

  With caching, the 24,000-token output reservation becomes most of each call ($0.48 of about $0.55 on Opus), so the saving grows to about 72% if real answers use 6,000 output tokens. Haiku 5.5 charges five times its base rate above 100,000 input tokens, which the main account's 257,000 exceeds. Whether a small model judges these habits well enough is untested; Dram's verifier checks citations and counts, not judgement.
- **Budget**: added packs may spend `budget.added_percent` (25) of `budget.usd_30d` ($20 by default), and a paced refresh 7/30 of it in any 7 days. At default settings, one or two patterns are read a week.

## Evaluation

- Propose cases replay hand-written answers: they show what Dram keeps or rejects, never what the model would write.
- Fixtures cannot carry SETUP, so cases that turn on configuration (Give it instructions, Keep it lean, Reuse your harness) assume it in the answer.
- `command-only` sessions cannot be written into a fixture.
- No prompt has been run against real history.

## The asks, in order

1. **Make many patterns affordable**: put the shared SETUP and HISTORY before the pattern's prompt and cache it (about 46 to 72% less), let one call serve several patterns that read the same input (since 0.1.0 the built-in patterns share one, but added packs do not), let a pack choose a lighter model for a pattern, and reserve output nearer what answers use.
2. **Let a pattern suggest a habit**: a per-kind fix prompt, or none, and show the pattern's own copy and guide beside its items.
3. **Let a pattern credit the person**: a recognition mode for `propose` with a quote verifier that rejects a fabricated or changed citation, then stage logic and completion windows.
4. **Give the judge the facts Dram already collects**: command arguments and file paths, tool output, full replies, git survival, interruptions, paired-session packets.
5. **Record what it does not**: hook and pre-commit runs, permission mode and approvals, configuration as it was per session, instruction loading, execution environment, launch provenance, CI runs.
6. **Signals as checks** in `detection.code` and `applies_to`, and mechanisms for model patterns.
7. **Evaluation**: a live mode that calls the model on fixtures, and SETUP in fixtures.
8. **Smaller fixes**: inflected grade words; whole-item rejection on a fabricated citation.
