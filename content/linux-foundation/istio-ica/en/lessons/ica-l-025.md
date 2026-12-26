---
id: ica-l-025
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-3
lang: en
title: Protecting an Istio ingress with TLS
summary: Protecting an Istio ingress with TLS. Use a staged diagnostic path to validate
  intent and prove runtime behavior.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/secure-ingress/
  title: Secure Gateways
  checked: '2026-12-13'
  expect:
  - Secure Gateways
- url: https://istio.io/latest/docs/concepts/security/
  title: Istio Security Concepts
  checked: '2026-12-13'
  expect:
  - mutual TLS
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
A regional payroll provider receives a security finding: its public API gateway accepts HTTPS, but a recent certificate rotation left one hostname serving the previous certificate. The platform team must establish where TLS terminates, how Istio finds the key pair, and how to prove that the gateway presents the intended certificate before closing the finding.
:::

## What you need to know

### Edge TLS and the gateway

TLS protects the connection between a client and the first endpoint that terminates the TLS session. In Istio, an ingress gateway commonly accepts external HTTPS, selects a certificate using the requested host name, and forwards a request to an in-mesh service. A `Gateway` resource describes the listener and TLS behavior. A `VirtualService` or Kubernetes `HTTPRoute` describes where the accepted request goes. These resources have different jobs. A valid certificate alone does not create an application route, and a route alone does not configure a TLS listener.

With the Istio networking API, an HTTPS server uses port 443, protocol `HTTPS`, a host entry, TLS mode `SIMPLE`, and `credentialName` referring to a Kubernetes Secret. The Secret must be available to the gateway workload in the namespace expected by the ingress deployment. A standard Kubernetes TLS Secret contains `tls.crt` and `tls.key`. Istio's secure gateway task also documents other supported key names and separate CA Secrets for mutual TLS. Operators should follow the chosen Secret format consistently rather than renaming keys by guesswork.

`SIMPLE` means the gateway presents its server certificate to a client. It does not require the client to present a certificate. Mutual TLS at the edge adds client certificate validation and a trusted client CA. This is separate from mesh workload mTLS, which secures proxy-to-proxy connections inside the mesh. An external HTTPS listener can terminate TLS at the gateway while the gateway-to-service leg has its own mesh security policy. Treat each connection leg as a separate trust decision.

### Host names, SNI, and certificate selection

A client generally sends the requested DNS name in Server Name Indication (SNI) during the TLS handshake. The gateway uses the configured host and SNI information to select the applicable server configuration and certificate. A test to the gateway IP that omits the expected host can therefore exercise a different listener or return a handshake error. DNS resolution and TLS certificate selection are related but distinct checks: DNS selects an address, while SNI helps select the TLS identity on that address.

The certificate must cover the host name the client uses, and the client must trust the issuing chain. Testing with a private test CA requires explicitly trusting that CA in the client. A successful connection made with certificate verification disabled proves little about identity. Use normal certificate verification in production checks. During a controlled test, `curl --cacert` can supply a test trust root without changing the machine-wide trust store.

### Secret delivery and rotation

The gateway agent obtains credential material and supplies it to Envoy through the secret discovery service (SDS). A Kubernetes Secret existing in the cluster is only one part of the path. The listener must reference the correct credential name, the gateway must be able to access it, the data keys must match a supported format, and the certificate must be suitable for the configured host. Gateway logs and the listener's active proxy configuration help distinguish a missing Secret from an incorrect route.

Plan rotation as a controlled change. Confirm the new certificate's subject alternative names, expiration, issuer chain, and matching private key before updating the Secret. Preserve a clear rollback path that does not expose private keys in tickets or shell history. After the update, test each host through the actual public listener and verify the presented chain. A rollout that succeeds at Kubernetes object creation does not by itself prove every gateway proxy has loaded the new credential.

### Termination versus passthrough

TLS termination lets the gateway inspect HTTP-level information after decryption and route by paths or other HTTP attributes. TLS passthrough forwards the encrypted stream based on SNI without terminating the client TLS session at the gateway. The backend then owns the certificate presented to the client. Choose based on where the organization wants the TLS trust boundary and whether the gateway needs to apply HTTP routing. Do not configure a terminating listener when the design requires the backend to present its own certificate unchanged.

| Design | TLS handshake ends at | Gateway can inspect HTTP path | Certificate owner |
|---|---|---|---|
| `SIMPLE` termination | Istio ingress gateway | Yes, after decryption | Gateway Secret |
| Mutual TLS termination | Istio ingress gateway after client authentication | Yes, after decryption | Gateway Secret and client CA trust |
| SNI passthrough | Backend service | No, traffic remains encrypted | Backend service |

## How it works in practice

A team uses the Istio networking API for `api.example.net`. It creates a namespaced TLS Secret from its approved certificate files, then binds that Secret to the listener. The HTTP route is kept separate so the reviewer can check TLS exposure and application routing independently.

```sh
kubectl create -n istio-system secret tls api-edge \
  --key=api.example.net.key \
  --cert=api.example.net.crt
kubectl get secret api-edge -n istio-system
kubectl get pods -n istio-system -l istio=ingressgateway
```

```yaml
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: api-edge
  namespace: istio-system
spec:
  selector:
    istio: ingressgateway
  servers:
  - port:
      number: 443
      name: https-api
      protocol: HTTPS
    tls:
      mode: SIMPLE
      credentialName: api-edge
    hosts:
    - api.example.net
```

The associated route must name the same host and gateway and direct traffic to the intended service and port. Before applying, the reviewer checks namespace, selector labels, host spelling, Secret name, certificate SAN, and backend service port. After applying, the operator obtains the gateway address and tests with the correct SNI name while preserving certificate validation.

```sh
curl --resolve api.example.net:443:203.0.113.20 \
  --cacert organization-root.crt \
  https://api.example.net/health
kubectl logs -n istio-system deploy/istio-ingressgateway
```

In a real environment, use the actual assigned address, not the documentation example address shown here. If the certificate is wrong, inspect the gateway Secret and the gateway logs for credential delivery. If the certificate is right but the request gets a route error, inspect the route's host and gateway references and the destination service. If the handshake fails only when connecting by IP, repeat with the intended DNS host so SNI matches the listener.

For rotation, validate the replacement files before updating the Secret. Apply the update through the approved secret-management process, then test every served host and inspect logs for delivery. If multiple gateway replicas exist, verify that the observed behavior is consistent across the service's endpoints. Keep the prior certificate available only for the documented rollback window and never publish its private key as diagnostic evidence.

```oca-lab
{
  "id": "ica-l-025-gateway-cert-branch",
  "type": "branch",
  "title": "Verify ingress certificate delivery",
  "prompt": "Trace certificate state across gateway replicas from client-visible evidence.",
  "start": "mapping",
  "nodes": {
    "mapping": {
      "prompt": "Address 203.0.113.20 serves fingerprint A and 203.0.113.21 serves fingerprint B for payroll.example.test. The referenced Secret contains the intended certificate and matching key.",
      "choices": [
        {
          "label": "Map each address to its gateway pod and compare served fingerprints, loaded proxy state, and logs before changing the Secret.",
          "verdict": "best",
          "outcome": "The stale state is isolated to one gateway instance.",
          "explain": "The same host and credential work through one address, and the Secret is already correct. Per-pod comparison tests delivery without obscuring evidence.",
          "next": "closeout"
        },
        {
          "label": "Replace the shared Secret again because any disagreement proves its contents are wrong.",
          "verdict": "avoid",
          "outcome": "The working gateway also receives another credential change.",
          "explain": "One address already serves A. Check delivery to the proxy serving B before rotating a shared Secret again."
        }
      ]
    },
    "closeout": {
      "prompt": "Both addresses now serve fingerprint A after the affected proxy synchronizes. What should the ticket record?",
      "choices": [
        {
          "label": "Close from the Secret contents and Ready pod conditions alone.",
          "verdict": "avoid",
          "outcome": "A client may still receive the stale certificate.",
          "explain": "Readiness does not test the chain presented for this hostname. Check the handshake on each address."
        },
        {
          "label": "Repeat hostname and chain checks on both addresses, record the matching fingerprints and proxy status, and retain the rollback reference.",
          "verdict": "best",
          "outcome": "Client-visible behavior is verified on every address.",
          "explain": "Secret contents and readiness do not prove what the listener presents. Handshakes test the actual external result."
        }
      ]
    }
  },
  "trademark": "Istio is a trademark of the Linux Foundation. OpenCert Academy is not affiliated with or endorsed by the Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating a TLS Secret as a listener.** A Secret stores credential material. The Gateway still needs a TLS listener referencing its name.
- **Using the wrong namespace.** Verify where the ingress gateway expects the credential and where the Secret was created.
- **Testing only by IP.** Supply the actual host name so SNI and certificate hostname verification test the production path.
- **Disabling certificate checks.** A handshake that skips identity validation cannot establish that clients trust the expected server.
- **Confusing edge TLS with workload mTLS.** Document and validate both connection legs separately.
- **Rotating without checking SDS delivery.** Confirm the active gateway received the credential, then test the certificate clients see.
:::

:::exam-lens Exam focus
- Identify the role of the Gateway listener, TLS mode, host, and credential reference.
- Distinguish server-side TLS from mutual TLS and SNI passthrough.
- Trace certificate failures through Secret contents, namespace, gateway selection, and client SNI.
- Select a verification method that checks trust and host identity rather than only reachability.
:::

:::predict After a certificate rotation, payroll.example.test presents the new certificate through one gateway address but an older certificate through a second. The Gateway references credentialName payroll-edge. The Secret in the gateway namespace contains the intended certificate and matching key, and both pods are Ready. Is hostname selection, Secret content, or per-pod gateway delivery the leading explanation, and what evidence should be collected before a restart?
Per-pod gateway delivery or loaded state is the leading explanation because one address presents the intended certificate for the same hostname and credential while the other presents an older one. Map each address to its gateway pod, capture the served certificate fingerprint with a controlled handshake, and compare proxy state and logs. Confirm both pods select the same Gateway and credential namespace. Readiness does not prove that the loaded certificate is current. The client-side fingerprints distinguish this case from an incorrect shared Secret.
:::

## Summary

- Edge TLS is configured at an ingress listener and uses a credential source such as a Kubernetes Secret.
- `SIMPLE` presents a gateway certificate without requiring a client certificate.
- SNI and host matching affect which listener and certificate a client reaches.
- Termination enables HTTP routing at the gateway; passthrough leaves TLS to the backend.
- Verify delivery and client-visible identity after every certificate rotation.
