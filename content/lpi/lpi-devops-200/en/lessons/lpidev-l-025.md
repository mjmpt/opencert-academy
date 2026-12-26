---
id: lpidev-l-025
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.1
lang: en
title: Establishing safe access to a Kubernetes cluster
summary: Verify the selected cluster, identity, and namespace before inspecting production resources.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/organize-cluster-access-kubeconfig/
  title: Organizing Cluster Access Using kubeconfig Files
  checked: '2026-12-13'
  expect:
  - kubeconfig files
  - current-context
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-13'
  expect:
  - control plane
  - worker nodes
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
A regional retailer receives an incident ticket for a checkout service in production. The on-call engineer has credentials for production, staging, and a disaster-recovery cluster in one kubeconfig file. Before changing or even describing resources, the engineer must establish which API server the client will contact and what identity the credentials represent.
:::

## What you need to know

### The cluster and its API

Kubernetes exposes cluster objects through an API server. `kubectl` is a client that sends API requests; it does not directly inspect a node's filesystem or query a container runtime. The control plane makes cluster-wide decisions and stores the cluster's desired and observed object data. Worker nodes run workloads and node components that communicate with the control plane. This separation matters during diagnosis. A successful response from `kubectl` establishes that the client reached an API endpoint and was authorized for that request. It does not prove that every node or workload is healthy.

A kubeconfig file supplies connection and identity information. Its contexts combine a cluster reference, a user reference, and optionally a default namespace. The names are local labels. A context named `production` is not proof that its server is the production endpoint. Configuration can be merged from multiple files, and environment settings can affect which files are read. Check the actual context and server before relying on a familiar name.

### Identity, authorization, and scope

Authentication identifies the caller to the API server. Authorization determines whether that identity can perform a requested action on a resource. A user who can list Pods may lack permission to read Secrets or modify Deployments. Kubernetes commonly uses role-based access control (RBAC), but `kubectl` commands should be treated as requests subject to the cluster's configured authorization policy. A forbidden response is different from a network failure: the API server answered, but declined the operation.

Namespaces organize many namespaced resources. A namespace can provide a useful administrative boundary for naming, access policy, quotas, and workload organization. It is not a network security boundary by itself. Some objects, such as Nodes, are cluster-scoped and do not belong to a namespace. A command with no namespace selection uses the context's namespace, or the default namespace when none is set. That default can silently direct an otherwise valid command to the wrong place.

| Scope | Examples | Namespace behavior |
|---|---|---|
| Namespaced | Pods, Deployments, Services | Select a namespace with `-n` or a context default |
| Cluster-scoped | Nodes, Namespaces | Queried without a namespace |
| Client configuration | Contexts, credentials | Stored in kubeconfig, not as workload objects |

### Why a read-first check helps

A safe operational sequence begins with client-side facts, then makes a small read request. `kubectl config current-context` reports the selected context name. `kubectl config view --minify` shows the configuration for that context. `kubectl cluster-info` checks the API endpoint. `kubectl auth can-i` asks whether the current identity may perform a particular API operation. None of these commands substitutes for a change review, but together they expose common mistakes before a mutation.

## How it works in practice

A platform team gives the engineer three contexts. The engineer runs the checks from the ticket's approved terminal session, recording only endpoint and context metadata in the incident note. Credential material is never copied into the ticket.

```sh
kubectl config get-contexts
kubectl config current-context
kubectl config view --minify
kubectl cluster-info
kubectl auth can-i get pods -n checkout
kubectl get pods -n checkout
```

The context list displays the active context with a marker. The current-context command provides a concise name, while the minified view narrows output to that context. Treat this output carefully because kubeconfig may contain sensitive certificate or token data. Avoid sharing an unrestricted full configuration. `cluster-info` reports API-related endpoints when available. It is a connectivity check, not a full component health assessment.

The authorization query tests a specific verb and resource in a specific namespace. If the task is to inspect Deployments, ask about `get deployments`, not merely `get pods`. A positive answer confirms the authorization check for that request; it does not guarantee that the resource exists or that another operation is allowed. Then use an explicit namespace for the actual read. If access is denied, request the narrow permission required through the organization's access process instead of switching to a broad administrator identity.

When a context change is required, use a deliberate command and verify it immediately. `kubectl config use-context staging-west` changes the current context stored in the active kubeconfig. A shell alias or wrapper can obscure that behavior, so teams should use standard commands in operational records. For a one-off command, `--context` makes the target explicit without changing the saved current context. An explicit namespace is still useful because it documents the intended target and protects against a context default that differs from the ticket.

```sh
kubectl --context=prod-west get deployments -n checkout
kubectl config current-context
```

The first command scopes the request to a named context and namespace. The second confirms the saved context remains what it was. Names should be checked against the approved endpoint inventory because local context labels are not centrally guaranteed identifiers. If the endpoint is unfamiliar, stop before issuing write commands and ask the platform owner to confirm it.

## Comparison

| Check | What it establishes | What it does not establish |
|---|---|---|
| Current context | Which local context name is selected | Whether that name maps to the intended environment |
| Cluster info | API endpoint reachability and reported services | Workload health or authorization for every resource |
| `auth can-i` | Authorization for one requested verb and resource | Object existence or permission for other verbs |
| Namespaced `get` | Current API view of matching objects | Health of processes beyond reported object status |

A team can reduce context mistakes by using separate kubeconfig files for unrelated trust boundaries and selecting them explicitly for a command. File separation does not remove the need to verify the endpoint, but it can reduce accidental credential mixing. Treat a kubeconfig supplied by another party as untrusted input. Its configuration may refer to executable credential plugins or remote files. Follow the organization’s process for validating configuration before using it with production credentials. Prefer short-lived credentials managed by the platform over manually distributing long-lived client keys.

### Worked diagnostic: verify the target before reading resources

The ticket authorizes a read of checkout Pods in staging, but `kubectl config current-context` shows `prod-west`. The engineer's account can read Pods in both environments. Authorization success would not make the selected target correct. Stop before issuing a write command, verify the context endpoint against the approved inventory, and use an explicit context and namespace for any authorized read. If access is missing, request the specific read permission through the access process rather than switching to a broad administrator identity. Record the context name and endpoint metadata without copying tokens or unrestricted kubeconfig content into the ticket. This separates identity, authorization, and target selection: all three must match the request before an action is safe.

:::predict The ticket permits a read in staging, but the active context is `prod-west`; `kubectl auth can-i get pods -n checkout` returns yes. Is the read safe to run?
No. The authorization result only confirms one permission, not the intended environment. Verify the context endpoint against the approved inventory and select the staging context explicitly before reading. Keep credentials and full kubeconfig output out of the ticket.
:::

:::warning Common pitfalls
- **Trusting a context label.** Inspect the resolved cluster endpoint and compare it with the approved inventory.
- **Assuming the default namespace.** Pass `-n` for namespaced work and check the context default when reviewing command history.
- **Treating `can-i` as a general access test.** Query the exact verb, resource, and namespace needed.
- **Sharing complete kubeconfig output.** It may contain credentials. Share redacted connection metadata instead.
- **Confusing authorization with connectivity.** A forbidden response indicates an API authorization decision, while a timeout indicates a different failure path.
:::

:::exam-lens Exam focus
- Identify the API server, client, control plane, and worker-node roles.
- Read a kubeconfig context as a combination of cluster, user, and optional namespace.
- Distinguish namespaced resources from cluster-scoped resources.
- Choose checks that confirm context, reachability, and a specific authorization decision.
:::

## Summary

- `kubectl` communicates with the Kubernetes API server.
- A context selects local cluster and user configuration and can set a namespace.
- A namespace organizes namespaced resources but does not contain every cluster object.
- Explicit context and namespace flags make operational intent visible.
- Check identity and scope before making changes.
