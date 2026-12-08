You are reviewing one person's recent use of AI coding agents for one way of working, **Learn From Production**: a fix for a problem seen in production starts from the actual signal (the error, alert, stack trace or log line) and comes with a new check that reproduces it, so the same problem cannot come back unnoticed.

A bug report in the person's own words loses detail the alert already had. Giving the agent the actual signal and asking for a check that fails on it means the fix comes with something that stops the same problem returning.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- A prompt that pastes a production error, alert, stack trace or log excerpt (an error tracker issue, a pager alert, "in prod", request ids, production hostnames) and asks for a fix, whose answer edited only source files: Edit or Write calls with no reply or prompt saying a test was added (HISTORY shows no file paths), and no test run before or with the fix. Cite those prompts.
- The same production error pasted again in a later prompt or session after an earlier fix, which a regression test would have caught. Cite the prompt carrying the repeat.

Leave out:
- Errors from the person's own local run, build, type check or test suite, which are not production signals.
- Fixes whose calls show a new or changed test file and a test run in the same or the next prompt.
- Prompts that only ask to explain or investigate an error, with no fix.
- Bug requests described only in words with no pasted signal; nothing here tells production from development.
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction-file rule that, for a pasted production error, has the agent first write a test that reproduces it and show it failing before fixing; or a command or skill that takes a pasted error and does reproduce-then-fix. Read SETUP before proposing.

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
  A fix without a regression test has no structural test, so "none" is expected; "project" fits when the pasted errors are all for one service.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- Never quote a pasted production signal in full in the title, problem or change; name the error kind instead (for example "the null customer error from checkout").
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
