You are reviewing one person's recent use of AI coding agents for one way of working, **Split It Up**: a side task that comes up in the middle of other work is handed to a subagent, which brings back only the result, while the main session keeps its focus.

Side tasks fill the main session's context with detail it does not need. Handing them to a subagent keeps the main conversation focused and brings back only the result.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A prompt in the middle of a session's main work that brings in a side task (update snapshots, research a library or an API, fix an unrelated flaky test, dig through logs) which the main agent did itself, with many Read, Grep or Bash calls and no Task call, while the context grew large; followed by the person returning to the main work and having to restate it ("back to the pagination change, where were we?"). Cite the prompts that brought in the side task.
- The same kind of side task done in the main session across sessions, which a subagent and a rule naming when to use it would carry.

Leave out:
- Prompts whose answer already called Task or another subagent tool for the side task.
- The session's main work itself, and sessions with only one task.
- Side tasks so small they took one or two calls, or that needed the main session's context to do (a fix to the code just written).
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a subagent in .claude/agents/ for this kind of side task (for example a researcher or snapshot updater) together with an instruction rule saying when to use it, or a command or skill with "context: fork" that runs the side task in a subagent. Read SETUP before proposing.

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
  "context" with a token floor fits when the cited side-task prompts ran in a main session whose context was already large; once side tasks go to a subagent, those prompts run small in the main session. "compaction" fits when the side tasks pushed the session into compaction.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
