# Mind the cache

Source ID `mind-the-cache`; pattern `glenngillen/mind-the-cache`; Economics, rung 2. Avoid rebuilding large cold contexts after long breaks. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [outcomes](../../reference/outcomes.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The person avoids paying to rebuild a large context: after a long break, they start fresh with a handoff instead of resuming a big, cold session.

**Why it matters.** After a break longer than the cache lasts, continuing a large session sends its whole context again. A short handoff carries the decisions the person needs into a fresh session at a fraction of the size. In Economics, this is keeping context cached, or not paying to rebuild it when it isn't.

**What a recognition shows.** That after a qualifying break from a large context, the person chose to start fresh on the same work rather than resume the cold session.

**Why the rules are drawn this way.**

- **Every return to the same work after a qualifying break, fresh starts and cold resumes alike.** Counting only resumes, as the original spec's wording did, would leave the good choice out of the assessment; this denominator is a recorded decision ([applicable work](../../reference/principles.md#applicable-work)). Unrelated new work after a break is not a return.
- **A gap longer than the cache lifetime.** The gap tries to capture "the cache has expired, so resuming rebuilds it". A known lifetime supplied by the CLI replaces the default; the one-hour default is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points).
- **A large prior context.** The 150,000-token boundary tries to capture "big enough that rebuilding it costs something worth avoiding"; it is the recorded long-session default and a [calibration point](../../reference/principles.md#thresholds-are-calibration-points). Short gaps and small contexts are neither hit nor miss.
- **The person's fresh start.** Compaction on resume or a harness restart is the harness acting, not the person choosing ([human intent only](../../reference/principles.md#human-intent-only)). A handoff written but then ignored in favour of the cold session is a cold resume: the handoff only helps if it is used.
- **Unknown timestamps or context size mean no assessment.** Without them there is no way to know the break qualified ([missing is not low](../../reference/principles.md#missing-is-not-low)). Cost is optional: unknown usage or pricing drops only the cost line, and any cost shown is a measured API-priced figure, never what anyone was billed ([evidence for everything](../../reference/principles.md#evidence-for-everything)).
- **Continuous is the person's own end-of-day command or Stop mechanism writing a handoff, used afterwards.** It holds without remembering before every break ([stages](../../reference/principles.md#stages)); a handoff produced and not used is not holding.
- **Forming and Established count fresh starts over weeks and returns.** Two distinct weeks, 60% and at least four qualifying returns try to capture a habit across breaks rather than one; they are [calibration points](../../reference/principles.md#thresholds-are-calibration-points).

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

User decision: the applicable denominator is **every return to the same work** after a gap over [`cache_gap`](../../reference/parameters.md#cache_gap) from a context over [`large_context_tokens`](../../reference/parameters.md#large_context_tokens). It includes both outcomes:

- a **fresh start** from a handoff or after `/clear`: a hit;
- a **cold resume** that continues the large cold context: a miss.

The source's narrower "sessions resumed" wording is superseded: counting only resumes would leave the fresh-start choice out of the assessment.

Both thresholds are strict ([boundaries](../../reference/parameters.md)):

| Fact | Inside | Outside |
| --- | --- | --- |
| Gap (default `cache_gap`, no lifetime supplied) | More than 1 hour (for example two hours) | Five minutes; **exactly 1 hour** |
| Prior context | More than 150,000 tokens | 40,000 tokens; **exactly 150,000** tokens |

If the CLI supplies the model's known cache lifetime as a fact, that lifetime replaces the default gap ([`cache_gap`](../../reference/parameters.md#cache_gap)); when no lifetime fact is supplied, the documented default (more than 1 hour) applies. A missing lifetime fact is therefore not a gap in the evidence.

The **required recognition inputs** are the turn timestamps that establish the gap and the prior context size. If either is unknown, there is no recognition, no miss and no cost ([insufficient evidence](../../reference/evidence.md#insufficient-evidence)). Usage and pricing are **optional cost inputs**: unknown usage or pricing removes the cost line only and does not prevent the return being assessed (see [Evidence](#evidence)).

"Same work" means the same task continued: the cold session itself, or a new session in the same repository picking the task up. Unrelated new work after a break is not a return. A window with no qualifying return is **no applicable work**.

## Recognition

**Seen** needs all of:

1. **A qualifying break**: a gap over `cache_gap` after a context over `large_context_tokens`.
2. **A fresh start** for the same work after that break: a new session started from a handoff (for example a `NOTES.md` the person had the agent write), or `/clear` followed by the person re-pointing the agent at the work.
3. The fresh start is the **person's act** (their command or first prompt), not an automatic compaction or a harness restart.

Completing evidence: the timestamps establishing the gap, the prior context size, and the fresh start's **first prompt**.

## Exclusions

- **Short gaps** (no longer than the applicable cache lifetime: exactly 1 hour or less by default, or the supplied lifetime when one is known) and **small contexts** (exactly 150,000 tokens or less): outside applicable work, neither hit nor miss. With a supplied five-minute lifetime, a twenty-minute return is applicable.
- **Compaction** on resume: the harness summarising the cold context is not the person's fresh start.
- **A handoff written but not used**: creating `NOTES.md` before the break and then continuing the old session afterwards is a cold resume.
- **Guided handoff creation** without the later fresh start after a qualifying gap.
- Dram's own analysis sessions.

## Evidence

- **Cite** the gap timestamps, the prior context size, and the fresh start's first prompt (exact quote, person-authored). For a miss, cite the person prompt that continued the cold context.
- **Cost**: where the CLI has measured usage and prices, reuse the recommendation system's existing **`cache-rebuild` signal** (value `idle`: a break longer than the cache lasts) and its estimate of what the rebuild cost above reading the cache. That is an **API-priced** figure for comparison with the person's own past; it is never presented as what anyone was billed, and no extra subscription charge is inferred from it ([outcomes](../../reference/outcomes.md#rules)). Unknown usage or pricing gives no cost line.
- **Evidence the pinned CLI does not supply to a pattern**: per-turn gap and prior-context facts as recognition inputs, the model's cache lifetime, provenance of a session start (fresh, `/clear`, resume, compaction), linkage of a fresh session to the earlier work and to a handoff file actually read, and mechanism attribution.

## Progression

No override of the [stages](../../reference/progression.md#stages) beyond the [stage-dependent completion](../../reference/progression.md#stage-dependent-completion) rule:

| Stage | For this pattern |
| --- | --- |
| Seen | One fresh start after a qualifying break. |
| Forming | Fresh starts in at least two distinct weeks of the last four. |
| Established | At least 60% of qualifying returns are fresh starts, with at least four qualifying returns ([`most`](../../reference/parameters.md#most)). |
| Continuous | The [mechanism](#mechanism) in place, applied and holding. |

A guided session establishes Seen only, and only once the fresh start after a qualifying break happens ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

An **end-of-day command** or **Stop mechanism** of the person's own that writes a handoff.

| Fact | For this pattern |
| --- | --- |
| In place | The attributable command or hook existed during the window. |
| Applied | It produced a handoff before a qualifying break. |
| Held | After the break, the person started fresh from that handoff (for example an end-of-day handoff used the next morning). |
| Not holding | The mechanism was in place but the person continued the large cold context after a qualifying break, or the handoff it produced was not used. |
| Untested | Configured but no qualifying break in the window. |

Relationship to [Hand it off](../hand-it-off/definition.md): that pattern is about carrying decisions out of a long session; this one is about the break. One fresh start can be evidence for both, but no stage transfers automatically.

## Opportunities and coaching

- **Opportunity**: the person continued a large context (over `large_context_tokens`) after a break over `cache_gap`. It cites the person prompt that resumed the cold context ([opportunities](../../reference/evidence.md#opportunities)), with the measured API-priced rebuild cost where available and no cost otherwise.
- **Coaching**: the [guide](guide.md) has the person request a handoff before a real long break and start from it afterwards.
- `automate` advice (an end-of-day command or Stop hook writing the handoff) is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/mind-the-cache.yaml`.

- **Looks for**: prompts flagged cache-rebuild with cause `idle` on an already large context, where the person carried on the same work in the cold session, recurring across sessions with no handoff command in SETUP. These cold resumes are the [opportunity](#opportunities-and-coaching) this definition already names.
- **Proposes** ([kinds.yaml](kinds.yaml)): a handoff command or skill that writes the goal, decisions and next steps to a file, an instruction rule to write one when the person steps away, or a SessionStart hook that shows the latest handoff to a fresh session. Each item is sent to the agent as a setup change, so a habit on its own is never proposed.
- **Leaves out**: small contexts, rebuilds caused by a model switch, returns that started different work or a fresh session from a handoff, compaction at the resume, and subagent or unattended work.
- **Signal**: `cache-rebuild` with value `idle`, which counts the cold resumes and should fall once fresh starts replace them; the `avoids-rebuilds` effect figures the saving from Dram's own measured rebuild cost. `context` (over 150,000 tokens) is offered with `shrinks-context` when the size of what was resumed is the point.
- **Narrower than the definition**: Dram decides an idle rebuild from its own cache model rather than this definition's strict `cache_gap` and `large_context_tokens` boundaries, and HISTORY does not say how a session started, so the model judges "same work" and "fresh start" from prompt text. Fresh starts are never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Gap and context facts as detection inputs** per return: the gap length, prior context tokens and the model's cache lifetime. Dram already computes context size and idle cache rebuilds, but only for recommendations.
- **Session-start provenance**: fresh start, `/clear`, resume, compaction.
- **Pairing** of a return with the earlier work, including a fresh session in the same repository, and with the handoff file it read.
- **Cost reuse**: the `cache-rebuild` estimate exposed to pattern copy, with unknown usage or pricing producing no cost line (the return is still assessed).
- **Mechanism attribution and evaluation**: an owned command or Stop hook writing handoffs; nothing reaches the `continuous` stage in the pinned build.

## Verify before relying on it

- On real history, items cite prompts with an idle cache rebuild on a large context that continued the same work, never small contexts or rebuilds after a model switch.
- No item cites a fresh session that read a handoff, a `/clear` followed by re-pointing the agent, or a resume the harness compacted.
- Each item's change names the handoff file and how a fresh session reads it, and never claims a billed saving.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.
