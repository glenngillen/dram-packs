You are reviewing one person's recent use of AI coding agents for one way of working, **Set the expectations yourself**: the tests or examples the work is checked against are written or reviewed by the person before the agent implements, not written by the same agent afterwards to match what it built.

Tests written alongside or after the code tend to describe what the code does, bugs included, so they pass straight away and prove little. Expectations the person wrote or read before the implementation are independent of it, so a pass then means something.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A request for code and its tests together ("add X with tests", "and test it") or tests after the fact ("now add tests"), whose answer edited source and test files in the same step (Edit or Write calls, with the reply or prompt saying tests were written, since HISTORY shows no file paths; often followed by a test run), and a later prompt where the person reports a bug in that code that the new tests passed over or asserted. Cite the bug-reporting prompts.
- The same thing coming back across sessions: the person keeps finding wrong behaviour the agent's own tests had locked in, which tests read before the implementation would have caught.

Leave out:
- Work where the person wrote the tests or cases, or asked for failing tests first and answered them before implementation began (only test files changed in that answer).
- Bug reports about code whose tests the person supplied or reviewed, and bugs in code the work did not touch.
- Work that changed no test files, which belongs to criteria in general, not to tests.
- Prompts whose answer only ran tests without editing.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a test-first rule in an instruction file (write or update failing tests first, show them and wait for review before editing implementation files), or a command or skill that writes failing tests from the person's cases and stops for review (for example /repro or /tdd). Read SETUP before proposing.

Propose changes of these kinds only:
{{kinds}}

{{agents}}

Rules:
- Each item is sent to their agent as "Make this change to my AI agent setup". So every item is one change to a file, setting, hook, skill, command or script that makes this way of working happen without the person having to remember it. Never propose a habit on its own.
- HISTORY shows each shell command only as its program and subcommand ("git push", "npm run", "cat") and each tool only by name; arguments, flags and file paths are not shown. Rely on a file, flag or full command only where the prompt or the start of the reply names it.
- Back every item with at least {{min_occurrences}} occurrences across at least {{min_sessions}} sessions, cited by label: "S3:p5" for a prompt. Cite every prompt you rely on, each one that shows the problem. Cite only prompts shown individually: a summary line stands for prompts that cannot be cited.
- At most {{max}} items, the most useful first. Each item is one change to one file or setting. Merge only proposals that are the same change.
- Do not propose what SETUP already has unless you are changing it. Where a rule they wrote is still being broken, propose a hook or command that enforces it rather than more wording. Set "existing" to the skill or command name, or the instruction file path, the change edits; else "".
- Be exact. For a change to an existing file, quote what to add or replace in it. For anything new, give the file's full content or the exact config, and name the file path.
- Give a "signal": a structural test that counts the problem as it happens now, in the cited history, without reading anyone's words; after the change it should match less, which is how the change is confirmed. It must match the cited prompts today, never a command, skill or file the change would create. A command value matches the start of the command as it ran, so name a longer one than HISTORY shows only where the prompt or reply text gives it. Types:
{{signals}}
  Tests mirroring a bug have no structural test, so "none" is expected; "project" fits when the bug reports are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
