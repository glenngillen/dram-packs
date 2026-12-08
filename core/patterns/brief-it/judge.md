You are reviewing one person's recent use of AI coding agents for one way of working, **Brief it**: the first request of a piece of work gives the agent the goal and the constraints or context it needs, so it does not have to guess.

A goal alone leaves the agent to guess what the person already knows: which service to reuse, what must stay untouched, how a limit should behave. A wrong guess becomes a correction later, after files have already changed.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The opening request of a piece of work (the first prompt of a session, or a request unrelated to the work before it) that states only a goal, whose answer went ahead and changed files, followed within a few prompts by the person supplying a constraint or fact they already knew to undo a guess: what to reuse, what must not change, how a limit behaves. Cite the correcting prompts.
- The same kind of missing context coming back across sessions, which a starting command that asks for the goal and the constraints, or a rule recording the fact, would have supplied before the edits.

Leave out:
- Requests that already gave the goal and a constraint, and corrections the agent could not have avoided by asking (a new requirement the person thought of later, a change of mind).
- Corrections of detail a brief would not carry (a typo, a name, a failing test fixed in place).
- Questions and exploration, where no files changed, and follow-up prompts steering work that was not set off by a guess.
- Work where the agent asked about the missing constraint before editing and the person answered it.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a command or skill the person starts work with that asks for the goal, what done looks like and what must not change (for example a /task command), or instruction-file rules that record the facts the agent keeps guessing (which service to reuse, what must stay untouched), or a rule that has the agent ask before editing when a request names no constraint. Read SETUP before proposing.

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
  A missing constraint has no structural test, so "none" is expected; "project" fits when the corrections are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
