# Recognition preview

An experimental pack, kept apart from `core/` on purpose.

`core/` recommends every pattern through Dram's `propose` block, generated
from `authoring/propose/`. Its recognition cases are unevaluable there and
stay so. This pack takes one of those patterns, Define done, and runs it
through the `recognize` block instead, to find out whether recognition works
end to end before anything in `core/` changes.

It needs a Dram build with the `recognize` block, which no released build
has yet. The revision `core/` was checked against does not load it.

## What differs from `core/patterns/define-done`

- The pattern id is `glenngillen/define-done-recognized`, so both packs can be
  loaded together.
- `judge.md` is the recognition rule from the core pattern's `recognition.md`,
  restated around one prompt: a case is the prompt that starts a feature or
  fix. The definition is not narrowed: criteria must come before the first
  edit and the result must be checked against them.
- The `recognize` block knows two outcomes for a case, met and not met. The
  core definition has three: recognized, not recognized, and an opportunity
  only when accepted work was reopened. Here every case that is not met is
  counted and cited, so `report.not_seen` is worded for that and is not the
  core pattern's sentence.

## Checking it

```
dram pack validate recognize-preview
dram pack eval recognize-preview
```

The cases replay recorded answers, so they test Dram's checking of a case
(the quote, the count), not the prompt in `judge.md`.
