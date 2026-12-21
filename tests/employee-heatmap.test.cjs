const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

class Element {
  constructor(tag = 'div') { this.tag = tag; this.children = []; this.attributes = {}; this.listeners = {}; this.value = ''; }
  append(...children) { this.children.push(...children); }
  replaceChildren(...children) { this.children = children; }
  setAttribute(key, value) { this.attributes[key] = value; }
  addEventListener(key, fn) { this.listeners[key] = fn; }
}
function render(records) {
  const canvas = new Element(), search = new Element('input'), count = new Element(), info = new Element();
  const controls = { '[data-chart-canvas]': canvas, '[data-heatmap-search]': search, '[data-heatmap-count]': count, '[data-chart-info]': info };
  const chart = { querySelector: selector => controls[selector], querySelectorAll: () => records };
  const source = fs.readFileSync(path.join(__dirname, '../web/static/js/app.js'), 'utf8');
  const start = source.indexOf('document.querySelectorAll("[data-employee-chart]").forEach(chart => {');
  const end = source.indexOf('document.querySelectorAll("[data-employee-chart]").forEach(panel=>{', start);
  assert.ok(start >= 0 && end > start);
  vm.runInNewContext(source.slice(start, end), { document: { querySelectorAll: () => [chart], createElement: tag => new Element(tag) } });
  return { canvas, search, count, info, table: () => canvas.children[0] };
}
const question = (id, score = '5', text = `Question ${id}`, aspect = 'Layanan') => ({ dataset: { criterion: String(id), score, question: text, aspect } });
const record = (id, month, questions) => ({ dataset: { id: String(id), month: String(month), date: `2026-12-${id < 10 ? '0' : ''}${id}`, period: 'Bulan 1-6' }, querySelectorAll: () => questions });

test('all questions scored five remain individually visible', () => {
  const result = render([record(1, 3, Array.from({ length: 10 }, (_, i) => question(i + 1)))]);
  const rows = result.table().children[2].children;
  assert.equal(rows.length, 10);
  assert.equal(result.count.textContent, '10 dari 10 soal');
  rows.forEach((row, index) => {
    assert.equal(row.children[0].children[1].textContent, `${index + 1}. Question ${index + 1}`);
    const score = row.children[1].children[0];
    assert.equal(score.textContent, '5');
    assert.equal(score.className, 'heatmap-score heatmap-score-5');
    score.listeners.click();
    assert.match(result.info.textContent, new RegExp(`Question ${index + 1} — Bulan 3: nilai 5`));
  });
});

test('separate same-month assessments, revised questions and missing scores', () => {
  const result = render([
    record(2, 2, [question(1, '4', 'Revised wording')]),
    record(1, 2, [question(1, '5', 'Original wording'), question(2, '', 'Another question'), question(3, 'bad')]),
  ]);
  const table = result.table(), header = table.children[1].children[0];
  assert.equal(header.children.length, 3);
  assert.equal(header.children[1].children[1].textContent, '2026-12-01');
  assert.equal(header.children[2].children[1].textContent, '2026-12-02');
  const rows = table.children[2].children;
  assert.equal(rows.length, 4);
  assert.equal(rows[0].children[1].children[0].textContent, '5');
  assert.equal(rows[0].children[2].children[0].textContent, '—');
  assert.equal(rows[1].children[1].children[0].title, 'Nilai belum diisi');
  assert.equal(rows[2].children[1].children[0].className, 'heatmap-score heatmap-missing');
  assert.equal(rows[3].children[2].children[0].textContent, '4');
  result.search.value = 'REVISED'; result.search.listeners.input();
  assert.equal(result.table().children[2].children.length, 1);
  assert.equal(result.count.textContent, '1 dari 4 soal');
  result.search.value = 'unknown'; result.search.listeners.input();
  assert.equal(result.canvas.children[0].textContent, 'Tidak ada pertanyaan yang sesuai.');
});
