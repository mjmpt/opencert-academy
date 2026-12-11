---
id: snowcsa-l-3.2b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.2]
lang: en
title: "Form templates and advanced form configuration"
summary: "Use form templates to prefill new records consistently and apply advanced layout choices such as dual column sections and view rules."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/configure-form-layout.html
    title: "Configuring the form layout (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Create sections on forms to help group related fields together"]
  - url: https://www.servicenow.com/docs/r/platform-administration/basic-form-administration.html
    title: "Form configuration (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Form configuration involves changing the form layout"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

New incidents arrive with inconsistent assignment groups because each agent fills the form from memory. The team lead asks for one standard starting point for network incidents, while genuinely urgent cases still need different values. The administrator creates a form template that prefills the safe defaults, documents which fields agents must still review, and proves that the template changes only new record starting values.

## What you need to know

### Templates prefill values on new records

A form template sets default field values when a new record starts from that template, so common combinations arrive consistently instead of depending on memory. Templates suit repeatable categories such as network incidents for one site, where assignment group, category, and impact defaults repeat. A template never overwrites values on existing records and never enforces anything later in the lifecycle. Agents can still change prefilled values before submit, which is the point: the template removes typing, not judgement. Templates with stale defaults are worse than none, so the owning team reviews them when categories change.

Templates set starting values only. Enforcement belongs to policies and rules.

### Advanced layout chooses density and structure

Beyond adding fields, layout configuration controls section structure, including single column and two column arrangements inside a section, and the order of related lists below the form. Dense two column layouts shorten scrolling for expert users and confuse new starters with longer guidance needs. The administrator matches layout density to the audience of the view and records the decision. Layout experiments belong on the test instance with the view owner present, because screenshots of the development form convince nobody who works the queue daily.

Layout density is an audience decision. Test it with the view owner.

### Views rule different audiences from the same table

One table serves several views: the agent form, the manager review form, and any workspace layout each arrange the same fields differently. Advanced configuration means choosing the right view for the change and leaving others untouched. Editing the default view to satisfy a manager report can remove fields agents need, while editing a manager view leaves agents unaffected. Ticket wording that names the view prevents the classic accident where a fix lands on a screen nobody uses.

Name the view in every layout ticket. The same table has several faces.

### Submit behaviour depends on more than layout

Whether a submission succeeds depends on mandatory flags, UI policies, client scripts, and server rules acting together. Layout decides visibility and order, while those other layers decide permission, requirement, and validation. Administrators who only move fields cannot fix a submission that the server rejects, and administrators who only write rules cannot fix a form that hides the field entirely. The exam expects the candidate to assign each symptom to its layer before editing, which is the discipline this lesson practises on three simulated tickets.

Assign the symptom to layout, policy, script, or server rule before editing anything.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the network incident template and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Create a network incident template, keep urgent override possible, and prove existing records are untouched.

1. Record the current default values on a fresh incident in the test instance.
2. Create a template named for network incidents with group and category defaults.
3. Start a new incident from the template and confirm prefilled values appear.
4. Change the impact to the urgent value and submit in test to prove override works.
5. Open an older incident and confirm the template changed nothing on it.

```text
Template: Network incidents (site defaults)
Prefills only: assignment group, category, site fields
Agent still reviews: impact, urgency, caller
Existing records: unchanged by template edits
```

The template entry lists what it prefills and what humans still own. That boundary is the configuration contract. Urgent override stays possible because a starting value is not a lock, and old records prove the template has no retroactive reach.

| Tool | Changes starting values | Enforces on submit | Touches old records |
|---|---|---|---|
| Form template | Yes, on new records | No | No |
| UI policy | Can set mandatory or read only by condition | On the form | No |
| Business rule | Can set values on the server | Yes, server side | Only when records save |
| Form layout | No | No | No, display only |

## Common pitfalls

- **Expecting templates to enforce standards.** Templates prefill. Policies and rules enforce.
- **Letting templates go stale after category changes.** Review template defaults with the process owner.
- **Editing the default view for a manager only need.** Use the manager view and leave agents alone.
- **Debugging submit failures by moving fields.** Submission layers sit below layout. Check policies and rules.
- **Prefilling impact and urgency as fixed values.** Safety values must stay reviewable by the agent.

## Exam focus

- Use templates for consistent starting values on new records.
- Choose layout density and views by audience.
- Separate layout symptoms from policy, script, and server symptoms.
- Review templates when categories or groups change.

## Summary

- The network incident template comes first: read the current state before changing anything.
- **Templates prefill values on new records**: A form template sets default field values when a new record starts from that template, so common combinations arrive consistently instead of depending on memory.
- **Advanced layout chooses density and structure**: Beyond adding fields, layout configuration controls section structure, including single column and two column arrangements inside a section, and the order of related lists below the form.
- **Views rule different audiences from the same table**: One table serves several views: the agent form, the manager review form, and any workspace layout each arrange the same fields differently.
- **Submit behaviour depends on more than layout**: Whether a submission succeeds depends on mandatory flags, UI policies, client scripts, and server rules acting together.
- Prove the end state with a fresh check as the affected user where access is involved.
