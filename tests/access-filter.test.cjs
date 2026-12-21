const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

for (const defaultShowAll of [false, true]) {
test(`nested HRD filters resolve table/filter/pagination (show all: ${defaultShowAll})`, () => {
  const element = () => ({
    value: '', textContent: '', options: [{ value: '' }], dataset: {}, listeners: {}, children: [],
    classList: { hidden: false, toggle(_, value) { this.hidden = value; } },
    querySelector() { return null; }, matches() { return false; },
    addEventListener(name, fn) { this.listeners[name] = fn; },
    add(option) { this.options.push(option); }, setAttribute() {}, getAttribute() { return null; },
    append(...items) { this.children.push(...items); }, replaceChildren() { this.children = []; },
    insertAdjacentElement() {},
  });
  const controls = Object.fromEntries(['search','guard','store','extra','status','company','role','count','reset'].map(key => [key, element()]));
  const showAll = element();
  const rows = Array.from({ length: 30 }, (_, i) => ({ ...element(), dataset: {
    filterSearch: `Staff ${i}`, filterGuard: i % 2 ? 'Kasir' : 'Security',
    filterCompany: String(i % 3), filterStore: i < 10 ? 'MK-1' : 'MK-2',
    filterStatus: i % 2 ? 'final' : 'unreviewed', filterExtra: i % 2 ? 'Dengan pelanggaran' : 'Tanpa temuan tercatat',
    filterRole: i === 0 ? 'supervisor, hrd' : i === 2 ? 'supervisor-assistant' : i % 2 ? 'manager' : 'supervisor',
  } }));
  const empty = element();
  const sortHeader = { value: '', setAttribute(_, value) { this.value = value; } };
  const sortIcon = { className: '' };
  const sortButton = { ...element(), closest: () => sortHeader, querySelector: () => sortIcon };
  const numericHeaders = [{ value: '', setAttribute(_, value) { this.value = value; } }, { value: '', setAttribute(_, value) { this.value = value; } }];
  const numericButtons = ['generalDeduction', 'specialDeduction'].map((key, index) => ({ ...element(), dataset: { sortNumber: key, sortLabel: key }, closest: () => numericHeaders[index], querySelector: () => ({ className: '' }) }));
  rows.forEach((row,index) => { row.dataset.generalDeduction = String(index % 5 * 25); row.dataset.specialDeduction = String(index % 3 * 50); });
  const domOrder = [...rows];
  const tbody = { insertBefore(row) { domOrder.splice(domOrder.indexOf(row), 1); domOrder.push(row); } };
  rows.forEach((row, index) => { row.parentElement = tbody; row.dataset.findingsCount = index === 29 ? '' : String((29 - index) % 7); });
  const exportLink = { href: 'http://localhost/reports/hrd-assessments?period=2026-12&export=excel' };
  const sortedExportLink = { href: 'http://localhost/trainee-interviews?export=excel', dataset: { exportSort: 'true' } };
  const table = { ...element(), matches: selector => selector === '[data-filter-table]',
    querySelectorAll: selector => selector === '[data-filter-export]' ? [exportLink, sortedExportLink] : selector === '[data-sort-number]' ? numericButtons : rows, querySelector: selector => selector === '[data-sort-findings]' ? sortButton : empty };
  const paginationButtons = element(), paginationInfo = element(), pageSize = element();
  pageSize.value = '25';
  const pagination = { ...element(), querySelector: selector => ({ '[data-pagination-buttons]': paginationButtons, '[data-pagination-info]': paginationInfo, '[data-page-size]': pageSize })[selector] ?? null };
  const filter = { ...element(), dataset: { filterTarget: 'hrd-report-table', paginationTarget: 'report-pages', showAll: String(defaultShowAll), sortFindings: 'true', numericSort: 'true' },
    parentElement: { querySelector: () => null },
    querySelector: selector => selector === '[data-filter-show-all]' ? showAll : controls[selector.match(/data-filter-(\w+)/)?.[1]] ?? null };
  const document = {
    querySelectorAll: () => [filter], getElementById: id => id === 'hrd-report-table' ? table : id === 'report-pages' ? pagination : null,
    createElement: () => ({ ...element(), querySelector: () => element() }),
  };
  const source = fs.readFileSync(path.join(__dirname, '../web/static/js/app.js'), 'utf8');
  const start = source.indexOf('document.querySelectorAll("[data-access-filter]")');
  const end = source.indexOf('document.querySelectorAll("[data-permission-select]")', start);
  vm.runInNewContext(source.slice(start, end), { document, URL, window: { location: { href: 'http://localhost/reports/hrd-assessments' } }, Option: function(text, value) { this.text = text; this.value = value; } });
  const visible = () => rows.filter(row => !row.classList.hidden).length;
  assert.equal(controls.count.textContent, '30 data');
  if (defaultShowAll) {
    assert.equal(visible(), 30);
    assert.equal(paginationButtons.hidden, true);
    assert.equal(showAll.textContent, 'Gunakan pagination');
    showAll.listeners.click();
  }
  assert.equal(visible(), 25);
  controls.company.value = '1'; controls.company.listeners.change(); assert.equal(visible(), 10);
  controls.store.value = 'MK-1'; controls.store.listeners.change(); assert.equal(visible(), 3);
  controls.reset.listeners.click(); assert.equal(controls.company.value, ''); assert.equal(visible(), 25);
  controls.company.value = '0'; controls.company.listeners.change(); assert.equal(visible(), 10);
  controls.reset.listeners.click();
  paginationButtons.children.at(-1).listeners.click();
  assert.equal(visible(), 5);
  assert.match(paginationInfo.textContent, /26.*30/);
  pageSize.value = '10'; pageSize.listeners.change();
  assert.equal(visible(), 10);
  pageSize.value = '25'; pageSize.listeners.change();
  assert.ok(controls.guard.options.some(option => option.value === 'Security'));
  controls.store.value = 'MK-1'; controls.store.listeners.change(); assert.equal(visible(), 10);
  assert.equal(new URL(exportLink.href).searchParams.get('store'), 'MK-1');
  controls.guard.value = 'Security'; controls.guard.listeners.change(); assert.equal(visible(), 5);
  controls.reset.listeners.click(); assert.equal(controls.store.value, '');
  assert.equal(new URL(exportLink.href).searchParams.has('store'), false);
  controls.search.value = 'Staff 29'; controls.search.listeners.input();
  assert.equal(visible(), 1);
  controls.reset.listeners.click(); assert.equal(visible(), 25);
  controls.guard.value = 'Security'; controls.guard.listeners.change(); assert.equal(visible(), 15);
  controls.status.value = 'final'; controls.status.listeners.change(); assert.equal(visible(), 0);
  assert.equal(empty.classList.hidden, false);
  controls.reset.listeners.click();
  controls.extra.value = 'Dengan pelanggaran'; controls.extra.listeners.change(); assert.equal(visible(), 15);
  controls.reset.listeners.click(); assert.equal(controls.count.textContent, '30 data');
  showAll.listeners.click();
  assert.equal(visible(), 30);
  assert.equal(paginationButtons.hidden, true);
  assert.match(paginationInfo.textContent, /1.*30.*30/);
  controls.search.value = 'Staff 29'; controls.search.listeners.input();
  assert.equal(visible(), 1);
  controls.status.value = 'unreviewed'; controls.status.listeners.change();
  assert.equal(visible(), 0);
  assert.match(paginationInfo.textContent, /0.*0.*0/);
  controls.reset.listeners.click(); assert.equal(visible(), 30);
  showAll.listeners.click();
  assert.equal(visible(), 25);
  assert.equal(paginationButtons.hidden, false);
  controls.role.value = 'supervisor'; controls.role.listeners.change();
  assert.equal(visible(), 14);
  controls.store.value = 'MK-1'; controls.store.listeners.change();
  assert.equal(visible(), 4);
  controls.search.value = 'Staff 0'; controls.search.listeners.input();
  assert.equal(visible(), 1);
  controls.reset.listeners.click();
  assert.equal(controls.role.value, '');
  assert.equal(visible(), 25);
  controls.role.value = 'hrd'; controls.role.listeners.change();
  assert.equal(visible(), 1);
  controls.role.value = 'supervisor-assistant'; controls.role.listeners.change();
  assert.equal(visible(), 1);
  controls.reset.listeners.click();
  sortButton.listeners.click();
  assert.equal(sortHeader.value, 'ascending');
  const ascending = domOrder.filter(row => row.dataset.findingsCount !== '').map(row => Number(row.dataset.findingsCount));
  assert.deepEqual(ascending, [...ascending].sort((a,b) => a-b));
  assert.equal(domOrder.at(-1).dataset.findingsCount, '');
  assert.equal(visible(), 25);
  sortButton.listeners.click();
  assert.equal(sortHeader.value, 'descending');
  const descending = domOrder.filter(row => row.dataset.findingsCount !== '').map(row => Number(row.dataset.findingsCount));
  assert.deepEqual(descending, [...descending].sort((a,b) => b-a));
  assert.equal(domOrder.at(-1).dataset.findingsCount, '');
  controls.store.value = 'MK-1'; controls.store.listeners.change();
  assert.equal(visible(), 10);
  const filteredOrder = domOrder.filter(row => !row.classList.hidden).map(row => Number(row.dataset.findingsCount));
  assert.deepEqual(filteredOrder, [...filteredOrder].sort((a,b) => b-a));
  showAll.listeners.click();
  assert.equal(visible(), 10);

  controls.reset.listeners.click();
  numericButtons[0].listeners.click();
  assert.equal(numericHeaders[0].value, 'ascending');
  let values = domOrder.map(row => Number(row.dataset.generalDeduction));
  assert.deepEqual(values, [...values].sort((a,b) => a-b));
  numericButtons[0].listeners.click();
  assert.equal(numericHeaders[0].value, 'descending');
  values = domOrder.map(row => Number(row.dataset.generalDeduction));
  assert.deepEqual(values, [...values].sort((a,b) => b-a));
  numericButtons[1].listeners.click();
  assert.equal(numericHeaders[0].value, 'none');
  assert.equal(numericHeaders[1].value, 'ascending');
  values = domOrder.map(row => Number(row.dataset.specialDeduction));
  assert.deepEqual(values, [...values].sort((a,b) => a-b));
  numericButtons[1].listeners.click();
  controls.store.value = 'MK-1'; controls.store.listeners.change();
  values = domOrder.filter(row => !row.classList.hidden).map(row => Number(row.dataset.specialDeduction));
  assert.deepEqual(values, [...values].sort((a,b) => b-a));

  const exportURL = new URL(sortedExportLink.href);
  assert.equal(exportURL.searchParams.get('store'), 'MK-1');
  assert.equal(exportURL.searchParams.get('sort'), 'specialDeduction');
  assert.equal(exportURL.searchParams.get('direction'), 'desc');
  assert.equal(new URL(exportLink.href).searchParams.has('sort'), false);
  controls.reset.listeners.click();
  assert.equal(new URL(sortedExportLink.href).searchParams.has('store'), false);

});
}
