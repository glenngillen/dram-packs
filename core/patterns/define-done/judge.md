You are reviewing one person's recent use of AI coding agents for one way of working, **Define done**: on a feature or fix, the person says up front how they will know the work is right (acceptance criteria, examples or the tests that should pass), and the result is checked against them.

If the agent decides what done means, it finishes when its own idea of the work is complete. Criteria stated before implementation give a check something to judge against, so a mismatch shows up before the work is accepted rather than after.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A feature or fix request that gave no criteria, examples or tests (a goal alone, or "make sure it works"), whose answer changed files and was accepted, then reopened by the person later, often in a later session, because the result did not match what they meant: behaviour on bad input, who should see something, the format a consumer expects. Cite the reopening prompts.
- The same kind of reopening coming back across sessions, which "done when" lines written before the code, and checked at the end, would have caught.

Leave out:
- Requests that already stated criteria, examples or tests, and reopenings over something those criteria did not cover.
- Questions, exploration and reviews, where nothing was implemented.
- Bugs found that no criterion would have named (a crash in unrelated code, a flaky test), and changes of mind about what the person wants.
- Corrections made in the next prompt while the work was still in progress, before it was accepted.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a command or skill that asks for "done when" lines before implementation and checks the result against each at the end (for example a /spec command), a spec template with a "Done when" section the person fills in, or an instruction-file rule that has the agent ask for acceptance criteria before implementing a feature or fix that names none. Read SETUP before proposing.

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
  A missing criterion has no structural test, so "none" is expected; "project" fits when the reopenings are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
