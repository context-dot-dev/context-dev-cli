import assert from 'node:assert/strict';
import {test} from 'node:test';
import {execFileSync} from 'node:child_process';
import {mkdtempSync, mkdirSync, writeFileSync, readFileSync, copyFileSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';

test('new parameters flow into validation without modifying CLI source or allowing other routes', t => {
  const root=mkdtempSync(join(tmpdir(),'context-contract-'));
  t.after(()=>rmSync(root,{recursive:true,force:true}));
  mkdirSync(join(root,'scripts'));
  mkdirSync(join(root,'internal/cli'),{recursive:true});
  const cliFile=join(root,'internal/cli/app.go');
  writeFileSync(cliFile,'independently maintained');
  const script=join(root,'scripts/sync-openapi.mjs');
  copyFileSync('scripts/sync-openapi.mjs',script);
  const input=join(root,'openapi.json');
  const target=join(root,'internal/cli/contract.json');
  const schemas={Test:{type:'object',properties:{added:{type:'string'}}},Unrelated:{type:'boolean'}};
  const paths={};
  const body={content:{'application/json':{schema:{$ref:'#/components/schemas/Test'}}}};
  for(const path of ['/search','/web/scrape','/people/enrich','/org/usage','/org/usage/history','/brand']){
    const method=path.startsWith('/org')?'get':'post';
    paths[path]={[method]:{requestBody:body,responses:{200:body}}};
  }
  const sync=()=>{
    writeFileSync(input,JSON.stringify({openapi:'3.1.0',paths,components:{schemas}}));
    execFileSync(process.execPath,[script,input],{stdio:'pipe'});
    return readFileSync(target,'utf8');
  };
  const output=sync();
  assert.equal(output,sync());
  const result=JSON.parse(output);
  assert.deepEqual(Object.keys(result.operations),['search','scrape','enrich','usage','history']);
  assert.deepEqual(result.components.schemas,{Test:schemas.Test});
  schemas.Test.properties.more={type:'integer',minimum:1};
  assert.notEqual(output,sync());
  schemas.Test.properties.more={$ref:'https://example.com/unsafe'};
  assert.throws(sync,/Unsupported reference/);
  assert.equal(readFileSync(cliFile,'utf8'),'independently maintained');
});
