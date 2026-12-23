# What a pack may read: a proposal

How a pack asks Dram for data, and what the person approves. Written for
whoever builds it into the CLI, and checked against Dram 0.1.3. **Nothing here
exists yet unless it says so.** It closes gaps 2, 5 and 8 in [gaps.md](gaps.md)
together with the [working example](../../reference/review-comments/README.md).

## A pack declares, Dram fetches

A pattern lists the inputs it needs. Dram fetches them, cleans them, and gives
them to the model as text. The pack makes no calls, and neither does the
model. `current`, `setup` and `history` already work this way.

Tool calls would be more flexible, and are left out on purpose:

- Review comments are written by other people, and one may hold instructions
  aimed at the model. With no tools, the worst it can do is a bad suggestion.
- What will be read can be shown before anything runs.
- Dram can check citations against what it fetched, estimate the cost first,
  and run a pack's cases against fixtures.

The cost is that a new kind of data needs a Dram release. A variation on one
does not, because it is a setting on the input.

## The format

Today an input is a name. It becomes a name, or a map of one name to its
settings, as an entry in `may_cite` already is:

```yaml
detection:
  model:
    block: propose
    input:
    - setup
    - history
    - reviews:
        authored_by: me
        scope: worked_in
        include: [inline, review, conversation]
    window_days: 30
```

| Setting | Values | When left out |
| --- | --- | --- |
| `authored_by` | `me`, the only value | `me` |
| `scope` | `repo`: the repository Dram is run in. `worked_in`: every repository in the person's history for the window | `repo` |
| `include` | Any of `inline`, `review`, `conversation` | `inline` and `review` |

- What is left out means the narrower choice, so a pack that wants more has to
  say so where a reader can see it.
- A scheduled run is not in a repository, so a pattern with `scope: repo` is
  unevaluable there, with that reason.
- An unknown input or setting is refused, as now. A pack that uses `reviews`
  sets `min_cli` to the release that adds it.
- There is no scope for every repository the person can see. That is a limit,
  not a setting: most of it is other people's work.
- There is no `branch` scope yet. "What should I fix before this merges" is
  asked while working, not when looking back over a window, so it needs a
  different kind of run. Add it when a pattern needs it.

| Change | Needs a Dram release |
| --- | --- |
| Another scope, window or `include` from the lists above | No |
| Another host, such as Bitbucket | Yes, but no pack changes |
| Another kind of data, such as CI results or tickets | Yes |

## What stays fixed

No pack, setting or approval changes these. The first three hold today.

- A pack holds data only. It cannot run code or define a check.
- Dram decides what may leave the machine.
- An added pack's pattern has a model call of its own, so it never sees an
  input another pack asked for.
- A pack never sees a login, and names no host to contact.
- Reviewers' account names are replaced before a model or a pack's text gets
  them.

## What the person approves

| | Covers | Default |
| --- | --- | --- |
| **Collection** | Whether Dram reads review comments at all | Off, for everyone |
| **Pack access** | Whether one added pack may be given them | Asked for each pack |

Collection is off even for people who use only Infracost's packs, because the
comments are other people's words.

Pack access follows the trust Dram already works out:

| Pack | Pack access |
| --- | --- |
| Built in, or from `github.com/infracost/*` | Given |
| From a repository an administrator allows | Given |
| A directory the person named | Given |
| Anything else (`unverified`) | Asked |

`current`, `setup` and `history` are shown but not asked about one by one.
Every model pattern must read the history, so refusing it would only break the
pack, and more questions teach people to say yes to all of them.

Dram works the list out from the patterns. The author writes no second list
that could disagree with it:

```
$ dram pack install acme/reviews

acme/reviews reads:
  your prompts and agent setup      last 30 days
  review comments on your changes   every repository you worked in, last 30 days

Review comments are other people's words, and are sent to your model.
Allow acme/reviews to read them? [y/N]
```

`--trust` and `dram pack trust` do not answer that question, and neither does
trusting a whole repository "now and later". Without a terminal to ask in, the
answer is no, and the output names the command that says yes.

## Asking again when access grows

**Build this first.** Trust is saved as `repo` or `repo@pack-id`, with no
version. Without this, a pack people already trust could start reading review
comments in an update, and nobody would be asked.

Save what was approved beside the trust. Before each run, compare it with what
each pattern asks for now:

| Change in an update | Asks again |
| --- | --- |
| Adds `reviews` | Yes |
| `scope` from `repo` to `worked_in` | Yes |
| Adds a value to `include` | Yes |
| Longer `window_days` on a pattern that reads `reviews` | Yes |
| Any of these made narrower | No |
| New wording, kinds or cases | No |

- Only the patterns that ask for more are paused. The rest of the pack runs.
- A paused pattern is unevaluable, with a reason that names the command to
  approve it. It is never reported as having found nothing.
- Trust saved before this existed counts as approving `current`, `setup` and
  `history` only.

## What an administrator can set

The managed file already has `block_added` and `allow`. Add one list:

```json
{"packs": {"deny_inputs": ["reviews"]}}
```

It beats every approval, and covers the built-in packs too. With `reviews`
denied, nothing is collected.

## Labels on what a pack suggests

What a pack reads is half of the risk. It also shapes a change that is sent to
the person's agent, and a change can add a hook, which runs a shell command.
Dram asks the agent to show the change before saving it, but that is an
instruction, not a block.

So Dram, not the pack, labels a suggestion that:

- adds or edits a hook,
- loosens permissions (an `allow` rule, `bypassPermissions`, a wider sandbox),
- changes a user-level file, which affects every project.

The kind a pack gives its suggestion is not enough to go on. The change is free
text, so reading it will miss some: the label is a prompt to look closer, and
its absence is not a promise.

## How to tell it is done

- An added pack that asks for `reviews` is installed with `--trust`, and its
  pattern is unevaluable until access is given.
- An approved pack updates from `repo` to `worked_in`. That pattern is paused,
  and the pack's others still run.
- With collection off, no login is looked for and no host is contacted,
  whatever has been approved.
- With `deny_inputs`, an approved pack and a built-in one are both refused, and
  the reason names the managed file.
