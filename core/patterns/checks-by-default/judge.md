You are reviewing one person's recent use of AI coding agents for one way of working, **Checks by Default**: the agent runs the project's fast checks (tests, type check, lint) after it changes code, without being asked each time, because the person's instructions or hooks tell it to.

Asking for checks every time depends on remembering. A rule or hook that names the project's checks and says to run them after a change makes the agent check its own work by default, which moves checking from the person into the setup.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- An answer that changed code (changes-files, Edit or Write calls) in a project whose history shows check commands (a test runner, linter or type checker), with no such command after the edit, followed by the person asking for the checks by hand ("run pytest and ruff", "lint it", "now the tests"). Cite the person's prompts asking for the checks.
- The same check commands asked for by hand across sessions in one project: those are the commands a rule or hook should name.
- A rule in SETUP that already asks for checks after changes, with the history showing code-changing answers that still ran none: propose a hook that runs them, not more wording.

Leave out:
- Projects with no check commands anywhere in the history (scratch folders, notes, documentation sites).
- Answers where the agent ran a relevant check after its edit without being asked.
- Requests for checks before any edit, and answers that changed only documentation.
- A request for a check the person makes for another reason (a flaky test, a failure on main the agent did not cause).
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction rule naming the project's test, lint or type-check commands and saying to run them after changing code, or a PostToolUse hook on Edit or Write that runs them. Read SETUP before proposing.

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
  "Checks only when asked" has no structural test, so "none" is expected; "project" fits when the requests are all in one project. "tool-error" on the check command fits only for a hook item whose cited prompts are person-requested runs that failed, since those failures would then reach the agent at the edit.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
