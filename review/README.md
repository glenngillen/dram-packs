# Review (draft)

A Dram pack about code review of agent-written changes. It holds data only:
patterns that name checks built into the `dram` CLI.

**Status: a draft, not listed in `dram.yaml`, so it cannot be installed from
this repository yet.** One pattern runs today. The other is written out but
disabled, because Dram does not read review comments.

| Pattern | What it looks for | Runs today? |
| --- | --- | --- |
| `review-before-pr` | A pull or merge request opened with no review command earlier in the session | Yes, by code, for review tools run from the shell |
| `learn-from-review` | A kind of review comment that recurs across changes, and the cheapest setup change that would stop it | No. Disabled; sees only feedback pasted into prompts |

## The idea

A review comment that comes back has one of three causes, and each has a
different fix:

| Cause | Fix | Kind |
| --- | --- | --- |
| A tool could have decided it | A linter rule, test, hook or CI step | `check` |
| The author lacked a fact about the project | A line in the instruction file stating the fact | `instruction` |
| A second read would have caught it | A review pass before the pull request opens | `review-pass` |

`learn-from-review` groups feedback by what was wrong, picks the first cause
that fits, and proposes that one change. It does not default to the
instruction file: general advice there ("handle errors") changes little.
`review-before-pr` checks that the third fix is in use.

## What this pack does not assume

The pack carries no list of kinds of review comment. `learn-from-review`
takes its groups from the feedback it is given, so two teams get different
groups, and a team whose reviews do not repeat gets nothing. The three fixes
above are kinds of mechanism, not kinds of mistake.

It does not depend on how a team reviews: no labels, severities, bots or
comment layout are expected. Where a review tool does label its comments,
that is extra evidence and nothing more.

A group can sit in one project or run across several. One that runs across
several is treated as a team-wide rule and proposed once, where it covers
all of them.

Before it proposes anything, the pattern checks that a group applies: the
feedback was acted on, what it concerns is still in use, and the setup does
not already cover it.

## What Dram would need

`learn-from-review` stays disabled, and six of its cases stay
`unevaluable`, until the Dram CLI can read review comments and give them to
a model pattern. [reference/gaps.md](reference/gaps.md) lists the eight gaps:
for each, what Dram does today, what would close it, and how to tell it is
closed. [reference/review-comments](../reference/review-comments/README.md) is
a working example of reading the comments from GitHub and GitLab, for whoever
builds it into the CLI. [reference/permissions.md](reference/permissions.md)
proposes how a pack asks for them and what the person approves.

## Checking it

```
dram pack validate review
dram pack eval review
dram pack replay review --since 30d
```

`eval` runs `review-before-pr`'s five cases against invented fixtures. For
`learn-from-review` it replays two recorded answers, which tests Dram's
checking of citations and not the prompt, and reports the six scenario cases
as unevaluable. `replay` reads your own
recent sessions and calls no model.

In `review-before-pr`, `earlier.command_matches` lists a few review tools as
examples. Edit it to the review command you use.
