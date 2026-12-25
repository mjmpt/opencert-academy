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

Before writing a single line of JavaScript in ServiceNow, classify whether your automation controls the **interactive browser form** or **server-side database records and validation**. Client code runs inside the user's browser against loaded DOM form fields, whereas server code runs inside the ServiceNow application node with direct access to database tables and system services:

| Context | Runs where | Trigger types | Core Glide APIs | What it MUST and MUST NOT do |
|---|---|---|---|---|
| **Client-side** | User's web browser | Client Scripts (`onLoad`, `onChange`, `onSubmit`, `onCellEdit`), UI Policy scripts | `g_form` (`GlideForm`), `g_user` (`GlideUser`), `GlideAjax` (async call to server) | **Must**: instant field feedback, messages, show/hide, dynamic mandatory. **Must not**: direct DB queries or security enforcement |
| **Server-side** | ServiceNow application node | Business Rules, Script Includes, Scheduled Jobs, Flow script actions | `GlideRecord`, `GlideAggregate`, `gs` (`GlideSystem`), `current`, `previous` | **Must**: read/write tables, validate data before save, enforce business rules. **Must not**: call `g_form` or `alert()` |

On the client side, **`g_form` (`GlideForm`)** provides clean form manipulation methods such as `getValue()`, `setValue()`, `setMandatory()`, `setReadOnly()`, `setVisible()` (leaves empty form space vs `setDisplay()`, which collapses space), `addOption()` / `removeOption()`, and `showFieldMsg()`. Notice an easy optimization when setting Reference fields in `g_form`: passing the display name alongside the `sys_id` (`g_form.setValue('caller_id', userId, userName)`) avoids forcing an extra background lookup to resolve the display label. Meanwhile, **`g_user` (`GlideUser`)** exposes quick session helpers like `g_user.userID`, `g_user.userName`, and `g_user.hasRole('itil')` (bearing in mind `hasRole` also returns true for `admin`, whereas `hasRoleExactly` checks strictly without admin override). Treat `g_user` checks strictly as UI convenience rather than access control.

When a form genuinely needs dynamic server data while an agent edits fields (for example, checking a caller's VIP SLA tier or active asset count in another table), never run `GlideRecord` or synchronous `getXMLWait()` in the browser. Both block the browser UI thread and fail inside Service Portal and Next Experience workspaces. Instead, pair an asynchronous **`GlideAjax`** call (`getXMLAnswer(callback)` or `getXML(callback)`) with a vetted **Client-callable Script Include** extending `AbstractAjaxProcessor`, or preload read-only context into **`g_scratchpad`** via a `Display` Business Rule when the form first loads.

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

Notice how clean that separation is: the browser script checks `isLoading` first, evaluates `newValue`, updates `g_form` directly with zero synchronous server latency, and shows an inline field guidance prompt right beside `assignment_group`. Remember that `g_form` messages and mandatory checks protect form usability only; pair critical data rules with a server-side **Data Policy** or **Before Business Rule** whenever REST APIs or Import Sets can write to the same table.

## The core `GlideRecord` pattern on the server

On the server side, **`GlideRecord`** is the foundational API for querying, reading, inserting, and updating database tables using exact **column names** from `sys_dictionary`. The illustrative server script below demonstrates querying active Priority 1 incidents cleanly:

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

Three server-side habits separate reliable scripts from slow, buggy ones:

1. **Always call `getValue('field')` and `getDisplayValue('field')`**: in server-side JavaScript, reading `inc.number` directly returns a mutable `GlideElement` reference rather than a primitive string. If you push `inc.number` into an array inside a `while (inc.next())` loop, every array slot ends up pointing to the final row's value. Calling `inc.getValue('number')` returns a clean string primitive, while `inc.getDisplayValue('caller_id')` resolves the referenced user's readable name rather than a raw 32-character `sys_id`.
2. **Use `GlideAggregate` when you only need counts or sums**: calling `inc.query()` followed by `inc.getRowCount()` pulls every matching record and column across the database connection just to count rows. **`GlideAggregate`** with `addAggregate('COUNT')` executes `SELECT COUNT(*)` inside the database engine and returns only the aggregate integer. Similarly, use `setLimit(1)` whenever you only need to verify existence via `hasNext()`.
3. **Avoid `GlideRecord` name collisions and unsafe bulk updates**: name your variables descriptively (`inc`, `chgGr`) rather than shadowing global `gr` or `current`, and check **GlideSystem (`gs`)** helpers such as `gs.getUserID()`, `gs.hasRole()`, `gs.info()`, and `gs.addErrorMessage()` rather than reinventing session utilities.

### Hybrid patterns: `GlideAjax` and `Display` Business Rules

When a client script genuinely needs server-derived values (such as calculating open P1 tickets for the selected CI or checking a caller's support contract tier), keep browser rendering responsive using asynchronous **`GlideAjax`**:

1. Create a **Client callable Script Include** extending `AbstractAjaxProcessor`, reading parameters safely with `this.getParameter('sysparm_<name>')`, querying via `GlideRecord` or `GlideRecordSecure`, and returning a compact string or JSON payload.
2. In the Client Script, instantiate `new GlideAjax('<ScriptIncludeName>')`, append `ga.addParam('sysparm_name', '<method>')` plus input parameters, and call `ga.getXMLAnswer(callback)` so the browser handles the response asynchronously without freezing the form.
3. For static form-load context known when opening the record, populate `g_scratchpad` inside a **`Display` Business Rule** instead so the `onLoad` Client Script reads it with zero extra network calls.

## Understanding the four Client Script types

Every Client Script (`sys_script_client`) must match one of four browser execution hooks and specify the right **UI Type** (*Desktop*, *Mobile / Service Portal*, or *All*) plus **Inherited** behavior if defined on a parent table like `task`:

- **`onLoad()`**: executes once as the form finishes rendering before the user edits fields. Ideal for initial form banners or field-option filtering based on `g_scratchpad`.
- **`onChange(control, oldValue, newValue, isLoading, isTemplate)`**: executes whenever a single watched field changes value (including during initial load). Always guard with `if (isLoading || newValue === '') return;` whenever logic should react only to deliberate user changes after load rather than misfiring every time an existing record opens. Note `isTemplate` indicates whether a template populated the change.
- **`onSubmit()`**: executes right as the user clicks Save, Update, or Submit. Returning `false` cancels submission in the browser so you can run multi-field cross-checks before data leaves the client.
- **`onCellEdit(sysIDs, table, oldValues, newValue, callback)`**: executes when an analyst edits a field directly inside a **List** cell (`onChange` does not run in lists). Remember that `onCellEdit` receives an array of selected `sysIDs` and concludes asynchronously by invoking `callback(true)` to save or `callback(false)` to reject the cell edit.

:::warning Configure before you script
Every custom script introduces ongoing maintenance, performance scrutiny, and upgrade skip review cost. Before creating a Client Script, confirm whether a declarative **UI Policy** handles the requirement without code. Before writing a server Business Rule, ask whether a **Data Policy** or **Workflow Studio Flow** achieves the same result declaratively and transparently.
:::

:::predict Predict the error: a developer copies `g_form.setValue('caller_id', parentGr.getValue('caller_id'));` into a `Before` Business Rule on `incident`. What happens when an agent saves an incident?
**The server script throws a runtime error (`g_form is not defined`).** `g_form` (`GlideForm`) exists strictly inside the user's web browser. In a server-side Business Rule, assign the field directly on the server record object using `current.setValue('caller_id', parentGr.getValue('caller_id'));`.
:::

:::exam-lens CSA Client and Server Scripting checkpoints
- Keep **client-side APIs** (`g_form`, `g_user`, `GlideAjax`) in Client Scripts / UI Policies, and **server-side APIs** (`GlideRecord`, `GlideAggregate`, `gs`, `current`, `previous`) in Business Rules / Script Includes / Scheduled Jobs.
- Know the four Client Script types (`onLoad`, `onChange`, `onSubmit`, `onCellEdit`), check **UI Type** (`All` vs `Desktop`), and remember `isLoading` guards in `onChange`.
- Use **`getValue()` / `getDisplayValue()`** inside `GlideRecord` loops and choose **`GlideAggregate`** instead of `getRowCount()` for counting records.
- For browser-to-server data lookups, use asynchronous **`GlideAjax`** calling a client-callable **Script Include** (or `Display` Business Rule with `g_scratchpad`), never synchronous client `GlideRecord` or `getXMLWait()`.
:::
