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
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Vantage Analytics and the storage bill nobody owned

Vantage Analytics runs a market research platform on two clouds. Compute spend has been flat for a year. Storage spend is up by a third, and the finance partner cannot attribute the increase to a product launch. The platform team says the data is all needed, because deleting research data is a contractual risk. The FinOps analyst pulled a storage report and found four hundred volumes with no attachment, nine months of daily snapshots of a database that is rebuilt weekly, and a set of pre-production environments in the same storage tier as production. None of these were decisions anyone made. They were defaults that nobody revisited.

:::

## Five levers inside one capability

The FinOps Foundation's framework defines usage optimization broadly: moving beyond traditional IaaS workloads to include all technology categories, it is a set of practices that ensure resources across all FinOps scopes are properly selected, correctly sized, only run when needed, appropriately configured, and highly utilized. That sentence packs five questions into one definition. Is the right service chosen, is the size right, does it need to run now, is it configured well, and is what you pay for actually used.

The framework lists the options a practice can work through. Waste reduction removes resources and usage that were created or provisioned but are no longer needed. Workload management makes resources run only when the workload is required. Scaling lets a resource grow and shrink with variable demand. Rightsizing reduces the size, scale, or service tier of a resource that cannot scale and has consistently low utilization. License and SaaS optimization reviews assignments and entitlements. Temporal shifting and geographic shifting move work to a time or a place where the cost is lower, provided the constraints allow it.

The framework also makes a claim about scope that is easy to skip. Among all the capabilities in this domain, usage optimization will likely be the most widely practiced capability, with the broadest range of optimization options across all FinOps scopes. The practical implication is that there is no single usage optimization report. There is a waste list, a scheduling list, a sizing list, and a storage list, and each one has a different owner.

## Waste: the resources nobody ordered

Waste reduction is the least glamorous lever and usually the fastest to deliver. The framework names the usual candidates: stranded storage volumes, excessive backups or snapshots, unused sandbox resources, redundant licenses, or inactive SaaS user entitlements. What these have in common is that no person chose to keep them. They are the residue of a project, a test, a migration, or a default setting.

The framework's advice on cause is more useful than its list. If these types of items are generated consistently, look to automate resource provisioning to avoid stranding or over-provisioning resources in the future, or automate cleanup processes to save having to search for them continuously. A quarterly cleanup that finds the same category of waste every quarter is a process problem, not a hygiene problem. Fix the creation path: require an owner tag at provisioning, expire sandbox environments by default, set snapshot retention at creation rather than after an audit.

Two cautions belong here. First, unattached does not mean unused. A volume may be detached because it is a restore point for a legal hold or a quarterly test, and the cost of deleting it is not a storage charge. Confirm with the owner or the tag before anything is removed. Second, deletion is irreversible in a way that rightsizing is not, so the order matters: attach an owner, confirm the retention requirement, then act.

## Rightsizing is a change, not a report

Rightsizing has a reputation as the easy win, and the framework is careful to describe why it is not. Rightsizing typically requires recreating or reconfiguring resources, which can involve service disruptions that should be carefully coordinated with engineering and other relevant stakeholder personas. A rightsizing recommendation is a change request with a maintenance window, not a report line.

The framework also sets a boundary on when rightsizing even applies. Resources that cannot be scaled but which have consistently low utilization may be candidates for rightsizing, reducing the size, scale, or service tier of the resource to better match its actual usage needs. If a resource can scale, the first question is whether scaling should be doing the work instead. That distinction is the one exam questions test: scaling is for variable demand, rightsizing is for consistently low utilization on something that does not scale.

| Signal in the data | Likely lever | What to check before acting |
|---|---|---|
| Non-scalable resource at low utilization for a full quarter | Rightsizing | Peak load, performance headroom, restart requirements, dependency on the current size |
| Environment with no traffic outside working hours | Workload management | Business hours, batch dependencies, shared service calls |
| Volume with no attachment for months | Waste reduction | Owner, retention obligation, legal hold |
| Daily snapshots of a weekly rebuild | Waste reduction | Recovery point objective, restore test evidence |
| Elastic service with a usage pattern that cycles daily | Scaling | Whether the scaling policy tracks the right metric |
| Consistent batch work with no fixed start time | Temporal shifting | Downstream dependencies, data availability windows |

The framework is explicit that efficiency is not always the goal. There may be times when utilization needs to remain higher than optimal and the extra expense incurred is justified by the business value the resources create. A clinical system with a latency target, a search cluster kept warm for a sale, a redundancy requirement written into a regulation. A rightsizing report that cannot express those exceptions will be ignored by the people who know about them.

:::exam-lens Scaling, rightsizing, and the exceptions that are legitimate

This objective tests whether you can match a signal to the right lever. Scaling is for resources that can grow and shrink with variable demand. Rightsizing is for resources that cannot be scaled and have consistently low utilization, and the framework describes the change as recreating or reconfiguring the resource, with a possible service disruption. A question that describes a fleet with a daily cycle is asking about scaling or scheduling, not rightsizing.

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
        { "label": "Schedule start and stop to the working window, then review the size", "next": "exceptions", "verdict": "best", "outcome": "Fifteen idle hours a day stop billing before any resize work", "explain": "The framework states that pre-production resources are the biggest targets and should always require scheduled start and stop at launch when feasible. Scheduling removes the idle hours without a maintenance window or a performance risk." },
        { "label": "Rightsize the nodes now and leave the cluster running", "next": "exceptions", "verdict": "avoid", "outcome": "A smaller cluster still bills through fifteen idle hours a day", "explain": "Rightsizing reduces the size, not the hours. It also requires recreating or reconfiguring resources, which means a disruption, and it leaves the largest saving untouched." },
        { "label": "Buy a commitment sized to the cluster to fix the rate", "verdict": "avoid", "outcome": "The rate drops and the idle hours become a commitment liability", "explain": "Committing to a cluster that should be switched off removes the incentive to schedule it and creates vacancy during the hours it does not run. Usage work comes before rate work for exactly this reason." }
      ]
    },
    "exceptions": {
      "prompt": "The team objects: a nightly demo needs the cluster at 22:00 on Tuesdays. What do you do?",
      "choices": [
        { "label": "Keep the default schedule and add a named exception window for the demo", "verdict": "best", "outcome": "One recurring window instead of twenty four hours a day", "explain": "The requirement is real and bounded. A scheduled exception keeps the saving and gives the team a documented way to request capacity rather than removing the schedule entirely." },
        { "label": "Cancel the schedule and leave the cluster running", "verdict": "avoid", "outcome": "The whole saving is traded for one hour a week", "explain": "A single recurring exception is a small, known cost. Abandoning the schedule over one hour a week returns the cluster to billing around the clock." },
        { "label": "Move the demo to the working window and ignore the request", "verdict": "avoid", "outcome": "The recommendation is rejected and the schedule loses credibility", "explain": "The framework asks practitioners to collaborate with engineering and agree realistic timelines and accountability. A recommendation that ignores a stated business need gets escalated instead of implemented." }
      ]
    }
  }
}
```

## Storage needs a lifecycle, not a spring clean

Storage is where usage optimization most often turns into a data conversation. The framework's framing is useful: for some resource types, such as storage, it may be necessary to estimate latent inefficiency in the stored data, and by extension the potential savings that can be realized by removing or rightsizing that inefficiency. Latent inefficiency is the gap between what the data costs to keep and what it actually needs to satisfy its access pattern.

The framework gives two examples that point in opposite directions. Highly compressible but uncompressed data has relatively high latent inefficiency, because compression is available and nobody applied it. Encrypted data has relatively low or no latent inefficiency, because there is nothing left to reclaim. Data that is infrequently accessed but stored in a high cost, high performance storage tier also has relatively high latent inefficiency, because the tier is priced for an access pattern the data does not have.

That is the reasoning behind the framework's data housekeeping list: optimizing data placement, implementing compression techniques, adopting tiered storage solutions, and reducing unnecessary data duplication. Those practices improve both cost efficiency and environmental impact by minimizing the resources required to store and manage data over time.

```csv
bucket,data_tb,tier,last_accessed_days,latent_inefficiency,proposed_action
research-exports,48,hot,14,low,keep
raw-ingest,112,hot,96,high,move to tiered storage after 30 days
snapshots-db-weekly,63,hot,7,high,replace daily snapshots with weekly retention
archive-scans,204,cold,410,low,keep
```

Two rows deserve attention. The raw ingest bucket is not waste. It is data with an access pattern that stopped matching its tier, which makes it a lifecycle rule rather than a deletion. The snapshot row is waste generated by a schedule: a weekly rebuild does not need a daily snapshot, so the fix is the retention policy, not the storage administrator.

:::warning Deleting a volume to close a finding

A storage cleanup is the one place where a FinOps analyst can destroy something irreversible with a spreadsheet. The framework describes waste reduction as removing resources that are no longer needed or being used, and the judgement of "needed" belongs to the owner. Attach an owner tag, confirm the retention or legal hold obligation, take a snapshot before deletion, and keep the deletion record. When the same category of waste reappears next quarter, fix the provisioning or cleanup path instead of repeating the sweep. A cleanup that never changes the process will not change the bill either.

:::

:::predict A team shows you a storage bucket at 12 percent access rate and proposes moving it to a colder tier. What would make that recommendation wrong?
If the access pattern does not match the tier's latency, the move is a performance decision disguised as a cost decision. The framework's test is latent inefficiency, not access percentage alone. A bucket that is read rarely but must respond in milliseconds has low latent inefficiency in its current tier, and the saving from moving it is smaller than the cost of the latency. The same logic applies in reverse to highly compressible data sitting uncompressed: the inefficiency is real and the fix is a lifecycle rule, not a deletion.

:::

## What Vantage retired first

Vantage started with the rows that needed no judgement. The unattached volumes were matched to owners through a tag audit; forty were confirmed as legal holds and kept, the rest were snapshotted and deleted. The daily snapshots were cut back to the retention the rebuild cycle actually required. The pre-production environments were moved to the cold tier and given a schedule, which the platform team agreed to because the demo window was written into the schedule as an exception.

The rightsizing review came last and produced the smallest saving of the four, because the cluster that looked overprovisioned was carrying a peak that the average concealed. That ordering is the lesson. Waste first, because it is reversible and needs no engineering window. Lifecycle rules second, because they prevent the waste from returning. Rightsizing last, because it is a change with a disruption and a peak to respect.
