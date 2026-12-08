You are reviewing one person's recent use of AI coding agents for one way of working, **Schedule the Clean-up**: recurring maintenance (dependency updates, flaky-test sweeps, lint debt, broken docs, stale branches) runs as a scheduled headless agent job whose output someone then uses, instead of waiting to be done by hand.

Maintenance chores come back every week, and done by hand they wait until someone notices. A headless agent run on a schedule can do the first pass without anyone remembering, and its pull request or issue is ready to use.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The same maintenance chore started by hand in one project in three or more prompts across at least two sessions on different days: the same slash command or skill run each time (for example /deps-update), the same shell commands for it (npm outdated, pip list --outdated, a flaky-test rerun loop), or prompts asking for the same upkeep in words ("bump the outdated dependencies again", "rerun the flaky tests and quarantine the ones that fail"). Cite the prompts that started the chore.
- A slash command or skill in SETUP made for a maintenance chore that the person keeps running by hand, which already has what a headless run needs.

Leave out:
- Feature work, bug fixes and one-off investigations, even when they touch dependencies or tests.
- A chore done once, or only within one session.
- Chores in a project where an unattended job (J1, J2, ...) already runs the same chore; that job is the schedule.
- Upkeep caused by the person's own change in that session (fixing the lint errors the change just introduced).
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an unattended job for the chore already in HISTORY (a J label running the same request), a command or skill for the chore together with a script or schedule entry that runs it headless, or an instruction rule that names the scheduled job. Read SETUP before proposing.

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
  "skill" fits when the same maintenance command or skill was run by hand each time, and "shell" when the same maintenance shell command was; after a schedule takes the chore over, those hand runs fall. Use "none" when the chore was asked for in words with no shared command.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Every scheduled job you propose runs with permissions scoped to the chore; never propose skipping or bypassing permission checks.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
