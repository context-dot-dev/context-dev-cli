// Run the real installers against a local copy of a GitHub release.
import {after, before, test} from 'node:test';
import assert from 'node:assert/strict';
import {createHash, randomBytes} from 'node:crypto';
import {execFileSync, spawn, spawnSync} from 'node:child_process';
import {chmodSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, symlinkSync, writeFileSync} from 'node:fs';
import {createServer} from 'node:http';
import {tmpdir} from 'node:os';
import {delimiter, join} from 'node:path';
import {gzipSync} from 'node:zlib';

const windows = process.platform === 'win32';
const arch = process.arch === 'x64' ? 'amd64' : process.arch;
const sha = bytes => createHash('sha256').update(bytes).digest('hex');
const has = tool => !spawnSync(tool, tool === 'dash' ? ['-c',':'] : ['--version'], {stdio:'ignore', timeout:60_000}).error;
const shells = windows ? [] : ['sh','dash','bash'].filter(has);
const powershells = (windows ? ['powershell','pwsh'] : ['pwsh']).filter(tool =>
  !spawnSync(tool, ['-NoProfile','-Command','exit 0'], {stdio:'ignore', timeout:60_000}).error);

let root, setup;
before(() => {
  root = mkdtempSync(join(tmpdir(), 'context-install-'));
  if (!windows) {
    // curl writes in blocks, so progress needs a file of a realistic size.
    setup = Buffer.from('#!/bin/sh\nif [ -t 0 ]; then echo "SETUP $* from a terminal"; else echo "SETUP $*"; fi\n' +
      '[ "$1 ${2:-}" != "init --fail" ] || exit 7\n' +
      '[ "$1 ${2:-}" != "init --wait" ] || { trap "exit 9" INT; echo READY; while :; do sleep 0.1; done; }\nexit\n#' + randomBytes(750_000).toString('base64') + '\n');
    return;
  }
  writeFileSync(join(root, 'main.go'), `package main
import ("fmt"; "os"; "strings")
func main() {
  fmt.Println("SETUP " + strings.Join(os.Args[1:], " "))
  if len(os.Args) > 2 && os.Args[2] == "--fail" { os.Exit(7) }
}`);
  execFileSync('go', ['build','-o',join(root,'setup.exe'),join(root,'main.go')], {stdio:'inherit'});
  setup = readFileSync(join(root, 'setup.exe'));
});
after(() => rmSync(root, {recursive:true, force:true}));

// GitHub answers a release URL with redirects, then the file as octet-stream.
async function release(t, os, {compressed=true, change=(name, bytes) => bytes, serve}={}) {
  const name = 'context-dev-' + os + '-' + arch + (os === 'windows' ? '.exe' : '');
  const files = new Map([[name, setup]]);
  if (compressed) files.set(name + '.gz', gzipSync(setup));
  files.set('checksums.txt', Buffer.from(Array.from(files, ([file, bytes]) => sha(bytes) + '  ' + file + '\n').join('')));
  const requests = [];
  const server = createServer((req, res) => {
    const file = req.url.split('/').pop();
    if (!req.url.startsWith('/files/')) {
      requests.push(req.url);
      res.writeHead(302, {location:'/files/' + file, 'content-length':0}).end();
      return;
    }
    if (!files.has(file)) return res.writeHead(404, {'content-length':9}).end('Not Found');
    const bytes = change(file, files.get(file));
    if (serve && file !== 'checksums.txt') return serve(res, bytes);
    res.writeHead(200, {'content-type':'application/octet-stream', 'content-length':bytes.length}).end(bytes);
  });
  await new Promise(done => server.listen(0, '127.0.0.1', done));
  t.after(() => { server.closeAllConnections(); server.close(); });
  return {name, requests, url:'http://127.0.0.1:' + server.address().port};
}

function rewrite(text, pairs) {
  for (const [from, to] of pairs) {
    assert.ok(text.includes(from), 'installer no longer contains ' + from);
    text = text.replaceAll(from, to);
  }
  return text;
}
const releases = 'https://github.com/context-dot-dev/context-dev-cli/releases';

// The child runs in its own pseudo-terminal. It can receive the script on stdin, a window width and Ctrl-C.
const terminal = `
import fcntl, os, pty, struct, sys, termios
stdin, cols, stop, command = sys.argv[1], int(sys.argv[2]), sys.argv[3].encode(), sys.argv[4:]
pid, fd = pty.fork()
if pid == 0:
    fcntl.ioctl(1, termios.TIOCSWINSZ, struct.pack("HHHH", 40, cols, 0, 0))
    if stdin:
        os.dup2(os.open(stdin, os.O_RDONLY), 0)
    os.execvp(command[0], command)
seen = b""
while True:
    try:
        data = os.read(fd, 65536)
    except OSError:
        break
    if not data:
        break
    seen += data
    sys.stdout.buffer.write(data)
    sys.stdout.buffer.flush()
    if stop and stop in seen:
        os.write(fd, b"\\x03")
        stop = b""
status = os.waitpid(pid, 0)[1]
sys.exit(os.WEXITSTATUS(status) if os.WIFEXITED(status) else 128 + os.WTERMSIG(status))
`;

async function run(t, command, {env={}, stdin, tty, bin}={}) {
  const work = mkdtempSync(join(root, 'run-'));
  const temp = join(work, 'temp');
  const tools = bin || join(work, 'bin');
  mkdirSync(temp);
  if (!windows) {
    // macOS mktemp ignores TMPDIR, so make its folder visible to the test.
    if (!bin) mkdirSync(tools);
    writeFileSync(join(tools, 'mktemp'), '#!/bin/sh\nmkdir "$TMPDIR/download" && echo "$TMPDIR/download"\n');
    chmodSync(join(tools, 'mktemp'), 0o755);
  }
  if (tty) command = ['python3','-c',terminal,stdin || '',String(tty.cols ?? 100),tty.stop || '',...command];
  const vars = {...process.env, TERM:'xterm-256color', TMPDIR:temp, TEMP:temp, TMP:temp, ...env};
  for (const key of ['NO_COLOR','CONTEXT_DEV_VERSION']) if (!(key in env)) delete vars[key];
  vars.PATH = bin ? tools : tools + delimiter + process.env.PATH;
  const child = spawn(command[0], command.slice(1), {env:vars, stdio:['pipe','pipe','pipe'], detached:!windows});
  let stdout = '', stderr = '';
  child.stdout.setEncoding('utf8').on('data', data => stdout += data);
  child.stderr.setEncoding('utf8').on('data', data => stderr += data);
  child.stdin.on('error', () => {}).end(stdin && !tty ? readFileSync(stdin) : '');
  // Stop curl too. It would otherwise hold the output open.
  const limit = setTimeout(() => windows ? child.kill() : process.kill(-child.pid, 'SIGKILL'), 30_000);
  const code = await new Promise((done, fail) => child.on('error', fail).on('close', done));
  clearTimeout(limit);
  assert.deepEqual(readdirSync(temp), [], 'the installer left its download behind');
  return {code, stdout, stderr, screen:stdout.replace(/\x1b\[[0-9;]*[A-Za-z]/g, '')};
}

function shellInstaller(url, extra=[]) {
  const path = join(mkdtempSync(join(root, 'sh-')), 'install.sh');
  writeFileSync(path, rewrite(readFileSync('packaging/install.sh', 'utf8'), [[releases, url], ["'=https'", "'=http'"], ...extra]));
  return path;
}
const os = process.platform;
const slowly = (res, bytes, length=bytes.length) => {
  res.writeHead(200, {'content-type':'application/octet-stream', ...(length ? {'content-length':length} : {})});
  let sent = 0;
  const step = Math.ceil(bytes.length / 8);
  const timer = setInterval(() => {
    res.write(bytes.subarray(sent, sent += step));
    if (sent >= bytes.length) { clearInterval(timer); res.end(); }
  }, 120);
  res.on('close', () => clearInterval(timer));
};
const stalled = (res, bytes) => {
  res.writeHead(200, {'content-type':'application/octet-stream', 'content-length':bytes.length});
  res.write(bytes.subarray(0, bytes.length >> 1));
};
const silent = () => {};
const cutOff = (res, bytes) => {
  res.writeHead(200, {'content-length':bytes.length});
  res.write(bytes.subarray(0, 20), () => res.destroy());
};

for (const shell of shells) {
  test(shell + ' downloads the compressed release quietly when piped', async t => {
    const r = await release(t, os);
    const out = await run(t, [shell], {stdin:shellInstaller(r.url)});
    assert.deepEqual([out.code, out.stdout, out.stderr], [0, 'SETUP init --install-only --offline --yes\n', '']);
    assert.deepEqual(r.requests, ['/latest/download/checksums.txt', '/latest/download/' + r.name + '.gz']);
  });

  test(shell + ' passes its arguments and exit status through', async t => {
    const r = await release(t, os);
    const script = shellInstaller(r.url);
    const [ok, failed] = await Promise.all([run(t, [shell, script, '--client', 'codex']), run(t, [shell, script, '--fail'])]);
    assert.deepEqual([ok.code, ok.stdout], [0, 'SETUP init --client codex\n']);
    assert.deepEqual([failed.code, failed.stdout], [7, 'SETUP init --fail\n']);
  });

  test(shell + ' shows progress in a terminal and gives setup the keyboard', async t => {
    const r = await release(t, os, {serve:slowly});
    const out = await run(t, [shell], {stdin:shellInstaller(r.url), tty:{}});
    assert.equal(out.code, 0, out.stdout);
    const steps = [...new Set(Array.from(out.screen.matchAll(/(\d+)%/g), m => Number(m[1])))];
    assert.ok(steps[0] === 0 && steps.length > 3, 'steps ' + steps);
    assert.deepEqual(steps, steps.toSorted((a, b) => a - b));
    assert.match(out.screen, /Downloading Context\.dev {2}█+░+ .*✓ Downloaded and verified \(\d\.\d MB\)\r?\nSETUP init from a terminal/s);
  });

  test(shell + ' cleans up after Ctrl-C', async t => {
    const r = await release(t, os, {serve:stalled});
    const script = shellInstaller(r.url);
    const [bar, plain] = await Promise.all([run(t, [shell], {stdin:script, tty:{stop:' MB'}}),
      run(t, [shell], {stdin:script, tty:{stop:'...'}, env:{NO_COLOR:'1'}})]);
    for (const out of [bar, plain]) {
      assert.equal(out.code, 130, out.stdout);
      assert.match(out.screen, /Cancelled\. Nothing installed\./);
      assert.doesNotMatch(out.screen, /SETUP|Terminated/);
    }
  });

  test(shell + ' lets setup handle Ctrl-C, then cleans up', async t => {
    const r = await release(t, os);
    const out = await run(t, [shell, shellInstaller(r.url), '--wait'], {tty:{stop:'READY'}});
    assert.equal(out.code, 9, out.stdout);
    assert.doesNotMatch(out.screen, /Cancelled/);
  });
}

if (shells.length) {
  test('older and gzip-free installs use the plain binary', async t => {
    const old = await release(t, os, {compressed:false});
    const pinned = await run(t, ['sh', shellInstaller(old.url)], {env:{CONTEXT_DEV_VERSION:'v2.1.0'}});
    assert.equal(pinned.code, 0, pinned.stderr);
    assert.deepEqual(old.requests, ['/download/v2.1.0/checksums.txt', '/download/v2.1.0/' + old.name]);

    const bin = mkdtempSync(join(root, 'bin-'));
    for (const tool of ['sh','uname','curl','awk','cat','chmod','grep','mkdir','rm','sleep','stty','wc','sha256sum','shasum']) {
      const path = spawnSync('sh', ['-c','command -v ' + tool], {encoding:'utf8'}).stdout.trim();
      if (path) symlinkSync(path, join(bin, tool));
    }
    const r = await release(t, os);
    const plain = await run(t, ['sh', shellInstaller(r.url)], {bin});
    assert.equal(plain.code, 0, plain.stderr);
    assert.deepEqual(r.requests, ['/latest/download/checksums.txt', '/latest/download/' + r.name]);
  });

  test('a changed, missing or cut-off download never runs', async t => {
    const changed = await release(t, os, {change:(name, bytes) => name.endsWith('.gz') ? gzipSync('#!/bin/sh\necho SETUP\n') : bytes});
    // The compressed file matches, but it does not hold the listed binary.
    const swapped = await release(t, os, {change:(name, bytes) => name === 'checksums.txt'
      ? Buffer.from(bytes.toString().replace(/^[a-f0-9]{64}/, '0'.repeat(64))) : bytes});
    const missing = await release(t, os, {change:(name, bytes) => name === 'checksums.txt' ? Buffer.from(bytes + 'x') : bytes,
      serve:res => res.writeHead(404, {'content-length':0}).end()});
    const cut = await release(t, os, {serve:cutOff});
    const [a, b, c, d] = await Promise.all([changed, swapped, missing, cut].map(r => run(t, ['sh', shellInstaller(r.url)])));
    for (const out of [a, b]) assert.deepEqual([out.code, out.stdout, out.stderr], [1, '', 'Checksum mismatch. Nothing installed.\n']);
    for (const out of [c, d]) {
      assert.ok(out.code > 0);
      assert.equal(out.stdout, '');
      assert.match(out.stderr, /^curl: \(\d+\) .*\nDownload failed\. Nothing installed\.\n$/s);
    }
  });

  test('a silent server fails an unattended install', async t => {
    for (const out of await Promise.all([silent, stalled].map(async serve => {
      const r = await release(t, os, {serve});
      return run(t, ['sh', shellInstaller(r.url, [['--speed-time 60', '--speed-time 2']])]);
    }))) {
      assert.equal(out.code, 28);
      assert.equal(out.stdout, '');
      assert.match(out.stderr, /^curl: \(28\) .*\nDownload failed\. Nothing installed\.\n$/s);
    }
  });

  test('plain, narrow and unsized downloads stay readable', async t => {
    const r = await release(t, os);
    const script = shellInstaller(r.url);
    const unsized = await release(t, os, {serve:(res, bytes) => slowly(res, bytes, 0)});
    const [plain, dumb, narrow, open] = await Promise.all([
      run(t, ['sh', script], {tty:{}, env:{NO_COLOR:'1'}}), run(t, ['sh', script], {tty:{}, env:{TERM:'dumb'}}),
      run(t, ['sh', script], {tty:{cols:50}}), run(t, ['sh', shellInstaller(unsized.url)], {tty:{}})]);
    for (const out of [plain, dumb, narrow]) assert.equal(out.stdout, 'Downloading Context.dev...\r\nSETUP init from a terminal\r\n');
    assert.match(open.screen, /Downloading Context\.dev {2}0\.[1-9] MB.*✓ Downloaded and verified/s);
  });
}

function powershellInstaller(url, extra=[]) {
  const path = join(mkdtempSync(join(root, 'ps-')), 'install.ps1');
  const pairs = [[releases, url], ["-ne 'https'", "-ne 'http'"], ...extra];
  if (!windows) pairs.push(['& $exe init @args', 'chmod 700 $exe; & $exe init @args']);
  writeFileSync(path, rewrite(readFileSync('packaging/install.ps1', 'utf8'), pairs));
  return path;
}
for (const shell of powershells) {
  const file = script => [shell, '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', script];
  const lines = text => text.trim().split(/\r?\n/);

  test(shell + ' installs the compressed release and passes its arguments', async t => {
    const r = await release(t, 'windows');
    const out = await run(t, [...file(powershellInstaller(r.url)), '--client', 'codex']);
    assert.equal(out.code, 0, out.stderr);
    assert.deepEqual(lines(out.stdout), ['SETUP init --client codex']);
    assert.deepEqual(r.requests, ['/latest/download/checksums.txt', '/latest/download/' + r.name + '.gz']);
  });

  test(shell + ' runs through Invoke-Expression without changing the session', async t => {
    const r = await release(t, 'windows');
    const script = powershellInstaller(r.url);
    const out = await run(t, [shell, '-NoProfile', '-Command',
      `Get-Content -Raw '${script}' | Invoke-Expression; "$ErrorActionPreference $(Test-Path variable:manifest) $(Test-Path function:Save-Asset)"`]);
    assert.equal(out.code, 0, out.stderr);
    assert.deepEqual(lines(out.stdout), ['SETUP init', 'Continue False False']);
  });

  test(shell + ' uses the plain binary from an older release', async t => {
    const r = await release(t, 'windows', {compressed:false});
    const out = await run(t, file(powershellInstaller(r.url)), {env:{CONTEXT_DEV_VERSION:'v2.1.0'}});
    assert.equal(out.code, 0, out.stderr);
    assert.deepEqual(r.requests, ['/download/v2.1.0/checksums.txt', '/download/v2.1.0/' + r.name]);
  });

  test(shell + ' never runs a changed, missing or cut-off download', async t => {
    const changed = await release(t, 'windows', {change:(name, bytes) => name.endsWith('.gz') ? gzipSync('changed') : bytes});
    const swapped = await release(t, 'windows', {change:(name, bytes) => name === 'checksums.txt'
      ? Buffer.from(bytes.toString().replace(/^[a-f0-9]{64}/, '0'.repeat(64))) : bytes});
    const missing = await release(t, 'windows', {serve:res => res.writeHead(404, {'content-length':0}).end()});
    const cut = await release(t, 'windows', {serve:cutOff});
    const [a, b, c, d] = await Promise.all([changed, swapped, missing, cut].map(r => run(t, file(powershellInstaller(r.url)))));
    for (const out of [a, b]) assert.match(out.stderr, /Checksum mismatch\. Nothing installed\./);
    for (const out of [c, d]) assert.match(out.stderr, /Download failed\. Nothing installed\./);
    assert.match(c.stderr, /404/);
    for (const out of [a, b, c, d]) {
      assert.notEqual(out.code, 0);
      assert.doesNotMatch(out.stdout, /SETUP/);
    }
  });

  test(shell + ' fails when the server goes silent', async t => {
    for (const out of await Promise.all([silent, stalled].map(async serve => {
      const r = await release(t, 'windows', {serve});
      return run(t, file(powershellInstaller(r.url, [['$patience = 60', '$patience = 2']])));
    }))) {
      assert.notEqual(out.code, 0);
      assert.doesNotMatch(out.stdout, /SETUP/);
      assert.match(out.stderr, /Download failed\. Nothing installed\. No data arrived for 2 seconds\./);
    }
  });

  test(shell + ' stops a stalled download on Ctrl-C', {skip:windows && 'needs a Unix pseudo-terminal'}, async t => {
    const body = await release(t, 'windows', {serve:stalled});
    const headers = await release(t, 'windows', {serve:silent});
    const started = Date.now();
    const runs = await Promise.all([run(t, file(powershellInstaller(body.url)), {tty:{stop:' MB'}}),
      run(t, file(powershellInstaller(headers.url)), {tty:{stop:'0%'}})]);
    assert.ok(Date.now() - started < 20_000, 'Ctrl-C did not stop the download');
    for (const out of runs) {
      assert.match(out.screen, /Cancelled\. Nothing installed\./);
      assert.doesNotMatch(out.screen, /SETUP/);
    }
  });

  test(shell + ' shows progress in a console', {skip:windows && 'needs a Unix pseudo-terminal'}, async t => {
    const r = await release(t, 'windows', {serve:slowly});
    const out = await run(t, file(powershellInstaller(r.url)), {tty:{}});
    assert.equal(out.code, 0, out.stdout);
    assert.ok(new Set(Array.from(out.screen.matchAll(/(\d+)%/g), m => m[1])).size > 3, out.screen);
    assert.match(out.screen, /█+░+.*✓ Downloaded and verified \(\d\.\d MB\)\r?\n.*SETUP init from a terminal/s);
  });
}
