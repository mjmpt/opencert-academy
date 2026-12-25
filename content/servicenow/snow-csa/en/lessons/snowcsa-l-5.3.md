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

ServiceNow never recommends pushing raw external files directly into production tables. Instead, **Import Sets** split ingestion into two safe, auditable stages: **load into a temporary staging table** first, then **transform into the target table** under governed field maps, choice handling, and coalesce matching rules. Administering this pipeline falls under dedicated roles such as `import_admin` and `import_transformer` (or `admin`), separating bulk data operations from core security administration.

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

Every ingestion begins either ad hoc via **System Import Sets > Load Data** (ideal for one-time uploads in sub-production or controlled manual batches) or repeatedly via a **Data Source (`sys_data_source`)** paired with a **Scheduled Data Import (`scheduled_import_set`)**. Data Sources support uploaded files (CSV, Excel, XML, JSON), **JDBC** database queries, **LDAP**, and **HTTP/SCP/SFTP** transfers (often routed through a **MID Server** when pulling from an internal corporate network). Loading creates rows inside a staging table extending **`sys_import_set_row`**, letting you inspect character encoding, column truncation, and unexpected nulls before a single production record changes. Remember also that Import Set Cleaner jobs purge aged staging tables on schedule, so never store permanent business state inside an Import Set staging table.

## Transform Maps and Coalesce mechanics

A **Transform Map (`sys_transform_map`)** defines the mapping between one Import Set staging table and one target ServiceNow table (such as `sys_user`, `cmn_location`, or a custom `task` extension). Once built and verified, that same Transform Map can be reused across every future import set loaded into that same staging table. Notice one important architectural exception: when ingesting Configuration Items into the CMDB from multiple automated feeds, ServiceNow recommends routing through **IntegrationHub ETL / Robust Import Set Transforms** backed by the **Identification and Reconciliation Engine (IRE)** so multi-source matching follows CMDB class identification rules rather than ad-hoc single-table coalesce rules.

| Transform Map concept | Behaviour | Admin rule |
|---|---|---|
| **Auto Map Matching Fields** | Automatically maps staging columns whose names match target column names | Review every generated mapping; never assume spreadsheet headers match internal column names |
| **Mapping Assist** | Visual side-by-side picker for pairing differently named source and target fields | Prefer inspecting the staging table dictionary so types match target constraints |
| **Coalesce = true (single field)** | Turns a field into a unique match key: match updates target record, no match inserts new record | Pick a stable business key (`user_name`, `employee_number`, `serial_number`), never a mutable display name |
| **Multiple Coalesce fields** | All coalesced fields must match together (logical AND) to count as an existing record | If any single coalesce value differs, ServiceNow inserts a new row |
| **No Coalesce set** | Every staged row inserts as a brand-new record on every run | Dangerous for recurring imports; guarantees duplicates on re-runs |

### Governing Transform Map options, Choice Actions, and Transform Scripts

Beyond basic field pairs, several Transform Map switches dramatically change target data outcomes:

1. **Coalesce edge flags**: check **`Coalesce empty fields`** carefully. If enabled, a blank coalesce value in a messy spreadsheet row can erroneously match and overwrite an existing target record that also has an empty value in that key field. Leave `Coalesce empty fields` unchecked for primary keys unless you intentionally match nulls, and verify **`Coalesce case sensitive`** when importing case-variant identifiers.
2. **Choice action on Reference and Choice Field Maps**: when a mapped spreadsheet supplies `"Austin Annex"` for `sys_user.location` (a Reference field) or an unrecognized department choice, the Field Map's **`Choice action`** determines what happens:
   - **`create`** (default on some mappings): silently creates a brand-new referenced record or choice option in the target table when no match exists, which rapidly pollutes `cmn_location` or `cmn_department` with misspelled locations such as `"Ausitn"` or `"ATX-1"`.
   - **`ignore`**: skips populating that single field value if no match exists while still inserting or updating the rest of the user record.
   - **`reject`**: rejects the entire import row and logs an error in Transform History until the bad reference value is fixed upstream.
3. **Run business rules & Enforce mandatory fields**: **`Run business rules`** (enabled by default) allows target-table Business Rules, Flow triggers, and email notifications to execute during transformation. Disabling it speeds huge bulk loads only with explicit architectural sign-off, because disabling it also skips audit automation and reference integrity rules. Meanwhile, **`Enforce mandatory fields`** (*None*, *Only mapped fields*, or *All fields*) prevents partial rows from bypassing dictionary requirements.
4. **Transform Scripts (`sys_transform_script`)**: rather than modifying target Business Rules for import-only validation, attach lightweight Transform Scripts (`onStart`, `onBefore`, `onAfter`, `onComplete`, `onForeignInsert`, or `onChoiceCreate`). For instance, an `onBefore` script can set `ignore = true;` with a warning log whenever `source.u_user_name` is blank, keeping dirty CSV rows out of `sys_user` cleanly.

## Reconciling runs with Transform History

Never close an import ticket simply because the progress bar reached 100%. Open **System Import Sets > Administration > Transform History**, inspect the Transform Run record (`sys_import_set_run`), and reconcile the exact row totals against the source batch before certifying a load:

```text
Import Set:     ISET0010482 (130 staged rows)
Transform Map:  HR User Sync v3 (Coalesce: user_name)
Transform Run:  Inserted 90 | Updated 40 | Ignored 0 | Skipped 0 | Errors 0
Spot Checks:    3 updated users + 3 newly inserted users verified in sys_user
```

This illustrative reconciliation illustrates the exact accounting standard expected after a sub-production (`TEST`) verification run: every staged row (`130`) must be accounted for across `Inserted + Updated + Ignored + Skipped + Errors`. Investigate every **Error**, **Ignored**, and **Skipped** row before scheduling recurring imports. Ignored rows often reveal `onBefore` validation rejections or missing mandatory keys, while unexpected **Inserted** counts during an update-only run usually point to whitespace, capitalization differences, or duplicate coalesce keys inside the source spreadsheet itself. Always verify at least three updated records and three inserted records directly in the target table (confirming reference fields point to valid `sys_id` targets rather than newly created typos).

:::warning Avoid coalescing on mutable display fields
If you coalesce a user import on `name` ("Jane Smith") instead of a stable key (`user_name` or `employee_number`), a legal name change turns an update into a brand-new duplicate user record, leaving the employee's old tickets stranded on the first account. Similarly, leaving `Choice action = create` on `department` or `location` imports allows one typo in a weekly HR file to spawn junk Reference records across the instance. Always confirm the immutable source key and set `Choice action` (`ignore` or `reject`) deliberately before running the Transform Map.
:::

:::predict Predict the outcome: an administrator forgets to mark any field with `Coalesce = true` on a Transform Map targeting `sys_user`, and runs the 130-row HR spreadsheet twice in TEST. What happens on the second run?
**ServiceNow inserts 130 additional duplicate rows (260 total inserts across both runs).** Without a Coalesce field (or a transform script rejecting matches), the transform engine treats every staged row as a new insert.
:::

:::exam-lens CSA Import Sets and Transform Maps checkpoints
- Always load external data into an **Import Set staging table (`sys_import_set_row`)** via **Load Data** or a **Data Source** before transforming into a target table.
- A **Transform Map** links staging fields to one target table, controls **`Choice action` (`create`, `ignore`, `reject`)**, **`Run business rules`**, and **Transform Scripts (`onBefore`, `onAfter`)**, and is reusable across future import sets for that target.
- **Coalesce** determines **Update vs Insert**: match updates existing record, no match inserts new record; multiple coalesce fields evaluate with **AND**; watch **`Coalesce empty fields`** carefully.
- Reconcile **Transform History** counts (Inserted, Updated, Ignored, Skipped, Errors) against total staged rows and spot-check target records in sub-production before production runs.
:::
