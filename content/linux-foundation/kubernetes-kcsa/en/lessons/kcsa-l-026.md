---
id: kcsa-l-026
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.1
lang: en
title: Trace Kubernetes trust boundaries and data flow
summary: Follow a request across identity, control-plane, workload, network, and storage
  boundaries to locate control gaps.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Transport security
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
A public benefits agency receives an alert that a contractor account created a temporary diagnostic Pod and read a Secret during an outage investigation. The Pod was deleted, but the audit team cannot tell whether the credential could reach the API server or whether application data was exposed. The security lead asks the platform team to map the request path, identify each trust boundary, and distinguish confirmed facts from assumptions.
:::

## What you need to know

### A trust boundary is a change in authority or protection

A trust boundary is where identity, privilege, network reachability, data protection, or ownership changes. A request may cross a workstation, identity provider, API endpoint, admission controls, persisted data, node, runtime, Pod network, and external service. Threat analysis follows data and authority beyond the cluster perimeter.

Start with an asset and a concrete action. “Can this identity read Secrets in the benefits namespace?” is testable. “Can code in the report Pod send beneficiary records externally?” identifies a different path. Draw initial and plausible follow-on actions.

### API requests pass through distinct checks

A Kubernetes API request first has to be authenticated. Authentication establishes an identity or rejects an unauthenticated request. Authorization evaluates whether that identity can perform the requested verb on the requested resource in its scope. Admission then applies configured checks to an object request before it is persisted. These are separate decisions. A valid identity does not imply permission, and permission to create a Pod does not prove that the resulting Pod will satisfy every admission policy.

Kubernetes uses usernames for access decisions and logging but has no ordinary human `User` API object. External authenticators supply identity; service accounts identify workloads. Record credential source, audience and lifetime when known, delivery path, and resulting permissions. A logged username alone does not prove which human controlled the credential.

A Pod creation request crosses from the API control plane to a node: controllers reconcile desired state, the scheduler selects placement, and kubelet asks the runtime to create containers. Record which components can read Secrets, change workloads, mount host resources, or alter network behavior. Their authority depends on cluster configuration and permissions.

### Data flows include storage and observability

An authorized caller can retrieve a Secret through the API, and a workload may receive it through its Pod specification. The object type alone is not a confidentiality boundary. Trace where the value is created, transmitted, stored, mounted, logged, copied, and retired. Permissions, encryption, node security, workload identity, and backups all matter.

Control-plane communication encryption differs from encryption at rest for control-plane data. Workload storage may use separate mechanisms. Label each data store and its control in the threat diagram. If configuration or provider evidence is unavailable, mark encryption unknown and assign a check.

NetworkPolicy can constrain traffic involving selected Pods when the network plugin enforces it. It does not determine who may call the Kubernetes API. TLS protects transport confidentiality and integrity when correctly configured, but does not decide whether a caller should read a Secret. RBAC governs API authorization, but does not prevent an already-running process from sending allowed network traffic to an external endpoint. Each control covers a different edge in the data-flow map.

### Threat modeling as a working method

For each flow, ask who initiates it, what identity is presented, which component evaluates it, what data crosses, where it is stored, and what evidence demonstrates enforcement. Consider stolen credentials, over-broad permissions, malicious or vulnerable images, exposed node credentials, unintended egress, and weak recovery controls.

Distinguish control intent from observed behavior. A selector may miss a Pod, a binding may attach a narrow role to a broad group, and a policy may lack an enforcing plugin. Capture evidence, timestamp, and owner for each assertion. Mark uncertain facts unknown and assign a check.

### Comparison

| Boundary or control | Question it answers | Evidence to collect | What it does not prove |
|---|---|---|---|
| Authentication | Which identity made the API request? | Authenticator configuration and audit identity fields | That the identity is permitted to act |
| Authorization | May that identity perform this API action? | Effective roles, bindings, verb and resource scope | That created workload traffic is restricted |
| Admission | Does the requested object meet policy? | Admission configuration and rejected or accepted request record | That existing objects were retroactively changed |
| NetworkPolicy | Which selected Pods may exchange supported traffic? | Policy selectors, plugin support, connectivity tests | API caller authorization or Layer 7 identity |
| Encryption | Is a particular data path or store protected cryptographically? | TLS and encryption configuration, key ownership | Proper authorization or safe endpoint behavior |

## How it works in practice

For the contractor alert, first preserve relevant audit records and cluster configuration under the incident process. Establish a time window and identify the contractor identity, source address if recorded, API verbs, resource names, namespace, and response codes. Search specifically for `get`, `list`, or `watch` requests against Secrets and for create or update operations on Pods, Roles, and RoleBindings. The precise audit fields depend on the cluster's audit policy and provider; do not infer missing events from an empty search result.

Next, reconstruct the diagnostic Pod. Inspect the retained request object, deployment record, or admission logs for its namespace, service account, image reference, security context, volumes, host access, and labels. Determine whether it mounted a Secret or obtained credentials through another mechanism. Check whether the image digest and registry source are known. A deleted Pod does not erase every related record, but retention is configuration-specific. Treat uncollected evidence as unavailable rather than proof of absence.

Then evaluate the contractor's effective authorization at the incident time. Inspect RoleBindings and ClusterRoleBindings that referenced the user or groups, and account for inherited identity-provider group membership. For a live check, a cluster administrator can ask the API authorization layer about one action:

```sh
kubectl auth can-i get secrets --as=contractor@example.org -n benefits
kubectl auth can-i create pods --as=contractor@example.org -n benefits
kubectl -n benefits get rolebindings
kubectl get clusterrolebindings
```

Impersonation checks require the operator to have permission to impersonate the requested subject. They report the current authorization result, not necessarily what was effective during an earlier incident. Compare historical bindings and identity mappings for the incident window. A `yes` result for `get secrets` identifies an authorization exposure; it does not establish that the account actually read a particular object. Audit evidence establishes activity.

Trace the data plane separately. Identify the workload Pods that held the data, their labels, service accounts, mounted volumes, egress policies, and external dependencies. Confirm that the installed network plugin enforces policies. Reproduce allowed and denied flows in an isolated test namespace where practical. Review egress telemetry, proxy logs, DNS records, and provider network flow logs according to retention and availability. A missing flow record is not equivalent to a proven blocked connection.

Close the analysis with a boundary map. One compact record might say: contractor workstation to API endpoint over TLS; external identity maps to a username and groups; API authentication succeeds; authorization permits Pod creation but not Secret reads; admission permits the Pod under a namespace policy; scheduler places it on node N; kubelet starts image digest D; Pod can reach only named internal dependencies under enforced policy; mounted data volume uses storage control S. Each statement should link to current evidence, and uncertain facts should stay explicitly uncertain.

## Case review

Build the timeline around boundaries where identity or protection changes: client to API server, API server to stored object, controller to Pod, Pod to dependency, and telemetry to its destination. For each boundary, name the actor, resource, direction, and evidence source. A threat model becomes useful when it predicts what logs or controls should exist and makes gaps visible. For example, an audit policy can explain API mutations but not an HTTP request handled inside a container. A network flow record may show a connection but not the user who caused the application to make it. Keep those claims separate in the incident record.

:::predict Evidence: an API request from a workload identity was denied, while application logs show a separate successful request to a database. Which event belongs in the Kubernetes API threat model, and why is neither record enough to describe the entire incident?
The denied API request is a control-plane event and can be evaluated through authentication, authorization, admission, and audit evidence. The successful database request is an application data-plane event. Neither record alone describes both paths. Correlate identity, timestamps, workload, API response, and network or application telemetry without treating a denial as proof that all access was blocked.
:::

:::warning Common pitfalls
- **Treating the cluster edge as the only boundary.** Trace identity, node, workload, storage, and external service transitions.
- **Conflating authentication and authorization.** Record the established identity separately from each allowed API action.
- **Assuming a deleted Pod leaves no evidence.** Check audit, controller, provider, registry, and storage records, then note retention limits.
- **Calling a Secret confidential because of its object type.** Check read permissions, encryption, mounts, logs, nodes, and backups.
- **Assuming policy intent proves enforcement.** Validate selectors, bindings, plugin support, and representative traffic.
- **Overstating a negative search.** State what logs and time range were available, and distinguish no observed event from no event.
:::

:::exam-lens Exam focus
- Trace a request through identity, authorization, admission, scheduling, and execution.
- Identify trust boundaries where credentials, privilege, network reachability, or data storage changes.
- Match RBAC, TLS, encryption at rest, and NetworkPolicy to the specific flow each controls.
- Analyze how a compromised workload could reach the API, other Pods, nodes, or external services.
- Separate configuration evidence from evidence that an action actually occurred.
:::

## Summary

- Threat analysis follows actors, authority, data, and flows across component boundaries.
- Authentication identifies a requester; authorization decides whether an API action is allowed.
- Pod creation links control-plane permissions to node execution and workload behavior.
- Secrets need controls across API access, storage, mounts, logs, nodes, and backups.
- NetworkPolicy, RBAC, TLS, admission, and storage encryption protect different edges.
- Record evidence and uncertainty so incident conclusions remain defensible.
