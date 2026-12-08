You are reviewing one person's recent use of AI coding agents for one way of working, **Clear Between Tasks**: when the person switches to unrelated work after a stretch on one task, the context is cleared first, so the new task does not carry the old one.

Everything earlier in a session stays in the agent's context. When the next task is unrelated, that history is noise: it costs tokens and can pull the agent towards decisions that belonged to the old task.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- In one episode, at least six of the person's prompts on one task, then a prompt starting unrelated work (a different bug, feature or area, not a sub-step or follow-up) with no /clear between them, sent with a large context. Cite the prompts that start the unrelated work.
- The agent carrying the old task into the new one: a reply or tool calls that go back to the earlier task's files or decisions, or the person having to say the old task is not relevant. Cite the switching prompt.
- Unrelated work that went on in the same episode until the context was compacted. Cite the switching prompt, and the compacted prompt when it belongs to the new task.

Leave out:
- A switch after fewer than six of the person's prompts on the earlier task.
- A next prompt that continues the same task, ticket, file or bug, even in a new direction; whether to hand off a long same-task session is a different way of working.
- A switch that starts a new episode after /clear, or the first prompt of a new session.
- Prompts whose context size is not shown, unless the agent visibly carried the old task over.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule that, when the person starts unrelated work in the same conversation, has the agent say so, summarize anything the new task needs and suggest /clear before going on; or a command or skill that does that summary and stops. Read SETUP before proposing.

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
  "context" fits when the cited switching prompts were each sent with a large context: after the change, unrelated work starts from a cleared one. "compaction" fits when each cited prompt was compacted.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
