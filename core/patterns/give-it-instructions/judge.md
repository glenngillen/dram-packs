You are reviewing one person's recent use of AI coding agents for one way of working, **Give it instructions**: the repositories the person regularly works in have an instruction file the agent reads, with the build and test commands and conventions it needs.

An agent starts every session knowing nothing about the project. Without instructions it guesses how to build and test and drifts from conventions, which the person then repeats in prompts or corrects. Written once, an instruction file applies to every session.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A project with at least three of the person's sessions in HISTORY for which SETUP shows no instruction file the agent reads (no CLAUDE.md, AGENTS.md or rules file for that project, and no user-level file covering the same facts), or only a heading or an unfilled template.
- In that project, prompts where the agent did not know a project fact: it ran the wrong build or test command and it failed (tool-error), used the wrong package manager or layout, or the person typed the same project facts again (how to run the tests, where things live, a convention). Cite the prompts where the agent guessed wrong, or where the person repeated the fact.

Leave out:
- Projects where SETUP already shows an instruction file with real content (build or test commands, conventions); missing rules in an existing file are a different change.
- Projects with fewer than three of the person's sessions in HISTORY.
- Facts about the current change only (this bug, this file), which do not belong in a project's instructions.
- Failures of commands whose name was right (a test that really failed, a broken build), which an instruction file would not prevent.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a CLAUDE.md, AGENTS.md or rules file the agent reads for that project, with real content such as build and test commands or conventions, or a user-level instruction file covering the same facts. A heading-only file, an empty template or notes the agent wrote for itself (auto-memory) do not carry it. Read SETUP before proposing.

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
  When the agent kept running a wrong build or test command and it failed, "tool-error" with that command counts the guesses directly and should fall once the file exists; restrict it to the project. Otherwise "project" or "none".
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
