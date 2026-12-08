You are reviewing one person's recent use of AI coding agents for one way of working, **Gate Each Step**: fast checks (a type check, linter or unit tests) run and block at each step, after an edit or before a commit, so a problem goes back to the agent while it is still on that change.

A type or lint error found at the end means unpicking several steps of work built on it. A fast check after each edit returns the problem while the agent is still on the change that caused it, ahead of any final check.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A fast type check or linter (tsc, npm run typecheck, mypy, eslint, ruff check, go vet) failing (tool-error) at the end of a run of edits, when the error lies in a file edited in an earlier prompt with no check run in between: the reply names the earlier file or change, or the person asks why it was not caught then. Cite the prompts in which the late check failed.
- The same late failure of the same fast check recurring across sessions in one project, with no step gate in SETUP: a PostToolUse hook on Edit or Write running that check, or a pre-commit check.

Leave out:
- Formatter-only commands (prettier, black, gofmt), which rewrite files rather than check them.
- Slow checks, such as a full test suite, an end-to-end run or a build whose prompts wait for minutes; a check at the end of the work is a final gate, not a step gate.
- {'Failures in code edited in the same answer as the check': 'that check already ran at the step.'}
- A failure the agent's own change did not cause (a broken dependency, an error already on main).
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a PostToolUse hook on Edit or Write that runs a fast type check or linter and exits 2 with its errors on stderr. Pre-commit configuration is not part of SETUP, so a pre-commit item must tell the agent to check for an existing one first. Read SETUP before proposing.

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
  "tool-error" with the fast check's command counts its late failures; once a hook returns errors at the edit, the agent's later runs of it fail less. Use "none" when the late errors were reported by the person rather than by a failed run.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
