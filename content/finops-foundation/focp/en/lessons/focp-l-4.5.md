---
id: focp-l-4.5
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.5]
lang: en
title: "Licences, seats, and the renewal you prepare a year ahead"
summary: "Manage software licences and SaaS as consumption-based cost: read the terms, watch over-deployment and shelfware, reclaim entitlements, and bring usage evidence to the renewal."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/licensing-saas/
    title: "Licensing & SaaS (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "minimize over-deployment (a compliance risk) or under-deployment (shelfware/waste)"
      - "audits and compliance can be called for"
      - "buying a duplicate through the marketplace may be wasteful"
      - "license and saas terms are reviewed at renewal"
  - url: https://www.finops.org/framework/capabilities/rate-optimization/
    title: "Rate Optimization (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "many of these discount constructs exist with saas, data cloud platform, and license providers"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Halcyon Insurance and the renewal that arrived early

Halcyon Insurance has a monitoring platform with 1,200 licensed seats and an observability contract that renews in ninety days. The procurement team asked for a usage view and received a list of assigned accounts. Nobody had compared assignments to activity. A separate letter from a database vendor asked Halcyon to confirm its licence position within thirty days, and the platform team mentioned in passing that the same database is already covered by a bring-your-own-licence right in the cloud agreement. Three teams, three facts, one renewal calendar, and no shared view of any of it.

:::

## Licences are not cloud, even when they are billed with cloud

Start with the rights the contract grants, the software actually deployed and the value active users receive. Compare entitlements with installations or assigned seats using the vendor's licensing metric. Excess deployments may expose the organization to a compliance issue. Paid rights sitting unused are a different problem and may be a saving at renewal.

Most organizations run a hybrid combination of licensed software, public cloud, private cloud, data centre, and SaaS products. The framework notes that this environment can be more complex in organizations with long-established on-premises data centres that are adopting cloud, AI, data cloud platforms, and other newer technology categories. The licences themselves may be for operating systems, individual software components of applications, databases, or platform software. The SaaS products may be hosted enterprise applications such as CRM, databases, messaging platforms, or data warehouses, or they may be the tools that deploy, monitor, analyse, and secure the estate.

Three properties separate this spend from a cloud invoice, and each one changes how you manage it.

Licence and SaaS contracts typically run for multiple years, or grant perpetual licence rights, rather than billing month to month. They often allow for true ups, letting an organization increase the number of licences it is paying for, but not true downs to decrease the number. And because vendors do not have a real-time view of what is being used, audits and compliance can be called for, and if more licences are used than are allowed, penalties can attach.

Check the cloud invoice for marketplace charges and ask Procurement about invoices that software vendors send directly. A SaaS invoice may show only a subscription total. Request the usage export or licence inventory when you need to attribute that total to teams.

Read the pricing schedule twice. First identify the primary unit, such as a seat, user, processor core or gigabyte of storage. Then look for separate charges tied to logins, API calls or stored data. A fixed seat count can still produce a variable bill if the team exceeds an API allowance.

## Over-deployment, under-deployment, and the two ways to lose

The framework's definition gives the two failure modes in a single phrase. Over-deployment is a compliance risk. Under-deployment is shelfware, which is waste. A licence position that is wrong in either direction costs money, and the direction determines whether the cost arrives as a penalty or as an unused line on the invoice.

Over-deployment is the one that surprises teams, because the trigger is usually a technical change rather than a purchasing decision. An engineer installs a database option on a new cluster, a container image includes a component nobody counted, an automation tool starts reporting on a server that was not in the licence count. The vendor has no real-time view of this, which is exactly why audits and compliance can be called for. A licence position you cannot evidence is a licence position you cannot defend.

Under-deployment is the quieter loss. Seats assigned to leavers, entitlements bought for a project that closed, tiers that include features nobody uses, a SaaS platform whose consumption-based meters were sized for a launch that never happened. The framework's own list of waste reduction examples includes redundant licences and inactive SaaS user entitlements, which is where this capability meets usage optimization.

A third failure is paying twice. A team launches a cloud image whose hourly rate includes a licence. Procurement already owns rights that might qualify for bring your own licence (BYOL). Check the product, version, host restrictions and contract before switching images. Owning a licence somewhere in the business does not automatically make it portable.

| Buying route | How it behaves | Flexibility | Who should be in the room |
|---|---|---|---|
| Organizational agreement | Provides for a certain number of users or processor cores, usually multi-year | True ups, limited true downs | Procurement, ITAM or SAM, FinOps |
| Perpetual licence | One-time right with support commitments | Fixed for the life of the right | Procurement, legal, ITAM or SAM |
| SaaS subscription | Per seat, per user, per core, or consumption-based, often with secondary meters | Renewal is the main lever | Procurement, FinOps, application owner |
| Cloud marketplace purchase | More of an on-demand experience, terms may differ from your agreement | Check cancellation terms and minimum spend | Procurement, FinOps, architecture |
| Licence included with a cloud resource | Billed by the minute with the resource | Follows the resource | FinOps, architecture |
| Bring-your-own-licence in cloud | Uses existing rights, subject to vendor rules | Depends on the rights held | ITAM or SAM, architecture, legal |

The framework also notes that in the case of licensed operating systems or databases, cloud providers may include the cost of licences in certain versions of cloud resources and charge by the minute, and that in other cases the licences are more expensive than the virtual resource running them, and the cost of licences may or may not be covered by other discounts that apply to those resources, such as savings plan, committed use, or reserved instance discounts. That last clause catches teams who assume a commitment covers the whole line.

## Reclaiming entitlements and preparing a renewal

The framework puts the crawl maturity behaviour plainly: licence and SaaS terms are reviewed at renewal, largely after the commitment is already in place. Everything useful in this capability is about moving that review earlier.

Start with a monthly reclamation cycle. Regular reviews of licence assignments and SaaS user entitlements can identify savings without impacting business operations, and the framework's shift-left description for this capability is to reclaim unused entitlements as a designed lifecycle step rather than an annual audit finding.

```csv
product,basis,entitled,assigned,active_30d,contract_end
monitoring_platform,per_seat,1200,1200,860,2027-03-31
database_enterprise,per_core,48,52,49,2027-06-30
crm_platform,per_seat,300,300,214,2027-01-15
```

For a consumption contract with a spending commitment, add a separate view. Compare cumulative charges with the contract amount and check when overage pricing starts. At the current rate of spending, in which month will the team use up its allowance?

The database agreement counts assigned cores, so compare 52 assigned with 48 entitled. The 49 active cores measure usage and do not determine compliance under these terms. The four-core gap needs investigation. The table cannot prove a BYOL right. Ask ITAM, procurement and legal to check the contract, deployment records and any applicable cloud rights before replying to the vendor.

For the renewal itself, the framework's walk maturity level describes the mechanism: a pre-signature checklist compares pricing, commitment, marketplace, and BYOL options against validated demand. That checklist is the whole method in one sentence. Validated demand means the usage evidence from your own data, not the vendor's forecast. Pricing, commitment, marketplace, and BYOL are the four routes in the table above, compared on the same page.

Check the notice period before promising a saving. Removing access today may release a seat for another user while leaving the contractual minimum unchanged for years. Count a lower invoice only from the date on which the supplier accepts a smaller commitment. Work back from that date to schedule the usage review and approval.

:::exam-lens Compliance risk versus waste, and who owns the contract

Consider a question that distinguishes the two failure modes. Over-deployment is the compliance risk: more licences in use than the contract allows, discoverable in an audit, with penalties attached. Under-deployment is shelfware and waste: licences paid for and not used. An answer that swaps the two, or that treats both as a cost issue only, is wrong.

Consider another on ownership. Procurement is typically responsible for procuring licences and software on behalf of the organization, and ITAM or SAM is the function to involve for how externally purchased licences are actually used. The FinOps team supplies usage and cost data and makes the tradeoffs visible; it does not replace either function. An answer that has FinOps negotiating the contract alone, or ITAM owning the consumption data, is wrong.

Timing matters. A team that reviews terms only at renewal may have already missed the notice deadline. Check minimum quantities, cancellation rights and adjustment dates before assuming either a licence contract or a cloud commitment can be reduced next month.

:::

:::warning The seat count that includes leavers

Assigned is not the same as active. A reclamation programme that reports assigned seats will find almost no savings, because the platform team assigns a seat to every new starter and never removes one. Measure activity over a defined window, agree the window with the application owner, and separate leavers, service accounts, and shared accounts before proposing a reduction. The same caution applies to automated reclamation: the framework's run maturity level ties reclamation triggers to usage thresholds, and a threshold that disables an account someone still needs is a worse outcome than an unused seat. Reclaim in a reviewable batch, and keep the restore path documented.

:::

:::predict A team finds 340 inactive seats on a 1,200 seat contract that renews in ninety days. What should they propose?
A reduction at renewal, with the usage evidence attached, and a reclamation process for the seats that can be released immediately. The immediate release matters if the contract bills by seat in arrears, but the bigger lever is the renewal, because the contract sets the number for the next term. The proposal should also cover the assignment process, since 340 inactive assignments out of 1,200 suggests a provisioning default rather than one-off neglect. What it should not do is assume the contract can be reduced mid-term: true downs are typically not available, which is why the renewal date is the deadline that matters.

:::

## What Halcyon did before the ninety day mark

Halcyon built one view with three columns per product: entitled, assigned, active. The monitoring platform lost 340 assignments to reclamation and the renewal was negotiated at the active count plus a growth allowance the application owner signed off. The CRM seats were reduced at renewal with a plan for onboarding.

The database question took two weeks and three teams. ITAM confirmed the BYOL right covered two of the four excess cores under the cloud agreement, legal confirmed the vendor's audit clause required a response within the stated window, and procurement agreed the true up. The exposure was closed at a fraction of what a penalty would have cost, and the licence position for that product has been on the monthly review ever since.

The change that made the difference was not analytical. It was a calendar entry: every licence and SaaS contract with a renewal date entered into the FinOps reporting, with the review starting a full term before the signature date.
