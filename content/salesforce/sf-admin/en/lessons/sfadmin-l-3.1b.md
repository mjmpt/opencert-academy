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

:::brief Enablement ticket: standardizing quotes, price books, and products for global deals
Sales reps currently generate customer pricing quotes in disconnected spreadsheets, causing mismatched SKUs, unauthorized discounts, and missing product line totals inside Salesforce Opportunities. The finance director asks you to configure **Products**, **Price Books** (one Standard plus regional USD and EUR books), **Opportunity Products**, and **Quotes** (with Quote Syncing back to the Opportunity), and clarify how **Schedules** or **Big Deal Alerts** help managers review pricing before contracts go out.
:::

## How Products, Price Books, and Price Book Entries connect

Selling itemized offerings inside Salesforce requires understanding three linked objects:

1. **Product (`Product2`)**: the master catalog item (for example, `Enterprise Platform Subscription` or `Onboarding Workshop`) with its name, Product Code (SKU), Product Family, and active status.
2. **Price Book (`Pricebook2`)**: a list of prices for your products. Every org has exactly **one Standard Price Book** containing default list prices, and you can create **Custom Price Books** for regions, customer tiers, or partner discounts (for example, `EMEA Partner Price Book`).
3. **Price Book Entry (`PricebookEntry`)**: the junction record that links one **Product** to one **Price Book** with a specific **List Price** and (in multi-currency orgs) a specific **Currency**.

A fundamental Salesforce rule governs pricing setup: **a Product must have an active Standard Price Book Entry before it can be added to any Custom Price Book**. If a rep cannot find a brand-new SKU when building a Quote, check three boxes in sequence: is the Product `Active`, does it have an active Entry in the Standard Price Book (in the Opportunity's currency), and does it have an active Entry in the Custom Price Book selected on the Opportunity?

| Object | Purpose | Key admin constraint |
|---|---|---|
| **Product (`Product2`)** | Master catalog item (SKU, Family, Description) | Deactivate retired SKUs rather than deleting historical records |
| **Standard Price Book** | Master list price baseline for every product | Must exist and contain an active entry first |
| **Custom Price Book** | Regional, tier, or partner-specific pricing list | One Opportunity can reference **only one** Price Book at a time |
| **Opportunity Product (`OpportunityLineItem`)** | Line item on a deal (Quantity, Sales Price, Discount) | Drives Opportunity `Amount` automatically once added |
| **Quote & Quote Line Items** | Formal customer pricing proposal tied to an Opportunity | **Syncing** a Quote overwrites Opportunity Products & `Amount` |

## Enforce clean pricing with Opportunity Products

Once a rep chooses a Price Book on an Opportunity and adds **Opportunity Products**, Salesforce locks the Opportunity `Amount` field to the calculated sum of its line items (Sales Price × Quantity, adjusted by any discount). Reps cannot type a random lump-sum number into `Amount` that disagrees with the itemized products below.

Notice one strict restriction when reps switch Price Books mid-deal: changing the Price Book on an Opportunity that already has Opportunity Products **deletes all existing Opportunity Products** on that deal. Train sales teams to select the right regional or partner Price Book first before building line items.

## Configure Quotes and Quote Syncing cleanly

Enable **Quotes** under Setup > Feature Settings > Sales > Quotes > Quote Settings so reps can generate multiple proposal versions (for example, `1-Year Standard`, `3-Year Discounted`, `Optional Add-On Bundle`) under a single Opportunity. Each Quote inherits the Opportunity's Price Book and line items, and reps can render polished customer-ready PDFs directly from **Quote Templates** (customizing header logos, columns, terms, and signature blocks without code).

Because an Opportunity may carry three draft Quotes during negotiation, only **one Quote** can be **Syncing** with the Opportunity at any time. Clicking **Start Sync** copies that Quote's line items and totals onto the Opportunity and keeps both synchronized bidirectionally until stopped or switched to a different Quote. That way executive pipeline forecasts always reflect the exact proposal currently on the table.

## Optional accelerators: Product Schedules and Big Deal Alerts

Two standard Sales Cloud features solve common enterprise quoting tickets without custom code:

- **Product Schedules** (Quantity Schedules and Revenue Schedules): break a large multi-month contract into scheduled revenue recognition installments or staged hardware deliveries.
- **Big Deal Alerts**: automatically notify sales leadership by email whenever an Opportunity crosses a configured `Amount` and `Probability` threshold (for example, `Amount >= 250,000` and `Probability >= 70%`).

:::warning Never delete Products that appear on historical Opportunities
Deleting a Product or Price Book Entry referenced by past closed deals corrupts historical reporting and can be blocked by the platform. Always **deactivate** retired SKUs so historical Opportunities remain accurate while preventing reps from quoting them on new deals.
:::

:::predict A sales rep creates a new Opportunity in `EUR`, picks the `EMEA Custom Price Book`, and tries to add the new SKU `PRO-2026`. The search box returns zero products even though `PRO-2026` is Active. What is the most likely missing record?
Either `PRO-2026` does not have an active **Price Book Entry** in `EUR` inside the **Standard Price Book**, or it has not been added as an active `EUR` Price Book Entry inside the `EMEA Custom Price Book`. Both entries are required in the matching currency.
:::

## Audit catalog hygiene before launching Quotes

In a sandbox, test the full quoting cycle as a standard sales rep: select a regional Price Book, add two Opportunity Products, create two competing Quote versions, generate a PDF using your Quote Template, sync Quote B to verify Opportunity `Amount` updates automatically, and confirm deactivated SKUs no longer appear in the product picker. Verify Quote **Sharing** matches Opportunity access (default is Controlled by Parent) so only authorized deal team members see negotiated pricing.

## Handle multi-currency Price Books and quote approvals

In international orgs with **Multiple Currencies** enabled, every `PricebookEntry` belongs to a **single currency** (`USD`, `EUR`, or `GBP`). Adding a `USD` entry to the `EMEA Custom Price Book` does not automatically create an `EUR` entry. Whenever finance launches a new SKU globally, import or create the matching Standard Price Book Entries for **every active currency** first, then add the corresponding Custom Price Book Entries.

When sales reps negotiate steep discounts on itemized Quote Line Items, pair **Quotes** with an **Approval Process** tied to a `Max_Line_Discount__c` Roll-Up Summary field (`MAX` of Discount % across all Quote Line Items). That blocks reps from sending discounted customer PDFs before a manager signs off. Finally, train reps to verify that **Syncing** is enabled on the final winning Quote right before marking the Opportunity `Closed Won`, so finance billing exports always pull the exact agreed SKU quantities and net prices.

## Troubleshoot Quote Syncing and PDF template issues

When a sales rep opens a ticket saying "my Quote PDF is missing our new billing disclaimer" or "my Opportunity Amount stopped updating," check three concrete items in order. First, verify the rep selected the updated **Quote Template** inside the PDF preview dialog (older drafts remain active until deactivated). Second, check the Opportunity's **Quotes** related list to verify which Quote actually carries the `Syncing` checkbox (only one Quote can sync at a time). Third, confirm no custom **Validation Rule** or **Roll-Up Summary** mismatch is blocking the line-item sync. Testing one sample Quote sync in a sandbox after every Price Book update prevents last-day quarter-close surprises.

:::exam-lens Master the Standard Price Book rule and Quote Syncing
Three facts appear constantly on the exam: every Product needs an active **Standard Price Book** entry before joining any Custom Price Book; an Opportunity uses **one Price Book** at a time (changing it deletes existing line items); and **only one Quote can sync** with an Opportunity at a time, automatically updating Opportunity Products and Amount.
:::
