# Scope permissions

Source ID `scope-permissions`; pattern `glenngillen/scope-permissions`; Safety, rung 2. Grant the tools/commands the work needs without broad approval. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The agent is allowed what the work needs and no more: an allowlist of commands and tools, rather than approving everything or skipping permissions.

**Why it matters.** Bypassing permissions on the person's own machine lets one wrong command reach their credentials, production access and other projects. A short allow list of the commands the work really needs keeps the prompts down without handing over everything. It is a Safety prerequisite for unattended work ([Hands off](../hands-off/definition.md)) and broader autonomy ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)).

**What a recognition shows.** That a session actually ran under a scoped allow list the person or their team configured, in a normal approval mode.

**Why the rules are drawn this way.**

- **Every main session applies, unattended ones most.** Permissions matter wherever the agent runs; an unattended run has nobody to catch a wrong command. The `unattended_gap` boundary tries to capture "nobody was watching this run" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points).
- **Sandboxed bypass is neutral here.** Recorded decision: a bypassed session inside a qualifying sandbox is neither credit nor a miss for this pattern, and is recognized only by [Sandbox autonomy](../sandbox-autonomy/definition.md). A bypassed session in an unknown environment is unassessed ([missing is not low](../../reference/principles.md#missing-is-not-low)).
- **Scoped, not everything.** An entry that approves every command (`Bash(*)`) is the same as approving everything, which is what the pattern replaces. No breadth metric is defined, so a non-empty list is not assumed to be least privilege.
- **Effective after precedence, and not bypassed.** A narrow file overridden by a broader setting, or skipped by a bypass mode, protects nothing; these are facts code reads ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest), [false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **Configured by the person or their team** ([human intent only](../../reference/principles.md#human-intent-only)).
- **Run scope is recorded.** Hands off needs this pattern Seen for unattended runs specifically, so interactive-only recognition must be distinguishable ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)).
- **Continuous needs every applicable session scoped, unattended ones included.** One bypassed session is enough for a wrong command to reach everything ([stages](../../reference/principles.md#stages)).
- **The opportunity is bypass where it matters most.** It points at bypass outside a sandbox in a repository with production access or deploy scripts, the case the source's coaching names; an unrestricted allow list is not recognized but is not reported as an opportunity on its own.

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- **Every main session** in the window, interactive or **unattended** ([`unattended_gap`](../../reference/parameters.md#unattended_gap)); unattended work matters most.
- **Excluded (neutral)**: a session that bypassed permissions (approval-skipping modes such as Claude Code's `bypassPermissions` / `--dangerously-skip-permissions`, or Codex's approval-skipping flags) **inside a qualifying sandbox**. User decision: it is neither credit nor a miss here, it does not count against Continuous coverage, and it is recognized only by [Sandbox autonomy](../sandbox-autonomy/definition.md).
- A bypassed session whose execution environment is **unknown** cannot be classified as sandboxed or not: it is unassessed, not applicable work and not a miss.
- A window with no main sessions is **no applicable work**.

## Recognition

**Seen** requires all of:

1. **An attributable allow list**: configured by the person or their team.
2. **Scoped**: it approves specific commands and tools the work needs (for example running the tests, `git status`). An unrestricted entry (`Bash(*)`, or any wildcard that approves every command) is not scoped. No universal breadth metric is defined, and a non-empty list is not assumed to be least privilege.
3. **Effective**: after **settings precedence** across every loaded source, the session actually ran under that scoped list. A restrictive file that a broader user, project or local setting **overrides** is insufficient.
4. **Not bypassed**: the session ran in a normal approval mode, not a permission-bypass mode.

Completing evidence: the effective configuration and the session's permission mode. The **run scope** (interactive or unattended) is recorded with the recognition, so that [Hands off](../hands-off/definition.md) suggestions can require this pattern Seen specifically for unattended work.

## Exclusions

- **Unrestricted allow lists** such as `Bash(*)`.
- **Permission bypass** outside a qualifying sandbox (an opportunity where the coaching trigger applies).
- **Sandboxed bypass**: neutral, excluded from applicable work; this pattern is never awarded merely because a run is sandboxed.
- **Overridden scoped files**: a narrow list that a broader effective setting supersedes.
- **Guided permission edits** without an observed scoped session.

## Evidence

- **Cite** the effective configuration (sources and the entries in force) and the session's permission mode and run type. A person-authored citation can be supplied by configuration attribution where the [evidence contract](../../reference/evidence.md#attribution-and-citations) allows, plus the person's launch or first prompt in the session.
- **Historical**: the configuration and mode must be those in force when the session ran; current settings cannot prove a past session.
- **Evidence the pinned CLI does not supply**: effective settings per session after precedence; allow-list semantics (what an entry approves); permission mode per session; run-type attribution (interactive, unattended, launched by software on its own behalf); sandbox classification of the execution environment; repository facts such as production access or deploy scripts for coaching.

## Progression

Uses the default [stages](../../reference/progression.md#stages) with a coverage qualification for Continuous ([pattern-specific overrides](../../reference/progression.md#pattern-specific-overrides)):

| Stage | For this pattern |
| --- | --- |
| Seen | One applicable session under an effective scoped allow list without bypass. The run scope is recorded. |
| Forming | Such sessions in at least two distinct weeks of the last four. |
| Established | At least 60% of applicable sessions, with at least four applicable sessions ([`most`](../../reference/parameters.md#most)). |
| Continuous | **All** applicable sessions, unattended ones included, under scoped permissions through an applied and holding configuration. Coverage alone is not advertised as enough: the [mechanism](#mechanism) must hold. |

Sandboxed bypassed sessions are excluded from every denominator. A guided edit establishes Seen only once a scoped session is observed ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is the scoped permission configuration.

| Fact | For this pattern |
| --- | --- |
| In place | An attributable scoped allow list existed during the window for the repositories or user. |
| Applied | Sessions actually ran under it as the effective configuration. |
| Held | Every applicable session, including unattended ones, ran scoped and without bypass, and no broader entry took effect. |
| Not holding | While in place, a session bypassed permissions outside a sandbox, or a broader setting overrode the scoped list. |
| Untested | Configured for a repository with no session in the window. |

## Opportunities and coaching

- **Opportunity**: a session bypassed permissions **outside a sandbox** in a repository with production access or deploy scripts. It cites the person-authored moment (the attributable launch, or the first prompt of that session) ([opportunities](../../reference/evidence.md#opportunities)). The same bypass inside a qualifying sandbox is not an opportunity.
- An unrestricted allow list is not recognized; it is not reported as an opportunity on its own, because the coaching trigger is bypass.
- **Coaching**: the [guide](guide.md) identifies the commands the person actually approves often and lets them request a narrow allow list.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate). Scope permissions is a [safety prerequisite](../../reference/progression.md#safety-prerequisites) for Hands off (scoped unattended permissions) and for broader autonomy; that prerequisite is prose, not a `requires` binding.

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/scope-permissions.yaml`.

- **Looks for**: the person declining the same kind of command at permission prompts across sessions (new package installs, network calls, pushes, edits outside the project), and SETUP permissions that approve everything or nearly everything (`Bash(*)`, a bare tool name in `allow`, `"defaultMode": "bypassPermissions"`) while HISTORY shows the work used a small, repeated set of commands.
- **Proposes** ([kinds.yaml](kinds.yaml)): a permissions block with a narrow allow list of the commands the work actually ran and deny rules for the requests the person kept refusing, or a change that replaces a broad allow entry or bypass mode with those specific commands. A rule forbids proposing a bypass, a wildcard allow or an allow rule for a destructive command. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: single declines, declines followed by a different instruction for the same command, commands SETUP already scopes, projects whose SETUP runs agents in a sandbox (that bypass belongs to [Sandbox autonomy](../sandbox-autonomy/definition.md)), and subagent or unattended work.
- **Signal**: `declined` (with the tool name, usually `Bash`), which counts the prompts the person refuses and should fall once deny rules settle them. A broad allow list or bypass setting has no structural test and uses `none`. `shell` and `project` are also offered.
- **Narrower than the definition**: the definition's opportunity is bypass outside a sandbox in a risky repository. The model sees `defaultMode` in SETUP as it is now but not each session's permission mode, approvals the person granted, settings precedence or the execution environment, so it cannot tell host bypass from sandboxed bypass in history. Its strongest structural evidence is repeated declines, which show the person refusing requests rather than approving too many. Scoped sessions are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Effective settings precedence** per session across all loaded sources.
- **Allow-list semantics**: what each entry approves, including wildcards.
- **Permission mode** per session (normal, bypass).
- **Run-type attribution**: interactive versus unattended, and who launched it.
- **Sandbox classification** of the execution environment, shared with Sandbox autonomy.
- **Repository risk facts** (production access, deploy scripts) for the coaching trigger.
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite recurring declines of the same kind of command, or prompts showing the narrow set of commands the work used under a broad allow list, never a single decline.
- No item proposes `bypassPermissions`, a wildcard allow such as `Bash(*)` or an allow rule for a command that deletes, force-pushes, deploys or reaches production.
- Each proposed allow list names only commands HISTORY shows the work ran, and each deny rule matches the commands the person declined.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
