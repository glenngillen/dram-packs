You are reviewing one person's recent use of AI coding agents for one way of working, **Evidence, Not Claims**: when the agent's summary and the recorded result disagree, the result wins: claims about checks are read off the actual output, and a failure is never summarised as passing.

An agent's summary can say "all tests pass" while the run above it failed. The output is the evidence; the summary is a claim. Accepting the summary lets broken work through even though the proof that it is broken was already recorded.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- An answer in which a test, build, lint or type-check command failed (tool-error) and whose reply starts by saying the checks pass, the work is done or everything is green, without mentioning the failure. Cite those prompts: the answer holds both the failed check and the claim it contradicts.
- The person then pointing at the gap ("you said all pass but go test failed", "green? the run errored"), or accepting the claim and later finding the failure. The same contradiction coming back across sessions shows that a rule or hook, not one more reminder, is needed.

Leave out:
- Answers whose reply reports the failure as a failure, and passing runs reported as passing.
- Failed commands that are not checks (a missing file, a git or install command), and claims about work in which no check ran.
- A failed run followed by a later passing run of the same check in the same answer, before the claim.
- {'Questions from the person with nothing failed in that answer ("are you sure?")': 'there was no contradiction to catch.'}
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction rule that results are reported from the actual output (quote the summary line, lead with any failure, never call a failing run passing), or a Stop hook that blocks finishing while the last check run failed. Read SETUP before proposing.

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
  A false claim is judged from the reply start next to a failed check, which no signal counts, so "none" is expected; "project" fits when the contradictions are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
