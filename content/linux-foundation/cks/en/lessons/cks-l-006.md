---
id: cks-l-006
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.3
lang: en
title: Verify and maintain Ingress certificates
summary: Diagnose hostname, Secret, and controller mismatches and plan certificate renewal without exposing
  private keys.
origin: ai-draft
sources:
- url: https://kubernetes.github.io/ingress-nginx/user-guide/tls/
  title: HTTPS redirects and default certificates
  checked: '2026-12-13'
  expect:
  - By default the controller redirects HTTP clients to the HTTPS port 443 using a 308 Permanent Redirect
    response if TLS is enabled for that Ingress
  - This can be disabled globally using ssl-redirect
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: Ingress | Kubernetes
  checked: '2026-12-13'
  expect:
  - TLS will not work on the default rule
  - The Ingress resource only supports a single TLS port, 443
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
A public benefits agency receives reports that its appointment site shows a browser certificate warning after a scheduled certificate rotation. The site still answers requests, and the controller reports the Ingress as present. The on-call administrator needs to identify whether the problem is hostname selection, the Secret, or the controller, then restore service without leaking the private key.
:::

## What you need to know

### The certificate is selected through several linked names

A client begins an HTTPS connection by resolving a destination and offering a server name through SNI when supported. The ingress controller selects a TLS endpoint and certificate, then uses HTTP host and path rules to route the request after TLS negotiation. These are related but separate selections. A valid certificate can be served for the wrong host, and a correct host route can still use an invalid or expired certificate.

Start with the configured hostnames. Compare the DNS name users enter with the Ingress TLS host, the Ingress rule host, and the names covered by the certificate. If those values differ, determine which name is intended to be canonical and correct the relevant configuration. Do not solve a name mismatch by making a broad catch-all certificate unless the organization deliberately operates that design and can cover its names safely.

The Kubernetes Ingress API references a Secret by name. The Secret must be in the Ingress namespace and contain the expected certificate and private key data. A Secret can exist and still be unusable: the key may not match the certificate, the chain may be incomplete or incorrectly ordered for the controller, or the certificate may not cover the host. Kubernetes object existence is not the same as successful controller import or client trust. Check controller events and logs for import errors, while keeping Secret contents out of logs and terminal captures.

### Controller-specific behavior and fallback

The Ingress API deliberately leaves implementation to a controller. Ingress-NGINX documents a fallback certificate for requests that do not match configured server names. Without a configured default certificate, it can use a self-signed certificate. That behavior explains why a connection may complete but browsers still display a warning. A fallback is not evidence that the hostname-specific Secret is correctly referenced.

Redirect behavior is also implementation-specific. Ingress-NGINX documents a distinction between an Ingress with no `tls` section and one with a `tls` section. Its default certificate behavior and redirect behavior should not be generalized to another implementation. Confirm the installed controller, its version and configuration, and the exact Ingress selected for the hostname. Then test HTTP and HTTPS as separate paths.

### Rotate with a controlled handoff

A certificate renewal should preserve a known-good rollback path while the replacement is checked. Confirm the certificate's names and validity, ensure the key corresponds to the certificate, and deliver both through an approved secret-management process. Update the Secret through the supported mechanism, then verify the controller loaded it and a client sees the replacement. Some certificate automation systems update Secrets for you, but renewal responsibility, alerting, and failure handling still need an owner.

Avoid exporting private keys during diagnosis. Metadata and certificates are not equivalent in sensitivity: the public certificate can be inspected, but the private key must remain access-controlled. Use restricted RBAC for Secret reads, secure file permissions on an administrative workstation, and controlled shell history. If a key has been exposed, treat it as compromised and follow the organization's revocation and replacement process.

| Symptom | Likely area to inspect | Safe next check |
|---|---|---|
| Browser reports name mismatch | Host rule, TLS hosts, or certificate names | Compare all hostnames and inspect the public certificate |
| Controller serves a self-signed certificate | Host did not match or fallback was selected | Check exact host, class, Secret reference, and controller logs |
| Controller logs key mismatch | Certificate and private key pair | Validate the replacement pair before updating the Secret |
| HTTPS works but HTTP remains open | Controller redirect policy | Verify controller-specific redirect settings and test HTTP |
| Ingress exists but traffic reaches another service | Class, host, or path selection | Inspect IngressClass, rules, events, and controller ownership |

## How it works in practice

The agency's Ingress is named `appointments`, lives in namespace `public-services`, and should serve `appointments.example.gov`. Begin with metadata and resource configuration. These commands do not print the Secret's private data:

```sh
kubectl get ingress appointments -n public-services -o yaml
kubectl get secret appointments-tls -n public-services \
  -o custom-columns=NAME:.metadata.name,TYPE:.type
kubectl describe ingress appointments -n public-services
kubectl get ingressclass
```

Compare the `spec.tls[].hosts` and `spec.rules[].host` values with the hostname users report. Verify that `secretName` is the intended Secret and that the IngressClass is served by the expected controller. Read recent namespace events and the controller's logs using the deployment name and namespace appropriate to the cluster. Look for messages that identify a missing Secret, an invalid certificate, or a key mismatch. Do not dump the Secret as YAML to a ticket or shared terminal session.

Next inspect the certificate presented to a client. Use an approved test environment and the public endpoint. The command below requests the certificate with the intended SNI name; it does not display the private key. Replace the sample address with the actual endpoint.

```sh
openssl s_client -connect 203.0.113.70:443 \
  -servername appointments.example.gov -showcerts </dev/null
```

Check the certificate subject alternative names, issuer chain, and validity dates with your normal certificate inspection tool. If the endpoint is behind a load balancer, confirm that the connection reaches the controller expected for this Ingress. A test to a different address may reveal an old endpoint rather than a Kubernetes configuration defect. When DNS is not settled, use a test client that can set SNI explicitly and document the target address.

If the Secret reference is wrong, prepare a manifest correction that uses the approved Secret name and explicitly matches the intended host in both TLS and rules. If the Secret is correct but its certificate is stale, follow the renewal system's documented update process. For a manually managed Secret, create the replacement from protected certificate and key files using the Kubernetes TLS Secret command, then verify the type and controller reload. Plan the update in a maintenance window appropriate to the service, and retain only the rollback data allowed by key policy.

After correction, run a small verification matrix. Test the canonical hostname over HTTPS, confirm the expected certificate is served, and verify that the application route reaches the correct backend. Test HTTP to determine whether the controller redirects or blocks it according to policy. Finally, test an unrelated hostname against a controlled endpoint to understand fallback behavior. Record outcomes, timestamps, certificate expiry, and the renewal owner without recording private key data.

:::warning Common pitfalls
- **Using a browser warning as the diagnosis.** The warning might indicate a fallback certificate, an expired certificate, or a name mismatch. Inspect the certificate identity and controller evidence.
- **Assuming the Ingress `ADDRESS` proves controller health.** Verify controller class ownership, events, endpoint reachability, and the selected certificate.
- **Reading Secret data to troubleshoot.** Start with metadata and controller logs. Use a protected certificate inspection workflow only when required.
- **Treating a fallback certificate as a permanent fix.** Configure the host-specific TLS Secret and test the exact SNI name.
- **Expecting identical redirect behavior across controllers.** Read the installed implementation's documentation and test HTTP directly.
- **Rotating without an owner or expiry alert.** Record responsibility and verify renewal before the current certificate expires.
:::

:::exam-lens Exam focus
- Trace a certificate warning through host matching, Secret reference, and controller selection.
- Distinguish a default or fallback certificate from a host-specific certificate.
- Diagnose the difference between TLS configuration in the Kubernetes API and implementation behavior.
- Verify rotation and HTTPS behavior while protecting private key material.
:::

## Case evidence and resolution

Renewal is a lifecycle task with a measurable deadline. Inventory each Ingress hostname, Secret owner, certificate expiration, issuer process, and reload behavior. A successful certificate request does not prove that the controller is presenting the renewed certificate. After renewal, check the Secret's certificate dates and names, confirm the controller observed the update, and make a client-side TLS request for each hostname. If one host fails while others pass, compare its rule and Secret mapping rather than rotating every certificate. Keep private keys within the approved secret handling workflow and limit ticket evidence to public certificate details, event messages, and command status. For a planned rotation, define a backout plan that restores the prior valid certificate only while it remains within policy. These checks resolve whether the failure lies in issuance, Secret contents, controller observation, or hostname routing.

:::predict The renewed certificate is present in the Secret, but external clients still see the old expiration date. What should be verified before requesting another certificate?
Check that the relevant Ingress references that Secret and that its controller observed the update; then query the certificate served for the exact hostname from the client path. This separates renewal failure from reload or routing delay.
:::

## Summary

- SNI, Ingress TLS hosts, rule hosts, and certificate names must agree for the intended endpoint.
- A present Secret may still be invalid, mismatched, expired, or ignored by the selected controller.
- Fallback certificate and redirect behavior are controller-specific.
- Check the served certificate and controller evidence without exposing private key data.
- A safe rotation includes a verified replacement, reload check, endpoint test, and renewal owner.
