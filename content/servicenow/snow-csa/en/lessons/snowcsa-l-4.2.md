---
id: snowcsa-l-4.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.2]
lang: en
title: "Configure the Service Catalog: items, variables, and fulfilment"
summary: "Build catalog items with the right variables, variables sets, and fulfilment tasks so requests arrive complete and routable."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/service-catalog/c_ServiceCatalogVariables.html
    title: "Service catalog variables (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Service catalog variables capture and pass on information"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/service-catalog/t_CreateAVariableForACatalogItem.html
    title: "Create a service catalog variable (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["gather information from users ordering a catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A laptop request item collects the wrong data: network jack type is asked on a wireless request, and approvals route to a deleted group. The administrator rebuilds the item variables, removes inapplicable questions, fixes the assignment rule inputs, and proves a test order creates the right catalog tasks. The ticket treats the catalog form as a contract with fulfilment, reviewed by the team that does the work.

## What you need to know

### Variables collect the data fulfilment needs

Service catalog variables capture and pass on information about choices a customer makes when ordering a catalog item. Each variable is a question with a type, a name, and help text, and the set of variables defines what fulfilment can rely on. You can define catalog variables with the catalog_admin role, and they can be shown on the requested item and catalog task after ordering. Variables that fulfilment never reads still cost requesters time, so the fulfilment owner approves the question list before go live.

Every variable must be read by fulfilment or deleted from the item.

### Variable types match the shape of the answer

Text variables collect free input, choice variables constrain answers to a list, reference variables point at records in another table, and yes or no variables suit confirmations. Choosing reference for a person or location prevents typed free text variants that break assignment rules. Choice lists need values the downstream process understands, because a friendly label that no rule matches routes work nowhere. Type selection is data quality design done at form build time, where it is cheap, instead of at fulfilment time, where it is a phone call.

Constrain with types where downstream rules need clean values.

### Variable sets reuse proven question groups

Variable sets group reusable variables that several items share, such as a standard location block used by many items. Reuse keeps wording, types, and help text consistent, and one fix propagates to every item using the set. The cost is coupling: changing a shared set changes every item at once, so variable set edits go through the same change care as shared filters. Administrators record which items use a set before editing it, because surprise across five items becomes an outage of ordering forms.

Shared sets multiply both benefit and blast radius. List users before editing.

### Fulfilment tasks carry variables forward

Ordering creates a request, requested items, and fulfillment catalog tasks that inherit the submitted variable values. Task form visibility for variables depends on configuration, but the values persist for the team doing the work. Approval and assignment rules consume variables too, so a variable renamed by a well meaning editor breaks routing silently. The catalog test therefore orders in the test instance with each approval path exercised, and reads the created tasks before the item is published to the portal.

Prove orders end to end in test. Variables must survive into tasks and routing.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the laptop catalogue rebuild and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Rebuild the laptop item variables, fix routing inputs, and prove a test order through to catalog tasks.

1. List the current variables and mark each one needed, reusable, or removable with fulfilment.
2. Convert the location question to a reference type and the asset kind to a constrained choice.
3. Move common questions into a variable set and record which items use it.
4. Order the item in the test instance and read the requested item and catalog tasks created.
5. Confirm approval and assignment inputs match the submitted variable values.

```text
Item: Standard laptop (rebuilt)
Variables kept: location (reference), asset kind (choice), justification (text)
Variable set: Site details, used by 4 items (recorded before edit)
Proof: test order tasks show submitted values; routing group correct
```

The rebuild entry ties each variable to its consumer. Reference and choice types protect routing inputs, the variable set inventory bounds the blast radius of future edits, and the test order proves values survive into fulfilment tasks.

| Variable decision | Type choice | Downstream effect |
|---|---|---|
| Person or location | Reference | Clean keys for assignment rules |
| Fixed category list | Choice | Predictable routing values |
| Free explanation | Multi line text | Human reading only |
| Shared question block | Variable set | One edit reaches every user item |

## Common pitfalls

- **Asking questions fulfilment never reads.** Requesters pay for every dead variable. Delete them.
- **Free text where rules need keys.** Typed variants break routing. Use reference and choice types.
- **Renaming variables casually.** Approvals and tasks read names. Rename like an API change.
- **Editing shared variable sets without an inventory.** List dependent items first.
- **Publishing items without a test order.** Prove tasks and routing before portal users arrive.

## Exam focus

- Choose variable types by downstream data needs.
- Reuse variable sets with a recorded item inventory.
- Treat variable names as integration contracts.
- Prove items with test orders through to tasks.

## Summary

- The laptop catalogue rebuild comes first: read the current state before changing anything.
- **Variables collect the data fulfilment needs**: Service catalog variables capture and pass on information about choices a customer makes when ordering a catalog item.
- **Variable types match the shape of the answer**: Text variables collect free input, choice variables constrain answers to a list, reference variables point at records in another table, and yes or no variables suit confirmations.
- **Variable sets reuse proven question groups**: Variable sets group reusable variables that several items share, such as a standard location block used by many items.
- **Fulfilment tasks carry variables forward**: Ordering creates a request, requested items, and fulfillment catalog tasks that inherit the submitted variable values.
- Prove the end state with a fresh check as the affected user where access is involved.
