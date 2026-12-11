---
id: cka-l-3.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: en
title: "Services: ClusterIP, NodePort, and LoadBalancer"
summary: "Expose workloads with ClusterIP, NodePort, and LoadBalancer Services and understand their reachability scopes."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-11
    expect: ["Service abstraction enables this decoupling"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Internal clients need a stable address for the API, partner systems need node port access during migration, and public traffic needs a cloud load balancer. Three Service types cover the three reachability scopes. Choosing the wrong type either hides services or exposes them unaudited. Service types are core CKA networking tasks with observable field differences.

## What you need to know

### ClusterIP is the default internal address

A ClusterIP Service allocates a virtual IP reachable only inside the cluster and a DNS name in the form service.namespace.svc.cluster.local. Traffic to the ClusterIP is load balanced across endpoint pods by kube-proxy rules. Short DNS names resolve within the same namespace. The scenario publishes the API as ClusterIP because only cluster clients consume it. ClusterIP is the default type when none is specified. Headless variants omit the ClusterIP for direct endpoint discovery, covered with endpoints next lesson part. Internal scope is a security feature, not a limitation.

ClusterIP defaults internal-only. DNS names carry production traffic inside clusters.

### NodePort publishes on every node

NodePort extends a Service with a port in the 30000 to 32767 range opened on every node, forwarding to the ClusterIP path. External clients reach any node IP plus nodePort. NodePort suits early exposure, debugging, and non-cloud environments without load balancers. The scenario uses NodePort temporarily for partner migration testing. NodePort exposure bypasses ingress controls, so production use demands firewall review. Services can combine NodePort with ClusterIP allocation internally, one Service object presenting both addresses.

NodePort is exposure without edge features. Audit it like a public port.

### LoadBalancer provisions cloud integration

A LoadBalancer Service requests cloud provider load balancer provisioning associated to the Service, exposing an external hostname or IP. In cloud clusters the cloud controller manager creates the load balancer. On bare metal, implementations such as MetalLB provide the type. Type LoadBalancer includes NodePort allocation underneath. The scenario avoids LoadBalancer for internal APIs on cost and attack surface grounds. Pending LoadBalancer services awaiting cloud provisioning show external IP as pending, a common initial state during cluster bring-up.

LoadBalancer is cloud integration, not just a bigger NodePort.

### Selectors and ports define the forwarding contract

Service selector labels match pod labels to build endpoints. Port fields map service port to targetPort on pods, protocol TCP or UDP, and optional appProtocol for HTTP semantics. Named target ports resolve container port names. Selector mismatches produce empty endpoints while Service objects look healthy, the signature fault taught with endpoints next. Exam tasks create Services of each type and verify reachability paths: DNS name internally, nodePort externally, external IP for load balancers.

Selector or it never happened. Empty endpoints expose selector faults first.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the three exposure scopes, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the three exposure scopes as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Publish one workload at three reachability scopes and test each path.

1. Create the internal ClusterIP Service and resolve its DNS name.
2. Expose a NodePort for partner migration testing on nodes.
3. Create a LoadBalancer Service and observe provisioning state.
4. Verify selector matching produces endpoints for each type.
5. Remove the temporary NodePort exposure after migration tests.

```yaml
apiVersion: v1
kind: Service
metadata: {name: api, namespace: production}
spec:
  type: ClusterIP
  selector: {app: api}
  ports:
  - {name: http, port: 80, targetPort: 8080, protocol: TCP}
```

The ClusterIP Service maps DNS name api.production to virtual port 80 forwarding to pod port 8080 on selector matched pods. Type omitted defaults ClusterIP, the internal scope correct for cluster only clients. Name port semantics support appProtocol-aware routing in ingress layers above. Endpoint creation by the endpoints controller proves selector correctness separately from Service creation success.

| Type | Reachability | Typical use |
|---|---|---|
| ClusterIP | Cluster internal only | Service to service traffic |
| NodePort | Every node port externally | Migration tests, bare metal |
| LoadBalancer | Provisioned external address | Public cloud entry points |
| ExternalName | DNS alias to external name | Hybrid internal references |

## Common pitfalls

- **LoadBalancer for internal APIs.** Cost and exposure without need. ClusterIP suffices.
- **NodePort leftovers.** Temporary exposures persist unaudited. Remove after migration.
- **Selector label typos.** Endpoints empty while Service looks fine. Verify endpoints listing.
- **Assuming nodePort range freedom.** Valid range is constrained. Use allocated nodePort values.
- **Skipping DNS verification.** Service exists without resolution proof. Curl the FQDN.

## Exam focus

- Create ClusterIP, NodePort, and LoadBalancer Services.
- Explain reachability scope of each type.
- Map ports and targetPorts correctly.
- Verify endpoints from selectors exist.

## Summary

- The three exposure scopes comes first: read current cluster state before changing anything.
- **ClusterIP is the default internal address**: A ClusterIP Service allocates a virtual IP reachable only inside the cluster and a DNS name in the form service.
- **NodePort publishes on every node**: NodePort extends a Service with a port in the 30000 to 32767 range opened on every node, forwarding to the ClusterIP path.
- **LoadBalancer provisions cloud integration**: A LoadBalancer Service requests cloud provider load balancer provisioning associated to the Service, exposing an external hostname or IP.
- **Selectors and ports define the forwarding contract**: Service selector labels match pod labels to build endpoints.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
