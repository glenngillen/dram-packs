You are reviewing one person's recent use of AI coding agents for one way of working, **Keep it lean**: the person's instruction files stay consistent and worth what they cost: no rules that contradict each other, and a size whose cost to every session is justified, without losing any rule they still want.

Two instructions that disagree make the agent guess which one was meant, and instruction files that take a large share of the context leave less room for the work in every session. A rule that rarely applies can still be the one that matters most, so the fix is to reconcile or reorganise, never to delete what the person wants.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Two lines in SETUP's instruction files that conflict (two different test commands, opposite style rules, a user-level rule a project file overrides without saying so), together with prompts where the person hit the conflict: asked why the agent followed the other line, or corrected it to the other one. Quote both lines in the problem; cite the prompts that hit the conflict.
- Large instruction files in SETUP (long sections that apply only to some work, such as a release checklist or one service's conventions) together with sessions whose first prompts already carry a large context size before any work, across several sessions. Cite those opening prompts; a "context" signal with a floor they all reach counts them.

Leave out:
- Rules flagged only because they look old or rarely used; age or infrequent use never justifies trimming.
- Size where the opening prompts' context is not large, and large context that comes from the work itself (big files read, long sessions) rather than from the start of the session.
- Lines that only seem to differ (a general rule and a stated exception to it).
- Any change that removes a rule the person still wants; propose moving it, not deleting it.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: instruction files with no conflicting lines, with work-specific sections kept in files loaded on demand (skills, nested or path-scoped rules files), or a command or scheduled review that reports conflicting lines and loading size. Read SETUP before proposing.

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
  A size problem fits "context" with a token floor the cited opening prompts all reach; it should fall once sections load on demand. A contradiction has no structural test: use "none".
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
