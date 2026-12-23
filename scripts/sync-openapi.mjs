// Public inputs only. Never generate CLI code or infer new endpoints from the spec.
import { readFile, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
const source = process.argv[2];
const spec = source ? JSON.parse(await readFile(source,'utf8')) : await (async () => {
  const response = await fetch('https://docs.context.dev/openapi.json', {signal: AbortSignal.timeout(30000), redirect:'error'});
  if (!response.ok) throw Error('Cannot load public spec, HTTP ' + response.status);
  return response.json();
})();
if (!spec.openapi?.startsWith('3.1.')) throw Error('Expected OpenAPI 3.1');
const operations = JSON.parse(await readFile(new URL('../internal/cli/routes.json',import.meta.url),'utf8'));
const refs = new Set();
function project(value, names = false) {
  if (Array.isArray(value)) return value.map(item => project(item));
  if (!value || typeof value !== 'object') return value;
  if (!names && (value.$id || value.$dynamicRef || value.$recursiveRef)) throw Error('Review schema reference scope');
  if (!names && value.$ref) {
    if (!/^#\/components\/schemas\/[\w.-]+$/.test(value.$ref)) throw Error('Unsupported reference ' + value.$ref);
    refs.add(value.$ref.split('/').pop());
  }
  return Object.fromEntries(Object.entries(value)
    .filter(([name]) => names || !['example','examples','x-stainless-variantName'].includes(name))
    .map(([k,v]) => [k,project(v, !names && ['properties','patternProperties','$defs'].includes(k))]));
}
const result = {operations:{}, components:{ schemas:{} }};
function parameterSchema(params) {
  return {
    type:'object', additionalProperties:false,
    properties:Object.fromEntries(params.map(p=>[p.name,p.schema])),
    required:params.filter(p=>p.required).map(p=>p.name)
  };
}
function parameter(p) {
  if (!p.$ref) return p;
  if (!/^#\/components\/parameters\/[\w.-]+$/.test(p.$ref)) throw Error('Unsupported parameter reference');
  return spec.components.parameters[p.$ref.split('/').pop()];
}
for (const [name,{method,path}] of Object.entries(operations)) {
  const item = spec.paths[path];
  const op = item?.[method.toLowerCase()];
  if (!op || op.deprecated) throw Error('Review missing or deprecated operation '+name);
  const params = [...(item.parameters ?? []), ...(op.parameters ?? [])].map(parameter);
  const ids = params.filter(p=>p.in==='path');
  const query = params.filter(p=>p.in==='query');
  const headers = params.filter(p=>p.in==='header' && ['batchSubmit','webhookRetry'].includes(name) &&
    p.name==='Idempotency-Key' && !p.required && p.schema?.type==='string');
  // The body is the raw file. Every option travels in the query string.
  const upload = name==='parse';
  const pathKeys = [...path.matchAll(/\{(\w+)\}/g)].map(m=>m[1]);
  if (ids.length!==pathKeys.length || pathKeys.some(k=>!ids.some(p=>p.name===k && p.required && (!p.style||p.style==='simple'))) ||
      new Set(params.map(p=>p.name)).size!==params.length || params.some(p=>!p.name || !p.schema) ||
      params.length!==ids.length+query.length+headers.length || (method!=='GET'&&!upload&&query.length) ||
      query.some(p=>p.style && p.style!=='form' && !(name==='map' && ['customProxy','timeoutOpts'].includes(p.name) && p.style==='deepObject'))) {
    throw Error('Review new parameter serialization for ' + path);
  }
  const body = op.requestBody?.content?.['application/json']?.schema;
  if (upload ? body || !op.requestBody?.content?.['application/octet-stream'] : op.requestBody && (!body || method==='GET' || method==='DELETE')) throw Error('Review new request body for '+path);
  const successes = Object.keys(op.responses).filter(status=>/^2\d\d$/.test(status))
    .map(status=>op.responses[status]?.content?.['application/json']?.schema);
  if (!successes.length || successes.some(schema=>!schema)) throw Error('Review success response for '+path);
  const shapes = [...new Map(successes.map(schema=>[JSON.stringify(schema),schema])).values()];
  const response = shapes.length === 1 ? shapes[0] : {anyOf:shapes};
  result.operations[name] = {method,path, ...(ids.length?{path_params:project(parameterSchema(ids))}:{}),
    ...(headers.length?{headers:project(parameterSchema(headers))}:{}),
    request:project(body ?? parameterSchema(query)),response:project(response)};
}
const definitions = new Map();
for (const name of refs) {
  const schema = spec.components.schemas[name];
  if (!schema) throw Error('Missing schema ' + name);
  definitions.set(name, project(schema));
}
result.components.schemas = Object.fromEntries([...definitions].sort(([a],[b])=>a<b?-1:a>b?1:0));
const target = fileURLToPath(new URL('../internal/cli/contract.json',import.meta.url));
await writeFile(target, JSON.stringify(result,null,2)+'\n');
console.log('Updated ' + Object.keys(operations).length + ' operations and ' + refs.size + ' referenced schemas');
