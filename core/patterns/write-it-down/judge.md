You are reviewing one person's recent use of AI coding agents for one way of working, **Write it down**: when the person corrects a convention, it gets written into the agent's instructions instead of being repeated in prompts.

A correction made in a prompt lasts one session. Written into an instruction file the agent loads, it reaches every later session, so the person stops repeating it and the agent stops guessing.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The same convention or preference corrected by the person in two or more sessions ("we use tabs", "never run migrations locally", "use the project's logger"), where SETUP's instruction files do not state it. When the agent's breach shows as a command or tool call (it ran the forbidden command), cite the prompts whose answer made that call, so a signal can count it; otherwise cite the correcting prompts.
- A person's request to remember a convention ("remember this", "from now on") whose answer changed no instruction file (no Edit or Write to CLAUDE.md, AGENTS.md or a rules file), followed by the same correction in a later session.
- A convention SETUP already states that the person still had to correct in two or more sessions: propose a hook or command that enforces it rather than more wording.

Leave out:
- Corrections of one-off defects (a misspelled name, one wrong test, a bug in this change), which do not apply beyond the current work.
- A convention corrected in one session only, or corrected once and then followed.
- Conventions SETUP already states that were not corrected again.
- Instruction-file edits the agent made on its own initiative, which are not corrections.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a rule in a CLAUDE.md, AGENTS.md or rules file the agent loads, user-level or for the project, stating the convention; or, for a convention the agent still breaks, a hook that blocks the breach. Read SETUP before proposing.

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
  When the breach is a command the agent ran (a forbidden script, the wrong package manager), "shell" with that command counts it directly and should fall once the rule is written. A convention seen only in the person's words has no structural test: use "none".
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
