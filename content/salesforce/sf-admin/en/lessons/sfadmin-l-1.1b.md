---
id: sfadmin-l-1.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.1]
lang: en
title: Search settings, locale audits, and org wide defaults
summary: "Audit search settings, locale defaults, and org wide defaults after a merger so inherited values stop surprising new users."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit ticket: records missing from global search after a bulk data migration
Two hours after a Sunday night migration imported 45,000 legacy Warranty records into a custom object, support agents report that typing a warranty serial number into Global Search returns zero results. One agent suspects the migration dropped the data. Meanwhile, a security reviewer notices that a newly onboarded contractor can suddenly locate sensitive Account notes through search results they never saw before. You must determine whether records are missing from the org, missing from the search index, disabled for search, or newly exposed by sharing rules.
:::

## How Salesforce global search balances speed, relevance, and security

Salesforce Global Search does not run a full table scan every time a user types a keyword. Instead, it maintains an asynchronous, tokenized **search index** across searchable objects and fields. When a record is created or updated through the UI, API, or bulk load, Salesforce queues that record for indexing so searches return results in milliseconds.

Two independent gates govern whether a user sees a record in Global Search results:

1. **Searchability and indexing**: the object must have Search Status enabled (on custom objects, the **Allow Search** checkbox on the object definition in Object Manager), the specific field type must be searchable (for example, formula fields and encrypted fields with deterministic/probabilistic rules have specific search restrictions), and the record must have been indexed since creation or edit.
2. **Record access (sharing)**: Global Search **strictly enforces the Salesforce sharing model**. It never returns a record that the searching user cannot view through Organization-Wide Defaults (OWD), Role Hierarchy, Sharing Rules, Teams, or Manual Sharing.

| Search symptom | First layer to inspect | Typical root cause |
|---|---|---|
| No user (even Admin) can find a custom object in Global Search | Object Manager > Object Details | **Allow Search** is disabled on the custom object |
| Records imported minutes ago are absent, older records appear | Import timestamp & record detail URL | Search indexing backlog after a large bulk data load |
| Admin finds the record, but a standard user gets zero results | Sharing Settings, Role Hierarchy, Sharing Rules | The standard user lacks Read access to that record |
| User finds records by Name, but not by a custom Serial Number field | Field type & External ID / Search settings | Unsearchable field type (such as formula field) |
| Newly onboarded contractor finds unexpected records via search | Sharing Rules, Public Groups, Permission Sets | Overly broad sharing rule or `View All` permission |

When diagnosing a "missing data" ticket from Global Search, always check a known record ID directly in the browser URL (or via a SOQL query as an administrator) before assuming the migration failed. Proving the record exists in the database immediately separates an indexing or search-configuration problem from a data-loss incident.

## Configure Search Settings and Search Layouts

Under **Setup > Search > Search Settings**, administrators control org-wide search behaviors such as **Document Content Search**, **Auto-Complete**, **Search Optimization** (limiting results to records owned by the user in specific large objects), and the **Number of Search Results Displayed per Object**. Tuning result limits helps busy service desks find the right Case or Account on the first screen without scrolling through irrelevant matches.

For each object, **Search Layouts** (configured inside Object Manager > Search Layouts) decide which columns display in Global Search results, lookup dialogs, and list view action buttons. Putting `Serial Number`, `Account`, and `Status` as the first three columns on the custom Warranty object saves agents from clicking into five identically named records during a live phone call. You can also configure **Lookup Filters** on lookup fields to restrict which records users can select (for example, showing only Active Accounts on new Orders), keeping bad associations out of transactional data while respecting searchability.

Remember that custom objects created without a custom tab do not appear in the standard navigation bar, and if **Allow Search** was left unchecked during object creation, the object is completely invisible to Global Search regardless of permissions or tabs. Turning **Allow Search** on triggers indexing for the object, though large existing datasets take time to backfill.

## Understand Einstein Search enhancements

In modern Lightning Experience orgs, **Einstein Search** powers personalization, instant results as you type, and actionable search results (showing quick actions directly in the preview panel on hover). Personalization boosts records the user owns, recently viewed, or collaborates on frequently, and filters results automatically based on the user's geographic or pipeline context.

Crucially, Einstein Search personalization changes **ranking**, not **security**. A rep may notice a colleague's records appearing higher than before after collaborating on an Opportunity, or a contractor may discover records they technically always had Read access to under a broad `Public Read Only` OWD. Never treat a surprise search result as a search-engine bug; audit the underlying sharing configuration right away.

:::warning Bulk loads introduce temporary search indexing lag
Importing tens of thousands of records via Data Loader can cause a short delay before every new record appears in Global Search. Advise migration stakeholders to verify record counts through reports, list views, or SOQL queries immediately after a load rather than relying on Global Search within the first few minutes.
:::

## Pair search audits with Organization-Wide Defaults checks

The contractor finding in the brief is a textbook security audit lesson. When a user reports seeing records in search that "should be hidden," trace access from the foundation upward:

1. Check **Setup > Security > Sharing Settings** for the object's **Organization-Wide Defaults (OWD)**. If Account or Warranty OWD is `Public Read Only` or `Public Read/Write`, every internal user with object Read permission can locate those records through search, list views, and reports.
2. Check whether the user's **Profile** or assigned **Permission Sets** grant `View All` on the object or `View All Data` system-wide. Those permissions bypass record-level sharing completely.
3. Review **Public Group** membership and **Sharing Rules** to verify the contractor was not accidentally added to an `All Internal Users` rule or an overly broad regional group.

:::predict An administrator imports 200 new `Warranty__c` records and immediately searches for one record's serial number in Global Search with no results. Using the record's 18-character ID in the URL opens the record cleanly, and an admin confirms `Allow Search` is checked. Why might search still return zero results?
Either the search index has not finished processing the newly imported records yet, or the serial number field is a non-searchable type (such as a formula field) that Global Search ignores even when the record itself is indexed.
:::

## Run a repeatable locale and search verification checklist

Whenever a regional launch or bulk data migration completes, document a two-perspective verification pass in the change ticket. First, confirm as a System Administrator that `Allow Search` is enabled, Search Layouts display key distinguishing columns, and total record counts match the migration log. Second, log in as a representative standard user (and separately as a restricted contractor or partner user) to confirm expected records appear cleanly in Global Search, sensitive records stay hidden, and columns render in the user's correct locale format.

Keeping object search settings, Search Layouts, and OWD baselines documented together turns unpredictable "data vanished" or "data leaked" tickets into quick, structured audits.

:::exam-lens Search respects sharing and requires Allow Search
On the exam, whenever a user cannot find a custom object record in Global Search, check three things in order: is **Allow Search** enabled on the custom object, is the queried field searchable (and indexed), and does the user have Read access via the sharing model? Conversely, if a user finds records they should not see, fix OWD, Sharing Rules, or `View All` permissions rather than disabling search.
:::
