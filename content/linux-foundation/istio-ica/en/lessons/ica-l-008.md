---
id: ica-l-008
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-installation-4
lang: en
title: Run and verify an Istio upgrade with a rollback gate
summary: Prepare a controlled upgrade, compare in-place and revisioned rollout decisions, and verify recovery before
  removing the previous control plane.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/setup/upgrade/
  title: Upgrade Istio
  checked: '2026-12-13'
  expect:
  - Upgrade, downgrade, and manage Istio across multiple control plane revisions
  - Upgrading across more than two minor versions
  - Upgrade or downgrade Istio in place
- url: https://istio.io/latest/docs/setup/install/helm/
  title: Install Istio with Helm
  checked: '2026-12-13'
  expect:
  - helm install <release> <chart> --namespace <namespace>
  - helm upgrade workflow
  - helm status istiod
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
A healthcare software operator manages separate production and disaster-recovery clusters. The production mesh was installed with Helm, and its change board requires evidence that a release is healthy before the team closes the maintenance ticket. A prior upgrade left an old gateway behind, so the current plan must cover ownership, validation, rollback, and cleanup.
:::

## What you need to know

### Make the upgrade reproducible

An upgrade is a controlled change to a running platform, not just a command that downloads a newer image. Start with a record of the current Istio version, installation method, control-plane configuration, gateway deployments, custom resources, and workload enrollment. Identify which cluster context and namespace each command will affect. This prevents a correct command from being run against the wrong environment.

Use the upgrade instructions for the source and target versions. Istio offers in-place and canary paths, and its documentation describes managing multiple control-plane revisions. The team should not combine fragments from different procedures. Some steps depend on the exact release, installation tool, and mode. The exam objective asks you to distinguish upgrade strategies and recognize that compatibility and workload transition are part of the task.

For a Helm-managed installation, preserve the Helm release names, namespaces, values, and chart versions. Inspect the current release before changing it. Helm values encode configuration choices; losing or omitting them can produce a valid but unintended installation. The same applies to `istioctl` configuration files. Keep the desired settings in a reviewed artifact and compare them against the target release’s available settings.

### Set gates before the maintenance window

A good change plan defines observable pass and stop conditions before commands run. Examples include control-plane deployment readiness, no increase in proxy connection failures, healthy gateway endpoints, and successful application requests through representative paths. Define an observation window long enough to exercise scheduled jobs and external dependencies. A green deployment status alone does not establish that policies, certificates, and routes behave as intended.

Capture a baseline from the old version. Use the same application checks after each migration step, so the team can compare like with like. Include one workload that exercises authorization, one that uses gateway traffic, and a dependency that calls a service outside the mesh if those features are in scope. This is operational validation, not a claim that every possible failure can be predicted.

### Rollback is a planned state transition

The rollback path should name the control plane that will serve the workloads, the labels or settings that will be restored, and any pod restarts needed for proxies to reconnect. In a canary, retain the previous revision until the new revision passes the agreed gate. In an in-place upgrade, record the supported downgrade or recovery steps before the window. Do not assume that reversing a command is safe after the system has accepted new configuration or APIs.

Application and data changes need their own rollback analysis. A mesh upgrade can affect traffic handling, but it does not reverse a database schema change or a deployment made by another team. Coordinate the ownership boundary. If the application release is also changing, stage the changes separately where feasible so that an error has a clear cause.

### Helm ownership and rendered manifests

Helm maintains release records and applies chart resources through its own lifecycle. The documented Helm procedure uses chart releases for base components and `istiod`, and it provides status and list commands for verification. A team that moves from another installer must follow the specific migration procedure. Taking ownership of existing resources can have field-management implications, and the documentation recommends backing up Istio resources before migration.

Rendering manifests and applying them with `kubectl` is a different management path from using `helm install` or `helm upgrade`. Rendered output is useful for review, but offline rendering does not automatically reproduce all cluster-specific behavior or the sequencing performed by the installer. The documentation identifies caveats such as manual namespace creation, resource ordering, and cleanup of resources no longer present in configuration. Do not treat generated YAML as operationally identical to a Helm release.

### Compare verification choices

| Check | What it establishes | What it does not establish |
|---|---|---|
| Helm release status | Helm reports a release state | Application traffic is correct |
| Control-plane pod readiness | Kubernetes sees ready control-plane pods | Every data-plane proxy uses the intended revision |
| Proxy and workload checks | Selected proxies and workloads are communicating | Uncovered services are healthy |
| Application smoke test | A tested user path works | Every policy or failure mode works |
| Change ticket evidence | Operators can reconstruct actions and decisions | It substitutes for technical validation |

Use multiple signals. Each check answers a different question, and the release gate should combine enough of them to reduce the risk relevant to the service.

## How it works in practice

The healthcare operator plans a Helm-based change to the disaster-recovery cluster first. The approved target version is selected after reading its upgrade notes and confirming the supported transition from the running version. The operator verifies the active Kubernetes context and inventories Helm releases:

```sh
kubectl config current-context
helm ls -n istio-system
helm status istiod -n istio-system
kubectl get deployments,pods -n istio-system
```

The output is attached to the change record along with the configured chart values and baseline service checks. The operator checks whether the CNI chart or a separately installed gateway is present. If a gateway has its own release, its upgrade order and health checks are included. The team also records which CRDs and custom resources are used so cleanup cannot accidentally remove shared types.

The release procedure is followed as written for the selected installation method. For an in-place Helm upgrade, the operator uses the documented chart upgrade sequence and explicitly supplies the approved values. They check Helm release status and Kubernetes rollout state after each component. For a canary design, the team follows the revision-aware guide rather than treating Helm’s chart revision number as the Istio control-plane revision. These identifiers serve different purposes.

The workload gate proceeds in order. First, the operator checks that `istiod` is ready. Then a controlled test namespace is associated with the new revision if using canary. Its deployments are restarted according to the procedure. The team confirms proxy connections, sends test requests, checks gateway reachability, and reviews application error rates. They compare these signals with the pre-change baseline and stop if a threshold is exceeded.

If the test fails in canary mode, the team returns the test namespace to the old revision using the documented label procedure and restarts the workloads if required. They verify the proxy association and repeat the same smoke test. They do not delete the failed new revision until logs and diagnostics have been collected. This protects evidence and makes the failure easier to diagnose.

After all workload groups pass, the change owner waits through the agreed observation period. Before closure, they check namespaces for stale revision labels, check Helm releases for unexpected or orphaned components, and confirm the gateway still serves the expected endpoints. They remove the old control plane or release only by the cleanup steps for that upgrade path. The ticket records the final versions, validation results, exceptions, and the person who approved cleanup.

:::predict After a canary upgrade, Helm reports the new istiod release deployed and its pods are Ready, but a test namespace still shows proxies connected to the old revision and gateway requests succeed only intermittently; what evidence must pass before the team removes the old control plane?
Keep the old revision. Confirm the test namespace is associated with the intended new revision, restart or reconnect workloads as required by the documented procedure, verify proxy connection state, and repeat the same application and gateway checks used for the baseline through the observation window. Helm state and pod readiness establish control-plane release health, not data-plane adoption or correct user traffic. Remove the prior revision only after the workload gate and rollback window both pass.
:::

:::warning Common pitfalls
- **Using Helm status as the only success test.** It reports release state, so pair it with proxy, gateway, and application checks.
- **Dropping previously supplied Helm values.** Reuse the reviewed values and confirm chart names, release names, and namespaces.
- **Confusing Helm revision numbers with Istio revisions.** One is a release history concept; the other identifies a control-plane revision.
- **Applying rendered YAML as though Helm had applied it.** Rendering and direct `kubectl` application have sequencing and cleanup caveats.
- **Deleting CRDs during cleanup without checking dependents.** Custom resources can be removed with their types, so follow the specific uninstall guidance and inventory first.
- **Combining mesh and application changes without separate gates.** Separate changes where practical so failures can be attributed and recovery is clear.
:::

:::exam-lens Exam focus
- Match the upgrade procedure to the installation method and source-to-target versions.
- Explain why canary retains an old control plane while selected workloads are evaluated.
- Distinguish Helm chart lifecycle revisions from Istio control-plane revision identifiers.
- Validate both control-plane health and data-plane/application behavior before cleanup.
- Preserve a release-specific rollback path and avoid premature deletion of old resources.
:::

## Summary

- Inventory versions, installation ownership, values, workloads, and gateways before a change.
- Define measurable pass and stop conditions before running an upgrade.
- Helm release status is only one part of validation; test proxies and user paths too.
- Rendered manifests and Helm-managed releases have different lifecycle behavior.
- Keep the prior control plane available during canary validation and clean it up deliberately.
- Treat application rollback and mesh rollback as related but separate plans.
