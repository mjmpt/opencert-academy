const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const script = fs.readFileSync(__dirname + '/../app/internal/web/static/static.js', 'utf8');
const sandbox = { DAY: 86400000 };
vm.runInNewContext(script.split('// BEGIN roadmap calculations')[1].split('// END roadmap calculations')[0], sandbox);
const { roadState, mergeRoad } = sandbox;
const data = {
  routes: { admin: [['a', 'b'], ['c', 'd'], ['e']] },
  catalog: { a: {}, b: {}, c: {}, d: {}, e: {} },
  skills: { a: ['identity'], b: ['storage'], c: ['delivery'], d: ['storage'], e: ['network'] }
};
const index = Object.fromEntries(Object.keys(data.catalog).map(id => [id, {l: [['one'], ['two']]}]));
const progress = { done: { b: {one: 1, two: 2} } };
let state = roadState(data, index, progress);
assert.equal(state.next(state.plan('admin')), 'd');
progress.done.c = { one: 3 };
state = roadState(data, index, progress);
assert.equal(state.next(state.plan('admin')), 'c');
const path = { role: 'admin', choices: ['a','d','e'], start: 1, updated: Date.now() };
for (const bad of [{role:'constructor'}, {start:-1}, {start:3}, {choices:['a','../bad']}, {updated:1e15}]) {
  mergeRoad(progress, {...path,...bad});
  assert.equal(progress.road, undefined);
}
mergeRoad(progress, path);
mergeRoad(progress, {...path, start:0, updated:path.updated-1});
state = roadState(data, index, progress);
assert.equal(state.next(state.plan('admin')), 'd');
progress.done.d = progress.done.e = progress.done.b;
state = roadState(data, index, progress);
assert.equal(state.next(state.plan('admin')), undefined);

const {routes, skills} = require('../data/roadmaps.json');
const locales = __dirname + '/../app/internal/i18n/locales/';
const labels = [...Object.keys(routes).map(k=>'road.'+k), ...Object.values(skills).flat().map(k=>'skill.'+k)];
for (const name of fs.readdirSync(locales).filter(n => n.endsWith('.json'))) {
  const ui = JSON.parse(fs.readFileSync(locales+name));
  for (const key of labels) assert.ok(ui[key], name + ' missing ' + key);
}
console.log('Roadmap recommendations, saved state and labels passed');

// Regression cases where the best repair previously occupied the initial slot.
for (const [exam, id, answer] of [
  ['az-900','az900-q-0143','Create a Cost Management budget alert at the chosen threshold'],
  ['pcep','pcep-q-0127','Catch ValueError around int conversion'],
  ['sc-100','sc100-q-0023','PIM eligible assignment'],
  ['redis-associate','redis-q-0003','LPUSH and RPOP'],
  ['rhcsa','rhcsa-q-0001','command > run.log 2> error.log'],
  ['cpe','cpe-q-0074','ptr->origin.x']
]) {
  const projects = require('../data/workshops/' + exam + '/en.json');
  const row = projects.flatMap(p => p[2]).find(r => r[0] === id);
  assert.equal(row[3], answer, id);
}
console.log('Workshop grading regression checks passed');

for (const stages of Object.values(routes)) {
  const choices = stages.map(options => options[0]);
  assert.ok(choices.length >= 2);
  for (let start = 0; start < choices.length; start++) {
    const pair = sandbox.roadPair({ choices, start });
    assert.equal(pair.length, 2);
    assert.ok(pair.includes(choices[start]));
    assert.equal(pair[1], choices[Math.min(start + 1, choices.length - 1)]);
  }
}
