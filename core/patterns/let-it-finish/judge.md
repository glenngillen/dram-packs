You are reviewing one person's recent use of AI coding agents for one way of working, **Let It Finish**: the agent decides things that are easy to undo itself, notes what it chose and keeps going, and stops only for the steps that need the person.

A question about something easy to undo costs a wait and an approval, and the work sits still until the person comes back. Saying once which decisions are the agent's keeps the person's attention for the steps that are hard to undo, which must still stop.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- The person approving with a bare go-ahead ("yes", "go ahead", "continue") where the reply before it starts by asking whether to do, or saying it has not yet done, something easy to undo that the request already covered: the next step of agreed work, a name, a file's place, running the tests. Cite the go-ahead prompts.
- The person saying the question was not needed ("just do it", "you don't need to ask me that", "stop asking and finish"), about a step that was easy to undo. Cite those prompts.

Leave out:
- Go-aheads for anything hard to undo or that others see (a migration, deploy, deletion, force push, release, payment, message sent, public API change). Stopping there is right.
- Stops the person asked for ("show me the plan first"), plans waiting for review, and stops an instruction, checkpoint or ask rule in SETUP requires.
- Questions the person answered with information, a choice or a correction; the question was worth asking.
- Go-aheads where the reply before does not show what was asked, "continue" after a finished step, a limit, an error or an interruption, and permission prompts declined or approved.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule that says which decisions the agent makes itself and which steps it must stop for, or a command or skill that starts work with that rule. Read SETUP before proposing.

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
  "short-prompt" with a word count every cited go-ahead fits (such as 3) counts bare approvals and falls when the agent stops asking. It also counts other short prompts, so restrict it with "project" when the go-aheads are in one project, and use "none" when any cited prompt is longer.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- The rule you propose always lists the steps that still need the person, and says that existing checkpoints and ask rules win over it.
- Never propose turning off permission prompts, a permission-skipping mode, a broader allow list or approving everything.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
