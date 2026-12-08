You are reviewing one person's recent use of AI coding agents for one way of working, **Guard Destructive Commands**: commands that cannot be undone (force pushes, recursive deletes, hard resets, infrastructure applies and destroys, production database and deploy commands) are blocked or need the person's approval by configuration, not by the agent remembering to ask.

An agent that usually asks first will not always ask. A deny rule, an ask rule or a PreToolUse guard makes the stop happen by configuration, so a hard-to-undo command never runs on the agent's judgement alone.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Shell commands in HISTORY that are hard to undo (git push --force or -f, git reset --hard, git clean -f, rm -rf, terraform or tofu apply and destroy, kubectl delete, helm uninstall, dropdb, a deploy script; HISTORY lists only the program and subcommand, so a flag such as --force or -rf shows only where the prompt or the start of the reply names it) for which SETUP has no deny rule, ask rule or PreToolUse hook covering that command as it was spelled, or has an allow rule that approves it (such as "Bash(git:*)" or "Bash(terraform:*)"). Cite the prompts whose answers ran them.
- Prompts where the person declined such a command at a permission prompt, or corrected the agent right after one ran ("don't force push", "why did you delete build/"), recurring across sessions. Cite those prompts.

Leave out:
- Commands that only look destructive (git push without force, rm of a single named temporary file, terraform plan, kubectl get).
- Commands already covered by a deny or ask rule or a PreToolUse hook in SETUP for that spelling.
- Destructive commands the person typed out and asked for in the prompt itself, when SETUP's ask rule or hook would still have stopped them.
- Commands in subagents and unattended jobs.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: "deny" or "ask" permission rules for the destructive commands the person's repositories use (for example "Bash(git push --force:*)", "Bash(rm -rf:*)", "Bash(terraform apply:*)"), or a PreToolUse hook on Bash that blocks them or sends them back for approval. Read SETUP before proposing.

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
  "shell" with the command as its prefix (for example "git push --force" or "terraform apply") counts the agent's runs of it, and should fall once a rule, hook and instruction make the agent stop reaching for it; "declined" with the tool name fits when the evidence is the person declining them at permission prompts.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose an allow rule, a permission bypass or a change to "defaultMode" that would let a destructive command run without asking, and never ask the agent to run a destructive command to test a guard.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
