---
id: focp-l-4.3
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.3]
lang: en
title: "Waste, rightsizing, and the storage lifecycle"
summary: "Run usage optimization across every technology category: find the resources nobody ordered, rightsize what cannot scale, and treat storage as a lifecycle rather than a spring clean."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/usage-optimization/
    title: "Usage Optimization (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "moving beyond traditional iaas workloads to include all technology categories"
      - "stranded storage volumes, excessive backups or snapshots"
      - "rightsizing typically requires recreating or reconfiguring resources"
      - "highly compressible but uncompressed data has relatively high latent inefficiency"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "manage the types, timing and amounts of cloud and technology resources used"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Vantage Analytics and the storage bill nobody owned

Vantage Analytics runs a market research platform on two clouds. Compute spend has been flat for a year. Storage spend is up by a third, and the finance partner cannot attribute the increase to a product launch. The platform team says the data is all needed, because deleting research data is a contractual risk. The FinOps analyst pulled a storage report and found four hundred volumes with no attachment, nine months of daily snapshots of a database that is rebuilt weekly, and a set of pre-production environments in the same storage tier as production. None of these were decisions anyone made. They were defaults that nobody revisited.

:::

## Ways to improve resource usage

Usage optimization starts with the work a service must deliver. Check whether each resource is needed, whether its size and configuration suit the workload and when it needs to run. Apply the same reasoning to a software subscription or data platform as to a virtual machine. The constraints and the measurements change with the technology.

The framework lists the options a practice can work through. Waste reduction removes resources and usage that were created or provisioned but are no longer needed. Workload management makes resources run only when the workload is required. Scaling lets a resource grow and shrink with variable demand. Rightsizing reduces the size, scale, or service tier of a resource that cannot scale and has consistently low utilization. License and SaaS optimization reviews assignments and entitlements. Temporal shifting and geographic shifting move work to a time or a place where the cost is lower, provided the constraints allow it.

Usage optimization applies across many FinOps scopes. A report that lists only idle resources can miss expensive storage tiers, oversized instances and jobs that could run on a schedule. Group recommendations by the change required and identify who can act on each group.

## Waste: the resources nobody ordered

Waste reduction is the least glamorous lever and usually the fastest to deliver. The framework names the usual candidates: stranded storage volumes, excessive backups or snapshots, unused sandbox resources, redundant licenses, or inactive SaaS user entitlements. What these have in common is that no person chose to keep them. They are the residue of a project, a test, a migration, or a default setting.

If a team leaves a volume behind every time it tears down a test environment, check the teardown workflow. Record an owner and an expiry at creation. Have the cleanup job check for attached workloads and retention holds before removing anything. A recurring orphan on the invoice tells you where the lifecycle process is incomplete.

Two cautions belong here. First, unattached does not mean unused. A volume may be detached because it is a restore point for a legal hold or a quarterly test, and the cost of deleting it is not a storage charge. Confirm with the owner or the tag before anything is removed. Second, deletion is irreversible in a way that rightsizing is not, so the order matters: attach an owner, confirm the retention requirement, then act.

## Rightsizing is a change, not a report

Before accepting a rightsizing recommendation, ask engineering whether the smaller size requires rebuilding the resource or changing its configuration. If the change could interrupt service, agree on a maintenance window with the service owner and affected teams.

If a service cannot scale dynamically and demand stays low through representative peaks, test a smaller size or a lower tier. Compare response times, throughput and failure recovery before changing the production configuration. A low average on its own tells you very little about the capacity needed at the busiest hour.

| Signal in the data | Likely lever | What to check before acting |
|---|---|---|
| Non-scalable resource at low utilization for a full quarter | Rightsizing | Peak load, performance headroom, restart requirements, dependency on the current size |
| Environment with no traffic outside working hours | Workload management | Business hours, batch dependencies, shared service calls |
| Volume with no attachment for months | Waste reduction | Owner, retention obligation, legal hold |
| Daily snapshots of a weekly rebuild | Waste reduction | Recovery point objective, restore test evidence |
| Elastic service with a usage pattern that cycles daily | Scaling | Whether the scaling policy tracks the right metric |
| Consistent batch work with no fixed start time | Temporal shifting | Downstream dependencies, data availability windows |

Extra capacity can be worth paying for. A clinical system may need to handle a sudden surge while another site is unavailable. Before removing its spare capacity, ask the service owner which failure scenario it protects against and check the last failover test.

:::exam-lens Scaling, rightsizing, and the exceptions that are legitimate

Check that you can match a signal to the right lever. Scaling is for resources that can grow and shrink with variable demand. Rightsizing is for resources that cannot be scaled and have consistently low utilization, and the framework describes the change as recreating or reconfiguring the resource, with a possible service disruption. A question that describes a fleet with a daily cycle is asking about scaling or scheduling, not rightsizing.

The second angle is judgement. An answer that says to reduce every resource to its average utilization is wrong, because the framework states that utilization may need to remain higher than optimal when business value justifies the expense. An answer that says rightsizing is free because it is only a configuration change is also wrong. The change has a cost, a window, and a risk.

:::

```oca-lab
{
  "id": "focp-l-4.3-lever-choice",
  "type": "branch",
  "title": "Pick the first lever for an idle pre-production cluster",
  "prompt": "A non-production analytics cluster runs 24 hours a day at about 15 percent average CPU, and the team uses it between 09:00 and 18:00 on weekdays. What do you propose first?",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "Which lever do you put in the recommendation?",
      "choices": [
        {
          "label": "Rightsize the nodes now and leave the cluster running",
          "verdict": "avoid",
          "outcome": "A smaller cluster still bills through fifteen idle hours a day",
          "explain": "Rightsizing reduces the size, not the hours. It also requires recreating or reconfiguring resources, which means a disruption, and it leaves the largest saving untouched."
        },
        {
          "label": "Schedule start and stop to the working window, then review the size",
          "next": "exceptions",
          "verdict": "best",
          "outcome": "Fifteen idle hours a day stop billing before any resize work",
          "explain": "The framework states that pre-production resources are the biggest targets and should always require scheduled start and stop at launch when feasible. Scheduling removes the idle hours without a maintenance window or a performance risk."
        },
        {
          "label": "Buy a commitment sized to the cluster to fix the rate",
          "verdict": "avoid",
          "outcome": "The rate drops and the idle hours become a commitment liability",
          "explain": "Committing to a cluster that should be switched off removes the incentive to schedule it and creates vacancy during the hours it does not run. Usage work comes before rate work for exactly this reason."
        }
      ]
    },
    "exceptions": {
      "prompt": "The team objects: a nightly demo needs the cluster at 22:00 on Tuesdays. What do you do?",
      "choices": [
        {
          "label": "Cancel the schedule and leave the cluster running",
          "verdict": "avoid",
          "outcome": "The whole saving is traded for one hour a week",
          "explain": "A single recurring exception is a small, known cost. Abandoning the schedule over one hour a week returns the cluster to billing around the clock."
        },
        {
          "label": "Move the demo to the working window and ignore the request",
          "verdict": "avoid",
          "outcome": "The recommendation is rejected and the schedule loses credibility",
          "explain": "The framework asks practitioners to collaborate with engineering and agree realistic timelines and accountability. A recommendation that ignores a stated business need gets escalated instead of implemented."
        },
        {
          "label": "Keep the default schedule and add a named exception window for the demo",
          "verdict": "best",
          "outcome": "One recurring window instead of twenty four hours a day",
          "explain": "The requirement is real and bounded. A scheduled exception keeps the saving and gives the team a documented way to request capacity rather than removing the schedule entirely."
        }
      ]
    }
  }
}
```

## Storage needs a lifecycle, not a spring clean

A storage bill tells you how many bytes you pay for. It cannot tell you which of those bytes are redundant copies or how much space a different format would save. Sample a representative partition, measure the effect of compression or deduplication and check access and retention requirements before extrapolating to the whole dataset.

An uncompressed export with repeated values might shrink substantially under compression. Already encrypted bytes usually compress poorly. That observation says nothing about whether you could remove duplicate copies or change the tier. For infrequently read data on expensive storage, check retrieval costs, minimum retention periods and latency requirements before choosing a cheaper tier.

That is the reasoning behind the framework's data housekeeping list: optimizing data placement, implementing compression techniques, adopting tiered storage solutions, and reducing unnecessary data duplication. Those practices improve both cost efficiency and environmental impact by minimizing the resources required to store and manage data over time.

```csv
bucket,data_tb,tier,last_accessed_days,latent_inefficiency,proposed_action
research-exports,48,hot,14,low,keep
raw-ingest,112,hot,96,high,move to tiered storage after 30 days
snapshots-db-weekly,63,hot,7,high,replace daily snapshots with weekly retention
archive-scans,204,cold,410,low,keep
```

Raw ingest still has value. Its access pattern suggests testing a different tier. For snapshots, a weekly rebuild alone cannot justify deleting daily recovery points. Ask the owner how much work may be lost, check retention obligations and test a restore before reducing backup frequency.

:::warning Deleting a volume to close a finding

A storage cleanup is the one place where a FinOps analyst can destroy something irreversible with a spreadsheet. The framework describes waste reduction as removing resources that are no longer needed or being used, and the judgement of "needed" belongs to the owner. Attach an owner tag, confirm the retention or legal hold obligation, take a snapshot before deletion, and keep the deletion record. When the same category of waste reappears next quarter, fix the provisioning or cleanup path instead of repeating the sweep. A cleanup that never changes the process will not change the bill either.

:::

:::predict A team shows you a storage bucket at 12 percent access rate and proposes moving it to a colder tier. What would make that recommendation wrong?
If the access pattern does not match the tier's latency, the move is a performance decision disguised as a cost decision. The framework's test is latent inefficiency, not access percentage alone. A bucket that is read rarely but must respond in milliseconds has low latent inefficiency in its current tier, and the saving from moving it is smaller than the cost of the latency. The same logic applies in reverse to highly compressible data sitting uncompressed: the inefficiency is real and the fix is a lifecycle rule, not a deletion.

:::

## What Vantage retired first

Vantage matched the 400 detached volumes to owners. It retained 40 under legal hold. Owners approved removing the other 360 after retention checks and a recovery test. The team reduced snapshot frequency only where weekly recovery met the service requirement. It moved eligible archive data to a colder tier and scheduled the pre-production cluster with an exception for the demo.

Rightsizing came last because peak demand required a load test and a maintenance window. The average had hidden that peak. Prioritize each change by expected benefit, risk and recovery options. A schedule can often be reversed quickly. Deleting the last copy of a volume cannot.
