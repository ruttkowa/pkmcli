# Owner Working Style

- Sources: owner prompts in agent sessions 2026-06-26 to 2026-07-31; the audit session of 2026-12-01
- Updated: 2026-12-01

How the owner works with agents. Read it at the start of a session so they never have to repeat
themselves.

## Who the owner is

Sole developer and daily user of pkm, on macOS and Linux (amd64 and arm64). Writes in German or
English; answer in the language of the request. Tests by running `./pkm` right after a session.

## How requests arrive

- Short requests, often a batch of fixes at once, or a GitHub issue written in a few lines (label
  `to_qualify_by_claude`), which an agent must qualify before anyone implements it.
- Decision rounds: the owner answers a numbered set of questions; the answers are then binding (see
  the [Owner Decision Log](owner-decision-log.md)).

## Standing rules (with dates)

1. **Build the binary at the end of every session** (`go build -o pkm ./cmd/pkm`) so `./pkm` can be
   tested immediately (first build session, June 2026).
2. **Keep `README.md` current** whenever a feature, command or keybinding changes (first build session, June 2026).
3. **Front-load the todo list:** before multi-step work, write out every todo including inferred
   sub-tasks and the open questions, and ask before tackling them ("remember all of those todos
   including open questions to ask me before tackling any of the to dos", 2026-07-02).
4. **Verify UI work by driving the real TUI**, not only through unit tests (2026-07-05, see
   [Manual TUI Verification](../tooling/manual-tui-verification.md)).
5. **CHANGELOG entry with a Verify list** for every feature or fix (2026-07-08).
6. **GitHub Issues are the only todo list** ("from now on use only the GitHub Repository Issues to
   work with Todos", 2026-07-09); `todo.md` is a frozen archive.
7. **Ask in plain prose:** decision questions describe behaviour and trade-offs, with no code
   snippets or previews; file:line references belong in the issue write-up (2026-07-17).
8. **Decisions are not re-litigated** once recorded (2026-07-11, 2026-07-21, 2026-07-27).
9. **Releases ship binaries for macOS and Linux, amd64 and arm64** ("Ich nehme das Ding sowohl am
   Mac als auch unter Linux her", 2026-12-01).

## See Also
- [Owner Decision Log](owner-decision-log.md)
- [Issue Workflow](issue-workflow.md)
