---
id: kca-l-010
exam: kca
objective_ids:
- kca-2.5
lang: en
title: Design a highly available Kyverno installation
summary: Understand controller-specific replicas, admission availability, and the limits of scaling as a high availability
  measure.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/guides/high-availability/
  title: High Availability
  checked: '2026-12-13'
  expect:
  - each controller runs in its own Kubernetes Deployment
  - minimum supported replica count
- url: https://kyverno.io/docs/installation/installation/
  title: Installation
  checked: '2026-12-13'
  expect:
  - highly-available configuration
  - admission controller (required)
- url: https://kyverno.io/docs/installation/scaling/
  title: Scaling Kyverno
  checked: '2026-12-13'
  expect:
  - Horizontal Scale
  - policies which match on
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A regional online retailer runs admission policies that block workloads with unsigned images. During a node maintenance event, its single Kyverno admission replica becomes unavailable and new deployments stall. The platform team needs a design that keeps admission available and understands which other Kyverno functions need their own replica decisions.
:::

## What you need to know

### Kyverno is a set of controllers

Kyverno separates capabilities into controllers, each running in its own Kubernetes Deployment. The admission controller receives AdmissionReview requests through validating and mutating webhooks. It processes validation, mutation, and image validation. The reports controller reconciles final policy report resources and performs background scans. The background controller processes generation and mutation of existing resources. The cleanup controller handles scheduled deletion and TTL cleanup.

The admission controller is required in every installation. Other controller workloads depend on enabled features and operational requirements. A cluster that uses policy reporting still needs admission controller components. Do not equate optional controller workloads with an optional admission controller.

### Availability is configured per controller

High availability requires additional replicas for each selected controller. Increasing admission controller replicas does not automatically increase reports, background, or cleanup replicas. Each workload has separate availability and resource considerations. Kyverno's Helm installation documentation provides controller-specific replica settings for its chart. Use the values matching the chart release installed in the cluster, because chart versions and application versions are distinct.

For admission requests, Kyverno documents that replicas can process incoming requests without leader election. Its admission controller's certificate and webhook management functions do use leader election, so one replica handles those tasks at a time. The documented minimum supported count for a highly available admission controller deployment is three. This count is specific to Kyverno's supported HA guidance, not a universal replica rule for every Kubernetes Deployment.

Other controllers have different responsibilities and behavior. Reports replicas do not replace admission replicas. A reports controller outage can delay report processing while admission continues. A background controller outage can delay generation or mutation of existing resources. A cleanup controller outage can delay scheduled deletion. Map availability targets to the capability that would be affected.

### Replicas do not guarantee availability by themselves

Multiple replicas improve resilience to some Pod failures, but they do not remove dependencies on the Kubernetes API server, network paths, webhook configuration, or sufficient cluster capacity. Placement constraints and disruption planning determine whether replicas can survive a node or zone event. Check how the cluster schedules replicas, whether capacity exists during maintenance, and whether webhook failure behavior matches the organization's admission requirements.

High availability and scaling overlap, but they are not identical goals. More admission replicas can improve availability and may increase throughput. More replicas for another controller may address its own availability or processing needs. Kyverno advises testing resource use in the actual environment. Policy match breadth matters: a wildcard policy can cause Kyverno to process many operations across resource types, while a policy limited to a narrower resource set can produce less work. Pod count alone is not a reliable sizing method.

### Compare controller concerns

| Controller | Main responsibility | What an outage can affect | Replica decision |
|---|---|---|---|
| Admission | Webhook policy evaluation and webhook management | New matching requests may fail or be delayed | Required component; configure HA replicas for admission availability |
| Reports | Policy reports and background scans | Report creation or reconciliation can lag | Size and protect based on reporting needs |
| Background | Generation and mutation of existing resources | Those asynchronous operations can stall | Match replicas to required background work |
| Cleanup | Scheduled deletion and TTL cleanup | Eligible cleanup work can be delayed | Match replicas to cleanup requirements |

The table describes responsibility boundaries, not a substitute for the release-specific high availability guide. Consult that guide for controller-specific behavior, leadership, and installation requirements before production changes.

## How it works in practice

First inventory the installed Kyverno chart and application versions, enabled features, controller deployments, and current replica counts. Then identify the service impact for each controller. A policy that denies new Pods makes admission availability a direct deployment dependency. A reporting delay may affect audit workflows but not necessarily whether an API request is admitted.

The installation documentation illustrates per-controller replica values for Helm. A simplified command pattern is:

```sh
helm upgrade --install kyverno kyverno/kyverno \
  --namespace kyverno \
  --reuse-values \
  --set admissionController.replicas=3 \
  --set backgroundController.replicas=2 \
  --set reportsController.replicas=2 \
  --set cleanupController.replicas=2
```

Treat the values as a pattern to validate against the exact chart version, not a universal sizing prescription. Review the rendered resources before rollout. Keep the Kyverno installation in its dedicated namespace. If the deployment is managed declaratively, change its source of truth rather than issuing an ad hoc Helm command that will later be overwritten.

After the rollout, check all controller Deployments and Pods, not only the admission Deployment. Confirm the expected replicas are available and review events for scheduling failures. Test representative policy behavior in a controlled namespace. Monitor admission latency and errors, controller restarts, and the reporting or background queues that matter to the workload. A replica count is configuration intent; readiness and observed behavior are operational evidence.

During a node drain exercise, verify that remaining nodes can schedule the controller replicas and that the API server can still reach webhook endpoints. Confirm the policy outcome for an allowed test resource and a deliberately noncompliant test resource. Use approved test workloads only, and avoid sending production changes merely to prove webhook behavior. Record both expected admission results and time to recover controller readiness.

Capacity reviews should include policy scope and operation mix. A policy matching every resource and operation can drive much more webhook work than one matching only a specific kind. Measure under representative conditions, including deployment bursts and background workloads. Increase resource requests or replicas based on evidence, then repeat the test. Avoid copying benchmark numbers from another cluster as a forecast for your own workload.

:::predict During a maintenance window, one Kyverno controller replica is unavailable after a node drain. Evidence: admission requests still complete, one controller has a healthy replica, and reports are delayed; no evidence yet shows a second replica or disruption budget. Is this an admission outage, a reporting backlog, or proof that the installation is highly available?

The evidence supports a reporting delay and continued admission for the observed requests. It does not prove high availability. Controller responsibilities differ, so a healthy admission path cannot establish that background reporting is caught up or that every controller can tolerate another disruption. Check each controller deployment, replica readiness, placement, and pending work. Review disruption controls and resource pressure before declaring the installation resilient. Keep the change window open until the delayed reporting is reconciled and the team has evidence that the planned replica and placement settings match the availability objective. Do not infer safety from a single successful request.
:::

:::warning Common pitfalls
- **Scaling only the admission Deployment while expecting report availability.** Select replicas for each controller capability in use.
- **Assuming the admission controller is optional when reports are the main goal.** Admission remains required.
- **Using two replicas as the documented HA minimum for admission.** Follow the current release documentation, which states a minimum of three.
- **Assuming more replicas always improve every controller's performance.** Effects differ by controller and must be measured.
- **Sizing from cluster Pod count alone.** Policy matches and request activity determine processing load.
- **Changing a chart without checking chart and application versions.** Match the selected chart's values and app version.
:::

:::exam-lens Exam focus
- Describe Kyverno's separate controller Deployments and their responsibilities.
- Explain why HA requires controller-specific replica configuration.
- Recognize admission as required and distinguish its role from reporting and background work.
- Choose an operational scaling approach based on workload and observed behavior.
:::

## Summary

- Kyverno uses separate Deployments for admission, reports, background, and cleanup controllers.
- Admission is required, including when reporting is a key use case.
- HA is configured per controller, and the admission controller has specific documented replica guidance.
- Replicas improve some failure scenarios but do not replace capacity, placement, and dependency planning.
- Policy scope and request patterns affect resource needs, so measure in the target environment.
- Validate chart-specific values and observe readiness after rollout.
