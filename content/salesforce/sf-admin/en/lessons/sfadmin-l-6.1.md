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
  - url: https://trailhead.salesforce.com/content/learn/modules/lex_implementation_data_management/lex_implementation_data_import
    title: "Import Data (Trailhead)"
    checked: 2026-12-23
    expect: ["150 million records", "Bulk Data Load Jobs"]
  - url: https://help.salesforce.com/s/articleView?id=configuring_the_data_loader.htm&language=en_US&type=0
    title: "Data Loader settings and bulk API modes"
    checked: 2026-12-23
    expect: ["Insert null values", "Empty field values are ignored"]
  - url: https://trailhead.salesforce.com/content/learn/projects/import-and-export-with-data-management-tools/use-the-data-import-wizard
    title: "Use the Data Import Wizard (Trailhead software screenshot and exercise)"
    checked: 2026-12-23
    expect: ["Launch Wizard", "Address Line 1", "Lead Owner"]
  - url: https://www.salesforce.com/company/legal/intellectual-property/
    title: "Salesforce trademark attribution and software screenshot guidance"
    checked: 2026-12-23
    expect: ["Screenshots of Software", "educational tutorials"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data migration ticket: loading 120,000 Accounts and exporting backups safely
An acquisition closes next Friday, adding 120,000 legacy customer Accounts, 240,000 Contacts, and 18,000 custom `Warranty__c` records into Salesforce. At the same time, compliance requests a full monthly backup including archived Tasks and soft-deleted records. You need to pick the right import/export tool (**Data Import Wizard** vs **Data Loader** vs **Data Export Service**), prepare CSV files with External IDs, test a small batch in a sandbox, and execute mass updates without breaking automation.
:::

## Choose between Data Import Wizard and Data Loader

Salesforce offers two primary declarative data-loading tools. Picking the right one saves hours of troubleshooting:

| Capability | Data Import Wizard (In-Browser) | Data Loader (Desktop / CLI) |
|---|---|---|
| **Max records per run** | **50,000 records** | **5 million with Bulk API or 150 million with Bulk API 2.0** |
| **Supported objects** | Accounts, Contacts, Leads, Solutions, Campaign Members, **Custom Objects** | **All standard and custom objects** (including Opportunities, Cases, Products) |
| **Operations** | Insert, Update, Upsert | Insert, Update, **Upsert, Delete, Hard Delete, Export, Export All** |
| **Automation / Duplicates** | Opt in to workflow rules and processes. Apex triggers still run. | Relevant record automation can run. CLI batch mode runs on Windows. |
| **Best suited for** | Occasional small loads by admins or power users | Large migrations, automated nightly loads, deletes, and Opportunities/Cases |

Check the [Data Loader capability guide](https://developer.salesforce.com/tools/data-loader) when choosing the API mode. Salesforce documents [which automation runs during import](https://help.salesforce.com/s/articleView?id=000386969&language=en_US&type=1), including Apex triggers and the optional workflow rules and processes.

Use **Insert** for brand-new records, **Update** when modifying existing records using their 15- or 18-character Salesforce `Id`, and **Upsert** when combining both inserts and updates in one pass using a unique **External ID** (or Salesforce `Id`).

## Decide the right data tool for your migration scenario

Walk through this decision tree to pick the right Salesforce data management tool before touching production records.

```oca-lab
{
  "id": "sfadmin-l-6-1-import-tool-choice",
  "type": "branch",
  "title": "Select Data Import Wizard, Data Loader, or Data Export Service",
  "prompt": "Pick the tool that matches each data volume, object, and operation requirement.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Data Loader are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "start": "load",
  "nodes": {
    "load": {
      "prompt": "You must insert 120,000 Accounts and 30,000 Opportunities from CSV files in one migration window. Which tool handles this job?",
      "choices": [
        {
          "label": "Data Loader (desktop or CLI with Bulk API)",
          "next": "backup",
          "verdict": "best",
          "outcome": "Correct tool selected",
          "explain": "The wizard caps at 50,000 records and does not import Opportunities. Data Loader supports Opportunities and these file sizes in either Bulk API mode."
        },
        {
          "label": "Data Import Wizard in Setup",
          "verdict": "avoid",
          "outcome": "Exceeds limit and unsupported object",
          "explain": "Data Import Wizard stops at 50,000 records and cannot import standard Opportunity records."
        }
      ]
    },
    "backup": {
      "prompt": "Compliance wants archived activities in the Task export and soft-deleted rows in a separate custom audit object export. Which Data Loader operation includes them?",
      "choices": [
        {
          "label": "Export All",
          "verdict": "best",
          "outcome": "Includes deleted and archived rows",
          "explain": "Select Export All separately for each object. This includes archived Task records or soft-deleted audit rows when they match the query and are accessible."
        },
        {
          "label": "Standard Export",
          "verdict": "avoid",
          "outcome": "Missing archived and deleted records",
          "explain": "Standard Export omits soft-deleted Recycle Bin rows and archived Tasks/Events."
        }
      ]
    }
  }
}
```

### Verify a Lead field mapping before submitting the CSV

In a Trailhead Playground or training sandbox, open **Setup** and use **Quick Find** to select **Data Import Wizard**. Select **Launch Wizard**, **Leads**, **Add new records**, and **CSV**. Upload a test CSV, select **Next**, and find the **Address Line 1** row. If it is unmapped, select **Map** on that row. The screenshot shows the field-selection dialog for that CSV column.

After mapping the address to **Street**, confirm the mapping on the review page. A mapped **City** field does not fill **Street**. In the training org, submit a small batch only after checking required fields and mappings. Look for its outcome in **Bulk Data Load Jobs** in **Quick Find**, then open a successfully imported Lead and compare its Street and City values against the CSV. Follow [Salesforce’s illustrated practice exercise](https://trailhead.salesforce.com/content/learn/projects/import-and-export-with-data-management-tools/use-the-data-import-wizard#launch-the-data-import-wizard) for the sample file and remaining fields.

```oca-walkthrough
{
  "id": "sfadmin-l-6-1-import-field-mapping",
  "mode": "screen",
  "platform": "Salesforce Data Import Wizard",
  "title": "Verify a Lead field mapping before submitting the CSV",
  "trademark": "The Data Import Wizard screenshot is a copyright of Salesforce, Inc. It is reproduced for instruction under the Salesforce educational screenshot guidelines. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is independent of Salesforce.",
  "steps": [
    {
      "label": "Select Street",
      "img": "/static/course/sf-admin/import-field-mapping.webp",
      "alt": "Street option selected in the Address Line 1 field mapping dialog",
      "hotspots": [
        {
          "x": 53.02226935,
          "y": 58.59375,
          "w": 44.75079533,
          "h": 5.46875
        }
      ],
      "note": "Choose Street as the Salesforce field for the Address Line 1 CSV header. Leave City mapped to its own field."
    },
    {
      "label": "Confirm the mapping",
      "img": "/static/course/sf-admin/import-field-mapping.webp",
      "alt": "Map button in the Address Line 1 field mapping dialog",
      "hotspots": [
        {
          "x": 91.09225875,
          "y": 89.0625,
          "w": 6.36267232,
          "h": 6.0546875
        }
      ],
      "note": "Select Map to save this one field mapping. Return to the mapping table and verify Address Line 1 points to Street."
    }
  ]
}
```

## Load parent objects before child objects

Order matters whenever records relate to each other. For our acquisition import:

1. **Insert Accounts first**, exporting the Data Loader **Success CSV** (which contains every newly assigned 18-character Salesforce `Id`).
2. **Map the legacy ERP Account key** (stored in an **External ID** field like `Legacy_ID__c`), or match via VLOOKUP/XLOOKUP against the Success CSV, to populate `AccountId` on Contacts, Opportunities, and `Warranty__c`.
3. **Insert Contacts, then Opportunities, then child records**, keeping batch sizes manageable (especially if Record-Triggered Flows or Apex triggers run on insert).

Always run **a 10-record pilot batch** inside a Full Copy Sandbox first. Inspect the created records in the UI, confirm picklist values, currency codes, date formats (`YYYY-MM-DD`), and record ownership match expectations, and verify no unexpected email alerts fired to real customers.

## Scheduled backups, Export All, and Mass Updates

For recurring org-wide backups, schedule the native **Data Export Service** (**Setup**, search **Data Export** in **Quick Find**) weekly or monthly depending on your Salesforce edition. It packages CSV archives ready for download for 48 hours. When you need on-demand backups of specific objects including deleted Recycle Bin items and archived Tasks/Events, use **Data Loader `Export All`**.

For routine targeted updates without CSV round-trips, check built-in Setup mass tools:

- **Mass Transfer Records**: reassign ownership of Accounts, Leads, Cases, or custom objects (great for rep departures and territory realignments).
- **Mass Update Addresses**: standardize state/country spelling across matching records.
- **Mass Delete Records**: clean up obsolete test Leads, Accounts, or Cases cleanly (moving them to the Recycle Bin for 15 days).

:::warning Hard Delete bypasses the Recycle Bin permanently
In Data Loader, **Delete** moves records to the Recycle Bin for 15 days (recoverable). **Hard Delete** (Bulk API option requiring the `Bulk API Hard Delete` permission) removes records **permanently and immediately** with zero Recycle Bin recovery. Always export a full CSV backup before any Delete or Hard Delete run.
:::

:::predict A SOAP-mode Data Loader update clears BillingCity on 500 Accounts even though the input cells are blank. Which setting explains it, and how would a Bulk API update behave?
In **Settings > Settings**, **Insert null values** can make mapped blanks clear existing values in SOAP mode. Either Bulk API mode ignores empty fields on update and uses the explicit CSV value `#N/A` to clear a field. In a sandbox, compare two copies of an existing Account: map a blank `BillingCity` on one and `#N/A` on the other with Bulk API selected. The first retains its city and the second clears it, provided the field is editable and can be null.
:::

## Document every production load

Attach four artifacts to every production data ticket: the exact pre-load backup CSV (or confirmation of Data Export), the field-mapping `.sdl` file, the row counts from the `Success` and `Error` CSV outputs, and confirmation that failed rows were remediated cleanly.

## Protect data quality during Data Loader batch updates

Large updates and migrations can stress automation and integration APIs simultaneously if batch sizes are left blindly at maximum settings. Keep these four practical guardrails in mind for every Data Loader run:

- **Understand API mode**: **Bulk API** (default for large loads in modern Data Loader) processes thousands of records asynchronously in parallel batches of up to 10,000 rows, conserving API call limits compared to SOAP API (batch size 200). Turn off Bulk API or reduce batch size when encountering complex row-lock errors (`UNABLE_TO_LOCK_ROW`).
- **Time zone awareness on Date/Time imports**: Data Loader expects ISO UTC format (`YYYY-MM-DDTHH:MM:SS.sssZ`) for `DateTime` columns. Importing local-time strings without offsetting for UTC shifts every timestamp silently by several hours.
- **Keep `.sdl` mapping files under version control**: saving reusable Data Loader mapping files eliminates manual drag-and-drop column mistakes on recurring monthly imports.
- **Verify automation side effects**: remember **Data Loader fires active Flows, Validation Rules, Triggers, and Email Alerts** just like UI saves. Coordinate with stakeholders before updating 50,000 Cases so you do not send 50,000 accidental "Your Case was updated" notifications to customers.

## Plan rollback and post-load reconciliation checks

Every production data migration needs a documented rollback plan **before** you click Run in Data Loader. Always verify your pre-load backup CSV exists and opens cleanly in a viewer, check exact row counts against the source system export, and record the start and completion timestamps in the change ticket.

Immediately after loading, run three independent reconciliation checks:

1. **Row-count reconciliation**: confirm `Source CSV Rows = Success CSV Rows + Error CSV Rows` with zero unexplained gaps.
2. **Sample UI verification**: open five random imported records across different regions or types as a standard user (not just as Admin) to verify lookups, dates, currency amounts, picklists, and ownership rules display cleanly.
3. **Downstream automation check**: confirm no Flows threw errors in **Paused and Failed Flow Interviews**, no Duplicate Rules blocked legitimate rows unexpectedly, and scheduled reports reflect the newly imported totals accurately.

Retaining the `.sdl` mapping file and signed reconciliation summary makes future quarterly audits effortless.

Document which business owner approved each mass update, delete, or import batch right inside the change ticket alongside the exact Data Loader version and API mode used. Consistent documentation protects compliance audits and lets any teammate repeat monthly loads reliably without tribal knowledge.

Schedule quarterly test restores from your **Data Export Service** ZIP archives into a sandbox to prove your backup procedures actually work before an emergency occurs.

:::exam-lens Choose the import tool and verify how it handles blanks
Expect exam questions comparing **Data Import Wizard** (50,000 max, no Opportunities/Cases, no Delete/Export) against **Data Loader** (Bulk API limits depend on the chosen version, supports Delete/Hard Delete/Export/Export All). Remember **Upsert** uses an **External ID** (or Salesforce ID), **Export All** includes Recycle Bin and archived rows, and **Insert null values** controls blank cell overwrites only in SOAP mode.
:::
