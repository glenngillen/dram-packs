# Propose specs

Each pattern recommends through Dram's `propose` block. One YAML spec per pattern, `authoring/propose/<pattern>.yaml`, generates its `judge.md`, `kinds.yaml`, `effects.yaml`, `writes.yaml`, `agents.md`, the generated keys of `pattern.yaml`, and its propose evaluation cases with their fixtures and recorded answers. Edit the spec, never the generated files.

```sh
uv run --frozen python -m dram_pack_tools.propose build <pattern>   # write the files
uv run --frozen python -m dram_pack_tools.propose check             # fail if any is stale
```

The content tests run `check`, and `pack eval` runs every case. The generator is `tools/dram_pack_tools/propose.py`; the agents file comes from `tools/templates/agents.md`.

## Spec keys

| Key | What it is |
| --- | --- |
| `pattern` | The pattern directory name. |
| `goal` | One clause finishing "one way of working, **Name**: ...". |
| `why` | Why it matters, two or three sentences. |
| `look_for` | Where the way of working was missing and a setup change would have helped, as the model can see it in HISTORY and SETUP. Name the prompts to cite. |
| `leave_out` | What must not become an item: the definition's exclusions, as the model can judge them. Unattended and subagent work is always left out unless `look_for` names it. |
| `setup` | What in SETUP already carries the pattern, finishing "What in SETUP already carries it: ...". |
| `kinds` | 1 to 4 kinds: `id`, `tag` (one of `instructions`, `skill`, `script`, `config`, `model`) and `help`. Never the id `skill-change`: Dram then requires a skill the fixture's SETUP cannot carry. |
| `may_cite` | Signals the model may name. Include `none` whenever the problem may have no structural test. Parameters as in Dram: `redo: {within_prompts: 3}`, `context: {default_tokens: 150000}`, `background-unseen: {after_minutes: 10}`. |
| `signal_hint` | Optional: which signal fits this pattern, in one or two sentences. |
| `effects` | From `removes-turns`, `reduces-work`, `reprices` (needs `from_model` and `to_model`), `shrinks-context` (needs `context` in `may_cite`), `avoids-rebuilds` (needs `cache-rebuild`). |
| `rules` | Optional extra prompt rules, one per item. |
| `max_items` | Default 3. |
| `cases` | Evaluation cases, below. |

## Cases

Ids are `pos-N` or `neg-N` in the spec and become `pos-10N` / `neg-10N` in `cases.jsonl`, after the recognition cases, which stay unevaluable. Each case has `id`, `why`, `expect` (`{kind, signal}` or `nothing`), an `answer` (a list of items), and either `history` or `same_history_as: <id>`.

Every pattern has at least:

- `pos-1`: a history showing the problem at least 3 times across 2 sessions, and an answer whose item cites them, with the signal the pattern would really use.
- `neg-1`: the same history, citing fewer than 3 prompts or only one session: nothing survives.
- `neg-2`: the same history, with a fabricated citation (a session or prompt that does not exist) that leaves the item under the bar.
- With a structural signal: `neg-3`, the same citations with a signal value that matches none of them (for example the wrong command), which Dram rejects.

A recorded answer is hand-written, so a case tests Dram's verification, never the model's judgement; `why` states what the case shows.

### Citation labels

Attended sessions are `S1`, `S2`, ... in history order, and prompts `p1`, `p2`, ... within a session. Headless sessions (`headless: true`) are unattended jobs instead, `J1`, `J2`, ... grouped by identical opening prompt; a job counts its runs as occurrences.

### History

A history is a list of sessions; each session has `turns`, and optionally `day` (days after 2026-11-10, default its position), `hour`, `cwd` (default `/home/dana/code/orchard-api`, so project `orchard-api`), `headless`, `usage` (default usage for its turns, `{model, input_tokens}`) and `title`. Each turn has:

| Key | Gives |
| --- | --- |
| `prompt` | The person's prompt text. |
| `invocation` | A slash command or skill run by the prompt, such as `review`: the `skill` signal. |
| `calls` | Tool calls: `{bash: "cmd"}`, `{edit: path}`, `{write: path}`, `{read: path}`, `{skill: name}`, or a raw `"Tool {json}"` string. Edit/Write calls set changes-files. |
| `errors`, `declined` | 1-based indexes into `calls` whose result failed or was declined at a permission prompt: `tool-error`, `declined`. |
| `reply` | The start of the agent's reply. |
| `compaction` | `true`: the context was compacted during the turn. |
| `usage`, `model`, `tokens` | A billed call for the turn: `model` and `tokens` (input) override the session's `usage`. Needed for `model`, `model-switch`, `context`, `cache-rebuild`. |
| `cache_rebuild` | `idle` or `model_switch` (needs usage): the `cache-rebuild` signal. |
| `background_done_minutes_before` | A background task finished this long before the prompt: `background-unseen`. |
| `minute` | Minutes after the session start (default 30 per turn). |

Recipes that set off each signal, checked against Dram `80ec856`:

| Signal | History | Value |
| --- | --- | --- |
| `tool` | `calls: [{edit: a.ts}]` | `Edit` |
| `shell` | `calls: [{bash: "cat .env"}]` | `cat` or `cat .env` (argv prefix) |
| `redo` | the same command in two prompts within 3 | `gh pr edit`; cite the later prompts |
| `tool-error` | `calls: [{bash: "npm test"}], errors: [1]` | `npm test`, a tool name, or empty |
| `declined` | `calls: [{bash: "rm -rf build"}], declined: [1]` | empty or a tool name |
| `skill` | `prompt: /review, invocation: review` | `review` |
| `followup-changes-files` | a skill turn with no edits, then an edit turn | the skill; cite the edit turns |
| `compaction` | `compaction: true` | none |
| `context` | `tokens: 180000` | token floor, such as `150000` |
| `cache-rebuild` | `cache_rebuild: idle` | `idle`, `model_switch` or empty |
| `model` | `model: claude-opus-4-1` | the model id |
| `model-switch` | consecutive turns on different models; cite the switching turns | none |
| `background-unseen` | `background_done_minutes_before: 20` | none |
| `job` | three `headless: true` sessions with the same prompt; cite `J1` | `J1` |
| `project` | `cwd` | the directory's base name |
| `short-prompt` | `prompt: continue` | word count or empty |

`command-only` needs session records the fixture builder does not write; a spec may offer it in `may_cite` but no case can use it.

## Writing rules

- An item is sent to the person's agent as "Make this change to my AI agent setup", so every kind is a setup change: an instruction rule, a command or skill, a hook, a setting, a script. Never a habit alone.
- Title, problem, change and unit are written to the person as "you", hold no figures, and never use grade, score, rank or a number followed by `%`.
- HISTORY shows each shell command only as its program and subcommand (`git push`, `npm run`, `cat`) and each tool only by name: no arguments, flags or file paths. Signal matching in Dram sees the full command, so a recorded answer may name `git push --force` only when the fixture's prompt or reply text names it. Every judge prompt says this.
- The model sees no tool output, no hook runs, no plan or permission mode, no worktree or container facts, no configuration history, no git or CI results. `look_for` uses only what HISTORY and SETUP hold; what it cannot see belongs in the definition's Detection section.
