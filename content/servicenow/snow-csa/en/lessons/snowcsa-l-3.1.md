---
id: snowcsa-l-3.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.1]
lang: en
title: "Configure lists with filters, columns, and conditions"
summary: "Build list filters with the condition builder, choose columns, and explain why a list shows fewer or more records than expected."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_CreatingFilters.html
    title: "Create a filter in List (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create a filter to restrict what records appear in a list"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/t_SavingFilters.html
    title: "Save and use filters in a list view (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["apply saved filters and edit or delete them"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Duty-Manager Escalation: "My Incident List Shows Zero P1s While the Dashboard Reports Four Open"
The incident manager opens the Incident list and sees zero Priority 1 tickets, yet the executive dashboard shows four active P1 outages. Inspecting the **breadcrumb bar** reveals a leftover personal filter combined with a hidden **dot-walked condition** and an ungrouped `OR` clause. Separating **filter conditions**, **operators**, **columns/sorting**, and **encoded query strings** resolves missing-record disputes in seconds.
:::

## How list filters, operators, and breadcrumbs restrict rows

A **List Filter** (built with the **Condition Builder** funnel icon) limits which records appear in a table list using triples of **`[Field] [Operator] [Value]`** joined by **`AND`** / **`OR`** clauses. Active filters always display as a clickable **breadcrumb trail** right above the column headers (e.g., `All > Priority = 1 (Critical) > State != Resolved > State != Closed`):
- Clicking any breadcrumb segment removes every condition to its right.
- Clicking the **`>`** separator right before a condition removes that single condition without clearing the rest.
- Right-clicking any cell value in a list lets you instantly **Show Matching** or **Filter Out** without opening the Condition Builder.

### Choosing exact operators and avoiding reference-field traps

| Operator | Match behavior | Caution |
|---|---|---|
| **`is` / `is not`** | Exact field match | Best default for states, priorities, categories, and choices |
| **`contains` / `starts with`** | Substring match | `contains "Net"` matches `Network`, `Ethernet`, and `Cabinet` |
| **`is empty` / `is not empty`** | Tests `NULL` / blank value | Distinct from checking a specific choice value |
| **Dot-walking (`Caller.Department is Finance`)** | Traverses a Reference field into a related table | Invisible unless you read every breadcrumb segment carefully |

Remember that **Reference fields** (such as `Assignment group` or `Caller`) display human-readable names in the UI yet store a **32-character `sys_id`** in the database. Building filters on the reference field directly (selecting the referenced record) survives group renames, whereas hard-coding display text can break after a rename.

## Separating row filtering from columns and sorting

| List Setting | Changes Matched Row Count? | Purpose |
|---|---|---|
| **Filter Conditions (`AND` / `OR`)** | **Yes** | Determines which records are queried from the database |
| **Columns (Personalize List vs Configure List Layout)** | **No** | Chooses which fields display left-to-right (gear icon = personal; Configure = all users) |
| **Sort Order (column header click / `ORDERBY`)** | **No** | Changes row display sequence only (oldest P1 may simply sit on page 2!) |

Always check the **total row count** (`1 to 20 of 4`) before assuming records are missing because a column is hidden or sorted in reverse.

## Reading and writing Encoded Queries (`^`, `^OR`, `^NQ`)

Every Condition Builder filter compiles into a compact **encoded query string** (right-click the rightmost breadcrumb -> **Copy query**):
- **`^`** joins conditions with **`AND`** (`priority=1^state!=6^state!=7` = Priority 1 AND State not Resolved AND State not Closed).
- **`^OR`** joins conditions with **`OR`** inside the same group (`priority=1^ORpriority=2`).
- **`^NQ`** starts a brand-new independent `OR` query group (preventing ungrouped `OR` clauses from accidentally admitting closed rows).

### Interactive JavaScript workbench: fix an encoded `GlideRecord` query in `p1_filter.js`

A colleague tried to query open P1 incidents (`priority=1` AND `state!=6` AND `state!=7`) in `p1_filter.js`, yet accidentally used `^OR` instead of `^` between the state checks, pulling in Resolved/Closed tickets. Fix the encoded query string so all three conditions combine with `^` (`AND`):

```oca-lab
{
  "id": "snowcsa-l-3-1-encoded-query",
  "type": "code",
  "lang": "javascript",
  "file": "p1_filter.js",
  "title": "Fix an Encoded Query for Open P1 Incidents in GlideRecord",
  "prompt": "Fix the encoded query string passed to gr.addEncodedQuery(...) in p1_filter.js so it selects Priority 1 incidents that are neither Resolved (6) nor Closed (7) using AND (^) separators.",
  "trademark": "Simulated ServiceNow GlideRecord encoded query exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with ServiceNow, Inc.",
  "starter": "var gr = new GlideRecord('incident');\ngr.addEncodedQuery('priority=1^ORstate!=6^ORstate!=7');\ngr.query();\ngs.info('Open P1 count: ' + gr.getRowCount());",
  "hint": "Replace ^OR with ^ so all three conditions are joined by AND: 'priority=1^state!=6^state!=7'",
  "diagnostics": [
    { "match": "\\^OR", "why": "^OR creates an OR condition, admitting non-P1 or closed incidents. Use ^ for strict AND logic across all three conditions." }
  ],
  "tests": [
    {
      "name": "Uses AND (^) encoded query priority=1^state!=6^state!=7",
      "mustMatch": "addEncodedQuery\\(\\s*['\"]priority=1\\^state!=6\\^state!=7['\"]\\s*\\)",
      "okMsg": "Exact AND encoded query confirmed: priority=1 AND state!=6 AND state!=7.",
      "failMsg": "Update addEncodedQuery to 'priority=1^state!=6^state!=7' using ^ (AND) separators."
    }
  ]
}
```

:::predict Predict before clicking Run: why does `priority=1^state!=7^ORassignment_group=Network` return hundreds of Closed Priority 4 incidents?
Because **`^OR`** binds loosely inside the condition chain, any ticket assigned to `Network` matches the filter regardless of priority or closed state. Either apply `AND` (`^`) to all three conditions, or place explicit **`^NQ`** (New Query) boundaries when combining distinct `OR` branches.
:::

:::warning Common list filtering & condition builder pitfalls
- **Assuming rows are deleted without reading the breadcrumb bar**: leftover personal or dot-walked filters silently hide open P1 tickets.
- **Using `contains` instead of `is`**: substring matching pulls unintended records into queues and reports.
- **Blaming missing columns or reversed sorting for "missing" records**: verify the total matched row count first; columns and sorting never change the matched set.
- **Misusing `^OR` instead of `^` in encoded queries**: one misplaced `OR` overrides preceding `AND` exclusions; right-click a verified breadcrumb and choose **Copy query** instead of hand-guessing.
- **Confusing Personalize List (gear icon) with Configure > List Layout**: the gear icon changes columns for your account only; Configure changes columns for all users.
:::

:::exam-lens ServiceNow CSA objective snc-3.1 list configuration checklist
- Build and audit Condition Builder filters (`AND`, `OR`, dot-walking, breadcrumbs, Show Matching, Filter Out) and copy/read **encoded query strings** (`^`, `^OR`, `^NQ`).
- Select precise operators (`is`, `is not`, `contains`, `starts with`, `is empty`) and understand `sys_id` storage on Reference fields.
- Separate row-matching filter conditions from display-only **column layout** (personal gear vs shared Configure) and **sorting**.
:::
