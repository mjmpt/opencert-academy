---
id: sfadmin-l-6.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.1]
lang: en
title: Duplicates, matching rules, and data quality governance
summary: "Run duplicate rules, matching criteria, and merge governance so customer records stay single and trustworthy."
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

:::brief Data quality ticket: stopping duplicate Contacts from marketing imports
Sales reps report seeing three separate Contact records for the same VP of Engineering at Acme Corp, splitting email threads, Tasks, and Campaign responses across all three copies. Every time marketing uploads a trade-show CSV, more duplicates appear. You need to configure **Matching Rules** and **Duplicate Rules** to catch both exact email matches and fuzzy name-plus-company matches, choose **Allow** versus **Block** behavior, and set up **Duplicate Record Sets** and **Merge** cleanup for existing records.
:::

## Matching Rules define "what counts as a duplicate"

Salesforce Duplicate Management splits data quality into two distinct building blocks:

1. **Matching Rule**: defines the **comparison logic** (which fields are compared, using **Exact** or **Fuzzy** matching algorithms, plus **Match Blank Fields** settings).
2. **Duplicate Rule**: defines the **action taken** when a Matching Rule flags a record (Allow with Alert/Report vs Block, on **Create** and/or **Edit**, plus any **Conditions** such as bypassing rules for a trusted Integration User).

Think of the Matching Rule as the *detector* and the Duplicate Rule as the *enforcer*. You can reuse one Matching Rule across multiple Duplicate Rules (for example, alerting human reps while silently flagging records during API imports).

```oca-walkthrough
{
  "id": "sfadmin-l-6-1b-dup-rule-pipeline",
  "mode": "flow",
  "platform": "Salesforce Duplicate Management",
  "title": "Matching Rule and Duplicate Rule evaluation flow",
  "caption": "How Salesforce evaluates incoming records on Create/Edit, checks Matching Rules, and executes Allow/Alert/Report or Block actions.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "save", "label": "Record Create / Edit", "sub": "UI, API, or Import"},
    {"id": "cond", "label": "Duplicate Rule Conditions", "sub": "Optional bypass logic"},
    {"id": "match", "label": "Matching Rule", "sub": "Exact & Fuzzy scoring"},
    {"id": "action", "label": "Alert / Report / Block", "sub": "Duplicate Record Set"}
  ],
  "steps": [
    {"label": "1. Save Triggered", "note": "A rep creates a Contact in the UI or Data Loader upserts a trade-show CSV row.", "activeNodes": ["save"]},
    {"label": "2. Evaluate Conditions", "note": "Salesforce checks optional Duplicate Rule conditions (for example, skip if Profile = Data Migration).", "activeNodes": ["cond"]},
    {"label": "3. Run Matching Rule", "note": "The active Matching Rule compares Email (Exact), First/Last Name (Fuzzy), and Account Name to produce a match score.", "activeNodes": ["match"]},
    {"label": "4. Take Action", "note": "Depending on configuration, Salesforce either Blocks the save or Allows it with an Alert and logs a Duplicate Record Set for steward review.", "activeNodes": ["action"]}
  ]
}
```

## Choose Allow, Alert, and Report versus Block deliberately

| Duplicate Rule action | User experience on save | Creates Duplicate Record Set? | Best used when |
|---|---|---|---|
| **Block** | Save rejected immediately; shows matching records | No (record never saved) | High-confidence unique keys (exact `Email` on Contact) |
| **Allow + Alert + Report** | Warning banner shown, user can click Save anyway | Yes | Fuzzy matches where legitimate exceptions occur (common names) |
| **Allow + Report (no Alert)** | Silent save; background audit entry logged | Yes | Automated imports or Data Loader runs where alerts clutter UX |

Always test a new **Matching Rule** in **Allow + Report** mode first for one or two weeks before switching it to **Block**. Aggressive fuzzy rules frequently produce false positives (such as flagging two legitimate employees who share the same last name at a huge enterprise Account). Checking generated **Duplicate Record Sets** via a custom report type shows your true precision before blocking sales reps from saving deals.

## Cross-object matching and sharing settings

Duplicate Rules can even match **across objects** (for example, matching a newly entered **Lead** against an existing **Contact** or **Account** so SDRs do not cold-email an active customer).

Pay close attention to the **Record-Level Security** setting inside each Duplicate Rule:

- **Enforce sharing rules**: the matching alert only lists duplicate records that the saving user already has permission to view.
- **Bypass sharing rules**: detects duplicates across the entire org even if the user lacks Read access to the matching record, **without** exposing private field values of the hidden record. For private-OWD orgs where two regional teams accidentally prospect the same company, **Bypass sharing rules** prevents hidden duplication cleanly.

## Clean up existing duplicates with Potential Duplicates and Merge

For duplicates that already exist in your org, place the **Potential Duplicates** component on Account, Contact, and Lead Lightning Record Pages. Sales reps and data stewards can click **View Duplicates**, select up to **three** records side by side, choose the surviving master record and winning field values, and click **Merge**.

During a Salesforce **Merge**, child records (Opportunities, Cases, Activities, Notes, Attachments) are automatically reparented onto the surviving master record, while losing records move into the **Recycle Bin** for 15 days.

:::warning Duplicate Rules evaluate only after Matching Rules are activated
Creating a new Matching Rule leaves it in `Inactive` status. Wait for Salesforce to finish activating and generating match keys on existing records (you receive an email notification when ready) before activating the dependent Duplicate Rule.
:::

:::predict An organization uses `Private` OWD on Accounts. A West Coast rep tries to create an Account for `GlobalTech Inc.`, which already exists and is owned by the East Coast team. With the Duplicate Rule set to **Enforce sharing rules**, what happens?
The Duplicate Rule fails to detect the existing East Coast Account for the West Coast rep because sharing rules hide it from them, allowing the duplicate to be created. Switching the rule's Record-Level Security setting to **Bypass sharing rules** detects org-wide duplicates without leaking private record details.
:::

## Build a quarterly data quality scorecard

Combine **Report** logging from Duplicate Rules with a simple dashboard showing `Open Duplicate Record Sets`, `Top Duplicate Sources`, and `Contacts Missing Email`. Pair that with **Validation Rules** for formatting (like requiring valid phone/email formats or state codes) so clean data enters once and stays clean.

## Understand fuzzy matching, Match Blank Fields, and API impacts

When tuning custom **Matching Rules**, test every field combination against realistic messy CSV inputs before turning on `Block`:

- **Exact vs Fuzzy algorithms**: use **Exact** on unique keys such as `Email`, `Tax_ID__c`, or `DUNS_Number__c`. Use **Fuzzy** (`First Name`, `Company Name`, `Street`) to catch typos, nicknames (`Bob` vs `Robert`), and legal suffix differences (`Inc.` vs `Incorporated`).
- **Match Blank Fields**: leave **Match Blank Fields** unchecked on optional fields like `Phone` or `Website`; otherwise two completely unrelated Contacts that both happen to have a blank phone number score artificially closer together as duplicates.
- **Matching Rule activation delay**: on orgs holding hundreds of thousands of Accounts or Contacts, Salesforce computes match keys asynchronously in the background when activating a new Matching Rule. Plan activation outside peak import windows.

Finally, remind integration teams how **Duplicate Rules** interact with API clients. When a Duplicate Rule is set to **Block**, Data Loader and REST integrations receive a `DUPLICATES_DETECTED` error on matching rows (unless the rule's Conditions explicitly exclude the Integration User Profile or API clients send the `DuplicateRuleHeader.allowSave` option). Setting **Allow + Report** for bulk migration users keeps migrations moving smoothly while flagging potential duplicates cleanly inside `DuplicateRecordSet` reports for data stewards to review.

## Train data stewards on safe Account and Contact merges

Technology stops most incoming duplicates, but human judgment handles tricky historical merges safely. Establish a lightweight weekly **Duplicate Steward** routine reviewing newly logged **Duplicate Record Sets**:

- Confirm **which record survives as master** (usually the older record linked to active Contracts, Invoices, or ERP External IDs).
- Compare conflicting `Phone`, `Email`, `BillingAddress`, and `OwnerId` values carefully before clicking **Merge** so you never overwrite a newer verified customer phone number with an older bounced value.
- Remember that **merging Accounts or Contacts can trigger Validation Rules and Flows** on the surviving record, and check **Field History** and **Related Lists** afterward to verify Opportunities, Cases, and Activities reparented cleanly.
- If a rep ever merges two records by mistake, remember the losing record sits in the **Recycle Bin for 15 days**, though restoring child relationships manually requires the original backup details.

Combining Duplicate Rules, clear stewardship playbooks, and periodic dashboards keeps CRM trust high across sales and support.

Review `DuplicateRecordSet` exception rates monthly with Marketing Ops and Sales Ops so newly introduced web forms or partner feeds get tuned upstream at the source instead of flooding stewards with recurring cleanup work.

:::exam-lens Separate Matching Rules from Duplicate Rules
Exam questions regularly test the distinction: **Matching Rules** specify *how* records are compared (Exact vs Fuzzy); **Duplicate Rules** specify *what happens* (Allow/Alert/Report vs Block, Enforce vs Bypass sharing rules). Remember Salesforce merges up to **3 records at a time** natively and keeps losing records in the Recycle Bin for 15 days.
:::
