---
id: focp-l-2.2
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-2.2]
lang: en
title: "Allocation starts before the first tag: hierarchy, labels and metadata"
summary: "The three strategies that make up allocation, how accounts, tags and derived metadata cover different spend, and how to measure whether any of it is working."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/allocation/
    title: "Allocation (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "account structures, tags, labels and derived metadata to identify categories"
      - "ownership and metadata standards are enforced at the point a resource is created"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "define the organizational metadata to categorize, allocate and summarize technology cost and usage"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Four accounts and a bill nobody owns
Northwind Logistics has just closed the quarter, and 18 percent of the cloud bill sits in a line called unallocated. Three accounts have no owner tag because they were created by a contractor during a migration. One subscription is named sub-prod-2, which tells the analyst nothing about which business unit pays for it. The platform team also runs a shared Kubernetes cluster that Finance has never seen broken out. The CFO has asked for a cost per business unit next month, and the FinOps lead has to explain that the gap is not a reporting problem.
:::

## Allocation answers a question the bill does not

The FinOps Foundation describes allocation as defining strategies to assign and share cost and usage using "account structures, tags, labels and derived metadata to identify categories" that costs are assigned to. The purpose is accountability: it is the mechanism behind the principle that everyone takes ownership for their technology usage. A charge is not allocated because it was reported. It is allocated when a named person can be shown the number and asked about it.

The capability rests on three strategies, and the framework is direct that "allocation will require three primary strategies": an allocation strategy, a tagging strategy, and a shared cost strategy. They are separate decisions with separate owners. Most allocation failures are not failures of one strategy but gaps between them: a clean account hierarchy with no tags, or an enthusiastic tagging program with no defined grouping to tag into.

Check several layers at once. The framework notes there can be "multiple layers of cost allocation and multiple ways to slice the cost and usage data". Finance may need cost center or type of spend, such as research and development against cost of goods sold. Engineering may need a breakdown by application. Operations may need every cost related to production across all applications. One hierarchy will not serve all three, so the allocation strategy has to say which layer is authoritative for which report.

## Hierarchy is the first layer and the cheapest

Start with the structure the provider already bills against. Accounts, projects, subscriptions, folders, and organizational units carry cost without any resource level metadata, because the charge is attached to them. The crawl description in the framework is a simple allocation strategy in which costs of accounts, projects, or subscriptions are allocated to business units or cost centers "using a list of accounts known to belong to specific cost centers".

That list is a real artifact. It needs an owner, a review date, and a naming standard. The framework asks for naming standards for every required and optional layer of grouping, including accounts, projects, folders, subscriptions, departments, and organizational units. A subscription called sub-prod-2 is a failure of that standard, not a mystery to be solved by asking around.

Hierarchy has one weakness. It cannot split a single account that hosts four products. That is where the second layer earns its place.

| Layer | Where the value comes from | Strength | Where it breaks |
|---|---|---|---|
| Account or subscription structure | provider hierarchy plus a naming standard | works with no tags at all, and survives reorganisations poorly | one account shared by several products |
| Tags and labels | resource metadata set at deploy time | resource and application granularity | untagged resources, drift, costs that cannot carry tags |
| Derived metadata | CMDB, observability, utilization, mapping tables | covers spend that cannot be tagged | needs a maintained mapping and a reliable join key |

## Tags and labels do the granular work

Allocation granularity improves with resource level naming conventions and tags, and the framework says as much: "allocation granularity is enhanced using resource-level naming conventions". A tagging strategy covers the mix of data you need, how resources are segregated into accounts, how accounts are grouped, how naming standards are applied, and how the result is aggregated.

Before making the tag mandatory, test how the policy handles exceptions. Two teams might spell the same owner differently. A second provider might expose tags for a different set of resources. Even perfect tagging of every eligible resource can leave charges such as account support fees without a team identifier. Sample the actual export, list the lines that lack an owner and agree how to assign each class of exception.

Three practices move the needle. Automate tag application with infrastructure as code, so a resource is born with its metadata. Use tooling to manage tags after launch for resources that were not. And negotiate the strategy with whoever owns the wider metadata standard, because the framework notes the tagging strategy may be owned by a center of excellence, a data platform team, or a DevOps team, with cost allocation requirements folded into that combined plan.

:::warning When the tag becomes the only plan
The framework expects the tagging strategy to sit alongside the needs of operations, automation, and security, which is good for coverage and bad for your delivery date. If you promise a cost per product next month and your only source is a tag that was not required at provisioning, you will be reporting on the subset of resources that happened to comply. Decide early which spend will fall back to sub account ownership, which will use a mapping table, and which will be shown as unallocated with a named investigator. A visible unallocated line with an owner is more useful than a complete-looking report built on a 70 percent sample.
:::

## Shifting left, and measuring whether allocation works

The framework describes allocation maturity as a shift in when ownership is recorded. At crawl, ownership and metadata are recorded manually and inconsistently, after deployment, and the practice spends its time chasing unknown accounts. At walk, "ownership and metadata fields are required in the provisioning template", though compliance is checked periodically rather than blocking creation. At run, "ownership and metadata fields are enforced as a precondition for provisioning", requests missing required fields are blocked, and there is an escalation path for changes that exceed agreed thresholds.

The change matters because the request still has an author at provisioning time. If the owner field is empty, the requester can supply it before the deployment proceeds. Decide who may grant an exception and where that decision is recorded. Otherwise, a month later, the analyst has to reconstruct the deployment from a line on an invoice.

Derived metadata is the third source. The framework points to the configuration management database, observability, and utilization data as ways to reach more granular allocation or to split shared cost. It is slower to build than a tag policy and more durable than one, because a mapping table owned by an application team can outlive three re-taggings.

:::exam-lens Hierarchy, tags and derived metadata
Identify the allocation gap before choosing a control. If the problem is that a whole account belongs to nobody, the answer is hierarchy and a known account list, not a tagging campaign. If the problem is that one account hosts four products, the answer is tags or a mapping table. If the problem is that a shared cluster or a support plan cannot carry tags, the answer is a shared cost strategy or derived metadata, not better compliance. A second confusion is treating allocation as a reporting task. The framework treats it as its own capability with its own strategy, compliance checks, and taxonomy, and it feeds reporting rather than the other way round.
:::

The framework's suggested measures are coverage measures, which is a useful discipline. Percentage of technology costs allocated directly to organizational units. Percentage of costs that cannot be categorized and allocated directly, which is your unallocated line expressed as a number rather than an apology. Metadata compliance, described as the share of spend associated with accurate and meaningful allocation metadata. Stakeholder notifications for missing metadata when resources are deployed, and the average time to investigate and resolve unallocated cost.

The framework also publishes an allocation accuracy index, defined as directly attributed costs divided by total infrastructure costs, multiplied by 100. It is a blunt measure and that is the point: it rises only when the attribution actually improves, not when the reporting gets prettier.

A cost remains unallocated when the report cannot assign it to the relevant department, application or project. An absent tag and a shared service awaiting a distribution rule can both produce that result. For Northwind’s CFO, calculate the effective cost of those unassigned resources as a share of the total cost for the same period. Then separate missing ownership data from missing allocation rules so the right people can act.

:::predict The analyst proposes a six month tagging clean-up before any reporting
Question: what is wrong with that plan?
Answer: it delays value and it still will not reach every line. A known account list can allocate a large share of spend next month, and the clean-up can run in parallel as the walk stage of maturity. Costs that cannot carry tags will need a shared cost strategy or a mapping table regardless, so the clean-up cannot be the only plan.
:::

## What Northwind does next month

Northwind publishes the account list with an owner per account and names it as the authoritative layer for business unit reporting. The three contractor accounts get owners within the week, because the platform team knows who created them. The shared Kubernetes cluster moves into a shared cost discussion rather than a tagging backlog. The unresolved subscription sub-prod-2 is shown as unallocated, with a named investigator and a date.

The report still has a gap. It is now a gap with a size, an owner, and a plan, which is what allocation maturity looks like before it looks like a clean number.
