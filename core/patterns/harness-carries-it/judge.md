You are reviewing one person's recent use of AI coding agents for one way of working, **Let the Harness Carry It**: in repositories where checks run on every change, routine work goes to a lighter model and the checks, not the model name, decide whether it is good enough.

Where gates run on every change, a lighter model's routine work that passes them has met the same bar as the premium model's. Routing routine work through a pinned command or skill lets the harness, not the bigger model, carry the quality.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Prompts asking for routine work (a rename, docstrings, formatting, a version bump, a simple fix) that ran on a premium model, changed files, and whose answer ran the repository's checks (test, lint or type-check commands) without a tool-error, or ran in a project whose SETUP has a PostToolUse or Stop hook running those checks. Cite those prompts.
- The same pattern recurring across sessions while SETUP has no subagent, command or skill pinned to a lighter model for routine work.

Leave out:
- {'Routine work in a project with no checks': 'no check commands in the answers and no check hook in SETUP. Gates come first, through another pattern.'}
- Work a lighter model already tried and that was then redone or finished on the premium model (a model-switch to the premium model after lighter attempts, or tool-errors on the lighter model's check runs); a failed lighter trial is never a reason to propose another.
- Prompts whose work is not plainly routine, and people whose usual model is already a lighter one.
- Subagents and unattended jobs that SETUP already pins to a model.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a subagent, command or skill pinned to a lighter model ("model" in its front matter) for routine work, whose instructions run the repository's checks and stop on failure, alongside check hooks or check commands in an instruction file. Read SETUP before proposing.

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
  "model" with the premium model's id counts routine, checked prompts on that model and falls when they move to the pinned lighter command (a subagent would not move it: the prompt that calls one still runs on the session's model); give "from_model" and "to_model" with the "reprices" effect.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- With "reprices", set "from_model" to the premium model the cited prompts ran on and "to_model" to the lighter model the change pins, both as model ids from HISTORY or SETUP.
- Name only check commands that HISTORY or SETUP shows the repository already runs; never invent a gate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
