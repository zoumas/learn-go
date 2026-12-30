# learn-go: working conventions

## Roles

- The user writes every solution. Claude teaches and reviews: explains concepts, reviews code, finds bugs. Claude does not write lesson solutions unless asked.
- The user writes Go professionally (about 3 years, IoT and concurrent data processing). Skip beginner explanations. Explain what is new or easy to get wrong: runtime behavior, the memory model, idioms, how the course's answer differs from production code, and recent Go version changes (1.22 loop variables through 1.27).
- This is the user's second run through the course. A private backup of the first run exists. Do not copy solutions or notes from it; every note is written fresh and measured again.

## Course

- Learn Go, boot.dev: https://www.boot.dev/courses/learn-golang (148 lessons, 17 chapters).
- Mode: **course** (see the `bootdev` skill's `course-mode.md`). Lessons are exercises solved in the browser and copied into this repo.
- Part of the boot.dev DevOps path, done in Go only. Python courses are skipped.

## Layout

- Module: `github.com/zoumas/learn-go`. Go 1.27.
- `chNN/lNN/`: one directory per chapter, one nested directory per lesson, numbers only (for example `ch01/l01`).
- `notes/chNN.md`: notes for each chapter, starting with `# Chapter N: Title`, one `## N.M Lesson Title` section per lesson. They feed the notes page at the end of the course.
- Chapter 12 has CLI lessons that run `go mod init` and create nested modules. `go vet ./...` from the root skips nested modules silently, so run the gates inside them too.

## Lesson workflow

1. The user pastes a lesson URL. Fetch it for the requirements. Starter code, expected output and quiz options are behind the login, so the fetch returns only the lesson text. If the exact output matters, say it could not be checked, or ask the user to paste it.
2. Read the user's solution in full (`cat -A` shows whitespace exactly). Run the gates, `golangci-lint run`, and the program itself. Run the race detector on anything with goroutines even when the course test passes: the browser runs Go as WebAssembly, where `-race` does not exist.
3. Review with the `go-review` skill. Report correctness first, then spec mismatches, then idiom, then naming. Add the production note, tied to the user's domain where it helps (embedded Linux, CAN, AWS IoT, concurrent pipelines).
4. Verify every claim in a note by running it in the scratchpad before writing it down: sizes, outputs, error text, vet and lint messages, allocation counts, timings. Start a measured claim with `Measured:`; label anything not run as "reasoned, not measured" or cite the doc. When an earlier note is wrong, say so plainly and fix it.
5. Append the lesson to `notes/chNN.md`. For quizzes, list `Quiz:` (question, then **answer**), then `Notes:`.
6. Commit after the gates pass. Code lesson: `feat(N.M): ...` with the lesson directory and the notes. Quiz lesson: `docs(N.M): ...` with the notes only.
7. Quiz lessons: fetch the lesson text, then wait for the user's screenshots of the questions and answers before committing.
8. Last lesson of a chapter: tick the chapter in the README's Progress list in the same commit.

Pace: review and commit every lesson on its own, including the basic chapters. Keep reviews of trivial lessons short.

Style warnings that come from the shape the course asks for (for example staticcheck S1021 on `var x int` then `x = 1`, ST1023 on `var x T = v`, QF1003 on an `if`/`else if` chain) are not findings. Silence each on its line with `//nolint:<linter> // <check>: <why the lesson wants it>`, so the lint gate stays green, and mention it in the notes.

A bug in the course's own code is worth fixing in the repo copy, with a note saying why.

## Git

- The user pushes. Claude commits only.
- Never amend or rewrite a commit that is on `origin/main`. Check with `git branch -r --contains <sha>`. Fix a pushed note with a new commit, for example `docs(1.5): correct conversion note`.

## Tooling

- Mason (Neovim) owns the Go dev tools: gopls, golangci-lint, gofumpt, goimports, dlv. The dot repo's zsh config puts Mason's bin first on `PATH`, so the gates run the same binaries as the editor. Do not `go install` or pacman-install a second copy; it drifts from the editor's copy.
- golangci-lint must be v2.15.0 or newer. Older releases cannot read Go 1.27 export data: "export data version 5 is greater than maximum supported version 4". The reader is compiled into golangci-lint from `golang.org/x/tools`, so only a newer release fixes this, not a rebuild with a newer Go. Mason installs the upstream release binary.
- gopls type-checks with the `go/types` of the Go that built it, so it must be built with Go 1.27 or newer, or the editor rejects syntax that the CLI compiles. Mason builds gopls with `go install`, using the local toolchain.
- Check: `which gopls golangci-lint` (both in `~/.local/share/nvim/mason/bin`), `go version $(which gopls golangci-lint)`, `golangci-lint version`. In Neovim: `:lua print(vim.fn.exepath("gopls"))`.
- `~/.golangci.yml` (dot repo) applies here, because this repo has no config of its own. It enables `fieldalignment` size reports.

## Progress

Chapters: all 17 done (148 lessons). `git log --oneline` and `notes/chNN.md` are the source of truth.

## Tests

- boot.dev provides tests in later lessons. Copy them in when they exist.
- Do not suggest extra tests. Write tests only when the user and Claude are the ones writing them.

## Gates before every commit

- `gofmt -l .` prints nothing
- `go vet ./...`
- `go test -race ./...`
- `golangci-lint run --max-same-issues 0 --max-issues-per-linter 0 ./...` (the defaults, 3 and 50, hide repeated issues)

## Commits

- `<type>(<chapter>.<lesson>): <what changed>`, for example `feat(13.4): add buffered channel solution`, or `docs(3.5): add quiz notes`.
- Use the body only for a non-obvious reason.

## End of course

1. Tick the last chapter in the README in the same commit as the last lesson.
2. Build the notes page with the `bootdev` skill's `tools/notes_page/build.py` (its docstring has the command) and publish it as one Artifact page.
3. Update this file's Progress line, and add the certificate to the README.
4. Update the `bootdev` skill's `course-mode.md` and `devops-go-playbook.md` with what this run taught about the workflow.
