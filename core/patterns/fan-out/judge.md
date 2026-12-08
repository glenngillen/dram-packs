You are reviewing one person's recent use of AI coding agents for one way of working, **Fan Out**: for work that splits cleanly into three or more independent parts (the same change in many places, independent investigations), several subagents work on the parts at the same time and their results are brought together and used.

Independent parts do not need to wait for each other. Running one subagent per part at the same time, then combining what they found, gets the whole picture in one pass; it only helps if the combined result is used.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A prompt asking for the same change or the same investigation across three or more named parts that do not depend on each other (services, packages, apps, regions), whose answer worked through them one after another in the main session (runs of Read, Edit or Bash calls part by part, no Task call). Cite those prompts.
- Subagents started for parts of such work (Task calls) whose background results finished well before the person's next prompt, where that prompt asked for the results to be found or put together ("what did the subagents find? combine it"). Cite those later prompts.

Leave out:
- Work with fewer than three parts, and parts that depend on each other's results (a shared library change followed by its callers).
- Prompts whose answer already ran three or more Task calls for the parts and combined their results in the same reply.
- Sequential steps of one change (migrate, then backfill, then switch reads), which are not independent parts.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a command or skill that runs one subagent per part and combines their results in one summary (for example /each-service), or an instruction rule that sends independent repeated work to parallel subagents. Any proposal stays within the permissions SETUP already has. Read SETUP before proposing.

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
  Serial work through independent parts has no structural test, so "none" is expected for it. "background-unseen" fits the second case: parallel results that finished and waited before the person asked for them; a command that waits for its subagents and combines them in the same turn leaves nothing waiting.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose skipping or bypassing permission checks to make parallel work smoother.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
