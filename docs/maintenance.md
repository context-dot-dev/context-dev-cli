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
node scripts/package.mjs 2.2.0-rc.1 --local
node scripts/smoke-npx.mjs 2.2.0-rc.1
```

To test all six platform packages, supply the public OAuth client ID and omit `--local`. Check the binary and `.gz` digests against `dist/VERSION/release/checksums.txt`. The installers download the `.gz` files, while `context-dev update` and Homebrew use the plain binaries, so releases need both. `scripts/install.test.mjs` runs both installers against a local release. Test actual sign-in, refresh, revocation and [agent routing](agent-routing-evals.md) before promoting a candidate. Never publish local builds.

## Release

### Main pushes

With automatic releases enabled, each successful push to `main` can ship one stable patch. The CLI workflow waits for Linux, macOS and Windows tests. If the tested commit is still the tip, the `cli-tag` job increments the highest stable v2 patch, signs an annotated tag and pushes only that ref. For example, `v2.1.0` becomes `v2.1.1`. Prereleases do not affect the number. An already tagged tip or a superseded push is a no-op.

**Queue a signed CLI release** checks the signed tag against the exact current commit and dispatches [Publish native CLI](https://github.com/context-dot-dev/context-dev-cli/actions/workflows/release.yml) on `main`. The publisher verifies the tag again and builds all six native targets. The GitHub job attests the binaries, installers, formula, checksums and npm tarballs. The npm job uploads the six platform packages in parallel. It downloads all six from the public registry and checks each SHA-512 against the release before publishing the launcher. The launcher passes the same download check before the job succeeds. Stable releases use npm `latest`. Explicit candidate tags use `next`.

The `cli-release` and `npm-production` environments allow the main branch to publish without manual approval. After a release, check a clean `npx -y @context-dot-dev/cli@latest version`, the installers and the native upgrade path.

### Repository setup

1. Restrict the `cli-tag`, `cli-release` and `npm-production` environments to the **main branch**. Keep the OAuth app ID in the repository variable `CONTEXT_DEV_OAUTH_CLIENT_ID`. Use a public PKCE client with a loopback redirect to `http://127.0.0.1/callback` and dynamic ports.
2. Install a private organization-owned release GitHub App **only** on this repository with Contents write. Set the repository variable `CLI_RELEASE_APP_CLIENT_ID` to the app's client ID. Store its private key only in the `cli-tag` environment secret `CLI_RELEASE_APP_PRIVATE_KEY`. The [GitHub App token action](https://github.com/actions/create-github-app-token) requests a short-lived installation token scoped to this repository and revokes it after the job. Keep the normal workflow token read-only here, since its [push events are suppressed](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow).
3. Grant the app permission to create `v2.*` tags **only in this repository**. All applicable rulesets must allow creation. Keep update and deletion rules separate with no app bypass. Preserve the main branch rules, protections for other tag names and the organization policy for other repositories.
4. Configure npm trusted publishing for the launcher and six native packages with this repository, `release.yml` and `npm-production`. The workflow uses OIDC. Keep dist-tag management restricted.
5. Generate a dedicated Ed25519 signing key. Store the private half only in the `cli-tag` environment secret `CLI_RELEASE_KEY`. Do not register this key for SSH access. Enable automatic tagging last by setting the **repository variable** `CLI_RELEASE_SIGNER` to the public key in `ssh-ed25519 BASE64` format without a trailing comment. Machine signatures are verified directly with the pinned public key. The GitHub personal signing-key badge does not cover this independent signer.

To pause automatic tagging, unset `CLI_RELEASE_SIGNER` between releases. Allow outstanding automatic tags to finish verification before rotating the key. Manually signed tags still work when automation is paused. Changing a repository variable does not trigger a new release.

### Recovery

- To resume an interrupted upload, rerun the failed jobs with the original artifacts. The GitHub job verifies SHA-256 digests, resumes missing assets in a draft and publishes only a complete release. npm can list a version before its tarball is available. The job allows up to ten minutes of polling delays for metadata and another ten for downloads. Retrying skips uploads for registered versions and rechecks their downloads. A failed native check leaves the launcher unchanged. If a check times out, verify that npm has finished processing the upload before retrying. A full rerun works only with identical bytes. Investigate any mismatch and use a fresh tag for changed bytes. A retry does not change dist-tags for versions already published.
- If promotion fails, keep the launcher on the last known good version. Restore the previous GitHub latest release and npm dist-tag together. Pin a verified previous version or release a forward fix. Never overwrite an existing tag or reuse a package version. Keep older generated binaries pinned separately for scripts that still depend on v1.

### Push a manual release tag

For a planned minor release, pause automatic tagging before merging, then use a GitHub-verified signing key on the reviewed tip. Set `REVIEWED_COMMIT` to the full approved commit SHA. Test the candidate on `next` before pushing the stable tag. Restore the pinned public key after publishing.

```bash
set -euo pipefail
tag=v2.2.0-rc.1
git fetch origin main
test "$(git rev-parse FETCH_HEAD)" = "$REVIEWED_COMMIT"
git tag -s "$tag" "$REVIEWED_COMMIT" -m "Context.dev CLI $tag"
git verify-tag "$tag"
git push origin "refs/tags/$tag"
```

Wait for the publishing jobs before starting another release. If the dispatch was interrupted, check Actions for an existing run first. For a signed tag still at the tip of main, the recovery command is `gh workflow run release.yml --ref main -f tag="$tag" -f npm=true`. To retry an existing release, rerun its failed jobs.
