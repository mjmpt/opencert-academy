---
id: cts4fi-l-6.1b
exam: cts4fi
exam_version: "official SAP Learning certification page read 2026-12-11 (system based assessment)"
objective_ids: [s4fi-6.1]
lang: en
title: "Configuring the payment program: methods and company code settings"
summary: "Set payment method country and company code settings, sending and paying company codes, and payment parameters."
origin: ai-draft
sources:
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/configuring-the-payment-program
    title: "Configuring the Payment Program (SAP Learning)"
    checked: 2026-12-11
    expect: ["Sending company codes", "tolerance days"]
  - url: https://learning.sap.com/courses/configuring-additional-settings-in-financial-accounting-in-sap-s-4hana/running-the-payment-program
    title: "Running the Payment Program (SAP Learning)"
    checked: 2026-12-11
    expect: ["proposal run", "Payment Blocks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The first payment run proposal is chaotic: foreign vendors without methods, discounts missed, and a subsidiary paid by the wrong company. The consultant configures payment program company code settings, payment methods with country specificity, and run parameters before execution. Configuration is where payment runs are won or lost.

## What you need to know

### Payment methods combine country and company code settings

Payment methods have two components: country specific settings defining valid methods such as cheque or bank transfer, and company code specific settings for amounts, currencies, and grouping. Each method defines payment type outgoing or incoming, classification characteristics, master record bank requirements, document types for postings, and payment medium formats. The consultant enables bank transfer for domestic vendors with amount limits matching treasury policy. Method configuration breadth should mirror actual payment channels, not aspirational ones nobody uses.

Country validity times company code permission equals usable methods.

### Sending and paying company codes organise group payments

Company code settings define sending company codes, paying company codes, cash discount minima and maxima, tolerance days, and special G/L transactions eligible for payment. If company code A pays on behalf of B, B is the sending code and A the paying code, with automatic fallback when unspecified. The consultant configures central payment from the holding code for subsidiaries. Cross company payment design centralises liquidity while preserving sending code liability reporting.

Paying code executes. Sending code owns the liability view.

### Run parameters determine proposal content

The payment run parameters determine accounts and documents included: run date, identification, posting date, documents entered up to date, company codes, payment methods in priority order, next run date, and account selections. Method entry order matters because first method has first priority per item. The consultant sets parameters deliberately per run rather than accepting defaults blindly. Parameter discipline is where finance controls exactly which obligations convert into payments.

Parameters are the run contract. Set them knowingly every time.

### Discount and amount limits protect cash policy

Cash discount settings define minimum discount limits below which discounts are ignored for outgoing payments and maximum behaviours when periods exceed. Minimum and maximum payment amounts per method and company code exclude trivial or dangerous payments from runs. The consultant calibrates limits with treasury so runs respect liquidity floors. Limits encode treasury policy into executable configuration finance can audit. Unbounded runs convert every open item into cash outflow regardless of policy intent.

Treasury policy becomes executable limits in configuration.

Verification means reading the posted result back through a second view rather than remembering the transaction you entered. For the chaotic first payment run, display the document or balance with a read-only Fiori app or report, then check the fields that grade the task: company code, document type, posting date in the correct period, amounts on the right accounts, and cleared status where clearing applies. Watch the knock-on effects too: a payment run that posts documents but leaves exceptions unexplained, a valuation run whose proposal was never transferred, or an asset acquisition capitalised in the wrong area all pass the initial entry while failing the accounting outcome. Record the document numbers, run identifiers, and displayed balances with dates in the ticket, because on a system based assessment the posted state inside the practice system is the only evidence that counts, and behaviour after your posting is what the grader inspects. Treat the chaotic first payment run as a convergence problem rather than a single transaction: related master data, account determination, document types, and period settings must agree before postings land correctly, and when two views disagree the posted journal truth wins over configuration intentions. Build second-source checks matched to the object type. Company code setup proves itself through assigned chart of accounts and fiscal year variant displays. Document types prove themselves through number ranges and allowed account types. Payment runs prove themselves through proposal contents, exception lists, and cleared items. Asset postings prove themselves through asset master records, depreciation areas, and posted documents. When sources disagree, fix the source layer feeding the mistaken view rather than editing posted results by hand. Record outputs with timestamps, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky postings into defensible accounting, and under assessment time pressure it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly posted to the wrong period, account, or company code. Keep correction paths in mind while you work, because reversal documents, reset clearings, and reposted corrections preserve audit history far better than silent edits, and graders in practice systems inspect document chains and run logs rather than final balances alone when judging whether a task was performed properly.

## How it works in practice

Configure payment methods and company code settings for a clean first run.

1. Enable domestic bank transfer method with amount limits.
2. Set sending and paying company code relationships for subsidiaries.
3. Define cash discount limits and tolerance days parameters.
4. Specify special G/L transactions eligible for payment.
5. Save parameters and preview proposal selection criteria.

```bash
Payment program configuration: company code settings, payment methods, bank selection areas
Sending company codes: subsidiary codes paid by the holding paying code
Run parameters screen: run date, posting date, methods in priority order
Limits: minimum and maximum payment amounts per method
```

Configuration presents three areas of company code settings, payment methods, and bank selection requiring coordinated definition. Sending and paying relationships centralise execution legally. Run parameters then determine exactly which documents proposals select. Amount and discount limits embed treasury policy into proposal generation. Previewing selection criteria proves configuration before execution creates documents.

| Setting | Controls | Run failure when wrong |
|---|---|---|
| Payment method country settings | Available channels per country | Vendors lack payable methods |
| Sending paying codes | Execution entity | Wrong company pays |
| Run parameters | Proposal document selection | Wrong items proposed |
| Amount limits | Payment size bounds | Trivial or dangerous payments run |

## Common pitfalls

- **Defaults accepted blindly.** Proposals inherit accidents. Set parameters knowingly.
- **Methods enabled without channels.** Items fall to exceptions. Mirror real channels only.
- **Paying code confusion.** Subsidiaries pay wrongly. Map sending paying deliberately.
- **No amount limits.** Liquidity floors breached by runs. Calibrate with treasury.
- **Method order ignored.** Priority decides fallbacks. Order methods intentionally.

## Exam focus

- Configure payment methods at country and company code levels.
- Define sending and paying company code relationships.
- Set run parameters and discount limits.
- Preview proposal selection before execution.

## Summary

- The chaotic first payment run comes first: read current cluster state before changing anything.
- **Payment methods combine country and company code settings**: Payment methods have two components: country specific settings defining valid methods such as cheque or bank transfer, and company code specific settings for amounts, currencies, and grouping.
- **Sending and paying company codes organise group payments**: Company code settings define sending company codes, paying company codes, cash discount minima and maxima, tolerance days, and special G/L transactions eligible for payment.
- **Run parameters determine proposal content**: The payment run parameters determine accounts and documents included: run date, identification, posting date, documents entered up to date, company codes, payment methods in priority order, next run date, and account selections.
- **Discount and amount limits protect cash policy**: Cash discount settings define minimum discount limits below which discounts are ignored for outgoing payments and maximum behaviours when periods exceed.
- Prove posted state with displayed documents and balances, not entry success alone.
