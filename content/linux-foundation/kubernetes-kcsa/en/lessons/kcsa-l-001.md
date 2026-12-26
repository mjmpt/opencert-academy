---
id: kcsa-l-001
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-1.1
lang: en
title: Apply the four Cs as a layered security model
summary: Trace a workload risk across cloud, cluster, container, and code controls,
  then assign each control to the layer that can enforce it.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist (Kubernetes)
  checked: '2026-12-13'
  expect:
  - access from pods to the cloud metadata api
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
A regional retailer is preparing a Kubernetes service for online orders. A review finds a public control-plane endpoint, an old base image, an application dependency with a known flaw, and a container that runs as root. The operations lead needs a way to sort findings by where they arise and assign owners without assuming that one platform setting solves every problem.
:::

## What you need to know

### Four connected layers

The four Cs are Cloud, Cluster, Container, and Code. They describe a way to organize security work across the environment. They are layers of responsibility, not four Kubernetes objects and not a maturity ranking. A weakness in one layer can expose another. For example, a vulnerable application running in a container may be reachable because a cluster service is exposed, while weak cloud identity could let an attacker alter the cluster itself.

Cloud means the underlying provider or facility that supplies compute, network, storage, and managed control-plane services. The exact division of responsibility depends on whether the cluster is managed or self-managed. A cloud provider may operate physical hosts and a managed control plane, while the customer still chooses network exposure, identity bindings, workload permissions, and data handling. Do not treat the provider's security controls as proof that a customer's configuration is safe.

Cluster covers Kubernetes components and configuration. It includes the API server, control-plane access, node configuration, authentication and authorization, admission policy, network boundaries, and audit visibility. A cluster setting can constrain what workloads request, but it does not repair vulnerable application code. Likewise, a secure image does not compensate for an unauthenticated API endpoint.

Container covers the packaged runtime environment and the process isolation settings around it. Relevant decisions include the image contents, user identity, Linux capabilities, filesystem access, privilege escalation, seccomp profile, and resource boundaries. A container shares the host kernel, so it is not equivalent to a separate virtual machine. Kubernetes security contexts express process and filesystem controls, while the runtime and host enforce them.

Code covers application logic, dependencies, build inputs, and the way the application handles requests and data. A code review and dependency update can remove an unsafe operation or vulnerable library. Those controls do not establish whether the cluster API is restricted or whether the process has excessive Linux capabilities. Owners need to connect software delivery controls with runtime controls.

### Map a finding to the enforcing layer

The useful question is not only where a symptom appears. Ask which component can enforce the control and who owns its configuration. A load balancer may be provided by the cloud, configured by a Kubernetes service, and reached by application code. Several layers participate, so record both the primary control owner and the dependencies.

The layers also form a defense chain. Restricting cloud network access reduces exposure. Cluster authentication and authorization control API operations. Admission rules prevent selected unsafe workload configurations. Container settings reduce process privilege. Code and dependency review lower the chance that an attacker can trigger a flaw. Logging across these points helps reconstruct an event. No single layer replaces the others.

### Shared responsibility and boundaries

In a managed Kubernetes service, the provider may maintain control-plane hosts or upgrades. The customer remains responsible for the parts exposed through the service configuration and for workloads deployed into it. Read the service's responsibility documentation because the boundary varies by product and feature. In a self-managed environment, the operator typically owns more infrastructure and component maintenance. A team should write down its actual boundary rather than rely on labels such as managed or private.

Cloud security includes identity, network segmentation, host and storage configuration, and provider account protection. Cluster security includes Kubernetes API policy and node settings. The two meet at identities, network paths, and infrastructure integrations. For example, a cloud identity mapped to a Kubernetes subject may grant API permissions. Review both sides when a role binding or provider identity changes.

## How it works in practice

The retailer's team opens four remediation tickets and a cross-layer verification task. They classify each finding by the enforcement point, then check whether the classification misses a dependency.

| Finding | Primary layer | Example owner action | Cross-layer check |
|---|---|---|---|
| Public control-plane endpoint | Cloud and cluster | Restrict reachable networks and review API access policy | Confirm approved administrators can still reach it |
| Old base image | Container | Rebuild from a maintained image and scan the result | Verify deployment references the rebuilt digest |
| Vulnerable application dependency | Code | Update the dependency and run tests | Ensure the shipped image contains the fixed build |
| Process runs as root | Container | Set a non-root identity where the application supports it | Confirm cluster policy permits and enforces the setting |

The team starts by identifying the managed service boundary. It checks the provider's control-plane access configuration, then reviews Kubernetes authentication and role bindings. These are related checks, but they answer different questions: network reachability determines who can connect, while API authorization determines what an authenticated identity can do.

Next, the team inspects the Deployment and its image reference. A mutable tag can point to different content over time. The release pipeline records the built image digest so that operators can identify the exact artifact. The container security review checks whether the process needs root, writable root filesystems, or extra capabilities. Changes are tested in a staging namespace because an application may depend on a filesystem path or port behavior that the new restrictions affect.

A minimal example of a workload process identity is:

```yaml
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
  containers:
  - name: orders
    image: registry.example.invalid/orders@sha256:REPLACE_WITH_VERIFIED_DIGEST
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
```

This fragment illustrates container-level intent. It is not a complete security policy. The team must confirm the image supports the selected user, validate the manifest against its cluster policy, and test the application. The placeholder digest is deliberately not deployable. Image provenance and registry permissions remain separate supply-chain controls.

Finally, developers update the vulnerable dependency, run automated tests, and produce a new artifact. Operations verifies the running Pod uses that artifact and the expected security context. The security team records whether the control-plane restriction, cluster permissions, workload settings, and application fix are all effective. A ticket is closed only when its enforcement point and the end-to-end result have evidence.

### A practical ownership rule

Assign each corrective action to the team that configures the control, not simply the team that discovered the symptom. The cloud platform team may restrict an endpoint. The Kubernetes team may tighten an API role. The application team may fix unsafe parsing. A shared review prevents a gap between teams, especially where provider identities and Kubernetes permissions connect.

:::predict Four Cs incident: A deployment is accepted, but a newly introduced privileged Pod can write a host path and reaches an API credential. Which first response best addresses the evidence without treating a successful admission as proof of safety?

The team should contain the affected workload through its approved incident process, then inspect the admission policy and Pod security context, hostPath mount, and service account access as separate control failures. The request being accepted shows only that admission permitted it. It does not show that configuration and runtime controls are adequate. Restore a compliant workload definition, reduce unnecessary identity access, and verify the replacement Pod has no host write path. Record which control failed at each layer so a later image or policy change does not conceal the remaining exposure.
:::

:::warning Common pitfalls
- **Treating the four Cs as isolated silos.** Record dependencies because a cloud identity, cluster role, and workload may form one access path.
- **Assuming a managed service secures customer workloads.** Verify the provider's documented boundary and inspect customer-controlled settings.
- **Calling an image scan a code review.** Scanning can identify known package issues, but application logic still needs review and testing.
- **Treating a container as a virtual machine.** Containers share the host kernel, so limit process privilege and host access.
- **Closing a ticket after changing a manifest.** Confirm admission accepted the setting and the running workload has the intended configuration.
:::

:::exam-lens Exam focus
- Name Cloud, Cluster, Container, and Code and distinguish their security concerns.
- Map a control to the layer that enforces it while noticing cross-layer dependencies.
- Explain why provider responsibility does not remove customer configuration duties.
- Select layered controls instead of relying on one preventive measure.
:::

## Summary

- The four Cs organize cloud native security work by responsibility and enforcement point.
- Cloud, cluster, container, and code controls address different failure modes.
- Managed service boundaries must be checked for the specific service and feature.
- Cross-layer paths such as cloud identity to Kubernetes authorization need joint review.
- Verify the live workload and application behavior after changing security controls.
