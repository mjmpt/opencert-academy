const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const script = fs.readFileSync(__dirname + '/../app/internal/web/static/static.js', 'utf8');
const source = script.split('// BEGIN dashboard calculations')[1].split('// END dashboard calculations')[0];
const sandbox = { DAY: 86400000, reviewDue: row => row[0] };
vm.runInNewContext(source, sandbox);
const { dashboardSchedule, validDashboardPlan, dashboardSummary } = sandbox;

assert.equal(validDashboardPlan({ date: '', minutes: 1, days: 1 }), true);
assert.equal(validDashboardPlan({ date: '', minutes: 1440, days: 7 }), true);
assert.equal(validDashboardPlan({ date: '2000-02-29', minutes: 30, days: 5 }), true);
assert.equal(validDashboardPlan({ date: '1900-02-29', minutes: 30, days: 5 }), false);
assert.equal(validDashboardPlan({ date: '2024-02-30', minutes: 30, days: 5 }), false);
assert.equal(validDashboardPlan({ date: '1899-12-31', minutes: 30, days: 5 }), false);
assert.equal(validDashboardPlan({ date: '2024-1-01', minutes: 30, days: 5 }), false);
assert.equal(validDashboardPlan({ date: '2024-01-01', minutes: 0, days: 5 }), false);
assert.equal(validDashboardPlan({ date: '2024-01-01', minutes: 30, days: 8 }), false);

const local = (year, month, day, hour = 12) => new Date(year, month - 1, day, hour).getTime();
const now = new Date(2026, 0, 7, 9); // Wednesday
const result = dashboardSchedule(
  { date: '2026-01-10', minutes: 30, days: 3 },
  [local(2026, 1, 5), local(2026, 1, 5, 18), local(2026, 1, 7), local(2025, 12, 31)],
  61,
  now
);
assert.deepEqual(JSON.parse(JSON.stringify(result)), {
  daysLeft: 3,
  pace: 31,
  week: [true, false, true, false, false, false, false],
  studied: 2,
});

const today = dashboardSchedule({ date: '2026-01-07', minutes: 30, days: 7 }, [], 40, now);
assert.equal(today.daysLeft, 0);
assert.equal(today.pace, 40);
assert.equal(dashboardSchedule({ date: '2026-01-06', minutes: 30, days: 7 }, [], 40, now).pace, null);
assert.equal(dashboardSchedule({ date: '', minutes: 30, days: 7 }, [], 40, now).daysLeft, null);

const mondayNow = new Date(2026, 0, 5, 23);
const weekResult = dashboardSchedule(
  { date: '', minutes: 30, days: 7 },
  [local(2026, 1, 4), local(2026, 1, 5, 1), local(2026, 1, 11), NaN],
  0,
  mondayNow
);
assert.deepEqual(JSON.parse(JSON.stringify(weekResult.week)), [true, false, false, false, false, false, false]);
assert.equal(weekResult.studied, 1);

// Local day arithmetic on both sides of daylight saving changes.
for (const [month, day] of [[3, 8], [11, 1]]) {
  const date = '2026-' + String(month).padStart(2, '0') + '-0' + (day + 1);
  assert.equal(dashboardSchedule({ date, days: 5 }, [], 5, new Date(2026, month - 1, day - 1)).daysLeft, 2);
}
const c = { l: [['one', 'First', '/one/'], ['two', 'Second', '/two/']] };
const F = {
  exam: { id: 'course' }, questions: [{ id: 'a', o: 'x' }, { id: 'b', o: 'y' }],
  study: { one: { min: 4, labs: [['lab', 'First lab']] }, two: { min: 7 } },
  lessons: { y: ['Second', '/two/'] }
};
const progress = { done: { course: { one: 100 } }, labs: {}, att: [
  { e: 'course', ids: ['a'], s: 100 }, { e: 'other', ids: ['b'], s: 200 }
] };
const state = { a: [100, 1, 2], b: [250, 1, 1] };
const summary = () => dashboardSummary(c, F, progress, state, 200);
assert.equal(summary().preparation, 33);
assert.equal(summary().remaining, 7);
assert.equal(summary().due, 1);
assert.equal(summary().open.e, 'course');
assert.equal(summary().gap[1], '/two/');
assert.equal(summary().lab.id, 'lab');
// A superseded question can resume a saved attempt without changing
// preparation, due questions or the next lesson.
progress.att[0].ids.push('prior');
assert.equal(summary().open, null);
F.saved = [{ id: 'prior', o: 'x' }];
assert.equal(summary().open, progress.att[0]);
assert.equal(summary().preparation, 33);
assert.equal(summary().due, 1);
assert.equal(summary().gap[1], '/two/');
progress.att[0].ids.push('unavailable');
assert.equal(summary().open, null);
progress.labs.lab = 200;
assert.equal(summary().preparation, 67);
assert.equal(summary().lab, null);
delete F.study.one.labs;
assert.equal(summary().preparation, 50);
progress.done.course.two = 350;
assert.equal(summary().next, null);
assert.equal(summary().remaining, 0);
console.log('dashboard tests passed', process.env.TZ);
