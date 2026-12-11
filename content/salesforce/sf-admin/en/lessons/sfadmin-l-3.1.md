---
id: sfadmin-l-3.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.1]
lang: en
title: Sales features for accounts, contacts, and opportunities
summary: "Configure accounts, contacts, opportunities, and path based selling so pipelines stay honest and forecastable."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-applications-activities-and-mobile/review-sales-and-marketing-applications
    title: "Review Sales and Marketing Applications (Trailhead)"
    checked: 2026-12-11
    expect: ["Review Sales and Marketing Applications", "sales process"]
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

Sales leadership cannot forecast because opportunity stages mean different things per region, contacts duplicate across accounts, and account teams edit records they should only view. The administrator aligns stage definitions with guidance, tightens contact hygiene rules, and separates record access from edit access, then proves the pipeline report agrees with the list view each manager trusts.

## What you need to know

### Accounts and contacts form the customer spine

Accounts represent organisations. Contacts represent people at those accounts. Opportunities attach to accounts and often to primary contacts. Duplicates arise when the same person exists under two accounts, which breaks reporting by account and territory. Hygiene starts with required account linkage on contacts and duplicate checks at entry, then periodic merge governance. Handy shortcuts such as free text company fields on leads must convert cleanly or the spine grows duplicates daily.

Customer records are one spine. Link contacts to accounts deliberately or reporting forks quietly.

### Opportunity stages need shared meaning

Stages drive pipeline reports, forecasts, and automation triggers. Regional variants with local stage names make org wide forecasting meaningless. Path guidance and required fields per stage keep entry honest at the moment of change. The alignment kept one org wide stage list and moved regional nuance into guidance text and substatus fields the forecast does not read. Renaming stages after history exists breaks historical reports, so the change shipped once with sales leadership sign off.

One stage list per forecast. Regional nuance belongs in guidance, not in stage names.

### Products attach through opportunity line items

Products and price books define what can be sold and at what list price. Opportunity products carry quantity, price, and discount, and totals roll into the opportunity amount when configured. Quotes read those lines. A pipeline that ignores opportunity products misstates revenue even when header amounts look plausible. Checking product attachment on large opportunities during the audit found three deals priced in spreadsheets with no line items at all.

Header amounts without line items are wishes. Forecast from opportunity products where revenue matters.

### Access splits viewing from editing per team

Account teams need visibility for collaboration while edit rights stay narrow. Sharing settings grant record access. Object and field permissions grant capability. The complaint mix separated cleanly: managers needed broader view through sharing, reps needed edit protection through permissions. Fixing both layers in one ticket required stating which layer owned each symptom before any setting changed, a habit that prevents opening edit rights to solve a view problem.

View problems and edit problems need different layers. Name the layer before opening Setup.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the sales pipeline alignment and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Align stages, contacts, and access, then reconcile list view against forecast report.

1. Standardise the stage list with sales leadership and move regional detail into path guidance.
2. Set required stage fields and guidance so stage changes carry next steps.
3. Review contact account linkage and run duplicate checks on the worst offenders.
4. Attach products to the three spreadsheet priced opportunities and compare totals.
5. Adjust sharing for manager view and permissions for rep edit, then reconcile both views.

```sql
SELECT StageName, COUNT(Id) opp_count, SUM(Amount) total_amount FROM Opportunity GROUP BY StageName ORDER BY StageName
SELECT Id, Name, AccountId, Email FROM Contact WHERE AccountId = null LIMIT 20
SELECT Id, Name, Amount FROM Opportunity WHERE Id IN (SELECT OpportunityId FROM OpportunityLineItem) LIMIT 5
```

The queries give sales leadership its alignment evidence. Stage groupings show whether one shared stage vocabulary now aggregates the pipeline. Contacts without accounts show the spine leaks. Opportunity products samples prove revenue lines exist under headers. Running the stage grouping before and after alignment is the forecast proof, because managers sign numbers they can reproduce from a query they watched run.

| Sales object | Owns | Forecast risk |
|---|---|---|
| Account | Organisation and owner | Duplicate accounts split totals |
| Contact | Person at an account | Unlinked contacts vanish from account views |
| Opportunity | Deal stage and amount | Stage drift breaks forecasts |
| Product lines | Priced revenue detail | Header only deals misstate revenue |

## Common pitfalls

- **Letting regions fork stage names.** Forecasts then sum incompatible stages. Keep one list, guide locally.
- **Ignoring unlinked contacts.** Account reporting silently loses people. Require linkage and cleanse repeats.
- **Trusting header amounts alone.** Spreadsheet priced deals hide missing line items. Check product attachment.
- **Opening edit rights to fix view tickets.** Sharing grants view. Permissions grant capability. Separate them.
- **Renaming stages casually.** Historical reports break. Ship renames once with sign off recorded.

## Exam focus

- Configure accounts and contacts as one linked customer spine.
- Standardise opportunity stages with per stage guidance and required fields.
- Attach products and price lines so revenue reports read detail, not wishes.
- Separate sharing view issues from permission edit issues in every ticket.

## Summary

- **Accounts and contacts form the customer spine**: Accounts represent organisations.
- **Opportunity stages need shared meaning**: Stages drive pipeline reports, forecasts, and automation triggers.
- **Products attach through opportunity line items**: Products and price books define what can be sold and at what list price.
- **Access splits viewing from editing per team**: Account teams need visibility for collaboration while edit rights stay narrow.
- Prove the end state as an affected user and record before and after values in the ticket.
