# Maintaining the CLI

## Bring in a new API parameter

The public OpenAPI document supplies validation and schema discovery. The handwritten code owns the commands, allowed destinations, defaults, output, credentials, setup and release workflow. Keep the CLI outside any SDK generator's source and release targets.

1. After the public spec is available, run `./scripts/update-contract` from a clone with the canonical origin. It uses Go, Node.js, Git and an authenticated GitHub CLI. It fetches main, works in a separate checkout, tests the updated projection and opens a PR changing only `internal/cli/contract.json`. An identical contract is a no-op. If a PR for that contract is open, the script returns its URL.
2. To preview a server branch locally, run `node scripts/sync-openapi.mjs /path/to/public-openapi.json`. Without a path this reads the [public contract](https://docs.context.dev/openapi.json). The manual **Review public OpenAPI changes** workflow also produces a patch without repository write access.
3. Inspect the contract diff, including enums, required fields, nullability and response wrappers. Use `--params @file.json` for additional body fields and scalar usage query parameters once the updated contract ships. A local preview includes `anonymous_allowed`. Keep new paid options out of the anonymous allowlist. The client validates the combined request before dispatch. Unknown keys and duplicate flag fields must fail locally when the contract forbids them.
4. For a common option, add a named flag and example in the corresponding command file, review access in `permissions.go`, anonymous eligibility in `request.go`, and prices in `budget.go`, and add a dry-run and wire test. Give complex query parameters a dedicated encoder and tests before exposing them. New response shapes require a rendering test. Adding an endpoint requires an explicit method and path in `internal/cli/routes.json`. Both the projector and the Go binary read this file. The generated document never controls where credentials are sent. Add a route test to `TestWorkflowRoutes`, check its permission and cost, and protect every action with confirmation. Review newly priced fields before accepting a contract sync.
5. Run `./scripts/test`, `node --test scripts/*.test.mjs` and test the examples. The contract test compiles two copies of the CLI and verifies new JSON and query fields, unchanged help, validation errors and rejection of unrelated endpoints. A breaking contract change should be reviewed manually even if unit tests pass. Revisit the agent skill and docs whenever behavior changes.

## Rehearse an install

Use an unused version in a clean checkout. This local smoke test needs no public OAuth ID. It serves the tarballs on loopback and runs npx with a disposable cache and home directory. It does not publish anything.

```sh
node scripts/package.mjs 2.1.0-rc.1 --local
node scripts/smoke-npx.mjs 2.1.0-rc.1
```

To test all six platform packages, supply the public OAuth client ID and omit `--local`. Check the binary digests against `dist/VERSION/release/checksums.txt`. Test actual sign-in, refresh, revocation and [agent routing](agent-routing-evals.md) before promoting a candidate. Never publish local builds.

## Release

- Configure an approved public PKCE client for the native app, with a loopback redirect of `http://127.0.0.1/callback` and dynamic ports. Set the public ID in the repository variable `CONTEXT_DEV_OAUTH_CLIENT_ID`. Never provide a client secret. Protect the `cli-release` and `npm-production` environments and require review.
- After CI passes, push one new signed, annotated tag on the reviewed tip of `main`. **Queue a signed CLI release** checks the name, signature and commit and dispatches **Publish native CLI** on `main` with npm enabled. Ordinary branch pushes only run CI. Push tags individually with your authenticated Git client. A tag created by a workflow using its own `GITHUB_TOKEN` does [not trigger another push workflow](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow).
- Check the commit in [Actions](https://github.com/context-dot-dev/context-dev-cli/actions/workflows/release.yml). Approve `cli-release` after the build passes. Verify the release artifacts and attestations, then approve `npm-production`. Tags like `v2.0.1-rc.1` publish a GitHub prerelease and npm `next`. Tags like `v2.0.1` publish the stable GitHub release and npm `latest`. The release job verifies the tag again and rejects a different main commit.
- For first-time npm setup, use the attested candidate tarballs, verify scope ownership and publish the six platform packages before the launcher using `--access public --tag next`. Configure npm trusted publishing for all seven packages using this repository, `release.yml` and `npm-production`. Allow direct publishing and keep dist-tag management restricted. The tag workflow enables the npm input automatically. No long-lived npm token is required by the workflow.
- Verify `npx -y @context-dot-dev/cli@next version` and test fresh installations. For a stable release repeat with a new tag without the RC suffix. Verify `latest`, the GitHub release, installer links, checksums and agent routing before directing users to them. Only then update the Homebrew tap using the emitted `context-dev.rb`.
- For brand-new npm packages, check both `next` and `latest` after the registry finishes processing. During the initial bootstrap, npm set both tags to the first candidate even with `--tag next`. Wait for the verified stable release before promoting installation links.
- To resume an interrupted upload, rerun the failed jobs with the original artifacts. The GitHub job verifies SHA-256 digests, resumes missing assets in a draft and publishes only a complete release. The npm job compares SHA-512 integrity for published versions. It allows ten minutes of polling delays per upload and waits for every native package before publishing the launcher. If it times out, verify that npm has finished processing the upload before retrying. A full rerun works only with identical bytes. Investigate any mismatch and use a fresh tag for changed bytes. A retry does not change dist-tags for versions already published.
- If promotion fails, keep the launcher on the last known good version. Restore the previous GitHub latest release and npm dist-tag together. Pin a verified previous version or release a forward fix. Never overwrite an existing tag or reuse a package version. Keep older generated binaries pinned separately for scripts that still depend on v1.

### Push a release tag

Set `REVIEWED_COMMIT` to the full approved commit SHA, choose a new version, and use the configured signing key. Run this first for the candidate and then for stable after testing the candidate.

```bash
set -euo pipefail
tag=v2.0.1-rc.1
git fetch origin main
test "$(git rev-parse FETCH_HEAD)" = "$REVIEWED_COMMIT"
git tag -s "$tag" "$REVIEWED_COMMIT" -m "Context.dev CLI $tag"
git verify-tag "$tag"
git push origin "refs/tags/$tag"
```

Wait for the two approvals before starting the next release. If the dispatch was interrupted, check Actions for an existing run first. For a signed tag still at the tip of main, the recovery command is `gh workflow run release.yml --ref main -f tag="$tag" -f npm=true`. To retry an existing release, rerun its failed jobs.
