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

:::brief Change ticket: quarter-close currency mismatch and wrong fiscal grouping
At quarter close, the finance controller reports that a pipeline report mixes euros and US dollars into a single uncomparable total, opportunity close dates fall into the wrong fiscal quarter, and a newly opened subsidiary in Frankfurt sees US date formats and English labels by default. The approved change window is two hours. Before editing any setting in Setup, you need to separate org-wide company facts from individual user preferences, validate currency conversion impacts, confirm the fiscal year definition, and test the result in a standard user session without modifying live Opportunity records.
:::

## Separate company settings from user-level preferences

The most common cause of misconfigured Setup changes in Salesforce is confusing the organization layer with the user layer. Company Information (under Setup > Company Settings > Company Information) defines facts that govern the entire org: the organization name, primary contact, physical address, organization ID, storage usage, license inventory, default locale, default language, default time zone, and corporate currency. Changing a value on the Company Information page updates defaults for newly created users and sets org-wide baseline behavior.

Individual user records hold personal overrides: Locale, Language, and Time Zone. Locale controls how dates, times, addresses, and numbers display for that person (for example, `12/05/2026` versus `05/12/2026`, or `1,250.50` versus `1.250,50`). Language controls the text shown in standard buttons, tabs, Setup menus, and translated labels. Time Zone shifts displayed date/time values such as `CreatedDate` and Calendar events without altering the underlying UTC timestamp stored in the database.

| Setting layer | Controlled in Setup at | Who it affects | Typical ticket symptom |
|---|---|---|---|
| **Company default locale** | Company Information | New users (unless overridden on User) | Entire new regional team sees wrong date format on first login |
| **User locale** | User detail record (or user's My Settings) | One individual user | One sales rep misreads `03/04/2026` as March 4 instead of April 3 |
| **Company default language** | Company Information | New users without personal override | New subsidiary expects German UI labels after provisioning |
| **Corporate currency** | Company Information / Manage Currencies | Base currency for org reporting & conversion | Finance compares EMEA and US pipeline in one total |
| **User currency** | User detail record (in multi-currency orgs) | Personal default currency for new records | Rep creates a Quote in USD instead of EUR |
| **Fiscal year** | Fiscal Year settings | Every fiscal report, forecast, and dashboard | Daily close dates look right, but Q1 and Q2 totals are shifted |

Always triage a formatting ticket by asking one question first: does everyone see the symptom, or just one person? One person points directly to the User record. Every newly onboarded user in a region points to Company Information defaults and your user provisioning template.

## Configure single currency versus multiple currencies safely

In a single-currency org, the Locale setting on Company Information implicitly determines the currency symbol and decimal format shown across every currency field. No conversion happens because every record represents the same monetary unit.

When an organization expands across borders and transacts in euros, pounds, and dollars simultaneously, Salesforce offers **Multiple Currencies** (and optionally **Advanced Currency Management** for dated exchange rates). Enabling Multiple Currencies adds a `CurrencyIsoCode` field to standard and custom objects that carry currency fields, lets users pick a currency per record, and converts amounts into the corporate currency (and each user's personal currency) inside reports and list views.

Treat enabling Multiple Currencies as a one-way architectural decision during a change window. Once enabled in production, Salesforce does not provide a simple toggle to revert the org back to single-currency mode. Before clicking Enable in Setup, obtain written sign-off from finance, test the change in a Full Copy Sandbox, verify how integrations populate `CurrencyIsoCode` on inbound records, and confirm how downstream BI exports consume converted versus original amount columns.

When finance updates monthly exchange rates, choose between static conversion rates (which apply retroactively across all historical Opportunities in standard reports) and **Advanced Currency Management** (dated exchange rates, which lock conversion rates by date range for Opportunities and Opportunity Products). Remember a classic limitation when advising finance: dated exchange rates apply to Opportunities, Opportunity Products, Opportunity Schedules, and Opportunity-based reports, not to custom objects or Accounts directly.

## Define standard versus custom fiscal years before reporting

The Fiscal Year setting determines how Salesforce slices calendar dates into quarters and years for forecasts, opportunity reports, and dashboard date filters. Salesforce supports two models:

- **Standard Fiscal Year**: follows the Gregorian calendar structure (12 monthly periods, 4 quarters of 3 months each) and lets you pick which month the fiscal year starts (for example, February 1 for a retail business) and whether the fiscal year is named after its starting year or ending year.
- **Custom Fiscal Year**: supports non-Gregorian calendars such as 4-4-5, 4-5-4, or 13-period manufacturing calendars where quarters do not align neatly with calendar months.

Enabling Custom Fiscal Years is another irreversible platform choice. Once enabled, you cannot revert to a Standard Fiscal Year, and you must proactively define future fiscal years in Setup before teams attempt to forecast or close Opportunities into them. Always coordinate the fiscal year model with finance prior to building executive dashboards or territory quota allocations.

:::warning Changing fiscal year settings shifts historical report groupings
Modifying the fiscal year start month or switching to a custom fiscal model recalculates fiscal period groupings across existing Opportunity reports and forecasts immediately. Run and export baseline snapshots of Q1 through Q4 totals in a sandbox before applying the change to production.
:::

## Audit business hours, holidays, and org defaults together

Alongside locale, currency, and fiscal year, Company Settings houses **Business Hours** and **Holidays**. Support teams rely on these definitions to calculate Case escalation timers, Entitlement Milestone countdowns, and aging metrics accurately across regions. For example, a Frankfurt subsidiary may need Central European Time business hours paired with regional public holidays so a support case logged on a local holiday does not falsely breach an SLA response milestone.

Document each regional business-hours schedule with its exact time zone, active days, and attached holiday list. Keep the default org-wide Business Hours record clearly labeled so administrators know which schedule applies whenever a Case or Entitlement omits an explicit override.

:::predict A sales rep in London updates their personal Locale from `English (United States)` to `English (United Kingdom)`. Does that change the stored `CloseDate` value of an Opportunity or the currency amount saved on the record?
No. Locale controls display formatting for dates, times, and numbers in the user interface. Underlying dates and numeric amounts remain unchanged in the Salesforce database, and changing Locale never converts currency values.
:::

## Validate changes in a standard user session

After applying company, currency, and fiscal updates in a sandbox, never close the change ticket solely on what your System Administrator view displays. Log in as a representative standard user from the Frankfurt subsidiary and verify four concrete items:

1. A new Opportunity displays the expected currency code picker and converts cleanly into corporate currency inside a summary report.
2. Date fields display in the user's configured locale format rather than the org default.
3. A quarterly Opportunity report grouped by `Fiscal Period` places sample boundary dates (such as the last day of Q1 and the first day of Q2) into the exact quarters finance signed off on.
4. Existing records created before the change still reconcile against the exported pre-change finance totals.

Record the exact before-and-after Setup values, the sandbox test user name, and the timestamped report exports in the change ticket before scheduling the production deployment.

:::exam-lens Separate org-wide defaults from user overrides
Exam scenarios frequently mix a single user's complaint with an entire region's setup issue. Remember: User record overrides win for personal Locale, Language, Time Zone, and Currency; Company Information supplies the defaults for new users and sets the corporate baseline; enabling Multiple Currencies and Custom Fiscal Years are irreversible decisions that require planning and testing with finance.
:::
