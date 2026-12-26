---
id: gcd-l-011
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.4
lang: en
title: Schedule and observe managed runtime maintenance
summary: Schedule and observe managed runtime maintenance. Apply the documented runtime boundary to a concrete production
  decision.
origin: ai-draft
sources:
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/maintenance-windows-and-exclusions
  title: Maintenance windows and exclusions (GKE)
  checked: '2026-12-13'
  expect:
  - Maintenance windows allow you to control
  - exclusions have precedence
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/cluster-upgrades
  title: Standard cluster upgrades (GKE)
  checked: '2026-12-13'
  expect:
  - By default, auto-upgrade is enabled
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
A payments company runs a regional GKE Standard cluster and has a narrowly staffed change window. A node upgrade started near the end of the approved window and paused before all nodes completed. The operations ticket asks how to reduce disruption while keeping the cluster supported, and what the maintenance policy does not guarantee.
:::

## What you need to know

### Maintenance windows and exclusions

GKE maintenance windows define recurring periods when applicable automatic maintenance, including many automatic upgrades, can occur. They help teams coordinate changes with staffing and traffic patterns. A maintenance exclusion blocks applicable maintenance during a specified period. Exclusions do not recur automatically, so a recurring seasonal freeze needs separate exclusions for each period. When an exclusion overlaps a maintenance window, the exclusion takes precedence.

These controls influence timing, but they are not a promise that every underlying service or every cluster operation will wait. The policy does not prevent automatic maintenance of underlying Google Cloud services or maintenance initiated by other services that install applications. GKE can also perform certain critical upgrades outside ordinary controls, including when versions reach end of support or a cluster is persistently unstable. An operator must understand the support lifecycle and not treat an exclusion as indefinite deferral.

When an operation runs beyond a maintenance window, GKE attempts to pause it and resume it during a later window. Upgrade strategy affects that behavior. Surge upgrades can pause at the window boundary. Blue-green upgrades continue to completion, even if they exceed the window, while providing batch and soak controls. The team must choose an appropriate strategy and communicate its behavior to the change manager.

### Node pools and rollout health

A cluster’s control plane and its node pools are related but distinct components. Node auto-upgrade settings and maintenance policies affect when node changes occur. In Standard clusters, node auto-upgrade is enabled by default. Where a team disables automatic upgrade for a supported configuration, it takes on responsibility for performing upgrades and staying within the version skew policy. Disabling a mechanism is therefore an ownership change, not a way to avoid lifecycle work.

Maintenance timing is only one part of safety. Before a rollout, review application readiness, disruption budgets, capacity, and regional failure behavior. A healthy cluster control plane does not prove that every workload can tolerate node replacement. Monitor upgrade operations and workload signals during the rollout. If an upgrade is canceled, nodes can temporarily run mixed versions while the cluster continues to operate. Investigate the operation state and the maintenance policy before assuming the cluster is broken or repeating a change blindly.

### Runtime choices and patch responsibility

Managed runtimes reduce some infrastructure work, but they do not remove application ownership. GKE manages cluster components and provides upgrade mechanisms; service owners still need compatible workloads, adequate capacity, readiness checks, and recovery plans. A Compute Engine managed instance group (MIG) applies VM configuration based on instance templates and can perform automatic rolling updates. Its update policy controls disruption and rollout speed. Cloud Run abstracts server management further, but an operator still deploys, configures, and monitors the container and its dependencies.

Choose the runtime according to workload needs and operational responsibility. A long-running service that requires Kubernetes APIs may need GKE. A stateless HTTP service with a supported container contract may fit Cloud Run. A VM-based application that depends on operating-system behavior may fit a MIG. None of these choices eliminates the need to test patches and observe post-change health.

## How it works in practice

The payments team starts with a maintenance review rather than immediately disabling upgrades. It checks the cluster’s release channel, maintenance window, active exclusions, node auto-upgrade state, and current upgrade operation. It compares the scheduled window with the support roster and payment traffic. The team confirms the maintenance policy timezone and checks whether the selected upgrade strategy pauses or continues past the window.

For a planned node change, the change record names the target cluster and node pool, the expected behavior, and the health signals that can stop the rollout. The team checks capacity for replacement nodes and verifies that workloads have enough replicas to tolerate disruption. It uses a lower-risk environment to validate application compatibility first. The on-call engineer watches both the GKE operation and the service-level indicators.

If policy inspection is required, the CLI command can retrieve the cluster configuration for review:

```sh
gcloud container clusters describe payments-prod \
  --project payments-platform \
  --location us-central1
```

The operator should inspect the returned maintenance policy and node pool settings, then confirm the current operation through the console or appropriate operation commands. They should not infer success from the command returning the cluster description. After the window, they verify node versions, workload readiness, error rates, and the operation’s final status.

In the reported incident, the team finds a surge upgrade paused at the window boundary. It leaves the operation to resume according to policy, confirms workload health, and informs the service owner about mixed node versions. The next change window is lengthened or the rollout strategy is revised after evaluating capacity and the change policy. The team does not extend an exclusion indefinitely, because that can leave nodes behind supported versions. It assigns an owner and date for the follow-up upgrade.

### Runtime comparison

| Runtime | What the platform manages | Operator focus during patching |
|---|---|---|
| GKE | Cluster and node lifecycle mechanisms | Workload readiness, capacity, policy, version support |
| Compute Engine MIG | VM replacement and rollout mechanics | Instance template, health checks, surge and unavailable limits |
| Cloud Run | Server runtime and container execution environment | Application image, configuration, revisions, request health |

A managed runtime changes the patch workflow. It does not make application compatibility or service health automatic.


Maintenance policy should be reviewed after changes to release channels, cluster locations, or support coverage. A window that worked for one region may not align with staffing in another. Record the timezone and the people who will observe the operation. For multi-cluster upgrades, stagger changes so a single issue does not affect every production region at once. Compare the outcome against the change objective and revise the playbook when the actual pause or completion behavior differs from the team’s expectation.

:::warning Common pitfalls
- Treating a maintenance window as a hard guarantee. Critical maintenance and underlying service work can follow different rules.
- Using exclusions as a recurring freeze. Exclusions do not recur; create each period and retain a support plan.
- Disabling node auto-upgrade without an owner. Assign manual upgrade responsibility and track version support.
- Equating control-plane health with application health. Monitor workload readiness and service indicators during changes.
- Repeating a paused upgrade without reading its operation state. Determine whether it is expected to resume or needs intervention.
:::

:::exam-lens Exam focus
- Compare maintenance windows with exclusions and understand precedence.
- Explain why maintenance policy does not stop every form of maintenance.
- Choose an upgrade approach with its window behavior in mind.
- Identify the continuing patch and compatibility responsibilities for managed runtimes.
:::

### Maintenance event review

A checkout team reports that three nodes changed during a weekday peak although its maintenance window is Saturday. The operator compares the cluster configuration, event timeline, and node pool upgrade record. The scheduled upgrade began before the maintenance exclusion was saved. A second possible explanation is that the operator inspected staging because both clusters have similar names. Project number, location, and node pool in the event record match production, ruling that out. A window controls when eligible maintenance may begin. An exclusion does not reverse work already started or guarantee every platform operation can wait. The team records UTC timestamps, event type, scope, and user impact, then configures future controls at the correct scope. It also checks workload replicas and disruption tolerance. If the event was an auto-upgrade, review the documented upgrade controls; if it was a repair, establish which controls apply from the event type. Monitoring the next eligible period tests the change. A calendar entry alone is not proof that the cluster has the intended policy.

:::predict The production node upgrade began at 14:00 UTC and the exclusion was saved at 14:20 UTC. What conclusion and follow-up are supported by this evidence?
The exclusion could not prevent an operation already underway. Confirm the event type and timestamps, configure future controls at the correct cluster or node pool scope, and observe the next eligible period.
:::

## Summary

- Maintenance windows schedule applicable maintenance; exclusions block it for a defined period.
- Some maintenance can exceed or bypass ordinary policy controls.
- Node auto-upgrade defaults and responsibilities depend on cluster configuration.
- Observe operation state and workload health throughout a runtime change.
