---
id: cplus-l-2.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.3]
lang: en
title: "The migration strategies and what each one costs you"
summary: "Separates the application migration strategies, the discovery work that precedes them, and the practical considerations that rule a strategy out before the wave plan is written."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2027-01-02
    expect:
      - "instead, we recommend rehosting, relocating, or replatforming the application and then modernizing the application after the migration is complete."
      - "retire this is the migration strategy for the applications that you want to decommission or archive."
      - "there are seven migration strategies for moving applications to the cloud, known as the 7 rs"
  - url: https://learn.microsoft.com/en-us/azure/cloud-adoption-framework/migrate/
    title: "Migration in the Cloud Adoption Framework (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "migration planning works best when a few foundations already exist."
      - "the completed readiness decisions and workload inventory provide the foundation for determining which workloads should migrate and selecting their proposed migration strategies."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Northfleet Ferries and a lease that ends in 14 months

Northfleet Ferries runs 240 virtual machines in a colocation hall whose lease ends in 14 months, with no renewal option the board will accept. The estate includes the booking site, a warehouse management package the company dislikes, a crew rostering system written by a contractor who left in 2019, and 31 machines that monitoring shows are idle most of the week. The board has approved a cloud move in principle and asked for a plan that names, for every workload, which migration strategy applies and what that choice costs in staff time and risk. The operations director wants the plan to finish before the lease negotiation starts.

:::

## Seven strategies, and the six names in the objective

AWS Prescriptive Guidance counts seven strategies for moving applications into its cloud, and teams write them as seven Rs: retire, retain, rehost, relocate, repurchase, replatform, and refactor or re-architect. The CV0-004 objective lists six of them under application migration strategies: rehost, replatform, re-architect, retain, retire and refactor. Re-architect and refactor are the same idea under two labels, so the six names cover the seven options minus the two variants, relocate and repurchase, that appear in vendor guidance.

Each strategy answers a different question. Rehost asks how to move the workload unchanged. Replatform asks which small changes make it cheaper or safer to run in the target. Refactor asks what the application should become if it were designed for the target. Retain asks why it should stay where it is. Retire asks whether it should exist at all.

| Strategy | What changes | Typical trigger | Main cost |
|---|---|---|---|
| Rehost | Nothing in the application | Lease exit, deadline, low risk appetite | Deferred optimization |
| Replatform | Managed service, OS version, runtime | License cost, end of support | Compatibility testing |
| Refactor | Architecture and often code | Monolith blocking releases, scale limits | Long delivery, high cost |
| Retain | Nothing, it stays | Residency rule, unresolved dependency | Two estates to run |
| Retire | The application is switched off | No business value, unsupported components | Data archive and notice |

## Discovery produces the inventory the strategies need

Microsoft's migration guidance in the Cloud Adoption Framework puts readiness and discovery before strategy selection. The order matters: planning goes better when a few foundations are already in place, and once readiness decisions are made and the workload inventory is complete, the team can decide which workloads move and what strategy each one gets.

The inventory is at workload level, not server level. For each workload it records components, business and technical owners, business value, criticality, data classification, deadlines and dependencies. Owners validate the inventory because automated discovery misses dependencies that only people know about. The framework also notes that the Azure Migrate appliance discovers on-premises servers and databases without an extra charge, treats cloud virtual machines as physical servers, and leaves platform services in other clouds to the provider's own inventory tooling.

For Northfleet this step found the crew rostering system was called by a payroll export nobody had documented, and that four of the 31 idle machines held a license server still used by the warehouse package. Neither fact would have appeared in a server count.

## The considerations that veto a strategy

The objective lists the considerations a migration plan must weigh: storage, platform compatibility, compute, cost, networking, management overhead, service availability, vendor lock-in, power and cooling, regulatory and compliance. In practice one of them usually decides the strategy for a workload before cost is discussed.

| Consideration | Question it asks | Example veto |
|---|---|---|
| Platform compatibility | Does the target support the OS, runtime or device driver? | A licensed daemon with no supported cloud equivalent |
| Regulatory and compliance | Must the data stay in a jurisdiction or on owned hardware? | Crew medical records under a residency rule |
| Networking | How much bandwidth, and is the path private? | A 40 TB nightly feed over a site VPN |
| Storage | What capacity, IOPS and retention does it need? | Archive data that is cheaper to keep on tape |
| Cost | Does the run rate beat the current run cost? | A steady workload that never scales down |
| Management overhead | Who patches and monitors it after the move? | A vendor package the team cannot operate |
| Service availability | What downtime can the cutover take? | A booking site with no maintenance window |
| Power and cooling | What leaves the colocation hall? | The hall's remaining load and its exit fee |
| Vendor lock-in | What would a move back cost? | Proprietary functions with no portable equivalent |
| Compute | What CPU, memory and GPU profile is needed? | A sizing exercise nobody has run yet |

Power and cooling is easy to skip and expensive to forget. Leaving the hall reduces its electrical load, and a lease often prices the exit against the contracted power. Northfleet's finance team found the exit fee dropped if the 31 idle machines were retired before the lease ended, which turned a facilities question into a retire decision.

## A wave plan with numbers

The 240 machines split into four waves of 60, sized so each wave fits one two-week cutover window. The 31 idle machines are examined first:

```text
estate             = 240 virtual machines
retire candidates  = 31 machines with CPU and memory below 5 percent
                     (AWS calls these zombie applications)
retained           = 2 machines running the crew roster (residency rule)
rehost             = 160 machines moved without application change
replatform         = 47 machines moved to a managed database or runtime
                     check: 31 + 2 + 160 + 47 = 240
waves              = 4 waves x 60 machines over 8 weeks
```

The retire test comes from AWS guidance: applications averaging below 5 percent CPU and memory are zombie applications, and those between 5 and 20 percent over 90 days are idle applications. Both groups are candidates for the retire strategy, and the 90-day window matters because a weekly report looks idle in the middle of the week.

## Rehost first, modernize later

AWS guidance gives a sequencing rule: instead of refactoring during the move, rehost, relocate or replatform the application and modernize after the migration is complete. Refactor is the most complex and costly strategy because it redesigns core components while the migration clock runs. For an estate of 240 machines with a lease deadline, refactoring more than a couple of workloads would put the deadline at risk.

Northfleet's plan follows that rule. The 160 rehosted machines move first and get right-sized in the quarter after cutover, when the team can see real utilization in the new environment. Two workloads that block product releases go on the refactor list for the year after the lease exit, with their own budget. The warehouse package is replatformed to a managed database to drop its license server. The plan names a strategy for every workload and puts the expensive strategy where it can be funded on purpose rather than under deadline pressure.

:::exam-lens Choosing a migration strategy from a scenario

Objective 2.3 asks you to summarize migration aspects and pick strategies. The decision rule: test retire first, then retain for the workloads a rule forbids moving, then choose the least invasive move that meets the reason for migrating. Moving unchanged is rehost. Moving with a small change to a managed service is replatform. Redesigning the application is refactor or re-architect. The common wrong turn is answering refactor for a deadline-driven migration, or answering rehost for a workload whose real blocker is an unsupported dependency that needs replatforming. Retain is also the right choice when a residency rule or a specialized hardware dependency is named.

:::
