---
id: snowcsa-l-6.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.1]
lang: en
title: "Use UI policies to control form behaviour"
summary: "Apply UI policies for mandatory, read only, and visibility control, respect their recheck limits, and keep secrets out of client logic."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateAUIPolicy.html
    title: "Using UI policies (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Conditions are built with the condition builder"]
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/client-scripts.html
    title: "Client scripts (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["run JavaScript on the client"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The resolution code field must appear and become mandatory only when an incident is resolved, yet agents see it always and can submit without it. The administrator builds a UI policy on the state field with action rules for visibility and mandatory flags, tests the manual change path, and records the known limit that script driven changes do not retrigger policy evaluation.

## What you need to know

### UI policies react to field conditions on the form

UI policies can make fields mandatory, read-only, visible, hidden, or cleared when certain conditions are met. Conditions are built with the condition builder and are rechecked when a user manually changes a field on a form. The policy definition states the condition, the actions in the policy actions related list, and whether scripts run. That structure suits declarative form behaviour that process owners can read without opening script. The exam expects the candidate to choose policies for simple conditional display and requirement rules.

Simple conditional form behaviour belongs in UI policies.

### Actions set five kinds of field state

Policy actions can set a field mandatory, optional, read only, visible, hidden, or cleared with a value, applied when conditions are true and reversed when false if configured so. Mandatory in a UI policy is a form level requirement that guides the user at entry time. It is not a security boundary, because the server must still validate submissions from APIs and imports. Administrators pair important mandatory rules with server side checks, a layering the exam repeatedly tests.

Policy mandatory guides entry. Server validation enforces. Both layers matter.

### Recheck limits shape where policies work

Conditions are only rechecked if a user manually changes a field on a form. If the change is made by a UI action, context menu action, or through the list editor, it is not evaluated. That single fact explains whole ticket classes where a policy seemed broken while behaving exactly as documented. Administrators test policies through the manual path users actually take and design around automatic changes with client scripts or server rules where instant reaction is required.

Manual changes recheck policies. Automated changes do not. Design accordingly.

### Scripts inside policies still run on the client

Any scripts created for UI policies run on the client side, and client scripts are intended to optimise the user experience on a form, not to protect unwanted access to data. A policy script can show a message elegantly, but a determined user or an API call bypasses client logic entirely. Rules that protect data, money, or audit evidence therefore live on the server. Client layering is for guidance and convenience, a distinction the pitfalls section returns to because exam options probe it directly.

Client scripts guide. Server rules protect. Never swap their jobs.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the resolution code policy and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Build the resolution code policy for resolved state and test manual versus automatic state changes.

1. Create the UI policy on incident with condition state is Resolved in the test instance.
2. Add actions: resolution code visible and mandatory when true, hidden when false.
3. Manually set a test incident to Resolved and confirm the field appears as mandatory.
4. Change state through a list editor edit and record that the policy did not recheck.
5. Add a server side check for resolved submissions missing the code and retest both paths.

```javascript
function onCondition() {
  g_form.setMandatory('resolution_code', true);
  g_form.showFieldMsg('resolution_code', 'Required when resolved', 'error');
}
```

The policy script example uses the client form API to set mandatory state and show a message, which is client side guidance behaviour. The server check added in the steps is what actually rejects an API submission without the code, proving the layering in practice.

| Behaviour | UI policy | Server rule |
|---|---|---|
| Show field only when resolved | Native strength | Not applicable on forms |
| Require value for humans | Guides at entry | Still needed for APIs |
| React to script set values | Does not recheck | Runs on save regardless |
| Protect confidential data | Never sufficient | Required layer |

## Common pitfalls

- **Expecting policies to recheck on list editor edits.** Documented behaviour says they do not. Test the manual path.
- **Using client mandatory as the only control.** APIs bypass forms. Enforce on the server too.
- **Hiding sensitive fields by policy and calling it security.** Hidden is not protected. ACLs protect.
- **Building complex logic in policy scripts.** Simple rules belong in policies. Complex reactions belong in client scripts or rules.
- **Forgetting the false branch.** Actions need defined behaviour when conditions clear, or stale mandatory flags linger.

## Exam focus

- Apply UI policies by condition with explicit actions.
- Know the manual change recheck limit cold.
- Pair form guidance with server enforcement.
- Keep policy scripts client side in purpose and power.

## Summary

- The resolution code policy comes first: read the current state before changing anything.
- **UI policies react to field conditions on the form**: UI policies can make fields mandatory, read-only, visible, hidden, or cleared when certain conditions are met.
- **Actions set five kinds of field state**: Policy actions can set a field mandatory, optional, read only, visible, hidden, or cleared with a value, applied when conditions are true and reversed when false if configured so.
- **Recheck limits shape where policies work**: Conditions are only rechecked if a user manually changes a field on a form.
- **Scripts inside policies still run on the client**: Any scripts created for UI policies run on the client side, and client scripts are intended to optimise the user experience on a form, not to protect unwanted access to data.
- Prove the end state with a fresh check as the affected user where access is involved.
