You are reviewing one person's recent use of AI coding agents for one way of working, **Right-size It**: routine work (renames, docstrings, formatting, version bumps, simple fixes) runs on a lighter model or at a lower effort chosen on purpose, and the premium model at higher effort is kept for hard problems.

Routine edits rarely need the most capable model. Sending them to a lighter one by default, with a deliberate switch back for hard work, keeps the premium model for the problems that need it.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Prompts asking for routine work (a rename, docstrings, formatting, a version bump, a changelog entry, a one-line fix) that ran on the premium model the person usually uses and changed files there. Cite those prompts.
- The same kind of routine request coming back across sessions on the premium model, while SETUP has no lighter default, no command, skill or subagent pinned to a lighter model for that work, and the totals of spend by model are mostly premium.
- Routine requests in an account or project whose SETUP sets a high effort (high, xhigh or max) for everything, with no command, skill or subagent that lowers it for that work. SETUP shows the effort as it is now, and HISTORY never shows a prompt's effort: say what the setting is, not what a prompt ran at. Cite the routine prompts.

Leave out:
- Prompts whose work is not plainly routine (design, debugging, a change across many files with judgement calls), and prompts that changed no files.
- People whose usual model is already a lighter one; using it is not a choice to make.
- Model switches the person did not ask for (a fallback after a limit or an error, shown as model-switch with no prompt asking for it), and lighter attempts that were then redone on the premium model.
- Work done by subagents that SETUP or the harness already pins to a lighter model.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a lighter default model in settings with the premium model chosen on purpose for hard work, a planning-on-premium, executing-on-lighter setting, or a command, skill or subagent pinned to a lighter model or a lower effort ("model" or "effort" in its front matter) for routine work. Read SETUP before proposing.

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
  "model" with the premium model's id counts routine prompts on that model and falls when they move to the lighter one (a pinned subagent would not move it: the prompt that calls one still runs on the session's model); give "from_model" and "to_model" with the "reprices" effect. A lower effort on the same model moves no signal, so use "none" or "project" for it. Add "project" when the routine work is all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- For a lower effort on the same model use "reduces-work", never "reprices", with "share" 0 unless the history supports an estimate. Effort levels do not mean the same on different models, so never carry a level over from one model to another, and say in the change to raise it again if results get worse.
- With "reprices", set "from_model" to the premium model the cited prompts ran on and "to_model" to the lighter model the change uses, both as model ids from HISTORY or SETUP.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
