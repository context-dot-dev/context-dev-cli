# [![Context.dev CLI](docs/assets/context-dev-cli.png)](https://www.context.dev/cli)

<p align="center">
  Search, read, and monitor the web from your terminal or coding agent.
</p>

<p align="center">
  <a href="https://www.npmjs.com/package/@context-dot-dev/cli"><img alt="npm version" src="https://shieldcn.dev/npm/v/@context-dot-dev/cli.svg?size=xs&amp;variant=secondary"></a>
  <a href="https://github.com/context-dot-dev/context-dev-cli/actions/workflows/ci.yml"><img alt="CLI tests" src="https://shieldcn.dev/github/ci/context-dot-dev/context-dev-cli.svg?workflow=ci.yml&amp;branch=main&amp;label=tests&amp;size=xs&amp;variant=secondary"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://shieldcn.dev/github/license/context-dot-dev/context-dev-cli.svg?size=xs&amp;variant=secondary"></a>
</p>

<p align="center">
  <a href="https://link.context.dev/linkedingh"><picture><source media="(max-width: 500px)" srcset="https://shieldcn.dev/badge/Follow_us_on_LinkedIn-0A66C2.svg?size=xs&amp;fontSize=9.25&amp;font=roboto&amp;padX=3&amp;iconSize=9&amp;gap=2&amp;logoColor=fff&amp;logo=ri:FaLinkedin"><img alt="Follow us on LinkedIn" src="https://shieldcn.dev/badge/Follow_us_on_LinkedIn-0A66C2.svg?size=xs&amp;logoColor=fff&amp;logo=ri:FaLinkedin"></picture></a>
  <a href="https://link.context.dev/xgh"><picture><source media="(max-width: 500px)" srcset="https://shieldcn.dev/badge/Follow_us_on_X-000000.svg?size=xs&amp;fontSize=9.25&amp;font=roboto&amp;padX=3&amp;iconSize=9&amp;gap=2&amp;logoColor=fff&amp;logo=x"><img alt="Follow us on X" src="https://shieldcn.dev/badge/Follow_us_on_X-000000.svg?size=xs&amp;logoColor=fff&amp;logo=x"></picture></a>
  <a href="https://link.context.dev/contextgh"><picture><source media="(max-width: 500px)" srcset="https://shieldcn.dev/badge/Visit_Context.dev-2563EB.svg?size=xs&amp;fontSize=9.25&amp;font=roboto&amp;padX=3&amp;iconSize=9&amp;gap=2&amp;logoColor=fff&amp;logo=data:image/svg%2Bxml;base64%2CPHN2ZyB2aWV3Qm94PSIwIDAgNzcyLjMyIDUzMS4yIj48cGF0aCBmaWxsLXJ1bGU9ImV2ZW5vZGQiIGQ9Ik0yODcuNTYsMEg3NDUuMjZBMjcuMDYsMjcuMDYsMCwwLDEsNzcyLjMyLDI3LjA2VjQ4NC43N0EyNy4wNiwyNy4wNiwwLDAsMSw3NDUuMjYsNTExLjgzSDI4NC41MUEyNC4wMSwyNC4wMSwwLDAsMSwyNjAuNSw0ODcuODJWMjcuMDZBMjcuMDYsMjcuMDYsMCwwLDEsMjg3LjU2LDBaTTI2MC41LDM1OC4yOGExNTMuNTUsMTUzLjU1LDAsMSwwLDMwNy4xLDBhMTUzLjU1LDE1My41NSwwLDEsMCwtMzA3LjEsMFoiLz48Y2lyY2xlIGN4PSIxNTMuNTUiIGN5PSIzNzcuNjQiIHI9IjE1My41NSIvPjwvc3ZnPg%3D%3D"><img alt="Visit Context.dev" src="https://shieldcn.dev/badge/Visit_Context.dev-2563EB.svg?size=xs&amp;logoColor=fff&amp;logo=data:image/svg%2Bxml;base64%2CPHN2ZyB2aWV3Qm94PSIwIDAgNzcyLjMyIDUzMS4yIj48cGF0aCBmaWxsLXJ1bGU9ImV2ZW5vZGQiIGQ9Ik0yODcuNTYsMEg3NDUuMjZBMjcuMDYsMjcuMDYsMCwwLDEsNzcyLjMyLDI3LjA2VjQ4NC43N0EyNy4wNiwyNy4wNiwwLDAsMSw3NDUuMjYsNTExLjgzSDI4NC41MUEyNC4wMSwyNC4wMSwwLDAsMSwyNjAuNSw0ODcuODJWMjcuMDZBMjcuMDYsMjcuMDYsMCwwLDEsMjg3LjU2LDBaTTI2MC41LDM1OC4yOGExNTMuNTUsMTUzLjU1LDAsMSwwLDMwNy4xLDBhMTUzLjU1LDE1My41NSwwLDEsMCwtMzA3LjEsMFoiLz48Y2lyY2xlIGN4PSIxNTMuNTUiIGN5PSIzNzcuNjQiIHI9IjE1My41NSIvPjwvc3ZnPg%3D%3D"></picture></a>
</p>

<p align="center">
  <a href="#install">Install</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#coding-agents">Agents</a> ·
  <a href="#scripts-and-output">Scripts</a> ·
  <a href="https://docs.context.dev/install-cli">Docs</a>
</p>

## Install

```sh
npx -y @context-dot-dev/cli@latest init
```

## Quickstart

**No account or API key needed.** Try a search with [Node.js 20+](https://nodejs.org/en/download), or jump to the [native installers](#without-nodejs).

```sh
npx -y @context-dot-dev/cli@latest search "Stripe webhooks" -n 3 --urls --anonymous
```

You'll get up to three URLs, one per line. Let's save Stripe's webhook guide as Markdown.

```sh
npx -y @context-dot-dev/cli@latest scrape docs.stripe.com/webhooks --anonymous -o webhooks.md
```

Open `webhooks.md` in your editor. To read the page in your terminal, leave off `-o webhooks.md`.

`--anonymous` ignores saved credentials, so you won't spend credits. You can search the web (up to 10 results without highlights) and read pages as Markdown or HTML within the [anonymous rate limits](https://docs.context.dev/keyless).

For a mixed request, `context-dev scrape example.com --format markdown,screenshot --anonymous --agent` keeps the Markdown and reports the skipped screenshot in `meta.errors` (exit 5). Use `--allow-partial-formats` with `--json` for the same behavior. Signed-in binary output still needs unbounded JSON or a file.

When `error.api_error_code` is `KEYLESS_LIMIT_REACHED`, search and scrape share the exhausted quota across all interfaces. Stop until 00:00 UTC or sign in. For temporary limits, follow `error.retryable` and `error.retry_after`.

- **npm reports `ENOVERSIONS`?** If your minimum release age excludes every version, keep the npm policy in place. Wait for an eligible release or, if permitted, use a [native installer](#without-nodejs). [Upgrading from v1?](docs/cli-design.md#upgrade-safely) Audit callers first.
- **Private local search warning?** `--anonymous` alone won't unblock search. Add `--online` to the search above to send just that public query to Context.dev. The warning depends on leftover v1 files. [Migration](docs/cli-design.md#upgrade-safely) enables online search for all v2 calls, including scripts.

## Installation details

The CLI runs on macOS, Linux, and Windows (x64 and ARM64). The [install command](#install) requires Node.js 20+. [Upgrading from v1?](docs/cli-design.md#upgrade-safely)

1. **Choose your agents.** Every detected agent starts checked. Use the arrow keys and Space to change the selection.
2. **Review and install.** The `-y` flag approves only the npm download. Press `d` to list every file, then Enter to approve them. Setup can also add the CLI to your `PATH` in your shell profile. Uncheck that row to skip it.
3. **Check your install.** Open a new terminal and run `context-dev version`. You can now use `context-dev` directly without Node.js or npm.

**`init` refuses to replace an unmanaged file?** [Check what owns the file](docs/cli-design.md#upgrade-safely) before retrying. Leave unknown files alone.

With `NO_COLOR`, `TERM=dumb` or a very small terminal, `init` asks the same questions as plain text.

After the download, `init` installs the CLI and agent files locally without using your anonymous quota. The search offered at the end is optional and counts toward it. To test an anonymous search and page read separately, run `context-dev doctor --live`.

Use `init --offline` to skip the search and sign-in offers or `init --browser` to require browser sign-in. If your terminal can't find `context-dev`, [check your PATH](#troubleshooting).

<details>
<summary><strong>Install just the CLI or pin a version for CI</strong></summary>

This example pins v2.1.0. It skips agent setup, sample web requests, and prompts.

```sh
npx -y @context-dot-dev/cli@2.1.0 init --install-only --offline --yes
```

For CI, pin the [release](https://github.com/context-dot-dev/context-dev-cli/releases) you tested and add the install directory to your runner's `PATH`. If you download a binary directly, verify its checksum and GitHub artifact attestation.

</details>

### Without Node.js

**macOS or Linux**

```sh
curl -fsSL https://www.context.dev/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://www.context.dev/install.ps1 | Invoke-Expression
```

Both installers download a compressed binary of about 5 MB, show progress in a terminal and verify the release's SHA-256 checksums before starting setup. You can also inspect the [shell](packaging/install.sh) and [PowerShell](packaging/install.ps1) scripts or [download a binary](https://github.com/context-dot-dev/context-dev-cli/releases/latest).

## Commands

The first three examples work anonymously. For the rest, [sign in](#sign-in-and-check-costs) or add `--dry-run` to preview the request locally.

| Goal | Example |
| --- | --- |
| Find web pages | `context-dev search "Stripe webhooks" --anonymous` |
| Read one page | `context-dev scrape example.com --anonymous` |
| Collect cited passages within a token budget | `context-dev pack "How does Stripe retry webhooks?" --anonymous` |
| List URLs on a site | `context-dev map docs.stripe.com --urls` |
| Read linked pages | `context-dev crawl docs.stripe.com --max-pages 3` |
| Convert a local file to Markdown | `context-dev parse report.pdf` |
| Get an answer with sources | `context-dev answer "When does Stripe retry a webhook?"` |
| Find a logo, colors, and fonts | `context-dev brand stripe.com --json` |
| Find a profile by work email | `context-dev enrich jane@example.com` |

These examples use [v2.1 or later](https://github.com/context-dot-dev/context-dev-cli/releases). Run `context-dev help` for an overview, `context-dev help --all` for the full list, or `context-dev scrape --help` for one command's flags.

### Sign in and check costs

Sign in through your browser, then check which account is active.

```sh
context-dev login
context-dev whoami
```

Your session stays in the operating system's credential store. For CI, supply [an API key](https://www.context.dev/dashboard/api-keys) as `CONTEXT_DEV_API_KEY` through your secret manager. Keep credentials out of commands, URLs, and source control.

**Signed-in requests can spend [credits](https://www.context.dev/pricing).** Try this preview before running a crawl.

```sh
context-dev crawl docs.stripe.com --max-pages 3 --max-credits 3 --dry-run
```

Look for `estimated_credits` (3 here), `within_budget`, and `anonymous_allowed`. The preview runs locally without loading credentials or reserving credits. Remove `--dry-run` to run the crawl.

With `--max-credits`, the CLI stops if the estimate exceeds your limit or has no known upper bound, as with recurring monitors.

### CLI telemetry

Signed-in API requests include the CLI version, OS family, CPU architecture and, when detected, the active coding agent. The CLI checks known environment markers for Codex, Claude Code, Cursor, Gemini CLI, OpenCode, Goose and Cline. It sends only a recognized name. It never scans installed tools or adds environment values, hostnames, file contents or device IDs to telemetry.

The CLI sends these headers with the API request. The `--agent` output flag does not identify an agent. Requests without credentials and live diagnostics include only the client name and version for attribution.

For supported signed-in operations, Context.dev sends this metadata, organization ID, operation name, HTTP status and credit count to PostHog. The event excludes query text, URLs, arguments, API keys and responses. Zero-data-retention requests skip this event.

To omit the CLI identifier, version, platform and agent from API requests, set `CONTEXT_DEV_NO_TELEMETRY=1` or `DO_NOT_TRACK=1`. Normal API processing, billing and request logging still apply.

### Share work across agents

Sign in and give every agent in your organization the same run ID. Use a new ID when the task changes.

```sh
context-dev search "Stripe webhooks" --swarm webhooks-1 --urls
context-dev scrape https://docs.stripe.com/webhooks --swarm webhooks-1 --once --json
```

Search skips results claimed in the last 24 hours, so it can return fewer results. Matching public scrapes reuse the successful page at no extra charge for up to 24 hours, subject to cache freshness. Add `--once` to receive an acknowledgment instead of duplicate content. JSON includes swarm details in `meta.swarm` when available.

### More examples

<details>
<summary><strong>Search news, papers, people, and companies</strong></summary>

The default index is `web`. Use `--site` to search a domain or `--since` to narrow the date range. Pick one example to try.

```sh
context-dev search "webhook retries" --site docs.stripe.com --limit 3 --anonymous
context-dev search "semiconductors" --index news --since 7d
context-dev search "inference optimization" --index scholar --sort date_desc
context-dev search "robotics engineers in Montreal" --index people
context-dev search "European robotics startups" --index companies
```

To look up one person by name and employer, try `context-dev enrich --name "Jane Doe" --company Example`.

</details>

<details>
<summary><strong>Give an agent just the passages it needs</strong></summary>

A long page can fill a context window before the agent reaches the answer. `pack` reads several pages and keeps the passages that match your question, with a link to each source.

```sh
context-dev pack "How does Stripe retry webhooks?" --site docs.stripe.com --anonymous
context-dev pack "retry schedule" --url docs.stripe.com/webhooks --max-tokens 1000 --anonymous
context-dev map docs.stripe.com --search webhooks -n 5 --urls | context-dev pack "retry schedule" --stdin -o context.md
```

Passages are copied word for word and ranked on your machine without a model. With `--url` or `--stdin`, your question is never sent. `--max-tokens` defaults to 4,000 and is an estimate, because models count tokens differently. It covers the Markdown output, so JSON adds some overhead.

Ranking matches words, not meaning. If a passage is missing, use terms from the page or raise `--max-tokens`. For a written answer, use `answer`. When signed in, `pack` costs 1 credit for the search and 1 per page. It reads 3 pages by default and up to 10 with `-n`.

</details>

<details>
<summary><strong>Explore a documentation site or ask a question</strong></summary>

Use `map` to find links, `crawl` to read linked pages, or `answer` to get a summary with sources. These previews work offline.

```sh
context-dev map docs.stripe.com --search webhooks --limit 5 --urls --dry-run
context-dev crawl docs.stripe.com --max-pages 5 --max-depth 1 --dry-run
context-dev answer "When are webhooks retried?" --site docs.stripe.com --dry-run
```

A crawl defaults to 10 pages. Answers default to `--mode fast`. Preview `--mode ultra` to compare the credit estimates.

</details>

<details>
<summary><strong>Convert a local PDF, Office file, or image</strong></summary>

`parse` uploads a file of up to 50 MB and returns Markdown. It reads PDF, Word, Excel, PowerPoint, HTML, CSV, images, and [other formats](https://docs.context.dev/parse/formats).

```sh
context-dev parse report.pdf -o report.md
context-dev parse report.pdf --pages 2-5 --page-numbers
context-dev parse scan.pdf --ocr --pages 1-3 --max-credits 4
```

A file costs 1 credit. `--ocr` reads scanned pages, and `--describe-figures` explains charts in words. Each adds up to 1 credit per page, so set `--pages` to use them with `--max-credits`. For a document at a public URL, use `scrape`.

</details>

<details>
<summary><strong>Click, type, or scroll before reading a page</strong></summary>

Describe each step in plain language. Steps run in order, up to five per page.

```sh
context-dev scrape https://quotes.toscrape.com/search.aspx \
  --action 'Select "Albert Einstein" in the Author dropdown' \
  --action 'Select "success" in the Tag dropdown' \
  --action 'Click the Search button'
```

For exact control, pass a JSON action, such as `--action '{"type":"scroll","amount":"max","maxScrolls":5}'` or `--action '{"type":"waitFor","selector":".quote"}'`. See [browser actions](https://docs.context.dev/scrape/browser-actions) for every type.

Actions add 1 credit per page and need pay as you go or a subscription. If a step fails, the CLI says which one and exits with code 5, and the page isn't billed. `--json` lists every step in `meta.actions`.

</details>

<details>
<summary><strong>Save HTML, take a screenshot, or extract structured data</strong></summary>

```sh
context-dev scrape example.com --format html --anonymous -o page.html
context-dev scrape example.com --full-page -o page.png
context-dev scrape example.com --format markdown,images --json
```

Use a new filename each time. The CLI won't overwrite an existing file.

To extract a specific field, save this JSON Schema as `fields.json`.

```json
{
  "type": "object",
  "properties": {
    "title": { "type": "string", "description": "The main heading on the page" }
  },
  "required": ["title"]
}
```

```sh
context-dev scrape example.com --schema @fields.json --json --dry-run
```

`--schema` tells Context.dev what to extract. `--json` tells the CLI how to print the result.

</details>

<details>
<summary><strong>Run a batch and download the results</strong></summary>

For up to 500 URLs, you can [pipe them into scrape](#scripts-and-output). For a larger job, put up to 100,000 public URLs in `urls.txt`, one per line. Preview the job first.

```sh
context-dev batches submit urls.txt --dry-run
```

To submit it, run `context-dev login --batches write`, remove `--dry-run`, and confirm. Replace `BATCH_ID` below with the ID you get back. If you only need to read existing jobs, use `context-dev login --batches read`.

| Command | What it does |
| --- | --- |
| `context-dev batches --status running` | List jobs in progress. |
| `context-dev batches get BATCH_ID` | Check progress, cost, and failures. |
| `context-dev batches results BATCH_ID --wait --all --jsonl` | Wait for completion and stream every page of results. |
| `context-dev batches cancel BATCH_ID` | Stop remaining work. |
| `context-dev batches delete BATCH_ID` | Permanently remove a finished job and its results. |

To crawl a large site in the background, add `--background` to `crawl`. It accepts up to 100,000 pages, returns a job ID right away, and prints the command that collects the results.

```sh
context-dev crawl docs.stripe.com --background --max-pages 2000 --include /webhooks --dry-run
```

`--include` and `--exclude` take regular expressions. The job reserves credits for `--max-pages` and refunds the pages it doesn't use.

If a download stops, rerun the results command with the same ID. Pass `error.resume_cursor` to `--cursor` when available to resume after the last completed page.

</details>

<details>
<summary><strong>Monitor a page and watch for changes</strong></summary>

Preview a check of Stripe's pricing page every six hours.

```sh
context-dev monitors create stripe.com/pricing --every 6h --dry-run
```

**The first check and recurring checks cost credits.** To start monitoring, run `context-dev login --monitors write`, remove `--dry-run`, and confirm. Use `context-dev login --monitors read` to inspect existing monitors.

| Command | What it does |
| --- | --- |
| `context-dev monitors` | List monitors and their IDs. |
| `context-dev monitors get ID` | Inspect one schedule and baseline. |
| `context-dev monitors changes --since 24h` | See what changed across your monitors. |
| `context-dev monitors changes ID --follow --jsonl` | Watch one monitor until you press Ctrl+C. |
| `context-dev monitors change CHANGE_ID` | Read one change in detail. |
| `context-dev monitors runs [ID] [RUN_ID]` | List checks or inspect a specific run. |
| `context-dev monitors run ID` | Start an extra check. |
| `context-dev monitors update ID --status paused` | Pause checks. Use `active` to resume. |
| `context-dev monitors limits` | Check account limits. |
| `context-dev monitors usage --since 7d` | Review credits spent on checks. |
| `context-dev monitors rotate-secret ID -o FILE` | Replace the webhook secret and save it privately. |
| `context-dev monitors delete ID` | Permanently delete the monitor and its history. |

Replace IDs with the ones returned by the CLI. Brackets mark optional arguments. For other targets, see `context-dev monitors create --help` for `sitemap`, `search`, and `extract`.

</details>

<details>
<summary><strong>Inspect webhook deliveries and retry a failure</strong></summary>

Run `context-dev login --monitors read` to inspect monitor deliveries. Replace `DELIVERY_ID` with an ID from the first command.

```sh
context-dev webhooks --type monitor --status failed
context-dev webhooks get DELIVERY_ID
context-dev webhooks attempts DELIVERY_ID
context-dev webhooks retry DELIVERY_ID --dry-run
```

For batches, use `context-dev login --batches read` and `--type batch`. Retrying requires write access and can repeat actions at the receiving service. Give each batch submission or webhook retry a unique `--idempotency-key` and reuse it if you repeat that same request.

For a batch with a webhook, pass `--secret-output FILE` to save the signing secret. Keep secret files out of source control. See the [workflow guide](https://docs.context.dev/cli-workflows) for more examples.

</details>

<details>
<summary><strong>Manage accounts, check usage, and debug requests</strong></summary>

For balance, history, and logs, sign in with `context-dev login --usage`. This grants `logs:read`, which includes organization request logs.

| Command | What it does |
| --- | --- |
| `context-dev status` | Show the version, sign-in, usage, and agent setup. |
| `context-dev login --profile work` | Save a separate login. Add `--profile work` to use it. |
| `context-dev login --no-open` | Print the sign-in link so you can open it yourself on the same machine. |
| `context-dev usage` | Check your plan and remaining credits. |
| `context-dev usage history --since 7d --by endpoint` | Break down the past week by endpoint. |
| `context-dev logs --errors --since 1h` | Find failed requests. Add `--follow --jsonl` to keep watching. |
| `context-dev logs get REQUEST_ID` | Inspect a request by its UUID. |
| `context-dev feedback "Missing heading" --url https://example.com --dry-run` | Preview a report about a URL or use `--request-id` for a request. |
| `context-dev logout` | Revoke the saved login. Use `--all` for every profile. |

Adding a permission keeps other grants on the profile. Plain `context-dev login` resets it to basic access. Write access includes reads and webhook retries for that resource.

An explicit `--profile` takes precedence over `CONTEXT_DEV_API_KEY`, which takes precedence over the default login. Logging out leaves the environment variable in place.

**Saved website sessions** are separate from CLI logins. With an authorized API key, run `context-dev browser profiles` to find a session ID, then `context-dev scrape https://example.com --browser-profile PROFILE_ID` for a site you're allowed to access. This requires a single HTTPS URL.

</details>

## Coding agents

Run `context-dev instructions` for the offline agent guide bundled with your installed version.

If you picked an agent during installation, you're ready to start a new session. To connect an agent later, preview the changes, then apply them.

```sh
context-dev setup --client codex --dry-run
context-dev setup --client codex
context-dev setup status
```

Setup installs the [web research skill](skills/context-web/SKILL.md) and, where supported, adds a preference for Context.dev. Built-in tools stay available. Restart your agent and try this prompt.

> Read https://docs.stripe.com/webhooks and summarize the retry policy. Link to the section you used.

Look for `scrape` in the tool trace. You control tool approvals in your client.

<details>
<summary><strong>Supported clients, local MCP, and setup options</strong></summary>

Choose from `agy` (Antigravity CLI, personal skill only), `claude-code`, `cline`, `codex`, `copilot`, `cursor`, `gemini`, `goose`, `hermes`, `openclaw`, `opencode`, `pi`, and `windsurf`. Separate multiple clients with commas, as in `--client codex,claude-code`. See [client support](docs/cli-design.md#agent-adapters) for the files each client uses.

| Command | What it does |
| --- | --- |
| `context-dev setup skills --client pi` | Install only the web research skill. |
| `context-dev setup build --client pi` | Install only the app integration skill. Add `--scope project` to share it with your team. |
| `context-dev setup defaults --client codex` | Prefer Context.dev for public research. |
| `context-dev setup --scope project --client codex` | Configure the current project. Review the diff before committing. |
| `context-dev setup mcp --client cursor --anonymous` | Register a local MCP server for anonymous search and scrape. |
| `context-dev setup refresh --dry-run` | Preview updates to managed skills and instructions. |
| `context-dev setup undo --client codex --dry-run` | Preview removal of this client's managed setup. |

Remove `--dry-run` to apply a preview. To refresh or undo project settings, add `--scope project` and run the command in that project.

Only use `--strict` if you want to disable native search in Codex or Claude Code. In Claude Code it also disables native fetch. Strict mode checks anonymous search and page reads before changing native tools. Preview with `context-dev setup defaults --client codex --strict --dry-run`.

**Model Context Protocol (MCP)** lets your agent call the tools directly. To install the CLI and register anonymous search and scrape for Gemini CLI in one step, run the following command.

```sh
npx -y @context-dot-dev/cli@latest init --client gemini --mcp --anonymous
```

The local server runs as `context-dev mcp` over standard input and output. Without `--anonymous`, it also offers `map`, `crawl`, `answer`, `brand`, and `enrich`. Use `--profile work` to select an existing login without copying credentials into agent settings. See `context-dev://guide` in your client. Account data and changes stay in the CLI.

</details>

### Add Context.dev to your app

Install the [app integration skill](skills/context-build/SKILL.md), then save an API key from your app's folder.

```sh
context-dev setup build
context-dev env
```

Start a new agent session and describe the feature you want.

> Add an endpoint that takes a URL and returns the page as Markdown using Context.dev.

The skill has your agent pick the right SDK and endpoint, keep the key on the server, handle errors, and check the result with a real request.

`context-dev env` asks for a key from your [dashboard](https://www.context.dev/dashboard/api-keys) without showing it, checks it, and saves it as `CONTEXT_DEV_API_KEY` in `.env`. It refuses files that Git tracks and adds the file to `.gitignore` if needed. Use `--file .env.local` for another file, `--stdin` in scripts, or `--overwrite` to replace a key. If your shell already has `CONTEXT_DEV_API_KEY`, `env` saves that one.

## Scripts and output

Pipe search results into `scrape` to read several pages without copying URLs by hand.

```sh
context-dev search "Stripe webhooks" -n 3 --urls --anonymous |
  context-dev scrape --stdin --anonymous --jsonl -o pages.jsonl
```

Each line of `pages.jsonl` contains the input URL and its result or error. Commands in a pipeline have separate budgets. Adding `--dry-run` to just the second command still runs the search.

| Option | What it does |
| --- | --- |
| `--urls` | Print one URL per line from `search` or `map`. |
| `-o FILE`, `--output FILE` | Save output to a new file. |
| `--json` | Get a single object with `version`, `data`, and `meta`. |
| `--jsonl` | Stream one JSON record per line. |
| `--select title,url` | Keep just the fields you need. |
| `--agent` | Get JSON without prompts, limited to 12,000 text characters per record by default. |
| `--no-input` | Disable prompts without changing the output format. |
| `--max-chars 4000` | Limit text to 4,000 characters per record. |
| `--params @request.json` | Supply additional API fields on supported commands. Omit fields already set by flags. |

<details>
<summary><strong>Example output, schemas, and exit codes</strong></summary>

```sh
context-dev search "Stripe webhook retries" --site docs.stripe.com --limit 2 \
  --anonymous --jsonl --select title,url
```

Example output (results can change).

```jsonl
{"title":"Receive Stripe events in your webhook endpoint","url":"https://docs.stripe.com/webhooks"}
{"title":"Manage event destinations","url":"https://docs.stripe.com/workbench/event-destinations"}
```

Use `context-dev schema` to discover commands and flags or `context-dev schema batches submit` to inspect one API request. Actions such as submitting jobs, changing monitors, retrying webhooks, and sending feedback prompt for confirmation. Use `--yes` in scripts only after reviewing the action.

For JSON responses, check `meta.partial`, `meta.truncated` (CLI text limit), and `meta.extraction_truncated` (partial page used for extraction). Where supported, pass `meta.next_cursor` to `--cursor`. With `--follow` or `--all`, `--agent` returns JSON Lines.

Diagnostics go to standard error. For machine-readable errors, check `error.retryable` and review `error.next_command` if present.

| Exit code | Meaning |
| --- | --- |
| `0` | Success, including no matches |
| `1` | Runtime error |
| `2` | Invalid command, flag, or input |
| `3` | Sign-in or permission required |
| `4` | Rate limit, credit limit, or budget reached |
| `5` | Partial results. Check the returned data before retrying. |
| `130` | Interrupted |

</details>

## Troubleshooting

- **Command not found?** Open a new terminal first. Interactive setup can add the CLI to `PATH` for Zsh, Bash and Fish. It leaves symlinked and read-only profiles alone. To do it yourself on macOS or Linux, add `export PATH="$HOME/.local/bin:$PATH"` to your shell profile. On Windows, add `%USERPROFILE%\.local\bin` to your user PATH. Reopen your terminal and run `context-dev doctor`.
- **Rate limit during a live check or an older install?** Run `context-dev doctor` to check the local installation. Wait for the retry interval before running `context-dev doctor --live` again.
- **Agent can't see the CLI?** Run `context-dev setup status` in the same environment and restart the client.
- **Request timed out?** Check [service status](https://status.context.dev). A signed-in request may have used credits. Check `context-dev usage` or `context-dev logs` before retrying.
- **Coming from v1?** Read the [migration guide](docs/cli-design.md#upgrade-safely) before upgrading. If you used local search, review your scripts before allowing online queries with `init --migrate`.

<details>
<summary><strong>Shell completion, updates, and uninstall</strong></summary>

Choose your shell to see how to enable tab completion.

| Shell | Instructions |
| --- | --- |
| Bash | `context-dev completion bash --help` |
| Zsh | `context-dev completion zsh --help` |
| Fish | `context-dev completion fish --help` |
| PowerShell | `context-dev completion powershell --help` |

- Run `context-dev update --check` to check for a release and `context-dev update` to install it. Afterward, review `context-dev setup refresh --dry-run` before running `context-dev setup refresh`.
- Undo project settings from each project with `context-dev setup undo --scope project`. Then run `context-dev uninstall` to remove the managed binary, personal integrations and any `PATH` line that setup added. If your shell profile was linked, edited or made read-only since setup, uninstall leaves it alone and tells you which lines to remove. Saved logins remain unless you add `--purge`.
- If you installed through another package manager, use it to update or uninstall.

### Update notifications

When running in an interactive terminal, the CLI checks GitHub Releases at most once per day and prints an update recommendation to stderr only when a newer stable release is available. For a managed native install, it asks to update now; Enter accepts and `n` declines. It never checks for JSON, JSONL, agent, piped, or CI output, and it does not affect command output or exit status. Set `CONTEXT_DEV_NO_UPDATE_NOTIFIER=1` to opt out. On Windows where terminal ownership cannot be safely established, it prints a passive `context-dev update` hint instead of reading input. Run `context-dev update` to check the latest release and update a managed native install; package-managed installs should use their original package manager.

</details>

## Contributing

Found a bug or have an idea? [Open an issue](https://github.com/context-dot-dev/context-dev-cli/issues) with your OS, `context-dev version`, and a small example. Remove secrets and private URLs. Please report vulnerabilities privately using the [security policy](SECURITY.md).

Pull requests are welcome, including fixes to these examples. To build and test from a clone, use Go 1.26+.

```sh
./scripts/build
./context-dev help --all
./scripts/test
```

See [maintenance notes](docs/maintenance.md) for packaging and release tests. Testing browser sign-in from source requires `CONTEXT_DEV_OAUTH_CLIENT_ID` set to the public client ID of a registered PKCE app.

## License

The Context.dev CLI is open source under the [MIT License](LICENSE).
