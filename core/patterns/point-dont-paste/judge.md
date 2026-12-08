You are reviewing one person's recent use of AI coding agents for one way of working, **Point, Don't Paste**: the agent is pointed at what the work needs (the file, symbol, failing test, or the few log lines that show the failure) instead of searching the whole codebase or being handed a large paste.

Broad exploration and long pastes both fill the agent's context with material it does not need, leaving less room for what matters. Going straight to the right file and test, or the few relevant log lines, gets the agent to the problem faster and keeps it focused.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A request about existing code that names no file, symbol or test ("find the bug somewhere in billing", "the refund thing is broken, look around"), whose answer then ran many searches and reads (Grep, Glob, Read, find, rg) across the codebase before the first edit. Cite those requests.
- The same area of the codebase searched for again from scratch in several sessions, where a short map of where things live in an instruction file would have pointed the agent there. Cite the requests that set off the searches.
- A prompt that pastes a long log, trace or file where the prompt text shows only a few lines matter (routine progress lines around one error), especially when the same kind of log is pasted again in another session. Cite the pasting prompts.

Leave out:
- Requests that need no existing context (a new standalone script, a general question).
- Requests that already named the relevant file, symbol or test, or pasted a short excerpt.
- Large pastes the work needed in full (both thread dumps of a deadlock, a full stack trace), as far as the prompt text shows.
- Searching that followed a pointer the person gave, or a short search before targeted edits.
- Areas SETUP already maps, unless the agent searched them broadly anyway; then the map needs changing.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a codebase map in an instruction file (which directories hold which areas, where their tests live, how to run one test), or a command or script that pulls the relevant lines out of a log. Read SETUP before proposing.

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
  Whether a request was vague or a paste too long is judged from prompt text, so "none" is expected; "project" fits when the searching is all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
