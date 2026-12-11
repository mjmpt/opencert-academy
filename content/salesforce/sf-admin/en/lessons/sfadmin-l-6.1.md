---
id: sfadmin-l-6.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.1]
lang: en
title: Importing, exporting, and mass updating data safely
summary: "Choose the Data Import Wizard or Data Loader correctly, map fields cleanly, and mass update without corrupting history."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A merger lands 40,000 accounts in a spreadsheet with duplicates, blank currency codes, and a currency column nobody trusts. The administrator stages the file, profiles duplicates, picks the import tool by record count and operation, tests a pilot batch, and keeps rollback extracts ready before the production load window opens for the weekend.

## What you need to know

### Wizard suits guided smaller loads

The Data Import Wizard walks field mapping and duplicate handling through a browser flow for supported standard and custom objects in moderate volumes. Guided steps reduce mapping mistakes for occasionalloads. Batch limits and supported operations keep very large or complex jobs in the loader instead. Picking the wizard for a quick clean new records load saves hours. Picking it for a 200,000 row upsert with custom logic wastes the window.

Guided loads belong in the wizard. Volume and complexity move the job to the loader.

### Data Loader handles volume and upsert

The Data Loader processes large files, supports insert, update, upsert, and delete, and logs success and error files per batch. Upsert matches on external IDs so repeats update instead of duplicating. Command line runs schedule extracts and loads for repeatable jobs. The merger load used the loader with external ID matching on the legacy account key, which made the pilot batch rerunnable without duplicates on retry.

Upsert on a stable external ID makes loads rerunnable. Without it retries duplicate.

### Mapping and staging decide load quality

Field mapping must land spreadsheet columns on correct target fields with types respected. Date formats, picklist values, and currency codes fail loudly in error files when staged well and silently corrupt when forced. Profiling the file first counts blanks, duplicates, and invalid picklist values before any record moves. The pilot batch of 500 rows exposed a date format fault that a tiny test would have missed at full volume.

Profile the file before mapping. Error files praise staging and punish hope.

### Exports and extracts protect the window

Exporting affected records before mass update or import gives rollback rows and after counts. Mass update views and loader updates both need before extracts when thousands of rows change. The administrator exported the 40,000 account set with formatting preserved for reload and kept the file outside the org change path. Rollback without a before extract is renegotiation with lost data.

No before extract, no mass change. Rollback rows are part of the load plan.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the merger account load and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Stage, profile, pilot, then load the merger accounts with rollback extracts ready.

1. Export the affected account set as the before extract and store it with the ticket.
2. Profile the spreadsheet for duplicates, blanks, invalid picklists, and date formats.
3. Map fields explicitly and choose loader upsert on the legacy external ID.
4. Load a 500 row pilot and review success and error files completely.
5. Run the full load in the window, then reconcile counts and spot check accounts.

```csv
ExternalId__c,Name,Type,AnnualRevenue,CurrencyIsoCode,AccountSource
LEG-001,Northwind Traders,Prospect,1250000,USD,Partner Referral
LEG-002,Contoso Ltd,Customer,840000,EUR,Web
LEG-003,,Prospect,,USD,Trade Show
```

The header row is the loader contract. ExternalId__c drives upsert matching so reruns update instead of duplicating. Name, Type, AnnualRevenue, CurrencyIsoCode, and AccountSource map to typed fields whose formats the profile step validated. Row LEG-003 shows the blank name the pilot must catch in the error file. Mapping discipline here decides whether the weekend load lands clean data or creates a cleanup project.

| Tool | Best fit | Avoid when |
|---|---|---|
| Import Wizard | Guided moderate loads | Huge volumes or complex upsert logic |
| Data Loader | Large insert, update, upsert, delete | One off tiny loads needing guidance |
| Export extract | Before state and rollback | Skipping it before mass changes |
| Pilot batch | Profile validation at small scale | Jumping straight to full volume |

## Common pitfalls

- **Jumping to full volume without a pilot.** Format faults multiply by 40,000. Pilot first, read error files fully.
- **Upserting without a stable external ID.** Retries duplicate customers. Match on a governed key.
- **Forcing picklist values to fit.** Invalid values corrupt reporting. Fix the file or the picklist deliberately.
- **Skipping the before extract.** Rollback becomes negotiation. Export first always.
- **Choosing tools by habit.** Wizard for guided small loads, loader for volume. Match tool to job size.

## Exam focus

- Choose wizard or loader by volume, operation, and upsert needs.
- Profile files for duplicates, blanks, and invalid values before mapping.
- Pilot every large load and review all error files.
- Keep before extracts for rollback and reconcile counts after loading.

## Summary

- **Wizard suits guided smaller loads**: The Data Import Wizard walks field mapping and duplicate handling through a browser flow for supported standard and custom objects in moderate volumes.
- **Data Loader handles volume and upsert**: The Data Loader processes large files, supports insert, update, upsert, and delete, and logs success and error files per batch.
- **Mapping and staging decide load quality**: Field mapping must land spreadsheet columns on correct target fields with types respected.
- **Exports and extracts protect the window**: Exporting affected records before mass update or import gives rollback rows and after counts.
- Prove the end state as an affected user and record before and after values in the ticket.
