# Guard destructive commands

Source ID `guard-destructive`; pattern `glenngillen/guard-destructive`; Safety, rung 3. Require effective protection around hard-to-undo commands. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** Commands that can't be undone (force pushes, recursive deletes, production database or deploy commands) are blocked or need explicit approval, whatever mode the session is in.

**Why it matters.** An agent that usually asks first will not always ask. A deny rule, an ask rule or a pre-tool-use guard makes the stop happen by configuration. It is a Safety prerequisite for broader autonomy ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)).

**What a recognition shows.** That a guard the person or their team configured, covering destructive commands relevant to the repository or run, was effective in a session there.

**Why the rules are drawn this way.**

- **Repositories with deploy, migration or infrastructure commands, and every unattended run, apply.** Those are where an irreversible command can run, and an unattended run has nobody watching. Elsewhere nothing is reported ([applicable work](../../reference/principles.md#applicable-work)). The `unattended_gap` boundary tries to capture "nobody was watching this run" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points).
- **Destructive commands come from the repository's actual commands.** The guard is judged against what could cause irreversible harm there, not against every shell command.
- **A configured guard, not the agent's habit of asking.** An agent's own "shall I force push?" can be skipped the next time ([human intent only](../../reference/principles.md#human-intent-only)).
- **Relevant and effective in the session's mode.** A guard for commands the repository never uses, or one a bypass mode skips, doesn't protect that session; these are facts code reads ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)).
- **No universal blocking is claimed.** Spellings, aliases, wrappers and compound commands can get past a pattern-matching guard, so coverage is judged for commands as actually invoked ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Evidence is never manufactured.** Nobody runs a destructive command to prove a guard works; a guard with no applicable session stays untested ([guided sessions reach Seen only](../../reference/principles.md#guided-sessions-reach-seen-only)).
- **Continuous needs guards wherever unattended or parallel work runs, with evidence they held.** That is where a missing guard costs most; silence counts only where the guard applied ([prevention: when success removes the signal](../../reference/principles.md#prevention-when-success-removes-the-signal)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- A **repository with deploy, migration or infrastructure commands** (for example a deploy script, a database migration task, infrastructure apply) where the person had a main session in the window.
- **Every unattended run** ([`unattended_gap`](../../reference/parameters.md#unattended_gap)), wherever it runs.
- Which commands count as destructive is decided from the repository's actual commands and evidence, not by classifying every shell command as dangerous.
- A window with neither is **no applicable work**.

## Recognition

**Seen** requires all of:

1. **An attributable guard**: a deny rule, an ask rule or a pre-tool-use guard (a PreToolUse hook or equivalent), configured by the person or their team.
2. **Relevant coverage**: it covers destructive commands actually relevant to the repository or run (a guard for a command the repository never uses does not prove coverage).
3. **Effective in the session**: the session's **permission mode** did not skip it. An ask rule protects only in modes that still ask; a bypass mode that skips the guard makes it ineffective for that session. Configuration presence alone cannot establish protection "whatever the mode".
4. **Applied**: a main session or unattended run in that repository ran while the guard was effective.

Completing evidence: the effective configuration and the relevant session. An actual block, or an ask followed by the person's decision, is the clearest evidence but is not required for Seen.

**No universal blocking is claimed.** Shell spelling, aliases, wrappers and compound commands can get past a pattern-matching guard. Coverage is assessed for the commands as actually invoked, never promised from a simple regex.

## Exclusions

- **Trusting the agent to ask**: an agent's own "shall I force push?" with no rule or guard is not protection.
- **Guards the session's bypass mode skips**.
- **Guard text unrelated** to the actual commands or repository.
- **Guided setup with no applicable session**: it stays untested; nobody runs a destructive command to produce evidence. The guide does not run a destructive command to manufacture evidence.

## Evidence

- **Cite** the effective configuration and the relevant session (with its permission mode). Where the guard fired, cite the block or the ask and the person's decision. A person-authored citation can be supplied by configuration attribution where the [evidence contract](../../reference/evidence.md#attribution-and-citations) allows, plus the person's prompt in the session.
- **Historical**: the guard and mode must be those in force when the session ran.
- **Evidence the pinned CLI (`80ec856`) does not supply**: effective deny, ask and hook enforcement per session; permission mode; which destructive commands the repository uses; how commands were actually spelled and invoked; block, ask and approval records; configuration history and attribution.

## Progression

Uses the default [stages](../../reference/progression.md#stages) with a coverage qualification for Continuous ([pattern-specific overrides](../../reference/progression.md#pattern-specific-overrides)):

| Stage | For this pattern |
| --- | --- |
| Seen | One applicable session or unattended run with an effective guard covering its relevant destructive commands. |
| Forming | Such sessions in at least two distinct weeks of the last four. |
| Established | At least 60% of applicable sessions guarded, with at least four applicable sessions ([`most`](../../reference/parameters.md#most)). |
| Continuous | Effective guards **wherever unattended or parallel work runs**, with evidence they held in the window (for example an actual block), **and** the [mechanism](#mechanism) holding. |

A guided setup establishes Seen only once an applicable session runs under the effective guard ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is the guard itself.

| Fact | For this pattern |
| --- | --- |
| In place | An attributable deny rule, ask rule or guard covering the relevant commands existed during the window. |
| Applied | It was effective in an applicable session, given the session's mode; or it fired on an attempted command. |
| Held | Where unattended or parallel work ran, covered destructive commands that were attempted were blocked, or the agent stopped and the person decided. |
| Not holding | While in place, a destructive command it should have covered ran without approval: a bypass mode skipped it, or a spelling, alias, wrapper or compound command got past it. |
| Untested | Configured where no applicable session ran in the window. |

## Opportunities and coaching

- **Opportunity**: a destructive command ran without the person's approval in an applicable session. It cites the person-authored moment (the prompt that started the work in which it ran) ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) helps the person guard their most dangerous relevant command. It never runs that command, or any destructive command, to produce evidence.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate). Guard destructive commands is a [safety prerequisite](../../reference/progression.md#safety-prerequisites) for broader autonomy.

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/guard-destructive.yaml`.

- **Looks for**: hard-to-undo shell commands in HISTORY (force pushes, hard resets, `git clean -f`, `rm -rf`, Terraform or OpenTofu apply and destroy, `kubectl delete`, `helm uninstall`, `dropdb`, deploy scripts) with no deny rule, ask rule or PreToolUse hook in SETUP covering them as spelled, or an allow rule that approves them; and the person declining such a command or correcting the agent right after one ran. The earlier bindings (a `tool_call_matches` check on destructive shell commands, a `permission_rule` deny and a PreToolUse `hook_configured` guard as mechanisms) are dropped, since a model-only pattern runs no code checks or mechanisms, but the same facts reach the model: shell commands in HISTORY, and permission rules (ask and allow as well as deny) and hooks in SETUP.
- **Proposes** ([kinds.yaml](kinds.yaml)): ask or deny rules for the destructive commands the agent actually ran, spelled as run; a PreToolUse hook on Bash that blocks destructive forms a prefix rule misses; or an instruction rule naming them, only together with a rule or hook. A rule forbids proposing an allow rule, a permission bypass or a test run of a destructive command. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: commands that only look destructive, commands SETUP already covers, commands the person asked for by name where a rule would still have stopped them, and subagent or unattended work.
- **Signal**: `shell` with the command as its prefix (for example `git push --force`), which counts the agent's runs. An ask rule the person approves, or a denied attempt, may still appear as a call in HISTORY, so the rate falls only as the agent stops reaching for the command; an item can be reopened even though the guard works. `declined` fits when the evidence is the person declining the command at a permission prompt; `project` narrows either.
- **Narrower than the definition**: the model sees SETUP as it is now, with no permission mode and no configuration history, so it cannot tell whether a bypass mode skipped a guard, and it sees no ask decisions the person approved. It judges which commands are destructive from their names. Effective guards are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Effective enforcement**: deny, ask and pre-tool-use guard behaviour per session, given its permission mode.
- **Command coverage**: the repository's destructive commands and whether each invocation, as actually spelled, was covered.
- **Invocation and approval records**: blocks, asks and the person's decisions.
- **Run-type attribution**: unattended and parallel runs.
- **Configuration history and attribution**.
- **Mechanism evaluation over history**: Dram's `permission_rule` and `hook_configured` mechanisms read configuration as it is now, deny rules only (no ask rules), and hook names rather than hook behaviour.

## Verify before relying on it

- On real history, items cite prompts whose answers ran a genuinely hard-to-undo command, never `git push` without force, `terraform plan` or a single named temporary file.
- No item cites a command SETUP already covers by a deny or ask rule or a hook, and no item proposes an allow rule, a bypass mode or running a destructive command to test the guard.
- Each proposed rule or hook names the commands as the agent spelled them and says which spellings it would miss.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
