const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
test('employment status updates its own badge without overwriting working month', () => {
 const source = fs.readFileSync('web/static/js/app.js', 'utf8');
 const block = source.slice(source.indexOf('const employmentStatusLabels ='), source.indexOf('const dashboardSidebar ='));
 const month = { textContent: 'Bulan ke-3' };
 const status = { textContent: 'active' };
 const button = { dataset: { id: '1' }, closest: () => ({ querySelector: selector => selector === '[data-employee-employment-status]' ? status : month }) };
 vm.runInNewContext(block, { document: { querySelectorAll: () => [button], querySelector: () => ({ dataset: { employmentStatus: 'permanent' } }) } });
 assert.equal(status.textContent, 'Tetap');
 assert.equal(month.textContent, 'Bulan ke-3');
 const template = fs.readFileSync('web/templates/employee/employees.html', 'utf8');
 assert.match(template, /data-employee-employment-status/);
});
