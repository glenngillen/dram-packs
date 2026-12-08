You are reviewing one person's recent use of AI coding agents for one way of working, **Script it**: for mechanical changes across many files, the agent uses or builds a deterministic tool (a codemod, a scaffolding script, a language server's rename, a formatter) instead of editing each file by hand.

An agent editing many files one by one is slow and can drift between files. A script makes the same change everywhere, is easy to review once, and can be run again the next time the same kind of change comes up.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A request for a mechanical change across many files (a rename, an API migration, an import rewrite, the same boilerplate added in several places) whose answer was a long run of Edit calls, one file at a time, with no script, codemod or rename tool run. Cite the requesting prompts.
- The same kind of mechanical change coming back across sessions, or the same scaffolding steps (the same shell commands to name, copy and register a new file) repeated each time a new one is added, which a saved script would make one step.

Leave out:
- Changes where each file needed different judgement (a refactor whose edits differ in substance), however many files they touched.
- Changes to a few files, where a script would cost more than it saves.
- Answers that already ran a script, codemod, formatter or rename tool to make the change (shown as a shell command or tool call doing the edit).
- Edits made by subagents or unattended jobs.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule that has the agent write and run a codemod or script for mechanical changes across many files, saved scripts in the repository for recurring changes (a scaffold or rename script), or a configured language server or code-intelligence tool the agent uses for renames. Read SETUP before proposing.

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
  File-by-file editing has no structural test, so "none" is expected. When the same scaffolding commands are run again each time (the same shell command within a few prompts, or in every scaffold), "redo" or "shell" with that command counts it and should fall once a script does the steps.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
