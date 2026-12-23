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

:::brief Form hygiene request: the Incident Management lead wants `resolution_code` and `resolution_notes` to stay hidden while an incident is New or In Progress, then immediately appear and become mandatory the moment an agent changes `state` to Resolved. Your job is to configure a declarative **UI Policy** with **UI Policy Actions**, verify its client-side recheck limits, and pair it with server-side enforcement for API and list-editor writes.
:::

## Declarative form control with UI Policies and UI Policy Actions

A **UI Policy** (`sys_ui_policy`) dynamically changes field behaviour on a form in the browser without requiring custom JavaScript. Administrators define a filter using the **Condition Builder** (for example, `State is Resolved`), then add **UI Policy Actions** (`sys_ui_policy_action`) in the related list to control specific fields:

| UI Policy Action attribute | Options | Practical effect on the form |
|---|---|---|
| **Mandatory** | `True`, `False`, `Leave alone` | Prompts the user to populate the field before submitting the form |
| **Visible** | `True`, `False`, `Leave alone` | Shows or hides the field on the form layout dynamically |
| **Read only** | `True`, `False`, `Leave alone` | Prevents manual edits in the browser UI while keeping the value visible |
| **Clear the field value** | Checkbox (`true` / `false`) | Empties the field whenever the action triggers |

Two UI Policy settings prevent subtle bugs:
- **Reverse if false**: when checked (default), ServiceNow automatically reverses the UI Policy Actions if the user changes `State` back from Resolved to In Progress, preventing stale mandatory flags from lingering.
- **On load**: when checked, the condition evaluates immediately when an existing record loads, not only when a user edits a field.
- **Global**: applies the policy across all form views unless you uncheck Global and target one specific View.

## UI Policies versus Data Policies versus Client Scripts

Knowing **where** a rule executes is one of the highest-yield CSA exam distinctions:

| Mechanism | Execution side | Applies to forms? | Applies to List Editor / Import Sets / REST APIs? | Primary purpose |
|---|---|---|---|---|
| **UI Policy** | Client (browser) | Yes (no code required) | **No** | Dynamic form guidance: Mandatory, Visible, Read-only, Clear value |
| **Client Script** | Client (browser) | Yes (JavaScript) | **No** (except `onCellEdit` for list cells) | Complex client logic, alerts, field messages, dynamic option filtering |
| **Data Policy** | **Server** (and optionally client via "Use as UI Policy on client") | Optional (when checked) | **Yes** (enforced on imports, web services, list edits, mobile) | Data integrity enforcement for **Mandatory** and **Read-only** (cannot hide fields) |
| **ACL** | **Server** | Yes | **Yes** | True security boundary controlling row and column access |

## Recheck limits and client-side boundaries

UI Policy conditions are evaluated in the browser when a user **manually changes a field on a form** (or on form load when configured). Two constraints follow directly:

1. **Non-form changes bypass UI Policies**: if a record's `state` is updated to Resolved via the **List Editor**, an **Import Set**, a **REST API**, or a server-side script, the UI Policy never runs. Pair required-data UI Policies with a **Data Policy** (or convert a UI Policy to a Data Policy) whenever data integrity must hold across all channels.
2. **Client logic is never security**: even if you check **Run scripts** inside a UI Policy to display a `g_form.showFieldMsg` warning, hiding or locking a field in the browser never protects sensitive data. A user can inspect payloads or call table APIs directly unless a server-side **ACL** protects that field.

```javascript
// Optional UI Policy "Execute if true" client script for extra user guidance
function onCondition() {
  g_form.showFieldMsg('resolution_code', 'Select a resolution code before saving.', 'info');
}
```

:::warning Order conflicts across multiple UI Policies
If two UI Policies on `incident` evaluate to true at the same time and target the same field with opposite actions (one sets `resolution_code` mandatory=true, another sets mandatory=false), the policy with the **higher Order number executes last** and wins. Keep policies scoped cleanly and audit overlapping actions whenever a field behaves unexpectedly.
:::

:::predict Predict the gap: an administrator builds a UI Policy on `incident` making `resolution_code` mandatory when `State is Resolved`, and tests it manually on the Incident form. Later, an external monitoring tool resolves incidents through the Table REST API with `resolution_code` left blank, and ServiceNow accepts the records. Why did the UI Policy fail to stop the API call?
**UI Policies run only in the user's browser on forms.** They do not execute on REST API writes, Import Sets, or server scripts. Enforcing mandatory `resolution_code` across both forms and APIs requires a server-side **Data Policy** (or a `before` Business Rule).
:::

:::exam-lens CSA UI Policy checkpoints
- Choose a **UI Policy** (no-code Condition Builder + UI Policy Actions) before writing a Client Script when you only need to set **Mandatory**, **Visible**, **Read-only**, or **Clear value** on a form.
- Enable **Reverse if false** so field states reset cleanly when a user changes the trigger field back.
- Remember that **UI Policies run client-side on forms only**; use **Data Policies** to enforce Mandatory and Read-only on the server across APIs, imports, and list edits.
- Never treat hiding a field in a UI Policy as security; enforce confidentiality with **ACLs**.
:::
