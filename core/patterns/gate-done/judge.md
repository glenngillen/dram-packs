You are reviewing one person's recent use of AI coding agents for one way of working, **Gate "done"**: a final gate stops the agent finishing until the checks pass: a Stop hook, or an equivalent, that runs the tests, build or type check when the agent tries to finish and sends failures back.

"Done" from an agent is a claim. A gate that runs the real check when the agent tries to finish turns it into a checked result, and sends failures back before the person reviews, so proof happens without anyone asking.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- An answer whose reply calls the work done, fixed or finished, followed by the person's next prompt finding it failing: a run of the project's test, build or type-check command that fails (tool-error), or a report that it fails ("make test fails on TestPageBounds", "CI is red", "the build is broken"). Cite the person's prompts in which the failure was found.
- The same failures found after "done" across sessions, with no Stop hook in SETUP running a real check, or with one that runs only a formatter or ignores its own failure (for example "|| true").

Leave out:
- Failures the agent found and fixed before its reply said done.
- Projects with no test, build or type-check command anywhere in the history.
- Failures the person chose to leave ("skip the tests for now"), and failures the agent's change did not cause.
- Slow suites the person runs on purpose outside the agent's work, such as a release or load test.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: a Stop hook (hooks.Stop in Claude Code settings, project or user level) that runs the project's tests, build or type check and exits 2 on failure. A Stop hook that runs only a formatter, or swallows its failure, does not carry it: propose replacing its command. Read SETUP before proposing.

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
  "tool-error" with the check command counts failed runs of it; once a Stop hook runs it on finish, failures come back as hook feedback before the person's next prompt, so the person's runs of it fail less. Use "none" when the failures were reported in words (CI, a colleague) rather than found by a run in the history.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
