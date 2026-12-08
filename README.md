# glenngillen dram packs

Coaching packs for [Dram](https://github.com/infracost/dram), the CLI that looks at how a person works with coding agents. This repository offers one pack, **`glenngillen/core`**, from a framework of 41 coaching patterns in eight groups (Briefing, Guides, Context, Checking the work, Correcting course, Delegation, Economics, Safety), from briefing the agent to running it safely unattended.

**Every pattern recommends; none recognizes yet.** Each of the 41 runs through Dram's `propose` block: a model reads your recent sessions, with no tools, and proposes changes to your agent setup (an instruction rule, a command or skill, a hook, a setting) that would make that way of working the default. Dram keeps a suggestion only when the prompts it cites are real and clear its evidence bar: at least 3 prompts across 2 sessions in the last 14 days. Dram cannot yet credit you when you already work a way a pattern describes, so there are no Seen, Forming or Established stages.

Findings describe work, never the person. There is no grade, score, ranking, streak or productivity measure, and no promise of savings.

Why the framework works the way it does, and what each group is for: [principles](core/reference/principles.md).

## What installing gives you

Four separate things, each with its own evidence. One never implies the next.

| State | This release | Evidence |
| --- | --- | --- |
| **Content available** | All 41 patterns: definition, coaching copy (`text.yaml`), guide, the recommendation prompt (`judge.md`) and evaluation cases. | The files under [`core/patterns/`](core/patterns). |
| **Structurally valid** | Yes, against the pinned CLI revision `80ec856`. Once trusted, the pack loads beside the built-in `infracost/iac` and `infracost/recommend` packs without an ID collision. | `dram pack validate` and `dram pack show`; see [compatibility](core/reference/compatibility.md#checks-run). |
| **Evaluable** | Partly. Each pattern's propose cases replay a hand-recorded model answer against a fixture and pass, so `dram pack eval core` is green. They test Dram's verification of an answer (citations, evidence bar, signal, vocabulary, no-grade rule), **not** whether the model would write that answer. The recognition cases stay unevaluable. | `dram pack eval core`; see [readiness](core/reference/readiness.md). |
| **Active** | Yes, as preview. Every pattern is `enabled: true`, `status: preview`. A refresh makes one model call per pattern per agent account. Estimated on one machine, on Dram's default `claude-opus-5-5`, that is about $2.72 per pattern per refresh, while added packs may spend $5 per 30 days at Dram's default budget, so most patterns are skipped unless you raise `budget.usd_30d` or `budget.added_percent`. None of the prompts has yet been run against real history. | `pattern.yaml` in each pattern; [compatibility](core/reference/compatibility.md#how-each-pattern-runs). |

Each suggestion is handed to your agent as "Make this change to my AI agent setup", so a pattern proposes the setup change that carries a habit, never the habit alone. The guides cover the habit itself and work by hand on a real task in your own project.

## Requirements

- A Dram build that contains the pack loader. **No tagged Dram release does yet** (the latest checked, `v0.1.0-preview.4`, predates it), so `core/pack.yaml` sets no `min_cli`. This pack was checked against Dram revision `80ec856498367fe1b3fe450c79e57031e50f4643` built from source; a development build reports `dram dev` and skips version checks. A build before `367ece4` (pack-authored judge prompts) cannot load it. See [compatibility](core/reference/compatibility.md#min_cli).

## Check the pack locally (verified)

From a clone of this repository, with `dram` built at the pinned revision:

```sh
dram pack validate .              # the index (dram.yaml) and the pack it offers
dram pack validate core           # the pack, loaded beside the built-in packs
dram pack show --dir core         # its 41 patterns, each enabled as preview with a propose block
dram pack eval core               # every propose case passes; recognition cases are unevaluable
```

These are the commands recorded, with their results, in [compatibility](core/reference/compatibility.md#checks-run).

## Install from the registry

The pinned CLI installs packs from a GitHub repository with a `dram.yaml` at its root:

```sh
dram pack registry add glenngillen/dram-packs
dram pack install glenngillen/core --trust
dram pack list                    # glenngillen/core beside the built-in packs
```

`--trust` is needed because this repository is not on Dram's allow-list. Without it, the pack installs but is left out of every run until you run `dram pack trust glenngillen/core`. Trusting a pack lets it run; it does not vouch for it, so Dram still labels it unverified, and an administrator's managed settings can block it entirely.

**This path has not been verified.** It needs network access and this repository's published default branch, neither of which was exercised. What was verified is the result: with the pack laid out as an install leaves it (`<state>/packs/glenngillen/core` plus its `packs.json` record), the pinned `dram pack show` leaves it out until `dram pack trust glenngillen/core`, then loads it, labelled unverified, beside the built-in packs and leaves them unchanged. The pack is not signed and claims no official status; `glenngillen` is an organisation prefix, not a mark of origin.

## Repository layout

| Path | What it holds |
| --- | --- |
| [`dram.yaml`](dram.yaml) | The repository index: one entry, `glenngillen/core` at `core`. |
| [`core/`](core) | The pack: `pack.yaml`, `groups.yaml`, the 41 `patterns/<source-id>/`, and [`reference/`](core/reference) (evidence contract, parameters, progression, outcomes, verification scenarios, compatibility, readiness). See [core/README.md](core/README.md). |
| [`authoring/propose/`](authoring/propose) | One spec per pattern, from which its recommendation prompt, vocabulary, schema and propose cases are generated. Not packaged. See [authoring/propose/README.md](authoring/propose/README.md). |
| [`specs/`](specs) | The requirements the pack was written from. Not packaged. |
| [`tools/`](tools), [`tests/`](tests), [`scripts/`](scripts) | Local authoring checks. Not packaged; the pack itself holds only YAML, Markdown and JSON data. |

## Development

```sh
uv sync
bash scripts/run-tests.sh
```

The tests are structural content checks and unit tests of the authoring tools. They never call a model, and passing them is not an evaluation of the prompts. The CLI-backed tests need the pinned Dram checkout and a build at `.tmp/dram`; see [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md).

## Status and next steps

- Every gap between the pack's intent, what its patterns need to observe and what Dram allows, with the changes that would close them: [gaps](core/reference/gaps.md).
- Per-pattern status, the signal each recommendation uses, and unresolved dependencies: [readiness](core/reference/readiness.md).
- Next: run the pack against real history to see which patterns produce useful suggestions, then decide which to keep and whether to merge each group's patterns into one call to cut cost.
- Recognition still needs the CLI capabilities each definition lists.

## Licence

See [LICENSE](LICENSE).
