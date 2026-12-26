const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

const root = path.resolve(__dirname, '..');
const sourcePath = path.join(root, 'app/internal/web/static/static.js');
const source = fs.readFileSync(sourcePath, 'utf8');
const begin = '// BEGIN adaptive engine';
const end = '// END adaptive engine';
assert.ok(source.includes(begin) && source.indexOf(end) > source.indexOf(begin));
const fragment = source.slice(source.indexOf(begin) + begin.length, source.indexOf(end));
const context = { DAY: 864e5 };
vm.createContext(context);
vm.runInContext(source.slice(source.indexOf("  function sameSet("), source.indexOf(begin)) + fragment, context, { filename: 'adaptive-engine.js' });
const { reviewState, reviewDue, reviewPool } = context;
const DAY = 864e5;
const ids = xs => JSON.parse(JSON.stringify(xs.map(q => q.id)));
const F = { exam: { id: 'exam-1', domains: { d1: 50, d2: 50 } }, questions: [
  { id: 'q1', d: 'd1', o: 'o1', a: ['a'] }, { id: 'q2', d: 'd1', o: 'o2', a: ['b'] },
  { id: 'q3', d: 'd2', o: 'o3', a: ['c'] }, { id: 'q4', d: 'd2', o: 'o4', a: ['d'] }
] };

assert.equal(reviewDue([1000, 0]), 1000);
assert.equal(reviewDue([1000, 2]), 1000 + 3 * DAY);
assert.equal(reviewDue(null), 0);

const imported = reviewState(F, { review: { 'exam-1': { q1: [1000, 2, 2], gone: [5, 1, 0] } }, att: [] });
assert.deepEqual(JSON.parse(JSON.stringify(imported.q1)), [1000, 2, 2]);
assert.deepEqual(JSON.parse(JSON.stringify(imported.gone)), [5, 1, 0]);

const hist = reviewState(F, { review: { 'exam-1': { q1: [100, 1, 2] } }, att: [
  { e: 'exam-1', fin: 100 + DAY, ids: ['q1', 'q2', 'missing'], ans: { q1: ['a'], q2: ['x'] }, unsure: ['q1'] }
] });
assert.deepEqual(JSON.parse(JSON.stringify(hist.q1)), [100 + DAY, 1, 1]); // uncertainty resets the interval
assert.deepEqual(JSON.parse(JSON.stringify(hist.q2)), [100 + DAY, 0, 0]);
assert.equal(hist.missing, undefined);

const sparse = reviewState(F, { att: [{ e: 'exam-1', fin: 10, ids: ['q1'] }] });
assert.equal(sparse.q1[2], 0);
const state = { q1: [100, 0, 0], q2: [100, 1, 2], q3: [100, 0, 2] };
assert.deepEqual(ids(reviewPool(F, state, 'unseen', '', '', 200)), ['q4']);
assert.deepEqual(ids(reviewPool(F, state, 'mistakes', '', '', 200)), ['q1']);
assert.deepEqual(ids(reviewPool(F, state, 'due', 'd1', '', 200)), ['q1']);
assert.deepEqual(ids(reviewPool(F, state, 'custom', '', 'o3', 200)), ['q3']);
assert.deepEqual(ids(reviewPool(F, {}, 'diagnostic', '', '', 200)), ['q1', 'q3', 'q2', 'q4']);
assert.deepEqual(ids(reviewPool(F, state, 'smart', '', '', 200)), ['q1', 'q3', 'q4']);

const attempt = (fin, unsure = []) => ({ e: 'exam-1', fin, ids: ['q1'], ans: { q1: ['a'] }, unsure });
let records = {};
let time = 2000;
for (const stage of [1, 2, 3, 4, 5, 5]) {
  const a = attempt(time);
  records = reviewState(F, { att: [a], review: { 'exam-1': records } });
  assert.equal(records.q1[1], stage);
  const replay = reviewState(F, { review: { 'exam-1': records }, att: [
    { ...a, fin: time - 1, ans: {} }, a, { ...a, e: 'other', fin: time + 1, ans: {} }
  ] });
  assert.deepEqual(replay.q1, records.q1);
  time = reviewDue(records.q1);
}
const early = reviewState(F, { att: [attempt(2001), attempt(2000)] });
assert.equal(early.q1[1], 1);
const unsure = reviewState(F, { att: [attempt(time, ['q1'])], review: { 'exam-1': records } });
assert.equal(reviewDue(unsure.q1), time + DAY);
assert.equal(unsure.q1[2], 1);
assert.deepEqual(ids(reviewPool(F, unsure, 'due', '', '', time)), []);
assert.deepEqual(ids(reviewPool(F, unsure, 'mistakes', '', '', time)), []);
const extra = { ...F, questions: [...F.questions, { id: 'q5', o: 'o1', d: 'd1' }] };
assert.deepEqual(ids(reviewPool(extra, unsure, 'weak', '', '', time)), ['q5', 'q1']);
assert.deepEqual(ids(reviewPool(extra, unsure, 'smart', '', '', time)).slice(0, 1), ['q5']);
assert.deepEqual(ids(reviewPool(extra, unsure, 'weak', 'd2', '', time)), []);
assert.deepEqual(ids(reviewPool(extra, unsure, 'diagnostic', '', 'o1', time)).slice(0, 1), ['q5']);
assert.deepEqual(ids(reviewPool(F, unsure, 'smart', '', 'o1', time)), []);
console.log('adaptive engine tests passed');
