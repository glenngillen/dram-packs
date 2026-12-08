# Two at once

Source ID `two-at-once`; pattern `glenngillen/two-at-once`; Delegation, rung 6. Use waiting time for independent work in another isolated active session. Intended recognition: model judgement combined with timing facts. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern. Its recommendation prompt is [judge.md](judge.md), generated from the repository's `authoring/propose/` spec.

## Intent

**What it's for.** While one session works, the person runs another on something else.

**Why it matters.** A long agent turn is waiting time. An independent task in a second session can use it, but only in its own working copy, so neither session changes the other's files.

**What a recognition shows.** That during a long turn, two of the person's sessions, each in its own working copy and at least one interactive, were both making real edits in the same minutes.

**Why the rules are drawn this way.**

- **Only long turns apply.** The pattern is about using time the person would otherwise spend waiting. The five-minute `long_turn` boundary (from a recorded decision) tries to capture "the person was actually waiting" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Overlaps only during shorter turns are outside applicable work, not a miss ([applicable work](../../reference/principles.md#applicable-work)).
- **Each session in its own separate working copy.** Recorded decision: branch-only separation does not count. Different branches in one directory share the same files on disk, so one session changes the files the other agent is working on, mid-cycle ([Isolate the run](../isolate-the-run/definition.md#recognition)).
- **Both sessions editing during the overlap.** Two sessions open at the same time are not two sessions working; an idle session doesn't use the waiting time. Session intervals alone would overcount ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **At least one interactive, each started by a person prompt.** The pattern is the person running two pieces of work, not unattended runs alone ([human intent only](../../reference/principles.md#human-intent-only)).
- **A session plus its own subagent is excluded.** A subagent is part of one session's work, not a second session the person runs ([Split it up](../split-it-up/definition.md) covers that).
- **Paired evidence from both sessions.** One side's evidence cannot show both were working; a gap in either is unassessed, not a miss ([missing is not low](../../reference/principles.md#missing-is-not-low)).
- **Not suggested until Isolate the run is Seen.** Suggesting parallel sessions without isolation would invite two agents into one working copy ([autonomy and safety advance together](../../reference/principles.md#autonomy-and-safety-advance-together)).
- **Continuous needs an owned command or script that starts isolated sessions** ([stages](../../reference/principles.md#stages)).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- An **agent turn running at least 5 minutes** (five minutes, inclusive) while the person waits ([`long_turn`](../../reference/parameters.md#long_turn)) in one of the person's main sessions. A 4-minute turn is not applicable; exactly 5 minutes is.
- Subagents and sidechains are not main sessions ([evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- A window with no such turn is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen** needs all of, as **paired evidence**:

1. **Two main sessions**, each in its own **separate working copy** as defined in [Isolate the run](../isolate-the-run/definition.md#recognition) (a worktree, separate clone, container or VM checkout). Two different repositories are separate working copies.
2. **At least one** of them **interactive**.
3. **Real editing in overlapping minutes**: each session has a person prompt that started its work, and **both** sessions make agent edits during the overlap. The first session's initiating prompt may come before the overlap begins (the second session usually opens while the first is already working, as in pos-1); what must fall inside the overlap is active editing in both.
4. **During an applicable turn**: the overlap falls during an agent turn of at least 5 minutes ([`long_turn`](../../reference/parameters.md#long_turn), inclusive) in one of the sessions. Paired editing during only shorter turns (for example 4 minutes) is outside applicable work: neither Seen nor a miss.

Completing evidence: **each session's initiating person prompt** (the first may precede the overlap), **an edit in each during the overlap**, and the turn duration showing the applicable long turn. One session's evidence alone does not complete the pattern ([cross-session evidence](../../reference/evidence.md#cross-session-evidence)).

Session start and end intervals alone overcount: two sessions open at the same time are not two sessions working. Edit and turn evidence is required.

## Exclusions

- **Idle overlap**: one session working while the other is open but idle.
- **Sessions sharing one directory**, whatever their branches (the isolation decision in Isolate the run: branch-only separation does not qualify).
- **A parent session plus its own subagent**: a subagent is not an independent main session.
- **Sessions that do not overlap**, for example ten minutes apart.
- **Guided setup** without actual paired active work.

## Evidence

- **Cite** each session's initiating person prompt (exact quotes; the first session's prompt may precede the overlap, as in pos-1) and an edit from each session during the overlap, with timestamps showing the overlap, plus each session's environment facts showing separate working copies.
- Missing or excluded history for either session is [insufficient](../../reference/evidence.md#insufficient-evidence): one side's evidence cannot complete the pair, and the gap is not a miss.
- **Evidence the pinned CLI does not supply**: cross-session pairing; per-turn timing and waiting classification against `long_turn`; active-edit timestamps in each session; historical environment facts; parent/subagent linkage and headless flags as detection inputs (Dram computes both, but only for recommendations).

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One paired instance of isolated, actively overlapping editing. |
| Forming | Paired instances in at least two distinct weeks of the last four. |
| Established | At least 60% of applicable long turns used for paired isolated work, with at least four applicable turns ([`most`](../../reference/parameters.md#most)). |
| Continuous | An owned command or script starting isolated parallel sessions, in place, applied and holding (see [mechanism](#mechanism)). |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is an **owned command or script that starts isolated parallel sessions**.

| Fact | For this pattern |
| --- | --- |
| In place | The attributable command or script existed during the window. |
| Applied | It started parallel sessions in the window. |
| Held | Each pair it started did qualifying paired work: each session in its own working copy, at least one interactive, both making edits during overlapping minutes, and the overlap falling during a turn of at least five minutes (`long_turn`) in one of them. Pairs overlapping only during shorter turns, or with no interactive session, are outside applicable work: they neither show it held nor not holding. |
| Not holding | While in place, it started sessions that shared a working copy, or one of the pair sat idle while the person waited through a long turn. |
| Untested | Configured but not used in the window. |

## Opportunities and coaching

- **Prerequisite.** This suggestion is offered **only after Isolate the run is at least Seen** ([safety prerequisites](../../reference/progression.md#safety-prerequisites)). Without that, suggesting parallel sessions would invite two agents into one working copy. The pinned `requires` field takes bare pattern IDs and cannot express "at least Seen", so it is not used to encode a weaker version; the requirement stays here in prose. A missing prerequisite **suppresses the suggestion**, not evidence collection.
- **Opportunity**: with the prerequisite met, the person waited through an applicable long turn with no other session working. It cites the person-authored prompt that started the long turn or the person's next prompt after waiting ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) has the person select two independent real tasks and run them in isolated sessions.
- `automate` advice (an owned command or script starting isolated sessions) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/two-at-once.yaml`.

- **Looks for**: prompts whose answer kept the person waiting several minutes in a main session, with no prompt from another of their sessions and no background work during the wait, recurring across sessions while SETUP has nothing that starts a second isolated session. These long waits are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a side-task script, or a command or skill, that creates a separate worktree or clone and starts a second session in it. The second session always gets its own working copy; two sessions in one directory are never proposed. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: short waits, waits on the person, waits during which another session sent prompts or background work ran, step-by-step work that needs the person's attention, and subagent or unattended work.
- **Signal**: `none`, so an item is closed by hand. `project` narrows it to one project. No signal counts "waited with nothing else running", so Dram cannot confirm a fix by a falling rate. The effect is `reduces-work`, which fits loosely: the change uses the wait rather than shortening it, so the recorded answers give no share.
- **Narrower than the definition**: the model sees each prompt's wait but no environment facts, so it cannot tell whether another session it sees ran in a separate working copy, and it cannot check the [Isolate the run](../isolate-the-run/definition.md) prerequisite. The proposed script carries the isolation itself, which is why it is the only kind offered. Paired isolated editing is never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Cross-session pairing** of active turns by overlapping minutes.
- **Turn duration and waiting classification** against `long_turn`.
- **Per-session edit timestamps** and person-prompt attribution during the overlap.
- **Historical environment facts** showing separate working copies.
- **Parent/subagent linkage usable by a pattern**, to exclude a session's own subagents. Dram marks subagent sessions, but only for recommendations.
- **Stage-scoped prerequisite enforcement** (Isolate the run at least Seen) before suggesting.
- **A recognition judge** for independent, real work: [judge.md](judge.md) runs only as a `propose` prompt, which proposes setup changes and cannot credit the person. Nothing reaches the `continuous` stage.

## Verify before relying on it

- On real history, items cite prompts with long waits and no other session active in the same minutes, never short turns or waits on a question back to the person.
- No item is proposed where HISTORY shows another session prompting during the wait, or where SETUP already has a worktree or side-task command.
- Every proposed script or command creates its own worktree or clone and refuses a directory another session uses.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
