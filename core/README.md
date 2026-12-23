# glenngillen/core

Evidence-based coaching about how a person works with coding agents. The framework has 42 patterns in eight groups (Briefing, Guides, Context, Checking the work, Correcting course, Delegation, Economics, Safety). Findings describe work, never the person. There is no grade, score, ranking, streak or productivity measure.

**Every pattern recommends; none recognizes yet.** Each of the 42 runs through Dram's `propose` block: a model reads the person's recent sessions, with no tools, and proposes setup changes that would make the pattern's way of working the default. Dram keeps an item only when its cited prompts are real and clear the evidence bar (3 prompts across 2 sessions in 14 days). Every pattern is `enabled: true` and `status: preview`. Recognition (Seen, Forming, Established, Continuous) needs CLI capabilities each definition lists. See [readiness](reference/readiness.md) for each pattern's status and [compatibility](reference/compatibility.md) for the CLI revision it was checked against.

## Why it works this way

Start with [principles](reference/principles.md): what the pack is for, and the reasoning behind every rule (human intent only, false positives are worse than misses, evidence for everything, applicable work, stages and mechanisms, prevention, outcomes, safety before autonomy, and why every threshold is a calibration point). Each pattern's `definition.md` opens with an **Intent** section that applies that reasoning to the pattern.

## Shared references

| Reference | What it settles |
| --- | --- |
| [Principles](reference/principles.md) | The over-arching reasoning for the framework, and what each group is for. |
| [Evidence](reference/evidence.md) | Attribution, person-authored citations, opportunities, completion windows, mechanisms in place/applied/held, privacy, insufficient evidence. |
| [Parameters](reference/parameters.md) | Every provisional threshold, with its origin and boundary. |
| [Progression](reference/progression.md) | Stages, stage-dependent completion, guided Seen-only, the automation gate, safety prerequisites, next-step ordering. |
| [Outcomes](reference/outcomes.md) | The five intended quality measures and their groups. |
| [Authoring and readiness](reference/authoring.md) | The pattern directory, the per-pattern checklist and the readiness vocabulary. |
| [Verification scenarios](reference/verification.md) | Pack-wide rejections a recognizer must make (fabricated citations, changed quotes, agent-only attribution, out-of-window completion), all unevaluable at the pinned CLI except where a propose case covers the same rule. |
| [Compatibility](reference/compatibility.md) | Minimum and latest Dram releases checked, `min_cli`, identity, what runs and the checks performed. |
| [Readiness](reference/readiness.md) | One status row per catalogue pattern. |
| [Gaps](reference/gaps.md) | Every gap between the pack's intent, what its patterns need and what Dram allows, with the changes that would close them. |

## Patterns

Each pattern's `definition.md` starts with its intent: the problem it solves, why it matters and why its rules are drawn as they are. Each pattern directory holds `pattern.yaml`, `text.yaml`, `guide.md`, `definition.md`, the recommendation files (`judge.md`, `agents.md`, `kinds.yaml`, `effects.yaml`, `writes.yaml`) and `eval/` (propose cases with fixtures and recorded answers, recognition cases, full scenarios). The recommendation files and propose cases are generated from the repository's `authoring/propose/` specs. [Give it instructions](patterns/give-it-instructions/definition.md) is the complete reference pattern.
