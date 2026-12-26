---
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
lang: en
origin: ai-draft
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: ckad-l-5.3
objective_ids:
- ckad-5.3
title: Route HTTP traffic with Ingress rules
summary: Configure host and path rules, select an ingress controller, and trace requests
  through Service backends.
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: Ingress (Kubernetes)
  checked: '2026-12-12'
  expect:
  - map traffic to different backends based on rules
  - pathType
  - ingressClassName
- url: https://kubernetes.io/docs/concepts/services-networking/ingress-controllers/
  title: Ingress Controllers (Kubernetes)
  checked: '2026-12-12'
  expect:
  - You need to select at least one ingress controller
  - there must be an ingress controller running
---
:::brief Scenario
A regional retailer is splitting its storefront into a catalog and checkout service during a scheduled release. The cluster team must publish both services through one public entry point, route requests by hostname and URL prefix, and keep the existing `/` route pointed at the catalog. A browser request reaches the load balancer but returns its default backend page, so the change needs both correct Ingress rules and a functioning controller.
:::

## What you need to know

### Ingress describes HTTP routing intent

An Ingress is a Kubernetes API object for external HTTP and HTTPS access to Services. It describes host and path rules, plus optional TLS configuration. A rule maps matching requests to a backend Service and port. The object is declarative: it records the desired routing configuration in the API. It does not itself accept connections, allocate an address, configure a cloud load balancer, or run a proxy. A controller watches the object and implements that intent using a specific ingress implementation.

This split matters when an object exists but traffic does not arrive. `kubectl get ingress` proves the API accepted the object. It does not prove that a controller has selected it, published a usable address, or can reach the backend. Treat the Ingress manifest as one part of a path: client DNS and network reachability lead to the controller, the controller evaluates host and path, and the selected backend Service routes to ready Pods.

Ingress is aimed at HTTP and HTTPS behavior such as hostnames, URL paths, and TLS termination. A Service of type `LoadBalancer` exposes a Service through an external load balancer when the environment supports that integration. It does not provide Ingress's shared HTTP host and path rules. A NodePort exposes a port on cluster nodes. It is useful for some environments and labs, but it does not express virtual-host routing. Select based on the interface the application needs, not on the fact that both objects may be involved in external traffic.

### Controllers make the API object effective

The cluster must have an ingress controller running and configured. Different controllers have different installation steps, annotations, supported features, and operational behavior. The `ingressClassName` field associates an Ingress with an IngressClass. The class identifies the controller implementation intended to handle it. Check the cluster's available classes and the controller's instructions rather than copying an annotation from another implementation.

A missing class can leave an Ingress unhandled, depending on cluster configuration and controller behavior. An address field can also be empty while a controller has not published an address, or because the environment's implementation does not populate it as expected. Neither condition is repaired by changing the backend path blindly. First establish which controller should serve the object and whether it has observed it.

The Kubernetes documentation now recommends Gateway instead of Ingress for new development. Ingress remains a stable API, but its API is frozen: Kubernetes does not plan to add new capabilities to it. When a task specifically asks you to create or debug Ingress rules, work with that API and the installed controller. For a new platform design outside the task, evaluate Gateway and its implementation separately.

### Host and path matching select a backend

A rule can specify a host and a list of HTTP paths. A host allows one public endpoint to route requests for different DNS names. A hostless rule can match requests regardless of hostname, subject to the controller's behavior and other rules. A path can route a prefix such as `/shop` or an exact path such as `/healthz`. `pathType` is required for each path. The standard values are `Exact`, `Prefix`, and `ImplementationSpecific`; the last delegates interpretation to the selected controller.

`Prefix` matching is path-element based. For example, `/shop` matches `/shop` and `/shop/cart`, but not `/shopping`. This distinction prevents a common accidental overlap. `Exact` matches the path exactly, including its case. Do not assume arbitrary regular-expression behavior from `Prefix`; controller-specific path features are configured separately and may use implementation-specific settings.

Rules are evaluated for the request's host and path. If multiple rules could match, the Ingress documentation describes precedence, while implementations may have details to check in their own documentation. For routine exam tasks, avoid ambiguous overlaps: make the host and path conditions explicit, and test the requested URL. A route matching `/` can become a broad fallback, so place specific application paths in the manifest and confirm that the intended backend receives each test request.

### Backends point to Services, not Pods

An Ingress backend names a Service and a port exposed by that Service. It does not point directly to a Pod IP or container port. The Service provides a stable endpoint while Pods are replaced or scaled. The Service port must exist, and its selector or other endpoint mechanism must direct traffic to the intended workload. A correct Ingress paired with a Service that has no endpoints still fails at runtime.

Check the chain in order: the Ingress backend Service name and port, the Service's ports and selector, EndpointSlices or endpoints, then the Pods' readiness and application listener. This makes diagnosis faster than editing the route based on a generic 404 or 503. A controller-generated default backend response often indicates no rule matched, whereas a matched route with an unhealthy backend can fail later in the chain. Exact response behavior depends on the controller, so use its logs and documentation when the symptom is implementation-specific.

### TLS configuration is associated with a host

An Ingress can include TLS configuration that names hosts and a Secret containing certificate data. The Secret is normally in the same namespace as the Ingress. The TLS host should correspond to a host used by a rule, and the controller must support and observe the configuration. TLS commonly terminates at the ingress controller, after which traffic to the backend may use a separate protocol and security design. Do not assume that specifying a TLS Secret automatically encrypts every hop inside the cluster.

For an application whose browser traffic must use HTTPS, verify the certificate served by the controller and test the actual DNS name. A Secret existing in the namespace is not enough: the Ingress must reference it correctly, the certificate must cover the requested name, and the controller must be configured to use it. Keep certificate material out of command history and lesson examples. In a timed task, focus on the required Secret reference and rule host, then verify the controller's reported state.

### Separate API validation from traffic validation

Kubernetes validates the resource shape and admission rules when applying an Ingress. Successful `kubectl apply` confirms that the API server accepted the resource. The controller reconciles it asynchronously. Inspect the resource after applying, check events, review controller status and logs where available, and send a request with the target Host header. Then verify which backend answered. This separates syntax errors, controller selection issues, rule mismatches, and Service endpoint problems.

## How it works in practice

The retailer's namespace already contains `catalog` and `checkout` Services. Each Service exposes port 80 and selects ready Pods. The installed controller's class is `public-edge`, confirmed with `kubectl get ingressclass`. Create two host-specific prefix routes and one catalog root route. The example uses the stable `networking.k8s.io/v1` API.

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: storefront
  namespace: retail
spec:
  ingressClassName: public-edge
  rules:
  - host: shop.example.test
    http:
      paths:
      - path: /checkout
        pathType: Prefix
        backend:
          service:
            name: checkout
            port:
              number: 80
      - path: /catalog
        pathType: Prefix
        backend:
          service:
            name: catalog
            port:
              number: 80
      - path: /
        pathType: Prefix
        backend:
          service:
            name: catalog
            port:
              number: 80
```

Save the manifest as `storefront.yaml`. Inspect the namespace and class before applying so a typo does not create a route in the wrong place or target a nonexistent class.

```bash
kubectl get ingressclass
kubectl get service -n retail
kubectl apply -f storefront.yaml
kubectl get ingress storefront -n retail -o wide
kubectl describe ingress storefront -n retail
```

The manifest is namespaced, so the `retail` namespace is explicit. Check that the class name is present in `kubectl get ingressclass`. Confirm that both Service names and their port 80 are valid. After applying, inspect events and the controller's published address if the implementation reports one.

Test routing from a client that can reach the controller. If DNS is not yet pointed to the controller address, curl can send the Host header directly to a reachable address. Replace the example address with the actual address from the environment.

```bash
curl -i -H 'Host: shop.example.test' http://192.0.2.40/catalog
curl -i -H 'Host: shop.example.test' http://192.0.2.40/checkout
curl -i -H 'Host: shop.example.test' http://192.0.2.40/shopping
```

The first request should reach catalog, the second checkout, and `/shopping` should follow the root catalog route in this example. The path distinction matters: `/catalog` is a prefix, while a more specific matching path can be added if the application needs different behavior. Use application response markers or controller access logs to prove which backend answered, not only an HTTP status code.

If a request reaches the controller but returns a default page, confirm the Host header and path, then check whether the Ingress class is handled by the running controller. If the route is selected but the response is an upstream failure, inspect Service endpoints and Pod readiness. Keep the tests narrow: one request per rule, with an unmatched host as a negative control when useful.

| Exposure choice | Routing model | Typical fit | Main check |
|---|---|---|---|
| Ingress | HTTP or HTTPS host and path rules to Services | Several web applications share an entry point | Controller class and backend Service |
| LoadBalancer Service | External load balancer for one Service | A Service needs its own external endpoint | Cloud or platform integration and Service status |
| NodePort Service | Port exposed on cluster nodes | Controlled environments that route to node addresses | Node reachability and allocated Service port |
| Gateway API | Listener and route resources with role separation | New designs needing an evolving routing API | Installed Gateway implementation and supported features |

:::warning Common pitfalls
- **Assuming the Ingress object is the proxy.** It only declares routing. Verify that a controller is installed and handling its class.
- **Using the wrong class name.** A valid object can remain unhandled. Compare `ingressClassName` with the cluster's IngressClass resources.
- **Pointing the backend at a container port.** The Ingress backend names a Service and Service port. Confirm that Service maps traffic to the workload.
- **Treating Prefix as a raw string prefix.** `/shop` does not match `/shopping` under path-element Prefix semantics. Test boundary paths explicitly.
- **Debugging only the manifest.** A route can be correct while its Service has no ready endpoints. Follow the request through the Service to Pods.
- **Assuming TLS secures every hop.** Ingress TLS configuration concerns the controller-facing connection. Verify backend transport separately when required.
:::

:::exam-lens Exam focus
- Identify the Ingress object fields for host, path, path type, class, and Service backend.
- Distinguish Ingress routing from Service exposure types.
- Recognize that a controller is required for the resource to affect traffic.
- Match request host and path to the intended backend, including Prefix boundaries.
- Verify the Service and its endpoints when a matching route does not reach the application.
:::

## Summary

- Ingress declares external HTTP and HTTPS routing rules; a controller implements them.
- Set `ingressClassName` to the intended controller class when the cluster uses one.
- Each backend references a Service name and Service port, not a Pod address.
- `Exact` and `Prefix` define different path matches; Prefix follows path elements.
- Successful apply is only API validation. Prove behavior with a request to the controller.
- Ingress remains stable, while Kubernetes recommends Gateway for new development.

:::predict A request to `/shopping` reaches the ingress controller and returns the catalog response, while `/checkout` returns a controller default page. The Ingress has a `/checkout` Prefix path and a catalog `/` path. Which evidence best separates rule selection from backend health?

Send a request with the exact configured Host header and inspect controller access or event evidence for the selected rule. Then inspect the checkout Service and EndpointSlices. A default page suggests no rule matched; a matched checkout route with unavailable endpoints points later in the backend chain.
:::
