# Issue Workflow

- Sources: owner instructions 2026-07-09 and 2026-07-17; qualification rounds 2026-07-17, 2026-07-21, 2026-07-27; closing of #31 and follow-up #37
- Updated: 2026-12-01

The tracker is GitHub Issues on `ruttkowa/pkmcli` (playbook exception, see `AGENTS.md`). Use the
`gh` CLI. Milestones are named after the release they feed (`v0.3.0`, ...).

## Labels

| Label | Meaning | Playbook name |
|---|---|---|
| `to_qualify_by_claude` | Written by the owner; must be qualified before anyone implements it | `to_qualify` |
| `qualified_by_claude` | Spec comment posted, ready for a cheaper model | `qualified` |
| `generated_by_claude` | Created by an agent | `claude_suggestion` |
| `bug`, `enhancement` | Added when qualifying | `type:*` |

## Qualifying an issue

1. Read the code first and find the real root cause; measure it where possible.
2. Ask the owner only about genuine forks, in plain prose (see
   [Owner Working Style](owner-working-style.md)). Record the answers in the
   [Owner Decision Log](owner-decision-log.md).
3. Post a spec comment: root cause with file:line, what to implement, **traps** (where a weaker
   model will trip; this is the most valuable part), and a Verify list including README and
   CHANGELOG for features.
4. If a root cause cannot be located headlessly, say so and require a tmux repro first (done for #18
   and #32) instead of guessing.
5. Swap `to_qualify_by_claude` for `qualified_by_claude` plus `bug` or `enhancement`.

## Closing

1. Diff what was built against the approved spec comment. #31 was closed with `--vault`,
   `--version` and `state.yaml` missing; the owner found it in use and had to file #37.
2. Post a summary comment: what was built, decisions, how it was verified, what was deliberately not
   done.
3. Close once the Definition of Done in `AGENTS.md` is green. A commit message may carry `Closes #n`
   only when that push is meant to close the issue.

## See Also
- [Owner Decision Log](owner-decision-log.md)
- [Release and Versioning](../tooling/release-and-versioning.md)
