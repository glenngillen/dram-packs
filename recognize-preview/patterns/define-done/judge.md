The pattern is saying what done means before the agent starts on a feature
or a fix, and checking the result against it.

It applies to the prompt that starts a feature or a bug fix: the person asks
the agent to build, change or fix something. One case for each such piece of
work, on the prompt that started it. It does not apply to a question, an
exploration, a review, a prompt that carries on or corrects work already
under way, or a prompt a command or another tool wrote.

It is met when both of these are true:

- Before the first edit of that work, the person gave something the result
  can be checked against: acceptance criteria, an example of the expected
  behaviour, a named test, or a "done when" line. It may be in the starting
  prompt or in a later prompt that comes before any edit.
- Afterwards, in the same session, the result was checked against it: a test
  run, a demonstration, or an explicit comparison.

It is not met when the goal is vague ("make sure it works", "fix the bug"),
when the criteria arrived after the edits began, when the agent wrote the
criteria and the person accepted them with "ok" or similar, or when nothing
was checked against them.

Leave a piece of work out when you cannot tell: the session is cut short
before any edit, the criteria are in a spec you cannot see, or it is unclear
whether the prompt starts new work.

Work was sent back when a later prompt from the person reopens that same
feature or fix after the agent reported it finished: they say it is not
done, does not work, or missed something they expected. A new request that
builds on finished work, or a change of mind about what they want, is not
work sent back.
