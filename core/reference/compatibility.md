# Compatibility

What this pack was checked against, what those checks show, and what they do not. Every gap between the pack's intent and what Dram allows is collected in [gaps](gaps.md).

## Pinned CLI

| Item | Value |
| --- | --- |
| Minimum release | **Dram 0.1.0** (tag `v0.1.0`, `b1cddf3`, 2026-12-15), which `min_cli` names |
| Latest release checked | Dram 0.1.2 (tag `v0.1.2`, `17cad99`, 2026-12-21). 0.1.1 also validates and evaluates the pack with the same result. |
| Previously checked, before any release could load the pack | `80ec856` (2026-12-08), `dd4ca25` (2026-12-04), `bdea6f6` (2026-11-27) |
| Build | `bash scripts/build-dram.sh` builds both releases from their tags, as `.tmp/dram-min` and `.tmp/dram-latest`, each carrying its version. These are source builds, not the downloaded release binaries. |
| Compatibility sources | `internal/pack/schema.json`, `blocks.json`, `pack.go`, `set.go`; `docs/pack-schema.md` (Generated patterns, evaluation fixtures); `internal/blocks/propose/` (`config.go`, `refresh.go`, `propose.go`, `request.go`, `group.go`, `verify.go`, `candidates.go`, `kinds.go`, `signal.go`, `judge.go`); `internal/blocks/history/digest.go`, `turns.go`; `internal/detection/detection.go`; `internal/eval/run.go`, `model.go`; `internal/cmds/recommendations.go`; built-in pack `packs/recommend` |

Everywhere in this pack, **the pinned CLI** (or build, or schema) means the minimum release, Dram 0.1.0.

## `min_cli`

**`min_cli: 0.1.0`**, the first release that contains the pack loader and pack-authored judge prompts. The previews before it cannot load packs at all. If the minimum is raised later, a release below it refuses the pack and says which version it needs; a development build (`dram dev`) skips the check.

- The tests read the schema and block registry from the `v0.1.0` tag, so a field or block that only a newer Dram has fails them. To use one, raise `min_cli`: that drops people on older releases, and moves the tests to the new tag.
- The tests also load and evaluate the pack on the latest release, so a newer Dram that breaks it is noticed. After fetching a new Dram tag, run `scripts/build-dram.sh` again.
- Dram 0.1.2 runs blocks this pack does not use, because 0.1.0 does not: `repo_file_matches`, `ci_runs`, `cache_rebuilds`, `isolated_run`, `instructions_file` and `unscoped_allow` in `detection.code`.

## What changed between `80ec856` and 0.1.0

- **Built-in patterns share one call** per account. A pattern from an added pack still has a call of its own, so this pack's cost is as described below.
- **Dram writes the prompt's opening**: the role line and the list of inputs. `{{inputs}}` is no longer required, and is filled with a pointer to that list, so this pack's prompts load unchanged but say who the model is twice.
- The schema, the signals, verification, history, code checks and evaluation did not change, so what earlier checks recorded about them still holds.

## How each pattern runs

Each `pattern.yaml` names one `detection.model` block, generated from `authoring/propose/<id>.yaml`:

- `block: propose`, `prompt: judge.md` (with every placeholder the CLI fills), `agents: agents.md`, `input: [current, setup, history]`, `window_days: 14`, `max_items` 2 or 3, `kinds: kinds.yaml`, `effects: effects.yaml`, and the signals the judge may cite.
- `verify`: 3 occurrences across 2 sessions. `confirm`: judged after 3 sessions, fixed when the signal's rate falls by half, reopened when it does not.
- No `detection.code` and no `continuous.mechanisms`: a pattern with only a model block runs neither (`detection.go`), so the former code bindings of Give it instructions, Gate each step, Back it up in CI, Keep secrets out and Guard destructive commands were dropped. Their judges read the same facts from HISTORY (shell commands) and SETUP (hooks, permission rules) instead, except CI and pre-commit files, which SETUP does not hold.

What that means in a run:

- **One call per pattern per agent account.** `dram recs refresh`, and a run's once-a-day refresh, call `propose.Refresh` for each enabled pattern of an added pack in turn, after one shared call for the built-in patterns. Each call reads SETUP and HISTORY through the person's agent CLI with every tool turned off.
- **Items, not recognitions.** A verified item is stored under the pattern that proposed it, with the model's title, problem and change, the pattern's `preview_note`, and the pack caution. Dram writes its fix prompt as "Make this change to my AI agent setup", so every kind is a setup change.
- **Budget.** Added packs together may spend `budget.added_percent` (25 by default) of `budget.usd_30d`, and a paced refresh at most 7/30 of it in any 7 days. Calls are funded in order, built-in packs first; a call whose fixed cost does not fit what is left is skipped, and one that partly fits reads a sample of sessions.

**Measured cost.** `dram recs refresh --estimate` (no model call) in a throwaway state directory with this pack trusted, over this machine's history on 2026-12-08: 41 patterns × 4 agent accounts = 164 calls, about $111 for full reads, about $2.72 per pattern. Claude accounts default to `claude-opus-5-5` ($4 and $20 per million input and output tokens); each call is reserved at 24,000 output tokens ($0.48) plus its whole input uncached, about 257,000 tokens for the main account. The shared SETUP and HISTORY is sent again for every pattern, because each prompt comes before the data in its own agent process. The default budget there was $20 per 30 days ($4.67 per 7 days paced, $5 per 30 days for added packs), so on default settings only one or two patterns are read per week. The breakdown and what would fix it are in [gaps](gaps.md#cost).

## What the pinned CLI runs

| Block use | Runs at 0.1.0 |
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
- **No `maintainers` field.** The issue owner confirmed the maintainer identity as `glenngillen`. The schema does not require the field, and each entry must be a scoped `org/name` (for example `infracost/engineering`), which a bare account name is not, so it stays absent rather than inventing a team name. The field is contact information, never proof of origin; nothing in this pack claims official status, signing or provenance. At 0.1.0, origin is decided by the repository the files were fetched from, and this repository is outside the allow-list.

## Checks run

Run on 2026-12-23 in this repository, against builds of the minimum and latest releases (`dram version` prints `dram 0.1.0` and `dram 0.1.2`). `dram` below is either one; both gave the same results:

| Command | Result | What it shows |
| --- | --- | --- |
| `dram pack validate .` | exit 0: `dram.yaml is valid: 1 pack offered`, `glenngillen/core 0.2.0 42 patterns` | The index and the pack it names load. Structural only. |
| `dram pack validate core` | exit 0: `glenngillen/core 0.2.0 is valid: 42 patterns` | The pack loads beside the built-in packs: ID scoping, collisions, judge placeholders, kinds and effects files, and the writes schema are accepted. Structural only. |
| `dram pack show --dir core --json` | 42 patterns, each `enabled: true`, `status: preview`, each with one `propose` block | Each pattern loads with its model block. |
| `dram pack eval core --json` | exit 0 (green): 162 passed, 0 failed, 0 errors, 621 unevaluable | Every propose case passes against its recorded answer: positives survive verification, and negatives (under the bar, a fabricated citation, a mismatched signal, a grade word) are rejected. **This tests Dram's verification, not the prompts**: the answers are hand-written. The 621 recognition cases are reported unevaluable, each with its reason. |
| `dram pack validate`, on 0.1.0, of a copy whose `min_cli` is 0.1.1 | exit 1: `this pack needs CLI 0.1.1, this is 0.1.0` | The minimum is enforced. |
| `dram --state-dir <tmp> pack show --json`, with the pack copied to `<tmp>/packs/glenngillen/core` and recorded in `<tmp>/packs.json` as from `github.com/glenngillen/dram-packs` | exit 0, but `glenngillen/core` is left out: `not an allowed source; dram pack trust glenngillen/core opts in to it` | The trust rule applies to this pack as it would after a real install. |
| The same, after `dram --state-dir <tmp> pack trust glenngillen/core`, then `pack list --json` and `pack show --json --blocks` | exit 0: `glenngillen/core` (trust `unverified`), the built-in packs (`infracost/iac` and `infracost/recommend`, and on 0.1.2 `infracost/agent-practice`) load together; no duplicate pattern IDs; the built-in packs' views are unchanged | The pack loads beside the built-in packs as an installed, opted-in pack would. This simulates the installed layout; it is **not** a network install. |
| `dram --state-dir <tmp> recs refresh --estimate --json`, with the pack trusted | Not re-run on a release. On 2026-12-08, at `80ec856` with 41 patterns: exit 0, 164 calls planned, about $111 for full reads | What a refresh would spend on this machine's history; no model was called. See [how each pattern runs](#how-each-pattern-runs). |
| Pack-wide rejection scenarios ([verification scenarios](verification.md)) | 8 scenarios, all unevaluable | They are about recognitions, which no pattern makes; their recommendation counterparts are listed there. |
| `bash scripts/run-tests.sh` | 459 passed, 0 skipped (with the Dram checkout and both builds present) | Local structural checks across all 42 patterns, including that every generated file matches its spec. **Not an evaluation**, and no model is called. |

The content tests in `tests/content/` re-run the CLI commands above (the integration ones in a temporary state directory) on both builds when they exist, and read the schema and registry from the `v0.1.0` tag in the Dram checkout (override its path with `DRAM_CLI_CHECKOUT`), whatever it has checked out. Without them, those tests are skipped and say so.

**Not done**: no prompt has been run against real history, so whether any pattern's suggestions are useful is unknown.

## Open questions

- How should 41 recommendation patterns share a budget sized for one?
  - evidence: The estimate above: about $2.72 per pattern per refresh on this machine, against $5 per 30 days for added packs by default.
  - options: Merge each group's patterns into one propose pattern; ask Dram to let one call serve several patterns that read the same input; raise the budget for a trial and keep only the useful patterns.
  - location: core/reference/compatibility.md / How each pattern runs
- Which Dram changes would let patterns credit the person, and suggest habits?
  - evidence: `propose` proposes setup changes only, and its fix prompt is fixed; signals cannot drive `detection.code`.
  - options: A recognition mode for `propose` with a quote verifier; a per-kind fix prompt (or none) so a habit can be an item; signals as checks in `detection.code` and `applies_to`.
  - location: core/reference/compatibility.md / What the pinned CLI runs
