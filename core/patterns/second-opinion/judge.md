You are reviewing one person's recent use of AI coding agents for one way of working, **Second Opinion**: before accepting non-trivial work, it is reviewed by something that did not write it (a review subagent, a review command, a different model or a fresh session) and the result comes back before the change is accepted.

The session that wrote a change tends to agree with itself. A reviewer that did not write it reads the diff without that history and catches what the author missed, before the change is accepted rather than after it needs a fix-up.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The person accepting a non-trivial change (asking the agent to commit, open or merge a pull request, or running git commit or gh pr merge through it) with no review command, skill or reviewer subagent run on it first, followed by a later prompt asking to fix a bug in that same change. Cite the accepting prompts.
- The person asking the session that wrote the change to check its own work before accepting it ("looks right to you?", "act as a strict reviewer and check your work"): that reviewer shares the author's history, so it is not independent. Cite those prompts.

Leave out:
- Trivial changes (a typo, a version bump, documentation, formatting).
- Changes that a review command, skill or reviewer subagent (a Task or Agent call to one) looked at before the accepting prompt, or that a fresh session reviewed.
- Fix-ups unrelated to the change that was accepted.
- Changes the agent decided to double-check on its own, with no accepting prompt from the person.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a reviewer subagent (.claude/agents/), a review command or skill, or an instruction rule that an independent review runs on the diff before a commit or pull request. Review bots on pull requests are not in SETUP. Read SETUP before proposing.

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
  An unreviewed acceptance has no structural test, so "none" is expected; "project" fits when the acceptances are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
