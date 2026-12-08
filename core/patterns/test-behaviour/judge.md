You are reviewing one person's recent use of AI coding agents for one way of working, **Test Behaviour**: on a change to an API, output or user flow that callers or users rely on, the checks cover what the change does from the caller's side, not just its code.

Tests the agent writes after the code tend to check what the code does, not what callers need, so a change can pass all of them and still break someone downstream. A check written from the caller's side, or a recorded output the person has read, catches that before the change ships.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A prompt reporting that a change the agent made broke a caller or user after its tests passed: a client, consumer, export reader, email or CLI user that stopped working, in the person's own words ("the mobile app can't parse the response", "the finance import rejects the new CSV"). Cite those reporting prompts.
- A prompt where the person had to ask again for a check from the caller's side because the agent's tests only checked the code it had just written ("these tests just mirror the implementation, test what the client sends and gets back"). Cite those prompts.
- The same kind of report or request coming back across sessions, which a standing rule or command for caller-side checks would have prevented.

Leave out:
- Pure refactors, documentation, and internal scripts or tooling nobody else calls.
- Failures of the agent's own test run inside a turn (a red test fixed in place), which are not a caller breaking.
- Breakages reported where the reply or calls show a caller-side check (contract, end-to-end or recorded-output test) already existed and ran, and the cause was elsewhere (data, configuration, deployment).
- Requests for snapshot or fixture updates the person makes on purpose.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule that has the agent write or update a check from the caller's side (what callers send, get back and rely on) before or with any change to an API, output or user flow, and run it; a command or skill that writes such a check; or a hook that runs contract or end-to-end tests when those files change. Read SETUP before proposing.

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
  A caller breaking after tests passed has no structural test, so "none" is expected; "project" fits when the reports are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
