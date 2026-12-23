---
id: sfadmin-l-3.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.2]
lang: en
title: Lead conversion, campaign hierarchy, and attribution
summary: "Handle lead conversion edge cases, campaign hierarchies, and influenced pipeline reporting without losing history."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile
    title: "Cert Prep Applications and Activities (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Administrator: Applications and Activities", "Review Sales and Marketing Applications"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pipeline ticket: broken custom field mapping during Lead conversion
Sales reps convert qualified webinar Leads into Accounts, Contacts, and Opportunities, yet managers complain that three critical discovery fields (`Budget_Tier__c`, `Primary_Interest__c`, and `Renewal_Window__c`) disappear completely after conversion. Meanwhile, marketing asks why closed deals from converted webinar Leads are missing from parent Q3 Campaign totals. You need to inspect **Lead Conversion**, fix **custom field mapping**, configure **Campaign Hierarchies**, and explain **Campaign Influence** attribution.
:::

## How Lead Conversion maps data across three objects

When a sales rep qualifies a Lead and clicks **Convert**, Salesforce executes an atomic transaction that creates (or merges into an existing) **Account**, **Contact**, and optionally an **Opportunity**, and flips the Lead's `IsConverted` flag to `true` so it disappears from active Lead views.

Standard Lead fields map automatically (`Company` to `Account.Name`, `FirstName`/`LastName` to `Contact`, `Email` to `Contact.Email`). **Custom Lead fields do not map automatically.** Unless an administrator explicitly configures **Map Lead Fields** under Setup > Object Manager > Lead > Fields & Relationships, values stored in custom Lead fields stay stranded on the hidden converted Lead record forever.

```oca-walkthrough
{
  "id": "sfadmin-l-3-2b-lead-conversion",
  "mode": "flow",
  "platform": "Salesforce Sales & Marketing",
  "title": "Lead conversion object creation and Campaign transfer flow",
  "caption": "How converting a Lead creates Account, Contact, and Opportunity records while preserving custom field values and Campaign attribution.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "lead", "label": "Qualified Lead", "sub": "Custom fields + Campaign"},
    {"id": "map", "label": "Field Mapping", "sub": "Data type match required"},
    {"id": "acct", "label": "Account & Contact", "sub": "Create new or merge existing"},
    {"id": "opp", "label": "Opportunity", "sub": "Optional + Primary Campaign"}
  ],
  "steps": [
    {"label": "1. Qualify Lead", "note": "The rep verifies interest and clicks Convert on a Lead linked to the Q3 Webinar Campaign.", "activeNodes": ["lead"]},
    {"label": "2. Apply Custom Map", "note": "Salesforce copies mapped custom Lead fields to matching Account, Contact, or Opportunity fields of compatible data types.", "activeNodes": ["map"]},
    {"label": "3. Create/Merge A&C", "note": "Salesforce creates a new Account and Contact (or merges into existing records) and moves Campaign Membership to the Contact.", "activeNodes": ["acct"]},
    {"label": "4. Link Opportunity", "note": "If created, the Opportunity links the most recent Campaign as its Primary Campaign Source for ROI attribution.", "activeNodes": ["opp"]}
  ]
}
```

Review these core mapping rules before saving your Lead field mappings:

1. **Compatible data types are mandatory**: a `Currency` Lead field can map only to a `Currency` field on Account/Contact/Opportunity; a `Picklist` maps to a `Picklist` (or Text).
2. **One Lead field can map to one target field per object**: you can map `Budget_Tier__c` to **Account**, **Contact**, and **Opportunity** simultaneously, but only one target field on each of those objects.
3. **Validation rules apply during conversion by default**: check **Require Validation for Converted Leads** under Lead Settings if you want custom Lead validation rules enforced when converting.
4. **Converted Leads become read-only** to standard users. Only users with the **View and Edit Converted Leads** permission can inspect or report on them afterward (or build a `Leads with converted lead information` report type).

## Organize multi-channel programs with Campaign Hierarchies

When marketing runs a broad `FY26 Q3 Demand Gen` initiative spanning three webinars, two trade shows, and one paid search program, link each child Campaign to a single umbrella record using the **Parent Campaign** lookup field (up to **5 hierarchy levels** supported).

Salesforce rolls up **Hierarchy Statistics** automatically on the Parent Campaign: total Leads, total Converted Leads, total Contacts, total Opportunities, total Won Opportunities, and total Value Won Opportunities across all child Campaigns in the tree. Never double-count budgets manually in a spreadsheet when native Campaign Hierarchy rollups give executives the exact combined ROI.

| Attribution feature | What it measures | Key admin setup |
|---|---|---|
| **Campaign Hierarchy** | Roll-up totals across parent/child Campaigns (up to 5 levels) | Populate `Parent Campaign` lookup on child Campaigns |
| **Primary Campaign Source** | Single main Campaign credited for an Opportunity | Auto-populated during Lead conversion (most recent response) |
| **Campaign Influence** | Multiple Campaigns that touched an Opportunity's Contact Roles | Enable **Campaign Influence** + set attribution timeframe/model |
| **Converted Lead Report** | Funnel metrics from raw Lead through closed Opportunity | Use standard **Leads with converted lead information** report type |

## Fix missing Campaign attribution with Campaign Influence

Remember why **Primary Campaign Source** alone can tell an incomplete story: if a prospect attended a Q1 webinar **and** later filled out a Q3 pricing request before buying, Primary Campaign Source credits only the most recent touchpoint during conversion. Enabling **Campaign Influence** links **every** qualifying Campaign where an Opportunity's **Contact Roles** were Campaign Members within your configured influence timeframe (for example, 90 days), giving marketing multi-touch visibility across the full buying cycle, without overwriting Primary Campaign Source.

:::warning Lead conversion mapping does not backfill previously converted Leads
Mapping `Budget_Tier__c` today fixes **future** Lead conversions only. Values on Leads converted last month stay on the read-only converted Lead records unless an admin exports them and updates the target Account, Contact, or Opportunity records via Data Loader.
:::

:::predict A marketing manager asks why an Opportunity created directly on an existing Account (not via Lead conversion) shows **zero** Campaign Influence records even though three Contacts at that company attended last month's webinar. What is missing?
Either those Contacts were not added as **Opportunity Contact Roles** on the Opportunity, or the **Campaign Influence** timeframe/association criteria exclude that webinar. Campaign Influence connects Campaigns to Opportunities specifically through **Contact Roles**.
:::

## Audit Lead conversion end to end

In a sandbox, create a test Lead attached to a child Campaign under a parent Q3 Campaign, populate every custom discovery field, convert the Lead into a new Account, Contact, and Opportunity, and verify four outcomes: custom fields copied onto their intended target objects, the Campaign Member record shifted to the new Contact, the Opportunity lists the child Campaign as Primary Campaign Source, and the Parent Campaign hierarchy totals incremented accurately.

## Guide reps on merging into existing Accounts and Contacts

During Lead conversion, the biggest data-quality trap is allowing busy reps to blindly click **Create New Account** and **Create New Contact** when matching records already exist in Salesforce. That fragments purchase history, breaks **Account Hierarchies**, and confuses customer success teams.

Train reps to review the **Choose Existing** suggestions Salesforce displays inside the **Convert Lead** modal, and configure **Duplicate Rules** with **Bypass sharing rules** enabled on Account and Contact so reps receive alerts even when another regional team owns the existing Account.

When a rep converts a Lead **without** creating an Opportunity (for example, an informational contact request for an existing customer), remember that Campaign Membership still transfers cleanly to the Contact. Later, if that Contact joins a new Opportunity as an **Opportunity Contact Role**, **Campaign Influence** can still credit the original Campaign automatically if it falls inside the configured influence timeframe.

Check **Lead Settings** in Setup once a quarter to confirm whether **Require Validation for Converted Leads** matches your current pipeline governance and whether **Default Lead Owner** and conversion picklists remain up to date.

## Measure end-to-end funnel accuracy after launch

Two weeks after a major webinar or trade show, partner with Marketing Ops and Sales Ops to inspect three reports side by side: **Campaigns with Campaign Members** (confirming registration and attendance counts), **Leads with converted lead information** (verifying conversion rates by region and confirming custom discovery fields copied cleanly onto target objects), and **Opportunities with Campaign Influence** (validating multi-touch pipeline credit). If any converted Opportunities show zero Campaign credit, check whether sales reps populated **Opportunity Contact Roles** on directly created deals and confirm the active Campaign Influence timeframe covers the event date. Addressing those gaps early keeps executive marketing ROI reporting accurate across every quarter.

Before closing the ticket, verify one converted Lead inside both a classic sales summary report and the parent **Campaign** hierarchy panel so sales and marketing leaders agree on the exact same pipeline count. Keep a short field-mapping table in your admin wiki documenting which custom Lead fields copy onto Account, Contact, and Opportunity so future additions stay consistent across regions.

:::exam-lens Custom field mapping, read-only converted Leads, and Contact Roles
Exam questions frequently test: custom Lead fields require **explicit mapping** before conversion (compatible data types only); **Campaign Hierarchies** roll up stats across up to 5 levels; **Converted Leads** are hidden from ordinary users without `View and Edit Converted Leads`; and **Campaign Influence** relies on **Opportunity Contact Roles**.
:::
