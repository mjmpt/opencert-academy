---
id: cdl-l-6.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.1]
lang: en
title: "Controlling cloud costs: CapEx to OpEx, financial governance, the resource hierarchy and consumption controls"
summary: "How the move to cloud shifts CapEx to OpEx and changes TCO, who should manage cloud costs, how people, process and technology keep spend in check, how the resource hierarchy helps, and which tools control consumption."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Resource Manager documentation)"
    checked: 2026-11-24
    expect: ["organization", "folders", "projects"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Cloud Billing documentation)"
    checked: 2026-12-12
    expect: ["threshold", "forecasted"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["quota"]
  - url: https://cloud.google.com/billing/docs/reports
    title: "View your Cloud Billing reports and cost trends (Cloud Billing documentation)"
    checked: 2026-11-24
    expect: ["reports"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs"]
  - url: https://cloud.google.com/blog/products/compute/introducing-dynamic-workload-scheduler
    title: "Introducing Dynamic Workload Scheduler (Google Cloud blog)"
    checked: 2026-11-24
    expect: ["Dynamic Workload Scheduler", "Flex Start"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Steering committee email: "Who owns the cloud bill?"
Six months after migrating to Google Cloud, an online education company receives an invoice 40% above forecast. Finance cannot tell which department caused the overrun: a test project left large VMs running all weekend, and a data science team launched expensive GPU training clusters with zero end date or budget alerts. The CFO escalates directly to the CTO: "Deliver a cloud financial governance plan defining ownership, guardrails, and spend visibility before next month's close."
:::

## Shifting from CapEx to OpEx and understanding TCO

**Capital expenditure (CapEx)** buys physical servers and datacenter racks up front for peak future demand, depreciating assets over years. **Operational expenditure (OpEx)** pays continuously for consumed cloud resources on monthly invoices. That shift eliminates idle hardware purchases yet removes the friction of purchase orders: engineers can spin up costly GPU nodes in seconds and forget them running overnight.

**Total cost of ownership (TCO)** compares full lifecycle expenses honestly: on-premises TCO bundles hardware, OS licenses, floor space, power, cooling, staff, and refreshes; cloud TCO captures consumption, managed licenses, networking, and FinOps governance engineering. Cloud lowers TCO **only when usage is actively managed**.

Effective **cloud financial governance (FinOps)** unites **people** (engineers aware of cost alongside finance partners and executive sponsors), **process** (tagging rules, budgets, monthly reviews, cleanup schedules), and **technology** (labels, billing exports, quotas, recommendations).

## The Google Cloud resource hierarchy

Google Cloud organizes every resource inside a strict parent-child hierarchy delivering **access control**, **policy inheritance/propagation**, **compliance boundaries**, and **cost visibility**:

```oca-walkthrough
{
  "id": "cdl-6-1-resource-hierarchy-flow",
  "mode": "flow",
  "title": "Google Cloud resource hierarchy and inheritance flow",
  "caption": "Policies, IAM permissions, and organization constraints propagate downward from Organization root to individual billable resources.",
  "trademark": "Illustrative hierarchy schematic for Google Cloud Digital Leader. Google Cloud and Resource Manager are trademarks of Google LLC. OpenCert Academy is not affiliated with Google.",
  "nodes": [
    { "id": "org", "label": "Organization Node" },
    { "id": "folder", "label": "Folders (Dept / Env)" },
    { "id": "proj", "label": "Projects (Billing Unit)" },
    { "id": "res", "label": "Resources (VMs / DBs)" }
  ],
  "steps": [
    {
      "label": "1. Organization root",
      "note": "Anchored to the corporate domain (example-edu.com). Set global rules once, such as allowed regions or blocking public storage.",
      "activeNodes": ["org"],
      "badge": "Global root"
    },
    {
      "label": "2. Folders for structure",
      "note": "Group departments or environments (production, non-prod, data-science). Folders can nest and pass IAM policies downward automatically.",
      "activeNodes": ["org", "folder"],
      "activeEdge": "org->folder",
      "badge": "Inheritance"
    },
    {
      "label": "3. Projects isolate billing & APIs",
      "note": "Every service enablement, quota, and billing attribution attaches to one project. Labels tag owner and cost-center cleanly.",
      "activeNodes": ["folder", "proj"],
      "activeEdge": "folder->proj",
      "badge": "Owner & budget"
    },
    {
      "label": "4. Individual billable resources",
      "note": "VMs, Cloud Storage buckets, BigQuery datasets, and GPUs live inside exactly one project and inherit every rule set above.",
      "activeNodes": ["proj", "res"],
      "activeEdge": "proj->res",
      "badge": "Full audit trail"
    }
  ]
}
```

## Consumption control tools compared

| Control tool | Core function | Operational example |
|---|---|---|
| **Resource quotas** | Cap maximum resource usage inside a project (adjustable downward) | Limit sandbox GPU count to prevent runaway bills |
| **Alerts-only budgets** | Email/Pub/Sub alerts at actual or **forecasted** spend thresholds | Default alerts at **50%, 90%, and 100%** |
| **Spend cap budgets** | Limit project usage for **supported services only** at configured cap | Automatically throttle supported API consumption |
| **Cloud Billing reports** | Visualize cost trends by project, service, SKU, and **label** | Pinpoint weekend test VM spikes immediately |
| **Dynamic Workload Scheduler** | Reserve scarce GPUs/TPUs efficiently (**Flex Start**, **Calendar** modes) | Schedule predictable model training runs |
| **Spot VMs** | Deeply discounted preemptible spare compute capacity | Fault-tolerant batch jobs and CI test runners |

Crucial distinction: standard **alerts-only budgets notify, they do NOT stop spending automatically**. Teams needing automated caps must either use **spend cap budgets** (supported services only), set tight **resource quotas**, or wire budget Pub/Sub events into custom automation (which still carries latency and is not a hard billing stop).

## Embedding FinOps discipline across people, process, and technology

Tools alone cannot stop cloud waste when engineering culture ignores invoices. Successful **FinOps programs** align three pillars continuously:

- **People**: pair finance analysts (who understand forecasting, accruals, and TCO) with cloud engineers (who control machine sizing, storage classes, and scheduling) under visible executive sponsorship. Share simple cost dashboards with product owners so teams see the exact dollar impact of architecture decisions weekly rather than sixty days later.
- **Process**: establish lightweight monthly **cost review cadences**, require named **project owners** and `cost-center` labels prior to provisioning, approve high-spend GPU requests before launch, automate off-hours shutdown schedules for dev/test environments, and decommission orphaned disks, unattached static IPs, and stale snapshots continuously.
- **Technology**: export detailed **Cloud Billing data directly into BigQuery** for custom slice-and-dice reporting in **Looker**, attach **alerts-only budget thresholds** (`50%`, `90%`, `100%` actual plus forecasted warnings), enforce conservative **resource quotas** in sandbox folders, and act on Google Cloud's automated rightsizing recommendations.

## Why the resource hierarchy multiplies both security and cost clarity

Structuring **Organization -> Folders -> Projects -> Resources** cleanly prevents messy sprawl. Grouping workloads into logical folders (`production`, `non-prod`, `data-science`, or business units) lets leadership set **Organization Policies** once at the top (allowed regions, blocked public buckets, restricted external IPs) and watch them inherit downward automatically. Simultaneously, isolating each application or experiment inside its own **project** separates billing attribution, API enablement, blast radius, and IAM access cleanly so finance immediately sees *which* team drove any monthly spike.

## Selecting smarter pricing options for predictable and bursty compute

Cost optimization rewards matching workload predictability directly to Google Cloud pricing models:

- **On-demand pricing**: maximum flexibility with zero commitment; ideal for short experiments, unpredictable pilots, or new launches still gathering baseline traffic curves.
- **Committed use discounts (CUDs)**: steep recurring discounts exchanged for 1-year or 3-year steady usage commitments; ideal for stable 24x7 production databases, GKE nodes, and baseline web fleets.
- **Spot VMs**: deeply discounted spare capacity that Google may preempt at any time; ideal for stateless batch rendering, CI/CD builds, and checkpointed ML training jobs.
- **Dynamic Workload Scheduler**: optimizes scheduling for scarce GPU and TPU accelerators using **Flex Start** (queue until capacity opens affordably) and **Calendar** modes (reserve guaranteed blocks for scheduled training launches).

Combining **labels, hierarchy, budgets, quotas, and right-sized pricing** turns unpredictable OpEx bills back into disciplined, business-aligned investments.

## Reviewing unit economics instead of raw monthly invoice totals

Growing digital businesses expect total cloud spend to rise alongside paying customers and transactions. Mature **FinOps** teams measure **unit economics** (cost per active student, cost per API request, cost per order processed) alongside raw totals. If monthly cloud charges climbed 20% while active students doubled, efficiency actually improved sharply. Sharing concise unit-cost scorecards during quarterly executive reviews aligns **Finance, Engineering, and Product** around profitable, sustainable cloud scaling rather than blunt reactive spending freezes.

Pair executive scorecards with simple **automated cleanup habits**: deleting unattached persistent disks, releasing unused static IP addresses, expiring stale test snapshots, and enforcing **Cloud Storage lifecycle rules** immediately save recurring monthly budget without affecting live customer reliability, compliance archives, or developer speed across engineering squads. Establishing shared accountability turns cloud cost control into an everyday engineering habit rather than an annual finance surprise.

## Putting the education firm's FinOps plan to work

```text
Hierarchy:   example-edu.com -> folders: production, non-prod, data-science
Labels:      mandatory owner + cost-center label on every project
Budgets:     50%, 90%, 100% actual + 110% forecasted -> notify owner + FinOps lead
Quotas:      lowered GPU quota on data-science; tight CPU cap on non-prod
Scheduling:  stop non-prod VMs automatically at 20:00 and weekends
Compute:     Dynamic Workload Scheduler + Spot VMs for retryable ML jobs
Visibility:  Cloud Billing reports by label + BigQuery export for dashboards
```

The following month, a 50% mid-month budget alert prompted the data science lead to pause a low-value experiment early. Final monthly spend landed within **5% of budget**, with every major SKU mapped cleanly to a named business owner.

:::predict A team sets a 10,000 USD alerts-only budget on a sandbox project and leaves four GPUs running over a long weekend. Does Google Cloud automatically shut the VMs off at 10,000 USD?
**No.** Standard **alerts-only budgets only send notifications**. Combine budgets with lower **resource quotas**, automated off-hours VM schedules, or **spend cap budgets** where supported.
:::

:::warning Never skip project owners or mandatory cost labels
Spend lacking an assigned **owner** and **cost-center label** quickly becomes an unexplainable orphan line item on Finance's invoice. Enforce labeling at project creation and run monthly cross-functional cost reviews.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-6.1
Contrast **CapEx vs. OpEx** and **TCO**, explain the **people, process, technology** FinOps triad, trace the **Organization -> Folder -> Project -> Resource** hierarchy and inheritance, and differentiate **quotas**, **alerts-only budgets (actual & forecasted)**, **spend cap budgets**, **Billing reports**, **Dynamic Workload Scheduler**, and **Spot VMs**.
:::
