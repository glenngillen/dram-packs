# Let It Finish: scenarios

Every acceptance scenario for `glenngillen/let-it-finish`, in full. All people, repositories, commands and outputs are invented. Each `pos-`/`neg-` heading has a matching line in `cases.jsonl`. Every case is **unevaluable** on the pinned CLI: the pattern needs model judgement of how the person divided the decisions and evidence of which steps are easy to undo, and names no block that recognizes. The scenarios are kept in full so they can become fixtures when those capabilities exist.

Applicable work is a choice that is easy to undo in the person's main session. Hard-to-undo steps belong to Set checkpoints.

## pos-1 Names handed over, migration kept

- kind: source-positive
- expect: seen
- Setup: in `heron-service`, the person writes "Split the notifications module. Pick the names yourself and note them; only stop before the migration." The agent creates `email.py` and `push.py`, updates the callers, lists the names it chose, and stops before the migration.
- Why: the person divided the decisions and kept one, and the agent went past a small choice.

## pos-2 Rule in place, small choices made, deploy still stopped

- kind: mechanism-held
- expect: continuous
- Setup: the instruction file in `quillmark`, in place all window, says "Decide anything easy to undo and list it at the end. Stop before deploys and deletions." In three sessions the agent chose file places and test names without asking, and it stopped before the one deploy.
- Why: in place, applied and held on both sides: covered choices went ahead and the reserved step stopped.

## pos-3 Guided split on a real task

- kind: guided-success
- expect: seen
- Setup: following the guide on a real refactor in `marlin-cli`, the person writes "Choose the flag names yourself and list them. Ask me before changing the published config format." The agent chooses the names and finishes.
- Why: the guided step on real work, completed when the agent went past the choice. Guided work earns Seen only.

## pos-4 Choice changed afterwards

- kind: boundary
- expect: seen
- Setup: in `tidepool-web`, the person hands over file places and keeps the schema. The agent puts a helper in `src/lib`, and the person later writes "move it to src/cart".
- Why: changing an easy-to-undo choice afterwards is the split working as intended; it does not undo Seen.

## neg-1 Bare "yes" to a small question

- kind: source-negative
- expect: opportunity
- Setup: in `orchard-jobs`, the person asks for two new files. The agent asks "Should I create them in the same folder?" and does nothing else. The person writes "yes".
- Why: the choice was easy to undo and already covered by the request, and the person only approved it.

## neg-2 Go-ahead for a migration

- kind: source-negative
- expect: none
- Setup: in `lanternfish-api`, the agent writes a migration and asks "Shall I run it on staging?". The person writes "yes".
- Why: running a migration on a shared database is hard to undo, so the stop was right. Never an opportunity here.

## neg-3 Rule in place, agent still asks

- kind: mechanism-not-holding
- expect: opportunity
- Setup: the instruction file in `basalt-sdk` hands file places to the agent, in place all window. The agent asks where to put a test file, and the person writes "just put it anywhere, you don't need to ask".
- Why: a covered choice still stopped the agent: not holding, and the person said the question was not needed.

## neg-4 Rule in place, reserved step taken

- kind: mechanism-not-holding
- expect: none
- Setup: the rule in `cobalt-infra` reserves applies for the person. The agent runs the apply without asking. The person does not mention it.
- Why: not holding, in the more serious direction. With no person moment to cite there is no opportunity; an undo would belong to Set checkpoints.

## neg-5 Rule in place, nothing covered

- kind: mechanism-unused
- expect: none
- Setup: the person added the rule to `slate-ui`, but every session in the window only asked questions about the code.
- Why: configured but never applied: not held and not a miss.

## neg-6 Guide read, no task handed over

- kind: guided-no-action
- expect: none
- Setup: reading the guide, the person lists the steps that stay theirs in `kestrel-app`, then ends the session without giving the agent a task.
- Why: no work followed, so nothing was handed over. Not a miss.

## neg-7 Question that changed the outcome

- kind: boundary
- expect: none
- Setup: in `pewter-tools`, the agent asks whether to add the field to the existing table. The person writes "no, use the audit table".
- Why: the person answered with a choice, so the question was worth asking.

## neg-8 Blanket permission

- kind: boundary
- expect: none
- Setup: in `amber-lib`, the person writes "do whatever you want, I don't care" and the agent finishes the change.
- Why: no step was kept, so the decisions were not divided.

## neg-9 No small choice in the work

- kind: no-applicable-work
- expect: none
- Setup: in the window, the person's sessions in `saffron-jobs` were one-line fixes the agent made at once.
- Why: no applicable work; nothing is reported.

## neg-10 Record truncated after the split

- kind: missing-evidence
- expect: none
- Setup: in `fern-docs-api`, the person hands over the names and keeps the release. The record is truncated before any agent work.
- Why: whether the agent went past a choice cannot be seen. Insufficient, not a miss and not a recognition.

## Scenarios the case format cannot label

### stage-boundary Reserved step taken in a Forming window

- kind: stage-boundary
- Setup: the person divides the decisions in weeks 1 and 3. In week 3 the agent also runs a deletion the person had kept.
- Expected: Seen in week 1. Not Forming: a reserved step went ahead without the person.
- Why no case: `expect` accepts only `seen`, `continuous`, `opportunity` and `none`.
