---
id: kcsa-l-002
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-1.2
lang: en
title: Secure the cloud provider and infrastructure boundary
summary: Review provider identity, network exposure, metadata access, nodes, and managed control-plane responsibilities
  as one infrastructure boundary.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist (Kubernetes)
  checked: '2026-12-13'
  expect:
  - access from pods to the cloud metadata api
- url: https://kubernetes.io/docs/concepts/architecture/cloud-controller/
  title: Cloud Controller Manager (Kubernetes)
  checked: '2026-12-13'
  expect:
  - separates out the components that interact with that cloud platform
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
A media company runs a managed Kubernetes cluster in a public cloud. A security assessment finds that a test node has a public address, a Pod can reach the instance metadata endpoint, and an unused cloud role remains attached to the worker identity. The platform team must reduce infrastructure exposure while preserving the provider integrations that create load balancers and attach volumes.
:::

## What you need to know

### Provider and customer responsibilities

Cloud provider and infrastructure security covers the facilities and services that host a cluster, along with the customer's configuration of those services. The provider may operate physical hardware and some managed control-plane components. The customer usually configures identity, network reachability, workload permissions, data placement, and workload behavior. The exact boundary depends on the service and its options. Verify it from the provider's current documentation instead of assuming that managed means fully secured.

A self-managed cluster shifts more work to the operator. The operator may need to provision hosts, protect the control plane, maintain operating systems, configure network paths, and apply updates. A managed control plane can reduce this operational burden, but it does not eliminate the need to protect worker nodes, API access, cloud credentials, and application data.

### Identity and cloud integrations

Kubernetes components may call cloud APIs to manage load balancers, routes, or storage. The cloud controller manager separates cloud-specific control logic from core Kubernetes components. That separation does not make the integration harmless. The credentials or identity used by the controller should have only the permissions needed for its function, and operators should know which component receives them.

Workloads also need cloud access in some designs. Prefer an identity mechanism scoped to a workload or service account where the provider supports it. Avoid placing broad long-lived cloud credentials in an image, environment variable, or shared node role. A compromised Pod that can obtain node credentials may gain authority beyond the namespace. Review the identity path from the Pod through Kubernetes configuration to the cloud provider's authorization decision.

Metadata endpoints deserve special attention. Some cloud platforms expose instance metadata to software running on a virtual machine. If a Pod can reach such an endpoint and retrieve a node credential, a workload compromise can become a cloud account incident. Restrict or block access when it is not required, and use provider-supported workload identity where applicable. Network reachability controls should be tested from the actual Pod network, since node-level assumptions may not match the CNI behavior.

### Network and host controls

Infrastructure review includes control-plane endpoints, worker node addresses, firewall or security group rules, routing, and load balancers. Public exposure should be intentional and limited to the required protocol and source ranges. A private endpoint is not authorization by itself. Administrators still need authenticated access and appropriate Kubernetes permissions.

Workers are part of the trust boundary. Keep the operating system and runtime maintained, restrict administrative access, and avoid using nodes as general-purpose servers. If a workload can escape its intended container boundary, node controls affect the blast radius. Do not mount sensitive host paths or expose the container runtime socket to ordinary application workloads.

Cloud storage also needs an owner and access policy. Persistent volume encryption, snapshot permissions, backup retention, and deletion behavior may involve provider-level controls outside Kubernetes manifests. Kubernetes access to a PersistentVolumeClaim does not fully describe who can read a cloud snapshot or storage service directly. Check both the cluster object and the underlying provider resource.

## How it works in practice

The media company starts with a boundary map. It lists provider-managed control-plane functions, customer-managed workers, network components, cloud identities, and storage. For each item, it names the owner and evidence source. A blank owner is treated as an unresolved operational risk, not as evidence that the provider owns it.

| Infrastructure area | Questions for the review | Defensive control |
|---|---|---|
| API endpoint | Which networks can connect, and which identities may authenticate? | Limit network paths, then retain authentication and authorization |
| Worker identity | Which cloud APIs can a node or controller call? | Remove unused permissions and scope identities by component |
| Metadata service | Can a workload retrieve node credentials or metadata? | Block unnecessary Pod access and use scoped workload identity |
| Worker nodes | Who patches the OS and runtime, and who can administer hosts? | Patch on a defined schedule and restrict administrative paths |
| Persistent storage | Who can read volumes, snapshots, and backups? | Apply provider access controls and verify encryption and retention |

The team first checks its provider configuration for the worker subnet and control-plane endpoint. It removes the test node's public address and narrows administrative ingress to an approved management path. It then verifies that legitimate API clients can connect. Network restrictions reduce exposure, but the team separately audits Kubernetes users, groups, and role bindings because a reachable endpoint still requires sound access control.

Next, the team determines why the cloud controller needs its role. It compares current permissions with the features the cluster uses, then removes actions unrelated to those features. This change is staged because an overly narrow role can prevent a load balancer or volume operation. The team observes controller events and provider audit records after rollout. It keeps a documented rollback path that restores only the known required permissions.

For metadata access, the platform team tests from a disposable Pod in the affected node pool. It checks whether the metadata address is reachable and whether the provider returns identity credentials. It applies the provider's recommended metadata protections or network policy controls and repeats the test. A denial from one test Pod is not enough if host networking, privileged workloads, or another node pool uses a different path. The team records what access is intentionally allowed and why.

Finally, storage owners inspect the underlying provider resources. They confirm that snapshots are not publicly shared, that backup access is limited, and that restoration can be performed by the intended recovery role. A Kubernetes claim can be deleted while a snapshot remains, or a cloud administrator may access data outside the cluster's RBAC controls. The review therefore covers the resource lifecycle on both sides of the integration.

### Operational evidence

A useful evidence record includes the service boundary document, network rule review, identity policy diff, metadata reachability test, node patch state, storage access review, and a named owner for each. Record the date and cluster or account scope. A generic screenshot without scope does not show which production environment was checked. Repeat the review after changes to provider integrations, node pools, endpoint exposure, or workload identity configuration.

Avoid turning every infrastructure decision into a one-time checklist. Cloud accounts and Kubernetes clusters change continuously. Infrastructure as code and policy review can make approved network and identity boundaries repeatable. Monitoring should alert on unexpected public endpoints, broad role changes, and new access paths where the provider exposes those events. Alerts need an owner and a response procedure.

```oca-lab
{
  "id": "kubernetes-kcsa-002-case-branch",
  "type": "branch",
  "title": "Cloud infrastructure boundary",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "A test Pod can reach metadata and the node role includes unrelated permissions. What is the best first control?",
      "choices": [
        {
          "label": "Restrict metadata access from the workload network and verify the provider supported control from the test Pod.",
          "outcome": "The workload loses the unnecessary metadata path.",
          "verdict": "best",
          "explain": "Test the provider control from the affected workload network and verify that approved infrastructure functions still operate.",
          "next": "step2"
        },
        {
          "label": "Remove every cloud permission from the node role before mapping controller dependencies.",
          "outcome": "The controller may lose required permissions.",
          "verdict": "avoid",
          "explain": "Removing the entire role changes existing controller dependencies before they have been identified."
        }
      ]
    },
    "step2": {
      "prompt": "After the metadata denial is confirmed, how should the team narrow the role?",
      "choices": [
        {
          "label": "Keep the role unchanged because network denial removes every identity risk.",
          "outcome": "The unused cloud privileges remain.",
          "verdict": "avoid",
          "explain": "A network restriction on one path cannot remove permissions granted to an identity."
        },
        {
          "label": "Map controller operations, remove unrelated actions in a staged change, then review provider audit evidence.",
          "outcome": "The role retains only the verified operations.",
          "verdict": "best",
          "explain": "A staged policy change lets the operator compare observed controller activity with the intended permissions."
        }
      ]
    }
  }
}
```

:::predict Cloud boundary case: A test Pod on a publicly addressed worker can reach metadata, while the worker role has permissions unrelated to cluster storage and load balancing. Which finding should the team resolve first, and what evidence must it preserve?

Treat the metadata path as the urgent workload-to-cloud credential exposure, and restrict it using the provider-supported protection for the actual Pod network. Preserve a before and after reachability result from that Pod context. In parallel, remove unrelated role permissions only after mapping the cloud controller operations that need them and observing provider audit records after a staged change. The public node address is a separate exposure to close by narrowing ingress. A single “node is private” result would not prove the Pod cannot reach metadata or that the role is least privilege.
:::

:::warning Common pitfalls
- **Assuming the provider owns every layer in a managed cluster.** Confirm the service boundary and name the customer-controlled settings.
- **Using a broad node identity for application access.** Prefer scoped workload identity when available and remove unused node permissions.
- **Blocking the API endpoint and stopping there.** Validate authentication and authorization independently of network reachability.
- **Ignoring metadata access from Pods.** Test from workload network contexts and protect credentials exposed through metadata.
- **Reviewing a volume but not its snapshots.** Include provider-side backups and direct storage permissions.
:::

:::exam-lens Exam focus
- Explain how managed and self-managed clusters change operator responsibilities.
- Identify provider identity, metadata, network, node, and storage risks.
- Select layered controls for infrastructure exposure and cloud API permissions.
- Distinguish network reachability from Kubernetes authentication and authorization.
:::

## Summary

- Provider security and customer configuration form a shared boundary that varies by service.
- Cloud identities used by nodes, controllers, and workloads should be understood and scoped.
- Metadata access can turn a compromised Pod into a broader infrastructure incident.
- Network controls complement Kubernetes authentication and authorization.
- Storage security includes provider-side volumes, snapshots, and backups.
- Recheck infrastructure boundaries after identity, network, or cluster integration changes.
