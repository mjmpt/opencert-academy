---
id: kcn-l-orch-3b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-3
lang: en
title: Diagnosing Kubernetes Services and cluster failures
summary: Trace failed connectivity from a Service through selectors, EndpointSlices,
  DNS, and cluster signals.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/
  title: Debug Services
  expect:
  - EndpointSlices
  - selector
  - targetPort
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies
  expect:
  - ingress
  - egress
  - podSelector
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
  title: Debugging Clusters
  expect:
  - kubectl get nodes
  - node controller
  checked: '2026-12-12'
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
A hospital analytics team reports that a healthy-looking API Pod cannot be reached through its in-cluster Service. A second alert reports that workloads on one node are becoming unavailable. The platform operator must trace traffic through Kubernetes objects, distinguish a selector or port mismatch from a broader node or control plane issue, and collect evidence before changing routing or restarting components.
:::

## What you need to know

### Trace a Service to the Pods it selects

A Service provides a stable virtual endpoint for a changing set of Pods. For a typical selector-based Service, the control plane evaluates the Service selector against Pod labels and publishes backend addresses in EndpointSlices. A client reaching the Service is therefore not necessarily connecting to a Pod named in the Service object. Troubleshooting must follow the chain: client name resolution, Service, EndpointSlice, selected Pod, and application listener.

Start by reading the Service definition. Check its type, selector, ports, and targetPort. The Service port is the port clients use at the Service address. The targetPort identifies the destination port on selected endpoints. A numeric targetPort is direct. A named targetPort resolves against a matching named container port in the selected Pod. A mismatch can leave traffic aimed at the wrong port even when the Service has backends.

Check the labels on the intended Pods against every selector key and value. Labels are exact strings; a spelling or release-label mismatch can yield no endpoints. An empty endpoint list is strong evidence that the Service currently has no selected ready backends, but inspect the EndpointSlice and Pod readiness before concluding that selector labels are the only cause. EndpointSlices represent endpoint information and conditions, including readiness. The object can also be affected by topology and controller behavior, so view actual current data.

### Verify ports and application listeners

A Service can select the right Pods and still send traffic to an unusable port. Compare `port`, `targetPort`, and the application's configured listener. A containerPort declaration documents a port in the Pod template; it does not make the application listen there or open a firewall. Confirm the application process binds to an address reachable from the Pod network. An application bound only to loopback may accept local probes but reject connections arriving at the Pod IP.

Service protocols and named ports also matter. The client must use the protocol and port expected by the Service. A DNS name resolving correctly only proves name resolution at that point. It does not show that the backend is ready, that the port is correct, or that a network policy allows the connection. Test each layer from an appropriate in-cluster diagnostic context and record the source and destination.

Headless Services behave differently from a ClusterIP Service. A headless Service sets `clusterIP: None` and returns endpoint addresses through DNS instead of providing a single virtual IP. Stateful workloads may use this pattern for direct endpoint discovery. Do not expect a ClusterIP address or the same connection behavior when investigating a headless Service. First identify the Service type, then interpret its DNS answers accordingly.

### Use DNS and NetworkPolicy evidence carefully

Kubernetes DNS provides records for Services and, depending on configuration and the object, Pods. A failed name lookup points to a different layer than a successful lookup followed by a connection timeout. Inspect the exact name, namespace, and search suffix used by the client. A short Service name generally resolves within the caller's namespace; cross-namespace clients should use a namespace-qualified name. DNS success does not prove that the destination accepts traffic.

NetworkPolicy resources describe selected ingress and egress rules. Their effect depends on a networking implementation that enforces NetworkPolicy. A policy only applies to Pods selected by its podSelector, and rules combine the selected peers, ports, and traffic direction. When policies are active, both the source's egress and destination's ingress restrictions may matter. A permissive policy in one namespace does not override a restrictive policy in another selected workload.

Inspect policies and labels before editing a rule. Determine the source Pod labels, destination Pod labels, namespaces, direction, protocol, and port. Then check whether the CNI supports and enforces the resource. If the cluster's implementation does not enforce NetworkPolicy, adding a policy object may not produce the expected filtering. Conversely, testing from a privileged node or host network context may bypass the path used by ordinary Pods and yield misleading results.

### Distinguish a local workload issue from a node or cluster issue

A single failing Pod can point to its image, configuration, resource use, or application. Many unrelated Pods failing on the same node suggest a shared node-level condition. Compare affected workloads by node, namespace, deployment, and start time. `kubectl get nodes` shows the node's Ready condition and scheduling-related taints. `kubectl describe node` adds conditions, capacity, allocatable resources, and recent events. A NotReady node or memory pressure condition changes how likely a Pod-specific explanation is.

A node can be Ready while a particular workload is unhealthy. Conversely, a node-level issue can affect Pods across namespaces. Node conditions such as memory pressure, disk pressure, and PID pressure report resource conditions. Scheduling and eviction behavior are different processes: a scheduler may stop placing new Pods on an unsuitable node, while kubelet actions may affect existing Pods. Do not infer the exact cause from a single status word. Correlate condition transitions, events, and workload symptoms.

Control plane components provide cluster management functions, while kubelet and container runtime on a node manage local Pods. In a managed service, operators may not have direct access to control plane hosts or logs. Use the supported provider status and cluster observability surfaces. In a self-managed environment, consult the deployment's documented control plane and node logging. Do not restart control plane processes based only on an application connectivity report.

### Use logs and metrics to establish scope

Cluster-level troubleshooting depends on timelines and scope. Compare application errors, Service request rates, DNS failures, node conditions, and recent rollout events over the same interval. A sudden change across several namespaces points toward a shared dependency or cluster component. One Service with zero endpoints points toward that Service's selection or workload readiness. Metrics can show whether the failure is isolated, but they do not replace object inspection.

Kubernetes component logs vary by installation. A managed control plane may expose audit, API server, scheduler, or controller manager logs through a provider console. A self-managed cluster may run those components as static Pods or services, depending on its deployment. Avoid assuming a universal path. Use the cluster's documented method and the role granted to the operator. The KCNA level expects recognition of the component responsibilities and troubleshooting signals, not access to a particular vendor's control plane implementation.

Capture a compact incident record: context and time, object names, relevant conditions, event excerpts, Service and EndpointSlice data, node assignment, and the change history. Avoid repeatedly dumping every resource in the cluster. A concise evidence set lets another operator reproduce the reasoning and minimizes exposure of unrelated data.

### Make the smallest corrective change and verify the path

Once the evidence isolates a mismatch, change the narrow object responsible. A selector correction should match the intended Pod labels. A targetPort correction should match the listener's actual port. A NetworkPolicy change should include only the intended peer and protocol. A node remediation should follow the cluster's maintenance process and account for workload disruption. A broad firewall or policy bypass can hide the defect while increasing exposure.

Before applying a manifest, review the rendered diff and scope. Confirm the namespace, selected Pods, port, and expected effect. After the change, inspect the Service and EndpointSlice again, then test name resolution and a connection from a representative client Pod. Check application responses and telemetry, not merely the existence of an endpoint. If a rollout is involved, verify that the new Pods become ready and that older backends are removed as expected.

A successful test from one client does not prove every network path works. Different namespaces, labels, or egress policies may produce different results. Record the test source and destination. If the symptom remains, return to the layer-by-layer model and revisit the hypothesis with the new evidence instead of stacking speculative changes.

## How it works in practice

The hospital API's Service has no ready EndpointSlice entries. The operator checks whether the selector matches current Pod labels, then compares the targetPort with the application listener. These commands show the object relationships without changing them:

```sh
kubectl get service analytics-api -n reporting -o yaml
kubectl get pods -n reporting --show-labels -o wide
kubectl get endpointslice -n reporting \
  -l kubernetes.io/service-name=analytics-api -o yaml
kubectl describe service analytics-api -n reporting
```

Suppose the Service selector requests `app: analytics-api` and `track: stable`, but the ready Pods carry `track: current`. The mismatch explains why the Service has no eligible backends. The operator checks the deployment rollout record to determine which label is intended, then updates either the Service selector or workload template through the normal review process. The operator does not guess based on a single Pod name.

For a separate timeout, a representative client Pod tests DNS and then the destination port. The test records the namespace and client Pod because NetworkPolicy selection depends on labels and direction. In a controlled diagnostic image with the needed tools, commands could include:

```sh
kubectl exec -n reporting deploy/reporting-client -- \
  nslookup analytics-api.reporting.svc.cluster.local
kubectl exec -n reporting deploy/reporting-client -- \
  wget -S -O- --timeout=3 http://analytics-api.reporting.svc.cluster.local:8080/health
kubectl get networkpolicy -A
kubectl get pods -n reporting -o wide
kubectl get nodes
kubectl describe node worker-7
```

A successful DNS query followed by a connection timeout moves the investigation beyond name resolution. The operator compares Service port mapping, endpoint readiness, application listener address, and policy direction. If several unrelated Pods on `worker-7` also report failures and the node shows a pressure condition, the evidence supports a node-scoped incident. If only this Service is affected and its endpoints are empty, the service selection path is more likely. The operator follows the cluster's managed or self-managed procedure for deeper component evidence, avoiding undocumented host access.

## Comparison

| Signal | Likely layer to inspect next | Important limit |
|---|---|---|
| Service DNS name does not resolve | Client namespace, DNS query, DNS service health | Does not prove a specific Pod is healthy |
| DNS resolves, but Service has no ready endpoints | Selector, Pod labels, readiness, EndpointSlices | A resolved name can still have no usable backend |
| Endpoints exist, connection fails | Service port mapping, listener, policy, routing | Endpoint presence does not test the full data path |
| Several workloads on one node fail | Node conditions, runtime, kubelet, shared network path | Correlation by node is a clue, not proof of cause |
| One workload fails across healthy nodes | Workload template, application, shared dependency | A healthy node list does not prove application health |
| Many namespaces show a synchronized failure | Shared cluster service or infrastructure dependency | Managed control plane access may be provider mediated |

:::warning Common pitfalls
- Assuming a Service selector is correct because the Service object exists. Compare it with the labels on ready Pods.
- Confusing Service `port` with `targetPort` or assuming a declared containerPort creates a listener.
- Treating DNS success as proof of end-to-end connectivity. Continue through endpoints, ports, policies, and application behavior.
- Editing NetworkPolicy without checking both traffic direction and selector labels, or without knowing whether the CNI enforces policy.
- Restarting a node or control plane component based on one application symptom. Establish scope and follow the cluster procedure.
- Using a host-level diagnostic path that differs from the client Pod path, then assuming the result applies to workloads.
:::

:::exam-lens Exam focus
- Trace Service traffic through selector, EndpointSlice, Pod readiness, and listener port.
- Distinguish Service port from targetPort and ClusterIP from headless Service behavior.
- Use DNS results as one layer of evidence rather than a complete connectivity test.
- Reason about NetworkPolicy selectors, direction, peers, ports, and implementation support.
- Compare failure scope across workloads and nodes before classifying a cluster or node incident.
:::

:::predict A client reports that `catalog` sometimes times out. The Service exists and resolves in DNS, but its EndpointSlice has zero ready endpoints. The Pods are Running, while their readiness probe returns failure for `/ready`; a NetworkPolicy change was also made during the same window. Which evidence should be resolved first to explain why the Service has no backends?
Inspect the current readiness probe result and the application’s `/ready` behavior first. Running Pods are not necessarily ready Service endpoints. DNS success confirms name resolution, while the policy may affect client connections but does not explain an EndpointSlice with no ready endpoints.
:::

## Summary

- A Service routes to selected endpoints, and labels and readiness determine usable backends.
- DNS, routing, policy, port mapping, and application listening are separate checks.
- NetworkPolicy behavior depends on selectors, direction, and CNI enforcement.
- Correlated failures across workloads can reveal a shared node or cluster dependency.
- Verify the corrected path from a representative client and record the scope of the test.
