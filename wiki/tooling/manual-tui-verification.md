# Manual TUI Verification

- Sources: the config-pane Variables incident of 2026-07-05; owner rule of the same day
- Updated: 2026-12-01

Any change that touches a `View()` or `render()` path in `internal/tui` is verified by driving the
real binary, not only by `go test ./...`.

## Why

Bubbletea renders `View()` as a pure function of state, and the tests exercise state transitions,
not rendered strings. On 2026-07-05 the Variables tab of `:config` had full unit coverage and a
green build, yet typing a brand-new variable's value showed nothing: the text input captured the
keys, but `renderVariables` had no case for "adding a new variable's value" and kept showing the
static "+ Add variable" label. Only a manual run caught it. State correct, render wrong is this
architecture's typical bug class.

## How

```sh
go build -o pkm ./cmd/pkm
tmux new-session -d -s pkmtest -x 140 -y 40 "./pkm $(mktemp -d)"
tmux send-keys -t pkmtest -l 'N'      # one character per send-keys, ~0.1 s apart
tmux capture-pane -t pkmtest -p       # inspect what is really on screen
tmux kill-session -t pkmtest
```

- Send one character per `send-keys -l` call with a short pause; a whole word in one argument can
  silently drop keystrokes.
- Compare the captured screen with what the state should show, not only that nothing crashed.
- Test narrow widths too (for example `-x 30`): #26 was lines wider than the pane, wrapped by the
  terminal.
- Use a scratch vault, never a real one.

## See Also
- [Frontmatter](../vault/frontmatter.md)
- [Issue Workflow](../project/issue-workflow.md)
