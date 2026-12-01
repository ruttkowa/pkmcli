# Viewer Rendering

- Sources: #40 (owner report and measurements 2026-12-01); `internal/tui/viewer.go`, `internal/tui/issues.go`
- Updated: 2026-12-01

Notes and GitLab issue details are Markdown rendered by Glamour, cached in `preRender` (never in
`View()`), and drawn by `render` into a pane of exactly `width` × `height` cells.

## Two Glamour traps

1. **Over-wide rows.** Glamour word-wraps prose but leaves unbreakable tokens (a hyphen-free URL, a
   long word) on one row wider than the wrap width. The pane's final `lipgloss` `Width()` re-wrapped
   such rows into extra rows; `Height()` is a minimum, not a cap, so the pane grew taller than its
   frame while such a row was on screen (34 instead of 30 rows). Fix: `fitRows` re-wraps over-wide
   rows at the content width (`width-2`), keeping the indentation, **in `preRender` before the
   link/checkbox/code row maps are built**, so the maps index the rows that are drawn. `render` then
   clips rows (`clipRows`) and sets `MaxWidth`/`MaxHeight`.
2. **Two backgrounds.** Glamour ends styled runs with SGR resets (`\x1b[0m`, `\x1b[49m`), which fall
   back to the terminal's own background, while the pane padding carried the theme background. The
   boundary followed the line lengths. Owner decision: theme background on every cell. Fix:
   `onThemeBg` re-applies the theme background after every reset in the visible rows.

Any new view that renders Glamour output into a fixed pane needs the same three helpers.

## Tests

`internal/tui/viewer_layout_test.go`: frame exactly `width` × `height` with unbreakable rows, rows
fit the content width after `preRender`, and no cell on the terminal background (replays SGR state
under a forced TrueColor profile; without it lipgloss emits no colours in tests and the check passes
trivially).

## See Also
- [Manual TUI Verification](../tooling/manual-tui-verification.md)
