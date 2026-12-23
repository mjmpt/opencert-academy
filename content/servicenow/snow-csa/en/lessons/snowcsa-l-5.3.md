---
id: snowcsa-l-5.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.3]
lang: en
title: "Import data with import sets and transform maps"
summary: "Stage external data in import set tables, map fields with transform maps, handle coalesce correctly, and prove imports by counts."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/integrate-applications/system-import-sets/import-sets-landing-page.html
    title: "Import sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Import sets enable administrators to import data from various data sources"]
  - url: https://www.servicenow.com/docs/r/integrate-applications/system-import-sets/c_CreatingNewTransformMaps.html
    title: "Transform maps (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["fields in an import set and fields in an existing ServiceNow table"]
  - url: https://www.servicenow.com/docs/r/integrate-applications/system-import-sets/c_ImportDataUsingImportSets.html
    title: "Importing data using import sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["define a data source and transform map"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data load request: HR delivered a 130-row CSV containing 90 new hires and spelling corrections for 40 existing employees. Loading rows directly into `sys_user` without matching existing records would create 40 duplicate accounts and break ticket ownership. Your task is to run the load safely through an Import Set staging table, map fields with a Transform Map coalescing on `user_name`, and reconcile every row in Transform History.
:::

## The Import Set pipeline from source file to target table

ServiceNow never recommends pushing raw external files directly into production tables. Instead, **Import Sets** split ingestion into two safe stages: **load into a staging table** first, then **transform into the target table** under governed field maps and coalesce rules.

```oca-walkthrough
{
  "id": "snowcsa-l-5-3-import-flow",
  "mode": "flow",
  "title": "ServiceNow Import Set and Coalesce Pipeline",
  "caption": "How external HR files stage into Import Set tables, transform through Coalesce matching into sys_user, and reconcile counts in Transform History.",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Platform documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "src", "label": "1. Data Source", "sub": "CSV / Excel / JDBC / HTTP" },
    { "id": "stg", "label": "2. Import Set Table", "sub": "Staging rows (sys_import_set_row)" },
    { "id": "map", "label": "3. Transform Map", "sub": "Field Maps + Coalesce: user_name" },
    { "id": "tgt", "label": "4. Target Table", "sub": "sys_user (Update 40 / Insert 90)" },
    { "id": "hist", "label": "5. Transform History", "sub": "Inserted, Updated, Skipped, Errors" }
  ],
  "edges": [
    { "from": "src", "to": "stg" },
    { "from": "stg", "to": "map" },
    { "from": "map", "to": "tgt" },
    { "from": "map", "to": "hist" }
  ],
  "steps": [
    {
      "active": ["src", "stg"],
      "label": "Stage external rows safely",
      "note": "Load Data parses the 130 CSV rows into a temporary Import Set staging table so you can inspect headers, encoding, and blank cells before touching sys_user."
    },
    {
      "active": ["stg", "map"],
      "label": "Map staging columns to target fields",
      "note": "A Transform Map links staging columns to sys_user fields using Auto Map Matching Fields, Mapping Assist, or field scripts for formatting cleanup."
    },
    {
      "active": ["map", "tgt"],
      "label": "Apply Coalesce to decide Update vs Insert",
      "note": "With Coalesce=true on user_name, the 40 existing usernames update in place instead of duplicating, while the 90 unseen usernames insert as new sys_user records."
    },
    {
      "active": ["map", "hist"],
      "label": "Reconcile counts in Transform History",
      "note": "Verify that Inserted (90) + Updated (40) + Ignored/Skipped (0) + Errors (0) equals the 130 staged rows, then spot-check target records in sys_user."
    }
  ]
}
```

## Transform Maps and Coalesce mechanics

A **Transform Map** defines the mapping between one Import Set staging table and one target ServiceNow table (such as `sys_user`, `cmdb_ci`, or `incident`), and can be reused across repeated loads into that same target table.

| Transform Map concept | Behaviour | Admin rule |
|---|---|---|
| **Auto Map Matching Fields** | Automatically maps staging columns whose names match target column names | Review every generated mapping; never assume spreadsheet headers match internal column names |
| **Mapping Assist** | Visual side-by-side picker for pairing differently named source and target fields | Prefer inspecting the staging table dictionary so types match target constraints |
| **Coalesce = true (single field)** | Turns a field into a unique match key: match updates target record, no match inserts new record | Pick a stable business key (`user_name`, `employee_number`, `serial_number`), never a mutable display name |
| **Multiple Coalesce fields** | All coalesced fields must match together (logical AND) to count as an existing record | If any single coalesce value differs, ServiceNow inserts a new row |
| **No Coalesce set** | Every staged row inserts as a brand-new record on every run | Dangerous for recurring imports; guarantees duplicates on re-runs |

## Reconciling runs with Transform History

Never close an import ticket simply because the progress bar reached 100%. Open **System Import Sets > Administration > Transform History** and verify the math:

```text
Import Set:     ISET0010482 (130 staged rows)
Transform Map:  HR User Sync v3 (Coalesce: user_name)
Transform Run:  Inserted 90 | Updated 40 | Ignored 0 | Skipped 0 | Errors 0
Spot Checks:    3 updated users + 3 newly inserted users verified in sys_user
```

Investigate every **Error** and **Ignored/Skipped** row before scheduling recurring runs. Skipped rows often hide malformed reference lookups or duplicate coalesce keys inside the source spreadsheet itself.

:::warning Avoid coalescing on mutable display fields
If you coalesce a user import on `name` ("Jane Smith") instead of a stable key (`user_name` or `employee_number`), a legal name change turns an update into a brand-new duplicate user record, leaving the employee's old tickets stranded on the first account. Always confirm the immutable source key with the data owner before building the Transform Map.
:::

:::predict Predict the outcome: an administrator forgets to mark any field with `Coalesce = true` on a Transform Map targeting `sys_user`, and runs the 130-row HR spreadsheet twice in TEST. What happens on the second run?
**ServiceNow inserts 130 additional duplicate rows (260 total inserts across both runs).** Without a Coalesce field (or a transform script rejecting matches), the transform engine treats every staged row as a new insert.
:::

:::exam-lens CSA Import Sets and Transform Maps checkpoints
- Always load external data into an **Import Set staging table** before transforming into a target table.
- A **Transform Map** links staging fields to one target table and is reusable across future import sets for that target.
- **Coalesce** determines **Update vs Insert**: match updates existing record, no match inserts new record; multiple coalesce fields evaluate with **AND**.
- Reconcile **Transform History** counts (Inserted, Updated, Ignored, Skipped, Errors) against total staged rows and spot-check target records in sub-production before production runs.
:::
