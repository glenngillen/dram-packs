# Readiness

One row per catalogue pattern, in group and rung order. Every gap behind these statuses is collected in [gaps](gaps.md). The terms are defined in [authoring and readiness](authoring.md#readiness-vocabulary): **authored**, **structurally valid**, **evaluable**, **recommending**, **preview**, **stable**. Each is a separate claim. Every pattern in this delivery is **recommending**: enabled as preview through Dram's `propose` block. None is preview or stable, because none recognizes.

## Versions and evidence

| Item | Value |
| --- | --- |
| Pack | `glenngillen/core` 0.2.0, `channel: dev`, `min_cli: 0.1.0` (see [compatibility](compatibility.md#min_cli)) |
| Pattern versions | `version: 2` for all 42 (the Version column below): version 1 was the disabled recognition content |
| CLI | Dram 0.1.0 (minimum) and 0.1.2 (latest), built from their tags. Earlier checks: `80ec856` (2026-12-08), `dd4ca25` (2026-12-04), `bdea6f6` (2026-11-27). |
| Evaluation date | 2026-12-23 |
| Commands and results | [Compatibility: checks run](compatibility.md#checks-run). `dram pack eval core`: 162 passed, 0 failed, 0 errors, 621 unevaluable; exit 0 (green). |
| Pack-wide rejection scenarios | 8 in [verification scenarios](verification.md), all unevaluable; the recommendation counterparts they have are listed there |

"Evaluable" here means each pattern's propose cases run. They replay hand-recorded model answers, so they test Dram's verification of an answer (citations, the evidence bar, the signal, the vocabulary, the no-grade rule), never whether the model would write it. The recognition cases are all unevaluable.

## Patterns

"Proposes" lists the kinds in each pattern's `kinds.yaml`. "Signals" are the structural signals the judge may cite, besides `none` and `project`; with `none`, an item is closed by hand rather than confirmed by a falling rate.

| Source ID | Pattern | Group | Rung | Proposes | Signals | Version | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `brief-it` | [Brief it](../patterns/brief-it/definition.md) | Briefing | 1 | brief-command, instructions | none | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `define-done` | [Define done](../patterns/define-done/definition.md) | Briefing | 2 | done-when-command, instructions | none | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `plan-first` | [Plan first](../patterns/plan-first/definition.md) | Briefing | 3 | instructions, scope-rule, plan-command, setting | `tool` | 2 | Recommending: 5 propose cases pass; 15 recognition cases unevaluable |
| `own-the-expectations` | [Set the expectations yourself](../patterns/own-the-expectations/definition.md) | Briefing | 4 | instructions, test-first-command | none | 2 | Recommending: 4 propose cases pass; 12 recognition cases unevaluable |
| `give-it-instructions` | [Give it instructions](../patterns/give-it-instructions/definition.md) | Guides | 1 | project-instructions, user-instructions | `tool-error`, `shell` | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `write-it-down` | [Write it down](../patterns/write-it-down/definition.md) | Guides | 2 | instructions, enforcing-hook, remember-command | `shell`, `tool` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `keep-it-lean` | [Keep it lean](../patterns/keep-it-lean/definition.md) | Guides | 3 | reconcile, split, lean-check | `context` | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `save-it` | [Save it](../patterns/save-it/definition.md) | Guides | 4 | new-command, extend-command | none | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `script-it` | [Script it](../patterns/script-it/definition.md) | Guides | 5 | instructions, saved-script, code-tool | `redo`, `shell` | 2 | Recommending: 4 propose cases pass; 15 recognition cases unevaluable |
| `reuse-your-harness` | [Reuse your harness](../patterns/reuse-your-harness/definition.md) | Guides | 6 | user-command, user-rules, user-settings | `skill` | 2 | Recommending: 4 propose cases pass; 12 recognition cases unevaluable |
| `fix-the-harness` | [Fix the harness](../patterns/fix-the-harness/definition.md) | Guides | 7 | instructions, check, hook | `redo`, `shell`, `tool-error` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `clear-between-tasks` | [Clear Between Tasks](../patterns/clear-between-tasks/definition.md) | Context | 1 | instructions, next-task-command | `context`, `compaction` | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `hand-it-off` | [Hand It Off](../patterns/hand-it-off/definition.md) | Context | 2 | handoff-command, handoff-hook, instructions | `context`, `compaction` | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `point-dont-paste` | [Point, Don't Paste](../patterns/point-dont-paste/definition.md) | Context | 3 | codebase-map, log-excerpt | `tool`, `shell` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `prove-it` | [Prove It](../patterns/prove-it/definition.md) | Checking the work | 1 | instructions, proof-command, visual-check | none | 2 | Recommending: 4 propose cases pass; 13 recognition cases unevaluable |
| `evidence-not-claims` | [Evidence, Not Claims](../patterns/evidence-not-claims/definition.md) | Checking the work | 2 | instructions, stop-hook | none | 2 | Recommending: 3 propose cases pass; 17 recognition cases unevaluable |
| `checks-by-default` | [Checks by Default](../patterns/checks-by-default/definition.md) | Checking the work | 3 | instructions, post-edit-hook | `tool-error` | 2 | Recommending: 3 propose cases pass; 15 recognition cases unevaluable |
| `actionable-failures` | [Make Failures Actionable](../patterns/actionable-failures/definition.md) | Checking the work | 4 | feedback-hook, check-script, instructions | `tool-error`, `redo` | 2 | Recommending: 4 propose cases pass; 15 recognition cases unevaluable |
| `gate-done` | [Gate "done"](../patterns/gate-done/definition.md) | Checking the work | 5 | stop-hook, gate-script | `tool-error` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `gate-each-step` | [Gate Each Step](../patterns/gate-each-step/definition.md) | Checking the work | 6 | post-edit-hook, pre-commit-check | `tool-error`, `redo` | 2 | Recommending: 4 propose cases pass; 15 recognition cases unevaluable |
| `back-it-up-in-ci` | [Back It Up in CI](../patterns/back-it-up-in-ci/definition.md) | Checking the work | 7 | instructions, push-guard, pr-command | `shell` | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `second-opinion` | [Second Opinion](../patterns/second-opinion/definition.md) | Checking the work | 8 | reviewer-agent, review-command, instructions | none | 2 | Recommending: 3 propose cases pass; 16 recognition cases unevaluable |
| `test-behaviour` | [Test Behaviour](../patterns/test-behaviour/definition.md) | Checking the work | 9 | instructions, contract-command, hook | none | 2 | Recommending: 3 propose cases pass; 15 recognition cases unevaluable |
| `schedule-the-clean-up` | [Schedule the Clean-up](../patterns/schedule-the-clean-up/definition.md) | Checking the work | 10 | scheduled-job, chore-command, permissions | `skill`, `shell` | 2 | Recommending: 4 propose cases pass; 16 recognition cases unevaluable |
| `learn-from-production` | [Learn From Production](../patterns/learn-from-production/definition.md) | Checking the work | 11 | instructions, prod-fix-command | none | 2 | Recommending: 3 propose cases pass; 15 recognition cases unevaluable |
| `steer` | [Steer, Don't Stop](../patterns/steer/definition.md) | Correcting course | 1 | instructions, redirect-command | none | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `set-checkpoints` | [Set Checkpoints](../patterns/set-checkpoints/definition.md) | Correcting course | 2 | instructions, ask-rule, gate-hook | `declined`, `shell` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `let-it-finish` | [Let It Finish](../patterns/let-it-finish/definition.md) | Correcting course | 3 | instructions, run-command | `short-prompt` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `size-it` | [Size It](../patterns/size-it/definition.md) | Delegation | 1 | instructions, breakdown-command | `compaction`, `context` | 2 | Recommending: 4 propose cases pass; 13 recognition cases unevaluable |
| `split-it-up` | [Split It Up](../patterns/split-it-up/definition.md) | Delegation | 2 | subagent, instructions, forked-command | `context`, `compaction` | 2 | Recommending: 4 propose cases pass; 13 recognition cases unevaluable |
| `fan-out` | [Fan Out](../patterns/fan-out/definition.md) | Delegation | 3 | fan-out-command, instructions, subagent | `background-unseen` | 2 | Recommending: 5 propose cases pass; 13 recognition cases unevaluable |
| `hands-off` | [Hands Off](../patterns/hands-off/definition.md) | Delegation | 4 | headless-run, permissions | `skill` | 2 | Recommending: 4 propose cases pass; 17 recognition cases unevaluable |
| `isolate-the-run` | [Isolate the Run](../patterns/isolate-the-run/definition.md) | Delegation | 5 | worktree-command, instructions, hook | none | 2 | Recommending: 3 propose cases pass; 18 recognition cases unevaluable |
| `two-at-once` | [Two at Once](../patterns/two-at-once/definition.md) | Delegation | 6 | side-task-script, worktree-command | none | 2 | Recommending: 3 propose cases pass; 20 recognition cases unevaluable |
| `right-size-it` | [Right-size It](../patterns/right-size-it/definition.md) | Economics | 1 | routine-command, default-model, routine-effort | `model`, `model-switch` | 2 | Recommending: 5 propose cases pass; 14 recognition cases unevaluable |
| `mind-the-cache` | [Mind the Cache](../patterns/mind-the-cache/definition.md) | Economics | 2 | handoff-command, instructions, resume-hook | `cache-rebuild`, `context` | 2 | Recommending: 4 propose cases pass; 15 recognition cases unevaluable |
| `harness-carries-it` | [Let the Harness Carry It](../patterns/harness-carries-it/definition.md) | Economics | 3 | gated-command, instructions | `model` | 2 | Recommending: 4 propose cases pass; 14 recognition cases unevaluable |
| `right-cadence` | [Check at the Right Cadence](../patterns/right-cadence/definition.md) | Economics | 4 | instructions, parallel-suite, hook-cadence | none | 2 | Recommending: 3 propose cases pass; 13 recognition cases unevaluable |
| `keep-secrets-out` | [Keep Secrets Out](../patterns/keep-secrets-out/definition.md) | Safety | 1 | deny-rule, read-guard-hook, prompt-hook | `shell`, `tool`, `declined` | 2 | Recommending: 4 propose cases pass; 15 recognition cases unevaluable |
| `scope-permissions` | [Scope Permissions](../patterns/scope-permissions/definition.md) | Safety | 2 | scoped-permissions, replace-broad-allow | `declined`, `shell` | 2 | Recommending: 4 propose cases pass; 15 recognition cases unevaluable |
| `guard-destructive` | [Guard Destructive Commands](../patterns/guard-destructive/definition.md) | Safety | 3 | ask-rule, guard-hook, instructions | `shell`, `declined` | 2 | Recommending: 4 propose cases pass; 13 recognition cases unevaluable |
| `sandbox-autonomy` | [Sandbox Autonomy](../patterns/sandbox-autonomy/definition.md) | Safety | 4 | sandbox-runner, devcontainer, sandbox-setting | `job` | 2 | Recommending: 3 propose cases pass; 15 recognition cases unevaluable |

## Where suggestions rest on weak evidence

From authoring each spec. The judge sees prompt text, the start of each reply, tool names, each shell command as its program and subcommand only (`git push`, `cat`: no arguments, flags or file paths), per-prompt flags, and SETUP as it is now; nothing else. A file, flag or branch is visible only where a prompt or reply names it, which affects Keep secrets out, Guard destructive commands, Back it up in CI and anything about test files most. Each definition's Detection section has the detail.

| Pattern | What a suggestion rests on, and its weakness |
| --- | --- |
| `reuse-your-harness` | Weakest of the Guides. SETUP gives names, not content or origin, so a "copy" is inferred from matching names plus prompts about copying, which the definition says not to infer sharing from. No signal can confirm a fix. |
| `isolate-the-run`, `two-at-once`, `sandbox-autonomy` | Worktree, clone, container and overlap facts are invisible. Suggestions need the person to describe a collision, or infer "ran on the host" from commands. Most cases produce nothing. |
| `prove-it`, `checks-by-default` | Overlap heavily. In Prove it the person's own requests for proof, which the definition credits, become the evidence, so people who already ask get the suggestion. |
| `evidence-not-claims`, `actionable-failures` | No tool output: a false claim is caught only when the check command itself failed; a useless failure message is inferred from the reply and the person's correction. |
| `own-the-expectations`, `test-behaviour`, `learn-from-production` | Depend on the person saying in a prompt that a test asserted the bug, a caller broke, or the text came from production. |
| `steer`, `brief-it`, `define-done` | Judged from prompt text alone; interruptions are not in HISTORY. Closed by hand. |
| `let-it-finish` | HISTORY holds only the start of a reply, so a question at the end of a long one is missed. `short-prompt` also counts other short prompts. |
| `prove-it` (visual check), `right-size-it` (lower effort) | Whether the agent looked at a page is inferred from tool names and the reply. Effort is visible only as the current setting, never per prompt. Both are closed by hand. |
| `keep-secrets-out`, `guard-destructive` | The `shell` signal counts attempts. An attempt a guard blocks or the person approves still appears, so the rate may not fall after a correct fix, and Dram could reopen the item. |
| `scope-permissions` | Approvals and permission mode are invisible; repeated declines are the structural evidence, narrower than the definition's opportunity. |
| `back-it-up-in-ci`, `gate-each-step` | SETUP holds no CI or pre-commit files. Back it up in CI sees only direct pushes by branch name. Gate each step relies on `tool-error` falling once a hook runs the check. |
| `clear-between-tasks`, `hand-it-off`, `size-it`, `split-it-up`, `keep-it-lean` | Context and compaction signals also fall for unrelated reasons (shorter sessions, compaction settings). Keep it lean's context size includes system prompt, tools and MCP servers, not only instructions. |
| `right-cadence` | Hook runs are invisible, so it can only suggest lighter step checks on premium-model work, keeping the final gate. |
| `right-size-it`, `harness-carries-it` | Overlap; a subagent's calls do not move the `model` signal, so both propose commands with `model` front matter rather than subagents. |
| `schedule-the-clean-up`, `hands-off` | Propose a cron line or CI schedule, slightly outside "agent setup". A `skill` signal counts only hand runs, since Dram files headless sessions as jobs. |
| `mind-the-cache` | Uses Dram's idle-rebuild detection, not the definition's one-hour gap and 150,000-token size. |

## First activation candidates (future work)

The Infracost Notion page "cli-ai initial implementation" (recorded in this repository's `specs/requirements-evidence.md`) names eight code-checked patterns as the first to enable once their checks are supported. None recognizes yet (each recommends through `propose`); each still needs the capabilities its definition lists and the evaluation bar below. Four of them ship, bound to the closest blocks at `dd4ca25`; the other four are drafts.

| Source ID | Still needed before recognition (Preview) |
| --- | --- |
| `give-it-instructions` | Per-session instruction load evidence and provenance, per-repository session counts, file history, a confirmed non-trivial rule, and a runnable gate; [definition](../patterns/give-it-instructions/definition.md#missing-capabilities) |
| `mind-the-cache` | Gap and context facts per return (including cache lifetime), session-start provenance, return pairing, cost reuse, mechanism attribution; [definition](../patterns/mind-the-cache/definition.md#missing-capabilities) |
| `gate-done` | Hook execution records, enforcement behaviour, check classification, configuration attribution and history, repository coverage; [definition](../patterns/gate-done/definition.md#missing-capabilities) |
| `gate-each-step` | Hook and pre-commit run records with durations, blocking and feedback, bypass detection, check classification, attribution and coverage; [definition](../patterns/gate-each-step/definition.md#missing-capabilities) |
| `keep-secrets-out` | Effective settings per session, local secret-location facts, file-access records, local redaction findings, configuration history; [definition](../patterns/keep-secrets-out/definition.md#missing-capabilities) |
| `scope-permissions` | Effective settings precedence, allow-list semantics, permission mode, run-type attribution, sandbox classification, repository risk facts; [definition](../patterns/scope-permissions/definition.md#missing-capabilities) |
| `guard-destructive` | Effective enforcement per mode, destructive-command coverage, invocation and approval records, run-type attribution, configuration history; [definition](../patterns/guard-destructive/definition.md#missing-capabilities) |
| `isolate-the-run` | Historical working-copy facts per session, active-overlap detection, unattended classification, launch attribution; [definition](../patterns/isolate-the-run/definition.md#missing-capabilities) |

The second column abbreviates each definition's missing capabilities; the definition's Missing capabilities section is authoritative. At 0.1.0 a pattern with only a model block runs no code checks or mechanisms, so none of them reaches `continuous`; each candidate still needs its recognition capabilities.


## Stable-quality bars (future work)

Retained from the evaluation-readiness requirements. **None has been attempted**: no staff evaluation or field result exists for any pattern, no prompt has been run against real history, and no metric here is measured.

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

Preview needs every applicable recognition case for the pattern to run and pass on the pinned CLI first; Stable additionally needs every row above. Several rows apply to recommendations as they are: Cost (one call per pattern), Opportunities (are suggestions useful?) and Real configurations.


## Copy review

**Performed** (2026-11-27 and 2026-12-08, by the building agents, not the owner):

- Automated, all 42 patterns, enforced by `tests/content/`: each guide says Dram suggests but does not recognize, so finishing it will not show a recognition; each has a **Done:** step that needs the person's own action on real work, a **Not done yet:** branch, and a stop-when-not-applicable exit; no guide or copy offers a destructive command to paste; `text.yaml` uses no grade, score, rank or promise language; every judge prompt carries the CLI's placeholders and says never to propose a habit alone.
- Safety prerequisites checked as required phrases: Hands off (narrowly scoped unattended permissions, never switch checks off), Two at once (separate working copy, Isolate the run first), Fan out (keep permission prompts), Sandbox autonomy (approvals stay on), Schedule the clean-up (no permission bypass), Guard destructive commands (never run a destructive command to try it). The Safety and autonomy specs add prompt rules against proposing permission bypass.
- Recorded answers in the propose cases were written to the person as "you", with no figures and no grade words; Dram rejects an item that breaks the no-grade rule.

**Outstanding**: owner review of all 42 patterns' intent, report, coach and guide wording, and now of each judge prompt (`authoring/propose/<id>.yaml`), which is the Copy row of the stable bars. A trial on real history is the only check of whether the prompts produce useful suggestions.

## Unresolved dependencies

- **CLI release**: `min_cli` is 0.1.0, so nothing a later Dram adds can be used without raising it. Compatibility was checked on builds from the release tags, not the downloaded binaries.
- **Pattern recognizer**: `propose` proposes setup changes and cannot credit the person, so Seen, Forming, Established and Continuous are not reported. Recognition needs a recognition mode, a quote verifier, and the facts each definition lists.
- **Habit suggestions**: Dram hands every item to the agent as "Make this change to my AI agent setup", so a pattern cannot suggest a habit on its own; it proposes the setup change that carries it.
- **Cost**: each enabled pattern is one model call per account per refresh, on `claude-opus-5-5` by default, within the added-pack budget share; about $2.72 per pattern per refresh on one machine. See [gaps](gaps.md#cost).
- **Verifier**: no recognition verifier for citations, quotes, attribution or windows (see [verification scenarios](verification.md)); recommendations drop a fabricated citation rather than rejecting the item.
- **Attribution of held cases**: whether a held case must cite the originating configuration is undecided ([evidence](evidence.md#attribution-and-citations)).
- **Progression and outcomes**: stages, the automation gate and the five outcome measures are prose only; the CLI has no implemented outcome measures.
- **Host support**: guide launching, guided-session markers and personalised case rendering are host features outside this pack.
- **Publication and trust**: the pack is not published to a registry or signed; registry installation has not been verified (see the repository README). Installed from this repository, it loads only after `dram pack trust glenngillen/core`, labelled unverified.

## Open questions

- Which per-pattern semantic decisions does the owner want settled before the first activation candidate is implemented?
  - evidence: Classification questions (non-trivial instruction files, routine work, meaningful configuration refresh, repeated-correction equivalence) are recorded as pending in `specs/requirements-evidence.md` and in each affected definition.
  - options: Settle them during owner copy review; settle them per pattern when its capability lands.
  - location: core/reference/readiness.md / Copy review
- Which patterns' suggestions are worth keeping, and should each group's patterns share one call?
  - evidence: Every pattern is its own `propose` call per account per refresh, inside the added-pack budget share; none has been run on real history.
  - options: Trial the pack on staff history and keep the patterns whose suggestions are useful; merge each group's patterns into one propose pattern whose kinds are that group's patterns; keep one per pattern.
  - location: core/reference/readiness.md / Where suggestions rest on weak evidence
