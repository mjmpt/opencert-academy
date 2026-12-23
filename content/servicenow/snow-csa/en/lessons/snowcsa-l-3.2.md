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

:::brief Incident-Form Ticket: Resolution Code Vanished After Yesterday's Layout Edit
Service desk analysts report that the **Resolution code** field disappeared from the Incident form right after a form cleanup, fearing historical resolution data was wiped. Inspecting **Configure > Form Layout** on the `Default view` shows the field was merely moved out of the `Resolution Information` section while every stored database value remains completely intact.
:::

## Four distinct layers of a ServiceNow form

| Form Layer | What It Controls | Stored Where | Impact of Editing |
|---|---|---|---|
| **Table Field (Dictionary)** | Underlying column, data type, max length, stored values (`sys_dictionary`) | Table database schema | Deleting a field from Dictionary deletes data; hiding it on a form **never** deletes data |
| **Form View (`sys_ui_view`)** | Audience-specific layout (`Default view`, `Self Service`, `Major Incident`, `Workspace`) | UI View metadata | Editing `Default view` does **not** automatically change `Self Service` view |
| **Form Sections** | Logical field groupings (`Notes`, `Related Records`, `Resolution Information`); render as **tabs** when Tabbed Forms are enabled | Form Section metadata | Controls reading order and agent completion flow |
| **Related Lists** | Bottom-of-form child lists driven by **Reference fields** pointing back to the current record (e.g., Child Incidents, Affected CIs, Task SLAs) | Related List layout per view | Clicking **New** inside a Related List auto-populates the linking reference field on the child record |
| **Form Annotations** | Read-only helper banners/dividers on the form | View definition only | **Stores zero data**; keep rare and concise so agents actually read warnings |

## Form Design vs Form Layout vs Form Builder

ServiceNow gives administrators three main editors for configuring forms (all captured inside Update Sets when edited in DEV):
- **Configure > Form Design**: drag-and-drop canvas for arranging fields, creating new sections, adding field types directly onto a table, and switching between views cleanly.
- **Configure > Form Layout**: classic slushbucket interface (`Available` <-> `Selected`), especially handy for **dot-walking** fields from referenced parent tables onto a form (e.g., pulling `Caller.Location` onto the Incident form) and creating new fields quickly.
- **Form Builder** (Next Experience): modern visual workspace for editing both Core UI and Workspace views side by side.
- **Configure > Related Lists**: separate slushbucket controlling which child tables appear at the bottom of the form (and **Configure > List Layout** inside a related list sets that related list's columns).

## Restoring `Resolution code` safely and verifying intact data

```text
1. Open an Incident record and confirm the active View name in the form header (Default view).
2. Open Form Context Menu > Configure > Form Layout (or Form Design).
3. Select Section: "Resolution Information" (verify View name is "Default view").
4. Move "Resolution code" from Available back into Selected right beside "Resolution notes" -> Save.
5. Open an older resolved Incident in a fresh session (and check incident.list) to confirm
   stored values render immediately and Related Lists (e.g., Problem / Task SLAs) remain intact.
```

### Why field order and view selection matter operationally

Placing required fields near the top of a section in the exact chronological sequence an analyst works (Caller -> Category/Service -> Assignment -> Work Notes -> Resolution) cuts incomplete submissions. Always coordinate section reordering with the **process owner** and record the exact **View name + Section name** in your change ticket so no one accidentally edits `Self Service` when analysts use `Default view` or `Workspace`.

:::predict Diagnose before checking: if an administrator removes `Business service` from `Incident`'s `Default view` using Form Design, what happens to existing `Business service` values stored on 50,000 closed incidents?
**Nothing is lost.** Removing a field from a form view only removes it from that visual layout; the column stays in `sys_dictionary`, all 50,000 database values remain intact, lists/reports still display them, and other views (such as `Major Incident` or `Workspace`) continue showing the field normally.
:::

:::warning Common form configuration pitfalls on ServiceNow CSA
- **Panicking that data was deleted when a field disappears from a form**: check the **View name** and **Form Layout** first; hiding a field on a view never deletes table data.
- **Editing the wrong View**: changes made to `Default view` do not fix a missing field inside `Self Service` or `Workspace` view.
- **Expecting a Related List to exist without a Reference field (or M2M relationship)**: Related Lists work strictly because child records hold a Reference field pointing back to the parent record.
- **Overusing Form Annotations**: annotations store no data; plastering long warning banners on every section creates banner blindness.
- **Forgetting that Personalize Form (user icon) hides optional fields per user**: if only one agent is missing a non-mandatory field on a form, check their **Personalize Form** checkboxes before changing shared Form Layout.
:::

:::exam-lens ServiceNow CSA objective snc-3.2 form anatomy checklist
- Distinguish Table Dictionary fields (data storage), **Views** (audience layouts), **Sections** (field groupings / tabs), **Related Lists** (child records linked via Reference fields), and **Annotations** (display-only text).
- Use **Form Design**, **Form Layout** (including dot-walking), **Form Builder**, and **Configure > Related Lists** cleanly inside the correct View.
- Diagnose missing fields by checking Personalize Form (single user) vs View layout (all users in that view) vs UI Policy / ACL rules before questioning stored data.
:::
