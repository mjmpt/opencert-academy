---
id: lpidev-l-029
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.2
lang: en
title: Give application replicas a stable network endpoint
summary: Connect changing Pod replicas through a Service and select a suitable exposure method for clients.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Service (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Service
- url: https://kubernetes.io/docs/tutorials/kubernetes-basics/expose/expose-intro/
  title: Exposing Your App (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Using a Service to Expose Your App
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
A regional food distributor runs a stock-check API on several Pods. During each deployment the Pod names and addresses change, and a warehouse application configured with one Pod address begins failing after a rollout. The platform team needs a stable in-cluster endpoint and must decide whether warehouse users outside the cluster should connect through a load balancer or a different entry point.
:::

## What you need to know

### A stable abstraction over Pods

A Service defines a logical set of backend Pods and a policy for reaching them. Its selector commonly matches labels on Pods created by a Deployment. Kubernetes maintains endpoint information for the matching backends as Pods are added, removed, or become unready. Clients use the Service name and port rather than learning the current address of each Pod.

This indirection matters because Pods are replaceable. A new Pod receives its own address, and a Deployment rollout may keep old and new Pods alive at the same time. A Service gives clients a stable name within the cluster's service discovery system. A Service does not create application replicas. The Deployment or another workload controller owns Pod creation; the Service selects appropriate backends.

Check that the Service selector matches the workload labels exactly. If it selects no Pods, the Service object can still exist while it has no usable backends. If it selects too many Pods, traffic may reach an unintended application. Use labels that distinguish application and role, and inspect endpoints or EndpointSlices when connections fail.

### Service types and traffic boundaries

`ClusterIP` is the standard internal Service type. It provides a cluster-internal virtual IP and name for clients that can route to cluster Services. `NodePort` exposes a port on cluster nodes and can be used as part of external access arrangements, but it does not itself provide the same managed external load-balancing behavior as a cloud load balancer. `LoadBalancer` asks a supported environment to provision an external load balancer for the Service. Availability and implementation depend on the cluster platform.

An Ingress resource describes HTTP or HTTPS routing rules, but it requires an Ingress controller to implement them. It is not a Service type and creating the resource alone does not provide a functioning proxy. Gateway API offers another set of networking APIs in clusters that install a compatible implementation. Choose the mechanism supported by the organization and inspect the controller and network policy around it.

| Mechanism | Typical reach | What must also exist |
|---|---|---|
| ClusterIP Service | Clients inside the cluster | Matching ready Pods and cluster networking |
| NodePort Service | A node address and allocated port | Reachable nodes and suitable firewall controls |
| LoadBalancer Service | External address through a platform integration | A supported load-balancer implementation |
| Ingress resource | HTTP routing through an ingress point | An installed controller and backing Services |

Do not confuse a Service's `port` with a container's listening port. The Service port is the port clients use at the Service endpoint. `targetPort` identifies the backend port to which traffic is directed. A named target port can bind the Service to a named container port, which can make a port change clearer, but both sides still need to agree.

### DNS and readiness

Cluster DNS lets applications resolve Service names. A fully qualified name includes the Service, namespace, and cluster DNS suffix. Workloads in the same namespace can usually use the short Service name. Cross-namespace callers should identify the namespace to avoid depending on their own namespace context.

Readiness affects traffic eligibility. A Pod that is not ready should not be treated as an ordinary ready backend for a Service. A readiness probe should test whether the application can safely handle requests, not simply whether a process exists. It should not be so strict that brief dependency delays remove every replica, nor so weak that unhealthy instances continue receiving traffic.

Service routing does not replace authorization. A reachable endpoint still needs application authentication, network controls where appropriate, and correct TLS handling at the chosen boundary. An external IP or hostname is not an access policy. Keep internal-only services internal unless the ticket and threat review call for external exposure.

## How it works in practice

The stock API Deployment labels its Pods with `app: stock-api`. The Service selects that label and forwards traffic arriving at port 80 to the container's named port `http`. The example uses an internal ClusterIP endpoint.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: stock-api
  namespace: warehouse
spec:
  type: ClusterIP
  selector:
    app: stock-api
  ports:
  - name: http
    port: 80
    targetPort: http
    protocol: TCP
```

The corresponding Pod template needs a matching label and a named port:

```yaml
metadata:
  labels:
    app: stock-api
spec:
  containers:
  - name: api
    image: registry.example.invalid/warehouse/stock-api:4.2
    ports:
    - name: http
      containerPort: 8080
```

Apply both reviewed manifests, then inspect the Service and its selected backends:

```sh
kubectl apply -f stock-api.yaml
kubectl -n warehouse get service stock-api
kubectl -n warehouse get pods -l app=stock-api
kubectl -n warehouse get endpointslices -l kubernetes.io/service-name=stock-api
```

From a temporary diagnostic Pod in the same namespace, test the DNS name and the application path using tools present in that image. Avoid adding an unapproved debug container to a production workload. If the Service has no endpoints, compare labels and readiness first. If it has endpoints but clients time out, inspect network policies, the application's listening address, port mapping, and cluster networking. If only clients outside the cluster fail, validate the external access mechanism instead of changing the internal selector.

Suppose the warehouse portal needs browser access from a corporate network. The team should confirm whether its platform uses an Ingress controller, Gateway API implementation, or a LoadBalancer Service. Then configure routing, TLS, firewall policy, and health checks through that supported path. Keep the application Service internal when the controller can route to it. This separates public or corporate entry concerns from backend replica discovery.

### Diagnostic follow-up

The warehouse client resolves `stock-api` and connects to the Service IP, but requests time out. The Service's EndpointSlices list the expected ready Pods, and the selector matches their labels. That evidence makes a missing backend less likely. Compare Service `port` and `targetPort` with the named container port and actual listening socket, then inspect applicable NetworkPolicies and the client-to-Pod path. Test from an approved diagnostic Pod on the same network path. If internal calls succeed but corporate clients fail, keep the ClusterIP backend unchanged and investigate the platform's supported Gateway, Ingress, or load balancer path. Record which path failed and which succeeded before altering exposure.

:::predict The Service has matching ready EndpointSlice backends, but warehouse requests time out. Which checks distinguish a port or network problem from an empty-selector problem?
Compare Service port, targetPort, named container port, process listener, and applicable network rules from the client path. Ready matching endpoints show the selector found backends. If only off-cluster access fails, inspect the supported external route and retain the internal Service boundary.
:::

```oca-lab
{
  "id": "lpidev-l-029-trace-the-stock-api-serv",
  "type": "branch",
  "title": "Trace the stock API Service path",
  "prompt": "Use endpoint and port evidence to separate backend selection from client routing.",
  "trademark": "Illustrative Kubernetes, Helm, or Prometheus administration exercise based on public project documentation. OpenCert Academy is independent of these projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The warehouse client times out. The Service selector matches ready Pods and EndpointSlices list those backends. What should be checked next?",
      "choices": [
        {
          "label": "Compare Service port, targetPort, named container port, process listener, and applicable network rules from the client path.",
          "verdict": "best",
          "outcome": "The check follows the path beyond backend selection.",
          "explain": "Matching ready endpoints make an empty selector less likely.",
          "next": "second"
        },
        {
          "label": "Change the Service selector to every Pod in the namespace.",
          "verdict": "avoid",
          "outcome": "The broad selector may route to unrelated workloads.",
          "explain": "Keep the intended app label and diagnose the actual port or network path."
        },
        {
          "label": "Expose the backend directly as a public load balancer.",
          "verdict": "avoid",
          "outcome": "The change bypasses the intended internal and external routing design.",
          "explain": "First identify whether failure is internal or only off-cluster."
        }
      ]
    },
    "second": {
      "prompt": "Internal requests succeed but corporate clients still fail. What should the platform team inspect?",
      "choices": [
        {
          "label": "Replace Pod labels even though EndpointSlices are correct.",
          "verdict": "avoid",
          "outcome": "The selector path is already producing expected backends.",
          "explain": "Avoid changing a healthy boundary without evidence."
        },
        {
          "label": "Inspect the supported Gateway, Ingress, or load balancer route, TLS, firewall, and health check while keeping the backend Service internal.",
          "verdict": "best",
          "outcome": "The check stays at the failing external boundary.",
          "explain": "Preserve the Service-to-Pod mapping that already works internally."
        },
        {
          "label": "Set the Service to NodePort on every node without reviewing access policy.",
          "verdict": "avoid",
          "outcome": "The exposure expands without confirming the supported platform entry path.",
          "explain": "Use the documented corporate ingress mechanism and verify its controls."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting a Pod IP in client configuration.** Pod addresses are not stable service identities. Use a Service name and let the platform update backend membership.
- **Assuming the Service creates Pods.** It only selects backends. Verify that a Deployment or other controller maintains the workload.
- **Using a label selector copied from another application.** A wrong selector can result in no backends or unintended backends. Compare labels on live Pods with the Service selector.
- **Confusing `port` and `targetPort`.** Clients connect to the Service port; traffic is sent to the selected backend port. Check both values and the process listener.
- **Expecting an Ingress resource to work without a controller.** Confirm the implementation is installed and healthy, then inspect its routing configuration.
- **Treating external reachability as authorization.** Add the appropriate identity, TLS, and network protections for the actual client boundary.
:::

:::exam-lens Exam focus
- Explain how Services decouple clients from changing Pod addresses.
- Read selectors and labels to determine which Pods receive traffic.
- Distinguish Service `port` from `targetPort` and container ports.
- Compare ClusterIP, NodePort, LoadBalancer, and HTTP ingress responsibilities.
- Diagnose an empty backend set by checking selectors and Pod readiness.
:::

## Summary

- A Service gives clients a stable endpoint for a changing set of Pod backends.
- Selectors connect the Service to workload labels, while controllers create Pods.
- ClusterIP is intended for cluster-internal access; external methods need platform support and policy.
- Service ports and backend target ports describe different sides of traffic forwarding.
- Ingress routing depends on a working controller and backing Services.
- Service discovery does not replace application authentication or network security.
