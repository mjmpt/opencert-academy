---
id: pcdb-l-039
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-4.1
lang: en
title: Place Spanner capacity for availability
summary: Match Spanner instance configuration and node capacity to application scale and failure requirements.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/spanner/docs/instance-configurations
  title: Spanner instance configurations (Google Cloud)
  checked: '2026-12-13'
  expect:
  - instance configurations
  - read-write regions
- url: https://docs.cloud.google.com/spanner/docs/monitoring
  title: Spanner monitoring (Google Cloud)
  checked: '2026-12-13'
  expect:
  - monitoring
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A ticketing platform expects a major regional launch. Its current Spanner database serves one market, but the next release must support higher write volume and survive a regional disruption. The database engineer must select an instance configuration, estimate capacity, and test that clients use the deployed topology as intended.
:::

:::predict Spanner latency rises during a launch rehearsal while CPU remains moderate and one request key range is concentrated. Should capacity be raised first?
No. Inspect request distribution and key skew first, then repeat representative tests after addressing concentration. Moderate CPU with a hot range weakens a simple capacity-shortage explanation. Scale only when workload evidence supports it.
:::

## What you need to know

### Instance configuration describes placement

A Spanner instance configuration defines where the instance's compute resources are placed and how those resources are distributed. Google Cloud documents regional, dual-region, and multi-region configurations. A regional configuration places resources in one region. Dual-region and multi-region choices distribute resources across the locations named by the selected configuration. The choice affects availability characteristics, data placement, and latency. It should follow the application's failure requirements and data residency constraints.

A configuration is not a vague promise that every request will have identical latency from every client. Writes and reads interact with the placement of replicas and the consistency guarantees of the database. Put application compute close to the data paths it uses, and test representative transactions from each serving region. Confirm that the selected configuration is available for the edition, database features, and location requirements in the current product documentation.

Spanner separates the instance from the databases it contains. The instance owns compute capacity and configuration, while databases hold schemas and records. Capacity changes at the instance level therefore affect the resources available to databases in that instance. Plan capacity against aggregate workload, including expected peak concurrency and growth, rather than looking only at one database's average request rate.

### Capacity and autoscaling

Spanner capacity is measured in processing units or nodes, depending on how it is configured. Processing units are smaller increments, while nodes represent larger capacity units. The documentation explains which capacity model is available for the chosen instance type. Estimate baseline and peak demand from observed CPU utilization, storage, request patterns, and latency. A plan with too little capacity can increase latency under load; a plan with too much capacity incurs avoidable cost.

Autoscaling can adjust capacity within configured minimum and maximum bounds when supported and configured for the instance. Bounds matter: a low maximum can prevent the instance from keeping up during growth, while an unnecessarily high maximum can permit spending beyond the approved limit. Set the minimum to cover ordinary load and the maximum to reflect tested demand and budget. Monitor scaling events and workload metrics together. If latency rises while utilization stays modest, investigate query shape, hotspots, lock contention, or client behavior rather than adding capacity automatically.

### Availability does not remove design work

A multi-region configuration can keep replicas in multiple regions, but the application still needs an explicit endpoint strategy, identity, network path, and retry policy. A regional service disruption can affect clients even when database replicas remain available. Retries must handle transient errors with bounded backoff. A transaction can have an ambiguous outcome if the connection fails around commit, so application-level idempotency remains important.

Do not confuse database replication with a backup. Replication helps serve the database across the selected topology, but a mistaken update can replicate too. Use backups and recovery procedures for logical data loss, and test restoration separately from regional availability. Likewise, do not claim a recovery objective based solely on the number of replica regions. Measure the application's ability to resume business operations.

### Configuration comparison

| Configuration or capacity choice | Appropriate planning question | Tradeoff to evaluate |
|---|---|---|
| Regional | Can one region meet availability and residency needs? | Simpler placement, regional failure scope |
| Dual-region | Must data be distributed across two specified regions? | Defined placement with inter-region behavior to test |
| Multi-region | Does the application need broader geographic distribution? | More locations and availability options, with latency and cost implications |
| Fixed capacity | Is demand predictable and tightly governed? | Operator controls size, must forecast and adjust |
| Autoscaling | Does demand vary enough to justify bounded adjustment? | Less manual resizing, requires bounds and monitoring |

## How it works in practice

For the launch, the engineer begins with traffic measurements from the existing market. They classify reads and writes, identify the busiest hour, and estimate the additional market's traffic. They select a configuration that satisfies the documented location requirement, then validate the exact regional or multi-region configuration name in the console before creating the instance. The runbook records the chosen capacity model, minimum, maximum, expected load, and cost owner.

A rollout should exercise both ordinary and failure behavior. First, deploy the application in the intended locations and verify authentication, DNS, firewall rules, and database connectivity. Next, run representative transactions at expected peak concurrency. Capture latency percentiles, errors, CPU utilization, storage, and capacity changes. Then execute a controlled recovery exercise using the service's supported operational process. A failure drill must be authorized and scoped; it should not be improvised against customer traffic.

For autoscaling, define bounds based on test results rather than guesswork:

```text
minimum capacity = measured stable baseline + approved reserve
maximum capacity = peak load test result + approved growth headroom
alert when capacity reaches maximum and latency or errors rise
```

This is a planning method, not a Google sizing formula. The team must validate its reserve using its own workload. Keep load tests representative: a synthetic loop that only reads one key may not reveal write contention or uneven key distribution. Record which query mix and data volume produced each measurement so a later capacity decision can be compared fairly. Also record the configuration name, region placement, and capacity at test time. That evidence lets reviewers distinguish a workload regression from a topology change and repeat the same test after a later release.

After deployment, monitor capacity and service behavior during staged traffic increases. If demand reaches the maximum, inspect the change in request mix, query plans, and client concurrency before raising the cap. If an increase is justified, use a reviewed change and compare the resulting latency and cost with the earlier baseline. For a regional event, confirm that application instances can reach the database and that their retry policies do not amplify load. Close the ticket with the exercised recovery steps, measured restoration time, known limits, and next review date.

For a multi-location service, document which application region connects to which database endpoint and how the client handles temporary failures. That mapping makes the recovery exercise measurable. It also exposes a missing network route or stale endpoint before customer traffic depends on the new topology. Review measured read and write behavior separately because their placement and latency characteristics can differ.

```oca-lab
{
  "id": "pcdb039-spanner-placement",
  "type": "branch",
  "title": "Validate Spanner launch readiness",
  "prompt": "Latency rises with moderate CPU and a concentrated request key range. Choose a diagnosis and placement check.",
  "start": "workload",
  "nodes": {
    "workload": {
      "prompt": "What is the next capacity step?",
      "choices": [
        {
          "label": "Inspect key distribution and repeat the query mix after addressing skew.",
          "verdict": "best",
          "outcome": "Key-distribution evidence tests whether a concentrated range explains latency before the team adds resources.",
          "explain": "Moderate CPU with concentrated keys points to checking skew and the same query mix after remediation.",
          "next": "placement"
        },
        {
          "label": "Raise capacity immediately without checking request distribution.",
          "verdict": "avoid",
          "outcome": "Adding capacity before checking skew can leave the hot key range as the bottleneck.",
          "explain": "The reported concentration is a specific distribution clue; investigate it before scaling."
        }
      ]
    },
    "placement": {
      "prompt": "How should topology be selected?",
      "choices": [
        {
          "label": "Compare residency and failure requirements with documented configurations, then test both serving regions.",
          "verdict": "best",
          "outcome": "Checking residency and failure requirements against documented configurations, then testing both serving regions, validates the selected topology against the stated constraints.",
          "explain": "The comparison links placement choice to both data-location policy and regional service behavior."
        },
        {
          "label": "Choose the broadest placement without testing location constraints.",
          "verdict": "avoid",
          "outcome": "Choosing a broad placement without testing location requirements can violate residency constraints or miss the required failure behavior.",
          "explain": "Placement must satisfy documented business and topology constraints, not breadth alone."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing a topology from the phrase “high availability.”** Map the actual failure domain and residency requirement first.
- **Sizing from daily averages.** Use peak concurrency and a representative query mix.
- **Setting no autoscaling ceiling.** Align the maximum with tested need and budget authority.
- **Assuming replicas replace backups.** Maintain a separate plan for logical deletion or corruption.
- **Validating only from one region.** Test application paths from every intended serving location.
:::

:::exam-lens Exam focus
- Select a regional, dual-region, or multi-region configuration from placement requirements.
- Relate capacity units and scaling bounds to measured workload.
- Include latency, availability, residency, and cost in the deployment decision.
- Test application connectivity and recovery after deployment.
:::

## Summary

- Spanner instance configuration determines resource placement and topology.
- Capacity must be planned against aggregate peak workload and observed behavior.
- Autoscaling bounds connect responsiveness to cost governance.
- Replication supports availability, while backups address separate recovery cases.
