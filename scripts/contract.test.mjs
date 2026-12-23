import assert from 'node:assert/strict';
import {test} from 'node:test';
import {execFileSync} from 'node:child_process';
import {mkdtempSync, mkdirSync, writeFileSync, readFileSync, copyFileSync, cpSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';

test('new parameters flow into validation without modifying CLI source or allowing other routes', t => {
  const root=mkdtempSync(join(tmpdir(),'context-contract-'));
  t.after(()=>rmSync(root,{recursive:true,force:true}));
  mkdirSync(join(root,'scripts'));
  mkdirSync(join(root,'internal/cli'),{recursive:true});
  const cliFile=join(root,'internal/cli/app.go');
  const routes = {search:{method:'POST',path:'/search'}, usage:{method:'GET',path:'/org/usage'}};
  writeFileSync(join(root,'internal/cli/routes.json'),JSON.stringify(routes));
  writeFileSync(cliFile,'independently maintained');
  const script=join(root,'scripts/sync-openapi.mjs');
  copyFileSync('scripts/sync-openapi.mjs',script);
  const input=join(root,'openapi.json');
  const target=join(root,'internal/cli/contract.json');
  const schemas={Test:{type:'object',properties:{added:{type:'string'},examples:{type:'array'}}},Unrelated:{type:'boolean'}};
  const paths={};
  const body={content:{'application/json':{schema:{$ref:'#/components/schemas/Test'}}}};
  for(const path of ['/search','/web/scrape','/people/enrich','/org/usage','/org/usage/history','/brand']){
    const method=path.startsWith('/org')?'get':'post';
    paths[path]={[method]:{...(method==='post'?{requestBody:body}:{}),responses:{200:body}}};
  }
  const sync=()=>{
    writeFileSync(input,JSON.stringify({openapi:'3.1.0',paths,components:{schemas}}));
    execFileSync(process.execPath,[script,input],{stdio:'pipe'});
    return readFileSync(target,'utf8');
  };
  const output=sync();
  assert.equal(output,sync());
  const result=JSON.parse(output);
  assert.deepEqual(Object.keys(result.operations),['search','usage']);
  assert.deepEqual(result.components.schemas,{Test:schemas.Test});
  const receipt = {type:'object',required:['swarm']};
  paths['/search'].post.responses[208] = {content:{'application/json':{schema:receipt}}};
  assert.deepEqual(JSON.parse(sync()).operations.search.response.anyOf, [{$ref:'#/components/schemas/Test'},receipt]);
  delete paths['/search'].post.responses[208];
  schemas.Test.properties.more={type:'integer',minimum:1};
  assert.notEqual(output,sync());
  paths['/org/usage'].get.parameters=[{in:'header',name:'token',schema:{type:'string'}}];
  assert.throws(sync,/Review new parameter serialization/);
  delete paths['/org/usage'].get.parameters;
  schemas.Test.properties.more={$ref:'https://example.com/unsafe'};
  assert.throws(sync,/Unsupported reference/);
  assert.equal(readFileSync(cliFile,'utf8'),'independently maintained');
});

// Reconstruct only public wire shapes. This test runs against a disposable
// copy of the real binary and needs neither a live server nor a credential.
test('a contract-only PR enables new body and query fields in the compiled CLI', t => {
  const root = mkdtempSync(join(tmpdir(), 'context-sync-'));
  t.after(() => rmSync(root, {recursive: true, force: true}));
  for (const name of ['go.mod', 'go.sum', 'cmd', 'internal', 'skills']) {
    cpSync(name, join(root, name), {recursive: true});
  }
  mkdirSync(join(root, 'scripts'));
  copyFileSync('scripts/sync-openapi.mjs', join(root, 'scripts/sync-openapi.mjs'));
  const target = join(root, 'internal/cli/contract.json');
  const before = readFileSync(target, 'utf8');
  const {operations, components} = JSON.parse(before);
  const paths = {};
  const body = schema => ({content: {'application/json': {schema}}});
  const params = (spec, kind) => Object.entries(spec?.properties ?? {}).map(([name, schema]) => ({
    name, in: kind, schema, required: spec.required.includes(name)
  }));
  for (const {method, path, request, response, path_params, headers} of Object.values(operations)) {
    const op = {responses: {200: body(response)}, parameters: [...params(path_params,'path'), ...params(headers,'header')]};
    if (method === 'GET' || path === '/parse') op.parameters.push(...params(request,'query'));
    if (path === '/parse') op.requestBody = {content: {'application/octet-stream': {schema: {type: 'string', format: 'binary'}}}};
    else if (method === 'POST' || method === 'PATCH') op.requestBody = body(request);
    (paths[path] ??= {})[method.toLowerCase()] = op;
  }
  const sync = () => {
    writeFileSync(join(root, 'openapi.json'), JSON.stringify({openapi: '3.1.0', paths, components}));
    execFileSync(process.execPath, ['scripts/sync-openapi.mjs', 'openapi.json'], {cwd: root});
  };
  sync();
  assert.equal(readFileSync(target, 'utf8'), before);
  const bin = join(root, process.platform === 'win32' ? 'cli.exe' : 'cli');
  const build = () => execFileSync('go', ['build', '-o', bin, './cmd/context-dev'], {cwd: root});
  const run = (...args) => execFileSync(bin, args, {cwd: root, encoding: 'utf8', stdio: 'pipe'});
  const preview = (...args) => JSON.parse(run(...args, '--agent', '--dry-run'));
  const search = ['search', 'robots', '--limit', '3', '--params', '{"newOption":7}'];
  const usage = ['usage', '--params', '{"newFilter":true}'];
  build();
  const help = run('help', '--all');
  for (const args of [search, usage]) assert.throws(() => preview(...args), {status: 2});
  operations.search.request.properties.newOption = {type: 'integer', minimum: 1};
  paths['/org/usage'].get.parameters.push({name:'newFilter', in:'query', schema:{type:'boolean'}});
  paths['/new-standalone'] = paths['/search'];
  sync();
  build();
  const result = preview(...search);
  assert.equal(result.params.newOption, 7);
  assert.equal(result.params.limit, 3);
  assert.equal(result.anonymous_allowed, false);
  assert.equal(preview(...usage).params.newFilter, true);
  assert.throws(() => preview('search', 'robots', '--params', '{"newOption":0}'), {status: 2});
  assert.equal(run('help', '--all'), help);
  assert.throws(() => preview('new-standalone'), {status: 2});
});
