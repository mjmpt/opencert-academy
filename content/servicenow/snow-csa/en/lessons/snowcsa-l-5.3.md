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

## Scenario

A spreadsheet of new users arrives with corrected spellings for forty existing accounts and ninety new starters. Loading it directly as user records would duplicate the forty. The administrator loads the file into an import set staging table, builds a transform map with a coalesce field on the user name, runs the import in test, and reconciles inserted, updated, and error counts before anyone touches production user data.

## What you need to know

### Import sets stage data before it lands

Import sets enable administrators to import data from various data sources, and then map that data into ServiceNow tables. A data source loads rows into a staging table whose columns match the source file, so bad data lands in staging for inspection instead of exploding live tables. To import data you define a data source and transform map, and run or schedule the import. That two stage design is the safety story: review staging, transform deliberately, reconcile counts.

Staging first, transform second. Never load external files straight into live tables.

### Transform maps link source fields to target fields

A transform map establishes relationships between fields in an import set and fields in an existing table, such as Incident or User, and can be reused for mapping data from different import sets to the same target table. Field maps state source field, target field, and optional scripts for values that need cleaning. Mapping by position or by look alike names without reading headers is how phone numbers land in email fields. Administrators map from the staging dictionary view, not from memory of the spreadsheet.

Map from the staging schema view. Headers you did not read will still be mapped.

### Coalesce decides insert versus update

A coalesce field on the transform map matches incoming rows against existing target records: a match updates the existing record, and no match inserts a new one. Coalescing the user import on user name turns forty corrections into updates and ninety new rows into inserts, exactly the airport spreadsheet outcome wanted. Coalescing on a mutable field such as a display name breaks when names change between files. Coalesce keys should be stable business keys the source system guarantees, chosen with the data owner.

Coalesce is the insert update decision. Pick stable keys the source guarantees.

### Transform history reconciles every run

Each import run leaves transform history with outcome counts per row: inserted, updated, skipped, and error states with messages. Reconciliation compares staging row count against target outcomes and investigates every error row before the next load. Skipped rows from duplicate coalesce matches are the quiet data loss in imports, because the file looked fully loaded. Administrators keep the import set, map version, and history identifier in the ticket so the load that worked can be repeated or rolled forward safely.

No reconciliation, no import. Counts in, counts out, errors explained.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the user spreadsheet import and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Load the user spreadsheet through staging with a coalesced transform map and reconcile all three outcome counts.

1. Load the file into a new import set staging table in the test instance.
2. Inspect staging rows and column types against the file headers.
3. Build the transform map to the user table with user name as the coalesce field.
4. Run the transform and read inserted, updated, and error counts from history.
5. Spot check three updated and three inserted users in the target table.

```text
File rows staged: 130
Transform map: User import v3, coalesce on user_name
Outcomes: inserted 90, updated 40, errors 0
Proof: spot checks match staging values in sys_user
```

The reconciliation block is the import result in auditable form. Staging count, map identity with its coalesce key, and outcome counts let a reviewer repeat the load or challenge any row without rerunning blind.

| Stage | Object | Question it answers |
|---|---|---|
| Load | Import set staging table | What exactly arrived from the source? |
| Map | Transform map field maps | Where does each column belong? |
| Coalesce | Match field on target table | Update existing or insert new? |
| Reconcile | Transform history | Do counts explain every row? |

## Common pitfalls

- **Loading files straight into live tables.** Staging exists to inspect and reject safely.
- **Coalescing on mutable display values.** Renames turn updates into duplicates. Use stable keys.
- **Mapping from spreadsheet memory.** Read staging headers and types before mapping.
- **Ignoring skipped rows.** Duplicate coalesce matches vanish quietly. Reconcile every outcome.
- **Reusing maps across different targets carelessly.** A map is built for one target table. Rebuild per target.

## Exam focus

- Stage imports in import set tables first.
- Build transform maps from inspected staging schemas.
- Choose coalesce fields as stable business keys.
- Reconcile inserted, updated, skipped, and error counts per run.

## Summary

- The user spreadsheet import comes first: read the current state before changing anything.
- **Import sets stage data before it lands**: Import sets enable administrators to import data from various data sources, and then map that data into ServiceNow tables.
- **Transform maps link source fields to target fields**: A transform map establishes relationships between fields in an import set and fields in an existing table, such as Incident or User, and can be reused for mapping data from different import sets to the same target table.
- **Coalesce decides insert versus update**: A coalesce field on the transform map matches incoming rows against existing target records: a match updates the existing record, and no match inserts a new one.
- **Transform history reconciles every run**: Each import run leaves transform history with outcome counts per row: inserted, updated, skipped, and error states with messages.
- Prove the end state with a fresh check as the affected user where access is involved.
