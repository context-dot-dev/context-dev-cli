// Run from the reviewed release commit. A retry can complete missing uploads
// but must never replace a previously published asset or npm version.
import {execFileSync, spawn} from 'node:child_process';
import {createHash} from 'node:crypto';
import {mkdtempSync, readFileSync, realpathSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {fileURLToPath} from 'node:url';
import {setTimeout as sleep} from 'node:timers/promises';

const repo = 'context-dot-dev/context-dev-cli';
const registry = 'https://registry.npmjs.org';
// npm can accept an upload and return 404 for several minutes during processing.
// Allow up to ten minutes of polling delays per stage (metadata, then bytes).
const propagationDelaysSeconds = [2, 4, 6, 8, 10, ...Array(19).fill(30)];
function runCommand(tool, ...args) {
  if (tool === 'npm') return publishPackage(...args);
  return execFileSync(tool, args, {encoding:'utf8', stdio:['ignore','pipe','inherit']}).trim();
}

async function publishPackage(...args) {
  // Concurrent npm processes need separate Sigstore trust caches.
  const cache = mkdtempSync(join(tmpdir(), 'cli-publish-'));
  try {
    await new Promise((resolve, reject) => {
      const child = spawn('npm', [...args, '--cache', cache], {stdio:['ignore','inherit','inherit']});
      child.once('error', reject);
      child.once('close', (code, signal) => {
        if (code === 0) resolve();
        else reject(Error('npm publish failed for ' + args[1] + ' (' + (signal || code) + ')'));
      });
    });
  } finally {
    rmSync(cache, {recursive:true, force:true});
  }
}

async function lookupPackage(name, version) {
  const res = await fetch(registry + '/' + name.replace('/', '%2f') + '/' + version, {
    redirect: 'error', signal: AbortSignal.timeout(30000)
  });
  if (res.status === 404) return null;
  if (!res.ok) throw Error('npm lookup failed for ' + name + ' (HTTP ' + res.status + ')');
  return res.json();
}

// A version can appear in registry metadata while npm pack still returns 404.
// Only fetch the expected registry URL, and bound the read by the signed asset.
async function verifyDownload(item, download) {
  const res = await download(item.tarball, {redirect:'error', signal:AbortSignal.timeout(30000)});
  if (res.status !== 200) {
    await res.body?.cancel();
    if (res.status === 404 || res.status === 429 || res.status >= 500) return false;
    throw Error('npm download failed for ' + item.name + ' (HTTP ' + res.status + ')');
  }
  const hash = createHash('sha512');
  let size = 0;
  for await (const chunk of res.body) {
    size += chunk.length;
    if (size > item.size) throw Error('Oversized npm tarball for ' + item.name);
    hash.update(chunk);
  }
  if (size !== item.size || 'sha512-' + hash.digest('base64') !== item.integrity) {
    throw Error('npm tarball integrity mismatch for ' + item.name);
  }
  return true;
}

function filesFor(root, version) {
  const files = new Map();
  const packages = [];
  function asset(folder, name) {
    const path = join(root, version, folder, name);
    const bytes = readFileSync(path);
    if (!bytes.length) throw Error('Empty release asset ' + name);
    const digest = 'sha256:' + createHash('sha256').update(bytes).digest('hex');
    files.set(name, {path, digest});
    return bytes;
  }
  function addPackage(name) {
    const file = name.substring(1).replace('/', '-') + '-' + version + '.tgz';
    const bytes = asset('npm', file);
    const integrity = 'sha512-' + createHash('sha512').update(bytes).digest('base64');
    const tarball = registry + '/' + name + '/-/' + name.split('/')[1] + '-' + version + '.tgz';
    packages.push({name, path:files.get(file).path, integrity, tarball, size:bytes.length});
  }
  for (const name of ['checksums.txt', 'context-dev.rb', 'install.sh', 'install.ps1']) asset('release', name);
  for (const os of ['darwin','linux','win32']) {
    for (const arch of ['arm64','x64']) {
      const platform = os === 'win32' ? 'windows' : os;
      const cpu = arch === 'x64' ? 'amd64' : arch;
      const binary = 'context-dev-' + platform + '-' + cpu + (os === 'win32' ? '.exe' : '');
      asset('release', binary);
      asset('release', binary + '.gz');
      addPackage('@context-dot-dev/cli-' + os + '-' + arch);
    }
  }
  addPackage('@context-dot-dev/cli');
  return {files, packages};
}

export async function publish(kind, env, {root='dist', run=runCommand, lookup=lookupPackage, download=fetch, wait=sleep}={}) {
  const {TAG: tag, VERIFIED_TAG: verified, GITHUB_SHA: sha} = env;
  if (!['github','npm'].includes(kind) || env.GITHUB_REPOSITORY !== repo ||
      !/^v2\.\d+\.\d+(-rc\.[1-9]\d*)?$/.test(tag) || !/^[0-9a-f]{40}$/.test(verified) || !/^[0-9a-f]{40}$/.test(sha)) {
    throw Error('Expected verified release tag and commit');
  }
  const version = tag.slice(1);
  const candidate = version.includes('-rc.');
  const {files, packages} = filesFor(root, version);
  const api = (path, ...args) => run('gh', 'api', 'repos/' + repo + '/' + path, ...args);
  function verifyTag() {
    if (api('git/ref/tags/' + tag, '--jq', '.object.sha') !== verified) throw Error('Signed release tag changed');
  }
  verifyTag();
  // The releases list includes drafts for the write-enabled GitHub job.
  let id = api('releases?per_page=100', '--paginate', '--jq', '.[] | select(.tag_name == "' + tag + '") | .id');
  if (!id && kind === 'github') {
    id = api('releases', '-X', 'POST', '-f', 'tag_name=' + tag, '-f', 'target_commitish=' + sha,
      '-F', 'draft=true', '-F', 'generate_release_notes=true', '-F', 'prerelease=' + candidate, '--jq', '.id');
  }
  if (!/^\d+$/.test(id)) throw Error('Expected one GitHub release for ' + tag);
  function inspect() {
    const rel = JSON.parse(api('releases/' + id));
    if (rel.tag_name !== tag || rel.prerelease !== candidate || typeof rel.draft !== 'boolean') throw Error('Unexpected release metadata');
    const missing = new Map(files);
    const empty = [];
    for (const asset of rel.assets) {
      const expected = missing.get(asset.name);
      // GitHub can leave an empty "starter" asset after a 502. Only an
      // unpublished, byte-free placeholder for an expected name is disposable.
      if (expected && rel.draft && kind === 'github' && asset.state === 'starter' && asset.size === 0 && Number.isSafeInteger(asset.id)) {
        empty.push(asset.id);
        continue;
      }
      if (!expected || asset.state !== 'uploaded' || asset.digest !== expected.digest) throw Error('Release asset mismatch for ' + asset.name);
      missing.delete(asset.name);
    }
    if (!rel.draft && missing.size) throw Error('Published release is incomplete');
    return {draft:rel.draft, missing, empty};
  }
  const release = inspect();
  if (kind === 'github') {
    if (!release.draft) return;
    for (const id of release.empty) api('releases/assets/' + id, '-X', 'DELETE');
    if (release.missing.size) {
      run('gh', 'release', 'upload', tag, '-R', repo, ...Array.from(release.missing.values(), f => f.path));
    }
    const checked = inspect();
    if (!checked.draft || checked.missing.size) throw Error('Could not verify the complete draft');
    verifyTag();
    api('releases/' + id, '-X', 'PATCH', '-F', 'draft=false', '-f', 'make_latest=' + !candidate);
    if (inspect().draft) throw Error('Release still in draft');
    return;
  }
  if (release.draft) throw Error('Publish the verified GitHub release before npm');

  // Check every immutable version before any write. Publish the launcher
  // only once every native package has propagated with the expected bytes.
  async function registered(item) {
    const info = await lookup(item.name, version);
    if (info === null) return false;
    if (info.name !== item.name || info.version !== version || info.dist?.integrity !== item.integrity) {
      throw Error('npm integrity mismatch for ' + item.name + '@' + version);
    }
    if (info.dist.tarball !== item.tarball) throw Error('Unexpected npm tarball URL for ' + item.name);
    return true;
  }
  const existing = await Promise.all(packages.map(registered));
  async function waitFor(item, state, ready) {
    for (let attempt=0; !await ready(); attempt++) {
      if (attempt === propagationDelaysSeconds.length) {
        throw Error('Package not ' + state + ' yet for ' + item.name + '@' + version + '. Retry this release after propagation.');
      }
      if (attempt === 0) console.log('Waiting for npm to make ' + item.name + '@' + version + ' ' + state + '.');
      await wait(propagationDelaysSeconds[attempt] * 1000);
    }
  }
  async function publishMissing(item, index) {
    if (!existing[index]) {
      verifyTag();
      await run('npm', 'publish', item.path, '--registry=' + registry, '--access', 'public', '--provenance',
        '--ignore-scripts', '--tag', candidate ? 'next' : 'latest');
      await waitFor(item, 'visible', () => registered(item));
    }
    // A missing tarball is never permission to republish an immutable version.
    await waitFor(item, 'downloadable', () => verifyDownload(item, download));
  }
  // Keep the launcher on the previous version until every native package is
  // visible with the expected bytes. Drain outstanding uploads even on error.
  const launcher = packages.length - 1;
  const results = await Promise.allSettled(packages.slice(0, launcher).map(publishMissing));
  const failure = results.find(result => result.status === 'rejected');
  if (failure) throw failure.reason;
  await publishMissing(packages[launcher], launcher);
}

if (process.argv[1] && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) await publish(process.argv[2], process.env);
