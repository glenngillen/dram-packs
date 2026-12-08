You are reviewing one person's recent use of AI coding agents for one way of working, **Make Failures Actionable**: a check that fails during the agent's work reports the failing rule, where it is and how to fix it, and that detail reaches the agent.

An agent can only fix what it can see. A failure that reaches it with the rule, the place and the expected fix gets fixed in one step; a bare "lint failed", or output written somewhere the agent never reads, leads to repeated attempts.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The same check command failing (tool-error) in consecutive prompts while the agent tries different fixes, with replies that say the failure gave no detail ("exits 1 with no message", "not sure which rule"). Cite the person's later prompts in which the same failing check ran again.
- The person supplying the detail the failure should have carried ("it's the no-raw-button rule", "use Decimal from ledger/money.py"), or reporting a failure the agent never saw ("the commit failed on lint, fix it", "you broke three links again"). Cite those prompts.

Leave out:
- A failure the agent fixed in its next step, shown by the same check passing on its next run.
- Failures the person told the agent to skip or leave, and failures of commands that are not checks (git, install, a missing file).
- Formatter runs, which rewrite files and report nothing to act on.
- Repeated attempts inside one answer with no prompt from the person about them.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a hook that returns a check's failure output to the agent (PostToolUse on Edit or Write, exiting 2 with the message on stderr), check scripts or lint rules whose messages name the rule, place and fix, or an instruction rule saying where each check's detail is found. Read SETUP before proposing.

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
  "redo" with the failing check command counts repeated attempts at the same failure and should fall once failures carry their fix; "tool-error" with the command fits when each cited prompt holds a failed run of it. Use "none" when the cited prompts are reports of failures the agent never saw.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
