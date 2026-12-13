# Contributing

Thanks for looking. This project is small on purpose, so the rules are short.

## Before you open a PR

```bash
gofmt -l .          # must print nothing
go vet ./...
go test -count=1 ./...
```

## The one hard rule

`internal/predict/readme_examples_test.go` pins every example printed in
`README.md` / `README_EN.md`. If you change behaviour, either keep the examples
working or update both the test and the README in the same commit. Documentation
that does not reproduce is a bug.

## Adding a command to the catalog

1. Add a `CommandSpec` in `internal/predict/builtins.go`:
   - `Command` must be a real, runnable command (placeholders such as
     `archive.tar.gz` are acceptable when the shape is obvious).
   - `Keywords` should include both the Chinese phrasing a user would actually
     type and the English equivalent.
   - Set `Platforms` when the command only exists on one OS.
   - Set `ProjectTypes` when the command only makes sense inside that kind of
     project.
2. If the new command has a direction (compress/extract, start/stop, add/remove),
   add a case to `directionConflict` in `internal/predict/gating.go` and cover it
   in `TestDirectionConflict`. A safe command that means the opposite of the
   request is the most dangerous suggestion this tool can produce.
3. Add the phrasing to `readme_examples_test.go` only if it also appears in a
   README example.

## Adding a phrasing to the semantic layer

Phrases live in `builtinConcepts` in `internal/semantic/builtin_embedder.go`.
Keep concept ids stable (they are vector axes) and append new concepts at the
end. If you add a concept, bump `conceptDim` accordingly — the on-disk cache is
invalidated automatically by the dimension check.

Never add a phrase that maps "do X" onto the "undo X" axis.

## Commit messages

`type: summary`, where type is one of `feat`, `fix`, `perf`, `docs`, `test`,
`chore`, `refactor`. Keep the subject under 72 characters.

## Reporting a miss

The most useful issue is one sentence: the exact words you typed, the command
you expected, and your OS + shell. Open it at
https://github.com/hailuo1122/cliai-semantic/issues
