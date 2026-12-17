## Project overview

`execspec` ships `xspec`, a Go 1.27 single-binary CLI (`github.com/exec-cmd/execspec`) using Cobra. It manages a private, git-ignored `spec/` directory for AI-assisted spec-driven development: a living system spec (`SYSTEM.md` for small projects or `system/` with `INDEX.md` + modules for large ones), unnumbered `ideas/` (`kind: idea|bug|drift`, `status: raw|ready`), flat `archive/`, and global/local settings (`level`, `lang`, `spec_lang`). It also embeds and installs three agent skills (`execspec`, `execspec-interview`, `execspec-sync`). It makes no LLM or network calls.

## Repository layout

- `src/xspec/main.go`: entry point.
- `src/cli/`: Cobra commands (`init`, `new`, `status`, `done`, `config`, `install`), flags, and output only.
- `src/spec/`: layout, templates, global/local config, idea scanning and creation, `Done`, `Status`; independent of Cobra.
- `src/spec/spec_test.go`: tests in temp directories.
- `src/skill/`: embedded agent skills under `src/skill/skills/` (source of truth) and their installer (`embed.go`, `embed_test.go`).
- `assets/`: project logo (`logo.png`) and screenshots.
- `docs/user/`: usage and workflow for users. `docs/dev/`: internals; read `docs/dev/architecture.md` before changing `src/spec`.
- `.github/workflows/`: CI verification and tagged cross-platform releases.
- `Makefile`: fmt, vet, test, build.

## Usage and verification

```sh
go run ./src/xspec --help
go test ./...
go vet ./...
make            # fmt, vet, test, then build/bin/xspec
```

## Change rules

- Keep CLI code in `src/cli` and spec logic in `src/spec`.
- A change to the `spec/` layout or file format touches three places together: `src/spec/templates.go` (and parsers), the skills in `src/skill/skills/`, and `docs/user/workflow.md`.
- Run `gofmt` (or `make fmt`) after Go changes and add focused tests for new behavior.
- Report only checks that were actually run.
