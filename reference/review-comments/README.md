# Reading review comments: a reference for the Dram CLI

A working example of what `learn-from-review` needs Dram to do: read the
review comments on the pull and merge requests a person opened, on GitHub and
GitLab, **without needing `gh` or `glab`**. It is written in Go with only the
standard library, so its parts can be lifted into the CLI. It is not part of
any pack, and Dram does not run it.

It covers gaps [1, 2, 5 and 7](../../review/reference/gaps.md). It does not
cover 3 and 4 (keeping groups between runs, and counting them), or 6.

## Try it

```
cd reference/review-comments
go test ./...
go run ./cmd/review-comments -days 30 ~/code/project-a ~/code/project-b
```

The default output has counts and no comment text. `-format prompt` prints the
section a model would be given, and `-format json` the full record. It reads
from the forge, prints, and stores nothing.

## What it reads

**Changes the person authored, in every project they worked in, updated within
the window.** Not one branch, and not every repository they can see.

It asks the forge for them. Dram's own record of pull requests is not enough:
a reference counts as `created` only after `gh pr create`, so one opened with
`glab mr create`, in the browser or by `git push` would be missed. All Dram
has to supply is each project's git remotes. Where a repository is a fork, the
one it was forked from is read too, since that is where its changes are opened.

| | GitHub | GitLab |
| --- | --- | --- |
| API | GraphQL, one request for 20 changes | REST v4, one request per change with comments |
| Finds changes by | `author:@me` and the update date | `author_id` and `updated_after` |
| Threads | review threads, review summaries, conversation | discussions, without system notes |
| Resolved | yes | yes, where a thread can be resolved |
| Code changed since | `isOutdated` | not given, so left out |
| Bot | the account's type | the account's `bot` field |

GitHub is read through GraphQL because its REST API does not say whether a
thread was resolved.

## Finding a login

The first login that can see the repository is used. None of these prompts, so
all are safe in a scheduled run.

| Order | Source | Works when |
| --- | --- | --- |
| 1 | `GH_TOKEN`, `GITLAB_TOKEN` and the other variables `gh` and `glab` read | One is set, and is for that host |
| 2 | Dram's own login, made once in the browser | The person ran it |
| 3 | `gh auth token`, `glab config get token` | The tool is installed and logged in |
| 4 | `git credential fill`, the login git uses over HTTPS | They push over HTTPS |

**Source 4 is why no extra tool is needed on GitHub** for anyone who pushes
over HTTPS. It often will not do on GitLab: Git Credential Manager asks GitLab
for `read_repository` and `write_repository` only, which the API refuses. An
SSH key gives no API login on either. **Source 2 covers both**, so it is the
one to offer when the others fail. There is no anonymous fallback: GitLab
refuses discussions without a login even on a public project, and so does
GitHub's GraphQL API.

### What Dram's own login needs

`DeviceLogin` runs the OAuth device flow: Dram shows a code, the person types
it in their browser. It needs an app registered with each forge, whose client
ID is public and ships in the binary. There is no client secret.

- **GitHub:** a GitHub App with device flow on and read access to pull
  requests, and nothing else. An organization has to install it before it can
  see that organization's repositories. An OAuth App needs no install, but
  its only scope that reads private pull requests, `repo`, can also write.
- **GitLab:** an application with the `read_api` scope, not confidential.
  Needs GitLab 17.2 or later. A self-managed server needs its own
  application, so its client ID has to be a setting.

Tokens expire (8 hours on GitHub by default, 2 on GitLab), so the CLI also has
to keep them in the system's keychain and refresh them. **That part is not
written here.**

## Rules it keeps

- **Off until turned on.** With `Enabled` false, no program is run and nothing
  is sent.
- **Failure is never "no comments".** Every repository has a status, and
  `Evaluable` gives a reason when nothing could be read. GitHub's search
  leaves out a repository the login cannot see without saying so, so the
  repository is also asked for by name.
- **A login goes only to its own host.** A repository chooses its own remote,
  so `gitlab.example.net` must not be sent the token for gitlab.com. Redirects
  to another host are not followed, and an unknown host is never contacted.
- **No repository's git config is read when asking for a login,** since it can
  name a program to run. git's `reject` is never called; it would erase the
  person's login.
- **No reviewer names.** Reviewers are `r1`, `r2`, for one run only, also
  where a comment mentions them. A name written without `@`, or of someone who
  did not comment, is not caught.
- **Redaction is required.** `Collect` refuses to run without a `Clean`
  function. The CLI should pass `sessions.ClipPersonal`; the one in the
  example command is a stand-in.
- **A comment is data.** Each is put on one line, so its text cannot pass for a
  heading or a label, and only labels that were shown can be cited.
- **Nothing left out quietly.** Every change and thread is paged through. A
  change with more than 30 comments in a thread, 50 summaries or 50
  conversation comments is marked `truncated`, and the prompt says how many
  threads did not fit.

## Where it would go in Dram

Checked against 0.1.3.

| Here | In Dram |
| --- | --- |
| `Collect`, `github.go`, `gitlab.go` | A new `internal/forge`, called while collecting, before any pattern runs |
| `login.go`, `device.go` | The same package, plus a login command and a `doctor` line showing `Status` and `Tried` |
| `Options.Enabled` | A setting, off by default |
| `Options.Clean` | `sessions.ClipPersonal` |
| `Report` | A stored record, and a field in eval fixtures (gap 7) |
| `Digest`, `InputHelp` | `inputHelp` and `render` in `internal/blocks/propose/request.go` |
| `Digest.Verify` | `cite` and `verify` in `internal/blocks/propose/verify.go` |
| `target/pattern.yaml` | `input`, `evidence` and `min_changes` in `internal/pack/blocks.json` and `schema.json` |

`dataIsData` in `request.go` says the data was written by "the person and
their agents". With this section that is no longer true, and it has to say so.

`target/` holds the pattern and prompt as they would be with this input.
`testdata/` has two of the pack's scenarios in the `Report` format: `pos-1`,
and `neg-1`, where nine comments on one change count as one occurrence.

## What has been checked

| | |
| --- | --- |
| GitHub | Read real pull requests, with an environment token and with a git credential helper and no `gh`. The thread count matched the REST API's. |
| GitLab | Tests against a fake server built from GitLab's documentation. **Never run with a real GitLab login.** That a public project refuses discussions without one was checked on gitlab.com. |
| Dram's own login | Tests against a fake server. No app is registered. |
| GitHub Enterprise Server, self-managed GitLab | Address and login rules only. |
| `target/judge.md` | Never run against a model. |

Not handled: a GitLab server under a path (`example.com/gitlab`), SSH host
aliases from `~/.ssh/config`, and reading only what is new since the last run.
