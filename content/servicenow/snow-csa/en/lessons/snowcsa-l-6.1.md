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

A **UI Policy** (`sys_ui_policy`) dynamically alters field and related-list behaviour on a form in the user's browser without writing custom JavaScript. Administrators define a rule trigger with the **Condition Builder** (for example, `State is Resolved`), then configure **UI Policy Actions** (`sys_ui_policy_action`) in the related list to control specific target fields (and optionally **UI Policy Related List Actions** to show or hide entire Related Lists dynamically):

| UI Policy Action attribute | Options | Practical effect on the form |
|---|---|---|
| **Mandatory** | `True`, `False`, `Leave alone` | Prompts the user to populate the field before submitting the form |
| **Visible** | `True`, `False`, `Leave alone` | Shows or hides the field on the form layout dynamically |
| **Read only** | `True`, `False`, `Leave alone` | Prevents manual edits in the browser UI while keeping the value visible |
| **Clear the field value** | Checkbox (`true` / `false`) | Empties the field whenever the action triggers |

Careful configuration of five UI Policy header properties eliminates the majority of unexpected form defects:

- **Reverse if false**: when checked (the default), ServiceNow automatically reverses the UI Policy Actions if the condition transitions from true back to false. For instance, if an agent selects *Resolved* (`resolution_notes` becomes visible and mandatory) and then switches `State` back to *In Progress*, `Reverse if false` automatically restores `resolution_notes` to hidden and optional without needing a second negative UI Policy.
- **On load**: when checked, the condition evaluates immediately when an existing record loads in the browser, ensuring a previously resolved ticket still displays `resolution_notes` as visible and mandatory on reopen.
- **Global** and **View**: leaving **Global** checked applies the policy across every form view (Default, Workspace, Self Service). Unchecking **Global** lets you restrict the UI Policy to one named **View** so Service Desk agents see extra closure fields while portal end users keep a compact summary form.
- **Inherit**: when defining a UI Policy on an extensible parent table such as `task`, checking **Inherit** propagates the policy to child tables (`incident`, `problem`, `change_request`); unchecking it isolates the policy strictly to parent-table views.
- **Run scripts & UI Type**: optionally checking **Run scripts** exposes `Execute if true` and `Execute if false` client callbacks (`onCondition`) for lightweight messages. Meanwhile, **UI Type** (*Desktop*, *Mobile / Service Portal*, or *All*) determines whether the UI Policy runs only in classic desktop forms or across Workspace, Service Portal, and mobile interfaces too.

Notice an essential form-design rule: **every field referenced in a UI Policy condition must be present on the form layout** (even if hidden by another rule or section) so the browser form model (`g_form`) can evaluate it reliably. Also avoid leaving a field `Mandatory = True` while setting `Visible = False`; hiding a mandatory empty field traps the user on save with no visible field prompt to fix.

## UI Policies versus Data Policies versus Client Scripts

Knowing **where** a rule runs, **which channels** it covers, and **which attributes** it can change is one of the highest-yield ServiceNow CSA exam distinctions:

| Mechanism | Execution side | Applies to forms? | Applies to List Editor / Import Sets / REST APIs? | Primary purpose |
|---|---|---|---|---|
| **UI Policy** | Client (browser) | Yes (no code required) | **No** | Dynamic form guidance: Mandatory, Visible, Read-only, Clear value |
| **Client Script** | Client (browser) | Yes (JavaScript) | **No** (except `onCellEdit` for list cells) | Complex client logic, alerts, field messages, dynamic option filtering |
| **Data Policy** | **Server** (and optionally client via "Use as UI Policy on client") | Optional (when checked) | **Yes** (enforced on imports, web services, list edits, mobile) | Data integrity enforcement for **Mandatory** and **Read-only** (cannot hide fields) |
| **ACL** | **Server** | Yes | **Yes** | True security boundary controlling row and column access |

Study the **Data Policy (`sys_data_policy2`)** contrast closely. A **Data Policy** enforces **Mandatory** and **Read-only** rules on the **server** whenever a record is inserted or updated through the List Editor, Import Sets, Inbound REST/SOAP web services, or server-side scripts. Unlike a UI Policy, a Data Policy **cannot hide or show fields** (`Visible` does not exist on the server) and **cannot clear field values** in the browser. However, when you check **Use as UI Policy on client** on a Data Policy (or use the UI Action to convert between UI Policy and Data Policy), ServiceNow enforces the mandatory/read-only requirement on both the server and the browser form simultaneously, giving you consistent governance without maintaining duplicate rules.

## Recheck limits and client-side boundaries

UI Policy conditions are evaluated inside the user's browser only when a user **opens a form** (`On load`) or **changes a field on that form**. Two practical boundaries follow directly from that client execution model:

1. **Non-form updates bypass UI Policies completely**: if an incident's `state` changes to *Resolved* through the **List Editor**, an **Import Set** transform map, an inbound **Table REST API** request, or an automated **Flow / Business Rule**, the browser never loads the form and the UI Policy never runs. Whenever a rule protects mandatory business data (such as requiring `resolution_code` and `resolution_notes` whenever `State is Resolved`), enforce it on the server with a **Data Policy** (with `Use as UI Policy on client` enabled if desired, paired with a separate UI Policy strictly to control field visibility).
2. **Client-side logic is never a security boundary**: even if you check **Run scripts** inside a UI Policy to display guidance with `g_form.showFieldMsg` or mark sensitive fields `Read only` and `Visible = false` in the browser, determined users or API callers can still read or write those fields via REST APIs or browser developer tools unless server-side **ACLs** enforce access. Treat UI Policies strictly as usability and form hygiene, never as confidential access control.

The illustrative script below shows how an optional UI Policy `Execute if true` script displays non-blocking user guidance alongside declarative UI Policy Actions:

```javascript
// Optional UI Policy "Execute if true" client script for extra user guidance
function onCondition() {
  g_form.showFieldMsg('resolution_code', 'Select a resolution code before saving.', 'info');
}
```

When troubleshooting an unresponsive or conflicting form field in a sub-production `TEST` environment, use ServiceNow's built-in **Field Watcher** (right-click the field label in Classic UI and select **Watch '<field>'**) or **JavaScript Log and Field Watcher** instead of guessing which rule fired last. Field Watcher logs every UI Policy, Data Policy, and Client Script that modified `mandatory`, `readOnly`, or `display` on that column during load and change events, pinning down conflicting Order numbers in seconds. Also verify UI behavior across **both** classic desktop forms and **Service Operations Workspace / Service Portal** when **UI Type = All**, ensuring no desktop-only policy was left behind.

:::warning Order conflicts across multiple UI Policies
If two UI Policies on `incident` evaluate to true at the same time and target the same field with opposite actions (one sets `resolution_code` mandatory=true, another sets mandatory=false), the policy with the **higher Order number executes last** and wins. Keep policies scoped cleanly, ensure **UI Type** covers all active interfaces (Classic, Workspace, Portal), and audit overlapping actions with **Field Watcher** whenever a field behaves unexpectedly.
:::

:::predict Predict the gap: an administrator builds a UI Policy on `incident` making `resolution_code` mandatory when `State is Resolved`, and tests it manually on the Incident form. Later, an external monitoring tool resolves incidents through the Table REST API with `resolution_code` left blank, and ServiceNow accepts the records. Why did the UI Policy fail to stop the API call?
**UI Policies run only in the user's browser on forms.** They do not execute on REST API writes, Import Sets, or server scripts. Enforcing mandatory `resolution_code` across both forms and APIs requires a server-side **Data Policy** (or a `before` Business Rule).
:::

:::exam-lens CSA UI Policy checkpoints
- Choose a **UI Policy** (no-code Condition Builder + UI Policy Actions) before writing a Client Script when you only need to set **Mandatory**, **Visible**, **Read-only**, or **Clear value** on a form.
- Configure **Reverse if false**, **On load**, **Global / View**, **Inherit**, and **UI Type** (`All` vs `Desktop`) deliberately to prevent view mismatches and lingering field locks.
- Remember that **UI Policies run client-side on forms only**; use **Data Policies** (which enforce Mandatory and Read-only on the server across APIs, imports, and list edits, and can mirror to the client) for true data integrity.
- Never treat hiding or locking a field in a UI Policy as security; enforce confidentiality with **ACLs**.
:::
