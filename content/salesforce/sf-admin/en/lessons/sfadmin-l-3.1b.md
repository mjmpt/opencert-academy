---
id: sfadmin-l-3.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-3.1]
lang: en
title: Opportunity products, quotes, and sales productivity
summary: "Configure products, price books, quotes, and opportunity tools so pricing, quotes, and approvals agree."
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

A quarter closes with quotes that do not match opportunity totals, discounts nobody approved, and reps quoting from an expired price book. The administrator audits price book assignment, quote lineage, and discount guardrails, then tightens the settings so the next quote a customer signs matches the revenue finance forecasts. The ticket touches products, quotes, and approvals in one chain.

## What you need to know

### Price books version the sellable catalogue

A price book holds products with prices for a market or channel. Opportunities select a price book, and line items price from it. An expired or wrong price book produces quotes that are internally consistent and commercially wrong. The audit found enterprise deals on the standard price book because reps never changed the default. Active price book discipline and rep guidance, not formula repair, fixed the variance.

Wrong price book means wrong prices everywhere downstream. Check the book before the lines.

### Opportunity products carry the priced truth

Each line item stores product, quantity, unit price, and discount, with totals rolling to the opportunity. Editing the header amount without touching lines creates the mismatch finance reported. Discount fields need guardrails through validation or approvals where margins matter. The administrator added an approval threshold for deep discounts and a report comparing header totals to line totals, which surfaced the remaining spreadsheet deals in one pass.

Header and lines must reconcile. Report the difference instead of trusting either side.

### Quotes snapshot the offer at a moment

A quote captures line items, terms, and totals as issued to the customer. Later price book changes do not rewrite issued quotes, which is correct commercial behaviour and a reporting trap for anyone expecting live prices. Status values track draft, in review, and presented states. Keeping exactly one primary quote per opportunity in play avoids customers receiving two different offers under one deal name.

Quotes freeze the offer. Expecting live prices on issued quotes misunderstands the snapshot.

### Sales productivity tools guide the next action

Path guidance, activity capture, and list views tuned per team keep reps moving without admin intervention. Productivity settings that nag without helping get bypassed into notes fields. The rebuild paired each stage with one required next step field and one guidance line, then measured completion in the stage report. Tools earn adoption when they remove work, and the exam tests picking the guiding tool over the punitive one.

Guidance that removes work gets used. Guidance that only audits gets bypassed.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the quote and pricing reconciliation and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Reconcile quote, line item, and header totals and guard discounts by threshold.

1. Audit active price books and the book assigned to open enterprise opportunities.
2. Reassign wrong book opportunities and reprice lines from the correct book.
3. Run the header against line totals report and fix spreadsheet priced deals.
4. Add discount threshold approval so deep discounts route before quoting.
5. Verify one quote end to end from lines to presented status as a rep.

```sql
SELECT Id, Name, PriceBook2Id, Amount FROM Opportunity WHERE StageName NOT IN ('Closed Won', 'Closed Lost') LIMIT 10
SELECT OpportunityId, SUM(TotalPrice) line_total FROM OpportunityLineItem GROUP BY OpportunityId HAVING SUM(TotalPrice) > 0 LIMIT 10
SELECT Id, Name, GrandTotal, Status FROM Quote WHERE OpportunityId IN (SELECT Id FROM Opportunity WHERE IsClosed = false) LIMIT 10
```

The queries trace the money chain. Opportunities show the assigned price book and header amount. Line item sums show priced detail per deal. Quotes show the issued snapshot totals and statuses. Comparing the three row sets catches wrong book assignment, header only deals, and stale quote snapshots separately. Finance signed the fix because each variance class had its own query and its own count.

| Artefact | Source of truth | Common break |
|---|---|---|
| Price book | Active catalogue per market | Expired book on enterprise deals |
| Line items | Opportunity products | Header edited without lines |
| Quote | Issued snapshot | Two primaries on one deal |
| Approval | Discount threshold | Deep discounts unreviewed |

## Common pitfalls

- **Debugging formulas when the price book is wrong.** Book first, lines second, formulas last.
- **Editing headers without lines.** Totals diverge silently. Reconcile header against line sums in a report.
- **Expecting quotes to track live prices.** Issued quotes are snapshots by design.
- **Allowing unguarded deep discounts.** Threshold approvals protect margin before the customer sees numbers.
- **Letting reps pick books freely.** Defaults plus guidance beat free choice for revenue accuracy.

## Exam focus

- Assign price books per market and guide reps to the correct default.
- Keep opportunity products as the priced source under header amounts.
- Treat quotes as snapshots with one primary per opportunity.
- Route deep discounts through threshold approvals before issuing.

## Summary

- **Price books version the sellable catalogue**: A price book holds products with prices for a market or channel.
- **Opportunity products carry the priced truth**: Each line item stores product, quantity, unit price, and discount, with totals rolling to the opportunity.
- **Quotes snapshot the offer at a moment**: A quote captures line items, terms, and totals as issued to the customer.
- **Sales productivity tools guide the next action**: Path guidance, activity capture, and list views tuned per team keep reps moving without admin intervention.
- Prove the end state as an affected user and record before and after values in the ticket.
