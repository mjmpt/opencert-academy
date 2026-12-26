---
id: ica-l-007
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-4
lang: en
title: Choose an Istio upgrade path for a production mesh
summary: Compare in-place and canary upgrades, plan compatibility checks, and move workloads deliberately to a new
  control plane revision.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/setup/upgrade/
  title: Upgrade Istio
  checked: '2026-12-13'
  expect:
  - Upgrade, downgrade, and manage Istio across multiple control plane revisions
  - Upgrade Istio by first running a canary deployment of a new control plane
  - Upgrading across more than two minor versions
- url: https://istio.io/latest/docs/setup/install/istioctl/
  title: Install Istio with istioctl
  checked: '2026-12-13'
  expect:
  - istioctl install
  - strongly recommended for production
  - manifest generate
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
A regional online retailer runs checkout and inventory workloads in one Kubernetes cluster. The platform team must move its mesh control plane to a supported release during a scheduled change window. Checkout has a strict error budget, so the team needs a way to validate the new control plane with a small workload group before moving the rest.
:::

## What you need to know

### The control plane and data plane change separately

An Istio upgrade changes the control plane and may require data-plane proxies to be updated as well. In sidecar mode, each participating workload has an Envoy proxy whose configuration is delivered by the control plane. A new control plane does not by itself prove every proxy is compatible or healthy. The operator must plan both stages, check the deployed versions, and observe workloads after they receive new configuration.

Istio supports two broad upgrade approaches. An in-place upgrade replaces the existing control plane installation. A canary upgrade installs a second control plane revision alongside the existing one, moves selected workloads to it, and leaves the old revision available during validation. A canary creates a comparison and rollback window, but temporarily runs extra control-plane resources and requires careful revision and injection management. In-place is operationally simpler when the team accepts a coordinated control-plane change and has a tested recovery plan.

### Pick the path to match the change risk

For a small development cluster, or a maintenance window where interruption is acceptable, an in-place process may be appropriate. The team still checks compatibility, backs up relevant configuration, follows the release-specific procedure, and validates proxy and application behavior. In production, a canary can reduce the blast radius: the new revision serves a controlled set of workloads while other namespaces remain on the existing control plane.

Canary does not mean sending a percentage of requests to two control planes. It means operating two control-plane revisions and associating workloads with the intended revision. Application traffic routing is a separate data-plane concern. Do not confuse a canary control plane with a VirtualService traffic split between application versions.

### Version distance and compatibility matter

Read the upgrade instructions for the exact source and target releases. The Istio upgrade guide states that upgrades across more than two minor versions in one step are not officially tested or recommended. If the installed version is too far behind, plan intermediate upgrades and validate each transition. Do not infer safety from a successful binary download or from Kubernetes accepting an API object.

Inventory extensions and configuration before changing versions. Custom resource definitions, admission webhooks, gateways, CNI components, and external control-plane integrations can affect the sequence. Review release notes for removed or changed behavior. Confirm the Kubernetes version and the exact installation method. A cluster installed with Helm should use the documented Helm upgrade path; an `istioctl` installation should follow the matching `istioctl` procedure. Mixing installers casually can create ownership conflicts.

### Revision labels control workload association

For a revision-based canary, the control plane is installed with a revision identifier. Namespaces or workloads are then associated with that revision using the documented injection labels for the chosen Istio version. Existing pods do not become newly injected simply because a namespace label changes. Workloads generally need to be restarted so their proxies are injected or updated according to the new association. The exact commands and label names must come from the version-specific upgrade procedure.

Keep the old revision until validation is complete and no workloads depend on it. If the canary fails, move the test group back to the old revision using the documented rollback steps, then restart those workloads as required. Deleting the prior control plane too early removes the simplest recovery path. Conversely, leaving obsolete revisions indefinitely adds operational clutter and can confuse later maintenance, so cleanup belongs in the approved completion plan.

### Compare the two upgrade strategies

| Decision point | In-place upgrade | Canary upgrade |
|---|---|---|
| Control planes during transition | Existing installation is upgraded | Old and new revisions run together |
| Validation scope | Validate the cluster after the change | Validate a selected workload group first |
| Resource overhead | Lower temporary control-plane overhead | Additional control-plane resources during transition |
| Operational steps | Fewer revision and label changes | Requires revision-aware association and cleanup |
| Recovery posture | Restore or repeat the documented in-place procedure | Shift test workloads back while old revision remains |
| Best fit | Lower risk or tightly controlled maintenance | Higher risk production change needing staged validation |

Neither method replaces backups, health checks, or an application rollback plan. A mesh control-plane rollback cannot undo a database migration or an incompatible application release.

## How it works in practice

The retailer has Istio v1.25 in production and has qualified v1.26 in a representative staging cluster. The target change is limited to one minor release, and the organization uses `istioctl`. The team first freezes unrelated mesh changes and records the current installation profile, custom settings, gateways, injection labels, and workload health. It checks the source-to-target upgrade notes and confirms that the Kubernetes cluster meets the release requirements.

For the production canary, the operator obtains the matching release tools and renders the planned installation configuration for review. The command shape below illustrates intent, not a substitute for the version-specific documented procedure:

```sh
istioctl version
kubectl get pods -n istio-system
kubectl get namespaces --show-labels
```

The operator confirms that the Kubernetes context points to production and records the output in the change ticket. A configuration file is preferred for repeatable production settings because it can be reviewed and versioned. The team compares the current settings with the target release defaults rather than assuming defaults never change. They also check whether manually managed manifests or Helm releases exist; those need their own documented workflow.

Next, the operator installs the new control plane revision following the canary guide for the target version. The team does not improvise revision labels from a different Istio release. It chooses a low-risk namespace with representative service-to-service traffic, updates that namespace’s association as described in the guide, and restarts its deployments in a controlled order. Before expansion, the team verifies that the new control plane is ready and that the test proxies connect to it. Application owners exercise checkout dependencies and review request success, latency, and proxy logs.

The canary gate is explicit. The change ticket says which namespace moved, who observed the service, which health signals must remain within limits, and how long the observation window lasts. If the gate fails, the operator restores the old revision association, restarts the affected workloads where required, and confirms that their proxies reconnect to the old control plane. The team records whether the cause was configuration, version compatibility, or application behavior before retrying.

If the gate passes, the operator proceeds by workload groups. Critical namespaces move during their own approved windows. After each group, the team confirms proxy readiness and application behavior before moving on. They preserve the old control plane until the last workload has moved and the rollback window has expired. Only then do they follow the documented cleanup steps. The operator checks for stale namespace labels, old control-plane deployments, and resources that should remain shared.

:::warning Common pitfalls
- **Treating a control-plane canary as a request-weight split.** Revisions determine which control plane configures workloads. Use routing resources for application traffic weights.
- **Changing labels without restarting pods.** Existing pods can keep their current proxy association. Follow the documented restart step and verify the actual proxy connection.
- **Removing the old revision before the gate passes.** Keep it available for recovery until the migration is complete.
- **Skipping minor releases on a large version jump.** The guide does not recommend jumping across more than two minor versions in one step. Plan supported intermediate transitions.
- **Changing installation tools mid-upgrade.** Follow the upgrade procedure that matches how Istio was installed, and investigate ownership before adopting resources.
- **Calling control-plane readiness a successful upgrade.** Check data-plane proxies and application signals, not only whether `istiod` pods are running.
:::

:::exam-lens Exam focus
- Choose canary when a production team needs to validate a new control plane with a limited workload set.
- Recognize in-place as a simpler replacement approach with a more concentrated change window.
- Keep workload migration, proxy restart, validation, rollback, and old-revision cleanup in the upgrade plan.
- Check the exact upgrade path, Kubernetes compatibility, and version distance before execution.
:::

:::predict The new canary control plane is ready and the pilot namespace proxies connect to it, but checkout latency exceeds the ticket’s stated gate. Should the team move the next namespace while investigating?
No. A ready control plane and connected proxies do not satisfy the application health gate. Pause expansion, collect the agreed latency, proxy, and application evidence, and determine whether the change or an unrelated event explains the regression. If the gate fails, follow the documented rollback association and restart steps for the pilot while retaining the old revision.
:::

## Summary

- Istio upgrades involve control-plane changes and data-plane proxy validation.
- Canary upgrades run a new control-plane revision beside the old one while workloads move in stages.
- In-place upgrades change the existing control plane and require a tested recovery procedure.
- Workload labels and restarts determine which revision configures proxies.
- Retain the old revision through validation, then clean it up using the release-specific guide.
- Large minor-version jumps require intermediate planning because the documented process does not recommend skipping more than two minors.
