# Overview

- Sources: `spec.html`, `PRODUCT.md`, `AGENTS.md` (2026-12-01)
- Updated: 2026-12-01

pkm is a keyboard-first terminal UI over a local Markdown vault: navigation, PARA-style
organization (Inbox → Areas / Research → Archive, projects as soft links), templates, tasks, a
daily journal, search and recovery. Editing stays in the user's own editor, apart from a minimal
inline editor for quick changes. The vault stays plain Markdown with YAML frontmatter, portable and
Git-friendly.

Where the durable *why* lives:

- `spec.html`: the product specification and the non-goals.
- `PRODUCT.md`: users, purpose, design principles and anti-references.
- [Owner Decision Log](owner-decision-log.md): every approved departure and design fork.
- `README.md`: the user-facing reference for all modes, hotkeys and commands, plus the developer
  reference (DSL grammar, autosuggest slot rules, checklist for adding a command).

Stack: Go (version pinned in `go.mod`), Bubbletea/Bubbles/Lipgloss/Glamour, `modernc.org/sqlite`
(pure Go, no cgo), fsnotify. Packages: `internal/vault` (files, frontmatter, projects, trash),
`internal/index` (SQLite index), `internal/tui` (all UI), `internal/cmdpalette`, `internal/gitlab`
(read-only issues), `internal/backup`, `internal/installer`; entry point `cmd/pkm`.

## See Also
- [Owner Working Style](owner-working-style.md)
- [Issue Workflow](issue-workflow.md)
