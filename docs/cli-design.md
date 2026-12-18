# Migrating to the Context.dev CLI v2

The v2 interface is intentionally small. Each data command has one operation, regardless of the flags selected.

| Task | v2 example | HTTP operation |
|---|---|---|
| Web search | `context-dev search "robotics"` | POST /search |
| News, people, companies and papers | `context-dev search "robotics" --index news` | POST /search |
| Markdown and a screenshot | `context-dev scrape example.com --format markdown,screenshot --json` | POST /web/scrape |
| Resolve a work email | `context-dev enrich jane@example.com` | POST /people/enrich |
| Account usage and history | `context-dev usage` and `context-dev usage history` | GET /org/usage and GET /org/usage/history |

## Upgrade safely

1. Run `which -a context-dev` (Windows: `Get-Command context-dev -All`) and inspect the active version. Keep v1 pinned in scripts that depend on its generated resource commands. There is no automatic rewrite of requests or redirects to unrelated endpoints.
2. Try v2 with `npx -y @context-dot-dev/cli@latest help --all`. Preview parameters using `--dry-run`. Use a current SDK or the API for resources outside the table.
3. Replace `web search` with `search`, `people enrich` with `enrich`, and `web screenshot` with `scrape URL --format screenshot -o FILE`. Replace `--transform` with `--select` for simple fields or pipe `--json` into jq. The CLI does not accept keys on the command line.
4. If a previous build searched a **local** index, review every script before permitting root search to go online. A detected local-search installation must explicitly opt in per request with `--online` or after the audit with `init --migrate`. Keep old local data and secrets separate. Do not forward private queries.
5. Uninstall older builds using their original package manager. The installer refuses to overwrite an unmanaged file. Run `init`, then `doctor` from the same terminal or client that will invoke the tool. Check PATH order and start a new agent session.
6. To roll back, run `setup undo` for any project that opted in, then `uninstall` from the managed executable. Use `--purge` only to also revoke saved sessions. Reinstall your previous pinned version.

## Agent adapters

| Client ID | Skill | Additional preference | Optional local MCP |
|---|---|---|---|
| `claude-code` | Claude skills | CLAUDE.md | Yes |
| `codex` | Agent skills | AGENTS.md | Yes |
| `cursor` | Cursor skills | Project rule | Yes |
| `gemini` | Gemini skills | GEMINI.md | Yes |
| `opencode` | OpenCode skills | Personal or project AGENTS.md | Yes |
| `pi` | Pi skills | Personal or project AGENTS.md | No |
| `copilot`, `windsurf` | Client skills | Skill only | Yes |
| `hermes` | Hermes skills | Project AGENTS.md or existing project .hermes.md / HERMES.md | No |
| `openclaw` | OpenClaw skills | Project AGENTS.md in the agent workspace | No |

For stronger routing with Hermes or OpenClaw, run `context-dev setup --scope project --client hermes` or `context-dev setup --scope project --client openclaw` in the active workspace. Review the diff before sharing it. Clients that read the same AGENTS.md share one block. Uninstalling one preference keeps the block until you undo the last client.

For Gemini CLI, try `context-dev init --client gemini --mcp --anonymous` to connect the local tools for basic web tasks. Approve search and scrape in your client. A shell policy can allow an explicitly supplied URL and block one returned by search. Respect that decision and review the policy before continuing.

Personal setup respects absolute paths in `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, `HERMES_HOME`, `PI_CODING_AGENT_DIR` and `OPENCLAW_HOME`. OpenClaw uses `OPENCLAW_STATE_DIR` ahead of its profile directory. Preview with `--dry-run` in the agent's environment. Project setup writes agent files under the current project.

Client versions vary. A file in place does not prove the agent loaded it. After setup, ask the agent to read a known URL and inspect the tool trace. A direct page read should call `context-dev scrape` once. An offline rewrite should use no web tools. See [routing tests](agent-routing-evals.md).
