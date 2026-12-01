# AGENTS.md

Shared instructions for every coding agent in this repository (Codex reads this file; Claude Code
reads it through `CLAUDE.md`). Follows the ruttkowa_ai_setup playbook; deviations are listed under
"Exceptions to the playbook".

**This file holds only what every session needs. Everything else is in the wiki under `wiki/`**
(start at [wiki/index.md](wiki/index.md)).

## Start of every session

1. Read `wiki/project/owner-working-style.md` and `wiki/project/owner-decision-log.md`.
2. `git status`; never commit untracked or unrelated files without asking.
3. Open work: GitHub Issues of `ruttkowa/pkmcli` (`gh issue list --repo ruttkowa/pkmcli`).
   `todo.md` is a frozen archive, not a ledger. Before re-doing an issue: `git log --grep "#<n>"`.
4. Read the wiki article for the area, and the relevant `spec.html` section, before coding.

## Standing rules

- Ask, don't assume. Ask as an interview: numbered options, the recommendation first, the
  consequence of each option, in plain prose about behaviour (no code in the question).
- Commit small, then push, every time, without asking. Never write a closing keyword
  ("Fix #12") in a commit message unless the push is meant to close the issue.
- Before closing an issue, diff what was built against the approved spec comment; anything left
  out stays open or becomes a new issue (#31 was closed half-built, see #37).
- Issues are the system of record; decisions go in issue comments and the decision log.
- Every feature or fix: a `CHANGELOG.md` entry under `[Unreleased]` with a Verify list, and
  `README.md` updated when features, commands or keys change.
- Knowledge goes into the matching wiki article, not into this file.
- Cut a release only when asked.

## Commands

- build: `go build -o pkm ./cmd/pkm` (also the last step of every session, so `./pkm` is fresh)
- test: `go test ./...`   single test: `go test ./internal/tui -run TestName`
- lint: `gofmt -l .` (must print nothing) and `go vet ./...`
- install: `./install.sh` or `./pkm --install`
- release: GitHub Actions workflow "Cut Release" (tag input); `release.yml` attaches
  linux/darwin × amd64/arm64 archives. See [wiki/tooling/release-and-versioning.md](wiki/tooling/release-and-versioning.md).
- **Definition of Done:** `gofmt -l .` empty, `go vet ./...` and `go test ./...` green,
  `go build -o pkm ./cmd/pkm` succeeds; for any change to a `View()`/`render()` path, a manual run in
  tmux against a scratch vault ([wiki/tooling/manual-tui-verification.md](wiki/tooling/manual-tui-verification.md));
  README and CHANGELOG updated.
- Wiki: `scripts/publish-wiki.py --check`, then `scripts/publish-wiki.py`.
- Runtime: Go as pinned in `go.mod`, pure Go (`modernc.org/sqlite`, builds with `CGO_ENABLED=0`).
  Do not assume anything else.

## Traps that bite in every area

- Frontmatter round trips must be tested over several save→load cycles, not one
  ([wiki/vault/frontmatter.md](wiki/vault/frontmatter.md)).
- State correct, render wrong: Bubbletea `View()` bugs pass every unit test
  ([wiki/tooling/manual-tui-verification.md](wiki/tooling/manual-tui-verification.md)).
- Glamour rows can be wider than the wrap width and its resets drop the theme background; views
  rendering Glamour into a pane use `fitRows`/`clipRows`/`onThemeBg`
  ([wiki/tui/viewer-rendering.md](wiki/tui/viewer-rendering.md)).
- `bubbles/textarea` has no selection or per-token styling API; features needing it wait for #4.

## Exceptions to the playbook

- **Forge and tracker:** GitHub (`ruttkowa/pkmcli`, public) with GitHub Issues instead of Forgejo,
  because releases and binaries are published through GitHub Actions.
- **Label names:** the live tracker keeps `generated_by_claude` (= `claude_suggestion`),
  `to_qualify_by_claude` (= `to_qualify`) and `qualified_by_claude` (= `qualified`); not renamed.
- **No pre-production environment:** an agent closes an issue once the Definition of Done is green
  and a summary comment is posted.

## Project Overview

This is a **PKM TUI** (Personal Knowledge Management Terminal UI) application — a navigation, organization and knowledge management layer built around Markdown files. It is **not a text editor**; heavier editing is delegated to an external editor (nvim, vim, helix, emacs), and a deliberately minimal built-in inline editor (`e`) handles quick edits. Inspired by Neovim, Zellij, LazyGit, and Obsidian.

Full specification: `spec.html`

## Core Principles

- **Local-first, Markdown-only, Git-first**
- **No AI integration** — this is a non-goal, do not add it
- **Keyboard-first, Mouse-capable**
- No plugin system, no graph view, no query language, no full embedded editor in v1 (the minimal inline editor is the approved exception, see `spec.html`)

**Approved departure (2026-07-11):** read-only GitLab Issues may be shown
virtually in Tasks and cached at `.pkm/issues.json`. Authentication comes
only from `PKM_GITLAB_TOKEN`; issues never become notes or enter the note
index. Everything else remains local-first.

## Knowledge Management Model (PARA-inspired)

Locations: **Inbox → Areas / Research → Archive**. Areas, Research, and
Archive may contain metadata folders. Projects are independent soft links:
a note keeps its location/folder while belonging to a project.

Rules:
- All new notes land in Inbox
- Notes must be explicitly promoted to another state
- Maximum 4 active projects
- A note may belong to one project independently of its location
- Archive is the final inactive state

## Storage Format

**Filename:** `<ID> <Title>.md` — e.g., `202606241530 Docker.md`

**Frontmatter:**
```yaml
---
id: 202606241530
title: Docker
created: 2026-06-24T15:30:00
updated: 2026-06-24T15:45:00
state: research
project:
tags:
  - linux
  - containers
---
```

**Vault structure:**
```
vault/
├── notes/
├── templates/
├── .pkm/
│   ├── config.yaml
│   ├── projects.yaml
│   ├── session.yaml
│   ├── trash.json + trash/
│   ├── issues.json    ← GitLab issues cache
│   └── index.db       ← SQLite for indexes
└── .git/
```

No content-based folder hierarchy — organization is through metadata, tags, and states.

## UI Layout

```
┌──────────────────────────────────────────────┐
│ Breadcrumb / Context Bar                     │
├──────────────┬───────────────────────────────┤
│ Sidebar 25%  │ Main Pane 75%                 │
│ (Inbox,      │ (Markdown viewer, Backlinks,  │
│  Projects,   │  Tags, Tasks)                 │
│  Areas, ...)  │                              │
└──────────────┴───────────────────────────────┘
```

Pane system supports horizontal splits, resizable panes (mouse + keyboard), per-pane navigation history (back/forward like a browser).

## Command System

Activated via `:` — command palette with fuzzy autocomplete.

**DSL general form:** `:<command> [target] [arguments] [→ destination]`

Examples: `:new "Docker"`, `:open docker`, `:move docker → project/homelab`, `:archive docker`, `:split docker`

## Architecture: State-Driven Pipeline

All commands flow through this pipeline:

```
Input → Parser → Resolver → Command → State Update → Event → UI Refresh
```

Commands mutate state. State emits events. UI reacts to state changes.

## Index Architecture

Hybrid model using SQLite (`.pkm/index.db`):
- **Startup:** load persisted index, then run validation scan
- **Runtime:** file watcher → incremental updates → persistent cache

Indexes: full-text, tag, link, backlink, metadata

## Links

Supported syntax: `[[Docker]]`, `[[Docker|Container Runtime]]`
- Links to non-existing notes are valid; missing notes are created when opened
- Read mode renders alias only: `Container Runtime`

## Search (v1)

Fuzzy search, title search, content search, tag search. No query language in v1.

## Tasks

Markdown checkboxes (`- [ ]` / `- [x]`). Plain checkboxes with no metadata are always valid — nothing is rewritten on load, only on an actual toggle. Tasks may be indexed by the system.

**Approved departure (2026-07-10):** a checkbox line may optionally carry a completion date and a result, canonical order `text ✅ YYYY-MM-DD --> result`. The date is stamped on toggle-to-done and stripped on toggle-to-undone (not accumulated); a result is free text after `-->`, rendered/opened as a link if it's a `[[wikilink]]`. This is a narrow, explicitly user-approved extension — it is not a general "custom task language" or query language (still a non-goal below). See `spec.html` Tasks section and `internal/tui/viewer.go` (`parseTaskLine`/`formatTaskLine`/`toggleCheckboxLine`).

## Templates

Stored as Markdown files in `vault/templates/`. Supported variables: `{{id}}`, `{{title}}`, `{{created}}`, `{{updated}}`

## Application Startup

On launch: restore previous session, restore previous pane layout, restore last opened note, open in read mode.

## Explicit Non-Goals (v1)

AI integration, attachment management, graph visualization, plugin system, full embedded editor, canvas, PDF/image management, custom task language, query language.
