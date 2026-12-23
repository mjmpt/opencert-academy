---
id: snowcsa-l-6.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.3]
lang: en
title: "Apply scripting fundamentals on the client and server"
summary: "Read and write safe client and server JavaScript, use Glide APIs correctly, and choose the right execution context for each task."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/scripting-landing.html
    title: "Scripting (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["scripting"]
  - url: https://www.servicenow.com/docs/r/api-reference/c_GlideFormAPI.html
    title: "GlideForm g_form client API (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["GlideForm"]
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/client-scripts.html
    title: "Client scripts (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["run JavaScript on the client"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code review triage: two custom scripts failed during user acceptance testing. The first is a Client Script that tries to query the `cmdb_ci` table synchronously with `GlideRecord` and stalls the agent's browser. The second is a Before Business Rule that calls `g_form.setVisible('work_notes', false)` and throws a `ReferenceError` on save. Both bugs share one root cause: mixing **client-side** and **server-side** Glide APIs.
:::

## Sorting every scripting task into Client versus Server

Before writing a single line of JavaScript in ServiceNow, classify whether the requirement controls **browser form experience** or **database records and enforcement**:

| Context | Runs where | Trigger types | Core Glide APIs | What it MUST and MUST NOT do |
|---|---|---|---|---|
| **Client-side** | User's web browser | Client Scripts (`onLoad`, `onChange`, `onSubmit`, `onCellEdit`), UI Policy scripts | `g_form` (`GlideForm`), `g_user` (`GlideUser`), `GlideAjax` (async call to server) | **Must**: instant field feedback, messages, show/hide, dynamic mandatory. **Must not**: direct DB queries or security enforcement |
| **Server-side** | ServiceNow application node | Business Rules, Script Includes, Scheduled Jobs, Flow script actions | `GlideRecord`, `GlideAggregate`, `gs` (`GlideSystem`), `current`, `previous` | **Must**: read/write tables, validate data before save, enforce business rules. **Must not**: call `g_form` or `alert()` |

When a form genuinely needs server data dynamically while an agent is typing (for example, fetching a caller's VIP SLA tier from another table), split the hybrid design deliberately: the **Client Script** calls a **Client-callable Script Include** asynchronously using **`GlideAjax`** (or reads data preloaded into `g_scratchpad` by a `Display` Business Rule).

## Interactive lab: write a clean `onChange` Client Script

Fix the form guidance script below so it runs cleanly in the browser when `priority` changes to `1` (Critical): make `assignment_group` mandatory using `g_form.setMandatory`, show an inline field warning using `g_form.showFieldMsg`, and keep all server-only APIs (`GlideRecord`, `gs`) out of the browser script.

```oca-lab
{
  "id": "snowcsa-l-6-3-client-onchange",
  "type": "code",
  "lang": "javascript",
  "file": "priority_onchange_client.js",
  "title": "Client-side onChange script with GlideForm (g_form)",
  "prompt": "Complete onChange(control, oldValue, newValue, isLoading): (1) exit early if isLoading || newValue === '', (2) when newValue == '1', call g_form.setMandatory('assignment_group', true) and g_form.showFieldMsg('assignment_group', 'Critical incidents require an assignment group.', 'error'), (3) do not call GlideRecord or gs.info in client code.",
  "trademark": "Simulated ServiceNow GlideForm client script exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "starter": "function onChange(control, oldValue, newValue, isLoading) {\n  if (isLoading || newValue === '') {\n    return;\n  }\n  // TODO: when newValue == '1', make assignment_group mandatory and show a field message\n\n}",
  "hint": "if (newValue == '1') { g_form.setMandatory('assignment_group', true); g_form.showFieldMsg('assignment_group', 'Critical incidents require an assignment group.', 'error'); }",
  "tests": [
    {
      "name": "Checks for Priority 1 (newValue == '1')",
      "mustMatch": "newValue\\s*===?\\s*['\"]?1['\"]?",
      "okMsg": "Branches accurately when priority changes to 1.",
      "failMsg": "Check whether newValue equals '1' before applying the Critical rule."
    },
    {
      "name": "Uses g_form.setMandatory on assignment_group",
      "mustMatch": "g_form\\.setMandatory\\(\\s*['\"]assignment_group['\"]\\s*,\\s*true\\s*\\)",
      "okMsg": "Marks assignment_group mandatory on the browser form via GlideForm.",
      "failMsg": "Call g_form.setMandatory('assignment_group', true)."
    },
    {
      "name": "Displays inline guidance via g_form.showFieldMsg",
      "mustMatch": "g_form\\.showFieldMsg\\(\\s*['\"]assignment_group['\"]",
      "okMsg": "Shows a clear field-level message to guide the agent.",
      "failMsg": "Call g_form.showFieldMsg('assignment_group', ..., 'error')."
    }
  ],
  "diagnostics": [
    {
      "match": "GlideRecord",
      "why": "Do not run synchronous GlideRecord queries in Client Scripts: they block the browser thread and degrade performance. Use GlideAjax with a Script Include or g_scratchpad from a Display Business Rule instead."
    },
    {
      "match": "\\bgs\\.",
      "why": "gs (GlideSystem) is a server-side API and is undefined in browser Client Scripts. Use g_form.addInfoMessage or g_form.showFieldMsg on the client."
    },
    {
      "match": "current\\.",
      "why": "current is a server-side GlideRecord object available in Business Rules, not in Client Scripts. Use g_form.getValue() and g_form.setValue() in the browser."
    }
  ]
}
```

## The core `GlideRecord` pattern on the server

On the server side, **`GlideRecord`** is the standard API for querying, reading, inserting, and updating rows using exact **column names** from `sys_dictionary`:

```javascript
// Server-side GlideRecord pattern (Business Rule or Script Include)
var inc = new GlideRecord('incident');
inc.addQuery('active', true);
inc.addQuery('priority', 1);
inc.query();
while (inc.next()) {
  gs.info(inc.getValue('number') + ' caller=' + inc.getDisplayValue('caller_id'));
}
```

Notice the habit of calling **`getValue('field')`** (returns a plain JavaScript string) instead of storing raw `GlideElement` references across loop iterations, and **`getDisplayValue('caller_id')`** when you need the human-readable name instead of a 32-character `sys_id`.

## Understanding the four Client Script types

- **`onLoad`**: executes once as the form finishes rendering, before the user interacts with fields.
- **`onChange`**: executes whenever a specific watched field changes value. Always guard with `if (isLoading || newValue === '') return;` when you only want to react to user edits after initial load.
- **`onSubmit`**: executes right when the user clicks Save/Submit; returning `false` cancels form submission in the browser.
- **`onCellEdit`**: executes when a user modifies a field directly inside a **List** cell (ordinary `onChange` scripts do not fire in list view).

:::warning Configure before you script
Every custom script adds maintenance and upgrade review cost. Before creating a Client Script, ask whether a declarative **UI Policy** handles the requirement without code. Before writing a server Business Rule, ask whether a **Data Policy** or **Flow Designer** flow achieves the same outcome cleanly.
:::

:::predict Predict the error: a developer copies `g_form.setValue('caller_id', parentGr.getValue('caller_id'));` into a `Before` Business Rule on `incident`. What happens when an agent saves an incident?
**The server script throws a runtime error (`g_form is not defined`).** `g_form` (`GlideForm`) exists strictly inside the user's web browser. In a server-side Business Rule, assign the field directly on the server record object using `current.setValue('caller_id', parentGr.getValue('caller_id'));`.
:::

:::exam-lens CSA Client and Server Scripting checkpoints
- Keep **client-side APIs** (`g_form`, `g_user`) in Client Scripts / UI Policies, and **server-side APIs** (`GlideRecord`, `gs`, `current`, `previous`) in Business Rules / Script Includes.
- Know the four Client Script types (`onLoad`, `onChange`, `onSubmit`, `onCellEdit`) and remember `isLoading` checks in `onChange`.
- For hybrid browser-to-server data lookups, use asynchronous **`GlideAjax`** calling a client-callable **Script Include** (or a `Display` Business Rule with `g_scratchpad`), never synchronous `GlideRecord` in the browser.
- Always prefer declarative tools (UI Policies, Data Policies, Flow Designer) before writing custom scripts.
:::
