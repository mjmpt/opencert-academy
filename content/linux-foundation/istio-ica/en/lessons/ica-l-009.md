---
id: ica-l-009
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-1
lang: en
title: Publish mesh services through an ingress gateway
summary: Route a public hostname through an Istio ingress gateway to an internal Kubernetes
  service.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/ingress-control/
  title: Istio Ingress Gateways
  checked: '2026-12-13'
  expect:
  - Istio ingress gateways
  - Gateway configuration
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/secure-ingress/
  title: Secure Ingress Gateway
  checked: '2026-12-13'
  expect:
  - Secure Gateways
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
A regional health services company moves its appointment API into Kubernetes. The application team can reach the `appointments` service from a test pod, but external clients receive a load balancer response with no application route. The change ticket asks for `api.example.test` to reach the service over HTTPS while preserving a clear boundary between network exposure and application routing.
:::

## What you need to know

### The gateway and route have separate jobs

An Istio ingress gateway is a proxy at the mesh edge. Its Kubernetes workload and service provide a point at which outside traffic can enter. A `Gateway` resource configures the listener, including accepted hosts, ports, and the transport security mode. A `VirtualService` describes how matching requests move onward. In the common HTTP case, it matches a host and optional URI, then names a Kubernetes service destination and port. Treat these objects as a pair: a listener without a route can accept a connection without selecting the intended backend, while a route that is not attached to an applicable gateway does not create public reachability by itself.

The gateway deployment and service may already have been installed by an Istio profile or a platform team. Installing Istio and configuring an application route are separate activities. Before creating resources, inspect the cluster for the ingress gateway service and learn which external address or DNS name the platform exposes. The name `istio-ingressgateway` is common in examples but should not be assumed in every installation. A cloud load balancer, on-premises address, firewall, and DNS record all sit outside the route configuration and must point traffic to the actual gateway service.

### Host matching is an operational contract

The host value is matched across the gateway listener and the route. A gateway can accept a hostname such as `api.example.test`; a VirtualService can then bind that hostname and refer to the gateway by namespace and name. Inconsistent hosts often look like a network fault because the TCP connection succeeds but Envoy returns a default response. Include the host header in probes and verify that the DNS record resolves to the gateway address. For HTTP routing tests before DNS changes, `curl` can supply the expected `Host` header explicitly.

A route destination is a service name, not a pod address. Kubernetes service discovery gives the proxy a stable target while pods change during scaling and deployment. Use the service's fully qualified name when the route resides in another namespace or when explicit scope makes review easier. Select the service port declared by Kubernetes, not a container's unrelated target port. The service port is the stable interface that the route should use.

### TLS termination belongs at a deliberate boundary

For HTTPS termination at the gateway, configure a TLS listener and reference a Kubernetes Secret containing the certificate and key in the gateway's namespace. The listener's credential name must match the Secret name. The route then handles the decrypted HTTP request. This design centralizes edge certificates and allows HTTP path routing after decryption. If policy requires encryption all the way to the workload, configure the upstream connection and workload policy deliberately as well. Edge TLS does not itself prove that every hop inside the cluster is encrypted.

The certificate must cover the hostname clients use. A syntactically valid Secret with a certificate for another name still produces client errors. Certificate rotation is an operational change: prepare the replacement, verify the expected secret namespace and name, and observe gateway configuration after updating it. Do not place private key material in a lesson, ticket, or source repository. Use the platform's secret handling procedure.

### Gateway API and Istio APIs

Istio supports its own `Gateway` and `VirtualService` APIs and also supports Kubernetes Gateway API. The installed controller, team conventions, and required routing features determine which interface to use. Avoid defining competing routes for the same host without understanding precedence and ownership. An organization can standardize on one API for application teams while the platform team owns gateway infrastructure. The important operational split remains: a listener controls how traffic enters; a route controls where matching traffic goes.

| Configuration | Primary responsibility | Typical owner |
|---|---|---|
| Gateway workload and Service | Provide the edge proxy and reachable address | Platform team |
| Istio Gateway resource | Configure listener, hosts, ports, and TLS mode | Platform or network team |
| VirtualService | Match host or URI and select backend | Application team |
| DNS and external firewall | Deliver client packets to the gateway | Network team |

## How it works in practice

Assume the ingress gateway already runs in `istio-system`, the app service runs in `appointments`, and the TLS secret `api-example-test-credential` is present in the gateway namespace. First inspect the gateway service and its external address. The exact address field depends on the Kubernetes environment, so confirm whether the Service has an external IP or hostname before editing public DNS.

Create a listener for HTTPS and an HTTP route. The following objects intentionally use a fully qualified service name, which makes the cross-namespace destination explicit.

```yaml
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: appointments-edge
  namespace: istio-system
spec:
  selector:
    istio: ingressgateway
  servers:
  - port:
      number: 443
      name: https
      protocol: HTTPS
    hosts:
    - api.example.test
    tls:
      mode: SIMPLE
      credentialName: api-example-test-credential
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: appointments-api
  namespace: appointments
spec:
  hosts:
  - api.example.test
  gateways:
  - istio-system/appointments-edge
  http:
  - match:
    - uri:
        prefix: /v1
    route:
    - destination:
        host: appointments.appointments.svc.cluster.local
        port:
          number: 8080
```

Apply the manifests using the team's deployment workflow, then inspect both resources. Check that the selector on the Gateway matches labels on the intended ingress gateway pods. If it selects no pods, Istio cannot program the listener where expected. Check that the VirtualService names the Gateway in `istio-system`, because the route resource lives in a different namespace. Check the `appointments` Service and confirm it exposes port 8080. A route can be accepted by Kubernetes while still referring to an unavailable or incorrectly named service.

Test in layers. First resolve the external DNS name and connect to the gateway address. Then send a request whose host is `api.example.test` and whose path begins with `/v1`. Confirm the response from the application and inspect gateway access logs or proxy configuration when it fails. If DNS is not ready, preserve TLS hostname verification while testing by using a client option that maps the host to the gateway address. Avoid disabling certificate verification as a routine test, since that hides certificate name and trust problems.

If the load balancer is healthy but the app does not receive traffic, inspect the route's host and gateway binding, then inspect the backend service endpoints. If a browser reports a certificate error, check the certificate SANs and the credential reference before changing the VirtualService. If an unknown route response appears, compare the request's host and path with the listener and route matches. These checks isolate layers instead of changing DNS, TLS, and service routing together.

```oca-lab
{
  "id": "ica-l-009-decision-lab",
  "title": "Trace and verify the service change",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The external request reaches the gateway, the certificate is valid, but the application route is absent. What do you inspect?",
      "choices": [
        {
          "label": "Compare host, listener, gateway binding, path, and destination.",
          "verdict": "best",
          "next": "second",
          "outcome": "You can pinpoint the missing gateway binding.",
          "explain": "Reachability and TLS are established; route attachment or match is the likely gap."
        },
        {
          "label": "Change DNS and replace the valid certificate.",
          "verdict": "avoid",
          "outcome": "The same path still misses the route.",
          "explain": "DNS and certificate changes do not fix a route binding."
        }
      ]
    },
    "second": {
      "prompt": "The VirtualService references the gateway without its namespace and matches /v2. What is the focused fix?",
      "choices": [
        {
          "label": "Increase replicas without fixing the binding or path.",
          "verdict": "avoid",
          "outcome": "More pods wait for traffic that never arrives.",
          "explain": "A path must match before replicas can receive traffic."
        },
        {
          "label": "Bind to istio-system/appointments-edge and add the intended /v1 match to the correct Service port.",
          "verdict": "best",
          "outcome": "The gateway can now route the intended path.",
          "explain": "The binding attaches the route to the listener. Replay the path and check the destination."
        }
      ]
    }
  }
}
```

:::predict The load balancer accepts TCP on 443 and presents a certificate valid for api.example.test, but a request with that Host header to /v1/appointments returns the gateway default response; the appointments Service has ready endpoints on port 8080. Which configuration evidence should be checked first?
Check that the HTTPS Gateway listener accepts api.example.test, that the VirtualService host matches exactly, that its gateways field names istio-system/appointments-edge, and that the /v1 route targets appointments.appointments.svc.cluster.local on Service port 8080. The evidence already supports network reachability, certificate selection, and backend endpoint health. The likely fault is the listener-to-route binding or match, so changing DNS or replacing the certificate would not address it.
:::

:::warning Common pitfalls
- **Creating only a VirtualService.** It does not create an externally reachable proxy. Confirm a gateway workload, service, and listener exist.
- **Using mismatched hostnames.** Align DNS, the listener host, route host, and certificate names.
- **Selecting the wrong gateway pods.** Check actual labels before choosing the Gateway selector.
- **Routing to a pod IP.** Use the Kubernetes Service so endpoint changes remain transparent.
- **Using a container port in place of the Service port.** Read the Service manifest and target the declared service port.
- **Assuming edge TLS covers internal hops.** Assess and configure the in-mesh connection separately when required.
:::

:::exam-lens Exam focus
- Distinguish the gateway listener from the route that selects a backend.
- Trace public reachability from DNS and load balancer through listener and service destination.
- Diagnose a host mismatch separately from a backend endpoint problem.
- Identify the namespace and certificate credential requirements for TLS termination.
:::

## Summary

- The ingress gateway provides the edge proxy; a Gateway configures its listener.
- A VirtualService binds a host and gateway, then routes requests to a Kubernetes Service.
- DNS and external network controls must reach the gateway's actual address.
- HTTPS termination requires a matching host and usable certificate credential.
- Test the listener, route, service, and endpoints as separate layers.
