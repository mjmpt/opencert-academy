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

:::brief Incident postmortem: whenever an agent resolves a P1 incident, the form stalls for ten seconds and throws a transaction error, or silently overwrites `resolution_notes`. Investigation reveals an **After Business Rule** on `incident` calling `current.update()` without a recursion guard, plus duplicated resolution logic copied across three separate rules. Your task is to choose the correct Business Rule timing, eliminate recursive `current.update()` calls, and centralize shared logic in a **Script Include**.
:::

## Choosing Business Rule timing (`When to run`)

A **Business Rule** (`sys_script`) is a server-side rule that executes during database **CRUD** operations (`Insert`, `Update`, `Delete`, `Query`) or when a record is displayed. Because Business Rules run on the server, they fire consistently across forms, list edits, imports, and REST APIs.

Selecting the right **When** option determines whether the rule modifies the current saving record, updates related records, or runs asynchronously in the background:

| When | Execution point | Primary job | Key rule of thumb |
|---|---|---|---|
| **Before** | Synchronously **before** the database write | Validate input (`current.setAbortAction(true)`) or set field values on `current` | Never call `current.update()`; the pending save persists your changes automatically |
| **After** | Synchronously **after** the database write | Update **related** records (child tasks, parent problem), fire events, or log metrics | Never call `current.update()` on `current` or you risk an infinite update loop |
| **Async** | Queued as a scheduled job **after** commit | Heavy calculations, SLA updates, or outbound integrations that should not block the user's browser | `previous` is not available; design for slight delay |
| **Display** | Before a form renders to the browser | Populate `g_scratchpad` with server data so client scripts do not need extra server lookups | Read-only enrichment; do not mutate database records on display |

## Interactive lab: fix a recursive Business Rule

The starter script below was written as an **After** Business Rule that mutates `current` and calls `current.update()`, causing recursive re-execution on every save. Refactor it into a clean **Before** Business Rule that calls a reusable Script Include (`ResolutionHelper`), sets `resolution_code` directly on `current` when empty, and removes the recursive `current.update()` call.

```oca-lab
{
  "id": "snowcsa-l-6-1b-before-br",
  "type": "code",
  "lang": "javascript",
  "file": "set_resolution_code_before.js",
  "title": "Refactor a recursive Business Rule into a safe Before rule",
  "prompt": "Rewrite executeRule(current, previous) for a BEFORE Business Rule: (1) instantiate new ResolutionHelper(), (2) check if current.resolution_code.nil() or !current.getValue('resolution_code'), (3) set current.setValue('resolution_code', helper.defaultCode(current)) without calling current.update().",
  "trademark": "Simulated ServiceNow server-side Business Rule exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "starter": "(function executeRule(current, previous) {\n  // BUG: Calling current.update() inside a Business Rule triggers recursion\n  if (current.getValue('state') == '6') {\n    current.setValue('resolution_code', 'Solved (Permanently)');\n    current.update();\n  }\n})(current, previous);",
  "hint": "var helper = new ResolutionHelper(); if (current.getValue('state') == '6' && current.resolution_code.nil()) { current.setValue('resolution_code', helper.defaultCode(current)); }",
  "tests": [
    {
      "name": "Delegates shared logic to Script Include ResolutionHelper",
      "mustMatch": "new\\s+ResolutionHelper\\s*\\(\\s*\\)",
      "okMsg": "Reuses centralized server logic via ResolutionHelper Script Include.",
      "failMsg": "Instantiate new ResolutionHelper() instead of hardcoding duplicate logic."
    },
    {
      "name": "Guards against overwriting an existing resolution_code",
      "mustMatch": "(resolution_code\\.nil\\(\\)|!\\s*current\\.getValue\\(['\"]resolution_code['\"]\\)|current\\.getValue\\(['\"]resolution_code['\"]\\)\\s*===?\\s*['\"]['\"])",
      "okMsg": "Checks whether resolution_code is empty before setting a default.",
      "failMsg": "Add a guard checking that resolution_code is empty before overwriting it."
    },
    {
      "name": "Sets resolution_code using helper.defaultCode",
      "mustMatch": "current\\.setValue\\(\\s*['\"]resolution_code['\"]\\s*,\\s*[a-zA-Z_$][a-zA-Z0-9_$]*\\.defaultCode\\(",
      "okMsg": "Sets resolution_code directly on current during the Before save pipeline.",
      "failMsg": "Call current.setValue('resolution_code', helper.defaultCode(current))."
    }
  ],
  "diagnostics": [
    {
      "match": "current\\.update\\s*\\(",
      "why": "Remove current.update(): calling current.update() inside a Business Rule re-triggers Business Rules on the same table and causes infinite recursion or double updates. In a Before rule, fields set on current save automatically."
    },
    {
      "match": "g_form\\.",
      "why": "g_form is a client-side browser API and does not exist in server-side Business Rules. Use current.getValue / current.setValue on the server."
    }
  ]
}
```

## Tight conditions, execution order, and Script Includes

- **Filter early with Condition Builder**: always restrict **When to run** (`Insert`, `Update`) and explicit field conditions (`State changes to Resolved`) so the rule skips irrelevant saves. A Business Rule with blank conditions executes on every record transaction forever, dragging down instance performance.
- **Read execution Order during debugging**: when multiple Business Rules run at the same timing (`Before` or `After`), ServiceNow executes them in ascending **Order** (default `100`). Lower numbers run first; higher numbers run last and can overwrite earlier assignments.
- **Centralize reusable code in Script Includes (`sys_script_include`)**: Script Includes store modular server-side JavaScript classes or functions that run **only when explicitly called** by a Business Rule, Flow action, Scheduled Job, or `GlideAjax` client call. One Script Include replaces copy-pasted logic scattered across tables, ensuring a single bug fix updates every caller. Pay attention to **Accessible from** (`This application scope only` vs `All application scopes`) and **Client callable** (only enable when exposing a vetted `GlideAjax` endpoint).

:::warning Never use `current.update()` in a Before or After Business Rule
Calling `current.update()` inside a `Before` rule commits the record early and runs all Business Rules a second time. Calling it inside an `After` rule re-fires the `Update` cycle recursively until the platform aborts the transaction. To change fields on `current`, move the logic into a **Before** Business Rule so the platform's own save persists the values in a single database write.
:::

:::predict Predict the right timing: when a Major Incident is closed, you need to call an external webhook endpoint that takes up to 4 seconds to respond. Should you put that outbound REST call in a `Before` Business Rule, an `After` Business Rule, or an `Async` Business Rule (or Flow)?
**An `Async` Business Rule (or asynchronous Flow).** Both `Before` and `After` rules run **synchronously** inside the user's save transaction, freezing the agent's browser for 4 seconds (or timing out the save if the external API is slow). `Async` defers the outbound call to a background job after the database commit completes.
:::

:::exam-lens CSA Business Rules and Script Includes checkpoints
- Business Rules execute **server-side** on CRUD (`Insert`, `Update`, `Delete`, `Query`) and `Display` events.
- Know the four timings cold: **Before** (modify/validate `current` before save), **After** (update related records after save), **Async** (deferred heavy/external work after commit), **Display** (populate `g_scratchpad` before form load).
- Avoid `current.update()` inside Business Rules to prevent recursive loops and double database writes.
- Use **Script Includes** for reusable, on-demand server-side JavaScript functions/classes instead of duplicating code across Business Rules.
:::
