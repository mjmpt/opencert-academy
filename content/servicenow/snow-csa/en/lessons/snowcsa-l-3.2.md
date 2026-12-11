---
id: snowcsa-l-3.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.2]
lang: en
title: "Form anatomy: layout, sections, and related lists"
summary: "Explain how forms are assembled from views, sections, fields, and related lists, and change layouts without breaking the data underneath."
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

Agents complain that the resolution code field vanished from the incident form after a layout change, while the data still exists on records. The administrator opens the form layout for the default view, finds the field removed from the section, and restores it beside the resolution notes. The ticket records view, section, and field so the next layout change can be reviewed against a known baseline.

## What you need to know

### A form is a view over table fields

Form configuration involves changing the form layout and the related list layout. The form layout changes what appears on the form, while the fields themselves live on the table and keep their values whether shown or hidden. A view names one arrangement of fields and sections for a table, and different views serve different audiences. Removing a field from a view hides it on that view only. Diagnosing a missing field therefore starts with the view name, because the data question and the display question have different owners and different fixes.

Hidden on a view is not deleted from the table. Name the view first.

### Sections group fields and become tabs when enabled

Create sections on forms to help group related fields together, and when tabs are enabled each section appears on its own tab. Sections organise reading order: caller details first, work details next, resolution at the end. Field order inside a section guides agents through required information in a sensible sequence. Layout changes that move required fields below optional ones increase incomplete submissions, which is why layout review belongs with the process owner and not only with the administrator who can drag fields.

Section order is instructions to the reader. Review it with the process owner.

### Related lists show records that point back

Related lists at the bottom of a form display records from other tables whose reference field points at the current record, such as incidents showing related problem or change entries. Related list layout chooses the columns shown there, independently of the main section fields. Creating a record from a related list applies the list filter and fills the linking reference automatically, which prevents orphan records that point nowhere. Administrators who cannot explain related lists cannot explain why child records inherit their parent link.

Related lists are driven by reference fields on the child records.

### Annotations guide without storing data

Annotations are display text placed on a form to label areas or warn about a section. They hold no record data and submit nothing. Teams abuse annotations as a substitute for help text or training, which produces long warnings that agents stop reading. Used sparingly, one annotation explains a non obvious section. Used everywhere, annotations become noise and the real warning drowns. Layout work should budget annotation text like screen space, because it is screen space.

Annotations explain layout. They store nothing and must stay rare.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the vanished resolution field and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Restore the resolution code field to the default incident view and prove values still exist on old records.

1. Open the incident form layout control for the default view.
2. Locate the resolution section and list the fields currently placed there.
3. Add the resolution code field back beside the resolution notes field.
4. Open a resolved incident in a fresh session and confirm field and value display.
5. Record view, section, and field in the ticket for the next layout review.

```text
View: Default
Section: Resolution
Fields in order: Resolution code, Resolution notes
Related list checked: Problem link still shows on resolved records
```

The restored layout entry names view and section because the same field can be hidden on one view and present on another. The related list check proves the layout edit touched display only, while record linkage stayed intact.

| Element | Stored where | Seen by |
|---|---|---|
| Field on a table | Record data | Views that include the field |
| Form section | View definition | Users of that view |
| Related list | Child table reference fields | Users of the parent view |
| Annotation | View definition only | Users of that view |

## Common pitfalls

- **Declaring data lost when a field is hidden.** Check the view layout before panicking about values.
- **Moving required fields after optional ones.** Order drives completion. Agents follow the layout.
- **Expecting related lists to filter themselves.** Child records appear through their reference fields.
- **Wallpapering forms with annotations.** Long warnings stop being read. Keep guidance short.
- **Editing the wrong view.** Views differ per audience. Confirm the view name in the ticket.

## Exam focus

- Explain views, sections, fields, and related lists as separate layers.
- Diagnose missing fields by view before questioning stored data.
- Use related lists through child reference fields.
- Keep annotations short and rare.

## Summary

- The vanished resolution field comes first: read the current state before changing anything.
- **A form is a view over table fields**: Form configuration involves changing the form layout and the related list layout.
- **Sections group fields and become tabs when enabled**: Create sections on forms to help group related fields together, and when tabs are enabled each section appears on its own tab.
- **Related lists show records that point back**: Related lists at the bottom of a form display records from other tables whose reference field points at the current record, such as incidents showing related problem or change entries.
- **Annotations guide without storing data**: Annotations are display text placed on a form to label areas or warn about a section.
- Prove the end state with a fresh check as the affected user where access is involved.
