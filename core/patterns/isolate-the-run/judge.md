You are reviewing one person's recent use of AI coding agents for one way of working, **Isolate the Run**: unattended and parallel agent runs each get their own working copy (a git worktree, a clone or a container), so they cannot trample each other or the person's own changes.

Two agents editing the same directory overwrite each other's files and mix their changes, and switching branches in one session rewrites the files another is working on. A separate working copy keeps each run's changes apart.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A prompt where the person reports that an agent run collided with other work in the same checkout: their own uncommitted changes overwritten, reverted or swept into the agent's commit; another session switching or stashing the branch under them; two sessions' edits mixed in the same files or the same migration number taken twice. Cite those reporting prompts.
- The same kind of collision coming back across sessions in one project, especially where sessions in that project overlap in time.

Leave out:
- Merge conflicts with teammates' pushed work, conflicts on pull or rebase, and CI failures, which are not two local runs sharing a checkout.
- A single session undoing its own earlier edit.
- Collisions the person caused by hand outside any agent run, unless an agent run's changes were among those lost or mixed.
- Sessions in different projects; a separate directory per run cannot be proven from HISTORY, so never propose this from directory names alone.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction rule or command that starts parallel or unattended runs in their own git worktree or clone, a script that creates one per run, or a hook that stops the agent switching branches or stashing in the shared checkout. Read SETUP before proposing.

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
  A collision between runs in one checkout has no structural test in HISTORY, so "none" is expected; "project" fits when the collisions are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose deleting, resetting or stashing the person's uncommitted changes as part of the change.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
