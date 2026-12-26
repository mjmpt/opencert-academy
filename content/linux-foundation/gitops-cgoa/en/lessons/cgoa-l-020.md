---
id: cgoa-l-020
exam: gitops-cgoa
objective_ids:
- gitops-cgoa-patterns-1
lang: en
title: Choose a deployment pattern and a release pattern
summary: Compare rolling, blue-green, and canary deployment techniques with the separate decision of when to expose
  a release.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - automated sync policy
- url: https://argo-cd.readthedocs.io/en/stable/
  title: Argo CD overview
  checked: '2026-12-13'
  expect:
  - Declarative GitOps CD for Kubernetes
- url: https://fluxcd.io/flux/
  title: Flux documentation
  checked: '2026-12-13'
  expect:
  - Event-triggered and periodic reconciliation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CGOA outline checked 2026-12-13
---

:::brief Scenario
A regional online retailer is replacing the checkout service during a busy quarter. The platform team can roll new pods gradually, run old and new versions side by side, or direct a small share of traffic to a canary. The product owner also wants the code deployed before a feature appears to customers. The team must choose how to change the running workload and separately decide how to release the capability.
:::

## What you need to know

### Deployment and release answer different questions

A deployment pattern describes how software instances or resources are changed in an environment. A release pattern describes when users can access a capability and under what conditions. Teams sometimes use these terms interchangeably, but separating them reveals useful choices. A service can be deployed with a rolling update while a feature flag keeps a new function unavailable. It can also use a canary deployment while a release manager gradually enables the function for selected users.

The desired-state repository can describe image versions, replica counts, routing resources, and feature configuration. A GitOps reconciler continuously works toward that state. It does not choose a safe rollout strategy automatically from the word “GitOps.” The team selects controllers, workload settings, traffic management, and health signals that implement its intended pattern. The source change is the auditable request; the actual rollout still needs observation.

### Rolling replacement

A rolling update replaces instances in groups while keeping some existing capacity available. It can avoid a full service interruption when readiness checks, capacity, and compatibility are planned correctly. The pattern is often straightforward for stateless services. It can be risky if old and new instances cannot serve traffic concurrently, if a database schema is incompatible, or if the rollout's health signal is too weak.

In Kubernetes, a Deployment strategy can control how pods are replaced. The exact rollout behavior depends on the resource configuration and cluster state. Operators inspect rollout status and application metrics. A rollout that completes means the controller reached its configured resource state; it does not prove that checkout succeeded end to end. A failed health check or rising error rate should stop promotion or trigger a rollback procedure.

### Blue-green deployment

Blue-green keeps two environments or workload versions available. One serves current traffic, and the other receives the candidate version. After validation, routing switches to the new environment. The old environment can provide a rapid return path if it remains intact and compatible. This pattern needs temporary capacity and reliable traffic switching. It can also fail to provide a safe rollback if the new version has already made irreversible data changes.

The traffic switch may use a gateway or load balancer. Teams must coordinate sessions and data writes across both versions.

### Canary deployment

A canary exposes a limited portion of traffic or users to a candidate before broader rollout. The team compares defined signals, such as error rate, latency, or business transaction success, against a baseline. If the candidate performs acceptably, the team increases exposure. If it degrades service, the team stops or reverses the rollout. A canary is meaningful only when the sample is representative and the analysis has enough traffic to detect a problem.

The canary may be implemented by separate workloads and traffic routing, or by a progressive delivery controller integrated with the cluster. A small replica count does not necessarily mean a small traffic share. Traffic distribution depends on the routing layer. Teams should state which population is exposed and which threshold causes a halt. Avoid inventing universal percentages: they depend on application traffic and risk tolerance.

### Release controls can sit above deployment

A feature flag can keep a capability hidden while the binary is already deployed. The flag can be enabled for an internal group, a region, or a wider audience after operational checks. This separates artifact rollout from user exposure. It also introduces its own operational work: flags need ownership, secure access, reliable defaults, and eventual cleanup. A stale flag can leave multiple code paths that are difficult to test.

An approval gate can likewise delay a production configuration merge without changing the technical deployment pattern. With GitOps, a candidate change may land in a staging branch or directory first, then be promoted to production after evidence is reviewed. Automated reconciliation may apply each environment's desired state. The same image can be promoted across environments, but environment-specific configuration and secrets must remain controlled.

### Pattern comparison

| Pattern | How change reaches users | Useful condition | Main operational concern |
|---|---|---|---|
| Rolling | Instances change in sequence or batches | Service tolerates mixed versions | Capacity and backward compatibility |
| Blue-green | Traffic switches from old to prepared new environment | Fast switch and fallback matter | Duplicate capacity and data compatibility |
| Canary | Selected traffic or users receive the candidate first | Measurable signals can compare versions | Representative traffic and clear halt criteria |
| Feature flag | Capability is enabled through application policy | Deploy and user release need separate timing | Flag access, defaults, and removal |

These approaches can be combined. A canary workload can serve a small population while a feature flag remains disabled for most users. The combination adds control but also increases the states operators must understand during an incident.

## How it works in practice

The retailer chooses a canary for a checkout API that supports concurrent versions. The existing stable workload remains available. A reviewed configuration introduces the candidate workload and a routing rule for a limited cohort. The product team keeps the new payment option behind a feature flag until the canary's reliability checks pass.

The operating sequence is deliberate:

1. CI builds and tests the candidate, then records an immutable image digest.
2. A change proposal adds the candidate workload and the routing policy to the desired state. Reviewers verify resource limits, readiness checks, and the intended cohort.
3. The reconciler applies the approved resources. Operators verify that the candidate is ready and that only the defined cohort reaches it.
4. The team compares error and latency signals with the stable workload. The incident plan defines who can halt routing and who approves broader exposure.
5. After evidence supports promotion, a second reviewed state change expands traffic or removes the canary split. The product owner enables the feature flag for the intended audience.

An illustrative declarative fragment might include two Deployments with distinct labels and an independently managed routing resource. The exact routing API depends on the cluster's ingress or service mesh implementation. A basic Kubernetes Service selects matching pods; it does not provide a general weighted canary policy.

For blue-green, the team could maintain `checkout-blue` and `checkout-green` workloads and route production traffic to one at a time. Before switching, confirm the inactive version is healthy and can access compatible data. A switch back is useful only if writes made by the new version remain readable by the old one.

For a rolling alternative, the team could update one Deployment's image and monitor rollout conditions. This consumes less duplicate capacity than two full environments, but instances from both versions coexist during the transition. Therefore, protocol and schema compatibility matter. The controller's successful completion is one signal. Synthetic checkout transactions and customer-impact metrics provide separate evidence.

In any pattern, rollback is an operation that needs authorization and verification. Reverting the Git change can restore the prior declared image or routing configuration, and the reconciler can apply that state. If the system has already written data in a new format, reverting manifests may not safely reverse those writes. Keep recovery procedures, data migration strategy, and feature-flag behavior in the change plan.

:::predict Checkout pods complete a rolling replacement, but the new payment option remains disabled for customers. Error rates are stable and the feature owner asks whether the service is already released. Which state changed, which state did not, and what evidence remains necessary?
The workload deployment changed because candidate instances replaced the prior ones. The user-facing capability remains unreleased while its feature flag is disabled. Stable error rates support service health but do not prove the option works when enabled. Verify the intended cohort, flag authorization and default, then use an approved limited release with business transaction checks. Keep deployment status and feature exposure as separate facts in the change record.
:::

:::warning Common pitfalls
- **Treating deployment and release as synonyms.** Ask whether the question concerns running instances or user access to a capability.
- **Assuming blue-green guarantees rollback.** Verify that data and external side effects remain compatible.
- **Using pod count as a proxy for canary traffic.** Confirm the routing layer and actual traffic distribution.
- **Promoting on controller status alone.** Include application level health and business transaction signals.
- **Making a canary too narrow to measure.** Ensure the selected traffic reflects the behavior the team needs to evaluate.
- **Leaving flags without owners.** Assign cleanup responsibility and track the flag's expected removal condition.
:::

:::exam-lens Exam focus
- Compare the mechanics and tradeoffs of rolling, blue-green, and canary deployments.
- Distinguish deployment of software from release of a feature to users.
- Recognize the role of traffic routing, health signals, and approval gates in progressive rollout.
- Explain why rollback plans must account for data and external side effects.
:::

## Summary

- Deployment describes how workloads change; release describes when users receive a capability.
- Rolling updates, blue-green, and canaries manage exposure in different ways.
- Feature flags can decouple deployment from user release.
- GitOps reconciles declared resources but does not choose the rollout policy for the team.
- Safe promotion depends on compatibility, observable signals, and a tested recovery path.
