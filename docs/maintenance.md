# Maintaining the CLI

## Bring in a new API parameter

The public OpenAPI document supplies validation and schema discovery. The handwritten code owns the commands, allowed destinations, defaults, output, credentials, setup and release workflow. Keep the CLI outside any SDK generator's source and release targets.

1. After the public spec is available, run `./scripts/update-contract` from a clone with the canonical origin. It uses Go, Node.js, Git and an authenticated GitHub CLI. It fetches main, works in a separate checkout, tests the updated projection and opens a PR changing only `internal/cli/contract.json`. An identical contract is a no-op. If a PR for that contract is open, the script returns its URL.
2. To preview a server branch locally, run `node scripts/sync-openapi.mjs /path/to/public-openapi.json`. Without a path this reads the [public contract](https://docs.context.dev/openapi.json). The manual **Review public OpenAPI changes** workflow also produces a patch without repository write access.
3. Inspect the contract diff, including enums, required fields, nullability and response wrappers. Use `--params @file.json` for additional body fields and scalar usage query parameters once the updated contract ships. A local preview includes `anonymous_allowed`. Keep new paid options out of the anonymous allowlist. The client validates the combined request before dispatch. Unknown keys and duplicate flag fields must fail locally when the contract forbids them.
4. For a common option, add a named flag and example in `internal/cli/data.go`, review free versus authenticated behavior in `request.go`, and add a dry-run and wire test. Give complex query parameters a dedicated encoder and tests before exposing them. New response shapes require a rendering test. Adding an endpoint requires a deliberate change to the allowlist and tests.
5. Run `./scripts/test`, `node --test scripts/*.test.mjs` and test the examples. The contract test compiles two copies of the CLI and verifies new JSON and query fields, unchanged help, validation errors and rejection of unrelated endpoints. A breaking contract change should be reviewed manually even if unit tests pass. Revisit the agent skill and docs whenever behavior changes.

## Rehearse an install

Use an unused version in a clean checkout. This local smoke test needs no public OAuth ID. It serves the tarballs on loopback and runs npx with a disposable cache and home directory. It does not publish anything.

```sh
node scripts/package.mjs 2.0.0-rc.1 --local
node scripts/smoke-npx.mjs 2.0.0-rc.1
```

To test all six platform packages, supply the public OAuth client ID and omit `--local`. Check the binary digests against `dist/VERSION/release/checksums.txt`. Test actual sign-in, refresh, revocation and [agent routing](agent-routing-evals.md) before promoting a candidate. Never publish local builds.

## Release

- Configure an approved public PKCE client for the native app, with a loopback redirect of `http://127.0.0.1/callback` and dynamic ports. Set the public ID in the repository variable `CONTEXT_DEV_OAUTH_CLIENT_ID`. Never provide a client secret. Protect the `cli-release` and `npm-production` environments and require review.
- Create a signed `v2.x.y-rc.N` tag on the exact reviewed main commit. Run **Publish native CLI** on main with the existing tag. The job checks the commit at build and release time, builds the platform tarballs and launcher together, attests the artifacts, and publishes a prerelease. Only stable tags may become the latest release.
- For first-time npm setup, use the attested candidate tarballs, verify scope ownership and publish the six platform packages before the launcher using `--access public --tag next`. Configure npm trusted publishing for all seven packages using this repository, `release.yml` and `npm-production`. Allow direct publishing and keep dist-tag management restricted. Subsequent runs can enable the npm input. No long-lived npm token is required by the workflow.
- Verify `npx -y @context-dot-dev/cli@next version` and test fresh installations. For a stable release repeat with a new tag without the RC suffix. Verify `latest`, the GitHub release, installer links, checksums and agent routing before directing users to them. Only then update the Homebrew tap using the emitted `context-dev.rb`.
- For brand-new npm packages, check both `next` and `latest` after the registry finishes processing. During the initial bootstrap, npm set both tags to the first candidate even with `--tag next`. Wait for the verified stable release before promoting installation links.
- To resume an interrupted upload, rerun the failed jobs with the original artifacts. The GitHub job verifies SHA-256 digests, resumes missing assets in a draft and publishes only a complete release. The npm job compares SHA-512 integrity for published versions. It allows ten minutes of polling delays per upload and waits for every native package before publishing the launcher. If it times out, verify that npm has finished processing the upload before retrying. A full rerun works only with identical bytes. Investigate any mismatch and use a fresh tag for changed bytes. A retry does not change dist-tags for versions already published.
- If promotion fails, keep the launcher on the last known good version. Restore the previous GitHub latest release and npm dist-tag together. Pin a verified previous version or release a forward fix. Never overwrite an existing tag or reuse a package version. Keep older generated binaries pinned separately for scripts that still depend on v1.
