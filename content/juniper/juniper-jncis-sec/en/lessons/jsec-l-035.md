---
id: jsec-l-035
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ssl-1
lang: en
title: Build a certificate chain for SSL proxy inspection
summary: Prepare the CA material and profile relationships that let an SRX proxy present trusted certificates
  while inspecting TLS sessions.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/application-identification/topics/topic-map/managing-keys-certificates-ssl-proxy.html
  title: SSL Certificates Support on SRX Series Firewalls
  checked: '2026-12-13'
  expect:
  - root CA certificate
  - CA profile group
- url: https://www.juniper.net/documentation/us/en/software/junos/pki/topics/task/digital-certificates.html
  title: Digital Certificates
  checked: '2026-12-13'
  expect:
  - public key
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
A regional credit union enables outbound TLS inspection after an audit finds that malware controls cannot see encrypted downloads. The pilot works for test browsers but managed laptops report certificate warnings. The network team needs to establish which certificate the SRX presents and which trust anchor each client must receive.
:::

## What you need to know

### Two TLS sessions and a substitute certificate

An SSL proxy does not simply decrypt a packet while leaving the original TLS session intact. The SRX terminates the client-side TLS connection and initiates a separate TLS connection toward the destination server. The device therefore participates in two handshakes. On the client-facing side it acts as the server. On the server-facing side it acts as the client. This split lets configured security services inspect decrypted content between the two encrypted legs.

For client-protection, also called forward proxy, the internal client initiates a session toward an external server. The SRX generates a certificate representing the destination name and signs that replacement certificate with the configured proxy root CA. The client must trust that root CA or it will correctly warn that the signing authority is unknown. This is a managed trust decision. Install the root certificate through the organization’s endpoint management process, and scope the inspection policy to the users and destinations approved for inspection.

The proxy root CA is not the public certificate authority that signed the destination website’s certificate. It is an organizational signing authority used by the SRX for certificates it generates. Its private key is sensitive because a party with that key could issue certificates that clients trust. Protect its export, backup, access, and replacement procedures as carefully as other high-impact keys. Do not copy a private key into a broad device configuration archive or a help-desk ticket.

### Trust roles in the profile

The configuration has several distinct certificate roles. The root CA certificate gives the proxy its signing identity. A CA profile group supplies trusted authorities for validating the server certificate received on the outbound leg. The SSL proxy profile connects those materials and defines inspection behavior. A security policy references that profile for matching traffic. Loading a root CA alone does not attach inspection to a policy, and attaching a profile does not make clients trust its signing CA.

When the SRX connects to the website, it checks the server certificate according to configured trust and validation behavior. A self-signed, expired, or name-mismatched certificate can fail. Juniper documents `ignore-server-auth-failure` for troubleshooting, but warns against routine use because websites would not be authenticated. A bypass can hide the certificate problem.

### Certificate properties and client trust

A certificate binds an identity to a public key and carries issuer, validity, and signature information. The proxy uses its signing key to produce the certificate presented to an inspected client. The client evaluates the issuer chain and destination identity. If the root CA is absent from the client trust store, the warning is a useful diagnostic, not a reason to click through.

Juniper’s SSL proxy documentation specifies X.509 version 3 certificates. Device and release support can depend on platform, key type, curve, and certificate size. Confirm those constraints for the SRX model and Junos release before choosing a CA key profile. Do not assume a certificate that works for an ordinary web server is supported in every proxy role or hardware family. Keep the public certificate and private key association unambiguous in the device repository, and document the certificate identifier used by the profile.

### Separate root signing from server certificates

Forward proxy and reverse proxy use certificates differently. In forward proxy, the SRX generates a destination-representing certificate signed by its proxy CA. In server protection, also called reverse proxy, an external client connects to a service behind the SRX. The device uses the protected service’s server certificate and key for the client-facing side, then establishes a separate connection to the internal server. Confusing these modes can lead to deploying an internal inspection root where a public service certificate is required, or exposing a service certificate where only a signing CA belongs.

| Material | Forward proxy role | Operational control |
|---|---|---|
| Proxy root CA certificate and key | Signs generated destination certificates | Restrict private-key access and manage client trust distribution |
| Trusted CA profile group | Supports validation of external server certificates | Keep trust data current and monitor validation failures |
| Protected server certificate and key | Not the generated per-destination signing identity | Used for a reverse proxy service when configured |
| SSL proxy profile | Associates applicable certificate and proxy behavior | Review the profile and policy attachment as one change |

## How it works in practice

For the credit union pilot, begin with a non-production SRX and a dedicated test client group. Confirm that the platform and release support the intended proxy mode and certificate characteristics. Generate or import the proxy root CA material using the documented PKI procedure. Load the public root certificate into the approved managed-client trust store through endpoint management. Keep the private key in an access-controlled location and identify who can replace it.

Next, load the trusted CA profile group used for server-side authentication. Configure an SSL proxy profile and associate the root CA certificate and CA profile group. Juniper describes that sequence in its certificate support topic. Use the configuration hierarchy and syntax for the target release, and check the candidate configuration before committing. Then reference the profile in a security policy that matches only the intended test traffic. A policy attachment is part of the end-to-end path; an unused profile does not inspect sessions by itself.

A safe validation pass uses one managed test endpoint and one known HTTPS destination. Check that the client sees a certificate for the requested host, issued through the organization’s approved proxy CA chain. Confirm the client trusts that issuer without a warning. Independently confirm that the SRX validated the actual destination certificate rather than suppressing authentication failure. Then verify that the selected inspection service receives the decrypted content and that unrelated traffic remains outside the pilot policy.

If a client reports an issuer warning, compare the issuer shown by the client with the CA deployed by endpoint management. If the issuer matches but validation still fails, inspect certificate validity, chain completeness, name matching, and whether the client uses a separate trust store. If the SRX drops a session, inspect the server-side validation result and profile behavior before considering an exception. Record the test destination, client group, policy name, proxy profile, and observed certificate issuer in the change record.

Rollout should include renewal and incident procedures. A root CA rotation affects both the device profile and every managed client that must trust the replacement. Distribute the replacement trust anchor before switching issuance, where the endpoint process allows an overlap. Test the new chain, then remove old trust only after the transition is confirmed. If the private key is suspected compromised, treat that as a trust incident. Replace it, review generated certificate exposure, and remove the old trust anchor from clients according to the response plan.

:::predict An outbound TLS session fails only for managed clients after forward proxy activation. The configured root CA is present, while an unmanaged test client is outside the policy target. What is the first safe comparison?
Check the managed client's trust of the forward-proxy signing CA and compare the targeted policy and proxy profile with the approved design. Forward proxy presents an intermediary certificate to the client, so client trust is relevant. The unmanaged client is not a valid control if it does not match the policy. Do not disable remote certificate validation or widen the policy to make the symptom disappear. If trust is correct, review the SRX session and proxy logs for the failing managed client and check documented protocol limitations before concluding that the certificate is at fault. Restore service through the approved narrow policy path.
:::

:::warning Common pitfalls
- **Deploying only the SRX profile.** Clients still need the authorized root CA in their trust stores. Validate distribution before broadening policy scope.
- **Treating a warning as a user inconvenience.** An unknown issuer or name mismatch is a trust signal. Resolve the cause rather than asking users to bypass it.
- **Using `ignore-server-auth-failure` as a compatibility fix.** It can stop meaningful server authentication. Use it only as a controlled diagnostic where the documented behavior is understood.
- **Mixing root CA and website certificate roles.** The forward proxy CA signs generated client-facing certificates. A reverse proxy service certificate represents a protected server.
- **Leaving the signing key broadly accessible.** The signing key can create certificates trusted by managed clients. Limit access and protect backups.
- **Assuming every platform has identical certificate support.** Check model and release constraints for the selected key type, curve, and certificate size.
:::

:::exam-lens Exam focus
- Distinguish the generated forward-proxy certificate from the destination server certificate.
- Explain why the managed client must trust the proxy root CA.
- Identify the root CA, trusted CA profile group, SSL proxy profile, and security policy as separate configuration relationships.
- Recognize certificate validation failures such as an untrusted issuer, expired certificate, or mismatched name.
- Explain why disabling server authentication is not an appropriate routine fix.
:::

## Summary

- The SRX terminates one TLS session and initiates another when SSL proxy inspection applies.
- In forward proxy, the SRX signs a generated destination certificate with the configured proxy root CA.
- Managed clients need an approved trust path to that root CA.
- The SSL proxy profile associates certificate material and behavior, while a security policy applies it to traffic.
- Protect the private signing key and plan certificate renewal and rotation.
