# Gaps

What this pack needs from the Dram CLI that it does not have, written for
whoever would build it. Checked against Dram's main branch on 2026-12-16.
Each gap says what the pack wants to do, what Dram offers today, what is
missing, what would close it, and how to tell it is closed.

Nothing here asks for a pattern-specific feature. Each gap is a general
capability that other packs could use.

A working example for gaps 1, 2, 5 and 7, on GitHub and GitLab, is in
[reference/review-comments](../../reference/review-comments/README.md). How a
pack asks for the data, and what the person approves, is in
[permissions.md](permissions.md).

## Summary

| # | Gap | Blocks | Touches the model call |
| --- | --- | --- | --- |
| 1 | Review comments are not collected | `learn-from-review` entirely | No |
| 2 | A model pattern cannot be given review comments or cite them | `learn-from-review` entirely | Yes |
| 3 | Groups a model finds are not kept between runs | Showing a kind of comment is falling | Yes |
| 4 | No signal counts review comments | Confirming a fix; items are closed by hand | No |
| 5 | No consent setting for other people's text | Shipping 1 and 2 | No |
| 6 | A review not run as a shell command cannot be told apart | `review-before-pr` accuracy | No |
| 7 | Fixtures cannot hold review comments | Six `learn-from-review` cases | No |
| 8 | Trust does not cover what a pack reads | Shipping 2 to added packs | No |

Order: 8 first, so that no pack already trusted gains access in an update.
Then 1, 5 and 7 (collection, with its consent and fixtures), then 2, then 3
and 4. Gap 6 is independent.

## 1. Review comments are not collected

- **Wanted:** every review comment on the pull or merge requests a person
  authored, across all the projects they work in, for the window.
- **Today:** Dram reads agent session history and project files. It records
  which pull requests a session created or saw, with the tracker (GitHub,
  GitLab). It never reads the tracker itself. Tool output is collected but
  not given to packs, so comments an agent fetched are not visible either.
- **Missing:** the comments.
- **Would close it:** a collector that takes each project's git remotes and
  asks the forge's API for the changes the person authored there. The
  references Dram records are not enough: only `gh pr create` marks one as
  created. It cannot rely on `gh` or `glab` being installed, so it uses the
  first login it finds: an environment variable, a login of Dram's own, `gh`
  or `glab`, or the one git pushes with. Per comment, keep: project, pull request, file path, comment
  text (redacted and clipped as prompts are), time, whether the author is
  the pull request's author, whether the author is a bot account, whether it
  starts a thread or replies, and whether the thread was resolved. Keep no
  reviewer name: an opaque per-run id is enough to tell reviewers apart.
- **Do not build in:** any reading of a comment's format. Labels, severity
  markers and tool layouts differ by team and many teams have none.
- **Closed when:** a run with the setting on stores comments for a pull
  request the person opened, and a run with no login reports
  the pattern unevaluable with that reason, not as "no comments".

## 2. A model pattern cannot be given review comments or cite them

- **Wanted:** `learn-from-review` reads the comments, groups them, and
  backs each proposal with the comments in the group.
- **Today:** a `propose` pattern's `input` may name the current list, the
  setup and the history. An item cites prompts by label, and Dram drops a
  citation that names no real prompt.
- **Missing:** a fourth input, and a citable label for a comment.
- **Would close it:** an `input` for review comments, with settings for how far
  it reaches ([the format](permissions.md#the-format)), shown to the
  model grouped by project and pull request with a label per thread; that
  label accepted in `citations`; the same real-citation check; and the
  `verify` bar counted over distinct pull requests, so nine comments on one
  pull request are one occurrence. The pattern and prompt as they would then
  be are in [target](../../reference/review-comments/target/pattern.yaml).
- **Closed when:** this pack's `judge.md` can drop its rule that only
  feedback written in a prompt counts, and a fabricated comment label is
  dropped the way a fabricated prompt label is.

## 3. Groups a model finds are not kept between runs

- **Wanted:** to say "this kind of comment came back on four pull requests,
  and after the change it came back on none".
- **Today:** an item can refine an earlier item (`same_as`), and a signal's
  rate is tracked after a fix. Nothing keeps a set of evidence under a name
  the model chose.
- **Missing:** persistence for a group. The pack has no fixed list of kinds
  of comment, on purpose, so code cannot count a kind from a label; the
  group exists only because the model found it.
- **Would close it:** let an item carry a group (a short name and the
  comment labels in it); store it; show stored groups to the model on later
  runs so it places new comments into an existing group or starts a new
  one; and group across all of a person's projects, not per project, so a
  kind that appears once each in many projects is visible.
- **Closed when:** two runs over overlapping windows keep one group, with
  the second run's new comments added to it.

## 4. No signal counts review comments

- **Wanted:** a fix confirmed by its group's comments falling on later pull
  requests.
- **Today:** signal types count things in session history (a shell command,
  a tool error, a project). None counts review comments, so every item this
  pack proposes uses `none` or `project` and is closed by hand.
- **Would close it:** a signal type over a stored group (gap 3): comments
  placed in the group per pull request opened, before and after the change.
- **Closed when:** `confirm` can mark an item fixed without a person.

## 5. No consent setting for other people's text

- **Wanted:** gaps 1 and 2 without surprising anyone.
- **Today:** Dram sends the person's own prompts to a model, with tools off
  and a trust step for added packs.
- **Missing:** review comments are written by other people. Reading them is
  a network call Dram does not make today, and sending them to a model
  sends a colleague's words.
- **Would close it:** a setting, off by default for every pack, that turns the
  collector on; a line in `doctor` saying whether it is on; and a rule that a finding
  says what comments were about and never who wrote them.
- **Closed when:** with the setting off, no login is looked for, no forge is
  contacted and the pattern is reported unevaluable.

## 6. A review not run as a shell command cannot be told apart

- **Wanted:** `review-before-pr` to count any review pass before a pull
  request is opened.
- **Today:** `tool_call_sequence` matches a shell command by pattern, and
  any other tool by name only. A review started as a slash command is not a
  tool call. One started as a skill or a subagent is a tool call whose name
  is the same for every skill or subagent.
- **Missing:** which command, skill or subagent ran.
- **Would close it:** a matcher on the name of the slash command, skill or
  subagent, usable as `earlier` in `tool_call_sequence`.
- **Closed when:** a fixture where a review skill ran before `gh pr create`
  evaluates as `seen`. Until then the pattern reports those as missed.

## 7. Fixtures cannot hold review comments

- **Wanted:** the six scenario cases in
  `patterns/learn-from-review/eval/scenarios.md` to run.
- **Today:** a fixture holds sessions and evidence. The two cases that run
  replay recorded answers over feedback pasted into prompts, which tests
  Dram's citation checking and not the prompt.
- **Would close it:** review comments in the fixture format, with gap 1.
- **Closed when:** those six cases lose their `unevaluable` reason.

## 8. Trust does not cover what a pack reads

- **Wanted:** to know what an added pack will read before trusting it, and to
  be asked again if that grows.
- **Today:** `dram pack trust` covers a pack or a repository, whatever it reads
  and whatever version it is. An update can add an input without a question.
  That matters little while every input is the person's own data.
- **Missing:** a record of what was approved, to compare an update with.
- **Would close it:** [permissions.md](permissions.md): Dram lists what a pack
  reads, asks before giving an added pack review comments, saves the answer,
  and pauses a pattern that comes to ask for more. Packs from
  `github.com/infracost/*` and repositories an administrator allows are not
  asked about.
- **Closed when:** a trusted pack that adds `reviews` in an update has that
  pattern paused until the person approves it.

## Not a gap in Dram

- `review-before-pr` lists a few review commands as examples. Which command
  a team uses is the team's to set, in the pattern.
- This pack is not listed in the repository's `dram.yaml`. That is a
  decision for this repository once the pack does more than one thing.
