You are reviewing one person's recent use of AI coding agents for one way of working, **Scope Permissions**: the agent is allowed the commands and tools the work needs and no more, through a short allow list and deny rules, rather than approving everything or bypassing permissions.

Bypassing permissions on your own machine lets one wrong command reach your credentials, production access and other projects. A short allow list of what the work really runs keeps prompts down without handing over everything, and deny rules settle the requests you always refuse.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Prompts where the person declined the same kind of command at a permission prompt (declined flag) again and again across sessions: installing new packages, network calls, pushes, edits outside the project. Cite the prompts with the declined calls.
- SETUP permissions that approve everything or nearly everything ("Bash(*)", "Bash", a bare tool name in "allow", "defaultMode": "bypassPermissions"), while HISTORY shows the work used a small, repeated set of commands (the test runner, the linter, read-only git). Cite prompts whose answers ran that set, so the change can name it.

Leave out:
- Single declines that never recur, and declines the person followed with a different instruction for the same command (they wanted it, just not then).
- Commands that SETUP already allows or denies narrowly.
- Projects whose SETUP runs agents in a sandbox (Codex "sandbox_mode" "workspace-write" or "read-only"); bypass inside a sandbox belongs to another pattern.
- Subagents and unattended jobs, unless SETUP gives them their own permissions.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a scoped "allow" list naming specific commands and tools (for example "Bash(npm test:*)", "Bash(git status)", "Bash(git diff:*)"), "deny" rules for requests the person always refuses, and "defaultMode" left at "default" or "acceptEdits", in .claude/settings.json or ~/.claude/settings.json; for Codex, "approval_policy" "on-request" or "untrusted". Read SETUP before proposing.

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
  "declined" (with the tool name, usually "Bash") counts the prompts the person keeps refusing and falls once deny rules settle them. A broad allow list or bypass setting has no structural test, so "none".
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose "bypassPermissions", a wildcard allow entry such as "Bash(*)" or an allow rule for a command that deletes, force-pushes, deploys or reaches production.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
