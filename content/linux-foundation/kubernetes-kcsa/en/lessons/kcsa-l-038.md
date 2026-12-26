---
id: kcsa-l-038
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.6
lang: en
title: Protect paths into and through a Kubernetes cluster
summary: Select transport protections and exposure patterns for API, workload, and
  external traffic while tracing each trust boundary.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Transport security
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Service (Kubernetes)
  checked: '2026-12-13'
  expect:
  - WebSocket over TLS
  - TLS servers will not be able to provide a certificate matching the hostname
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: Ingress (Kubernetes)
  checked: '2026-12-13'
  expect:
  - An API object that manages external access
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
A payroll provider moves a customer portal into a Kubernetes cluster and connects it to a managed database outside the cluster. A penetration test finds a public API endpoint with a broad network path to worker nodes, plus an internal service that still accepts unencrypted traffic. The platform team must map each connection, protect the relevant boundary, and avoid assuming that one TLS setting secures every hop.
:::

## What you need to know

Secure connectivity combines network reachability, peer identity, transport protection, and authorization. These are separate controls. A firewall or cloud security group can restrict which addresses reach a listener, but it does not prove which application is on the other end. TLS can protect a connection and authenticate a peer when certificates are validated, but it does not decide which Kubernetes API actions that peer may perform. NetworkPolicy can limit Pod traffic when the cluster networking implementation enforces it, but it does not replace application authentication or TLS.

Start by drawing the actual flows. A typical request can travel from a user to a load balancer, to an Ingress controller, to a Kubernetes Service, then to one or more Pods. The Service provides a stable endpoint for a set of Pods. An Ingress resource describes HTTP routing from outside the cluster to Services, while an Ingress controller implements that behavior. Neither object by itself guarantees that every segment is encrypted. The controller’s listener, its upstream connection to a Service, and the Pod’s own listener are separate connection legs with separate configuration.

For Kubernetes API traffic, the API server is protected by TLS. Clients validate the API server certificate and may present a client certificate as one authentication method. Restricting network access to the API endpoint reduces exposure, but operators still need sound authentication and authorization. Avoid publishing administrative API access broadly for convenience. Prefer controlled administrative paths, identity-aware access, and narrow source ranges appropriate to the environment. Confirm that the load balancer or proxy preserves the intended endpoint identity and does not create an unverified alternate path.

For application traffic, decide where TLS terminates. If a cloud load balancer terminates client TLS, traffic from that point to the Ingress controller may be plain or protected separately. If the controller terminates TLS, its certificate must cover the hostname clients use. An upstream TLS connection can protect the next hop, but the upstream server name and trust bundle must also be correct. End-to-end encryption is a design property across all hops, not a label attached to an Ingress object.

| Connection pattern | Typical role | Questions to verify |
|---|---|---|
| Client to external load balancer | Public or partner entry | Which names and certificates are served? Which sources may connect? |
| Load balancer to Ingress controller | Edge forwarding | Is this hop encrypted? Which address and port are reachable? |
| Ingress controller to Service or Pod | Application routing | Is upstream TLS configured and validated? Does the target name match? |
| Pod to Pod | East-west service traffic | Which workloads may connect? Is identity authenticated? |
| Pod to external database | Egress to managed service | Is destination access narrow? Does the client validate server identity? |
| Administrator to API server | Cluster control | Is the endpoint restricted and its certificate trusted? |

NetworkPolicy provides a way to express allowed ingress and egress for selected Pods. A policy only has effect when the network plugin supports and enforces NetworkPolicy. Review the selectors carefully because labels determine the selected workloads. In many operational designs, a default-deny policy is paired with explicit allowances for DNS, required application peers, and approved egress. A policy that blocks all egress without accounting for name resolution or dependencies may cause an outage. A policy that allows every Pod in a namespace may be broader than the business trust boundary.

Secure connectivity also depends on naming and certificate lifecycle. Clients connect using names, and TLS verification checks certificate identity against those names. A route that forwards a request to the wrong host can produce a mismatch even when the certificate chain is trusted. Service discovery names, external DNS records, gateway configuration, and certificate SAN entries should be reviewed together. Plan renewals before expiry and verify that new credentials are available to every replica before old credentials are removed.

## How it works in practice

For the portal, the team inventories listeners and paths from the public load balancer to the application. It documents the protocol and identity used on each hop, then assigns an owner to every certificate and network rule. The external name `payroll.example.net` is checked against the certificate presented to browsers. The controller’s upstream configuration is tested against the application’s DNS identity if TLS continues beyond the edge. For the database, the application uses the provider’s documented endpoint and validates its certificate chain instead of merely opening an egress port.

Apply reachability controls at the correct layer. Restrict the public load balancer to intended ports. Limit administrative API reachability to managed access paths. Use cluster network controls and NetworkPolicy to constrain workload traffic. Verify enforcement with a safe test Pod and connection checks that reflect the policy. Inspect both ingress and egress rules, including DNS and monitoring flows. Keep policy changes in a reviewed change window because an overly broad allow rule can silently erase isolation, while an incomplete deny rule can interrupt service discovery or health reporting.

An Ingress manifest is not a firewall. It is an API object consumed by a controller, and the controller’s configuration determines actual behavior. Likewise, a Kubernetes Service is not encryption. It gives clients a stable way to reach selected backends. If a service mesh is used, it may add workload identity and mTLS, but operators must still understand the mesh control plane, certificate issuance, policy, and any traffic that bypasses the sidecars or proxies. Do not infer protection for a path simply because the cluster has a mesh installed.

Troubleshoot failures layer by layer. First confirm DNS resolution and routing to the intended listener. Then inspect the presented certificate, chain, name, validity, and trust bundle. Next verify that the application protocol and upstream settings agree. Finally confirm the caller’s application identity and permissions. A timeout usually points toward reachability or filtering, while a certificate verification error points toward identity or trust configuration. These signals are useful, but logs and packet observations should confirm the cause before a production change.

During a migration, retain a precise rollback plan. Changing a public route, certificate, or NetworkPolicy can affect many clients at once. Stage the new certificate and trust bundle, validate a representative client, then switch routing in a controlled manner. Keep the prior configuration available until the new path is proven. Record the expected source, destination, protocol, identity, and owner so the next operator can tell whether a requested exception is legitimate.

### Trace an internal API denial

A review traces an external request through an ingress endpoint to a frontend Pod and then to an internal API. The ingress record shows a successful request, the frontend health check is green, and the API log shows a denial for the frontend’s service identity. A network engineer suspects the external firewall because the request began outside the cluster. The internal denial occurs after the frontend handled the request, so the evidence places the failure at the service identity or authorization boundary. Verify the identity used on the internal call and the API policy. Preserve the external path and firewall configuration until evidence shows a failure there.

:::predict At which trust boundary does the evidence place the denial?
The denial is at the internal API authorization boundary: ingress accepted the request and the frontend is healthy, while the API records a denial for the frontend identity. Verify that identity and its permitted API action rather than changing the external firewall.
:::

:::warning Common pitfalls
- **Assuming TLS covers every hop.** Mark each connection leg and configure transport protection on every required segment.
- **Treating Ingress as a network firewall.** Use infrastructure controls for reachability and a controller for the routing behavior it implements.
- **Trusting any certificate from a known CA.** Validate the intended server name, certificate usage, chain, and validity.
- **Writing NetworkPolicy without checking plugin support.** Confirm enforcement and test the resulting allowed and blocked flows.
- **Allowing broad egress to fix one failing dependency.** Identify the specific destination and required protocol, then scope the exception.
- **Ignoring alternate paths.** Check direct Pod, node, load balancer, and API routes that may bypass the intended gateway.
:::

:::exam-lens Exam focus
- Distinguish network reachability controls from TLS peer authentication and Kubernetes authorization.
- Trace traffic through load balancers, Ingress controllers, Services, and Pods.
- Recognize that TLS termination at one hop does not automatically protect later hops.
- Explain how NetworkPolicy constrains selected Pod traffic and why enforcement depends on the network implementation.
- Identify certificate name and trust validation as part of secure connectivity.
:::

## Summary

- Secure connectivity requires intentional reachability, trusted peer identity, protected transport, and authorization.
- Each leg between a client, edge component, Service, Pod, or external system needs its own review.
- Ingress routes traffic through a controller; it is not itself a firewall or an encryption guarantee.
- NetworkPolicy narrows Pod traffic when the cluster network implementation enforces it.
- Validate certificate names and trust, and stage route and policy changes to reduce outages.
