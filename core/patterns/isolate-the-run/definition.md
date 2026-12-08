# Isolate the run

Source ID `isolate-the-run`; pattern `glenngillen/isolate-the-run`; Delegation, rung 5. Keep unattended or parallel runs from interfering with other working copies. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** Unattended and parallel runs each get their own separate working copy (a worktree, clone, container or VM), so they can't trample each other or the person's working copy. The source also allowed a separate branch; a recorded decision removed it.

**Why it matters.** Two agents editing the same directory overwrite each other's files and mix their changes. A separate working copy keeps each run's changes apart, and it is what makes parallel and unattended work safe to suggest ([Two at once](../two-at-once/definition.md) depends on it).

**What a recognition shows.** That an unattended or actively parallel run actually ran in its own separate working copy, shown by the environment recorded when it ran.

**Why the rules are drawn this way.**

- **Only unattended runs and actively overlapping sessions apply.** Those are the runs that can trample other work. The `unattended_gap` boundary tries to capture "nobody was watching this run" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Without either, nothing is reported ([applicable work](../../reference/principles.md#applicable-work)).
- **Idle sessions don't create overlap.** A session open but doing nothing cannot change the other's files, so it does not make a run parallel.
- **Only a separate working copy counts; branch-only separation does not.** Recorded decision. Different branches in one directory still share the same files on disk: switching branches in one session rewrites the files another agent is working on, mid-cycle. Two branches can only be worked on at once from different copies.
- **The working copy must be used.** A worktree created and never used for an applicable run isolates nothing.
- **Environment facts, not path names.** A path that looks like a worktree is not proof, and unknown environments are unassessed, never assumed isolated ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses), [missing is not low](../../reference/principles.md#missing-is-not-low)). These are facts, so code checks them ([code checks facts; a model judges the rest](../../reference/principles.md#code-checks-facts-a-model-judges-the-rest)).
- **Continuous needs an owned mechanism.** A command, script or devcontainer that gives every run its own copy; consistent manual separation reaches at most Established ([stages](../../reference/principles.md#stages)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- **Unattended runs**: headless, or interactive with at least 15 minutes (inclusive) of continued agent work without a person prompt ([`unattended_gap`](../../reference/parameters.md#unattended_gap)).
- **Actively overlapping sessions**: two or more of the person's main sessions in the same repository with agent work (edits or tool activity) in overlapping minutes. **Idle sessions alone do not establish overlap**: a session open but doing nothing is not active.
- Subagents of a session are not separate sessions here ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with neither is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs an applicable run that **actually ran in its own separate working copy**, one of:

- a **git worktree** separate from the other active session's directory;
- a **separate clone** of the repository;
- a **container or devcontainer with its own checkout**;
- a **VM or remote sandbox** with its own checkout.

Completing evidence: the **session header showing its environment** (working directory, worktree or container facts) for the run, with **launch attribution** where necessary (for example that a container was started by the person's script).

**Decided**: only a separate working copy counts. The source's "distinct branch" wording is superseded: two sessions on different branches in one shared directory are **not** isolated, because switching branches rewrites the same files.

## Exclusions

- **Two sessions sharing the same directory**, on the same branch or on different branches.
- **Unused worktrees**: a worktree or clone that was created but no applicable run used it.
- **A path string that resembles a worktree** (for example `../app-worktrees/fix`) without an environment fact that it is a separate working copy: not proof.
- **Idle overlap**: an open but inactive session does not make the other run "parallel".
- **Guided worktree creation** without a qualifying run in it.

## Evidence

- **Cite** the session header (environment facts) of the isolated run and, for overlapping work, the other active session's header and an overlapping action in each. Where launch attribution matters (a container or script), cite the attributable launch.
- **Historical**: the environment facts must be those recorded when the session ran, not today's directory layout.
- Unknown environment (no working-directory or worktree facts recorded) is [insufficient](../../reference/evidence.md#insufficient-evidence): unassessed, never a miss and never assumed isolated.
- **Evidence the pinned CLI does not supply**: historical worktree, clone, container and VM facts per session; active-overlap timing across sessions; unattended classification; launch attribution for scripts and containers.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One applicable run in its own separate working copy. |
| Forming | Isolated applicable runs in at least two distinct weeks of the last four. |
| Established | At least 60% of applicable runs isolated, with at least four applicable runs ([`most`](../../reference/parameters.md#most)). |
| Continuous | Every unattended or parallel run isolated through an owned mechanism, in place, applied and holding (see [mechanism](#mechanism)). |

Coincidental manual separation, however consistent, reaches at most Established: Continuous needs a mechanism. A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is an **owned command, script or devcontainer configuration** that gives each unattended or parallel run its own working copy.

| Fact | For this pattern |
| --- | --- |
| In place | The attributable command, script or devcontainer configuration existed during the window. |
| Applied | Unattended or parallel runs in the window were actually started through it. |
| Held | Every unattended or parallel run in the window ran in its own working copy. |
| Not holding | While it was in place, an unattended or parallel run still shared a working copy with another active session (for example the script fell back to the main checkout). |
| Untested | Configured but no run used it in the window. |

## Opportunities and coaching

- **Opportunity**: simultaneous agent edits in one working copy: an unattended run or two active sessions sharing a directory (on any branches). It cites the person-authored prompt that started the second session's work or launched the unattended run ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) has the person create a worktree and actually use it for a real qualifying task.
- This pattern is the prerequisite for suggesting Two at once ([safety prerequisites](../../reference/progression.md#safety-prerequisites)).
- `automate` advice (an owned command or script that isolates every run) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/isolate-the-run.yaml`.

- **Looks for**: prompts in which the person reports that an agent run collided with other work in the same checkout: their uncommitted changes overwritten or swept into the agent's commit, a branch switched or stashed under them, edits mixed, the same migration number taken twice; and the same collision coming back across sessions in one project. These are the visible symptom of the [opportunity](#opportunities-and-coaching) this definition names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a command or skill that creates a git worktree for a parallel or unattended task, a rule that such work happens in its own worktree and the agent never switches branches, stashes or commits others' files in a shared checkout, or a PreToolUse hook that blocks those git commands in the main checkout. A prompt rule forbids proposing anything that discards the person's uncommitted changes. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: conflicts with teammates' pushed work, pull or rebase conflicts and CI failures; a session undoing its own edit; collisions made by hand outside any agent run; guesses from directory names; and unattended or subagent work.
- **Signal**: `none`, so an item is closed by hand. `project` narrows it to one project. No signal counts runs sharing a checkout, so Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: much narrower. HISTORY has no worktree, clone or container facts and no measure of active overlap between sessions, so the model sees only collisions the person described in a prompt; runs that shared a checkout without visible damage produce no item. Isolated runs are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Historical environment facts** per session: working directory, whether it is a worktree, clone, container or VM checkout, and which other sessions shared it.
- **Active-overlap detection**: overlapping minutes with agent activity in each session, distinct from idle open sessions.
- **Unattended classification** against `unattended_gap`.
- **Launch attribution** for scripts, containers and devcontainers.
- **Mechanism evaluation**: nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite prompts in which the person describes a collision between runs in one checkout, not teammates' merge conflicts or CI failures.
- No item is proposed from directory names or session timing alone.
- No proposed change stashes, resets or deletes the person's uncommitted changes, and a proposed hook blocks only in the main checkout.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
