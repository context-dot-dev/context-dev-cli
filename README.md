# Context.dev CLI

Search the live web, read a public page or enrich one professional profile. Use the same commands from a terminal, a script or a coding agent.

These commands target v2. See [releases](https://github.com/context-dot-dev/context-dev-cli/releases) for availability. To try a checkout before publication, run `./scripts/build` and `./context-dev help --all`.

## Try it without signing in

```sh
npx -y @context-dot-dev/cli@latest search "Stripe webhook retries" --limit 3
npx -y @context-dot-dev/cli@latest scrape https://docs.stripe.com/webhooks
```

Basic web search (up to ten results without highlights) and basic Markdown or HTML reads work anonymously, subject to rate limits. Use `--anonymous` to make sure a saved account is never charged.

## Install

```sh
npx -y @context-dot-dev/cli@latest init
```

Requires Node.js 20 or newer for the launcher. Review the setup plan, including the agents it detected. The installed native executable works independently of npm. Add `--browser` to include browser sign-in. Restart your agent and ask a normal question about a public page. No shell profile is edited. If needed, add `~/.local/bin` to your PATH.

| Other installation paths | Command |
|---|---|
| macOS or Linux | `curl -fsSL https://www.context.dev/install.sh \| sh` |
| Windows PowerShell | `irm https://www.context.dev/install.ps1 \| iex` |
| Install just the binary | `npx -y @context-dot-dev/cli@latest init --install-only --offline --yes` |
| CI | Pin a [release](https://github.com/context-dot-dev/context-dev-cli/releases), verify its checksum and GitHub artifact attestation, then add the executable to PATH |

## Usage

```sh
context-dev search "Postgres releases" --site postgresql.org --limit 3
context-dev search "semiconductors" --index news --since 7d
context-dev search "inference optimization" --index scholar --sort date_desc
context-dev search "robotics engineers in Montreal" --index people
context-dev search "European biotech startups" --index companies
context-dev scrape example.com
context-dev scrape example.com --format html
context-dev scrape example.com --full-page -o page.png
context-dev scrape example.com --format markdown,images --json
context-dev scrape example.com --schema @fields.json
context-dev enrich jane@example.com
context-dev enrich --name "Jane Doe" --company Example
```

Additional indexes, extraction formats and enrichment require authorization. Use `context-dev login` to approve access in the browser. Use `context-dev login --usage` to include balance and history. The additional `logs:read` permission also covers organization request logs. Tokens are kept in the OS credential store. For CI, set `CONTEXT_DEV_API_KEY` through your secret manager. An explicit `--profile work` takes precedence over the environment key.

```sh
context-dev whoami
context-dev status
context-dev usage
context-dev usage history --since 7d --by endpoint
context-dev logout
```

## Coding agents

```sh
context-dev setup --client codex,claude-code --dry-run
context-dev setup --client codex,claude-code
context-dev setup skills --client pi
context-dev setup mcp --client cursor
context-dev setup mcp --client codex --anonymous
context-dev init --client gemini --mcp --anonymous
context-dev setup --scope project --client codex
context-dev setup status
context-dev doctor --live
context-dev setup undo --client codex
```

Setup installs the [web skill](skills/context-web/SKILL.md) and, where supported, a short preference for public-web research. Existing web tools stay available. Use `setup defaults --strict --client codex` or `setup defaults --strict --client claude-code` only if you want to disable native search in that client. Claude Code strict mode also blocks its native fetch tool. Verify before opting in. Undo removes managed entries in the selected scope. The optional local `mcp` command serves only search, scrape and enrich.

Use `setup mcp --anonymous` to pin a local server to keyless reads, even when your terminal has a key. Use `--profile work` instead to select an existing OAuth profile. Neither option copies credentials into an agent's settings. Review the plan that `setup undo --dry-run` produces before changing a managed registration.

For Gemini CLI, the local MCP option lets the agent read a source it found without passing that URL through a shell. Approve search and scrape in the client when prompted. If the client denies access, stop and review its permissions. Setup never grants tool approval.

## Scripts and agents

```sh
context-dev search "container queries" --agent --limit 3
context-dev search "container queries" --urls
context-dev search "container queries" --jsonl --select title,url
context-dev scrape example.com --agent --max-chars 4000
context-dev schema scrape
context-dev help --all
```

`--agent` returns bounded JSON without prompts. `--json` preserves full output. The envelope contains `version`, `data` and `meta`. Check `meta.partial`, `meta.truncated` (CLI text limit), `meta.extraction_truncated` (the API read only part of the page for JSON extraction) and `meta.next_cursor`. JSONL emits one record per result. Diagnostics go to stderr. Exit 0 means success (including no matches), 1 runtime failure, 2 bad input, 3 login or permission failure, 4 quota or rate limit, 5 partial output, and 130 interruption.

Use `--params @request.json` for additional fields in a supported request. CLI flags take exclusive ownership of the fields they set. Use `--dry-run` to validate the request locally and check `anonymous_allowed` without loading credentials. Do not pass secrets in command arguments or URLs. Read [the CLI guide](https://docs.context.dev/install-cli) and the [v2 migration notes](docs/cli-design.md).

## Development

Use Go 1.26 or newer. Run `./scripts/build` and `./scripts/test`. Set `CONTEXT_DEV_OAUTH_CLIENT_ID` to the public client ID of a registered PKCE application when testing browser login in a source build. See [release and schema maintenance](docs/maintenance.md).
