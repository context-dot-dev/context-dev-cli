// Exercise actual npm resolution and npx on a private loopback registry. No publishing or account required.
import assert from 'node:assert/strict';
import {execFile} from 'node:child_process';
import {createHash} from 'node:crypto';
import {createServer} from 'node:http';
import {mkdtempSync,readFileSync,readdirSync,rmSync,mkdirSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {dirname,join,resolve} from 'node:path';
import {promisify} from 'node:util';
import {setTimeout as delay} from 'node:timers/promises';
const exec=promisify(execFile);
const version=process.argv[2]?.replace(/^v/,'');
const dir=resolve('dist',version,'npm');
const home=mkdtempSync(join(tmpdir(),'context cli test '));
const files=new Map();
const manifests=new Map();
const registry=createServer((req,res)=>{
 const path=decodeURIComponent(req.url.split('?')[0]).slice(1);
 if(files.has(path))return res.end(files.get(path));
 if(!manifests.has(path)){res.writeHead(404);return res.end('{}')}
 const pkg=manifests.get(path);
 res.setHeader('Content-Type','application/json');
 res.end(JSON.stringify({name:pkg.name,'dist-tags':{latest:version},versions:{[version]:pkg}}));
});
await new Promise(resolve=>registry.listen(0,'127.0.0.1',resolve));
try{
 const base='http://127.0.0.1:'+registry.address().port+'/';
 for(const file of readdirSync(dir).filter(f=>f.endsWith('.tgz'))){
  const archive=join(dir,file);
  const {stdout}=await exec('tar',['-xOf',archive,'package/package.json']);
  const pkg=JSON.parse(stdout);
  assert.equal(pkg.version,version);
  assert(!pkg.scripts);
  const bytes=readFileSync(archive);
  files.set(file,bytes);
  manifests.set(pkg.name,{...pkg,dist:{tarball:base+file,integrity:'sha512-'+createHash('sha512').update(bytes).digest('base64')}});
 }
 const cache=join(home,'npm-cache');
 const env={...process.env,HOME:home,USERPROFILE:home,APPDATA:home,XDG_CONFIG_HOME:home,
  CONTEXT_DEV_API_KEY:'',CONTEXT_DEV_BASE_URL:'',CODEX_HOME:join(home,'.codex'),CLAUDE_CONFIG_DIR:join(home,'.claude'),
  npm_config_registry:base,npm_config_cache:cache,npm_config_userconfig:join(home,'.npmrc'),npm_config_ignore_scripts:'true',npm_config_audit:'false',npm_config_update_notifier:'false'};
 const cwd=join(home,'project');mkdirSync(cwd);
 const options={env,cwd,timeout:60000};
 const npx=(...args)=>process.platform==='win32'
  ? exec(process.execPath,[resolve(dirname(process.execPath),'node_modules/npm/bin/npx-cli.js'),'-y','@context-dot-dev/cli@latest',...args],options)
  : exec('npx',['-y','@context-dot-dev/cli@latest',...args],options);
 const {stdout}=await npx('search','two words & symbols','--agent','--dry-run');
 assert.equal(JSON.parse(stdout).params.query,'two words & symbols');
 await assert.rejects(npx('search','query','--bad-flag','--agent'),e=>e.code===2&&JSON.parse(e.stderr).error.code==='INVALID_INPUT');
 await npx('init','--client','codex,claude-code','--offline','--yes');
 const native=join(home,'.local','bin',process.platform==='win32'?'context-dev.exe':'context-dev');
 assert(existsSync(native));
 rmSync(cache,{recursive:true});
 assert.equal((await exec(native,['version'],options)).stdout.trim(),'context-dev '+version);
 assert(existsSync(join(home,'.codex','AGENTS.md')));
 await exec(native,['setup','undo','--yes'],options);
 assert(!existsSync(join(home,'.codex','AGENTS.md')));
 await exec(native,['uninstall','--dry-run'],options);
 assert(existsSync(native));
 await exec(native,['uninstall','--yes'],options);
 assert(!existsSync(native));
 if (process.platform==='win32') {
  const leftovers=()=>readdirSync(dirname(native)).filter(n=>n.startsWith('.context-dev-old-'));
  for(let i=0;i<100 && leftovers().length;i++) await delay(200);
  assert.deepEqual(leftovers(),[]);
 }
 console.log('Verified npm resolution, argv, exits, installation, cache removal, native version, undo and uninstall.');
}finally{
 registry.close();
 rmSync(home,{recursive:true,force:true});
}
