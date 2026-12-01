const { JSDOM } = require('jsdom');
const fs = require('fs');
const dir = require('path').join(__dirname, '..', 'docs') + '/';
const html = fs.readFileSync(dir + 'index.html', 'utf8');
const dom = new JSDOM(html, { runScripts: 'outside-only', url: 'https://example.test/#' });
const { window } = dom;
window.scrollTo = () => {};
window.eval(fs.readFileSync(dir + 'datos.js', 'utf8'));
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
window.eval(scripts[scripts.length - 1]);
const doc = window.document;
const datos = JSON.parse(fs.readFileSync(dir + 'datos.json', 'utf8'));
const N = datos.queries.length;
const first = datos.queries.find(q => (q.series || []).length > 1) || datos.queries[0];
const assert = (c, m) => { if (!c) { console.error('FAIL:', m); process.exit(1); } console.log('ok:', m); };

assert(doc.querySelectorAll('.card').length === N, `list renders ${N} cards`);
assert(doc.getElementById('count').textContent === `${N} consultas`, 'count in header');
assert(doc.querySelector('.card .figure').textContent.trim().length > 0, 'summary shown');

const q = doc.getElementById('q'); q.value = 'zzz'; q.dispatchEvent(new window.Event('input'));
assert(doc.querySelector('.empty') && doc.querySelector('.empty').textContent === 'Sin resultados.', 'search filters out');
const q2 = doc.getElementById('q'); q2.value = 'VIVIENDA'; q2.dispatchEvent(new window.Event('input'));
assert(doc.querySelectorAll('.card').length === datos.queries.filter(q => q.tags.includes('vivienda')).length, 'search is case/accent insensitive');

const q3 = doc.getElementById('q'); q3.value = ''; q3.dispatchEvent(new window.Event('input'));
const tag = first.tags[0];
doc.querySelector(`.chip[data-tag="${tag}"]`).click();
assert(doc.querySelector('.chip.on').dataset.tag === tag && doc.querySelectorAll('.card').length === datos.queries.filter(q => q.tags.includes(tag)).length, 'tag filter');

window.location.hash = '#c-' + first.id;
window.dispatchEvent(new window.Event('hashchange'));
assert(doc.querySelector('article h1').textContent === first.title, 'detail renders');
assert(doc.querySelector('svg.series'), 'sparkline drawn from series');
assert(doc.querySelectorAll('article table tr').length === 2 + Object.keys(first.params).length, 'params table: op, table + params');
assert(doc.querySelector('.callout.warning') && doc.querySelector('.callout.note'), 'callouts rendered');
assert(doc.querySelectorAll('article ol li').length >= 3, 'ordered list rendered');
assert(doc.querySelector('article a[href^="https://www.ine.es"]'), 'official link present');
assert(doc.getElementById('call').textContent.includes('tabla: ' + first.table), 'copy block built');

window.location.hash = '#c-nope'; window.dispatchEvent(new window.Event('hashchange'));
assert(doc.querySelector('.empty').textContent.includes('no encontrada'), 'unknown id handled');
console.log('ALL OK');
