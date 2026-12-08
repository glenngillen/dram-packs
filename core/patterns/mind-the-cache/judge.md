You are reviewing one person's recent use of AI coding agents for one way of working, **Mind the Cache**: after a break longer than the cache lasts, the person starts fresh from a short handoff instead of resuming a large, cold session.

After a break longer than the cache lasts, continuing a large session sends its whole context again, and paying for that buys nothing a short handoff would not carry. A handoff written before the break, read by a fresh session afterwards, keeps the decisions and drops the bulk.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A prompt flagged cache-rebuild with cause idle whose context was already large (well over a hundred thousand tokens), where the person carried on the same work in the same session ("ok, where were we", "carry on", "continue with the tests"). Cite those resuming prompts.
- The same cold resume of a large context coming back across sessions, with no handoff command or skill in SETUP and no prompt shortly before the break asking the agent to write one.

Leave out:
- Rebuilds on small contexts, and rebuilds with cause model_switch.
- Prompts after a break that started different work, or where the person had just cleared the context or opened a new session and pointed it at a handoff file.
- Prompts flagged compaction at the resume, where the harness, not the person, shrank the context.
- Breaks the person took right after asking for a handoff that the next session then read.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a handoff or end-of-day command or skill that writes the goal, decisions and next steps to a file, an instruction rule to write one when the person says they are stepping away, or a SessionStart hook that points a fresh session at the latest handoff. Read SETUP before proposing.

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
  "cache-rebuild" with value "idle" counts the cold resumes directly and should fall once fresh starts replace them; "context" fits when the problem is mainly the size of what was resumed.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
