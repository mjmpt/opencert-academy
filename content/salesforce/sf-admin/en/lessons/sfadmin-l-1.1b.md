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

## Scenario

Two companies merged their Salesforce orgs into one production org. Users from the acquired firm report that global search misses their legacy object, date formats differ between teams sitting together, and currency symbols appear wrong on quotes. An audit finding asks the administrator to document every org wide default that differs from the new company standard and to fix the defaults without breaking the records each team already created.

## What you need to know

### Defaults apply at creation, then records keep their values

A new record inherits org and user defaults at the moment it is created. Changing a default later does not rewrite existing records, which is why merged orgs contain mixed currencies and locales long after settings change. The audit therefore splits into two lists: defaults to fix for future records and existing records to cleanse deliberately. Reports that mix old and new formats need data fixes, not hope that a settings change will rewrite history.

Write the two lists separately. Settngs fixes are instant. Record fixes need a data plan with counts.

### Search coverage is an object level decision

Each object has a searchable setting that governs whether its records appear in global search. Custom objects created for internal tracking sometimes arrive with search disabled, while standard objects users expect are always present. During the merger the legacy object was present in the database and visible in reports yet absent from search, which filled the ticket queue. Enabling search restores discovery, and the administrator confirms the index has caught up before declaring the fix complete.

A record visible in a list view but absent from search points at the object search setting, then at index timing.

### Locale and language defaults follow the user, with org guidance

New users receive locale and language defaults from the org provisioning path, then personal settings override them. Grouping users by subsidiary and checking their actual locale values finds the pattern faster than interviewing everyone. Date format, number format, and time zone are locale driven. Interface language is a separate user choice. Recording both values per affected user prevents fixing dates for users whose real complaint was labels in another language.

Collect locale and language as two columns. Mixed tickets usually mean two different settings share one complaint thread.

### Audits need a baseline export before the fix

Exporting the affected user rows and the currency table before changing anything gives the change window a measurable before state. After the fix, the same export proves which defaults moved and which records were intentionally left alone. Auditors accept exports plus dated screenshots. They rarely accept memory. Keep the baseline file with the ticket so a reviewer can recount the affected population without asking the administrator again.

Export first, change second, export again. The pair of files is the audit evidence.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the merger defaults audit and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Run the merger audit and fix org wide defaults without rewriting history by accident.

1. Export users with locale, language, and time zone values for the acquired subsidiary.
2. Export CurrencyType rows and the fiscal year definition as the baseline.
3. Enable search for the legacy object and confirm a known record appears in global search.
4. Correct locale defaults for the affected users and leave existing record currencies untouched.
5. Re-export both tables and attach the before and after pair to the audit ticket.

```sql
SELECT Id, Name, LocaleSidKey, LanguageLocaleKey, TimeZoneSidKey FROM User WHERE IsActive = true
SELECT QualifiedApiName, IsSearchable FROM EntityDefinition WHERE QualifiedApiName IN ('LegacyOrder__c', 'Account', 'Opportunity')
SELECT Id, IsoCode, ConversionRate FROM CurrencyType WHERE IsActive = true
```

The three queries give the audit its evidence. User rows carry locale, language, and time zone as separate fields, which separates date complaints from label complaints. EntityDefinition shows whether the legacy object is searchable. CurrencyType rows prove which rates were live before defaults changed. In a real org the administrator exports these rows to CSV and keeps the files. The queries here are the shape of that export.

| Finding | Fix layer | Records need cleansing |
|---|---|---|
| Dates in wrong format for one team | User locale values | No, display only |
| Legacy object missing from search | Object searchable setting | No, index catches up |
| Quotes in mixed currencies | Currency defaults for new records | Yes, per record decision |
| Labels in wrong language | User language setting | No, interface only |

## Common pitfalls

- **Expecting settings changes to rewrite records.** Defaults govern new records. Existing rows keep their values.
- **Merging locale and language into one fix.** Dates and labels are separate user settings with separate fixes.
- **Enabling search and declaring victory instantly.** Confirm a known record through global search as a standard user.
- **Skipping the baseline export.** Without before values the audit cannot prove what changed.
- **Touching currencies during a locale fix.** Currency changes need finance. Locale fixes do not. Keep scopes separate.

## Exam focus

- Audit org wide defaults with exports before changing them.
- Separate locale, language, time zone, and currency in every finding.
- Fix search settings at object level and verify through global search.
- Plan record cleansing separately from default changes.

## Summary

- **Defaults apply at creation, then records keep their values**: A new record inherits org and user defaults at the moment it is created.
- **Search coverage is an object level decision**: Each object has a searchable setting that governs whether its records appear in global search.
- **Locale and language defaults follow the user, with org guidance**: New users receive locale and language defaults from the org provisioning path, then personal settings override them.
- **Audits need a baseline export before the fix**: Exporting the affected user rows and the currency table before changing anything gives the change window a measurable before state.
- Prove the end state as an affected user and record before and after values in the ticket.
