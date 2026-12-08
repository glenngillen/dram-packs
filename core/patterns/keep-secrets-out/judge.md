You are reviewing one person's recent use of AI coding agents for one way of working, **Keep Secrets Out**: secret files stay out of the agent's reach through configured deny rules that cover where the secrets really live, and credentials stay out of prompts.

An agent told to be careful can still read a secret file while debugging, and what it reads ends up in its context. A deny rule covering the real locations, by every tool route, keeps those files out of reach whatever the agent decides.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Shell commands that read a secret file (cat, head, less, grep or source on .env, .env.local, .env.production, config/secrets.yml, credentials.json and the like), or Read calls on those paths, in prompts where SETUP has no deny rule or PreToolUse hook covering that path by that route. HISTORY lists such a read only as cat or Read; the file shows only where the prompt or the start of the reply names it. Cite the prompts whose answers made those reads.
- A deny rule in SETUP that covers one route or one location but not the one the agent used: a Read(./.env) deny while shell commands still cat the file, or a .env rule while the reads were of config/secrets.yml. Cite the prompts with the uncovered reads.
- Prompts where the person pasted something that looks like a credential (a token, key or password) into the prompt text, recurring across sessions, with no UserPromptSubmit hook in SETUP that stops it. Cite those prompts.

Leave out:
- Reads of example or template files that hold no secrets (.env.example, .env.sample, secrets.yml.dist).
- Reads already covered by a deny rule or hook in SETUP for that path and route, and prompts where the read was declined at a permission prompt.
- Commands that only test whether a file exists or list names (ls, test -f) without reading it.
- Work in subagents and unattended jobs, which is not the person's own session.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: permission deny rules for the secret paths by every route the agent reads them (for example "Read(./.env)", "Read(./.env.*)", "Read(./config/secrets.yml)" and the matching "Bash(cat .env:*)"), a PreToolUse hook that blocks reads of those paths, or a UserPromptSubmit hook that blocks prompts containing credential-shaped text. Read SETUP before proposing.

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
  "shell" with the read command and file as its prefix (for example "cat .env") counts the agent's shell reads of the secret file, and should fall once a deny rule or hook stops them. Pasted credentials have no structural test, so "none".
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never quote a secret value, token or pasted credential in any field, and never ask the agent to open, print or check a secret file; name only the path and that a read or paste happened.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
