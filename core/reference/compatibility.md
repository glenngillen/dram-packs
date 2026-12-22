# Compatibility

What this pack was checked against, what those checks show, and what they do not. Every gap between the pack's intent and what Dram allows is collected in [gaps](gaps.md).

## Pinned CLI

| Item | Value |
| --- | --- |
| Dram CLI revision | `80ec856498367fe1b3fe450c79e57031e50f4643` (read-only checkout, clean; one commit after `dd4ca25`) |
| Previously checked | `dd4ca25` (2026-12-04), `bdea6f6` (2026-11-27) |
| Build | `go build -buildvcs=false -o .tmp/dram ./cmd/dram` from that revision; reports `dram dev` |
| Compatibility sources | `internal/pack/schema.json`, `blocks.json`, `pack.go`, `set.go`; `docs/pack-schema.md` (Generated patterns, evaluation fixtures); `internal/blocks/propose/` (`config.go`, `refresh.go`, `propose.go`, `request.go`, `verify.go`, `candidates.go`, `kinds.go`, `signal.go`, `judge.go`); `internal/blocks/history/digest.go`, `turns.go`; `internal/detection/detection.go`; `internal/eval/run.go`, `model.go`; `internal/cmds/recommendations.go`; built-in pack `packs/recommend` |
| Open pull requests | None of the four open pull requests on `infracost/dram` adds a pack capability (checked 2026-12-08) |

## `min_cli`

**Absent, deliberately.** No tag contains the pack loader (the latest is still `v0.1.0-preview.4`, committed 2026-11-13), so **no released version can load this pack**. `min_cli` accepts only `major.minor.patch` and drops pre-release suffixes when comparing, so it cannot name the pinned commit, and a dev build skips the check. The pack needs a build with pack-authored judge prompts (`367ece4`, #62) or later. Set `min_cli` once a tagged release containing them exists and has been checked.

## What changed since `dd4ca25`

One commit, `80ec856` (#66): plugin recommendation cards, and a `pack_note` caution on items from local or unverified packs, which this pack's items now carry. Nothing in the pack format changed.

What changed is how the pack uses the CLI. At `dd4ca25` this pack shipped 5 disabled patterns bound to code checks, and kept 36 as unpackaged drafts. Now **every pattern recommends through `propose`**, all 41 ship, and each is enabled as preview.

## How each pattern runs

Each `pattern.yaml` names one `detection.model` block, generated from `authoring/propose/<id>.yaml`:

- `block: propose`, `prompt: judge.md` (with every placeholder the CLI fills), `agents: agents.md`, `input: [current, setup, history]`, `window_days: 14`, `max_items` 2 or 3, `kinds: kinds.yaml`, `effects: effects.yaml`, and the signals the judge may cite.
- `verify`: 3 occurrences across 2 sessions. `confirm`: judged after 3 sessions, fixed when the signal's rate falls by half, reopened when it does not.
- No `detection.code` and no `continuous.mechanisms`: a pattern with only a model block runs neither (`detection.go`), so the former code bindings of Give it instructions, Gate each step, Back it up in CI, Keep secrets out and Guard destructive commands were dropped. Their judges read the same facts from HISTORY (shell commands) and SETUP (hooks, permission rules) instead, except CI and pre-commit files, which SETUP does not hold.

What that means in a run:

- **One call per pattern per agent account.** `dram recs refresh`, and a run's once-a-day refresh, call `propose.Refresh` for each enabled model pattern in turn. Each call reads SETUP and HISTORY through the person's agent CLI with every tool turned off.
- **Items, not recognitions.** A verified item is stored under the pattern that proposed it, with the model's title, problem and change, the pattern's `preview_note`, and the pack caution. Dram writes its fix prompt as "Make this change to my AI agent setup", so every kind is a setup change.
- **Budget.** Added packs together may spend `budget.added_percent` (25 by default) of `budget.usd_30d`, and a paced refresh at most 7/30 of it in any 7 days. Calls are funded in order, built-in packs first; a call whose fixed cost does not fit what is left is skipped, and one that partly fits reads a sample of sessions.

**Measured cost.** `dram recs refresh --estimate` (no model call) in a throwaway state directory with this pack trusted, over this machine's history on 2026-12-08: 41 patterns × 4 agent accounts = 164 calls, about $111 for full reads, about $2.72 per pattern. Claude accounts default to `claude-opus-5-5` ($4 and $20 per million input and output tokens); each call is reserved at 24,000 output tokens ($0.48) plus its whole input uncached, about 257,000 tokens for the main account. The shared SETUP and HISTORY is sent again for every pattern, because each prompt comes before the data in its own agent process. The default budget there was $20 per 30 days ($4.67 per 7 days paced, $5 per 30 days for added packs), so on default settings only one or two patterns are read per week. The breakdown and what would fix it are in [gaps](gaps.md#cost).

## What the pinned CLI runs

| Block use | Runs at `80ec856` |
| --- | --- |
| `detection.model` (`propose`) | A pack's own prompt, through the person's agent CLI with every tool, MCP server and slash command turned off (`internal/agent/cli.go`). The answer must be items in the schema `writes.yaml` declares, verified for citations (unknown ones dropped), the evidence bar, a matching signal and no grade words. |
| Signals (`may_cite`) | 18, counted from history: `skill`, `tool`, `shell`, `tool-error`, `declined`, `background-unseen`, `followup-changes-files`, `model`, `model-switch`, `context`, `compaction`, `cache-rebuild`, `job`, `project`, `short-prompt`, `command-only`, `redo`, `none`. Usable only in `may_cite` and `effects.yaml`, not in `detection.code` or `applies_to`. |
| `detection.code` | `tool_call_matches`, `tool_call_sequence` only. Not used by this pack. |
| `continuous.mechanisms` | `permission_rule`, `hook_configured`, `ci_runs`, over configuration as it is now, for code-checked patterns only. Not used by this pack. |
| Stages | `seen` and `continuous` for code-checked patterns; a model pattern reaches neither. `forming` and `established` are not judged. |
| Evaluation of a model pattern | Each case replays a recorded `.answer.json` beside its fixture through parse and verify; no model is called. |
| Outcome measures | `reverted_within` and `repeat_correction` are declared but not used by any CLI code. |
| Not given to packs | Command arguments, flags and file paths (HISTORY shows each shell command as its program and subcommand, `git push` or `cat`, and each tool by name; signal matching in code sees the full command). Tool output and full replies, hook runs, plan and permission mode, worktree and container facts, configuration history, CI runs. Git survival is computed at collection (`internal/tasks/git_acceptance.go`) but reaches no pack input. |

## Identity

- Pack `glenngillen/core`; patterns `glenngillen/<source-id>`; index entry `glenngillen/core` at `core`.
- The `glenngillen` organisation prefix keeps every pattern ID clear of the built-in `infracost/*` patterns and of the reserved `infracost/` scope. The loader scopes pattern IDs by the part before `/`, so `glenngillen/right-size-it` (model selection) and the built-in `infracost/right-size-it` (infrastructure sizing) load together. Their findings and history are unrelated.
- **No `maintainers` field.** The issue owner confirmed the maintainer identity as `glenngillen`. The schema does not require the field, and each entry must be a scoped `org/name` (for example `infracost/engineering`), which a bare account name is not, so it stays absent rather than inventing a team name. The field is contact information, never proof of origin; nothing in this pack claims official status, signing or provenance. At `80ec856`, origin is decided by the repository the files were fetched from, and this repository is outside the allow-list.

## Checks run

Run on 2026-12-23 in this repository, against the pinned build at `.tmp/dram` (`dram version` prints `dram dev`):

| Command | Result | What it shows |
| --- | --- | --- |
| `.tmp/dram pack validate .` | exit 0: `dram.yaml is valid: 1 pack offered`, `glenngillen/core 0.2.0 42 patterns` | The index and the pack it names load. Structural only. |
| `.tmp/dram pack validate core` | exit 0: `glenngillen/core 0.2.0 is valid: 42 patterns` | The pack loads beside the built-in packs: ID scoping, collisions, judge placeholders, kinds and effects files, and the writes schema are accepted. Structural only. |
| `.tmp/dram pack show --dir core --json` | 42 patterns, each `enabled: true`, `status: preview`, each with one `propose` block | Each pattern loads with its model block. |
| `.tmp/dram pack eval core --json` | exit 0 (green): 162 passed, 0 failed, 0 errors, 621 unevaluable | Every propose case passes against its recorded answer: positives survive verification, and negatives (under the bar, a fabricated citation, a mismatched signal, a grade word) are rejected. **This tests Dram's verification, not the prompts**: the answers are hand-written. The 621 recognition cases are reported unevaluable, each with its reason. |
| `.tmp/dram --state-dir <tmp> pack show --json`, with the pack copied to `<tmp>/packs/glenngillen/core` and recorded in `<tmp>/packs.json` as from `github.com/glenngillen/dram-packs` | exit 0, but `glenngillen/core` is left out: `not an allowed source; dram pack trust glenngillen/core opts in to it` | The trust rule applies to this pack as it would after a real install. |
| The same, after `.tmp/dram --state-dir <tmp> pack trust glenngillen/core`, then `pack list --json` and `pack show --json --blocks` | exit 0: `glenngillen/core` (trust `unverified`), `infracost/iac` and `infracost/recommend` load together; no duplicate pattern IDs; the built-in packs' views are unchanged | The pack loads beside the built-in packs as an installed, opted-in pack would. This simulates the installed layout; it is **not** a network install. |
| `.tmp/dram --state-dir <tmp> recs refresh --estimate --json`, with the pack trusted | Not re-run on 2026-12-23. On 2026-12-08, with 41 patterns: exit 0, 164 calls planned, about $111 for full reads | What a refresh would spend on this machine's history; no model was called. See [how each pattern runs](#how-each-pattern-runs). |
| Pack-wide rejection scenarios ([verification scenarios](verification.md)) | 8 scenarios, all unevaluable | They are about recognitions, which no pattern makes; their recommendation counterparts are listed there. |
| `bash scripts/run-tests.sh` | 450 passed, 0 skipped (with the pinned checkout and `.tmp/dram` present) | Local structural checks across all 42 patterns, including that every generated file matches its spec. **Not an evaluation**, and no model is called. |

The content tests in `tests/content/` re-run the CLI commands above (the integration ones in a temporary state directory) when `.tmp/dram` exists, and read the schema and registry from the pinned checkout (override with `DRAM_CLI_CHECKOUT`). Without them, those tests are skipped and say so.

**Not done**: no prompt has been run against real history, so whether any pattern's suggestions are useful is unknown.

## Open questions

- Which released Dram version should `min_cli` name?
  - evidence: No tag up to `v0.1.0-preview.4` contains the pack loader; the pinned revision is untagged.
  - options: Set `min_cli` to the first release containing pack-authored judge prompts once it is tagged and checked; keep it absent and document the pinned revision.
  - location: core/reference/compatibility.md / min_cli
- How should 41 recommendation patterns share a budget sized for one?
  - evidence: The estimate above: about $2.72 per pattern per refresh on this machine, against $5 per 30 days for added packs by default.
  - options: Merge each group's patterns into one propose pattern; ask Dram to let one call serve several patterns that read the same input; raise the budget for a trial and keep only the useful patterns.
  - location: core/reference/compatibility.md / How each pattern runs
- Which Dram changes would let patterns credit the person, and suggest habits?
  - evidence: `propose` proposes setup changes only, and its fix prompt is fixed; signals cannot drive `detection.code`.
  - options: A recognition mode for `propose` with a quote verifier; a per-kind fix prompt (or none) so a habit can be an item; signals as checks in `detection.code` and `applies_to`.
  - location: core/reference/compatibility.md / What the pinned CLI runs
