# Reuse your harness

Source ID `reuse-your-harness`; pattern `glenngillen/reuse-your-harness`; Guides, rung 6. Recognize the person's maintained harness following them across repositories. Intended recognition: a code check. Today it recommends through Dram's `propose` block instead; see [Detection](#detection).

Shared rules: [evidence](../../reference/evidence.md), [parameters](../../reference/parameters.md), [progression](../../reference/progression.md), [authoring and readiness](../../reference/authoring.md). This file states only what is specific to this pattern.

## Intent

**What it's for.** The person's guides, commands, hooks and settings follow them across repositories, instead of being rebuilt in each one.

**Why it matters.** Separate copies of the same command drift apart, and fixes made in one repository never reach the other. One maintained copy that every repository picks up keeps them the same.

**What a recognition shows.** That the same item of the person's own, shared from one source, was actually used in at least two repositories.

**Why the rules are drawn this way.**

- **People working in two or more repositories.** With one repository there is nothing to follow the person across; that reports nothing, not a miss ([applicable work](../../reference/principles.md#applicable-work)).
- **One shared source, never matching names.** Diverged copies are the problem this pattern coaches on, so separately defined copies are excluded, and sharing is never inferred from filenames alone ([false positives are worse than misses](../../reference/principles.md#false-positives-are-worse-than-misses)).
- **The person's own harness.** Built-in commands and third-party plugins used everywhere are not something the person built ([human intent only](../../reference/principles.md#human-intent-only)).
- **Used in each repository, not merely in place.** A shared item unused in one of the repositories has not followed the person there ([prevention](../../reference/principles.md#prevention-when-success-removes-the-signal)).
- **Continuous needs every repository and a recent update.** Coverage everywhere the person works is what makes it hold without remembering ([stages](../../reference/principles.md#stages)). The four-week update tries to capture "maintained, not set up once and forgotten" and is a [calibration point](../../reference/principles.md#thresholds-are-calibration-points); a stale harness still earns Seen.

## Status

**Enabled, preview** (`enabled: true`, `status: preview`), checked at Dram `80ec856`. The pattern recommends; it does not recognize. See [Detection](#detection).

## Applicable work

- The person worked in **at least two repositories** in the window (their main sessions; [evidence](../../reference/evidence.md#what-counts-as-the-persons-work)).
- One repository in the window is **no applicable work**: nothing is reported, not a miss.

## Recognition

**Seen**: the **same owned** command, skill, hook or rule was **used in at least two repositories**, shared through:

- the person's **user configuration**;
- **their own plugin** (one they wrote and maintain); or
- a **template** they or their team maintain, from which the repositories take the identical item.

Completing evidence: the item's ownership, the common configuration it comes from, and its use (invoked, fired or loaded) in each of the repositories. Sharing is never inferred **solely from matching filenames**.

## Exclusions

- **Diverged copies**: the same-named command defined separately in each repository with differing content. That is the problem this pattern coaches on.
- **Built-in commands and third-party plugins** the person did not build, such as a marketplace plugin. Using one everywhere does not make it their harness.
- A shared item **in place but unused** in at least one of the two repositories.
- A **single repository**, however much harness it has.
- A guided relocation into user configuration without later use in two repositories.

## Evidence

- **Cite** ownership (the user configuration, the person's plugin or the template), the common configuration identity, and usage records in each repository.
- **Attribution**: user configuration, a plugin whose authorship is the person's or their team's, or a template they maintain. Team ownership and template identity need attributable facts; the person is never claimed as the author of a third-party dependency.
- **Historical**: the shared item must have existed and applied when each session ran.
- **Evidence the pinned CLI does not supply**: configuration identity and provenance (user, own plugin, template, third-party); per-repository use of a given command, skill, hook or rule; configuration history for the four-week update; content comparison between copies.

## Progression

Default [stages](../../reference/progression.md#stages), with this pattern's coverage qualification for Continuous:

| Stage | For this pattern |
| --- | --- |
| Seen | One owned item used in two or more repositories. |
| Forming, Established | Default thresholds over repositories worked in. Established uses [`most`](../../reference/parameters.md#most); fewer than four applicable repositories is not assessable, not a miss. |
| Continuous | The maintained harness applies to **every** repository worked in, was **updated in the last four weeks**, **and** the [mechanism](#mechanism) applied and holding. |

A guided session establishes Seen only ([guided sessions](../../reference/progression.md#guided-sessions)).

## Mechanism

The mechanism is the person's maintained, shared harness: user configuration, their own plugin or their template.

| Fact | For this pattern |
| --- | --- |
| In place | The shared configuration existed during the window, attributable to the person or their team. |
| Applied | Its items were used in the repositories the person worked in. |
| Held | It applied to every repository worked in and was updated in the last four weeks. |
| Not holding | A repository worked in ran without it while it was in place, or a separate diverged copy replaced it there. |
| Untested | In place, but the person worked in fewer than two repositories, or its items were not used. |

**Stale** is distinct from not holding: a shared harness used everywhere but not updated in the last four weeks still earns Seen, not Continuous. What counts as "updated" needs confirmation ([open questions](#open-questions)).

## Opportunities and coaching

- **Opportunity**: duplicate, separately defined commands or hooks across the person's repositories, citing a person-authored moment such as the person invoking each copy ([opportunities](../../reference/evidence.md#opportunities)).
- **Coaching**: the [guide](guide.md) identifies one of the person's own duplicates and has them move one copy into user configuration.
- `automate` advice is offered only after the [automation gate](../../reference/progression.md#automation-gate).

## Detection

Dram's `propose` block runs [judge.md](judge.md) through the person's agent CLI with every tool turned off. The model reads SETUP and HISTORY (per prompt: the prompt text, the start of the reply, tool and command names, and flags such as changes-files) and proposes setup changes. Dram keeps an item only when its citations name at least 3 prompts across 2 sessions in the last 14 days, and a structural signal, when one is named, matches those prompts. Generated from `authoring/propose/reuse-your-harness.yaml`.

- **Looks for**: the person running a command or skill of their own by the same name in two or more projects whose SETUP defines it separately in each, prompts asking the agent to copy a command, hook, rule or setting from another repository, and the same fix made by hand to more than one copy. These are the duplicates the [opportunity](#opportunities-and-coaching) names.
- **Proposes** ([kinds.yaml](kinds.yaml)): one user-level command or skill made from the project copies, a rule moved into the user's own instruction file, or a hook or permission moved into user settings. Each names the project copies it replaces and deletes none until the person has compared them and agreed.
- **Leaves out**: single-project work, built-in commands, plugins the person did not write, items already shared from user level or the person's own plugin, and same-named items meant to differ by project.
- **Signal**: `none`, so an item is closed by hand. Moving a copy to user level does not change how often it runs, so no signal counts the problem and Dram cannot confirm a fix by a falling rate.
- **Narrower than the definition**: SETUP lists what each project and the account have now, by name; the model cannot compare the copies' content, see where an item came from (a template, a plugin's authorship) or see configuration history, so it relies on matching names plus prompts that show the copies being used, copied or fixed. Use of a shared item in each repository is never credited: Seen, Forming, Established and Continuous are not reported.
- **Evaluation**: cases `pos-101` on in `eval/cases.jsonl` replay a hand-recorded model answer against a fixture, so they test Dram's verification (citations, evidence bar, signal, vocabulary, no-grade rule), never the model's judgement. The recognition cases stay unevaluable.

## Missing capabilities

For recognition, which this pattern does not do yet:

- **Configuration identity**: whether two repositories use the same item rather than copies, and whether copies are equivalent.
- **Provenance**: user configuration, the person's own plugin, a maintained template, or third-party.
- **Cross-repository usage**: per-repository records that the item was invoked, fired or loaded.
- **Configuration history**: content over time, for historical application and the four-week update.
- **A runnable check**: `tool_call_matches` and `tool_call_sequence` cannot express any of these.

## Verify before relying on it

- On real history, items cite prompts in at least two projects that ran, copied or fixed a project's own copy, never a single project's work.
- No item is proposed for built-in commands, marketplace plugins, or items SETUP already shows at user level or in the person's own plugin.
- Each item names the user-level file it creates and every project copy it would replace, and deletes nothing before the person agrees.
- Recognition still needs every capability above; until then the recognition cases stay unevaluable.

## Open questions

- When are separately stored copies the "same" item rather than diverged copies?
  - evidence: The spec says equality or semantic equivalence of independently copied configuration needs confirmation before activation.
  - options: Byte-identical content only; identical after whitespace normalization; template-derived with a recorded template identity.
  - location: core/patterns/reuse-your-harness/definition.md / Recognition
- What counts as "updated in the last four weeks" for a shared harness?
  - evidence: The source requires an update for Continuous without defining it; modification time alone does not prove a substantive change.
  - options: Any content change by the person; a change adding or revising an item; a reviewed change.
  - location: core/patterns/reuse-your-harness/definition.md / Mechanism
