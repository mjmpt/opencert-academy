---
id: cka-l-5.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: en
title: "Troubleshooting Services and networking paths"
summary: "Debug Service failures through DNS, endpoints, selectors, ports, and kube-proxy layers systematically."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-11
    expect: ["Service abstraction enables this decoupling"]
  - url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes)"
    checked: 2026-12-11
    expect: ["NetworkPolicies allow you to specify rules for traffic flow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Clients receive connection failures to a healthy looking API Service. Pods are Ready, DNS resolves, yet traffic dies. The administrator descends: DNS answer, endpoint slices, selector labels, port mappings, then kube-proxy state on nodes. Service troubleshooting methodology is the capstone networking competency tying lessons together.

## What you need to know

### The debugging order follows traffic layers

Test DNS resolution first, then endpoints slices, then direct pod IP connectivity, then Service IP from a client pod, then external paths. Each passing layer clears suspects below it. The scenario DNS resolved and endpoints listed, pod IP worked, but ClusterIP failed, localising to kube-proxy programming or Service port mapping. Layered descent converts service mysteries into binary searches. Exam simulations seed faults at each layer expecting ordered elimination.

Descend DNS, endpoints, pod IP, ClusterIP, edge. Clear layers sequentially.

### Selectors and slices cause most silent failures

Label mismatches between Service selector and pod template labels produce empty endpoint slices while Deployments thrive. Readiness failures empty slices transiently with identical symptoms. Port name mismatches break targetPort resolution similarly. The administrator diffs selector labels against pod labels and slice contents before touching networking plugins. Silent failures with healthy objects are selector faults until proven otherwise, the most common Service outage pattern in training scenarios.

Empty slices with ready pods mean selector or port name mismatch.

### kube-proxy programmes forwarding state

kube-proxy watches Services and slices and programmes node networking rules in iptables, IPVS, or nftables modes per cluster configuration. Stale proxy state on a node breaks ClusterIP paths locally while other nodes work. Node localised Service failures point at proxy or CNI on that node. Restarting kube-proxy pods clears stale programming after API state corrections. The scenario failure was node local, proven by client pod placement tests across nodes.

Node-local ClusterIP failures implicate kube-proxy state on that node.

### External paths add NodePort and load balancer layers

NodePort failures add node firewall and port range checks. LoadBalancer failures add cloud provisioning status shown as pending external IP. Ingress failures add controller and TLS layers covered in edge lessons. The administrator identifies which reachability scope broke before descending. Internal ClusterIP health with external failure isolates edge layers cleanly. Service type determines diagnostic layers engaged, a scope decision made at incident start.

Scope first: internal, nodePort, or load balancer. Different layers, different probes.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the healthy service that refuses traffic, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the healthy service that refuses traffic as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Isolate a node-local Service failure through ordered layer tests.

1. Resolve Service FQDN from a client pod.
2. List endpoint slices and verify ready addresses and ports.
3. Curl pod IP directly to prove backend health.
4. Curl ClusterIP from pods on different nodes to localise scope.
5. Restart kube-proxy on the affected node and retest ClusterIP.

```bash
kubectl exec deploy/client -- nslookup api.production.svc.cluster.local
kubectl get endpointslices -l kubernetes.io/service-name=api -n production
kubectl exec deploy/client -- curl -s http://10.244.2.11:8080/health
kubectl exec deploy/client -- curl -s http://10.96.0.20/health
kubectl get pods -n kube-system -l k8s-app=kube-proxy -o wide
```

DNS lookup clears naming layer. Endpoint slice listing verifies forwarding targets and ports. Direct pod IP curl proves backend health independent of Service machinery. ClusterIP curl from differently placed clients localises failure to node scope. kube-proxy pod placement then guides targeted restart verification.

| Layer test | Passing clears | Failing implicates |
|---|---|---|
| DNS nslookup | Naming and CoreDNS | DNS or object names |
| Endpoint slices | Selector and readiness | Labels or probes |
| Pod IP curl | CNI and application | Backend or network path |
| ClusterIP curl | kube-proxy programming | Node proxy state |

## Common pitfalls

- **Restarting Services randomly.** Layers localise faults. Descend in order.
- **Ignoring slice emptiness.** Ready pods can still lack endpoints. List slices early.
- **Single client pod conclusions.** Node local faults hide. Test from multiple nodes.
- **External scope testing for internal faults.** Scope determines layers. Start internal.
- **Port name mismatches overlooked.** Named ports must resolve. Diff targetPort references.

## Exam focus

- Descend Service failures layer by layer.
- Verify DNS, slices, pod IP, and ClusterIP in order.
- Localise node scope faults to kube-proxy state.
- Separate internal failure layers from external edge layers.

## Summary

- The healthy service that refuses traffic comes first: read current cluster state before changing anything.
- **The debugging order follows traffic layers**: Test DNS resolution first, then endpoints slices, then direct pod IP connectivity, then Service IP from a client pod, then external paths.
- **Selectors and slices cause most silent failures**: Label mismatches between Service selector and pod template labels produce empty endpoint slices while Deployments thrive.
- **kube-proxy programmes forwarding state**: kube-proxy watches Services and slices and programmes node networking rules in iptables, IPVS, or nftables modes per cluster configuration.
- **External paths add NodePort and load balancer layers**: NodePort failures add node firewall and port range checks.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
