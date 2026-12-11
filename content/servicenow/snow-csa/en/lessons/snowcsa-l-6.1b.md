---
id: snowcsa-l-6.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.1]
lang: en
title: "Business rules and script includes on the server"
summary: "Place automation on the server with the right timing, reuse code through script includes, and prevent recursive update loops."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/xanadu/application-development/business-rules-classic/c_BusinessRules.html
    title: "Classic Business rules (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted"]
  - url: https://www.servicenow.com/docs/r/application-development/business-rules-and-script-includes.html
    title: "Business rules and script includes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["server-side scripts that execute during CRUD (create, read, update, delete) operations on records", "reusable server-side JavaScript functions or classes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Resolved incidents occasionally lose their resolution code when a second automation updates the record and overwrites fields. The administrator traces two after rules on the incident table, finds one updating the same record without a guard, and refactors shared logic into a script include called by both rules. The fix removes the loop and gives the logic one tested home.

## What you need to know

### Business rules run on the server during CRUD

A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted, or when a table is queried. Business rules in ServiceNow are server-side scripts that execute during CRUD operations on records. Timing choices are before, after, and async: before rules run synchronously before the database operation to set or validate values, after rules run after the operation to trigger further work, and async rules defer heavier work. Choosing timing is choosing whether the current transaction sees the change, a decision with visible consequences in the failing ticket.

Timing decides visibility. Before sets the saving record. After reacts to the saved record.

### Conditions scope rules to the records that need them

Business rule conditions include when to run in relation to a database operation and what record operations the rule applies to, plus field conditions on the record. Narrow conditions keep rules cheap and predictable. A rule with no field condition runs on every incident save forever, competing with every other rule for execution order. Administrators read rule order and condition stacks during incident debugging, because the rule that fires last often explains the final field value everyone is staring at.

Broad rules tax every save. Scope conditions tightly and read order during debugging.

### Self updates need guards against recursion

The update method inside a rule can trigger business rules on the same table again, leading to recursive execution until the transaction fails or limits stop it. The classic guard checks whether the target field already holds the intended value before updating, or performs the change with update calls that skip the loop pattern the platform provides for this case. Refactoring the duplicate logic into a script include also removed the second rule update that caused the overwrite. Recursion tickets always end with a guard written down, never with a hopeful comment.

Every self update needs a written recursion guard. Hope is not a guard.

### Script includes centralise reusable server code

Script includes are reusable server-side JavaScript functions or classes that can be called from business rules and other server scripts to centralize and modularize code. A script include for resolution handling gives every caller the same tested behaviour and one place to fix defects. Scope and accessibility settings decide which applications can call the include, so reuse across scopes is a design decision recorded before coding. Monolithic rules with copied blocks per table are the alternative, and their maintenance cost arrives as inconsistent fixes.

Shared logic lives once in a script include. Copy paste rules drift into different behaviours.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the recursive resolution rule and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Guard the recursive after rule, extract shared resolution logic into a script include, and prove single update behaviour.

1. List incident business rules with timing, order, and conditions from the failing ticket.
2. Reproduce the overwrite on a test incident and capture the rule execution trace.
3. Move shared resolution logic into a script include and call it from both rules.
4. Add a value already set guard before the self update in the after rule.
5. Resolve ten test incidents and confirm code and notes survive single save each time.

```javascript
function onAfter(current) {
  if (current.resolution_code == current.getValue('resolution_code')) {
    // value already correct; do not update again
    return;
  }
  current.update();
}
```

The guard pattern checks the current value before any self update, breaking the recursion loop by design. In production form the same idea compares the intended value with the stored value and exits early when they match, which the ticket records as the loop fix.

| Timing | Runs | Typical job |
|---|---|---|
| Before | Synchronously before save | Set or validate field values |
| After | Synchronously after save | Update related records, fire events |
| Async | After commit, deferred | Heavy or non urgent follow up work |
| Display | When record is shown | Enrich display values only |

## Common pitfalls

- **Updating the current record with no guard.** Recursion until failure is the default outcome.
- **One broad rule doing five jobs.** Split by timing and purpose so order stays readable.
- **Copying logic per table rule.** Extract to a script include and fix once.
- **Async work assumed synchronous.** Deferred rules run later. Design processes that tolerate delay.
- **Ignoring rule order during debugging.** The last writer often explains the value. Read the stack.

## Exam focus

- Choose business rule timing by visibility needs.
- Scope rules with tight field and operation conditions.
- Guard every self update against recursion explicitly.
- Centralise shared server logic in script includes.

## Summary

- The recursive resolution rule comes first: read the current state before changing anything.
- **Business rules run on the server during CRUD**: A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted, or when a table is queried.
- **Conditions scope rules to the records that need them**: Business rule conditions include when to run in relation to a database operation and what record operations the rule applies to, plus field conditions on the record.
- **Self updates need guards against recursion**: The update method inside a rule can trigger business rules on the same table again, leading to recursive execution until the transaction fails or limits stop it.
- **Script includes centralise reusable server code**: Script includes are reusable server-side JavaScript functions or classes that can be called from business rules and other server scripts to centralize and modularize code.
- Prove the end state with a fresh check as the affected user where access is involved.
