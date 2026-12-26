---
id: sap-l-4.1
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-4.1]
lang: en
title: "Design migration strategies by using AWS frameworks: MAP, the 7 Rs and readiness assessment"
summary: "MAP phases assessment, mobilisation and migration with funded gates. Patterns range from retire and rehost to refactor per application. Dependency mapping decides wave order. A pilot wave proves machinery before scale. Retiring applications is the cheapest migration."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/migration-acceleration-program/
    title: "AWS Migration Acceleration Program (AWS)"
    checked: 2026-12-10
    expect: ["migration acceleration program"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
    title: "AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)"
    checked: 2026-12-10
    expect: ["aws certified solutions architect", "sap-c03"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service (AWS)"
    checked: 2026-12-10
    expect: ["database migration service"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
    title: "AWS Transform MGN getting started (AWS)"
    checked: 2026-12-10
    expect: ["migration"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
    title: "What is AWS DataSync (AWS)"
    checked: 2026-12-10
    expect: ["datasync"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retailer with 80 applications plans to exit its data centre in eighteen months. The programme team has a spreadsheet of servers, no agreed migration patterns, and enthusiasm for rewriting everything at once. Finance wants a phased plan with funding tied to milestones. You need a migration strategy built on assessment, pattern selection per application and a funded mobilisation that proves waves before committing the estate.
:::

## What you need to know

### Assessment and business case before movement

The AWS Migration Acceleration Program, or MAP, structures large migrations through assess, mobilise and migrate phases with funding and partner support tied to progress. Assessment discovers the estate: applications, dependencies, data volumes, licence constraints, network bandwidth and operational readiness. Application discovery data feeds dependency mapping so wave planning respects integration reality instead of server lists. The business case quantifies total cost, avoided data centre cost, risk reduction and the cost of delay, setting the migration funding envelope. Readiness gaps in skills, landing zone maturity and operational tooling are scored early, because a migration wave that lands in an unready landing zone creates a new legacy in the cloud.

Assessment output is a portfolio view where every application has an owner, criticality, dependency list, data gravity, compliance scope and candidate migration pattern. Applications sorted by dependency and business readiness form waves that can actually execute. Shared infrastructure such as authentication, monitoring and backup must land first, because workload waves depend on them. The exam expects MAP to be described as a phased programme with assessment evidence and funding gates, not as a tool purchase. A plan that begins with server replication before discovery and landing zone readiness has skipped the phases that prevent wave failures.

Programme governance around MAP style funding deserves attention because migration money shapes behaviour. Funding released against assessment completeness and pilot wave evidence rewards discovery rigour, while funding released against server counts moved rewards fast lift and shift of the easiest servers and strands hard applications for the deadline. Wave metrics therefore report business systems accepted by owners, data verified and rollback tested, not instances launched. Skills readiness sits alongside funding gates, because a factory pattern that only one engineer understands becomes a key person dependency at production scale. Partner and vendor contributions under acceleration programmes help with tooling and assessments, yet accountability for wave acceptance stays with application owners who must verify function in the target. Dependency discovery quality also decays during long programmes as source estates change, so discovery refresh precedes each wave rather than treating the initial assessment as permanent truth. The exam scenario patterns for migration centre on these programme mechanics, where the winning answer sequences assessment, pattern selection, mobilisation proof and gated waves under deadline and funding constraints that a tool only answer ignores.

### The migration patterns, known as the 7 Rs

Rehost lifts and shifts the workload with minimal change, suiting urgent exits and workloads whose value is the business service rather than the platform. Replatform makes targeted cloud optimisations such as moving a self managed database to RDS while keeping application architecture. Repurchase moves to a SaaS product, ending operation of the current system. Refactor or rearchitect redesigns the application for cloud native patterns, with highest cost and potential value. Retire switches off redundant systems discovered during assessment. Retain keeps a workload on premises for a defined reason such as latency or regulation, with a revisit date. Relocate moves hypervisor level infrastructure without guest changes where AWS VMware support applies, and is sometimes counted within rehost variants in older enumerations.

Pattern selection is per application and evidence based. A commodity internal tool with no differentiation is a repurchase or retire candidate. A stable revenue system under a data centre exit deadline is a rehost candidate with optimisation deferred. A database heavy system with licence pain is a replatform candidate. A differentiating product with scaling failure is the refactor candidate where investment returns. Applying refactor to everything maximises programme risk and delay, while rehosting everything strands optimisation value. The professional portfolio mixes patterns deliberately and defers optimisation explicitly where rehost buys time.

### Mobilisation and wave execution readiness

Mobilisation builds the machinery every wave uses: landing zone accounts and guardrails, network connectivity, identity federation, migration tooling, wave runbooks and trained teams. A small pilot wave proves the machinery end to end, including rollback, observability and cost reporting, before production waves scale. Migration factories form for repeatable patterns, where many similar applications move through a standardised pipeline with per application variation handled by configuration rather than bespoke projects. Governance tracks wave readiness gates: dependency clearance, data migration rehearsal, cutover window, rollback trigger and post migration optimisation backlog.

Funding tied to MAP style milestones releases investment as waves prove out, which protects the programme from a big bang commitment. Operational readiness runs in parallel: runbooks, on call, backup and monitoring for cloud patterns are rehearsed on the pilot wave so production waves inherit working operations. The exam expects candidates to sequence readiness, pilot, factory and waves, and to name the pattern per application from the 7 Rs with a justification tied to deadline, differentiation, licence and dependency evidence.

## How it works in practice

Score the portfolio, assign a pattern per application and build the landing zone before the first wave. The command block lists migration tooling tasks that the pilot wave will use to verify replication health.

```bash
aws datasync list-tasks --region us-east-1
aws dms describe-replication-tasks --region us-east-1
```

Step 1: discover applications, dependencies, data volumes and licences, and record criticality, compliance scope and owners. Identify retire and repurchase candidates early because they shrink every later wave.

Step 2: assign a pattern per application from the 7 Rs with a one paragraph justification referencing deadline pressure, differentiation, licence cost and dependency constraints. Sequence waves by dependency order with shared services first.

Step 3: mobilise the landing zone, connectivity, identity, backup, monitoring and migration factory tooling. Run a pilot wave containing one representative application per major pattern and rehearse rollback.

Step 4: execute production waves through the factory, gate each wave on rehearsal results, and fund the programme against wave milestones with an optimisation backlog recorded for rehosted applications rather than lost.

### Comparison

| Pattern | Choose when | Programme note |
| --- | --- | --- |
| Rehost | Data centre exit deadline dominates | Optimisation backlog recorded for later |
| Replatform | Targeted managed service wins are clear | Database moves to RDS or Aurora class services |
| Repurchase | Commodity need with a viable SaaS product | Ends operation of the current system |
| Refactor | Differentiating product fails at cloud patterns | Highest investment, phased by value slices |
| Retire or retain | Redundant or constrained by regulation | Retain carries a revisit date, retire is immediate scope reduction |

:::predict Portfolio discovery finds an application with a data centre exit deadline, unresolved upstream dependencies, and a landing zone pilot that has not yet tested rollback. Should it enter the next production wave?
Do not place it in a production wave yet. Refresh dependency evidence, complete landing zone and rollback proof in a representative pilot, then select and justify the application’s migration pattern and gate its wave on owner acceptance.
:::

```oca-lab
{
  "id": "sap-l-4.1-branch",
  "type": "branch",
  "title": "Gate the migration wave",
  "prompt": "Read the evidence at each decision point and choose the action that matches it.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Discovery lists an application with unresolved dependencies. Its landing zone pilot has not tested rollback. Should it proceed to production migration?",
      "choices": [
        {
          "label": "Start replication now because the data centre exit deadline is more important than wave readiness evidence.",
          "verdict": "avoid",
          "outcome": "Replication would begin while dependencies and rollback readiness are unresolved.",
          "explain": "A deadline does not replace dependency discovery or a representative rollback test; hold the workload until the wave gate is met."
        },
        {
          "label": "Hold it from the production wave, refresh dependencies, and complete representative pilot and rollback evidence first.",
          "verdict": "best",
          "outcome": "The application stays out of production migration until its dependencies and rollback path are understood.",
          "explain": "Refresh the dependency map and collect pilot and rollback results before approving a production wave.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "After the pilot proves the landing zone, the owner confirms the application is stable and has no differentiation case for redesign, but the exit deadline is close. Which migration proposal fits?",
      "choices": [
        {
          "label": "Rehost with a documented post-migration optimization backlog and an owner acceptance gate.",
          "verdict": "best",
          "outcome": "Rehosting fits a stable application with no current redesign case and a close exit deadline, while preserving optimization as tracked follow-up work.",
          "explain": "Record the optimization backlog and owner gate so migration speed does not erase the later improvement work."
        },
        {
          "label": "Refactor the application before migration despite no differentiation need and a close deadline.",
          "verdict": "avoid",
          "outcome": "An unneeded redesign adds scope and time without evidence that it supports the close exit deadline.",
          "explain": "Choose refactor when a business or technical differentiation case supports it; the stated evidence favors a bounded rehost proposal."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Starting server replication before discovery, landing zone and wave dependency planning exist.
- Assigning refactor to every application because cloud native sounds modern.
- Ignoring retire candidates, which shrink waves and funding needs for free.
- Skipping a pilot wave and scaling an unproven factory to production applications.
- Scheduling waves by server list order without dependency mapping.
:::

:::exam-lens Exam focus
- Assess the estate and build the business case before movement begins.
- Select a migration pattern per application from the 7 Rs with evidence.
- Mobilise landing zone, skills and tooling, then prove them with a pilot wave.
- Run repeatable waves through a migration factory with readiness gates.
- Defer optimisation explicitly for rehosted workloads instead of losing it.
:::

## Summary

- MAP phases assessment, mobilisation and migration with funded gates.
- Patterns range from retire and rehost to refactor per application.
- Dependency mapping decides wave order.
- A pilot wave proves machinery before scale.
- Retiring applications is the cheapest migration.
