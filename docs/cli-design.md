# Migrating to the Context.dev CLI v2

Choose a command by the work you want to do. The CLI uses unified API operations for search, scrape and brand lookups.

| Task | v2 example | HTTP operation |
|---|---|---|
| Web search | `context-dev search "robotics"` | POST /search |
| News, people, companies and papers | `context-dev search "robotics" --index news` | POST /search |
| Markdown and a screenshot | `context-dev scrape example.com --format markdown,screenshot --json` | POST /web/scrape |
| Resolve a work email | `context-dev enrich jane@example.com` | POST /people/enrich |
| Account usage and history | `context-dev usage` and `context-dev usage history` | GET /org/usage and GET /org/usage/history |

## Workflow reference

Run `context-dev instructions` to read the bundled Markdown agent guide offline. It needs no credentials and skips update checks. With `--agent`, `--json` or `--jsonl` it returns one JSON object with `version: 1` and an `instructions` string.

These commands join the v2.0 commands in v2.1. Run `context-dev help --all` for the complete inventory, `context-dev COMMAND --help` for flags or `context-dev schema COMMAND [ACTION]` for the bundled API contract. For commands that take different numbers of IDs, the schema lists the variants.

| Goal | Command after `context-dev` |
|---|---|
| Discover links | `map DOMAIN [--search TEXT] [--urls]` |
| Read linked pages | `crawl URL [--max-pages 10] [--max-depth N]` |
| Crawl a large site | `crawl URL --background --max-pages 2000 [--include REGEX]`, then `batches results ID --wait --all --jsonl` |
| Use a page before reading it | `scrape URL --action "Click Load more" [--action JSON]` |
| Convert a local file | `parse FILE [--pages 2-5] [--ocr]`, `parse - --type pdf` |
| Fit cited passages in a token budget | `pack QUESTION [--site DOMAIN] [--max-tokens 4000]`, `pack QUESTION --url URL`, `pack QUESTION --stdin` |
| Ask a question | `answer QUESTION [--mode fast\|ultra] [--site DOMAIN] [--template @example.json]` |
| Retrieve logos, colors and fonts | `brand VALUE --by domain\|name\|email\|ticker\|url\|transaction` |
| Submit URLs or a complete job | `batches submit FILE`, `batches submit -`, `batches submit --params @job.json` |
| Manage jobs | `batches`, `batches get ID`, `batches results ID --wait --all --jsonl`, `batches cancel ID`, `batches delete ID` |
| Schedule checks | `monitors create TARGET --type page\|sitemap\|search\|extract --every 6h` |
| Manage checks | `monitors`, `monitors get ID`, `monitors update ID --status paused`, `monitors run ID`, `monitors delete ID` |
| Inspect runs | `monitors runs [ID] [RUN_ID]`, `monitors limits`, `monitors usage --since 7d` |
| Watch for changes | `monitors changes [ID] [--follow]`, `monitors change CHANGE_ID` |
| Inspect requests | `logs --errors --since 1h`, `logs get REQUEST_ID` |
| Diagnose delivery | `webhooks --type batch\|monitor`, `webhooks get ID`, `webhooks attempts ID` |
| Repair delivery | `webhooks retry ID`, `monitors rotate-secret ID -o FILE` |
| Reuse a website session | `browser profiles`, `scrape URL --browser-profile ID` |
| Send an issue | `feedback NOTE --request-id UUID` or `feedback NOTE --url URL` |

Use `--dry-run` to preview an action before confirming it. Use `--yes` only for an action you have approved. `webhooks retry --force` can repeat an already successful delivery. Monitor creation starts a baseline and schedules recurring charges. Use `--instructions` for semantic page changes and extract targets.

### Streams and recovery

- Pipe up to 500 public URLs, one per line, into `scrape --stdin`. It checks all inputs and the combined credit estimate first. Output defaults to JSONL. Each line identifies the URL, a result envelope or an error. A late interruption keeps completed records. Inspect partial results before resuming.
- `pack` keeps the pages it could read and lists the others in `meta.errors` with exit code 5. It stops starting new reads after an access, quota or credit error. Ctrl+C also keeps the finished pages and exits with code 130. A code line or table row that exceeds the budget is left out instead of cut. `meta.truncated` means matching passages were left out to stay within `--max-tokens`. `meta.unused_sources` lists pages that were read but had no passage worth including.
- `batches submit` accepts up to 100,000 URLs. `batches results ID --wait` polls until the job finishes or `--timeout` elapses. Resume with the same ID. `--all` iterates pages and stops on a missing or repeated cursor. If the download stops between pages, inspect `error.resume_cursor` and `error.next_command`. The cursor resumes after the last fully written page. A write failure in the middle of a page can leave duplicate rows when you resume. Page errors, failed jobs and cancelled jobs can return useful partial data with exit code 5.
- `logs --follow` and `monitors changes --follow` show one recent page by default and check for new records every ten seconds. Specify `--since` to page through a historical window first. The overlap is one minute. For a durable history, query the API with a saved time range and deduplicate by ID.
- Use `logs get REQUEST_ID --include-body` only when authorized to read retained inputs and responses. They can contain sensitive data even after common credentials have been redacted. Log bodies are hidden by default.
- A CLI profile selects a Context.dev OAuth login. A browser profile identifies a saved login on an external site. Only use an authorized API key for the latter. Reuse is limited to an explicit HTTPS URL. Creation and password entry are unavailable.

## Upgrade safely

1. **Before uninstalling, renaming files, changing `PATH` or making v2 the default**, audit every caller for local or private queries. Point any script that still needs v1 to a separate, verified v1 binary by absolute path. In v2, `search` sends queries to Context.dev. The warning depends on leftover v1 files and may never appear.
2. Find installs with `which -a context-dev` or, on Windows, `Get-Command context-dev -All`. Check the active version. Try v2 in isolation with `npx @context-dot-dev/cli@latest help --all` or run a [verified v2 binary](../README.md#without-nodejs) by path with `help --all`. Preview requests with `--dry-run`. Use a current SDK or the API for resources outside the command list.
3. Update scripts manually. Replace `web search` with `search`, `people enrich` with `enrich`, and `web screenshot` with `scrape URL --format screenshot -o FILE`. Replace `--transform` with `--select` for simple fields or pipe `--json` into jq. The CLI does not accept keys on the command line.
4. If a file conflicts, check who owns it at `~/.local/bin/context-dev` (`context-dev.exe` on Windows). `--migrate` can replace a recognized v1 link but cannot overwrite unmanaged files. Back up a conflicting standalone Context.dev CLI by renaming it, or remove a conflicting package with its original package manager. Leave unknown files alone.
5. For a [clean install](../README.md#install), omit `--migrate`. For one public query, use `search QUERY --online`. To migrate, preview the install without changing agent settings.

   ```sh
   npx @context-dot-dev/cli@latest init --install-only --migrate --dry-run
   ```

   Without npm, replace `npx @context-dot-dev/cli@latest` with the verified v2 binary’s path. Downloaded [installers](../README.md#without-nodejs) supply `init`, so pass only `--install-only --migrate --dry-run` to `sh install.sh` or `./install.ps1`.

   Review the plan. Remove `--dry-run` and confirm only if you want online search for **all v2 calls, including scripts**. Consent persists after uninstall.

6. Check `PATH` order and run `context-dev doctor` from the terminal or client that will invoke the CLI. After `--install-only`, agent setup is optional. If you run `context-dev setup`, start a new agent session.
7. To roll back, run `setup undo --scope project` in each opted-in project, then `uninstall` from the managed v2 binary. Add `--purge` only to revoke saved sessions. Rename the standalone backup to its original path or reinstall your pinned v1 release.

## Add Context.dev to an app

`setup build` installs the `context-build` skill in the same folders as the web skill. It adds no rules or MCP servers. `setup refresh`, `setup status` and `setup undo` cover both skills.

`env` writes `CONTEXT_DEV_API_KEY` to an environment file. It takes the key from `--stdin`, then the shell, then a hidden prompt, and never prints it. A browser login cannot be exported as a key.

- The key is checked with one free usage request. A rejected key is never saved. If the check cannot finish, `env` saves the key and says so.
- A file that Git tracks is refused. An unignored file is added to the closest `.gitignore` before the key is written. If another rule still exposes it, nothing is saved.
- The rest of the file and its line endings stay the same. On macOS and Linux a file that holds a key becomes readable only by you, even if the key was already there.
- An existing key is kept unless you pass `--overwrite`, so agents can use `env --dry-run --json` to check for a key without reading the file.

Only `parse` uploads a local file, and only the one named on the command line. It is not available over MCP.

## Agent adapters

| Client ID | Skill | Additional preference | Optional local MCP |
|---|---|---|---|
| `agy` | Antigravity CLI (user only) | Skill only | No |
| `claude-code` | Claude skills | CLAUDE.md | Yes |
| `cline` | Cline skills | Personal rule or project AGENTS.md | Yes |
| `codex` | Agent skills | AGENTS.md | Yes |
| `cursor` | Cursor skills | Project rule | Yes |
| `gemini` | Gemini skills | GEMINI.md | Yes |
| `goose` | Agent skills | Personal .goosehints or project AGENTS.md | No |
| `opencode` | OpenCode skills | Personal or project AGENTS.md | Yes |
| `pi` | Pi skills | Personal or project AGENTS.md | No |
| `copilot`, `windsurf` | Client skills | Skill only | Yes |
| `hermes` | Hermes skills | Project AGENTS.md or existing project .hermes.md / HERMES.md | No |
| `openclaw` | OpenClaw skills | Project AGENTS.md in the agent workspace | No |

For stronger routing with Hermes or OpenClaw, run `context-dev setup --scope project --client hermes` or `context-dev setup --scope project --client openclaw` in the active workspace. Review the diff before sharing it. Clients that read the same AGENTS.md share one block. Codex and Goose also share one skill file. Undoing one client keeps shared files until you undo the last client that uses them.

Setup detects Goose by its config folder, not its command, because a database migration tool is also named `goose`. If Goose is installed but not configured yet, pass `--client goose`. One Cline setup covers its CLI and editor extensions.

Antigravity CLI supports personal setup only. Run `context-dev setup --client agy` to install a standalone copy at `~/.gemini/config/skills/context-web/SKILL.md`, independent of `GEMINI_CLI_HOME`. If a manual copy blocks setup, move `SKILL.md` to a backup location outside the skill directory and retry. Setup refuses symlinked directories because Antigravity can list a linked skill but fail to read it.

For Gemini CLI, try `context-dev init --client gemini --mcp --anonymous` to connect the local tools for basic web tasks. Approve search and scrape in your client. A shell policy can allow an explicitly supplied URL and block one returned by search. Respect that decision and review the policy before continuing.

Personal setup respects absolute paths in `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, `HERMES_HOME`, `PI_CODING_AGENT_DIR`, `GOOSE_PATH_ROOT`, `CLINE_DIR`, `CLINE_DATA_DIR` and `OPENCLAW_HOME`. OpenClaw uses `OPENCLAW_STATE_DIR` ahead of its profile directory. Preview with `--dry-run` in the agent's environment. Project setup writes agent files under the current project.

Client versions vary. A file in place does not prove the agent loaded it. After setup, ask the agent to read a known URL and inspect the tool trace. A direct page read should call `context-dev scrape` once. An offline rewrite should use no web tools. See [routing tests](agent-routing-evals.md).
