import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {readFileSync} from 'node:fs';
import {test} from 'node:test';

const repo = 'context-dot-dev/context-dev-cli';
const main = 'a'.repeat(40);
const object = 'b'.repeat(40);

// Exercise the actual inline step. A shell function intercepts every gh call,
// including unexpected ones. The test process has no GitHub credentials.
function dispatch(env) {
  const workflow = readFileSync('.github/workflows/release-tag.yml', 'utf8');
  const steps = workflow.match(/^\s*run: \|\n(?: {10}.*\n)+/gm);
  assert.equal(steps?.length, 1);
  const script = steps[0].split('run: |\n')[1];
  const mock = `
    gh() {
      case "$*" in
        "api repos/$GITHUB_REPOSITORY/git/ref/tags/$TAG") echo "$REF";;
        "api repos/$GITHUB_REPOSITORY/git/ref/heads/main") echo "$MAIN";;
        "api repos/$GITHUB_REPOSITORY/git/tags/$OBJECT") echo "$ANNOTATION";;
        "workflow run "*) echo "$*";;
        *) echo "Unexpected gh invocation" >&2; return 1;;
      esac
    }
    git() {
      case "$*" in
        "rev-parse HEAD") echo "$CHECKOUT";;
        "rev-parse refs/tags/$TAG^{tag}") echo "$LOCAL_TAG";;
        *) echo "Unexpected git invocation" >&2; return 1;;
      esac
    }
    export -f gh git
  `;
  const tag = env.TAG ?? 'v2.1.0';
  return spawnSync('bash', ['-euo', 'pipefail', '-c', mock + script], {
    encoding: 'utf8',
    env: {
      PATH: process.env.PATH, GITHUB_REPOSITORY: repo, GITHUB_SHA: main, TAG: tag, OBJECT: object,
      LOCAL_TAG:object, CHECKOUT:main, GITHUB_REF:'refs/tags/'+tag, GITHUB_OUTPUT:'/dev/null',
      REF: JSON.stringify({object: {type: 'tag', sha: object}}),
      MAIN: JSON.stringify({object: {type: 'commit', sha: main}}),
      ANNOTATION: JSON.stringify({tag, verification: {verified: true}, object: {type: 'commit', sha: main}}),
      ...env
    }
  });
}

test('a signed stable or candidate tag queues the main-only publisher with npm enabled', () => {
  for (const TAG of ['v2.1.0', 'v2.0.7-rc.2']) {
    for (const GITHUB_SHA of [main, object]) {
      const r = dispatch({TAG, GITHUB_SHA});
      assert.equal(r.status, 0, r.stderr);
      assert.equal(r.stdout.trim(), 'workflow run release.yml -R '+repo+' --ref main -f tag='+TAG+' -f npm=true');
    }
  }
});

test('invalid, stale or unsigned tags cannot dispatch any workflow', () => {
  const annotation = extra => JSON.stringify({tag:'v2.1.0', verification:{verified:true}, object:{type:'commit', sha:main}, ...extra});
  for (const env of [
    {TAG:'v2.1.0-rc.0'}, {TAG:'v2.01.0'}, {TAG:'v1.0.0'}, {TAG:'v2.1.0/other'},
    {GITHUB_SHA:'c'.repeat(40)}, {REF:JSON.stringify({object:{type:'commit',sha:main}})},
    {GITHUB_REPOSITORY:'another/project'}, {LOCAL_TAG:main}, {CHECKOUT:object},
    {GITHUB_REF:'refs/heads/main', GITHUB_SHA:object},
    {ANNOTATION:annotation({verification:{verified:false}})}, {ANNOTATION:annotation({tag:'v2.2.0'})},
    {ANNOTATION:annotation({object:{type:'tag',sha:main}})}, {MAIN:JSON.stringify({object:{type:'commit',sha:'d'.repeat(40)}})},
    {REF:'{}'}, {ANNOTATION:'{}'}
  ]) {
    const r = dispatch(env);
    assert.notEqual(r.status, 0, JSON.stringify(env));
    assert.equal(r.stdout, '');
  }
});
