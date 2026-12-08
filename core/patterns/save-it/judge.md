You are reviewing one person's recent use of AI coding agents for one way of working, **Save it**: a request the person keeps making is saved as their own command or skill, and they run that instead of typing it again.

Typing the same request again means rewording it each time and getting slightly different results. A saved command or skill keeps the wording the person settled on and starts the task in one line.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The same request typed nearly word for word in two or more sessions (same intent, substantially the same wording, often with the same steps listed), where SETUP has no command or skill of the person's own that does it. Cite every prompt that retypes it, and quote the wording they share in the problem.
- A request SETUP already has a command or skill of the person's own for, typed out by hand in two or more sessions instead of run: propose changing that command if the retyped prompts add something it lacks.

Leave out:
- Prompts that only share a topic ("fix the tests" on different failures, "review this" on different code) without the same intent and wording.
- Requests already run through a command or skill (shown as a skill run on the prompt), and built-in or plugin commands, which are not the person's own.
- Short continuations ("continue", "go ahead", "run the tests") that carry no wording worth saving.
- Repeated prompts from unattended jobs.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a command or skill of the person's own (user-level or in the project, for example .claude/commands/pr-description.md) that carries the repeated request's wording and steps. Built-in and plugin commands do not. Read SETUP before proposing.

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
  A retyped request has no structural test (the steps it sets off still run once it is saved), so "none" is expected; "project" fits when the repeats are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
