# CLAUDE.md

@AGENTS.md

## Claude Code only

- Ask with `AskUserQuestion`: 1 to 4 questions, the recommended option first, plain prose about
  behaviour, no code snippets or previews in the question.
- Permissions: `.claude/settings.json` is the shared allowlist; `.claude/settings.local.json` stays
  machine-local. No project skills yet; if one is added, put it in `.agents/skills/<name>` and
  symlink it into `.claude/skills/<name>` so Codex sees it too.
