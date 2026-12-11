---
id: sfadmin-l-1.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.1]
lang: en
title: Company settings, locale, currency, and fiscal year
summary: "Configure company profile, locale and language, currencies, fiscal year and search settings so every user sees consistent org wide values."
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

At quarter close the finance team reports that amounts in euros and dollars are summed together on one report, dates show in the wrong fiscal period, and a new subsidiary in a second country sees another language by default. The change window is two hours. The administrator must separate company facts from user preferences, set locale and currency correctly, define the fiscal year before any report runs, and prove the result in a standard user session without touching record data.

## What you need to know

### Company settings describe the org, user settings describe the person

Company profile information holds the org name, the primary contact details, and the fiscal year definition that apply to everyone. Locale settings on the user record control date and number formats for that person. Language settings control the labels shown in the interface. Confusing these layers causes the classic ticket where an admin fixes a users date format in company settings and changes it for the whole org. Record the layer for every complaint before opening Setup, because the fix location follows the layer.

Ask who sees the symptom. One user points to the user record. Everyone points to company or org wide settings.

### Currency decides how money is stored and converted

The org currency is the base currency for records. Additional currencies in multi currency orgs let records carry their own currency and convert amounts for reporting. A report that sums amounts without regard to currency mixes values that were never comparable. Enabling multi currency, setting active currencies, and fixing exchange rates are separate steps, and each needs finance sign off. Never enable multi currency in a change window without a rollback note, because converting existing amount fields back is painful.

Money tickets need the currency lens first. Check the record currency, the org currency, and the report conversion before blaming the formula.

### Fiscal year definitions drive every period report

The fiscal year setting defines when the fiscal year starts and whether it uses a custom period structure or a simple calendar aligned year. Reports grouped by fiscal period, forecasts, and dashboard date ranges all read this definition. Changing it after historical data exists rewrites period groupings in reports, so the change belongs in a planned window with finance present. A wrong fiscal start date produces reports that look correct month by month while every quarter total is wrong.

Period complaints with correct daily data usually mean the fiscal definition, not the records, is wrong.

### Search settings trade speed against coverage

Salesforce search settings control which objects are searchable and how search indexes records. Disabling search for an object removes it from global search results for users, which can look like missing data. Search index freshness also matters after bulk loads. During an audit finding about exposed records in search, the administrator checks object search settings beside sharing, because search respects sharing but surprised users often report records they can now find for the first time.

Missing from search is not missing from the org. Check the object search setting and the users access together.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the company foundation settings and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Fix the company foundation in one window, in dependency order, and prove each layer separately.

1. Record the current company profile, fiscal year, and active currencies with screenshots for the ticket.
2. Set the fiscal year definition with finance in the room and confirm the first fiscal period dates.
3. Review active currencies and exchange rates, then verify a converted amount on a known record.
4. Check search settings for the objects users report missing and confirm sharing permits the records.
5. Log in as a standard user from the affected subsidiary and verify language, locale, and amounts.

```sql
SELECT Id, Name, DefaultCurrencyIsoCode FROM Organization
SELECT Id, IsoCode, ConversionRate, IsActive FROM CurrencyType
SELECT FiscalYearName, StartDate, EndDate FROM FiscalYear
SELECT Id, Name, CurrencyIsoCode, Amount FROM Opportunity WHERE StageName = 'Closed Won' LIMIT 5
```

The queries separate the three layers that tickets blur. Organization shows the org base currency. CurrencyType shows which currencies are active and the conversion rates applied in reports. FiscalYear shows the period boundaries finance agreed. The Opportunity sample proves amounts carry their own currency before any report sums them. Capturing these rows before the window gives the reviewer a baseline that clicks alone cannot provide.

| Layer | Owned by | Symptom when wrong |
|---|---|---|
| Company profile | Org administrators | Every user sees wrong org name or fiscal periods |
| Locale and language | Each user record | One user sees unfamiliar dates or labels |
| Currency setup | Org plus finance | Amounts summed across currencies |
| Search settings | Org administrators | Records exist but never appear in search |

## Common pitfalls

- **Changing company settings for one user complaint.** Locale and language live on the user. Fix the record, not the org.
- **Enabling multi currency casually.** Conversion affects reports and existing amounts. Plan it with finance and a rollback note.
- **Editing the fiscal year mid quarter.** Period groupings in closed reports change. Schedule it with finance present.
- **Blaming search for a sharing problem.** Search respects access. Check settings and sharing together.
- **Skipping the standard user check.** Admin views hide locale and currency effects. Prove it as the affected user.

## Exam focus

- Separate company, locale, language, and currency layers before changing anything.
- Set fiscal year definitions with finance and record period boundaries.
- Enable currencies and rates deliberately, never as a quick fix.
- Verify search settings beside sharing when records seem missing.

## Summary

- **Company settings describe the org, user settings describe the person**: Company profile information holds the org name, the primary contact details, and the fiscal year definition that apply to everyone.
- **Currency decides how money is stored and converted**: The org currency is the base currency for records.
- **Fiscal year definitions drive every period report**: The fiscal year setting defines when the fiscal year starts and whether it uses a custom period structure or a simple calendar aligned year.
- **Search settings trade speed against coverage**: Salesforce search settings control which objects are searchable and how search indexes records.
- Prove the end state as an affected user and record before and after values in the ticket.
