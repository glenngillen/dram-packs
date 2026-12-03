# Readiness

One row per catalogue pattern, in group and rung order. The terms are defined in [authoring and readiness](authoring.md#readiness-vocabulary): **authored**, **structurally valid**, **evaluable**, **preview**, **stable**. Each is a separate claim. Every pattern in this delivery is **disabled**; none is preview or stable.

Since `dd4ca25` the CLI refuses a pattern with no detection block, even a disabled one. So the pack **ships** only the 5 patterns a block can honestly name (see [compatibility](compatibility.md#shipped-and-draft-patterns)). The other 36 are authored in the repository's `drafts/patterns/`, which is not packaged; their rows below name that path instead of linking, because the link would leave the pack.

## Versions and evidence

| Item | Value |
| --- | --- |
| Pack | `glenngillen/core` 0.1.0, `channel: dev`, no `min_cli` (see [compatibility](compatibility.md#min_cli)) |
| Pattern versions | `version: 1` for all 41, shipped and draft (the Version column below) |
| CLI | Dram at `dd4ca256e16bb9a9ef83e7debe1aa0a7744ba92f`, built locally (`dram dev`); no tagged release contains the pack loader. First checked at `bdea6f6` (2026-11-27). |
| Evaluation date | 2026-12-04 |
| Commands and results | [Compatibility: checks run](compatibility.md#checks-run). `dram pack eval core`: 0 passed, 0 failed, 0 errors, 75 unevaluable (the 5 shipped patterns); exit 1 (red). The 36 drafts hold 532 more cases, all marked unevaluable, which no CLI command reads. |
| Pack-wide rejection scenarios | 8 in [verification scenarios](verification.md), all unevaluable at the pinned CLI |

"Structurally valid" means `dram pack validate` accepted the pack with the pattern in it; it is not an evaluation, and only shipped patterns can be. A draft's own files pass the local schema checks, but the CLI never loads it. "Not evaluable" means `dram pack eval` reported every case unevaluable, so the pack-level eval verdict is red by design. Each pattern's `definition.md` names why it is disabled, its missing capabilities and what must be verified before enabling it.

## Patterns

| Source ID | Pattern | Group | Rung | Version | Status |
| --- | --- | --- | --- | --- | --- |
| `brief-it` | Brief It (`drafts/patterns/brief-it`) | Briefing | 1 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (16 of 16 cases unevaluable); disabled |
| `define-done` | Define Done (`drafts/patterns/define-done`) | Briefing | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `plan-first` | Plan First (`drafts/patterns/plan-first`) | Briefing | 3 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |
| `own-the-expectations` | Set the Expectations Yourself (`drafts/patterns/own-the-expectations`) | Briefing | 4 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (12 of 12 cases unevaluable); disabled |
| `give-it-instructions` | [Give It Instructions](../patterns/give-it-instructions/definition.md) | Guides | 1 | 1 | Authored; shipped; binds `repo_file_matches` (declared, not run); structurally valid at `dd4ca25`; not evaluable (16 of 16 cases unevaluable); disabled Ships, bound to `repo_file_matches` (declared, not run). |
| `write-it-down` | Write It Down (`drafts/patterns/write-it-down`) | Guides | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `keep-it-lean` | Keep It Lean (`drafts/patterns/keep-it-lean`) | Guides | 3 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (16 of 16 cases unevaluable); disabled |
| `save-it` | Save It (`drafts/patterns/save-it`) | Guides | 4 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `script-it` | Script It (`drafts/patterns/script-it`) | Guides | 5 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |
| `reuse-your-harness` | Reuse Your Harness (`drafts/patterns/reuse-your-harness`) | Guides | 6 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (12 of 12 cases unevaluable); disabled |
| `fix-the-harness` | Fix the Harness (`drafts/patterns/fix-the-harness`) | Guides | 7 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `clear-between-tasks` | Clear Between Tasks (`drafts/patterns/clear-between-tasks`) | Context | 1 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (16 of 16 cases unevaluable); disabled |
| `hand-it-off` | Hand It Off (`drafts/patterns/hand-it-off`) | Context | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (16 of 16 cases unevaluable); disabled |
| `point-dont-paste` | Point, Don't Paste (`drafts/patterns/point-dont-paste`) | Context | 3 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `prove-it` | Prove It (`drafts/patterns/prove-it`) | Checking the work | 1 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (13 of 13 cases unevaluable); disabled |
| `evidence-not-claims` | Evidence, Not Claims (`drafts/patterns/evidence-not-claims`) | Checking the work | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (17 of 17 cases unevaluable); disabled |
| `checks-by-default` | Checks by Default (`drafts/patterns/checks-by-default`) | Checking the work | 3 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |
| `actionable-failures` | Make Failures Actionable (`drafts/patterns/actionable-failures`) | Checking the work | 4 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |
| `gate-done` | Gate "done" (`drafts/patterns/gate-done`) | Checking the work | 5 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled Draft: `hook_configured` could read a Stop hook, but no detection block expresses the gate. |
| `gate-each-step` | [Gate Each Step](../patterns/gate-each-step/definition.md) | Checking the work | 6 | 1 | Authored; shipped; binds `ci_runs` (pre-commit; runs as a mechanism only); structurally valid at `dd4ca25`; not evaluable (15 of 15 cases unevaluable); disabled Ships, bound to `ci_runs` over pre-commit files (runs as a mechanism only). |
| `back-it-up-in-ci` | [Back It Up in CI](../patterns/back-it-up-in-ci/definition.md) | Checking the work | 7 | 1 | Authored; shipped; binds `ci_runs` (CI files; runs as a mechanism only); structurally valid at `dd4ca25`; not evaluable (16 of 16 cases unevaluable); disabled |
| `second-opinion` | Second Opinion (`drafts/patterns/second-opinion`) | Checking the work | 8 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (16 of 16 cases unevaluable); disabled |
| `test-behaviour` | Test Behaviour (`drafts/patterns/test-behaviour`) | Checking the work | 9 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |
| `schedule-the-clean-up` | Schedule the Clean-up (`drafts/patterns/schedule-the-clean-up`) | Checking the work | 10 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (16 of 16 cases unevaluable); disabled |
| `learn-from-production` | Learn From Production (`drafts/patterns/learn-from-production`) | Checking the work | 11 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |
| `steer` | Steer, Don't Stop (`drafts/patterns/steer`) | Correcting course | 1 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `set-checkpoints` | Set Checkpoints (`drafts/patterns/set-checkpoints`) | Correcting course | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `size-it` | Size It (`drafts/patterns/size-it`) | Delegation | 1 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (13 of 13 cases unevaluable); disabled |
| `split-it-up` | Split It Up (`drafts/patterns/split-it-up`) | Delegation | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (13 of 13 cases unevaluable); disabled |
| `fan-out` | Fan Out (`drafts/patterns/fan-out`) | Delegation | 3 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (13 of 13 cases unevaluable); disabled |
| `hands-off` | Hands Off (`drafts/patterns/hands-off`) | Delegation | 4 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (17 of 17 cases unevaluable); disabled |
| `isolate-the-run` | Isolate the Run (`drafts/patterns/isolate-the-run`) | Delegation | 5 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (18 of 18 cases unevaluable); disabled Draft: no block reads working-copy facts. |
| `two-at-once` | Two at Once (`drafts/patterns/two-at-once`) | Delegation | 6 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (20 of 20 cases unevaluable); disabled |
| `right-size-it` | Right-size It (`drafts/patterns/right-size-it`) | Economics | 1 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `mind-the-cache` | Mind the Cache (`drafts/patterns/mind-the-cache`) | Economics | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled Draft: `cache-rebuild` is only a proposal signal, not a check. |
| `harness-carries-it` | Let the Harness Carry It (`drafts/patterns/harness-carries-it`) | Economics | 3 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (14 of 14 cases unevaluable); disabled |
| `right-cadence` | Check at the Right Cadence (`drafts/patterns/right-cadence`) | Economics | 4 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (13 of 13 cases unevaluable); disabled |
| `keep-secrets-out` | [Keep Secrets Out](../patterns/keep-secrets-out/definition.md) | Safety | 1 | 1 | Authored; shipped; binds `tool_call_matches` (shell reads of secret files); structurally valid at `dd4ca25`; not evaluable (15 of 15 cases unevaluable); disabled Ships, bound to `tool_call_matches` on shell reads of secret files. |
| `scope-permissions` | Scope Permissions (`drafts/patterns/scope-permissions`) | Safety | 2 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled Draft: no block reads allow rules or permission mode. |
| `guard-destructive` | [Guard Destructive Commands](../patterns/guard-destructive/definition.md) | Safety | 3 | 1 | Authored; shipped; binds `tool_call_matches`, `permission_rule`, `hook_configured`; structurally valid at `dd4ca25`; not evaluable (13 of 13 cases unevaluable); disabled Ships, bound to `tool_call_matches`, plus the `permission_rule` and `hook_configured` mechanisms. |
| `sandbox-autonomy` | Sandbox Autonomy (`drafts/patterns/sandbox-autonomy`) | Safety | 4 | 1 | Authored; draft, not packaged (no honest block at `dd4ca25`); not evaluable (15 of 15 cases unevaluable); disabled |

## First activation candidates (future work)

The Infracost Notion page "cli-ai initial implementation" (recorded in this repository's `specs/requirements-evidence.md`) names eight code-checked patterns as the first to enable once their checks are supported. None is enabled here; each still needs the capabilities its definition lists and the evaluation bar below. Four of them ship, bound to the closest blocks at `dd4ca25`; the other four are drafts.

| Source ID | Still needed before Preview |
| --- | --- |
| `give-it-instructions` | Per-session instruction load evidence and provenance, per-repository session counts, file history, a confirmed non-trivial rule, and a runnable gate; [definition](../patterns/give-it-instructions/definition.md#missing-capabilities) |
| `mind-the-cache` | Gap and context facts per return (including cache lifetime), session-start provenance, return pairing, cost reuse, mechanism attribution; definition in `drafts/patterns/mind-the-cache` |
| `gate-done` | Hook execution records, enforcement behaviour, check classification, configuration attribution and history, repository coverage; definition in `drafts/patterns/gate-done` |
| `gate-each-step` | Hook and pre-commit run records with durations, blocking and feedback, bypass detection, check classification, attribution and coverage; [definition](../patterns/gate-each-step/definition.md#missing-capabilities) |
| `keep-secrets-out` | Effective settings per session, local secret-location facts, file-access records, local redaction findings, configuration history; [definition](../patterns/keep-secrets-out/definition.md#missing-capabilities) |
| `scope-permissions` | Effective settings precedence, allow-list semantics, permission mode, run-type attribution, sandbox classification, repository risk facts; definition in `drafts/patterns/scope-permissions` |
| `guard-destructive` | Effective enforcement per mode, destructive-command coverage, invocation and approval records, run-type attribution, configuration history; [definition](../patterns/guard-destructive/definition.md#missing-capabilities) |
| `isolate-the-run` | Historical working-copy facts per session, active-overlap detection, unattended classification, launch attribution; definition in `drafts/patterns/isolate-the-run` |

The second column abbreviates each definition's missing capabilities; the definition's Missing capabilities section is authoritative. `dd4ca25` reaches `continuous` from three mechanism blocks, but only over configuration as it is when Dram runs, so every candidate still needs mechanism evaluation over the history it judges.

## Stable-quality bars (future work)

Retained from the evaluation-readiness requirements. **None has been attempted**: no staff evaluation, field result or model run has happened for any pattern, and no metric here is measured.

| Area | Required evidence |
| --- | --- |
| Copy | Intent, report, coach and guide wording reviewed |
| Guides | Three of three staff users perform the pattern in their real work and receive recognition |
| Model evaluation | Every catalogue case plus at least ten additional staff-history cases labeled by two reviewers; all correct in three runs on the quick model |
| Recognition precision | At most one false recognition among twenty reviewed recognitions (at least 95%) |
| Recognition recall | At least seven of ten deliberately performed instances (at least 70%) |
| Opportunities | At least seventeen of twenty opportunities judged useful; noisy opportunities permit Seen only until fixed |
| Verification | Fabricated/changed quotes, inappropriate attribution and out-of-window evidence rejected |
| Cost | Pattern share of the pass fits the budget at the ninetieth percentile; measure, do not assume |
| Held cases | At least eighteen of twenty applicable held cases correct; every recurrence fixture produces not holding |
| Case advice | At least eighteen of twenty misses have case-specific next-time and preventive advice with a faithful setup prompt |
| Code fixtures | Every evaluable configuration/transcript case correct, without a passing average masking a failure |
| Real configurations | Runs without errors on staff machines; agreement on every result in a sample of twenty |

Preview needs every applicable recognition case for the pattern to run and pass on the pinned CLI first; Stable additionally needs every row above.

## Copy review

**Performed** (2026-11-27, by the building agent, not the owner):

- Automated, all 41 patterns, enforced by `tests/content/`: each guide says detection is not available and that finishing it will not show a recognition; each has a **Done:** step that needs the person's own action on real work, a **Not done yet:** branch, and a stop-when-not-applicable exit; no guide or `text.yaml` offers a destructive copy-paste command (`rm -rf`, `reset --hard`, forced push, permission-skip flags, approve-all); `text.yaml` uses no scoring, ranking, streak, productivity, time-saved or guarantee wording; runtime placeholders are only the supported ones.
- Safety prerequisites checked as required phrases: Hands off (narrowly scoped unattended permissions, never switch checks off), Two at once (separate working copy, Isolate the run first), Fan out (keep permission prompts), Sandbox autonomy (approvals stay on), Schedule the clean-up (no permission bypass), Guard destructive commands (never provoke the guard).
- Every mention of bypassing permissions in guides and copy was read in context (13 lines across 6 patterns): all are cautions or descriptions of a not-holding case, none an instruction.
- Read in full: the Save it and Guard destructive commands guides (real tasks chosen by the person, no manufactured code, explicit stop branches, no destructive testing).

**Outstanding**: owner review of all 41 patterns' intent, report, coach and guide wording, which is the Copy row of the stable bars. Drafting and automated checks are not that review. Applicable semantic decisions (see below) are part of it.

## Unresolved dependencies

- **CLI release**: no tagged Dram release contains the pack loader, so `min_cli` is absent and the pinned revision is the only compatibility evidence.
- **Pattern recognizer**: the pinned CLI runs pack-authored judge prompts only as recommendation proposals, not recognitions; only `tool_call_matches` and `tool_call_sequence` run as fixed checks, and `permission_rule`, `hook_configured` and `ci_runs` only as mechanisms. It already computes many history facts (compaction, context size, cache rebuilds, model, skill runs, declined prompts, jobs, subagents), but as signals for recommendations, which a pattern's detection cannot use. Every pattern needs capabilities the CLI lacks (listed in its definition, with what Dram already computes).
- **Disabled content**: the pinned CLI refuses a pattern that names no detection block, so 36 authored patterns are drafts, not shipped content (see [compatibility](compatibility.md#open-questions)).
- **Verifier**: no recognition verifier for citations, quotes, attribution or windows (see [verification scenarios](verification.md)).
- **Attribution of held cases**: whether a held case must cite the originating configuration is undecided ([evidence](evidence.md#attribution-and-citations)).
- **Progression and outcomes**: stages, the automation gate and the five outcome measures are prose only; the CLI judges `seen` and `continuous` only, and has no implemented outcome measures.
- **Host support**: guide launching, guided-session markers, personalised case rendering and fix-prompt wrappers are host features outside this pack.
- **Publication and trust**: the pack is not published to a registry or signed; registry installation has not been verified (see the repository README). Installed from this repository, it loads only after `dram pack trust glenngillen/core`, labelled unverified.

## Open questions

- Which per-pattern semantic decisions does the owner want settled before the first activation candidate is implemented?
  - evidence: Classification questions (non-trivial instruction files, routine work, meaningful configuration refresh, repeated-correction equivalence) are recorded as pending in `specs/requirements-evidence.md` and in each affected definition.
  - options: Settle them during owner copy review; settle them per pattern when its capability lands.
  - location: core/reference/readiness.md / Copy review
