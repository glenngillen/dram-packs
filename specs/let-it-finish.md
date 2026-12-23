# Let It Finish

## Overview

Source ID `let-it-finish`; Correcting course, rung 3. Say in advance which decisions the agent makes itself, so it stops only for the ones that need the person. Detection uses model judgement.

This pattern is not in the original production specification. The owner added it on 2026-12-23 after a review of Anthropic's Opus 5.6 guides; see [requirements evidence](requirements-evidence.md).

## Requirements

- Applies to work with a choice that is easy to undo: a name, a file's place, which of two equal approaches, whether to go on to the next agreed step.
- Seen requires the person to say, before or during the work, that the agent decides such things itself and which steps still need them, and the agent then to go on past at least one such choice without asking.
- Never treat a stop before a hard-to-undo step as unnecessary: migrations, deploys, deletions, spending, publishing and public API changes belong to [Set checkpoints](set-checkpoints.md), which always takes precedence.
- Exclude stops the person asked for, questions only the person can answer, and permission prompts, which belong to [Scope permissions](scope-permissions.md).
- Never propose turning permission prompts off, a permission-skipping mode or blanket approval.
- Coach on repeated bare approvals ("yes", "go ahead") of steps that were easy to undo.
- Continuous requires an instruction rule that applied in the window and held.

## Acceptance Criteria

- [ ] Recognize "Pick the names yourself and note them; only stop before the migration", then the agent naming the files without asking; reject a bare "yes" to an unprompted question.
- [ ] An approval of a migration, deploy or deletion is never an opportunity for this pattern.
- [ ] A rule that made the agent run a hard-to-undo step without asking is not holding.
- [ ] The proposed rule names the steps that still need the person and leaves existing checkpoints and ask rules in force.

## Edge Cases

- A question that offers a real choice the person changes ("use the other table") was worth asking, so it is not a miss.
- Anthropic reports that a similar instruction reduced check-ins but made the model follow some other instructions less often. The rule must be narrow, and the coaching must say to watch for that.

## Dependencies

- [Pattern evidence](pattern-evidence.md), [evaluation readiness](evaluation-readiness.md).
- Decision-sequence recognition and evidence-based risk classification. HISTORY holds only the start of each reply, so a question at the end of a long reply is not visible.
