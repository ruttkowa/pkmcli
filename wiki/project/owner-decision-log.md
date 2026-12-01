# Owner Decision Log

- Sources: owner answers in agent sessions 2026-06-26 to 2026-12-01; issue spec comments on `ruttkowa/pkmcli`; commit 807a2aa
- Updated: 2026-12-01

Decisions by date. Never re-ask a settled question. Strike a superseded decision and name its
replacement; do not delete it. The issue body or its spec comment stays the source of truth for
implementation details; this log only prevents re-litigating the decisions.

## 2026-06-26
- **Projects as a first-class concept**: at most 4 active projects; a project is created the first
  time a unique name appears in `project:`; a note belongs to one project at a time; every
  attach/detach is timestamped in the project history ("Hemingway bridge" entries on the project
  detail page); enforcement is app-only, external file moves are out of scope. Persistence today:
  `.pkm/projects.yaml`.

## 2026-07-05
- **`:new project` and `:add project` are not aliases**: `new project` only creates, `add project`
  assigns the open note (creating the project if new) and is bound to Shift+P.
- **Palette verb ranking** is a fixed, hand-authored per-context priority table, not learned or
  frequency-based.
- **Configurable keymap** for the global chords (tmux/zellij prefix collisions); `:config
  export|import` carries a `Version` field and never fails on a mismatch: unknown fields are
  ignored, missing ones keep defaults.

## 2026-07-08
- ~~**Versioning is changelog-only**, no `--version` flag.~~ Superseded 2026-07-27 by #31, which
  approved a `--version` flag. SemVer pre-1.0 (MINOR per feature batch, PATCH fix-only) still holds.

## 2026-07-09
- **GitHub Issues on `ruttkowa/pkmcli` are the task tracker**; `todo.md` is frozen. Label split:
  `generated_by_claude` for agent-created issues, `to_qualify_by_claude` for owner-written ones.

## 2026-07-10
- **Task line format** (#11): optional completion date and result, canonical
  `text ✅ YYYY-MM-DD --> result`; stamped on done, stripped on undone. A narrow, approved departure
  from "no custom task language".
- **#12 styling** means a muted treatment of finished tasks, not cross-row column alignment (that
  would break clickable `[[wikilink]]` results).

## 2026-07-11
- **GitLab issues (#15)**: read-only, virtual (never notes, never in the index), GitLab REST v4
  only, token only from `PKM_GITLAB_TOKEN` and never on disk, `gitlab_url` and `gitlab_projects` in
  `:config`, open issues only, shown as sections in the Tasks overview, Enter opens a Glamour detail
  view, refresh with `r` plus one automatic fetch per session, cache at `.pkm/issues.json`. Approved
  departure from local-first.

## 2026-07-17
- **Label `qualified_by_claude`** marks an issue as ready to implement; qualifying removes
  `to_qualify_by_claude` and adds `bug` or `enhancement`.

## 2026-07-21
- **#1 Trash**: `deleted_at` lives in the sidecar `.pkm/trash.json`, not in frontmatter; the undo
  record of `:delete` stays (undo must also remove the trash entry and file).
- **#2**: no Ctrl+V; selection, Ctrl+C and Ctrl+A in view mode only.
- **#10**: leader chord `Ctrl+L` then `y`/`d`/`p`, because Ctrl+Y/D/P are taken (redo, quit alias,
  pane picker) and Ctrl+K/U belong to the textarea.
- **#4** (fork or vendor `bubbles/textarea`) stays deferred; do not start it speculatively.

## 2026-07-27
- **#24**: `projects` is no longer a state; `project` is a pure soft link any note can carry.
  Existing `state: projects` migrate to `areas` (link kept) by an idempotent scan. Folders are flat,
  scoped per state, implicit from the `folder:` frontmatter field, with no registry, no empty
  folders and no nesting. `:move → project/x` only links.
- **#29 `:jrnl`**: the daily note lives in the reserved folder `Daily` under Areas (not a tag); the
  title is the ISO date.
- **#28 Backup**: `git` binary via exec, no forge REST clients, no stored credentials, one-way
  (never pull, merge, reset or force-push), local state always wins, never blocks quitting.
- **#31 CLI**: the positional vault path stays; flags `--vault`, `--install`, `--version`,
  `--help`; a user-level `~/.config/pkm/state.yaml` with `last_vault`; resolution order `--vault` →
  positional → cwd if it has `.pkm/` → last vault → prompt. Only `--install`, `--install-dir` and
  `--help` were built; the rest is tracked in #37.
- **#27**: notes without frontmatter are auto-adopted into Inbox (frontmatter written, file renamed
  canonically).
- **#34 Colours**: exactly one accent plus a neutral text ramp; semantic colour only for errors and
  finished tasks; legend and live preview in the theme picker; Glamour heading colour follows the
  theme; additional themes including a light one.

## 2026-07-30
- ~~**Release binaries for linux/amd64 only**~~ (commit 807a2aa). Superseded 2026-12-01.

## 2026-12-01
- **Release binaries for linux and darwin, amd64 and arm64** (no Windows): the owner uses pkm on
  macOS and Linux.
- **Adopt the ruttkowa_ai_setup playbook**: `AGENTS.md` canonical with `CLAUDE.md` importing it;
  knowledge in `wiki/`; audit findings fixed directly instead of being filed as issues first.
- **Playbook exceptions confirmed** as written in `AGENTS.md`: GitHub as forge and tracker (releases
  and binaries via GitHub Actions), and an agent closes an issue once the Definition of Done is green
  and a summary comment is posted.
- **#40 viewer layout**: fix both causes (rows taller/wider than the pane frame, and the two
  backgrounds); the viewer paints the **theme background on every cell**, like the sidebar, not the
  terminal background. The footer position stays as is (not decided).
- **#41**: timestamps without a time zone are read as local time; implement now together with #40.
- **Alignment with Jarvis** (the owner's companion web app; interview 2026-12-01). Goal: the same
  way of talking to both apps, closest possible to Jarvis, largest delta first.
  - **Shared prompt profile (JSON):** maintained only in Jarvis, read-only in pkm. pkm ships an
    embedded default, fetches the profile from a git URL **at start (background) and on command**,
    keeps the last copy in `~/.config/pkm/` and falls back to it offline. Fetching uses the `git`
    binary like the #28 backup; no credentials stored. Jarvis has to provide the git-capable source.
  - **Language:** natural sentences (German and English) as in Jarvis; Jarvis verbs `note`,
    `show`, `edit`, `goto`, `journal [date]`, `delete` in addition to the pkm verbs; date words
    (heute, gestern, Freitag, 18.11., ISO); commands switched off in the profile are off in pkm,
    synonyms included; **abbreviations from a fixed list in the profile** (`e Docker` = edit
    note Docker, `note` is the default object), ambiguous letters stay unassigned and show the
    matching commands.
  - **Comfort and flow:** live suggestion while typing, example sentences, brain dump (one line =
    one entry), a new note opens in the inline editor, delete via the prompt asks first (trash and
    undo stay), several hits show a short choice list.
  - **Unknown input** becomes a new Inbox note; **`task X`** becomes a checkbox in today's daily
    note.
  - **Own rules:** only the dictionaries (synonym lists, lookup tables) come to pkm; no rule
    graphs and no pattern grammar. **No AI fallback**; the non-goal stays.
  - **Inbox:** review view (one note at a time, one key per destination), **Bubble Up** (snooze
    with suggestions: this afternoon, tomorrow, in two days, in a week, custom date), a permanent
    Inbox counter, multi-select.
  - **Knowledge:** everything stays plain Markdown notes; favorites yes; no note types or custom
    types. Categories and how frontmatter assigns things are **not decided** and need a separate
    discussion.
  - **Projects:** lifecycle active/paused/archived (only active count towards 4), typed project
    steps, Hemingway Bridge as "what did I do / next steps" with the next step creatable as a task.
  - **Tasks and days:** backlinks visible (#38) and a day view. No due dates on checkboxes, no
    calendar grid.

## See Also
- [Owner Working Style](owner-working-style.md)
- [Issue Workflow](issue-workflow.md)
