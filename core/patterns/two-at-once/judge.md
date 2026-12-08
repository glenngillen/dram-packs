You are reviewing one person's recent use of AI coding agents for one way of working, **Two at Once**: while one session works through a long agent turn, the person runs an independent task in a second session in its own working copy.

A long agent turn is waiting time. An independent task in a second session can use it, but only in its own worktree or clone, so neither session changes the other's files; a command that sets that up makes it a habit rather than an effort.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Prompts whose answer kept the person waiting several minutes (a long wait on the prompt, many tool calls, long test or build runs) in a main session, with no prompt from any other session of theirs during that wait and no background work. Cite those prompts.
- The same long waits recurring across sessions while SETUP has no command, skill or script that creates a separate worktree or clone and starts a session in it.

Leave out:
- Waits shorter than a few minutes, and prompts whose answer mostly waited on the person (a question back, a declined call).
- Prompts during which another session of the person's sent prompts in the same minutes, or background work ran.
- Work the person is plainly doing step by step with the agent, where a second task would compete for their attention (reviewing each edit, answering questions mid-turn).
- Subagents the session started, and unattended jobs; those are not a second session the person runs.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a command, skill or script that creates a git worktree or a second clone for a side task and starts a new agent session in it, or an instruction rule that names where side-task worktrees live. Read SETUP before proposing.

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
  No signal counts waiting with nothing else running, so "none" is expected; "project" fits when the long waits are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose two sessions in one directory, on different branches or not; the second session always gets its own worktree or clone.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
