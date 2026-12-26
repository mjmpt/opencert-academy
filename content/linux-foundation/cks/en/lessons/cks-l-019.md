---
id: cks-l-019
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.1
lang: en
title: Build a smaller, supportable Kubernetes node image
summary: Reduce host attack surface by selecting a maintained node image, removing unneeded services,
  and preserving the components Kubernetes requires.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/nodes/
  title: Kubernetes node components
  checked: '2026-12-13'
  expect:
  - Each node is managed by the control plane and contains the services necessary to run Pods
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist
  checked: '2026-12-13'
  expect:
  - node isolation
  - sensitive applications are running isolated on nodes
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
A regional health provider is replacing a fleet of worker nodes after an audit finds old troubleshooting tools and a remote administration daemon enabled on every host. The platform team needs to reduce unnecessary software without breaking node registration, container startup, storage, or incident response. It chooses a supported base image and records the packages and services required by its Kubernetes distribution.
:::

## What you need to know

### A node is a host with a defined workload

A Kubernetes node can be a physical or virtual machine. Kubernetes places Pods on nodes, and the node runs services needed to keep those Pods operating. The standard node components include the kubelet and a container runtime. Some clusters also run kube-proxy on each node. A CNI implementation, storage drivers, cloud integration, monitoring agents, and security agents may add further host requirements. The cluster design and distribution determine the complete list.

This matters when reducing the operating system footprint. The goal is not to delete everything outside the kubelet. The goal is to identify software that is required for the node's documented role, remove services that are not required, and keep the remaining host maintainable. A node image with fewer packages can still be insecure if it lacks timely security updates or if administrators cannot observe and repair it.

Start with an inventory. Record packages, enabled services, listening sockets, scheduled jobs, local accounts, kernel modules, and writable paths. Compare the inventory with the approved node design. Attribute each item to a workload or operational owner. If a service has no owner and no documented purpose, test its removal in a representative staging pool before changing production.

### Smaller images reduce exposure, but do not replace maintenance

Every installed package can introduce code, configuration, and update work. A service that listens on a management or application interface can expose an additional route into a node. Removing a package may remove its daemon and dependencies, but package deletion can also remove a library that another required component uses. Test the resulting image rather than treating a package count as a security score.

Use a maintained operating system image with a defined patch process. A minimal image that is abandoned can accumulate vulnerable kernel and userspace components. Establish who publishes the image, how security updates are delivered, how quickly nodes receive them, and what rollback image is available. Pin the image version or digest in the build process so a rebuild is reproducible. Schedule rebuilds from an approved updated base rather than applying undocumented changes by hand to long-lived nodes.

Minimal does not mean unobservable. Keep the approved mechanisms for node health, audit collection, time synchronization, certificate renewal, and secure remote administration. A stripped host that cannot report failures or be patched safely creates operational risk. Keep administrative access restricted and logged. Avoid leaving general purpose shells, compilers, packet capture utilities, or package managers available to every account when they are not needed for the role. If support staff need diagnostic tools, make their use controlled and auditable.

### Separate node roles where sensitivity differs

A node pool should have a defined purpose. A general worker pool, an infrastructure pool, and a sensitive workload pool may need different packages and controls. The Kubernetes security checklist recommends isolating workloads according to sensitivity, because isolation reduces the opportunity for a container breakout to reach more sensitive applications. Host minimization supports that design, but it does not itself enforce scheduling separation. Taints, labels, admission controls, runtime choices, and network policy may also be needed.

Do not treat labels as a security boundary by themselves. A label helps express placement intent, but permissions and admission policy determine who can change the label or create a workload that selects it. If two workload tiers must not share a node, apply an enforceable placement policy and test it with a workload that attempts to land on the wrong pool.

## How it works in practice

The health provider creates a build checklist for its worker image. First, it captures a baseline from a staging node and checks the distribution's package inventory and service manager. On a systemd host, operators can inspect enabled units with `systemctl list-unit-files --state=enabled` and active listeners with `ss -lntup`. These commands are diagnostic examples, not a universal hardening recipe; distributions can differ in package names and service units.

The team maps each enabled service to a need. It keeps the kubelet, the selected CRI runtime, the CNI agent, the storage plugin required by the pool, node telemetry, time synchronization, and the approved access path. It disables an unused web server and removes a legacy remote administration package only after confirming that the supported access path works. It also checks startup ordering and service dependencies. A unit that appears unrelated may be required by a vendor agent or a mount setup.

The image pipeline then builds a candidate node image from a specific supported release. It applies the vendor's current security updates, installs only approved packages, sets service defaults, and records the build identifier. The team compares package and service inventories against the approved baseline. Exceptions require an owner, reason, and expiry or review date. The pipeline rejects a new listener that has no documented owner. It does not reject a package merely because its name is unfamiliar; a platform engineer must determine its role.

Before rollout, the team boots several candidate nodes in a nonproduction pool. It checks `kubectl get nodes` for registration and readiness, then schedules representative workloads. It verifies DNS, service routing, persistent storage, log shipping, metrics, and node replacement. It tests a reboot and a node image rollback. A successful boot alone is insufficient: a missing storage helper may only become visible when a stateful workload mounts a volume.

For production, the rollout is staged across failure domains. The team marks one node unschedulable, moves eligible workloads according to its maintenance plan, replaces that node, and observes the replacement before continuing. Kubernetes node maintenance commands do not update the operating system image automatically. Image replacement is an infrastructure operation that must preserve the node's identity and cluster lifecycle rules. Coordinate node object removal and re-registration when the platform's replacement procedure requires it.

| Review area | Evidence to record | Decision |
| --- | --- | --- |
| Base image | Publisher, release, update channel, build identifier | Is the image supported and patchable? |
| Packages | Approved inventory and change between builds | Does every package support the node role? |
| Services | Enabled units, listeners, owner and purpose | Can an unnecessary daemon be removed safely? |
| Operations | Patch, access, logging and rollback procedures | Can the team maintain the reduced image? |
| Cluster behavior | Ready status and workload checks in staging | Does the node still perform its assigned role? |

:::warning Common pitfalls
- **Removing a service before checking node integrations.** Map each daemon to the network, storage, monitoring, and security agents used by that pool.
- **Treating a minimal image as a secure image.** Keep a tested patch cadence and a supported rollback image.
- **Applying an image change to every node at once.** Replace a small pool first and check capacity, readiness, and workload health.
- **Removing recovery access during hardening.** Verify the approved and logged administration path before disabling a daemon.
:::

:::exam-lens Exam focus
- Connect host footprint reduction to removal of unnecessary software and services while preserving the node's operational requirements.
- Recognize the kubelet and container runtime as core node components, with other components depending on the cluster design.
- Distinguish a smaller host image from a complete security control. Updates, access management, monitoring, and workload isolation remain necessary.
- Evaluate a proposed package removal by its function and test evidence, not by whether the package sounds optional.
- Treat Kubernetes placement controls and host image composition as complementary parts of a node security design.
:::

:::predict A candidate worker image removes an old administration daemon and also removes a library required by the storage agent. The node registers Ready, but a test volume mount fails. What should the image team conclude?
Treat the storage failure as a failed candidate despite Ready status. Restore or add the documented dependency, rebuild, and repeat volume, networking, logging, and rollback checks in staging. The daemon removal may be appropriate, but package dependency evidence shows the image change also removed a required component.
:::

```oca-lab
{
  "id": "cks-l-019-admin-branch",
  "type": "branch",
  "title": "Review a Kubernetes node image candidate",
  "prompt": "Use the supplied administrative evidence to select a scoped, supportable decision.",
  "start": "dependency",
  "nodes": {
    "dependency": {
      "prompt": "The candidate is Ready, but a test volume mount fails after removal of a library bundled with an unused daemon. What is the decision?",
      "choices": [
        {
          "label": "Promote the image because the daemon is gone and the node is Ready.",
          "verdict": "avoid",
          "outcome": "A required workload path is broken",
          "explain": "The failed volume test outweighs the reduced package count."
        },
        {
          "label": "Reject the candidate, restore the required dependency in the image build, then repeat storage and role checks in staging.",
          "next": "release",
          "verdict": "best",
          "outcome": "The documented node role is preserved",
          "explain": "The failed mount is direct evidence of a required dependency. Ready status does not cover storage behavior."
        }
      ]
    },
    "release": {
      "prompt": "A rebuilt candidate passes workload and storage checks. What is needed before fleet rollout?",
      "choices": [
        {
          "label": "Record build ID, package differences, service inventory, test results, and rollback image, then start with a small canary pool.",
          "verdict": "best",
          "outcome": "The change is bounded and repeatable",
          "explain": "The evidence links the image to its role checks and preserves a recovery path."
        },
        {
          "label": "Delete the prior image immediately to prevent rollback.",
          "verdict": "avoid",
          "outcome": "Recovery is removed",
          "explain": "Keep the supported prior image until the rollout is accepted under the platform process."
        }
      ]
    }
  }
}
```

## Summary

- Define a node role before building or pruning its operating system image.
- Inventory packages, services, listeners, accounts, and dependencies against that role.
- Remove software only after testing that required cluster and operational functions remain available.
- Use supported, reproducible images and a clear security update process.
- Preserve approved logging, monitoring, patching, and administrative access mechanisms.
- Use enforceable cluster placement controls when workloads have different sensitivity levels.

## Sources

- [Nodes](https://kubernetes.io/docs/concepts/architecture/nodes/), checked 2026-12-13. Defines node purpose and core components.
- [Security Checklist](https://kubernetes.io/docs/concepts/security/security-checklist/), checked 2026-12-13. Discusses workload isolation by sensitivity.
