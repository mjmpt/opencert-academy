---
id: cks-l-005
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.3
lang: en
title: Terminate client TLS at an Ingress
summary: Bind a hostname, TLS Secret, and Ingress rule so the controller presents the intended certificate.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: TLS Secret requirements
  checked: '2026-12-13'
  expect:
  - The TLS secret must contain keys named tls.crt and tls.key
  - hosts in the tls section need to explicitly match the host in the rules section
- url: https://kubernetes.io/docs/reference/kubernetes-api/networking/ingress-v1/
  title: Ingress networking API reference
  checked: '2026-12-13'
  expect:
  - secretName is the name of the secret used to terminate TLS traffic on port 443
  - hosts is a list of hosts included in the TLS certificate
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
A regional credit union is moving its member portal behind a Kubernetes Ingress. The application team already exposes an HTTP Service, but the security review found that the public hostname currently serves a controller-generated certificate. Your change must make the controller present the certificate issued for the portal hostname while preserving the existing Service route.
:::

## What you need to know

### The boundary provided by Ingress TLS

An Ingress is an API object that describes HTTP or HTTPS routing rules. A controller watches those objects and implements them with a load balancer or proxy. Creating an Ingress object alone does not provide a controller. The controller's class and configuration determine whether the object is acted on and how TLS behavior is implemented. Check the cluster's installed controller and class before applying an otherwise valid manifest.

For the standard Kubernetes Ingress TLS model, the controller terminates client TLS at the ingress point on port 443. Traffic from that point to the backend Service and Pods is plaintext unless you separately configure encryption on that path. This boundary matters: HTTPS at the edge protects the browser-to-ingress connection, but does not by itself encrypt east-west traffic inside the cluster. If policy requires encryption to the workload, plan a separate backend TLS or service-mesh design and verify it independently.

The `spec.tls` entry associates one or more hostnames with a Secret name. The Secret belongs to the same namespace as the Ingress. It must contain a certificate in `tls.crt` and the matching private key in `tls.key`, and its type should be `kubernetes.io/tls`. Kubernetes validates the key names and type for a TLS Secret, but that does not prove that the certificate is trusted by clients, valid for the hostname, current, or paired with the intended issuing chain. Those properties need operational verification.

### Host matching and certificate selection

A TLS certificate identifies names it can serve. The `hosts` under `spec.tls` should match the host in the corresponding HTTP rule. For example, `portal.example.net` in TLS and `portal.example.net` in rules gives the controller a clear hostname-to-certificate and hostname-to-backend mapping. The hostname is also used during TLS negotiation through Server Name Indication (SNI) by clients that support it. A mismatch can result in a valid connection to the wrong certificate or a hostname validation failure.

Do not assume the default certificate covers application hosts. Controllers may use a configured fallback certificate when a request does not match an Ingress host, but that is a catch-all behavior, not a substitute for an application-specific TLS entry. Similarly, a rule without a host is a catch-all routing rule and cannot provide a certificate valid for every possible name. Define explicit DNS names for the services you intend to publish.

The `secretName` reference is not a request for Kubernetes to obtain a certificate. It points to a Secret that must already exist, or be created by an approved certificate-management controller. A missing Secret, a Secret in the wrong namespace, or a key pair that does not match can prevent the controller from loading the certificate. Manage the private key with restricted access. Avoid placing private key material in a broadly readable source repository or exposing it in command output and tickets.

### Controller behavior is part of the design

Ingress API fields describe desired routing and TLS association, but implementations can add controller-specific behavior. For example, redirecting HTTP clients to HTTPS may depend on the controller and its configuration. Verify the behavior for the installed controller instead of assuming every implementation redirects automatically. A successful HTTPS test also does not prove that cleartext HTTP is redirected or blocked.

A TLS secret at the edge does not automatically make the backend use HTTPS. The backend Service port in an Ingress is a Kubernetes service port. The controller may connect to that port using HTTP by default, depending on implementation and configuration. Treat client TLS and backend TLS as separate links with separate certificates, trust, and monitoring. This distinction prevents a common audit error where an external HTTPS URL is reported as evidence that all in-cluster traffic is encrypted.

| Configuration item | Purpose | Check before rollout |
|---|---|---|
| `spec.rules[].host` | Selects the HTTP virtual host and route | DNS name matches the intended public host |
| `spec.tls[].hosts` | Associates names with TLS handling | Names align with rules and certificate names |
| `spec.tls[].secretName` | References the certificate Secret | Secret exists in the Ingress namespace |
| Secret `tls.crt` and `tls.key` | Certificate chain and private key | Key pair matches, chain is correct, validity is current |
| `spec.ingressClassName` | Selects a controller class | Class corresponds to the controller serving the endpoint |

## How it works in practice

The credit union uses namespace `member`, Service `portal-web` on port 8080, and DNS name `portal.example.net`. An approved certificate process has produced `portal.crt` and `portal.key`. Create the Secret in the same namespace as the Ingress. Run the command from a protected administrative workstation, and avoid shell tracing or recording the key in a transcript.

```sh
kubectl create secret tls portal-edge-tls \
  --cert=portal.crt \
  --key=portal.key \
  --namespace=member
```

A TLS Secret is an API object, so ordinary Kubernetes authorization controls apply. Restrict who can read it. Confirm the type and metadata without printing its data:

```sh
kubectl get secret portal-edge-tls -n member \
  -o custom-columns=NAME:.metadata.name,TYPE:.type
```

The Ingress manifest names the class installed for the cluster. The exact class must be confirmed from the cluster rather than copied blindly from an example. The path below routes requests for `/` to the existing Service and port.

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: member-portal
  namespace: member
spec:
  ingressClassName: edge-public
  tls:
    - hosts:
        - portal.example.net
      secretName: portal-edge-tls
  rules:
    - host: portal.example.net
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: portal-web
                port:
                  number: 8080
```

First validate the change against the API server's schema without persisting it. Then apply it through the approved change process. Inspect the resulting object and events, and verify that the intended controller has observed it. The ingress controller's logs can show certificate import errors, while its status and service endpoint help distinguish an unobserved object from an external DNS or load balancer problem.

```sh
kubectl apply --dry-run=server -f member-portal.yaml
kubectl apply -f member-portal.yaml
kubectl describe ingress member-portal -n member
kubectl get ingressclass
kubectl get events -n member --sort-by=.lastTimestamp
```

Test the public endpoint with the expected hostname. If DNS is not yet propagated, `curl --resolve` can direct a test hostname to a known ingress address while preserving the Host header and TLS SNI. Use the actual load balancer address from the environment, and verify the presented certificate separately with your organization's TLS inspection procedure. A generic HTTP success response does not establish that the expected certificate was sent.

```sh
curl --resolve portal.example.net:443:203.0.113.40 \
  https://portal.example.net/ -I
```

Record the certificate issuer, subject alternative names, validity window, and renewal owner in the change record. Do not copy the private key into the record. Check both the expected hostname and a deliberately unrelated hostname to confirm that the controller does not accidentally expose the portal certificate as a universal fallback. Use non-production names and an approved test endpoint for this negative check.

:::warning Common pitfalls
- **Putting the Secret in another namespace.** Secret references are namespaced. Create or synchronize the Secret into the Ingress namespace using an approved mechanism.
- **Using a certificate for a different DNS name.** Compare certificate subject alternative names with both TLS hosts and rule hosts before rollout.
- **Assuming the Secret reference provisions a certificate.** It only identifies an existing object unless a separate certificate controller is configured.
- **Treating HTTPS at the edge as backend encryption.** Confirm the controller-to-Service protocol and configure that hop separately when required.
- **Forgetting the controller class.** Check the installed IngressClass and controller service before expecting an Ingress to become active.
- **Testing only the page body.** Inspect the certificate identity and test the redirect or HTTP policy separately from the HTTPS response.
:::

:::exam-lens Exam focus
- Identify the role of the TLS Secret and the expected `tls.crt` and `tls.key` entries.
- Match TLS hostnames with the hostnames in routing rules.
- Recognize that Ingress TLS normally terminates at the ingress point and does not imply encrypted backend traffic.
- Distinguish Kubernetes Ingress API configuration from controller-specific behavior.
:::

## Case evidence and resolution

Certificate troubleshooting begins with the request the client actually made. Record the URL hostname, DNS result, Ingress class, selected controller, rule host, backend Service, and Secret reference. A certificate can be valid and still be the wrong certificate for the requested host. Likewise, a correct Secret may be unused if the Ingress is assigned to another controller or the host does not match the rule. Inspect the certificate subject alternative names and expiration without copying private key material into the ticket. Confirm that the Secret contains the required key names and that the controller has accepted the resource. Test through the same DNS and network path as the user, then compare the presented chain and hostname. This sequence tests routing and TLS separately. Avoid changing DNS first when the controller is simply serving a default certificate for an unmatched host.

:::predict A client gets a default certificate although the TLS Secret exists and contains tls.crt and tls.key. Which checks distinguish a host mismatch from a controller mismatch?
Compare the requested hostname to both the Ingress TLS hosts and rule hosts, then verify the Ingress class and controller events identify the controller expected to serve that resource. Inspect the certificate presented for that exact hostname.
:::

## Summary

- An Ingress controller implements the routing and TLS behavior described by an Ingress resource.
- `spec.tls` associates explicit DNS names with a same-namespace Secret.
- Validate the certificate name, key pair, chain, namespace, and controller class.
- Client-to-ingress TLS and ingress-to-backend encryption are separate design decisions.
- Test the certificate actually presented at the public endpoint and preserve key confidentiality.
