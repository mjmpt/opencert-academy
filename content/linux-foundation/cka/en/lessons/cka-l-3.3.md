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
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/
    title: "Use a Service to Access an Application in a Cluster (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubectl expose deployment hello-world", "NodePort"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A temporary integration partner needs access to a service
The receipts team runs an API on Kubernetes. Other applications already reach it inside the cluster. A migration team requests access from a controlled network for a short test, and the platform owner asks what would change if the service later needed a load balancer. Trace the application port, Service port, and external entry point before choosing what to expose.
:::

## Choose who needs to reach the application

Pod IP addresses can change during rollouts and recovery. A Service gives callers an address and port whose lifetime does not depend on a particular Pod. For a Service with a selector, Kubernetes associates matching Pods in the same namespace with the Service through EndpointSlices. During a rollout the selected backends can change while the Service name remains the same. A Service reads labels to find candidates and uses endpoints to discover addresses. A correct-looking selector can still select Pods that are not ready or containers that are not listening on the expected port.

Use `ClusterIP` when ordinary in-cluster access meets the requirement. It supplies a virtual ClusterIP and is the default `type`. A NodePort Service also has a ClusterIP. It exposes the same Service through a designated port at eligible node addresses. The control plane can assign a free port within the configured range. The upstream default range is 30000 to 32767, though cluster operators can choose another range. Reachability still depends on the network path, firewall rules and the addresses the cluster uses for NodePort.

`LoadBalancer` asks an implementation to provision load balancing for the Service and publish status. This normally involves a cloud provider or an installed controller. A LoadBalancer Service can receive a private address in an appropriately configured setup. Check the provider and configuration before describing the exposure as public. Some implementations use allocated node ports behind the load balancer. Kubernetes also supports disabling that allocation for a compatible implementation which routes directly to Pods. A Service object alone cannot provision an external address where the cluster has no working implementation.

| Type | Typical client entry point | Evidence to record |
|---|---|---|
| `ClusterIP` | Service DNS name and Service port from inside the cluster | ClusterIP, selector, EndpointSlices, and a request from an approved client Pod |
| `NodePort` | An allowed node address and the allocated node port | `spec.ports[*].nodePort`, node address, permitted network path, and one representative request |
| `LoadBalancer` | Provider-assigned address or hostname and the exposed port | `status.loadBalancer.ingress`, controller or provider evidence, and downstream target health where applicable |

:::predict The service listens on port 80. The application container listens on port 8080. The assigned node port is 30007. Which port does the in-cluster caller use? Which port does the approved external NodePort caller use?
The in-cluster caller uses the Service name or ClusterIP on port `80`. The approved external caller uses a reachable node address on `30007`. Kubernetes forwards to the application container port `8080`; that is the backend port.
:::

## Map the three ports in the vendor NodePort example

The example adapts the [NodePort Service manifest from the Kubernetes Service reference](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/#type-nodeport). It uses the upstream sample node port, changes names and Service ports for the ticket, and uses a named application port. The workload in the `receipts` namespace must label its Pods `app.kubernetes.io/name: receipts-api`, declare a container port named `http` corresponding to TCP port 8080, and run a process listening on that port. Use the example on a practice cluster you administer. The static node port needs to be available within the cluster's configured range.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: receipts
  namespace: receipts
spec:
  type: NodePort
  selector:
    app.kubernetes.io/name: receipts-api
  ports:
    - name: web
      port: 80
      targetPort: http
      nodePort: 30007
```

The internal application uses the Service endpoint on port 80. The approved node address uses port 30007 for the NodePort path. The endpoint port resolves to the number associated with `http` on each matching Pod. If the Service omits `targetPort`, Kubernetes uses the value of `port`. A named target port is useful when workload revisions maintain the port name but listen on different numbers. Declaring a container port or giving it a name does not make the application listen there. Check the process or a successful request if the endpoints exist and the connection is refused.

For a new internal-only deployment, use `type: ClusterIP` and omit `nodePort`. Do the migration test with a network path approved for that temporary access. For LoadBalancer, choose a supported provider configuration and check both the reported address and provider status. The lab [Service access task](https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/) also demonstrates how to expose an existing Deployment with `kubectl expose`. Use that command for a new Service and first inspect which labels and port you want it to use. The manifest above keeps those connections visible for review.

## Verify the backend and client network paths independently

Use these diagnostic commands from a configured `kubectl` context. They are read-only and use the names and selector from the example. The in-cluster client probe should reach the Service name on port 80. The cluster domain can vary. A short Service name resolves within the namespace of the client Pod, while the namespace-qualified name `receipts.receipts` can be used from another namespace with ordinary Kubernetes resolver configuration.

```bash
kubectl -n receipts describe service receipts
kubectl -n receipts get pods -l app.kubernetes.io/name=receipts-api -o wide
kubectl -n receipts get endpointslice -l kubernetes.io/service-name=receipts -o yaml
kubectl -n receipts get service receipts -o jsonpath='{.spec.ports[0].nodePort}{"\n"}'
```

Start by confirming the Service type, selector and port mapping. Empty results from the Pod selector check suggest a label or namespace issue. A Pod match followed by an EndpointSlice without a usable destination calls for checking readiness, termination, and the named target port. When the destination appears healthy but requests from an authorized node network fail, compare that route with an in-cluster request. An internal success paired with an external failure makes firewall rules, eligible node addresses, and upstream routes useful checks before changing a label or container image.

Record which connection failed. A DNS failure from an in-cluster client can occur before any request reaches the Service. A timeout after resolving the name can have a different cause, including routing or packet filtering. A response from a different application can point to overly broad labels even though the Service works at the network layer. Compare each endpoint's address with the intended Pod's labels and application response. For this ticket the receipt API should return its own health or test response on the Service port, which ties connectivity to the expected backend.

The [official example](https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/#creating-a-service) checks the selected NodePort from a client using the node address. Repeat that check against your authorized practice node and compare it with the address the actual migration client can reach. If the external traffic policy is Local, nodes without a local endpoint may not serve the traffic. Observe which node and port were used rather than assuming any one response covers every node. If the integration needs only one private route, record which routes should be accepted and test the scope from the expected client networks.

:::exam-lens Distinguish exposure, selectors, and ports
Pick the Service type for the client entry point. Confirm which Pods match the selector and which endpoint port is usable. Compare the saved cluster state with requests from both the appropriate internal and external network.
:::
