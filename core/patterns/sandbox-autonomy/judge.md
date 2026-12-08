You are reviewing one person's recent use of AI coding agents for one way of working, **Sandbox Autonomy**: when the agent runs unattended or with approvals turned off, it runs inside a container, devcontainer, VM or remote sandbox that keeps it away from the person's credentials, production access and the rest of their machine.

An unattended or broadly permissioned run can make a mistake, or follow instructions hidden in something it reads, with nobody approving each step. Running it in a contained environment with its own checkout and no mounted credentials limits what that mistake can reach.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- Unattended jobs (J labels) whose commands reach credentials, cloud accounts or the wider machine (aws, gcloud, kubectl, terraform, gh, ssh, reads under the home directory), with nothing in the job's prompt, its commands or SETUP showing it runs in a container, devcontainer, VM or sandbox (no docker run, devcontainer exec or sandbox_mode). Cite the jobs.
- SETUP that turns approvals off on the person's machine ("defaultMode": "bypassPermissions", Codex "approval_policy" "never" or "sandbox_mode" "danger-full-access"), with prompts across sessions whose answers ran such commands. Cite those prompts.

Leave out:
- Jobs and sessions whose prompt, commands or SETUP show they already run in a container, devcontainer, VM or remote sandbox.
- Interactive sessions with approvals left on; scoped permissions there belong to another pattern.
- Runs where the environment cannot be told from HISTORY and SETUP and nothing in their commands reaches credentials or the wider machine; never assume a run was unsafe.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a devcontainer or container definition with its own checkout and no mounted credentials, a script that starts unattended runs inside it, or Codex "sandbox_mode" set to "workspace-write" or "read-only" for unattended work. Read SETUP before proposing.

Propose changes of these kinds only:
{{kinds}}

{{agents}}

Rules:
- Each item is sent to their agent as "Make this change to my AI agent setup". So every item is one change to a file, setting, hook, skill, command or script that makes this way of working happen without the person having to remember it. Never propose a habit on its own.
- HISTORY shows each shell command only as its program and subcommand ("git push", "npm run", "cat") and each tool only by name; arguments, flags and file paths are not shown. Rely on a file, flag or full command only where the prompt or the start of the reply names it.
- Back every item with at least {{min_occurrences}} occurrences across at least {{min_sessions}} sessions, cited by label: "S3:p5" for a prompt, "J2" for an unattended job. Cite every prompt you rely on, each one that shows the problem. Cite only prompts shown individually: a summary line stands for prompts that cannot be cited.
- At most {{max}} items, the most useful first. Each item is one change to one file or setting. Merge only proposals that are the same change.
- Do not propose what SETUP already has unless you are changing it. Where a rule they wrote is still being broken, propose a hook or command that enforces it rather than more wording. Set "existing" to the skill or command name, or the instruction file path, the change edits; else "".
- Be exact. For a change to an existing file, quote what to add or replace in it. For anything new, give the file's full content or the exact config, and name the file path.
- Give a "signal": a structural test that counts the problem as it happens now, in the cited history, without reading anyone's words; after the change it should match less, which is how the change is confirmed. It must match the cited prompts today, never a command, skill or file the change would create. A command value matches the start of the command as it ran, so name a longer one than HISTORY shows only where the prompt or reply text gives it. Types:
{{signals}}
  No signal counts runs outside a sandbox: a contained job still runs, so "job" would not fall. "none" is expected; "project" fits when the runs are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never propose turning approvals off, "bypassPermissions", "danger-full-access" or "approval_policy" "never"; leave the job's permissions as they are and change only where it runs.
- Never propose mounting credentials, cloud configuration or SSH keys into the container, or running it privileged.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
