import {test} from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync, spawnSync} from 'node:child_process';
import {mkdtempSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync} from 'node:fs';
import {join, resolve} from 'node:path';
import {tmpdir} from 'node:os';

const repo = 'context-dot-dev/context-dev-cli';
const script = resolve('scripts/tag-main');
const verifier = resolve('scripts/verify-release-tag');

// Real Git objects, SSH signatures and pushes to a file-only remote. No network
// protocols or caller credentials are available to the child processes.
function fixture(t) {
  const cwd = mkdtempSync(join(tmpdir(), 'cli tag test '));
  t.after(() => rmSync(cwd, {recursive:true, force:true}));
  const remote = join(cwd,'remote.git');
  const temp = join(cwd,'tmp');
  mkdirSync(temp);
  const env = {
    HOME:cwd, PATH:cwd+':'+process.env.PATH, TMPDIR:temp, GIT_ALLOW_PROTOCOL:'file', GIT_CONFIG_NOSYSTEM:'1',
    GITHUB_EVENT_NAME:'push', GITHUB_REF:'refs/heads/main', GITHUB_REPOSITORY:repo,
    GITHUB_OUTPUT:join(cwd,'output')
  };
  const invoke = (cmd, ...args) => execFileSync(cmd,args,{cwd,env,encoding:'utf8',stdio:['ignore','pipe','pipe']}).trim();
  const git = (...args) => invoke('git',...args);
  const run = (path, extra={}) => spawnSync('bash',[path],{cwd, env:{...env,...extra},encoding:'utf8',timeout:8000});
  git('init','-q','-b','main');
  git('init','--bare','-q',remote);
  git('config','user.name','Test');
  git('config','user.email','test@example.invalid');
  git('config','url.'+remote+'.insteadOf','https://github.com/'+repo+'.git');
  function key(name) {
    const path=join(cwd,name);
    invoke('ssh-keygen','-q','-t','ed25519','-N','','-f',path);
    return {privateKey:readFileSync(path,'utf8'), publicKey:readFileSync(path+'.pub','utf8').split(' ').slice(0,2).join(' ')};
  }
  const signing=key('signing');
  env.CLI_RELEASE_KEY=signing.privateKey;
  env.CLI_RELEASE_SIGNER=signing.publicKey;
  writeFileSync(join(cwd,'gh'), `#!/usr/bin/env bash
set -eu
case "$*" in
  "api repos/$GITHUB_REPOSITORY/git/ref/heads/main --jq .object.sha")
    if [[ -e called && -n "\${MOVE_TO:-}" ]]; then echo "$MOVE_TO"; else echo "$TIP"; fi
    touch called;;
  "api repos/$GITHUB_REPOSITORY/git/ref/heads/main") echo "$MAIN";;
  "api repos/$GITHUB_REPOSITORY/git/ref/tags/"*) echo "$REF";;
  "api repos/$GITHUB_REPOSITORY/git/tags/"*) echo "$ANNOTATION";;
  *) exit 93;;
esac
`,{mode:0o700});
  const commit = (message='test') => {
    git('commit','--allow-empty','-qm',message);
    env.GITHUB_SHA=env.TIP=git('rev-parse','HEAD');
    return env.GITHUB_SHA;
  };
  const base=commit();
  const check = (tag, extra={}) => {
    const sha=git('rev-parse','HEAD');
    const object=git('rev-parse','refs/tags/'+tag);
    const ref=(type,sha) => JSON.stringify({object:{type,sha}});
    return run(verifier, {
      TAG:tag, GITHUB_SHA:sha, MAIN:ref('commit',sha), REF:ref('tag',object),
      ANNOTATION:JSON.stringify({tag,object:{type:'commit',sha},verification:{verified:false}}),
      ...extra
    });
  };
  return {git,base,commit,key,check,output:env.GITHUB_OUTPUT,tag:options=>run(script,options),
    remoteTags:()=>git('--git-dir='+remote,'tag','--list'),leftovers:()=>readdirSync(temp)};
}

test('the tested tip gets one signed patch tag, even on retries and with newer RC tags', t => {
  const f=fixture(t);
  for (const v of ['v2.9.99','v2.10.2','v2.10.10','v2.11.0-rc.1','v2.10.044','v2.99.bad','v1.42.1']) {
    f.git('tag','-a',v,'-m',v);
  }
  const head=f.commit();
  const tag='v2.10.11';
  const r=f.tag();
  assert.equal(r.status,0,r.stderr);
  assert.equal(f.remoteTags(),tag);
  assert.equal(f.git('rev-parse',tag+'^{commit}'),head);
  assert.equal(f.git('cat-file','-t',tag),'tag');
  const object=f.git('rev-parse',tag);
  const verify=f.check(tag);
  assert.equal(verify.status,0,verify.stderr);
  assert.equal(readFileSync(f.output,'utf8').trim(),'tag-object='+object);
  assert.equal(f.check(tag,{GITHUB_SHA:object,GITHUB_REF:'refs/tags/'+tag}).status,0);
  assert.notEqual(f.check(tag,{CLI_RELEASE_SIGNER:f.key('unknown').publicKey}).status,0);
  assert.notEqual(f.check(tag,{CLI_RELEASE_SIGNER:''}).status,0);
  const retry=f.tag();
  assert.equal(retry.status,0,retry.stderr);
  assert.match(retry.stdout,/Already tagged/);
  assert.equal(f.remoteTags(),tag);
  assert.deepEqual(f.leftovers(),[]);
});

test('signing is limited to main in the canonical repository and the pinned key', t => {
  const f=fixture(t);
  assert.notEqual(f.tag().status,0);
  f.git('tag','-a','v2.1.0','-m','base');
  f.commit();
  for (const options of [
    {GITHUB_EVENT_NAME:'pull_request'}, {GITHUB_REF:'refs/heads/fork'},
    {GITHUB_REPOSITORY:'fork/context-dev-cli'}, {GITHUB_SHA:f.base},
    {CLI_RELEASE_KEY:''}, {CLI_RELEASE_SIGNER:''}, {CLI_RELEASE_SIGNER:f.key('other').publicKey}
  ]) {
    const r=f.tag(options);
    assert.notEqual(r.status,0,Object.keys(options).join()+": "+r.stdout);
    assert.doesNotMatch(r.stderr+r.stdout,/BEGIN OPENSSH PRIVATE KEY/);
    assert.equal(f.remoteTags(),'');
    assert.deepEqual(f.leftovers(),[]);
  }
});

test('a newer push before or during signing does not publish stale code', t => {
  for (const during of [false,true]) {
    const f=fixture(t);
    f.git('tag','-a','v2.1.0','-m','base');
    f.commit();
    const r=f.tag(during ? {MOVE_TO:f.base} : {TIP:f.base});
    assert.equal(r.status,0,r.stderr);
    assert.match(r.stdout,/superseded/);
    assert.equal(f.remoteTags(),'');
    assert.deepEqual(f.leftovers(),[]);
  }
});

test('a different tag name, an unsigned tag or a tag off the main lineage fails closed', t => {
  const f=fixture(t);
  f.git('tag','-a','v2.1.0','-m','unsigned');
  assert.notEqual(f.check('v2.1.0').status,0);
  const head=f.commit();
  assert.equal(f.tag().status,0);
  f.git('update-ref','refs/tags/v2.1.2',f.git('rev-parse','v2.1.1'));
  assert.notEqual(f.check('v2.1.2').status,0);
  f.git('checkout','-q','--orphan','other');
  f.commit('independent root');
  f.git('tag','-a','v2.2.0','-m','other history');
  f.git('checkout','-q','main');
  const r=f.tag({GITHUB_SHA:head,TIP:head});
  assert.notEqual(r.status,0);
  assert.match(r.stderr,/outside main history/);
  assert.equal(f.remoteTags(),'v2.1.1');
});

test('only successful canonical main pushes can request the release App token', () => {
  const ci=readFileSync('.github/workflows/ci.yml','utf8');
  const tagJob=ci.split('\n  tag:\n')[1];
  assert(tagJob);
  for (const constraint of [
    "github.repository == 'context-dot-dev/context-dev-cli'",
    "github.event_name == 'push'", "github.ref == 'refs/heads/main'",
    "!github.event.deleted", "vars.CLI_RELEASE_SIGNER != ''",
    "needs: test", "environment: cli-tag", "contents: read",
    "permission-contents: write", "repositories: context-dev-cli",
    "persist-credentials: false", "steps.app.outputs.token",
    "secrets.CLI_RELEASE_KEY", "vars.CLI_RELEASE_APP_CLIENT_ID",
    "private-key: ${{ secrets.CLI_RELEASE_APP_PRIVATE_KEY }}"
  ]) assert(tagJob.includes(constraint),constraint);
  assert.match(tagJob,/uses: actions\/create-github-app-token@[a-f0-9]{40}/);
  assert.doesNotMatch(tagJob,/always\(|id-token: write|secrets: inherit|^\s+contents: write/m);
  assert.doesNotMatch(ci.split('\n  tag:\n')[0],/CLI_RELEASE_|id-token: write|secrets\./);
});
