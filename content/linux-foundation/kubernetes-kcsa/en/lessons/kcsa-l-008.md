---
id: kcsa-l-008
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.2
lang: en
title: Securing the Kubernetes controller manager
summary: Understand reconciliation, controller identities, leader election, and the
  security impact of controller manager configuration.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Kubernetes Controllers
  checked: '2026-12-13'
  expect:
  - control loops
- url: https://kubernetes.io/docs/reference/command-line-tools-reference/kube-controller-manager/
  title: kube-controller-manager command reference
  checked: '2026-12-13'
  expect:
  - The Kubernetes controller manager is a daemon that embeds the core control loops
  - --use-service-account-credentials
  - --leader-elect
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
A media company reports that completed Jobs are not being cleaned up and newly approved nodes remain unscheduled for longer than expected. During the incident, an engineer proposes granting a controller manager identity broad access to all cluster resources. You need to explain what the controller manager does, how its controllers interact with the API, and how to diagnose the failure without expanding privileges blindly.
:::

## What you need to know

### Controllers reconcile observed and desired state

A Kubernetes controller watches objects through the API and works to move the cluster toward a desired state. The controller manager is a control-plane process that runs a collection of core controllers. Each controller has a responsibility. The Deployment controller creates and updates ReplicaSets; the ReplicaSet controller keeps the number of matching Pods aligned with the requested replica count. Other controllers manage nodes, endpoints, namespaces, service accounts, Jobs, and additional built-in resources.

The controller pattern is a loop, not a one-time command. A controller observes current state, compares it with a desired state recorded in objects, and takes an action when the two differ. It then observes again. This design helps the cluster recover from transient conditions, but it does not guarantee immediate convergence. API unavailability, missing permissions, invalid configuration, scheduling constraints, or unhealthy dependent components can delay or prevent progress. A controller generally reports conditions and events that help operators diagnose the gap.

The controller manager is distinct from the scheduler and the API server. The API server exposes and validates the API. The scheduler selects a node for an unscheduled Pod. Controllers create or update objects that express ongoing desired state. For example, a Deployment controller may create a Pod through the API, after which the scheduler assigns it to a node. Knowing which component owns a step narrows incident response and prevents changing the wrong component.

### Controller credentials are security boundaries

Controllers need API permissions to observe and change the objects within their responsibility. In a self-managed cluster, the controller manager can be configured to use individual service account credentials for controllers. This supports a narrower identity per controller than one shared credential. The `--use-service-account-credentials` setting is a configuration choice that operators should evaluate against their Kubernetes version, deployment model, and supported guidance. Do not toggle a control-plane flag during an incident without understanding the expected credentials and bindings.

Least privilege matters because a controller credential is a machine identity with continuing access. If one controller is compromised or misconfigured, broader permissions increase potential impact. Review the effective roles and bindings associated with controller identities. Avoid manually granting additional permissions as a shortcut for a reconciliation error. Find the specific denied API operation, identify the responsible controller, and determine whether the missing permission is expected for that component. Use version-matched deployment documentation when changing built-in component permissions.

### Availability and leader election

Clusters with multiple controller manager instances can use leader election so that one instance actively runs the relevant control loops while others are ready to take over. The `--leader-elect` option controls this behavior for the component. This coordination helps avoid multiple active instances performing conflicting work. It does not make a cluster immune to failure: the active instance can be unhealthy, API connectivity can be impaired, and incorrect lease permissions or time settings can disrupt leadership.

When diagnosing a control-loop delay, distinguish a process outage from an election or permission problem. Check component health and logs through the platform's supported observability path. In a managed service, these details may be exposed through provider events or control-plane logs rather than host access. In a self-managed installation, inspect the deployed static Pod or service configuration, then review logs and recent changes. Do not assume that restarting the manager repairs an invalid service account, a broken API connection, or an incorrect controller flag.

### Controllers are not interchangeable with operators

The controller manager bundles Kubernetes core control loops. An operator is typically an application-specific controller that extends Kubernetes to manage a particular application or service. Both patterns reconcile desired state by using the API, but their installation, permissions, upgrade lifecycle, and security ownership differ. A third-party controller may add custom resource definitions and require expanded access. Review its source, release process, RBAC, network needs, and upgrade plan before installing it.

Controllers may act on high-impact resources. The node controller tracks node conditions, while service account and namespace controllers maintain related objects. A defect in a privileged controller can have a larger blast radius than a defect in a normal application Pod. Protect control-plane hosts, component manifests, certificates, and service account credentials. Limit who can modify the configuration and validate changes through a controlled maintenance process.

| Component or pattern | Main responsibility | Security review emphasis |
|---|---|---|
| API server | Serve and validate Kubernetes API requests | Identity, authorization, admission, endpoint protection, audit |
| Controller manager | Run core loops that reconcile objects | Component credentials, flags, logs, deployment integrity |
| Scheduler | Assign eligible unscheduled Pods to nodes | Scheduling constraints, component identity, control-plane health |
| Application operator | Reconcile an application-specific API | Provenance, custom RBAC, upgrades, custom resource scope |

## How it works in practice

For the Job cleanup and node incident, start with symptoms and ownership. Inspect the Job's status, its owner references, and relevant events. Check whether the expected cleanup policy is present, whether the Job is complete, and whether API writes are being denied. Avoid deleting completed Jobs as the first action if the policy is meant to preserve them for a defined period. For pending Pods, inspect scheduling events separately because the scheduler, not the controller manager, chooses a node.

In a self-managed cluster, check the controller manager process state, recent logs, and the deployed arguments using the platform's controlled access method. Look for API connectivity errors, authentication failures, authorization denials, leader election changes, and controller-specific errors. Confirm that the running configuration matches the reviewed deployment configuration. A configuration file on disk does not prove that the process loaded it. In a hosted cluster, use the provider's control-plane health, event, and audit interfaces instead of attempting unsupported host access.

If the logs show a forbidden response, capture the exact username or service account, verb, resource, API group, namespace, and request time. Correlate that event with audit records and the controller responsible for the operation. Compare the identity's current bindings with the cluster's version-specific baseline. If permissions were changed recently, identify the change owner and scope. Restore the documented binding or roll back the incorrect change through the approved process. Do not add a wildcard ClusterRole rule simply to silence the error.

For a self-managed highly available control plane, verify that controller manager instances use the documented leader election settings. Confirm only expected instances participate and that lease updates succeed. If leadership is flapping, inspect API latency, network reachability, clock synchronization, and recent certificates or configuration changes. Do not force leadership by deleting coordination objects unless the supported recovery procedure explicitly requires it. A lease is coordination state, and an uninformed deletion can prolong instability.

:::predict Controller manager case: A controller repeatedly attempts to reconcile an object, but events show its API request is forbidden. Which investigation separates a controller defect from an authorization problem?

Check the controller manager’s configured identity and the exact forbidden API operation against its intended role. A forbidden response means the API server received and evaluated the request; it is different from a failed connection or an object that cannot be reconciled for a resource reason. Compare the role rules with the controller’s documented responsibility and the affected resource scope. Restore only missing authorized permissions, then observe whether reconciliation succeeds. Do not grant cluster-admin as a diagnostic shortcut.
:::

:::warning Common pitfalls
- **Blaming the controller manager for every pending Pod.** The scheduler places Pods on nodes. Use events to identify the component reporting the failure.
- **Treating reconciliation as approval.** Controllers implement object state. Protect object write paths with RBAC and admission policy.
- **Granting broad permissions after a forbidden error.** Record the denied verb and resource, then verify the component's expected permission set.
- **Confusing a core controller with an application operator.** Review third-party code, custom resources, RBAC, and lifecycle independently.
- **Assuming multiple manager processes should all be active.** Confirm leader election and the supported high-availability design.
- **Restarting before collecting evidence.** Preserve logs, events, audit records, and recent configuration before changing a control-plane process.
:::

:::exam-lens Exam focus
- Describe the controller manager as the process that runs core control loops.
- Explain reconciliation as repeated comparison between observed and desired object state.
- Distinguish controller manager work from API server and scheduler responsibilities.
- Identify service account credentials, RBAC, component flags, and deployment integrity as security concerns.
- Explain why leader election supports high availability without eliminating failure modes.
:::

## Summary

- Controllers use the API to reconcile objects toward their desired state.
- The controller manager hosts core controllers, each responsible for different resources and actions.
- Controller identities should have only their intended permissions, and denied requests need diagnosis before policy changes.
- Leader election coordinates active instances but depends on healthy API access and correct configuration.
- Operators add application-specific control loops and require their own provenance and privilege review.
