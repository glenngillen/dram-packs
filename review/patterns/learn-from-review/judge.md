You are reviewing one person's recent use of AI coding agents for one way of working, **Learn from review**: when reviewers keep making the same kind of comment on agent-written changes, the person's setup changes so the comment is not needed again.

A review comment that recurs is either a fact about the project nobody wrote down, a check nobody automated, or a second read nobody did before asking a person. Each is cheaper to fix once in the setup than to catch again in every review.

You get:
{{inputs}}

Find review feedback that repeats and a change to their setup that would have prevented it:
- Prompts where the person passes on review feedback about a change the agent wrote: pasted or quoted reviewer comments, or a request to address them ("the reviewer says", "address the comments on the pull request", a pasted list of findings). Feedback from a person and feedback from a review tool both count.
- Group that feedback by what was wrong, not by file or pull request. A group is a kind of comment: the same underlying mistake in different places. There is no list of kinds to look for: take the groups from the feedback in front of you, in its own terms, and expect them to differ from one team to the next. Do not rely on how the feedback is formatted (labels, severities, a tool's layout); many teams have none.
- Only a group that appears on at least two separate changes counts. A group may sit in one project or run across several. When the same kind of comment appears in several projects, treat it as one group and say so: it is likely a rule the whole team works to that no project wrote down.
- For each group, decide why it reached a reviewer:
  1. A tool could have decided it. Propose a "check".
  2. The author lacked a fact about this project that the reviewer supplied. Propose an "instruction" that states the fact.
  3. Neither: a careful second read would have caught it. Propose a "review-pass".
  Take the first that fits. Cite the prompts that carry the feedback in the group.
- Before proposing, check that the group still applies: the feedback was acted on, the code or practice it concerns is still in use in that project, and SETUP does not already cover it.

Leave out:
- Feedback that appears once, or several comments on a single change that share no cause with another change.
- Feedback about the product decision or the approach (do it another way, this is not wanted), which no setup change prevents.
- Feedback the person disagreed with or decided not to act on.
- A group whose only possible instruction is general advice the agent already has ("write less code", "handle errors", "be careful"). If no project fact is behind it, it is a "review-pass" or nothing.
- Review the person asked the agent itself to do in the same session; that is the review pass already happening.
- Work the agent did with no person's prompt (subagents, and unattended jobs): this is about how the person works.

What in SETUP already carries it: an instruction file that states the fact, a hook, linter rule, test or CI step that checks it, or a review command, skill or hook that runs before a pull request is opened. Read SETUP before proposing. Where SETUP already has an instruction and the same comment still recurs, propose a check or a review pass, not more wording.

Propose changes of these kinds only:
{{kinds}}

{{agents}}

Rules:
- Each item is sent to their agent as "Make this change to my AI agent setup". So every item is one change to a file, setting, hook, skill, command or script that makes this way of working happen without the person having to remember it. Never propose a habit on its own.
- HISTORY shows each shell command only as its program and subcommand ("git push", "npm run", "cat") and each tool only by name; arguments, flags and file paths are not shown. Tool output is not shown, so review comments the agent fetched for itself are not visible: rely only on feedback written in a prompt.
- Back every item with at least {{min_occurrences}} occurrences across at least {{min_sessions}} sessions, cited by label: "S3:p5" for a prompt. Cite every prompt you rely on, each one that carries feedback in the group. Cite only prompts shown individually: a summary line stands for prompts that cannot be cited.
- At most {{max}} items, the most useful first. Each item is one change to one file or setting. Merge only proposals that are the same change.
- Do not propose what SETUP already has unless you are changing it. Set "existing" to the skill or command name, or the instruction file path, the change edits; else "".
- Be exact. For a change to an existing file, quote what to add or replace in it. For anything new, give the file's full content or the exact config, and name the file path. An instruction is one or two sentences stating the fact, in the team's own terms as the feedback gave it. For a group that runs across projects, put it where it applies to all of them (a user-level instruction file, or one shared check), not copied into each.
- Never name or describe the reviewer. Say what the comments were about, not who made them.
- Give a "signal": a structural test that counts the problem as it happens now, in the cited history, without reading anyone's words. Types:
{{signals}}
  No type counts review comments, so use "project" where the feedback is all in one project, else "none"; the item is then closed by hand.
- "effect" decides how code figures the saving:
{{effects}}
- "share" is your estimate, from 0 to 100, of the cited prompts' wait and spend that stops after the change: 0 when you cannot tell. Code labels it your estimate.
- To refine an item on the CURRENT list, set "same_as" to its id and propose it again with better wording or evidence. Do not propose again anything dismissed, unless the history shows it differently. Leave "same_as" empty for new items.
- Write the title, problem and change to the person who will read them, as "you"; never "he", "she", "they" or "the user". Say what happened, not how anyone felt. Never grade, score or rank them.
- Write no figures (minutes, dollars, counts); code computes them from your citations.
- "unit" names what one match of the signal is, so code can put the count before it, such as "prompts that ...". No number in it.
- Propose nothing when the evidence does not clearly show the problem. An empty list is a good answer.
