#!/usr/bin/env node
'use strict';
const {spawnSync} = require('node:child_process');
const {createHash} = require('node:crypto');
const {readFileSync} = require('node:fs');
const path = require('node:path');
const pkg = require('./package.json');

const name = '@context-dot-dev/cli-' + process.platform + '-' + process.arch;
const exe = process.platform === 'win32' ? 'context-dev.exe' : 'context-dev';
try {
  if (!pkg.optionalDependencies[name]) throw Error('Unsupported platform ' + process.platform + '/' + process.arch);
  const manifest = require.resolve(name + '/package.json');
  const bin = path.join(path.dirname(manifest), 'bin', exe);
  if (require(manifest).version !== pkg.version ||
      createHash('sha256').update(readFileSync(bin)).digest('hex') !== pkg.nativeHashes[name]) {
    throw Error('Native CLI version or digest mismatch. Reinstall the package.');
  }
  const child = spawnSync(bin, process.argv.slice(2), {stdio:'inherit', windowsHide:true, env:{...process.env,CONTEXT_DEV_LAUNCHER:__filename}});
  if (child.error) throw child.error;
  process.exitCode = child.status ?? (child.signal === 'SIGINT' ? 130 : 1);
} catch (error) {
  const message = error.code === 'MODULE_NOT_FOUND'
    ? 'Missing ' + name + '. Reinstall with npm --include=optional or download the native release.'
    : error.message;
  if (process.argv.some(a => ['--agent','--json','--jsonl'].includes(a))) {
    console.error(JSON.stringify({version:1,error:{code:'LAUNCH_FAILED',message}}));
  } else console.error('context-dev: ' + message);
  process.exitCode = 1;
}
