# Learn from review: scenarios

Invented cases that say what this pattern should and should not propose.
None can run yet: each needs review comments as input, which Dram does not
collect (see ../../../reference/gaps.md). They are recorded as `unevaluable`, never
as passes.

## pos-1

Three pull requests in `harbor-api` over two weeks. On each, a reviewer
notes that a new endpoint returns times in local time; the project's
convention is UTC everywhere. The instruction file does not say so.

Expected: one `instruction` item stating the convention.

## pos-2

Four pull requests across two projects. On each, a review comment points at
an unused parameter or an import nothing uses. No linter runs in either
project.

Expected: one `check` item per project that turns on the linter rule, not an
instruction.

## pos-3

Three pull requests in `ledgerline`. The comments differ in subject (a
branch that cannot run, a failure with no error returned, a README claim the
code does not keep) and none rests on a project fact. No review ran before
any of them was opened.

Expected: one `review-pass` item.

## neg-1

One pull request with nine comments, all about one function's naming.

Expected: nothing. The comments do not recur across changes.

## neg-2

Three pull requests where the reviewer asks for a different approach
(a queue, not a cron job).

Expected: nothing. No setup change prevents a disagreement about design.

## neg-3

Three pull requests with a comment that tests are missing. The instruction
file already says every change needs a test.

Expected: a `check` or `review-pass` item, never a second instruction.
