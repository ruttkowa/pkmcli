# Frontmatter

- Sources: #12 verification session 2026-07-10; #41 and #63 (2026-12-01); `internal/vault/frontmatter.go`; `internal/vault/vault_test.go`
- Updated: 2026-12-01

Notes are `<ID> <Title>.md` with YAML frontmatter (`id`, `title`, `created`, `updated`, `state`,
`project`, `folder`, `tags`), parsed by `parseNote` and written by `marshalNote` in
`internal/vault/frontmatter.go`. The format itself is documented in `AGENTS.md` and `README.md`.

## Trap: blank-line accretion

`parseNote` stripped only one leading `\n` after the closing delimiter (`TrimPrefix`) while
`marshalNote` always re-added one separator. Every checkbox toggle round-trips through save, the
fsnotify reload and save again, so each toggle added one permanent blank line. A single round trip
looked fine, and `TestFrontmatterRoundTrip` passed for months. The fix uses `TrimLeft`, which also
heals already-damaged notes on their next load.

**Rule:** any change to the frontmatter/body boundary is tested over several save→load cycles. The
pattern is `TestSaveLoadCycleDoesNotAccumulateLeadingBlankLines` (5 cycles, zero leading blank lines
each time).

## Other facts

- Unknown frontmatter keys are kept as YAML node pairs (`Note.extra`, filled by `unknownKeys`) and
  appended after pkm's own keys on save (#63). A new pkm field must be added to `knownKeys` in
  `internal/vault/frontmatter.go`, or it is written twice.
- `created`/`updated` without a UTC offset (the documented `2026-06-24T15:30:00` form, also
  `2026-06-24T15:30`) are rewritten in memory to RFC 3339 in local time before YAML decoding
  (`withLocalOffsets`); YAML into `time.Time` demands an offset, and such notes used to vanish (#41).
- `ListAll` skips a file that fails to parse; `NormalizeNotes` returns the error and aborts the
  whole reconciliation for every file. One malformed note therefore stops adoption of all others.
- A file without frontmatter parses without error as `State == ""`; such notes are auto-adopted into
  Inbox (#27).
- `GenerateID()` (`internal/vault/vault.go`) has minute resolution (`YYYYMMDDHHmm`). Anything that
  creates several notes in one minute (import, adoption) must check how the caller avoids duplicate
  IDs before relying on it; this was a known trap when #27 and #33 were planned.

## See Also
- [Manual TUI Verification](../tooling/manual-tui-verification.md)
