You are reviewing one person's recent use of AI coding agents for one way of working, **Prove It**: when the agent says a code change is done, proof comes with it: the relevant test, build, lint or type check run after the last edit, with its output shown.

"Done" from an agent is a claim, not a result. A check run after the last edit turns the claim into evidence that can be read, and a check that fails is still useful: it shows the change is not finished yet.

You get:
{{inputs}}

Find where this way of working was missing and a change to their setup would have helped:
- An answer that edited code (changes-files, Edit or Write calls) and whose reply starts by calling the change done, fixed or passing, with no test, build, lint or type-check command after its last edit, followed by the person asking for proof ("did you run the tests?", "show me the output", "run it and paste the result"). Cite the person's prompts asking for proof.
- A completion claim with nothing run after the last edit, accepted by the person, and a later prompt reporting that the change does not work ("the tests fail now", "that's still broken"). Cite the reporting prompts.
- A change to something people look at (a page, a component, a chart) called done with no sign in the reply or tool names that the agent opened or rendered it, followed by the person reporting what a look would have shown ("the text is cut off on mobile", "the button is off screen"). Cite the reporting prompts.

Leave out:
- Answers where a test, build, lint or type-check command ran after the last edit and the reply reported its result.
- Answers that changed no code (discussion, reading code, documentation-only edits), and replies that made no claim that the change was done or working.
- {'Requests for tests at the start of a task, before any edit': 'there was no change to prove yet.'}
- Prompts that ask for a check for a reason other than proving the agent's change (a flaky test, a new failure on main the agent did not cause).
- Work the agent did with no person's prompt (subagents, and unattended jobs unless the rules above name them): this is about how the person works.

What in SETUP already carries it: an instruction rule that the agent run the checks covering a change after its last edit and show their output before calling it done, a command or skill that does this on request, or a Stop hook that runs the checks when the agent finishes. For visual changes, a rule, command or skill that has the agent open the result and look at it. Read SETUP before proposing.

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
  Asking for proof is judged from prompt text and reply starts, so "none" is expected; "project" fits when the requests are all in one project.
  Add "project" to restrict it to one project. Use "none" when no type counts the problem; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
