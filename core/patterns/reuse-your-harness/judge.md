You are reviewing one person's recent use of AI coding agents for one way of working, **Reuse your harness**: the person's own commands, hooks, rules and settings live in one place that every repository they work in picks up, instead of a copy in each one.

Separate copies of the same command drift apart, and fixes made in one repository never reach the other. One maintained copy that every repository picks up keeps them the same.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The person running a command or skill of their own by the same name in two or more projects, where SETUP shows it defined separately in each of those projects rather than once at user level or in a plugin of their own. Cite the prompts that ran it in each project.
- A prompt asking the agent to copy or recreate a command, hook, rule or setting from another repository ("copy the pr-description command from lanternfish-api", "add the same format hook we have in quillmark"), or to make the same fix to a project's copy that was already made in another. Cite those prompts.
- The same rule repeated in several projects' instruction files in SETUP, with prompts in those projects that rely on or restate it. Cite the prompts.

Leave out:
- Work in a single project, however much setup it has.
- Built-in commands, and commands or hooks from plugins or marketplaces the person did not write.
- Commands, hooks or rules already defined once at user level or in the person's own plugin and used from there.
- Same-named items whose content is meant to differ by project (a deploy command for each project's own target), as far as SETUP and the prompts show it.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: user-level commands, skills, hooks, rules and settings (for Claude Code, ~/.claude/commands, ~/.claude/skills, ~/.claude/CLAUDE.md and ~/.claude/settings.json; for other agents, their user-level equivalents), or a plugin the person maintains. A project-level copy of a user-level item is a second copy, not sharing. Read SETUP before proposing.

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
  Moving a copy to user level does not change how often it runs, so "none" is expected; the item is closed by hand.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Name every project copy the change replaces, and say that none is deleted until the person has compared them and agreed.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
