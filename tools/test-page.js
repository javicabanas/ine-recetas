const { JSDOM } = require('jsdom');
const fs = require('fs');
const dir = require('path').join(__dirname, '..', 'docs') + '/';
const html = fs.readFileSync(dir + 'index.html', 'utf8');
const dom = new JSDOM(html, { runScripts: 'outside-only', url: 'https://example.test/#' });
const { window } = dom;
window.scrollTo = () => {};
window.eval(fs.readFileSync(dir + 'datos.js', 'utf8'));
window.eval(html.match(/<script>([\s\S]*)<\/script>/)[1]);
const doc = window.document;
const assert = (c, m) => { if (!c) { console.error('FAIL:', m); process.exit(1); } console.log('ok:', m); };

assert(doc.querySelectorAll('.card').length === 1, 'list renders 1 card');
assert(doc.getElementById('count').textContent === '1 consultas', 'count in header');
assert(doc.querySelector('.card .figure').textContent.includes('EJEMPLO'), 'summary shown');

const q = doc.getElementById('q'); q.value = 'zzz'; q.dispatchEvent(new window.Event('input'));
assert(doc.querySelector('.empty') && doc.querySelector('.empty').textContent === 'Sin resultados.', 'search filters out');
const q2 = doc.getElementById('q'); q2.value = 'VIVIENDA'; q2.dispatchEvent(new window.Event('input'));
assert(doc.querySelectorAll('.card').length === 1, 'search is case/accent insensitive');

doc.querySelector('.chip[data-tag="precios"]').click();
assert(doc.querySelector('.chip.on').dataset.tag === 'precios' && doc.querySelectorAll('.card').length === 1, 'tag filter');

window.location.hash = '#c-ipv-barcelona';
window.dispatchEvent(new window.Event('hashchange'));
assert(doc.querySelector('article h1').textContent.startsWith('Precio de la vivienda'), 'detail renders');
assert(doc.querySelector('svg.series'), 'sparkline drawn from series');
assert(doc.querySelectorAll('article table tr').length === 6, 'params table: op, table + 4 params');
assert(doc.querySelector('.callout.warning') && doc.querySelector('.callout.note'), 'callouts rendered');
assert(doc.querySelectorAll('article ol li').length === 3, 'ordered list rendered');
assert(doc.querySelector('article a[href^="https://www.ine.es"]'), 'official link present');
assert(doc.getElementById('call').textContent.includes('tabla: 25171'), 'copy block built');

window.location.hash = '#c-nope'; window.dispatchEvent(new window.Event('hashchange'));
assert(doc.querySelector('.empty').textContent.includes('no encontrada'), 'unknown id handled');
console.log('ALL OK');
