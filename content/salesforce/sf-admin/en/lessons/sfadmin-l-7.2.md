---
id: sfadmin-l-7.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.2]
lang: en
title: Validation rules and formula fields that hold the line
summary: "Write validation rules and formula fields with correct functions, returns, and error messages users can act on."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=sf.fields_validation_considerations.htm&language=en_US&type=5
    title: "Validation Rule Considerations (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Validation Rule Considerations", "ISCHANGED"]
  - url: https://help.salesforce.com/s/articleView?id=000384239&language=en_US&type=1
    title: "Triggers and Order of Execution (Salesforce Developers)"
    checked: 2026-12-23
    expect: ["Order of Execution", "custom validation rules"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data integrity ticket: closing bad Opportunities and automating dynamic risk flags
Sales reps routinely mark Opportunities as `Closed Won` with a `CloseDate` in the past or mark deals `Closed Lost` without entering a `Loss_Reason__c`. Meanwhile, managers want a read-only `Days_Open__c` counter and a `Deal_Size_Tier__c` badge (`Small`, `Mid`, `Enterprise`) calculated automatically on every Opportunity. You need to implement **Validation Rules** and **Formula Fields**, while understanding where both sit inside Salesforce's **Order of Execution**.
:::

## Validation Rules enforce data integrity on every save

A **Validation Rule** checks a Boolean formula every time a user, Flow, API integration, or Data Loader saves a record. **Think "TRUE = ERROR":** when your validation formula evaluates to **`TRUE`**, Salesforce **blocks the save** and displays your custom error message either at the top of the page or directly beneath a chosen field.

Good Validation Rules use four practical helper functions:

- `ISBLANK(field)`: preferred over `ISNULL` for both text and numeric fields (checks empty strings and nulls cleanly).
- `ISPICKVAL(StageName, "Closed Lost")`: required for inspecting Picklist values safely.
- `ISCHANGED(field)`: detects whether a field changed during an update (so legacy closed deals remain editable for unrelated notes without tripping a new rule).
- `NOT(REGEX(field, pattern))`: enforces structured formatting (for example, postal codes or SKU patterns).

Example formula blocking `Closed Lost` without a reason only when `StageName` changes:

```text
AND(
  ISPICKVAL(StageName, "Closed Lost"),
  ISBLANK(TEXT(Loss_Reason__c)),
  ISCHANGED(StageName)
)
```

Notice `TEXT(Loss_Reason__c)` converts a picklist value to text before passing it into `ISBLANK()`. Always write specific, actionable error messages telling the user **what to fix** (for example: `"Select a Loss Reason before marking this Opportunity as Closed Lost."`), never vague text like `"Invalid input."`

A second rule blocks a deal from moving to `Closed Won` with a past close date only when `StageName` changes:

```text
AND(
  ISPICKVAL(StageName, "Closed Won"),
  CloseDate < TODAY(),
  ISCHANGED(StageName)
)
```

The condition permits a close date of today and a future date. Test yesterday, today, and tomorrow, plus an unrelated edit on an already closed Opportunity. The `ISCHANGED` condition keeps a new transition rule from trapping a user who is only updating notes. Decide explicitly how a blank CloseDate should behave before activation.

## Formula Fields compute live, read-only values with zero storage

A **Formula Field** calculates its value **on the fly** whenever a record is viewed, queried, or reported on. It is always **read-only**, consumes **zero database storage**, and never goes stale.

Use **Cross-Object Formulas** to pull read-only parent fields down onto a child object (for example, displaying `Account.Industry` or `Account.Owner.Email` directly on an Opportunity or Case without duplicating data via Flows). Remember one key limitation: **Formula Fields cannot trigger Record-Triggered Flows directly** when their calculated value changes (for example, when `TODAY()-CreatedDate` ticks from 29 to 30 overnight).

| Feature | Formula Field | Validation Rule | Before-Save Flow |
|---|---|---|---|
| **Stores data in DB?** | No (calculated at read time) | No (Boolean check only) | Yes (writes to record fields) |
| **Blocks invalid save?** | No | **Yes** (when formula = `TRUE`) | Only via Custom Error element |
| **Can trigger automations?** | No (changes silently) | No | Writes field values that subsequent steps see |
| **Editable by users?** | Always read-only | N/A | Editable unless restricted by FLS |

## Master the Salesforce Save Order of Execution

Knowing **when** Before-Save Flows, Validation Rules, After-Save Flows, and Assignment Rules fire explains why two features occasionally conflict or overwrite each other:

```oca-walkthrough
{
  "id": "sfadmin-l-7-2-order-of-execution",
  "mode": "flow",
  "platform": "Salesforce Core Save Engine",
  "title": "Simplified Salesforce save Order of Execution",
  "caption": "Key declarative milestones when a record is inserted or updated in Salesforce.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "sys", "label": "1. System Validation", "sub": "Required & format checks"},
    {"id": "before", "label": "2. Before-Save Flows", "sub": "Fast Field Updates"},
    {"id": "val", "label": "3. Custom Validation", "sub": "Validation Rules run"},
    {"id": "save", "label": "4. Save & After-Save", "sub": "DB save, Flows, Commit"}
  ],
  "steps": [
    {"label": "1. System Validation", "note": "Salesforce checks field formats, max lengths, and universally required fields before any automation runs.", "activeNodes": ["sys"]},
    {"label": "2. Before-Save Flows", "note": "Fast Field Updates (and before triggers) run and can stamp defaults onto $Record BEFORE custom Validation Rules check it.", "activeNodes": ["before"]},
    {"label": "3. Custom Validation Rules", "note": "Custom Validation Rules and Duplicate Rules run. If any formula evaluates to TRUE, the save stops immediately.", "activeNodes": ["val"]},
    {"label": "4. Save, After-Save & Commit", "note": "Record writes to DB (getting its Id), then After-Save Flows, Assignment/Auto-Response/Escalation Rules, Roll-Up Summaries, and finally Commit & Email Alerts execute.", "activeNodes": ["save"]}
  ]
}
```

Understanding this sequence immediately resolves a classic admin mystery: **a Before-Save Flow can populate a required field in time for a Custom Validation Rule to pass**, because Before-Save Flows execute **before** Custom Validation Rules.

:::warning Remember Validation Rules run during Lead Conversion and Data Loader loads
New Validation Rules apply everywhere: Lightning UI, Mobile, API, Data Loader, and Flows. Check **Lead Settings > Require Validation for Converted Leads** if you want Lead rules enforced on conversion, and communicate new strict rules to integration owners before activating them in production.
:::

:::predict An admin writes a Validation Rule using formula `Amount < 0` on Opportunity, and another admin writes a Validation Rule `ISPICKVAL(Status, "Open")` when intending to allow only Open records. What happens when a user saves an **Open** record?
The save is **blocked**. In Salesforce Validation Rules, **`TRUE` means invalid (error)**. To allow only Open records, the formula must catch the invalid condition: `NOT(ISPICKVAL(Status, "Open"))`.
:::

## Test boundary cases before activating rules

For every new Validation Rule and Formula Field, test four cases inside a sandbox: a valid normal record, a record exactly on the boundary (for example, `Amount = 0` or `CloseDate = TODAY()`), a record with **blank** fields (remember `ISBLANK` behavior), and a **Data Loader** batch update of legacy records. Document exact formulas and bypass Custom Permissions (if needed for migration users) inside your admin wiki.

## Write maintainable Formula Fields and watch compile limits

Complex formulas quickly hit Salesforce's **compiled character limit** (15,000 characters compiled). When a formula grows hard to read or nears the compile limit, remember three practical design patterns:

- **Avoid deeply nested `IF()` pyramids**: use `CASE()` when mapping one picklist or text value across many outcomes (for example, mapping 12 country codes to 4 sales regions).
- **Treat blank fields deliberately**: decide whether a blank numeric field should count as zero (`BLANKVALUE(Discount__c, 0)`) or leave the formula result blank.
- **Avoid referencing another Formula Field repeatedly inside one expression**: every reference expands its full compiled size at save time, multiplying compile length rapidly.

Remember how **Validation Rules** handle **API / Data Loader bypasses** during big migrations. Instead of turning off a critical Validation Rule org-wide while running a migration (leaving human users unguarded), create a **Custom Permission** (for example, `Bypass_Opportunity_Validation`), assign it temporarily to a dedicated Migration Permission Set, and add `NOT($Permission.Bypass_Opportunity_Validation)` at the top of the Validation Rule's `AND()` clause. That keeps rules active for every human user while allowing approved migrations to run cleanly.

## Audit Validation Rules and Formulas after major releases

Validation Rules and Formula Fields work quietly in the background for years until a business process shifts or a new integration launches. Schedule a semi-annual review with Sales Ops and Support Ops to keep rules accurate and frustration-free:

- **Deactivate obsolete rules cleanly**: if a rule references a discontinued product tier or deprecated Stage value, deactivate it in a sandbox first, verify no dependent Flows break, and document the retirement ticket.
- **Keep error messages human-friendly**: check every active Validation Rule message to confirm it tells the user *which field* to fix and *what value* is expected, reducing helpdesk tickets dramatically.
- **Verify Cross-Object Formula null safety**: check formulas traversing lookup relationships (for example, `Account.Parent.Industry`) so blank optional lookups do not produce unexpected blank outputs or broken reports.
- **Document custom bypass permissions**: review who holds `Bypass_Opportunity_Validation` (or similar Custom Permissions) and ensure temporary migration assignments are removed right after every data load completes.

When testing new **Cross-Object Formulas** or **Validation Rules** with multiple business teams, always include one sample record owned by a standard user whose Profile matches production rather than testing solely as System Administrator. Verify both the happy-path save and the exact error placement (`Top of Page` versus `Field`) inside Lightning Experience so reps understand immediately how to correct invalid inputs. Also check whether any active **Screen Flow** or **Data Loader** recurring import touches the validated fields before promoting rules into production.

:::exam-lens "TRUE = Error" and Order of Execution sequence
Three facts are exam favorites: **Validation Rules fire when the formula evaluates to `TRUE`**; **Formula Fields are read-only, take zero storage, and cannot trigger Flows**; and in the **Order of Execution**, **Before-Save Flows** run **before Custom Validation Rules**, while **After-Save Flows, Assignment Rules, and Roll-Up Summaries** run after the record is saved to the database (before final Commit).
:::
