# Draft patterns

These 36 patterns are fully authored: definition, coaching copy (`text.yaml`), guide, judge prompt where model-judged, and evaluation scenarios. They are **not part of the `glenngillen/core` pack**, and `dram.yaml` does not offer them.

## Why they are here

From Dram revision `dd4ca25`, the loader refuses any pattern that names neither `detection.code` nor `detection.model`, even one with `enabled: false`. These patterns named no block on purpose. Binding one that cannot express the definition would quietly swap in a weaker definition, for example a command match standing in for "the person reviewed the plan". So they moved here, outside the packaged tree. The five patterns that a block can honestly name stay in [`core/`](../core); see [compatibility](../core/reference/compatibility.md#shipped-and-draft-patterns).

Each draft's own files still record the assessment against `bdea6f6` (2026-11-27). A note added at the end of each draft's "Missing capabilities" section corrects one thing: Dram already computes more than those sections said, but only for its recommendation block, so a pattern cannot use it.

## What Dram already computes

Dram's history records, per prompt or per session: the person's prompt text (redacted, summarised when long) and the start of each reply; whether files changed; tool and shell command names; failed and declined tool calls; request size in tokens; compaction and `/clear`; cache rebuilds and their cause; the model and model switches; skill and slash-command runs; repeated work; which sessions are subagents, headless or unattended jobs; and repeated workflows. Its SETUP snapshot holds the current instruction files, skills, commands, subagents, hooks, permission rules and settings.

All of it goes to the `propose` recommendation block only: as signals a model may cite, or as text in its HISTORY and SETUP input. That model runs with every tool turned off. A pattern's `detection.code` and `applies_to` accept only check blocks, so none of it can drive a pattern's detection. Two Dram changes would fix most of that:

- **Signals as checks**: let a pattern count a signal (`compaction`, `cache-rebuild`, `skill`, `declined`, `job`, `model`, `redo` and the rest) in `detection.code` or `applies_to`. The counting code already exists.
- **Recognition mode for `propose`**: an answer schema that records a recognition (pattern, stage, an exact person-authored quote) instead of a recommendation, with a verifier that rejects a fabricated or changed quote. The no-tools model call and its input stay as they are.

## Reassessment at `dd4ca25`

"Would get a block from" says which of the two changes would give the pattern a real detection block. "Partly" means it covers Seen or the opportunity but not the whole definition. The last column is what would still be missing after that change.

| Pattern | Group | Would get a block from | Still missing |
| --- | --- | --- | --- |
| `brief-it` | Briefing | Recognition mode | Linking a brief to the later work that used it (later stages only) |
| `define-done` | Briefing | Recognition mode | Order of criteria, first edit and check within a prompt |
| `plan-first` | Briefing | Recognition mode, partly | Plan-mode records: who entered it and how it was exited |
| `own-the-expectations` | Briefing | Recognition mode, partly | Test authorship from git; order of review and first edit |
| `write-it-down` | Guides | Both (`skill` for `/init`) | Instruction-file diffs linked to the request; `#` memory entries |
| `keep-it-lean` | Guides | Recognition mode (contradictions over SETUP) | Instruction tokens as a share of context; git survival |
| `save-it` | Guides | Both (`skill`, repeated workflows) | Who invoked a command (person or agent) and when it first existed |
| `script-it` | Guides | Signals as checks (`redo`) | Linking a script run to the edits it made |
| `reuse-your-harness` | Guides | Recognition mode, partly (SETUP is current only) | Configuration history and identity across repositories |
| `fix-the-harness` | Guides | Both (`redo`, correction tags) | Configuration history: when a rule or check appeared |
| `clear-between-tasks` | Context | Both (`/clear` episodes, `command-only`) | Resume versus new-session provenance |
| `hand-it-off` | Context | Both (`context`, `compaction`) | Paired-session packets exposed to packs; which file one session wrote and the next read |
| `point-dont-paste` | Context | Recognition mode, partly | Which named files the agent later read (HISTORY has tool names, not arguments) |
| `prove-it` | Checking the work | Recognition mode, partly | Check results from tool output, which the packet leaves out |
| `evidence-not-claims` | Checking the work | Neither | Tool output and the agent's full reply in the packet |
| `checks-by-default` | Checking the work | Neither | Hook run records; configuration history |
| `actionable-failures` | Checking the work | Neither | Hook run records and whether output reached the agent |
| `gate-done` | Checking the work | Neither (`hook_configured` reads a Stop hook, but only as a mechanism) | Hook run records, enforcement and bypasses |
| `second-opinion` | Checking the work | Recognition mode, partly | Reviewer provenance across sessions and models |
| `test-behaviour` | Checking the work | Neither | What a test asserts, from the diff |
| `schedule-the-clean-up` | Checking the work | Signals as checks (`job`) | What launched a job (schedule, trigger or person) |
| `learn-from-production` | Checking the work | Recognition mode, partly | Production-signal provenance; linking a fix to a new check |
| `steer` | Correcting course | Recognition mode | Interruption records exposed (Dram recognises them but drops them) |
| `set-checkpoints` | Correcting course | Both (`declined`) | Permission mode; ask rules that fired |
| `size-it` | Delegation | Recognition mode | Sub-task completion across sessions |
| `split-it-up` | Delegation | Recognition mode (subagent sessions are marked) | Built-in, plugin or person-defined agent provenance at the time |
| `fan-out` | Delegation | Signals as checks, partly (`background-unseen`) | Overlapping subagent run intervals |
| `hands-off` | Delegation | Signals as checks (`job`, headless workflows) | Continued agent work without a prompt, against `unattended_gap` |
| `isolate-the-run` | Delegation | Neither | Worktree, clone and container facts per session |
| `two-at-once` | Delegation | Neither | Active overlap between sessions; separate working copies |
| `right-size-it` | Economics | Both (`model`, `model-switch`) | Who chose the model (person, fallback or default) |
| `mind-the-cache` | Economics | Signals as checks (`cache-rebuild`, `context`) | Pairing a fresh start with the earlier work |
| `harness-carries-it` | Economics | Neither | Gate-to-change linkage; git survival over 14 days |
| `right-cadence` | Economics | Neither | Hook run records with the model they ran under |
| `scope-permissions` | Safety | Neither (SETUP lists rules, but as read now) | Permission mode and effective settings per session |
| `sandbox-autonomy` | Safety | Neither | Execution environment and containment facts |

Totals: signals as checks helps 12 drafts, a recognition mode helps 20 (7 are helped by both), and 11 need facts Dram does not record at all (hook runs, tool output, working-copy facts, permission mode, git survival).

## Working on a draft

- The drafts link back to the pack's shared references in [`core/reference/`](../core/reference). The tests check all 41 patterns, shipped or draft, against the same content rules.
- To ship a draft, move its directory to `core/patterns/`, add it to `core/groups.yaml`, bind the blocks that name a fact central to its definition, explain in `pattern.yaml` and `definition.md` what those blocks cannot do, and update its readiness row. Keep it disabled until every case can run.
- If Dram stops refusing disabled patterns with no detection block, all 36 can ship again as content. That question is open in [compatibility](../core/reference/compatibility.md#open-questions).
