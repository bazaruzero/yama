const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const window = {};
vm.runInNewContext(fs.readFileSync(path.join(__dirname, '../assets/axis-labels.js'), 'utf8'), {window});
for (const {name, values, full, compact} of require('../../chart/testdata/axis_labels.json')) {
  test(name, () => {
    assert.deepEqual(Array.from(window.YamaAxis.labels(values, false)), full);
    assert.deepEqual(Array.from(window.YamaAxis.labels(values, true)), compact);
  });
}
