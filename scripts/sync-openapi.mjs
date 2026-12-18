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
const operations = {
  search: ['post','/search'], scrape: ['post','/web/scrape'], enrich: ['post','/people/enrich'],
  usage: ['get','/org/usage'], history: ['get','/org/usage/history']
};
const refs = new Set();
function project(value, names = false) {
  if (Array.isArray(value)) return value.map(item => project(item));
  if (!value || typeof value !== 'object') return value;
  if (!names && value.$ref) {
    if (!/^#\/components\/schemas\/[\w.-]+$/.test(value.$ref)) throw Error('Unsupported reference ' + value.$ref);
    refs.add(value.$ref.split('/').pop());
  }
  return Object.fromEntries(Object.entries(value)
    .filter(([name]) => names || !['example','examples','x-stainless-variantName'].includes(name))
    .map(([k,v]) => [k,project(v, !names && ['properties','patternProperties','$defs'].includes(k))]));
}
const result = {operations:{}, components:{ schemas:{} }};
for (const [name,[method,path]] of Object.entries(operations)) {
  const op = spec.paths[path][method];
  const params = op.parameters ?? [];
  if (method === 'get' && params.some(p => p.in !== 'query' || !p.name || !p.schema || (p.style && p.style !== 'form'))) {
    throw Error('Review new parameter serialization for ' + path);
  }
  const request = method === 'post' ? op.requestBody.content['application/json'].schema : {
    type:'object', additionalProperties:false,
    properties:Object.fromEntries(params.map(p=>[p.name,p.schema])),
    required:params.filter(p=>p.required).map(p=>p.name)
  };
  result.operations[name] = {method:method.toUpperCase(),path, request:project(request),
    response:project(op.responses['200'].content['application/json'].schema)};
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
