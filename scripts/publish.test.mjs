import {test} from 'node:test';
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {mkdtempSync, mkdirSync, readFileSync, writeFileSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join, basename} from 'node:path';
import {publish} from './publish.mjs';

function fixture(t, version='2.0.0-rc.1') {
  const root = mkdtempSync(join(tmpdir(), 'context-release-'));
  t.after(() => rmSync(root, {recursive:true, force:true}));
  const env = {GITHUB_REPOSITORY:'context-dot-dev/context-dev-cli', GITHUB_SHA:'a'.repeat(40), TAG:'v'+version, VERIFIED_TAG:'b'.repeat(40)};
  const github = {tag_name:env.TAG, prerelease:version.includes('-'), draft:true, assets:[]};
  const registry = new Map();
  const downloads = new Map();
  const state = {github, registry, env, tagObject:env.VERIFIED_TAG, calls:[], stop: -1, created:false, writes:0};
  const dir = join(root, version);
  const packages = new Map();
  for (const folder of ['npm','release']) mkdirSync(join(dir, folder), {recursive:true});
  const binaries = ['context-dev-linux-arm64','context-dev-linux-amd64','context-dev-darwin-arm64','context-dev-darwin-amd64',
    'context-dev-windows-arm64.exe','context-dev-windows-amd64.exe'];
  for (const file of ['checksums.txt','context-dev.rb','install.sh','install.ps1',
    ...binaries,...binaries.map(name => name+'.gz')]) writeFileSync(join(dir,'release',file),file);
  for (const suffix of ['-darwin-arm64','-darwin-x64','-linux-arm64','-linux-x64','-win32-arm64','-win32-x64','']) {
    const file = 'context-dot-dev-cli'+suffix+'-'+version+'.tgz';
    writeFileSync(join(dir,'npm',file),file);
    packages.set(file,'@context-dot-dev/cli'+suffix);
  }
  function interrupt() {
    if (state.writes === state.stop) throw Error('interrupted');
    state.writes++;
  }
  function run(tool, action, ...args) {
    state.calls.push([tool,action,...args]);
    if (tool === 'gh' && action === 'api') {
      const path = args[0].slice(('repos/' + env.GITHUB_REPOSITORY + '/').length);
      if (path === 'git/ref/tags/' + env.TAG) return state.tagObject;
      if (path === 'releases?per_page=100') return state.created ? '42' : '';
      if (path === 'releases') {
        assert.ok(args.includes('draft=true') && args.includes('prerelease='+github.prerelease));
        assert.equal(state.created, false);
        state.created = true;
        return '42';
      }
      if (path === 'releases/42') {
        if (args.includes('PATCH')) {
          assert.equal(github.assets.length,23);
          assert.equal(github.draft, true);
          assert.ok(args.includes('draft=false') && args.includes('make_latest='+!github.prerelease));
          github.draft = false;
        }
        return JSON.stringify(github);
      }
      if (path === 'releases/assets/33' && args.includes('DELETE')) {
        assert.ok(github.draft);
        github.assets = github.assets.filter(a => a.id !== 33);
        return '';
      }
    } else if (tool === 'gh' && action === 'release') {
      assert.deepEqual(args.slice(0,4), ['upload',env.TAG,'-R',env.GITHUB_REPOSITORY]);
      assert.ok(github.draft);
      for (const file of args.slice(4)) {
        interrupt();
        const name = basename(file);
        assert.ok(!github.assets.some(a => a.name === name), 'duplicate upload '+name);
        const digest = 'sha256:' + createHash('sha256').update(readFileSync(file)).digest('hex');
        github.assets.push({name, digest, state:'uploaded'});
      }
      return '';
    } else if (tool === 'npm' && action === 'publish') {
      assert.equal(github.draft, false);
      assert.ok(args.includes('--provenance') && args.includes('--ignore-scripts'));
      assert.equal(args.at(-1), github.prerelease ? 'next' : 'latest');
      const name = packages.get(basename(args[0]));
      assert.ok(name && !registry.has(name), 'duplicate or invalid publish '+name);
      if (name === '@context-dot-dev/cli') assert.equal(registry.size, 6);
      interrupt();
      const integrity = 'sha512-' + createHash('sha512').update(readFileSync(args[0])).digest('base64');
      const tarball = 'https://registry.npmjs.org/' + name + '/-/' + name.split('/')[1] + '-' + version + '.tgz';
      registry.set(name, {name, version, dist:{integrity,tarball}});
      downloads.set(tarball, readFileSync(args[0]));
      return '';
    }
    assert.fail('Unexpected command '+tool+' '+action);
  }
  state.lookup = name => registry.get(name) ?? null;
  state.download = (url, options) => {
    assert.ok(downloads.has(url), url);
    assert.equal(options.redirect, 'error');
    return new Response(downloads.get(url));
  };
  state.delays = [];
  state.run = run;
  state.publish = kind => publish(kind, env, {root, run:state.run, lookup:state.lookup,
    download:state.download, wait:async ms => { state.delays.push(ms); }});
  state.all = async () => {
    await state.publish('github');
    await state.publish('npm');
  };
  return state;
}

test('a complete rerun resumes after each of the 23 GitHub and 7 npm interruptions', async t => {
  for (let i=0; i<30; i++) {
    const f = fixture(t, i%2 === 0 ? '2.0.0' : '2.0.0-rc.1');
    f.stop = i;
    await assert.rejects(f.all(), /interrupted/);
    assert.equal(f.github.draft, i < 23);
    f.stop = -1;
    await f.all();
    await f.all();
    assert.equal(f.writes, 30);
    assert.equal(f.registry.size, 7);
    assert.equal(f.github.assets.length, 23);
  }
});

test('a moved tag, different GitHub bytes, or npm conflict stops the release', async t => {
  const f = fixture(t);
  f.tagObject = 'c'.repeat(40);
  await assert.rejects(f.all(), /tag changed/);
  assert.equal(f.created, false);
  f.tagObject = f.env.VERIFIED_TAG;
  await f.publish('github');
  f.registry.set('@context-dot-dev/cli', {name:'@context-dot-dev/cli', version:'2.0.0-rc.1', dist:{integrity:'sha512-different'}});
  await assert.rejects(f.all(), /npm integrity mismatch/);
  assert.equal(f.writes, 23);
  f.github.assets[0].digest = 'sha256:bad';
  await assert.rejects(f.all(), /asset mismatch/);
  await assert.rejects(f.publish('npm'), /asset mismatch/);
  f.github.assets.shift();
  await assert.rejects(f.all(), /incomplete/);
  assert.equal(f.writes, 23);
});

test('only failed, empty expected uploads in a draft are replaceable', async t => {
  const f = fixture(t);
  f.created = true;
  const asset = {id:33, name:'install.sh', state:'starter', size:1};
  f.github.assets.push(asset);
  await assert.rejects(f.all(), /asset mismatch/);
  asset.size = 0;
  await assert.rejects(f.publish('npm'), /asset mismatch/);
  await f.all();
  assert.equal(f.writes, 30);
  assert.equal(f.calls.filter(a => a.includes('DELETE')).length, 1);
});

test('never publish the launcher if a native package has not propagated', async t => {
  const f = fixture(t);
  f.lookup = () => null;
  await assert.rejects(f.all(), /not visible.*cli-darwin-arm64@2\.0\.0-rc\.1/);
  assert.equal(f.delays.reduce((sum, ms) => sum + ms, 0), 6 * 600_000);
  assert.equal(f.registry.size, 6);
  assert(!f.registry.has('@context-dot-dev/cli'));
  f.lookup = name => f.registry.get(name) ?? null;
  await f.all();
  assert.equal(f.registry.size, 7);
});

test('a slow npm scan waits for the verified native version before publishing the launcher', async t => {
  const f = fixture(t);
  const slow = '@context-dot-dev/cli-win32-x64';
  f.lookup = name => {
    if (name === slow && f.registry.has(name)) {
      assert.ok(!f.registry.has('@context-dot-dev/cli'));
      if (f.delays.reduce((sum, ms) => sum + ms, 0) < 158_000) return null;
    }
    return f.registry.get(name) ?? null;
  };
  await f.all();
  assert.equal(f.registry.size, 7);
  assert.equal(f.writes, 30);
});

test('metadata can precede the download, including on a retry with immutable native versions', async t => {
  const f = fixture(t, '2.1.1');
  const download = f.download;
  const slow = '@context-dot-dev/cli-linux-arm64';
  const launcher = '@context-dot-dev/cli';
  let status = 404;
  f.download = (url, options) => {
    if (url === f.registry.get(slow)?.dist.tarball && status) {
      assert(!f.registry.has(launcher));
      return new Response(null, {status});
    }
    return download(url, options);
  };
  await assert.rejects(f.all(), /not downloadable.*cli-linux-arm64/);
  assert.equal(f.registry.size, 6);
  assert.equal(f.delays.reduce((a,b) => a+b, 0), 600_000);
  // Existing versions must also be downloadable before the launcher ships.
  status = 503;
  await assert.rejects(f.all(), /not downloadable.*cli-linux-arm64/);
  assert.equal(f.writes, 29);
  assert(!f.registry.has(launcher));
  status = 0;
  await f.all();
  assert.equal(f.writes, 30);
  assert(f.registry.has(launcher));
});

test('reject wrong bytes and unexpected tarball URLs even with correct metadata hashes', async t => {
  const f = fixture(t);
  const download = f.download;
  const target = '@context-dot-dev/cli-win32-x64';
  f.download = async (url, options) => {
    const response = download(url, options);
    if (url !== f.registry.get(target)?.dist.tarball) return response;
    const data = new Uint8Array(await response.arrayBuffer());
    data[0] ^= 1;
    return new Response(data);
  };
  await assert.rejects(f.all(), /npm tarball integrity mismatch.*win32-x64/);
  assert(!f.registry.has('@context-dot-dev/cli'));
  f.registry.get(target).dist.tarball = 'https://example.invalid/untrusted.tgz';
  f.download = () => assert.fail('no requests before metadata checks complete');
  await assert.rejects(f.all(), /Unexpected npm tarball URL/);
  assert.equal(f.writes, 29);
});

test('the launcher download must verify before reporting success without duplicate uploads', async t => {
  const f = fixture(t);
  const download = f.download;
  const launcher = '@context-dot-dev/cli';
  f.download = (url, options) => url === f.registry.get(launcher)?.dist.tarball
    ? new Response('x'.repeat(512)) : download(url, options);
  await assert.rejects(f.all(), /Oversized npm tarball/);
  f.download = download;
  await f.all();
  assert.equal(f.writes, 30);
});

test('a digest mismatch after a delayed response stops publication immediately', async t => {
  const f = fixture(t, '2.0.0');
  f.lookup = name => {
    if (!f.registry.has(name) || !f.delays.length) return null;
    return {...f.registry.get(name), dist:{integrity:'sha512-wrong'}};
  };
  await assert.rejects(f.all(), /npm integrity mismatch/);
  assert.equal(f.delays.length, 6);
  assert.equal(f.registry.size, 6);
  assert(!f.registry.has('@context-dot-dev/cli'));
});

test('all six native uploads can be in flight and the launcher waits for the last digest', async t => {
  const f = fixture(t, '2.1.1');
  const run = f.run;
  const pending = [];
  f.run = (tool, ...args) => {
    if (tool !== 'npm' || args[1].endsWith('cli-2.1.1.tgz')) return run(tool, ...args);
    return new Promise(resolve => pending.push(() => resolve(run(tool, ...args))));
  };
  const result = f.all();
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(pending.length, 6);
  for (const complete of pending.slice(1).reverse()) complete();
  await new Promise(resolve => setImmediate(resolve));
  assert.equal(f.registry.size, 5);
  assert(!f.registry.has('@context-dot-dev/cli'));
  pending[0]();
  await result;
  assert.equal(f.registry.size, 7);
});

test('a partial parallel failure drains the other uploads and retries only missing packages', async t => {
  const f = fixture(t);
  const run = f.run;
  f.run = (tool, ...args) => {
    if (tool !== 'npm') return run(tool, ...args);
    if (args[1].includes('darwin-arm64')) return Promise.reject(Error('upload refused'));
    return new Promise(resolve => setImmediate(() => resolve(run(tool, ...args))));
  };
  await assert.rejects(f.all(), /upload refused/);
  assert.equal(f.registry.size, 5);
  assert(!f.registry.has('@context-dot-dev/cli'));
  f.run = run;
  await f.all();
  assert.equal(f.registry.size, 7);
  assert.equal(f.writes, 30);
});
