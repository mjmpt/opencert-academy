---
id: cks-l-020
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.1
lang: en
title: Audit node services before and after hardening
summary: Use a repeatable host review to find unnecessary exposure and prove that operating system changes
  preserve Kubernetes node health.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/node/kubelet-files/
  title: Local Files And Paths Used By The Kubelet
  checked: '2026-12-13'
  expect:
  - The kubelet is mostly a stateless process running on a Kubernetes node
  - Certificates and private keys are typically located at
- url: https://kubernetes.io/docs/concepts/architecture/nodes/
  title: Nodes
  checked: '2026-12-13'
  expect:
  - Marking a node as unschedulable prevents the scheduler from placing new pods
  - eligible to run a Pod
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
A logistics company has inconsistent worker images after years of emergency fixes. During a quarterly review, one node has an obsolete file-sharing daemon listening on an internal interface, while another lacks the expected log forwarder. The security engineer needs a controlled audit and change procedure that reduces host exposure while keeping the cluster observable and recoverable.
:::

## What you need to know

### Build an evidence-based host baseline

Hardening begins with knowing what is running. A baseline should identify the operating system release, kernel, installed packages, enabled services, active processes, listening sockets, local users, privileged groups, scheduled tasks, and relevant mount options. Include the node role and image build identifier so two machines can be compared meaningfully. A list without context is difficult to interpret: a listener may belong to a required storage service on one pool and be unexpected on another.

Use approved host management and inventory tools. Commands such as `systemctl --type=service --state=running`, `ss -lntup`, and the distribution's package query provide snapshots on common Linux systems. These commands do not establish that a node is secure. They only show some current state. Daemons can start later, socket activation can expose a service that is not currently running, and network policy or host firewalls can alter reachability. Pair local evidence with the service definition and the network design.

The Kubernetes documentation describes node components and the kubelet's relationship to the control plane and runtime. It also documents host paths used by kubelet, including configuration, certificates, static Pod manifests, and runtime sockets. Treat these paths as sensitive operational assets. A host audit should verify that permissions and ownership match the distribution's supported configuration. Avoid changing these paths based on a generic checklist without understanding how the cluster is installed.

### Distinguish a service from its exposure

An installed package does not always run a service, and a running process does not always listen on a network port. Conversely, a daemon may be reachable through a socket-activated unit, a local proxy, or a firewall rule that an abbreviated process list misses. Record both service state and network exposure. Ask what address and port are bound, which interfaces can reach them, what authentication is used, and whether the service is necessary for the node's assigned role.

A secure design removes unnecessary services at their source where possible. If a service is required, restrict its interface and callers, keep it updated, and monitor it. A firewall rule can reduce reachability but does not make an obsolete daemon useful or maintained. A package removal can reduce code and configuration, but it should follow dependency analysis and a tested recovery plan.

Review accounts and access paths with the same discipline. Identify interactive accounts, authorized keys, privileged groups, and the mechanism used for emergency access. Remove stale access through the organization's identity and change process. Do not remove the only documented recovery mechanism during a host-hardening change. Ensure administrative access is limited and logged, and confirm that automation does not rely on an undocumented local account.

### Protect Kubernetes node state while changing the host

The kubelet uses local configuration and certificates to communicate with the control plane and interacts with the container runtime. A hardening change that alters file permissions, service units, kernel behavior, DNS configuration, or runtime sockets can prevent a node from registering or running Pods. The fact that a service appears unrelated does not prove that the node does not depend on it.

Plan changes as controlled host maintenance. First validate the change on an image build or a staging node. In production, coordinate workload movement, node health, disruption budgets, storage detach behavior, and capacity. Kubernetes can mark a node unschedulable so the scheduler does not place new Pods there, but this alone does not move existing Pods. Drain and replacement behavior depends on workload controllers and cluster conditions. Follow the platform's approved maintenance process rather than assuming a single command makes the host safe to modify.

After the change, gather the same evidence as before. Compare the inventory and investigate new services, listeners, packages, accounts, or unexpected differences. Confirm that the kubelet is healthy, the node is Ready, and expected agents report in. Exercise representative workloads, including networking and storage paths. Test that logs reach their destination and that the on-call team can access the host through the approved method. A node that is Ready but has lost audit forwarding is not an acceptable hardened result.

## How it works in practice

The logistics team uses a review record for each node pool. It first captures the approved baseline from a disposable node built by the current image pipeline. The platform owner documents the required components: kubelet, runtime, network plugin, storage integration for that pool, log collection, metrics, time service, and managed access. It then compares each production node against that reference. A difference creates a ticket with the node, observed state, expected state, owner, impact, and proposed action.

An operator finds a legacy file-sharing service on a worker pool that has no file-sharing requirement. They check its systemd unit, package ownership, dependent units, active sockets, and firewall rules. They verify with the application and storage owners that no workload mounts a host share. In a staging node, they remove the service package through the supported image build, restart the node, and run workload checks. If an application fails, the team restores the previous image and investigates before a production rollout.

The approved production change replaces one node at a time. The operator checks capacity and workload placement, marks the node unschedulable, and follows the cluster's documented drain procedure. They apply the new image using the provider's node replacement method. The team verifies that the replacement registers under the expected identity, reports Ready, and has the expected labels and taints. They then test application traffic, DNS, storage, log forwarding, metrics, and remote administration. Only after these checks pass does the change proceed to the next node.

A useful before-and-after record contains both raw results and interpretation. A new listening socket should be traced to its process and owner. A missing service should be checked against the node role. A package update should be matched to the image build and patch record. This review catches accidental changes while avoiding automatic rollback of intentional improvements. Baseline comparison is a signal for human review, not a substitute for understanding system behavior.

| Check | Before change | After change |
| --- | --- | --- |
| Node role and image | Confirm pool and build identifier | Confirm intended replacement image |
| Services and sockets | Record owner, purpose, and exposure | Explain each removal or addition |
| Kubernetes health | Record node readiness and agent status | Verify registration, readiness, and agents |
| Workload behavior | Select representative network and storage tests | Repeat the same tests and compare results |
| Operations | Confirm access, logs, patching, rollback | Confirm each path still works |

:::warning Common pitfalls
- **Comparing hosts without recording their roles.** Separate expected differences by node pool and workload purpose.
- **Using process listings as a complete exposure audit.** Check enabled units, socket activation, bound addresses, firewall policy, and service ownership.
- **Changing kubelet files from a generic checklist.** Confirm the distribution-specific paths, ownership, and permissions first.
- **Assuming Ready proves the node is fully operational.** Also test representative traffic, storage, logs, metrics, and managed access.
- **Rolling out before staging validation.** Test the image and rollback path on a representative node before production replacement.
:::

:::exam-lens Exam focus
- Select an inventory and review process that identifies unnecessary services in the context of a node's role.
- Recognize that removing a daemon is different from restricting its network reachability, and evaluate both the need and the exposure.
- Preserve kubelet, runtime, certificates, configuration, and required host integrations while reducing the footprint.
- Use a staged change, before-and-after evidence, and workload validation to detect operational regressions.
- Remember that marking a node unschedulable blocks new scheduling but does not itself evict existing Pods.
:::

:::predict After a host hardening change, the node is Ready and its listening-port count fell from six to three, but the expected log forwarder is absent and audit events stop arriving. Is the change acceptable?
No. Compare the before and after service evidence against the role baseline, restore or repair the approved log forwarder, and verify event delivery as well as node health. A lower listener count and Ready condition do not establish that required monitoring remains functional.
:::

## Summary

- Compare each host with a role-specific, versioned baseline.
- Correlate processes and listeners with service units, packages, dependencies, and network rules.
- Remove unneeded host software through a tested image or maintenance process.
- Preserve kubelet state, runtime connectivity, and required operational agents.
- Validate node readiness, representative workloads, logging, metrics, access, and rollback after changes.
- Treat unexpected baseline differences as findings to investigate, not automatic proof of compromise.

## Sources

- [Local Files And Paths Used By The Kubelet](https://kubernetes.io/docs/reference/node/kubelet-files/), checked 2026-12-13. Describes kubelet configuration, certificates, manifests, and runtime endpoints.
- [Nodes](https://kubernetes.io/docs/concepts/architecture/nodes/), checked 2026-12-13. Describes node health, readiness, and unschedulable behavior.
