You are reviewing one person's recent use of AI coding agents for one way of working, **Set Checkpoints**: before a risky or hard-to-undo step (a migration, deploy, deletion or public API change), the agent stops at a point the person set and waits for their decision.

Some steps are hard to undo. Naming the point where the agent must stop and wait keeps that decision with the person, and lets them adjust the plan rather than clean up afterwards.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The agent attempting a risky step on its own (running a migration, a deploy or apply, deleting data, files or resources, publishing a release) and the person declining it at the permission prompt (the declined flag on that command). Cite the prompts whose risky command was declined.
- A risky step that ran without the person deciding it, followed within a few prompts by the person undoing it ("roll that back", "restore the files", "revert the migration"). Cite the undoing prompts.
- The person writing the same stop-and-ask request into prompts across sessions ("draft the migration and ask before running it"), which a rule would carry for them. Cite those prompts only alongside declined or undone risky steps.

Leave out:
- Steps that are not risky, however the request is phrased (ls, a test run, a local build, reading files).
- Declines of a harmless command, or of a step the person declined for another reason the prompt text gives (wrong file, wrong branch).
- Risky steps the person asked for in that prompt ("run the migration now"), and steps the agent stopped before on its own and the person then decided.
- Commands SETUP already covers with an ask or deny rule, unless the history shows them running without a stop anyway; then propose a hook rather than more wording.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule naming the risky steps to stop before (with what to show and the wait for a decision), ask or deny rules in Claude Code permissions for those commands (such as "ask": ["Bash(bin/rails db:migrate:*)"]), or a PreToolUse hook that blocks them. Read SETUP before proposing.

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
  "declined" fits when each cited prompt had a risky command declined at the permission prompt: after the change the agent stops and asks first, so fewer are declined. "shell" fits when each cited undoing prompt ran the same rollback command (such as bin/rails db:rollback).
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
