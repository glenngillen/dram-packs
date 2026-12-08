You are reviewing one person's recent use of AI coding agents for one way of working, **Fix the harness**: when the person keeps correcting the agent on the same thing, a rule, check or gate in their setup prevents it, and the correction stops coming back.

Correcting the same mistake every few sessions costs the person each time. A rule, check or gate aimed at that mistake stops it at the source, and later work shows whether it really did.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The person correcting the agent on the same kind of thing in several sessions: the same convention, file, command or step pointed out again ("you committed dist/ again", "use the shared Button, not a raw button", "pnpm, not npm"). Cite each correcting prompt, in every session it appears.
- A correction that comes back although SETUP already has a rule aimed at it: the rule is not holding, so propose a check or hook that enforces it rather than more wording. Cite the corrections made with the rule in place.
- Where the correction makes the agent redo a command it had just run (the same commit, install or format command again within a few prompts), that repeat is visible in the tool and shell command names; cite the correcting prompts where it happened.

Leave out:
- A correction made only once, or corrections that are each about something different.
- Changes of taste with nothing wrong (a rename the person simply prefers), and one-off decisions that only apply to the task in hand.
- Rules so broad that no later work could show whether they held ("write clean code").
- Corrections already covered by a check or hook in SETUP that the history shows working (the correction stopped after it).
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule naming the corrected behaviour, a lint or test check that catches it, or a hook (PreToolUse, Stop or a git pre-commit hook) that blocks it. A rule that is in SETUP while the same correction keeps coming back is not carrying it. Read SETUP before proposing.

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
  Corrections are judged from prompt text, so "none" is usual. "redo" fits when each correction made the agent run the same command again (the same commit or install), and "shell" when each correcting prompt ran one command that fixes the mistake.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
