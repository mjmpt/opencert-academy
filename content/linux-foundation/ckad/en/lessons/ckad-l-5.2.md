---
id: "ckad-l-5.2"
exam: "ckad"
exam_version: "CKAD curriculum v1.37; exam environment Kubernetes v1.37"
objective_ids: ["ckad-5.2"]
lang: "en"
title: "Expose and troubleshoot applications through Services"
summary: "Use Services for stable discovery and trace endpoint, selector, and port failures."
origin: "ai-draft"
sources: [{"url":"https://kubernetes.io/docs/concepts/services-networking/service/","title":"Service (Kubernetes)","checked":"2026-12-12","expect":["a method for exposing a network application"]},{"url":"https://kubernetes.io/docs/tasks/access-application-cluster/connecting-frontend-backend/","title":"Connecting Frontend to Backend (Kubernetes)","checked":"2026-12-12","expect":["frontend exposes the backend using nginx"]}]
review: {"expert":{"by":"","date":""},"second":{"by":"","date":""}}
status: "draft"
---

:::brief Scenario
A retail team deploys a checkout application with three replicas. The pods receive new IP addresses during a rollout, and an internal client still points at an old pod address saved in a configuration file. The on-call administrator needs a stable in-cluster endpoint and must determine why the Service currently has no usable backends. The repair must preserve the application's port mapping while the pods are replaced.
:::

## What you need to know

### A Service gives clients a stable endpoint

A Kubernetes Service defines a logical set of backends and a way to reach them. For the common selector-based Service, Kubernetes continually evaluates matching pods and records backend addresses in EndpointSlices. Clients use the Service name and its exposed port instead of tracking individual pod addresses. This separates client configuration from replica count and pod replacement.

A Service object does not make an application listen on a port. The container process must bind the expected port, and the Service target port must lead to that listener. A valid Service with no matching pods can exist while its EndpointSlices contain no ready backend addresses. Diagnose selection, readiness, and port mapping independently rather than treating the Service object as proof that the application is reachable.

Within a namespace, a client can usually address a Service by its name. Cross-namespace clients use a qualified DNS name that includes the Service and namespace. Cluster DNS resolves the name to the Service virtual IP for the ordinary ClusterIP type. DNS name resolution and successful application traffic are separate checks: a name can resolve while the destination has no endpoints or the application rejects the request.

### Service types describe exposure

`ClusterIP` is the default type and exposes a virtual IP inside the cluster. It suits pod-to-pod application traffic. `NodePort` exposes a port on each node and also builds on the cluster Service behavior. `LoadBalancer` requests an external load balancer through an implementation available in the environment. The exact external behavior depends on the cluster provider or load balancer implementation. `ExternalName` maps a Service name to a DNS name through DNS, without proxying traffic to selected pods.

Choose the type based on who must connect. A database used only by application pods usually needs an internal ClusterIP. A service requiring external client access may use a LoadBalancer where supported. NodePort can support particular environments, but exposing a node port is not a substitute for application authentication or network controls. A headless Service sets `clusterIP: None` and avoids a virtual IP; DNS returns backend addresses, often for peer discovery. It does not behave like the usual single virtual endpoint.

### Selectors and ports connect the abstraction to pods

The selector matches pod labels. A selector mismatch is one of the most common causes of an empty backend set. Compare the Service selector with actual labels rather than relying on a Deployment name or a label remembered from a previous manifest. Readiness also matters: endpoints intended for ordinary Service traffic are associated with pod readiness, and an unready application can leave no usable backend even when labels match.

The Service `port` is the port clients use on the Service. `targetPort` is the destination port on each backend pod and defaults to the Service port when omitted. `protocol` defaults to TCP. The optional `nodePort` applies to NodePort and LoadBalancer exposure and is allocated or specified under the constraints documented for the cluster. Named target ports allow a Service to refer to a named container port, which can make a port mapping clearer across deployments.

For example, clients can connect to Service port 80 while the web process listens on container port 8080. The Service forwards traffic from `port: 80` to `targetPort: 8080`. Confusing these fields leads to connection failures even when endpoints exist. Check the process listener and container port declaration as well as the Service YAML; a declared `containerPort` documents a port but does not itself start a listener.

### EndpointSlices are useful evidence

EndpointSlices represent network endpoints associated with a Service and scale better than a single legacy Endpoints object for larger endpoint sets. Inspect them when diagnosing traffic. If there are no slices or no addresses, inspect the Service selector and namespace. If addresses appear but readiness conditions indicate they are not ready, inspect pod readiness and application health. If ready addresses exist, investigate the target port, listener, network policy, DNS, and client protocol next.

A Service without a selector can be used with manually managed EndpointSlices in appropriate designs, including backends outside the cluster. That arrangement requires operators to maintain endpoint data. It differs from the selector-driven Service, where Kubernetes derives endpoints from matching pods. Do not expect a selectorless Service to discover pod endpoints automatically.

## How it works in practice

The checkout pods carry `app: checkout` and listen on TCP 8080. Create an internal Service on port 80 and direct it to target port 8080.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: retail
spec:
  type: ClusterIP
  selector:
    app: checkout
  ports:
    - name: http
      protocol: TCP
      port: 80
      targetPort: 8080
```

Check the object, the selector's live matches, and the EndpointSlices. Then test name resolution and application response from a client pod with the tools available in the image.

```bash
kubectl get service checkout -n retail -o yaml
kubectl get pods -n retail -l app=checkout --show-labels
kubectl get endpointslices -n retail -l kubernetes.io/service-name=checkout
kubectl describe service checkout -n retail
```

If the selector returns no pods, repair labels or the selector after confirming the intended workload. If pods match but are not ready, inspect readiness conditions and probe configuration. If ready endpoints exist, confirm that the process listens on 8080 and that the Service sends traffic to that port. Check applicable NetworkPolicies and client namespace/name when routing appears correct. This sequence narrows the fault without changing exposure type as a guess.

| Service form | Client path | Typical use |
|---|---|---|
| ClusterIP | Internal virtual IP and DNS name | Cluster-only application communication |
| NodePort | Node address and allocated node port | Environments requiring node-level exposure |
| LoadBalancer | Provider or implementation supplied address | External access where supported |
| ExternalName | DNS alias to another hostname | DNS indirection without pod proxying |
| Headless ClusterIP | DNS records for backend addresses | Peer discovery that needs individual endpoints |

:::warning Common pitfalls
- **Using a pod IP as durable configuration.** Pod addresses can change. Address the Service name for stable discovery.
- **Mixing up `port` and `targetPort`.** Clients use the Service port; backends receive traffic on the target port.
- **Assuming the selector matches by workload name.** Service selectors use labels. Inspect live pod labels.
- **Assuming a Service creates a listener.** Verify the application process binds the target port.
- **Treating DNS resolution as proof of healthy backends.** Inspect EndpointSlices and test the application response.
- **Choosing external exposure to fix an internal routing problem.** First repair selection, readiness, and port mapping.
:::

:::exam-lens Exam focus
- Choose a Service type based on whether clients are inside or outside the cluster.
- Trace `port` and `targetPort` from client to pod listener.
- Diagnose empty or unusable endpoints through selectors, readiness, and EndpointSlices.
- Distinguish a headless Service from a virtual IP Service.
- Use Service DNS names rather than unstable pod addresses for application discovery.
:::

## Summary

- A Service gives clients a stable abstraction over changing backend pods.
- Selectors and readiness determine which pods become usable endpoints.
- `port` is the client-facing Service port; `targetPort` is the backend port.
- Service types control the exposure path, while implementation details can vary by cluster.
- EndpointSlices help separate selector problems from readiness and application-port problems.

:::predict The `checkout` Service resolves in DNS and has three EndpointSlice addresses, but requests fail after a rollout. The Service exposes port 80 and targets 8080. Which evidence separates an application listener fault from a selector fault?

The three EndpointSlice addresses show that matching backends are being published, so a selector mismatch is less likely. Check endpoint readiness, then inspect whether each container process listens on TCP 8080 and compare a direct Pod request with the Service request.
:::

```oca-lab
{
  "id": "ckad-service-endpoint-trace",
  "type": "branch",
  "title": "Trace Service failure evidence",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "DNS resolves to the Service IP, but requests fail after a rollout. The Service selector returns three Pods and EndpointSlices list their addresses. What should be checked next?",
      "choices": [
        {
          "label": "Change the Service to NodePort immediately.",
          "verdict": "avoid",
          "outcome": "A new entry point leads to the same backends.",
          "explain": "Changing exposure does not repair endpoint readiness or a wrong backend port."
        },
        {
          "label": "Inspect endpoint readiness and compare the Service targetPort with the process listener in a Pod.",
          "verdict": "best",
          "outcome": "You narrow the failure to endpoint eligibility or port mapping.",
          "explain": "Existing addresses make an empty selector set unlikely. Readiness or a listener/targetPort mismatch remains plausible; continue with a direct Pod check if endpoints are ready.",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "Endpoint conditions show all three addresses ready, and the Service targets TCP 8080. What evidence now isolates the remaining fault?",
      "choices": [
        {
          "label": "Check that the process listens on 8080, then compare a direct Pod request with a Service request.",
          "verdict": "best",
          "outcome": "You can compare the same port through two paths.",
          "explain": "This distinguishes application listener behavior from Service forwarding while preserving the existing exposure model."
        },
        {
          "label": "Replace all Pod IPs with static addresses in the client configuration.",
          "verdict": "avoid",
          "outcome": "Clients now depend on short-lived Pod addresses.",
          "explain": "Pod addresses are ephemeral, and this bypasses the Service without diagnosing the failed path."
        }
      ]
    }
  }
}
```
