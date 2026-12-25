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

:::brief Incident postmortem: whenever an agent resolves a P1 incident, the form stalls for ten seconds and throws a transaction error, or silently overwrites `resolution_code`. Investigation reveals an **After Business Rule** on `incident` calling `current.update()` without a recursion guard, plus duplicated resolution logic copied across three separate rules. Your task is to choose the correct Business Rule timing, eliminate recursive `current.update()` calls, and centralize shared logic in a **Script Include**. `ResolutionHelper` and `resolution_code` are supplied simulation names; verify the real Dictionary field names in your instance before implementation.
:::

## Choosing Business Rule timing (`When to run`)

A **Business Rule** (`sys_script`) is a server-side rule that executes on the application server whenever records on a table are queried, displayed, inserted, updated, or deleted (**CRUD**). Because Business Rules execute inside the server data pipeline rather than inside the browser DOM, they apply consistently whether a ticket arrives from a Service Portal form, Classic UI, Workspace, List Editor, Import Set, or Inbound Table REST API. Note that if a Business Rule only needs simple static field updates or state triggers with no code, you can often use its **Actions** tab (**Set field values** and **Add message**) declaratively without opening the **Advanced** script editor.

Selecting the right **When** timing determines whether your logic inspects `current` prior to commit, updates downstream records after commit, runs asynchronously in the background, or enriches form loading:

| When | Execution point | Primary job | Key rule of thumb |
|---|---|---|---|
| **Before** | Synchronously **before** the database write | Validate input (`current.setAbortAction(true)`) or set field values on `current` | Never call `current.update()`; the pending save persists your changes automatically |
| **After** | Synchronously **after** the database write | Update **related** records (child tasks, parent problem), fire events, or log metrics | Never call `current.update()` on `current` or you risk an infinite update loop |
| **Async** | Queued as a scheduled job **after** commit | Heavy calculations, SLA updates, or outbound integrations that should not block the user's browser | `previous` is not available; design for slight delay |
| **Display** | Before a form renders to the browser | Populate `g_scratchpad` with server data so client scripts do not need extra server lookups | Read-only enrichment; do not mutate database records on display |

Pay close attention to the five CRUD operations and global objects exposed at each stage:

- **`Before` rules (`Insert`, `Update`, `Delete`)** expose both `current` (the proposed values about to be written) and `previous` (the prior database values on updates). Calling `current.setAbortAction(true)` paired with `gs.addErrorMessage(...)` cleanly cancels an invalid save across UI and API callers alike.
- **`Before Query` rules (`Query` operation)** execute right before a database `SELECT` runs, letting administrators append `current.addQuery(...)` filters (such as limiting visible records for non-ITIL interactive sessions) so unauthorized rows are filtered before pagination without leaking row-removal security warnings. Remember that Query Business Rules complement **ACLs** for list scoping; they never replace ACLs for column-level or API protection.
- **`After` rules** run inside the user's transaction immediately after the database write succeeds, making them ideal for synchronous updates on **related** records (for example, closing child tasks or rolling a comment onto a linked Problem) where the user expects to see the updated related list right after the page reloads.
- **`Async` rules** create a `sys_trigger` background job processed by a background worker after commit, freeing the user's browser immediately. Because execution happens asynchronously later, **`previous` is not available** in Async scripts, so guard conditions (such as `State changes to Closed`) must evaluate cleanly before the job is queued.
- **`Display` rules** execute right before rendering a form to populate properties on **`g_scratchpad`** (such as `g_scratchpad.hasOpenMajorIncident = ...`). Client Scripts (`onLoad` / `onChange`) then inspect `g_scratchpad` instantaneously without firing extra `GlideAjax` server round trips.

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

Study what the refactored rule accomplishes in one clean pass: it instantiates `ResolutionHelper` from a central Script Include, guards against clobbering an agent's chosen `resolution_code` via `.nil()`, writes the default onto `current`, and lets the native `Before` pipeline commit that value in a single database transaction with zero extra updates.

## Tight conditions, execution order, and Script Includes

- **Filter early with Condition Builder**: always restrict **When to run** (`Insert`, `Update`, `Delete`) and explicit field transitions (`State changes to Resolved` rather than `State is Resolved`) so the rule only runs on the exact event that needs it. A Business Rule with blank conditions executes on every record save across the table forever, degrading database throughput and cluttering transaction logs.
- **Read execution Order and use Debug Business Rule**: when multiple Business Rules share the same table and timing (`Before` or `After`), ServiceNow executes them in ascending **Order** (default `100`). Lower numbers execute first; higher numbers execute last and can overwrite earlier calculations. When troubleshooting unexpected field mutations in a sub-production `TEST` instance, enable **System Diagnostics > Session Debug > Debug Business Rule (Details)** to trace which rules fired, which rules skipped on condition, and exact before/after field values per step.
- **Centralize reusable code in Script Includes (`sys_script_include`)**: Script Includes store modular server-side JavaScript classes (`Class.create()`) or helper functions that execute **only when explicitly called** by a Business Rule, Flow Action, Scheduled Job, UI Action, or `GlideAjax` client call. Centralizing shared calculations in one Script Include ensures a single verified fix updates every caller across `incident`, `problem`, and Catalog Flows simultaneously.
- **Govern Script Include scope and client exposure**: check **Accessible from** carefully (`This application scope only` vs `All application scopes`) and leave **Client callable** unchecked unless the Script Include intentionally extends `AbstractAjaxProcessor` for a browser `GlideAjax` endpoint. Any `Client callable` Script Include becomes reachable from browser sessions and should enforce strict `client_callable_script_include` ACLs alongside server-side role or record checks inside its methods. Also treat **`setWorkflow(false)`** with extreme caution in administrative maintenance scripts: suppressing Business Rules hides audit side effects and skips SLA recalculation unless explicitly approved for controlled bulk data cleanup.

:::warning Never use `current.update()` in a Before or After Business Rule
Calling `current.update()` inside a `Before` rule commits the record early and runs all Business Rules a second time. Calling it inside an `After` rule re-fires the `Update` cycle recursively until the platform aborts the transaction (or bumps `sys_mod_count` repeatedly). To change fields on `current`, move the logic into a **Before** Business Rule so the platform's own save persists the values in a single database write.
:::

:::predict Predict the right timing: when a Major Incident is closed, you need to call an external webhook endpoint that takes up to 4 seconds to respond. Should you put that outbound REST call in a `Before` Business Rule, an `After` Business Rule, or an `Async` Business Rule (or Flow)?
**An `Async` Business Rule (or asynchronous Flow).** Both `Before` and `After` rules run **synchronously** inside the user's save transaction, freezing the agent's browser for 4 seconds (or timing out the save if the external API is slow). `Async` defers the outbound call to a background job after the database commit completes.
:::

:::exam-lens CSA Business Rules and Script Includes checkpoints
- Business Rules execute **server-side** on CRUD (`Insert`, `Update`, `Delete`, `Query`) and `Display` events, enforcing logic consistently across forms, lists, imports, and APIs.
- Know the four timings cold: **Before** (modify/validate `current` or abort via `current.setAbortAction(true)` before save), **After** (update related records synchronously after save), **Async** (deferred heavy/external work after commit; `previous` unavailable), **Display** (populate `g_scratchpad` before form load).
- Never call `current.update()` inside Business Rules to prevent recursive loops and double database writes.
- Use **Script Includes (`sys_script_include`)** for reusable, on-demand server-side JavaScript functions/classes, restricting **Client callable** strictly to vetted `GlideAjax` endpoints protected by ACLs.
:::
