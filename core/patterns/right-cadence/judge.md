You are reviewing one person's recent use of AI coding agents for one way of working, **Check at the Right Cadence**: checks run as often as the model needs: after every edit where mistakes are more likely, with a final gate before "done" on every model, so heavy step checks do not repeat on work they keep passing.

Per-step checks help most where mistakes are more likely; on premium-model work they may run after every edit and catch little. A cadence chosen on purpose, with the final gate kept for every change, spends the checking where it finds things.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Prompts on a premium model whose answer ran the project's full test suite or another heavy check (the same shell command) after edit after edit within the one answer, with no tool-error on any of those runs, and the full check also run, or run by a Stop hook in SETUP, before the answer ended. Cite those prompts.
- A PostToolUse hook in SETUP that runs the full suite on every Edit or Write, in a project whose prompts mostly run on a premium model and whose SETUP or answers also show a final gate. Cite the premium prompts with several edits under that hook.

Leave out:
- {'Any prompt where one of those check runs failed (tool-error)': 'the checks caught something there.'}
- Work on lighter models, where per-edit checks are the point.
- Projects with no final gate (no Stop hook in SETUP and no full check run before the answer ended); never propose fewer step checks there.
- Fast, targeted checks (one test file, a type check of one package) run after each edit.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a cadence chosen per model: a rule in an instruction file that runs only targeted checks after each edit on the premium model and the full suite once before finishing, a lighter-model command or subagent whose own hooks check every edit, and a Stop hook that runs the full gate on every model. Read SETUP before proposing.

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
  No signal counts check runs per answer: a shell signal matches a prompt whether the check ran once or after every edit, and a hook's own runs are not in HISTORY. So "none" is expected; "project" fits when the work is all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose removing or skipping the final gate, never call the checks worthless, and say only what ran and that it passed.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
