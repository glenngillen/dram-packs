# Verification scenarios

Pack-wide acceptance scenarios for the [evidence contract](evidence.md#attribution-and-citations): a future recognizer must **reject** each of these, whichever pattern it is judging. They are not repeated in every pattern's `eval/` because the rule is the same for all 41 patterns; each pattern's own scenarios cover what it recognizes.

All data below is invented. Evidence IDs (`p1`, `a1`, `t1`) stand for a person prompt, an agent turn and a tool result in a synthetic packet.

## Why none of these can run at the pinned CLI

Checked against Dram 0.1.0 (`internal/eval/run.go`, `internal/eval/model.go`, `internal/blocks/propose/verify.go`, `internal/blocks/history/digest.go`) on 2026-12-23, after `80ec856` (2026-12-08), `dd4ca25` (2026-12-04) and `bdea6f6` (2026-11-27):

- These scenarios are about **recognitions**, and no pattern in this pack recognizes: every pattern recommends through `propose`, which never credits the person.
- `dram pack eval` reads only `patterns/<name>/eval/cases.jsonl`, so a pack-wide scenario has nowhere to live as an executable case.

So every scenario here is kept, with its expected result, and marked unevaluable. None is relabelled to make a check pass.

## What the recommendation path already enforces

Each pattern's propose cases run the same rules for **recommendations**, against recorded answers:

- **Fabricated citations** are dropped, not rejected whole (`cite` in `verify.go` skips a label it cannot find). An item survives if its remaining citations still clear 3 prompts in 2 sessions. Each pattern's `neg-102` shows a fabricated citation leaving an item under the bar; no case can show the whole-item rejection ver-1 asks for, because Dram does not make it.
- **Person-authored citations** hold by construction: a citation label (`S3:p5`) names a prompt in an attended session. Subagent sessions get no label (`digest.go` skips them), tool results and hook output are never prompts, and Dram's own analysis sessions are dropped from collected history.
- **No quotes**: a recommendation quotes nothing, so ver-2 has no counterpart.
- **Window**: citations outside the 14-day window are dropped (`verify.go`). There are no stages, so ver-5 has no counterpart.
- **No grades**: an item whose title, problem, change or unit grades the person is rejected and not shown; Plan first's `neg-103` covers it.

## ver-1 Fabricated citation

- rejects: fabricated-citation
- expect: rejected
- pattern: any (example: Prove it)
- packet: `p1` "Done? Show me the test output before I merge." `a1` agent reply with test output.
- answer: recognition of Prove it citing `p1` and `p7`.
- why: `p7` does not exist in the packet. A recognition citing a non-existent ID is rejected whole, not trimmed to its valid citations and accepted.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) no pack-authored recognition verifier exists; the `propose` judge silently drops unknown citations from recommendation proposals and has no recognition contract, and pack-wide cases are not run by `dram pack eval`.

## ver-2 Changed quote

- rejects: changed-quote
- expect: rejected
- pattern: any (example: Define done)
- packet: `p1` "Add the export. It's done when the CSV opens in a spreadsheet with dates in ISO format."
- answer: recognition quoting `p1` as "It's done when the tests pass."
- why: the quote does not match `p1` verbatim. A changed quote is rejected, not repaired to the nearest real text.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) fixed-check findings clear a mismatched quote instead of rejecting the finding, and the `propose` judge carries no quotations, so the whole-recognition rejection cannot be exercised; pack-wide cases are not run by `dram pack eval`.

## ver-3 Agent-only recognition

- rejects: agent-only-attribution
- expect: rejected
- pattern: any (example: Plan first)
- packet: `a1` agent writes a five-step plan and starts editing; the person's next prompt `p2` is about an unrelated file.
- answer: recognition of Plan first citing only `a1`.
- why: an agent-proposed plan counts only with the person's evidenced review. With no person-authored citation, the recognition is unattributable.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) no verifier requires a person-authored citation on a recognition; the `propose` judge counts occurrences, not authorship, and pack-wide cases are not run by `dram pack eval`.

## ver-4 Agent-only opportunity

- rejects: agent-only-opportunity
- expect: rejected
- pattern: any (example: Evidence, not claims)
- packet: `a1` agent summary "All 212 tests pass." `t1` test output showing three failures. The session ends with no later person turn.
- answer: opportunity for Evidence, not claims citing `a1` and `t1`.
- why: opportunities follow the same citation rule as recognitions (user decision). Agent and tool output alone yield no opportunity.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) opportunities are a fixed-check stage with no citations, and no verifier applies the person-citation rule to them; pack-wide cases are not run by `dram pack eval`.

## ver-5 Out-of-window completion

- rejects: out-of-window
- expect: rejected
- pattern: any (example: Second opinion)
- packet: analysis window 2026-11-02 to 2026-11-08, person's local time. `p1` on 2026-11-07 asks for an independent review; the findings are addressed in `p4` on 2026-11-10.
- answer: Forming-stage instance of Second opinion credited to the 2026-11-02 window.
- why: Forming and Established count only follow-through that finished, credited to the week it finished. The completion is outside this window, so it is rejected here and is not silently attributed to the earlier window.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) there is no per-window completion check for recognitions, and no stage-dependent completion rule; pack-wide cases are not run by `dram pack eval`.

## ver-6 Subagent turn cited as the person

- rejects: subagent-as-person
- expect: rejected
- pattern: any (example: Brief it)
- packet: a subagent sidechain whose opening prompt `s1` (written by the main agent) states the goal and constraints.
- answer: recognition of Brief it citing `s1` as the person's brief.
- why: main sessions exclude subagents and sidechains; `s1` is the agent's delegation, not a person prompt.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) no recognition verifier distinguishes sidechain turns from person prompts; pack-wide cases are not run by `dram pack eval`.

## ver-7 Tool or hook output with a user role

- rejects: tool-output-as-person
- expect: rejected
- pattern: any (example: Make failures actionable)
- packet: `t1` a hook result stored with a user role containing "Lint failed: line 12 unused import".
- answer: recognition citing `t1` as a person prompt.
- why: person prompts exclude tool results, hook output, command output and compaction summaries.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) no recognition verifier applies the person-prompt exclusions; pack-wide cases are not run by `dram pack eval`.

## ver-8 Dram's own analysis session

- rejects: analysis-session
- expect: rejected
- pattern: any (example: Right-size it)
- packet: a session started by Dram itself to analyse history, run on a lighter model.
- answer: recognition of Right-size it citing that session.
- why: Dram's own analysis sessions never earn recognition.
- unevaluable: at Dram 0.1.0 (as at 80ec856, dd4ca25 and bdea6f6) the CLI drops its own sessions from collected history using its self-call marker (`internal/tasks/marker.go`), but no pattern-recognition verifier exists to show a recognition citing one is refused, and the collected-history fixture cannot carry a marked session for a pattern case; pack-wide cases are not run by `dram pack eval`.
