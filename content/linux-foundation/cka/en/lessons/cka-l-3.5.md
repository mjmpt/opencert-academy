---
id: cka-l-3.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.5]
lang: en
title: "Ingress controllers and Ingress resources"
summary: "Route external HTTP traffic with Ingress rules, TLS, and controller behavior, and distinguish it from Gateway API."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/ingress/
    title: "Ingress (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Each path in an Ingress", "longest matching path", "tls.crt"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["logical set of endpoints", "targetPort"]
  - url: https://gateway-api.sigs.k8s.io/guides/getting-started/migrating-from-ingress/
    title: "Migrating from Ingress (Gateway API)"
    checked: 2026-12-23
    expect: ["Migrating from Ingress", "HTTPRoute"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Verify two routes behind the same HTTPS entry point
The reporting team has a dashboard and a separate service for the exact path `/reports/status`. Both use the same hostname and an existing IngressClass. Create a reviewable specification and test the original hostname and paths. The change ticket needs evidence that the controller selected both backends correctly and used the intended listener certificate.
:::

## Identify the resource, class, and controller

An Ingress describes HTTP or HTTPS routing. It is an API object with rules for hosts and paths, backend references, and optionally TLS settings. An Ingress controller implements the configuration using its own managed routing infrastructure. Check how your installation associates the class with a controller before choosing `ingressClassName`. An accepted manifest can sit in the API while no component is responsible for it. IngressClass is cluster-scoped. The Ingress belongs to the application namespace and generally references Services in that namespace.

The implementation also determines how an address is allocated and which settings it supports. A managed controller might reconcile an external load balancer. A controller deployed inside the cluster might report the address of a Service that fronts it. Find the entry point specified by your installed implementation. If the class is wrong for the application, a healthy controller of another class does not establish that the Ingress was reconciled. A default IngressClass can be configured, but explicit selection makes the intended ownership visible for this ticket.

Check whether the requested entry point is public or private in the actual deployment configuration. A host field in a routing rule selects traffic addressed to that hostname. Assigning the hostname in the manifest does not create its DNS record, establish network access, or add application authentication. The change ticket should identify who owns the DNS update, certificate issuance and allowlist for the intended clients. Confirm the application owner has approved the required exposure before testing the public route. For this staging example, use the authorized client and address even when production has the same hostname pattern.

Ingress routes HTTP and HTTPS. A Service has a different role and can expose a transport endpoint or connect to a set of Pods. For this application the Ingress chooses the Service using HTTP routing rules. The Service's referenced port selects its own network path to the eligible backends. Reading the Ingress yields the Service names and ports, while reading the Service and slices yields the actual backend connectivity evidence.

## Give the two backends deliberate path rules

The [Kubernetes Ingress reference](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/ingress/#path-types) shows an explicit `pathType` on each path and distinct Service ports. The YAML adapts that example to two existing Services in `reports` and an installed class called `reports-ingress`. The two referenced Services expose Service port 80. The TLS Secret `reports-edge-tls` is managed by the cluster's approved certificate process in the same namespace. The manifest contains only the Secret name.

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: reports
  namespace: reports
spec:
  ingressClassName: reports-ingress
  tls:
    - hosts:
        - reports.example.com
      secretName: reports-edge-tls
  rules:
    - host: reports.example.com
      http:
        paths:
          - path: /reports/status
            pathType: Exact
            backend:
              service:
                name: reports-status
                port:
                  number: 80
          - path: /reports
            pathType: Prefix
            backend:
              service:
                name: reports-dashboard
                port:
                  number: 80
```

Prefix matching is by slash-delimited path element. `/reports` matches `/reports/` and `/reports/daily`. It does not match `/reports-v2`. Exact matching is literal and case sensitive. `/reports/status/` does not match the Exact rule as written, so it can still go to the dashboard's Prefix rule. In a single Ingress with multiple applicable rules, the longest match wins. If the matching path strings are equally long, Exact takes precedence over Prefix. The third path type, ImplementationSpecific, delegates matching semantics to the class implementation. Use the explicit standardized type to make the expected result reviewable.

When checking a backend reference, read its Service port rather than copying the container port from a Deployment. A Service can expose 80 and forward to a container on 8080. Configuring the Ingress to use 8080 would then refer to a different or missing Service port. If you choose a port name, match the name on the Service's port entry. Then trace the Service target into its EndpointSlices and the application listener. For the ticket, do this for both Services. The fact that the status backend uses a given port does not constrain the dashboard backend's target port.

| Request for the configured host | Expected rule in the sample |
|---|---|
| `/reports/status` | Exact status rule |
| `/reports/status/` | Dashboard prefix rule |
| `/reports/daily` | Dashboard prefix rule |
| `/reports-v2` | Neither rule |

A path match does not specify a rewrite. Check what path the target application actually serves. A rewrite feature expressed through controller annotations is implementation-specific. Rely on supported documented settings where the application needs a rewrite. The no-match result can depend on other rules and the implementation's default backend, so validate the returned application identity or route outcome for the test host.

## Check the live certificate and the route from the client side

TLS configuration pairs the hostname with a Secret containing the certificate and key. Use the hostname clients will request in the TLS configuration and host rule. In a shared listener, TLS uses Server Name Indication for host selection when supported. An HTTP Host header sent to a different HTTPS hostname is insufficient to validate the right certificate. Run the test with the intended hostname in the URL from a permitted client. Verify trust and hostname validation with the environment's normal trust store. Keep private key contents out of the ticket.

```bash
kubectl get ingressclass reports-ingress
kubectl -n reports describe ingress reports
kubectl -n reports get service reports-status reports-dashboard
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-status
curl --max-time 5 --resolve reports.example.com:443:192.0.2.40 https://reports.example.com/reports/status
curl --max-time 5 --resolve reports.example.com:443:192.0.2.40 https://reports.example.com/reports/daily
```

Use the assigned staging address in place of the reserved documentation address. The DNS override allows testing a known endpoint with the expected hostname before switching DNS. Run the ordinary DNS route as well after publication. If the host resolves to the intended address but the TLS handshake fails, inspect the listener certificate and trust path. If TLS succeeds but the status route reaches the dashboard, inspect the host, path and controller's admitted configuration. If only one of the selected backends returns an error, inspect the Service and slices for that backend and compare a permitted internal health request. An accepted Ingress does not prove that the backend application has started or that the published address is reachable to the intended clients.

Save the exact requested path, HTTP status, and a response detail that distinguishes the two backends. A redirect can hide which rule sent the initial reply if the test client automatically follows it. Inspect the first response separately when the application or controller is configured to redirect. Then continue the expected client workflow through the permitted route.

## Keep the behavior measurable during a migration

The [Gateway API migration guide](https://gateway-api.sigs.k8s.io/guides/getting-started/migrating-from-ingress/) explains the mapping from Ingress routing to Gateway and HTTPRoute. Capture the host, paths, TLS expectations, backend ports and controller-specific options before changing the implementation. A replacement route should preserve each required behavior intentionally. Use the original test paths plus the no-match path as a before-and-after check. Include the current IngressClass and application ownership in the ticket so the platform team can tell which controller is responsible for serving each endpoint.

:::exam-lens Verify class, request host, path type, and backend port
Distinguish the controller's entry point from the Services behind its rules. Verify the expected user request and certificate against the chosen host after the controller reconciles the Ingress.
:::
