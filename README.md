# Context.dev CLI

Search the web, read pages, answer questions with sources and monitor changes. Use the same commands from a terminal, a script or a coding agent.

These commands use [v2](https://github.com/context-dot-dev/context-dev-cli/releases). For a local build, run `./scripts/build` and `./context-dev help --all`.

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

## Workflows in v2.1

Pick `map` for URLs, `scrape` for a known page and `crawl` for the content of linked pages. Use `answer` for a cited answer and `brand` for company assets. The default crawl stops at 10 pages. Answers default to fast mode.

```sh
context-dev search "Stripe webhooks" --limit 3 --anonymous --urls | context-dev scrape --stdin --anonymous --jsonl
context-dev map docs.stripe.com --search webhooks --limit 5 --urls
context-dev crawl docs.stripe.com --max-pages 5 --max-credits 5 --dry-run
context-dev answer "How are webhook retries scheduled?" --site docs.stripe.com --agent
context-dev brand stripe.com --select name,logo,colors,fonts --json
```

`--dry-run` validates locally without looking up credentials. Check `estimated_credits`, `within_budget` and `cost_note`. `--max-credits N` rejects estimates above N and costs without a known upper bound, including recurring monitors and page-dependent OCR. This is a local preflight using the published prices. Each command in a pipe has its own budget. Only the command with `--dry-run` runs offline.

### Jobs and account data

```sh
context-dev login --batches read --monitors read
context-dev batches --status running
context-dev batches results "$BATCH_ID" --wait --all --jsonl
context-dev monitors changes --since 24h --agent
context-dev monitors changes "$MONITOR_ID" --follow --jsonl
context-dev webhooks --type monitor --status failed
context-dev login --usage
context-dev logs --errors --follow --jsonl
context-dev logs get "$REQUEST_ID"
```

Adding a grant keeps other requested access on this profile. Use `login --batches write` or `login --monitors write` for changes. Write access includes reads and webhook retries for the same resource. Plain `login` returns to the basic scopes.

```sh
context-dev batches submit urls.txt --dry-run
context-dev monitors create example.com/pricing --every 6h --dry-run
context-dev webhooks retry "$DELIVERY_ID" --dry-run
context-dev feedback "The example uses an old flag" --url https://docs.context.dev/install-cli --dry-run
```

For a reviewed action, remove `--dry-run` and confirm at the prompt. Noninteractive writes require `--yes`. Use one stable `--idempotency-key` per batch submission or webhook retry. A batch with a webhook requires `--secret-output FILE`. Save rotated monitor secrets with `monitors rotate-secret ID -o FILE`. Keep these files outside source control. The CLI refuses to overwrite an existing file.

With an appropriately scoped `CONTEXT_DEV_API_KEY`, run `context-dev browser profiles` and use `context-dev scrape https://example.com --browser-profile "$PROFILE_ID"` for an authorized session. OAuth cannot list or use saved website sessions. No credentials for the target site are accepted. See the [workflow reference](docs/cli-design.md#workflow-reference) for more examples.

## Coding agents

```sh
context-dev setup --client codex,claude-code --dry-run
context-dev setup --client codex,claude-code
context-dev setup skills --client pi
context-dev setup refresh --dry-run
context-dev setup mcp --client cursor
context-dev setup mcp --client codex --anonymous
context-dev init --client gemini --mcp --anonymous
context-dev setup --scope project --client codex
context-dev setup status
context-dev doctor --live
context-dev setup undo --client codex
```

Setup installs the [web skill](skills/context-web/SKILL.md) and, where supported, a short preference for public-web research. Existing web tools stay available. Use `setup defaults --strict --client codex` or `setup defaults --strict --client claude-code` only if you want to disable native search in that client. Claude Code strict mode also blocks its native fetch tool. Verify before opting in. Undo removes managed entries in the selected scope. After upgrading, review `setup refresh --dry-run` and run `setup refresh` to update previously managed instructions and skills. Repeat with `--scope project` inside each opted-in workspace. Restart the client to load the new instructions and local MCP server.

The optional local `mcp` command exposes search, scrape, map, crawl, answer, brand and enrich. Anonymous mode exposes search and scrape. Read `context-dev://guide` for usage and CLI-only workflows. Account data and mutations stay in the CLI.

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

`--agent` returns bounded JSON without prompts. `--json` preserves full output. The envelope contains `version`, `data` and `meta`. Check `meta.partial`, `meta.truncated` (CLI text limit), `meta.extraction_truncated` (the API read only part of the page for JSON extraction) and `meta.next_cursor`. JSONL emits one record per result. For `scrape --stdin`, each line contains the input URL and the individual result envelope or error. Follow mode and `--all` use JSONL with `--agent`. Machine-readable errors include `retryable` and, where available, `next_command` for review. Diagnostics go to stderr. Exit 0 means success (including no matches), 1 runtime failure, 2 bad input, 3 login or permission failure, 4 quota or rate limit, 5 partial output, and 130 interruption.

Use `--params @request.json` for additional fields in a supported request. CLI flags take exclusive ownership of the fields they set. Use `--dry-run` to validate the request locally and check `anonymous_allowed` without loading credentials. Do not pass secrets in command arguments or URLs. Read [the CLI guide](https://docs.context.dev/install-cli) and the [v2 migration notes](docs/cli-design.md).

## Development

Use Go 1.26 or newer. Run `./scripts/build` and `./scripts/test`. Set `CONTEXT_DEV_OAUTH_CLIENT_ID` to the public client ID of a registered PKCE application when testing browser login in a source build. See [release and schema maintenance](docs/maintenance.md).
