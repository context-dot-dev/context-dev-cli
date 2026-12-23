// Build native releases and npm tarballs from the same bytes. No installer scripts run on npm install.
import {createHash} from 'node:crypto';
import {execFileSync} from 'node:child_process';
import {chmodSync, copyFileSync, mkdirSync, readFileSync, writeFileSync} from 'node:fs';
import {dirname, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import {gzipSync} from 'node:zlib';

process.chdir(resolve(dirname(fileURLToPath(import.meta.url)), '..'));
const version = process.argv[2]?.replace(/^v/,'');
if (!/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-rc\.[1-9]\d*)?$/.test(version)) throw Error('Expected a version like 2.0.0 or 2.0.0-rc.1');
const local = process.argv.includes('--local');
const appID = process.env.CONTEXT_DEV_OAUTH_CLIENT_ID || '';
if ((!local || appID) && !/^ctxt_app_[a-zA-Z0-9_-]{43}$/.test(appID)) throw Error('Supply the public Context OAuth client ID');
const out = resolve('dist',version);
const bin = resolve(out,'release');
const packs = resolve(out,'npm');
mkdirSync(out,{recursive:true});
mkdirSync(bin);
mkdirSync(packs);
const repo='context-dot-dev/context-dev-cli';
const base = {
  version, description:'Search, scrape and enrich with Context.dev from your shell or coding agent',
  license:'MIT', repository:{type:'git',url:'git+https://github.com/'+repo+'.git'},
  homepage:'https://www.context.dev/cli',publishConfig:{access:'public'}
};
function pack(folder,extra){
  copyFileSync('LICENSE',resolve(folder,'LICENSE'));
  writeFileSync(resolve(folder,'package.json'),JSON.stringify({...base,...extra},null,2)+'\n');
  const args=['pack','--silent','--ignore-scripts','--pack-destination',packs];
  // Avoid invoking npm.cmd through a shell on Windows. Node's distribution includes npm-cli.js.
  if (process.platform==='win32') {
    args.unshift(resolve(dirname(process.execPath),'node_modules/npm/bin/npm-cli.js'));
    execFileSync(process.execPath,args,{cwd:folder,stdio:'inherit'});
  } else {
    execFileSync('npm',args,{cwd:folder,stdio:'inherit'});
  }
}
const name='@context-dot-dev/cli';
const nativeHashes={},optionalDependencies={},checksums=[];
const formula=[];
for (const os of ['darwin','linux','win32']){
  for (const arch of ['arm64','x64']){
    if(local && (os!==process.platform || arch!==process.arch))continue;
    const goos=os==='win32'?'windows':os, goarch=arch==='x64'?'amd64':arch;
    const suffix=os==='win32'?'.exe':'';
    const file='context-dev-'+goos+'-'+goarch+suffix;
    const target=resolve(bin,file);
    const flags='-s -w -X main.version='+version+(appID?' -X main.oauthClientID='+appID:'');
    execFileSync('go',['build','-mod=readonly','-trimpath','-ldflags',flags,'-o',target,'./cmd/context-dev'],{
      env:{...process.env,CGO_ENABLED:'0',GOOS:goos,GOARCH:goarch},stdio:'inherit'
    });
    const bytes=readFileSync(target);
    const hash=createHash('sha256').update(bytes).digest('hex');
    // The installers download the smaller .gz. Updates and Homebrew use the plain binary.
    const compressed=gzipSync(bytes,{level:9});
    writeFileSync(target+'.gz',compressed);
    checksums.push(hash+'  '+file,createHash('sha256').update(compressed).digest('hex')+'  '+file+'.gz');
    const platform=name+'-'+os+'-'+arch;
    nativeHashes[platform]=hash;optionalDependencies[platform]=version;
    const folder=resolve(out,os+'-'+arch);
    mkdirSync(resolve(folder,'bin'),{recursive:true});
    const executable=resolve(folder,'bin/context-dev'+suffix);
    copyFileSync(target,executable);chmodSync(executable,0o755);
    pack(folder,{name:platform,os:[os],cpu:[arch],files:['bin']});
    if (os!=='win32')formula.push([
      '  on_'+(os==='darwin'?'macos':'linux')+' do',
      '    on_'+(arch==='arm64'?'arm':'intel')+' do',
      '      url "https://github.com/'+repo+'/releases/download/v'+version+'/'+file+'", using: :nounzip',
      '      sha256 "'+hash+'"','    end','  end'].join('\n'));
  }
}
if(checksums.length===0)throw Error('Unsupported host for --local');
const folder=resolve(out,'cli');
mkdirSync(folder);
copyFileSync('packaging/launcher.cjs',resolve(folder,'launcher.cjs'));
chmodSync(resolve(folder,'launcher.cjs'),0o755);
copyFileSync('README.md',resolve(folder,'README.md'));
pack(folder,{name,engines:{node:'>=20'},bin:{'context-dev':'launcher.cjs'},files:['launcher.cjs'],optionalDependencies,nativeHashes});
writeFileSync(resolve(bin,'checksums.txt'),checksums.join('\n')+'\n');
if(!local){
  writeFileSync(resolve(bin,'context-dev.rb'),[
   'class ContextDev < Formula','  desc "Search and read the public web with Context.dev"',
   '  homepage "https://www.context.dev/cli"','  version "'+version+'"','  license "'+base.license+'"',
   ...formula,'','  def install','    bin.install Dir["context-dev-*"].fetch(0) => "context-dev"','  end',
   '','  test do','    assert_match version.to_s, shell_output("#{bin}/context-dev version")','  end','end',''
  ].join('\n'));
}
console.log('Artifacts in '+out);
