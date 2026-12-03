# Compatibility

What this pack was checked against, what those checks show, and what they do not.

## Pinned CLI

| Item | Value |
| --- | --- |
| Dram CLI revision | `dd4ca256e16bb9a9ef83e7debe1aa0a7744ba92f` (read-only checkout, clean; `v0.1.0-preview.4-92-gdd4ca25`) |
| Previously checked | `bdea6f678399b3684519d41cc65645b4a42d53ef` (2026-11-27). The 36 patterns in `drafts/` still record that assessment in their own files. |
| Build | `go build -buildvcs=false -o .tmp/dram ./cmd/dram` from that revision; reports `dram dev` |
| Compatibility sources | `internal/pack/schema.json`, `internal/pack/blocks.json`, `pack.go`, `set.go`, `schema.go`, `trust.go`, `internal/blocks/checks/` (`checks.go`, `mechanism.go`, `hook.go`, `permission.go`, `ci.go`), `internal/detection/` (`detection.go`, `mechanism.go`), `internal/eval/run.go`, `internal/blocks/propose/`, `internal/collected/setup.go`, `docs/pack-schema.md`, built-in packs `packs/iac` and `packs/recommend` |
| Layout reference | The community example pack repository `owenrumney/dram-packs`: `dram.yaml` at the root, one directory per pack, `pattern.yaml` plus `text.yaml` per pattern |

## `min_cli`

**Absent, deliberately.** Tags in the checkout: `v0.0.0-pilot.20260930.2`, `v0.0.0-pilot.20261001.2`, `preview-2026-10-21`, `v0.1.0-preview-1`, `v0.1.0-preview-2`, `v0.1.0-preview.3`, `v0.1.0-preview.4` (latest, committed 2026-11-13). No tag was added between `bdea6f6` and `dd4ca25`. None contains the pack loader, which was added on 2026-11-23, so **no released version can load this pack**.

`min_cli` accepts only `major.minor.patch`, so it cannot name the pinned commit. Writing `0.1.0` would not help: the loader drops pre-release suffixes when comparing, so a `0.1.0-preview.N` build without a pack loader would compare as equal. A dev build (`dram dev`) skips the version check altogether. The minimum supported CLI is therefore recorded here as the pinned revision; set `min_cli` once a tagged release containing the loader exists and has been checked.

## What changed between `bdea6f6` and `dd4ca25`

Sixteen commits. The ones that matter to this pack:

| Change | Effect on this pack |
| --- | --- |
| A pattern with neither `detection.code` nor `detection.model` is refused, enabled or not (`set.go` `checkExecutable`, #51) | **Breaking.** Every pattern here named no block, so `pack validate` failed and an installed copy would drop all 41 patterns. Resolved by shipping only the 5 patterns a block can honestly name, and moving the other 36 to `drafts/` (see below). |
| `permission_rule`, `hook_configured` and `ci_runs` run as `continuous.mechanisms` (#64) | Used by Guard destructive commands (`permission_rule`, `hook_configured`), Back it up in CI and Gate each step (`ci_runs`). They read a `setup` snapshot taken when Dram runs, not the configuration a session ran under. |
| `hook_configured` takes `command_matches`; `kind` is `command_guard` only | Used by Guard destructive commands. It holds for a shell-covering hook whose (clipped, redacted) command matches; whether the hook refuses anything is not checked. |
| Pack-authored judge prompts (`detection.model` with `propose`), with required placeholders and `kinds.yaml` (#62) | **Not used.** The block asks the model for recommendation proposals (kind, problem, change, cited signal, estimated saving) verified against a minimum count of occurrences and sessions. It cannot express a recognition, a person-authored quote, or a stage. Binding a pattern's `judge.md` to it would replace the pattern with a different question. |
| Prompts quoted per case and checked word for word against history (#57) | Narrows the "changed quote" gap for code-check findings only; see [verification](verification.md). |
| Paired-session handoff packets (#63) | Internal to the history package; no pack block reads them yet. |
| Pack trust: packs from outside `github.com/infracost/*` load only after `dram pack trust` (#53, #55, #61) | An installed copy of this pack is left out until the person opts in, then labelled `unverified`. The `infracost/` scope is reserved, which the `glenngillen` prefix already avoids. |
| No grade words (`%`, grade, score, rank) in person-facing `text.yaml` slots | The pack already complied; the local validator now checks it too. |

## Shipped and draft patterns

The CLI cannot load a pattern without a detection block, and the pack must not bind a block that substitutes a weaker definition. So a pattern ships only where a block names a real fact its definition depends on.

| Shipped pattern | Detection block | Mechanisms | What the blocks cannot do |
| --- | --- | --- | --- |
| `give-it-instructions` | `repo_file_matches`: an instruction file is present | none | The check is declared, not run. Presence is not loading. |
| `gate-each-step` | `ci_runs` over `.pre-commit-config.yaml` (type check, lint, unit tests) | `ci_runs`, same tools | The check is declared, not run in `detection.code`. The mechanism reads the file as it is now; it cannot see a check fire, block, feed back or be bypassed, or any PostToolUse hook. |
| `back-it-up-in-ci` | `ci_runs` over GitHub Actions and GitLab CI (test runners) | `ci_runs`, same tools | The check is declared, not run in `detection.code`. A file naming a runner is not a CI run, a merge path or the workflow as it was. |
| `keep-secrets-out` | `tool_call_matches` on shell reads of common secret files | none | Reports every read, including refused ones; misses the Read tool. `permission_rule` reads only `Bash(...)` rules, not `Read(...)`, so it is not named. |
| `guard-destructive` | `tool_call_matches` on destructive shell commands | `permission_rule` deny, `hook_configured` PreToolUse guard | Reports every destructive command, approved or not. Mechanisms read configuration now, not per session; no ask rules or permission mode; one narrow deny rule holds; a hook is recognised by its name. |

Every shipped pattern stays `enabled: false`: each block names a fact the definition needs, but none can tell the pattern's cases apart, so enabling would report a weaker definition. Each `pattern.yaml` header and `definition.md` says exactly what its blocks cover.

The other 36 patterns are in `drafts/patterns/`, outside the pack, with their full definitions, copy, guides and scenarios. Nothing in the registry at `dd4ca25` names a fact central to any of them; see `drafts/README.md` in the repository for the reason per pattern.

## Identity

- Pack `glenngillen/core`; patterns `glenngillen/<source-id>`; index entry `glenngillen/core` at `core`.
- The `glenngillen` organisation prefix keeps every pattern ID clear of the built-in `infracost/*` patterns and of the reserved `infracost/` scope. The loader scopes pattern IDs by the part before `/`, so the draft `glenngillen/right-size-it` (model selection) and the built-in `infracost/right-size-it` (infrastructure sizing) can load together once it ships. Their findings and history are unrelated.
- **No `maintainers` field.** The issue owner confirmed the maintainer identity as `glenngillen`. The schema does not require the field, and each entry must be a scoped `org/name` (for example `infracost/engineering`), which a bare account name is not, so it stays absent rather than inventing a team name. The field is contact information, never proof of origin; nothing in this pack claims official status, signing or provenance. At `dd4ca25`, origin is decided by the repository the files were fetched from, and this repository is outside the allow-list.

## What the pinned CLI runs

| Block use | Runs at `dd4ca25` |
| --- | --- |
| `detection.code` | `tool_call_matches`, `tool_call_sequence` only |
| `applies_to` gate | `tool_call_matches` only; any other gate narrows the pattern to nothing |
| `continuous.mechanisms` | `permission_rule` (deny, Claude Code `Bash(...)` rules), `hook_configured` (shell-covering `command_guard`), `ci_runs` (tool names in CI and pre-commit files). Read from configuration as it is when Dram runs. Codex rules and hooks are not read. |
| Stages | `seen` and `continuous` are reached; `forming`, `established` and `continuous.held` are not judged |
| Disabled pattern | Detection returns early; block names are still validated, and at least one detection block is required |
| `detection.model` (`propose`) | Runs a pack's own prompt through the person's agent CLI with every tool, MCP server and slash command turned off (`internal/agent/cli.go`), so the model reads only the CURRENT, SETUP and HISTORY text Dram writes. The answer must be a recommendation proposal in the CLI's schema, verified for citations against history and a minimum occurrence and session count |
| Signals (`compaction`, `context`, `cache-rebuild`, `model`, `model-switch`, `skill`, `declined`, `job`, `redo`, `tool-error`, `background-unseen` and others) | Computed from history, but usable only in `detection.model.may_cite` and `effects.yaml`. The registry refuses a signal in `detection.code` or `applies_to`, which take check blocks only (`internal/pack/registry.go`) |
| Outcome measures | `reverted_within` and `repeat_correction` are declared but not referenced by any CLI code |

## Checks run

Run on 2026-12-04 in this repository, against the pinned build at `.tmp/dram` (`dram version` prints `dram dev`):

| Command | Result | What it shows |
| --- | --- | --- |
| `.tmp/dram pack validate .` | exit 0: `dram.yaml is valid: 1 pack offered`, `glenngillen/core 0.1.0 5 patterns` | The index and the pack it names load. Structural only. |
| `.tmp/dram pack validate core` | exit 0: `glenngillen/core 0.1.0 is valid: 5 patterns` | The pack loads as part of a set with the built-in packs, so ID scoping, collisions and the detection-block rule are checked. Structural only. Before the drafts move this failed: `it has neither detection.code nor detection.model, so nothing would run it`. |
| `.tmp/dram pack show --dir core --json` | 5 patterns, each `enabled: false`, `status: preview`, with the blocks listed above | Each shipped pattern is loadable and names its blocks, without presenting an executable recognizer. |
| `.tmp/dram pack eval core --json` | exit 1 (red): 0 passed, 0 failed, 0 errors, 75 unevaluable | **No case was judged.** Every case carries its own unevaluable reason naming `dd4ca25` (printed under "Not judged, so not passed"). The red verdict is the expected, honest result for disabled content; it is not hidden or patched, and no case is relabelled `none`. |
| `.tmp/dram --state-dir <tmp> pack show --json`, with the pack copied to `<tmp>/packs/glenngillen/core` and recorded in `<tmp>/packs.json` as from `github.com/glenngillen/dram-packs` | exit 0, but `glenngillen/core` is left out: `not an allowed source; dram pack trust glenngillen/core opts in to it` | The trust rule applies to this pack as it would after a real install. |
| The same, after `.tmp/dram --state-dir <tmp> pack trust glenngillen/core`, then `pack list --json` and `pack show --json --blocks` | exit 0: `glenngillen/core` (trust `unverified`), `infracost/iac` and `infracost/recommend` load together; no duplicate pattern IDs; the built-in packs' views (with blocks) are identical to an empty state directory's | The pack loads beside the built-in packs as an installed, opted-in pack would, without replacing or altering them. This simulates the installed layout; it is **not** a network install. |
| Pack-wide rejection scenarios ([verification scenarios](verification.md)) | 8 scenarios, all unevaluable | The pinned evaluator runs only per-pattern cases and has no recognition verifier, so none can be expressed; each keeps its expected rejection and the reason. |
| `bash scripts/run-tests.sh` | 435 passed, 0 skipped (with the pinned checkout and `.tmp/dram` present) | Local structural checks across all 41 patterns, shipped and draft: completeness, schema and registry against the pinned files, the detection-block and no-grade-words rules, references, placeholders, cases, declarative-only packaged files, copy-review rules, CLI integration. **Not an evaluation.** |

The content tests in `tests/content/` re-run the CLI commands above (the integration ones in a temporary state directory) when `.tmp/dram` exists, and read the schema and registry from the pinned checkout (override with `DRAM_CLI_CHECKOUT`). Without them, those tests are skipped and say so.

## Open questions

- Which released Dram version should `min_cli` name?
  - evidence: No tag up to `v0.1.0-preview.4` contains the pack loader; the pinned revision is untagged.
  - options: Set `min_cli` to the first release containing the loader once it is tagged and checked; keep it absent and document the pinned revision.
  - location: core/reference/compatibility.md / min_cli
- Which Dram changes would let the most patterns detect anything?
  - evidence: Dram already computes compaction, context size, cache rebuilds, model choice, skill runs, declined prompts, unattended jobs and subagent sessions, and its `propose` model reads person prompt text, but only for recommendations. See `drafts/README.md` for the per-pattern breakdown.
  - options: Let patterns use signals as checks in `detection.code` and `applies_to` (gives 12 drafts a block); add a recognition mode to `propose`, with a recognition answer schema and a quote verifier (gives 20 drafts a block, partly for some); both.
  - location: core/reference/compatibility.md / What the pinned CLI runs
- Should Dram accept a disabled pattern with no detection block?
  - evidence: `set.go` `checkExecutable` refuses it, which is why 36 authored patterns cannot ship as content.
  - options: Ask Dram to skip the check for `enabled: false`, then ship all 41 again; keep the drafts split until each pattern has an honest block.
  - location: core/reference/compatibility.md / Shipped and draft patterns
