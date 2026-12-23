---
id: lfcs-l-029
exam: lfcs
objective_ids:
- lfcs-essential-commands-6
lang: en
title: Inspect and validate TLS certificates with OpenSSL
summary: Diagnose certificate identity, validity, and trust-chain failures before a controlled service reload.
origin: ai-draft
sources:
- url: https://docs.openssl.org/master/man1/openssl-x509/
  title: openssl-x509, OpenSSL Documentation
  checked: '2026-12-13'
  expect:
  - Certificate display and signing command
  - Check that the certificate matches the specified host
- url: https://docs.openssl.org/master/man1/openssl-verify/
  title: openssl-verify, OpenSSL Documentation
  checked: '2026-12-13'
  expect:
  - This command verifies certificate chains
  - -CAfile file
- url: https://docs.openssl.org/3.5/man1/openssl-verify/
  title: "OpenSSL 3.5 certificate verification"
  checked: '2026-12-23'
  expect:
  - "certificate chain verification"
  - "-verify_hostname"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Preflight a payroll TLS certificate renewal
A regional payroll provider receives a ticket that its staff portal shows a certificate warning after a planned certificate rotation. The listener presents a certificate, but the team has not yet established whether the problem is expiration, a hostname mismatch, or a missing issuer certificate. You will inspect the presented file and validate its chain before changing the service configuration.
:::

## Certificate identity, validity and trust chain

### A certificate is more than a date

An X.509 certificate binds a public key to names and other identity data for a period of time, with a signature from an issuer. A TLS client evaluates several properties. The certificate must be within its validity interval, match the name the client intended to reach, and chain through acceptable issuer certificates to a trust anchor the client trusts. A file can be syntactically readable and still fail one or more of those checks.

OpenSSL separates certificate inspection from chain verification. The `openssl x509` command reads and displays certificate fields. Options such as `-subject`, `-issuer`, `-dates`, `-serial`, `-fingerprint`, and `-text` expose different views. `-checkhost` tests whether a certificate matches a supplied DNS hostname. `-checkip` checks an IP identity. These targeted checks help identify the mismatch without assuming that a certificate's common name alone determines its accepted names. Inspect the Subject Alternative Name extension in the decoded output when diagnosing which identities are encoded.

The system clock matters. A certificate can be valid on one host and appear not yet valid or expired on a host with a wrong clock. Compare the `notBefore` and `notAfter` fields with a trusted time source before replacing files. The `-checkend` option can report whether a certificate will expire within a specified number of seconds. It answers a time-window question, not whether the certificate is trusted or matches a hostname.

### Chain building and trust

The server certificate, often called the leaf, is usually signed by an intermediate CA. The intermediate may be signed by another CA, and the chain must reach a root or other trust anchor in the verifier's trust store. Servers normally send the leaf and required intermediates. Clients normally supply trust anchors. Sending a root certificate from the server does not make that root trusted by a client.

`openssl verify` checks a certificate chain using its configured trust sources. `-CAfile` supplies a file of trusted certificates for that invocation. `-untrusted` supplies certificates that may help build a chain but are not themselves trusted anchors. This distinction is operationally important: adding an intermediate as untrusted chain material is different from promoting it to trusted status. Use `-show_chain` to see the chain OpenSSL built when verification succeeds. A failure may identify an issuer that could not be found, a validity problem, or another validation rule.

Trust stores vary by operating system and application. A result from OpenSSL with a specific CA file describes that verification input. It does not prove that every browser, container, Java runtime, or application uses the same trust store. Record which trust source was used during a diagnosis. Avoid disabling verification or adding a certificate to a broad trust store just to silence an alert. Such a change can turn an identity problem into an accepted risk for unrelated services.

### Private keys and operational handling

The private key corresponding to a server certificate is not needed to inspect that certificate or verify its chain. Keep key material out of tickets and terminal transcripts. Certificate files are generally public, but internal hostnames and organizational names may still be sensitive under local policy. Use least privilege when reading service directories, and preserve ownership and mode when replacing files.

A certificate rotation has at least three separate checks: the certificate identity and dates, the chain presented by the service, and the service's ability to load its configured files. A successful offline `openssl verify` does not prove the daemon loaded the new file. A successful daemon reload does not prove clients accept the chain. Validate each layer with the appropriate evidence.

| Check | Useful command or evidence | What it establishes |
|---|---|---|
| Certificate fields | `openssl x509 -in site.pem -noout -subject -issuer -dates` | The decoded identity and validity dates in that file |
| Host identity | `openssl x509 -in site.pem -noout -checkhost portal.example.net` | Whether that certificate matches the requested hostname |
| Chain trust | `openssl verify -CAfile roots.pem -untrusted intermediates.pem site.pem` | Whether this input can build to the supplied trust file |
| Live service | A TLS client check after reload | What the listener currently presents to a client |

## Validate the renewed certificate in isolation

The payroll team has three files: `portal-leaf.pem`, `issuer-chain.pem`, and the approved `org-roots.pem`. The ticket names `payroll.example.net`. Start with non-mutating inspection and note the exact path and fingerprint so the change record can distinguish the candidate file from the deployed one.

```sh
openssl x509 -in portal-leaf.pem -noout -subject -issuer -serial -dates
openssl x509 -in portal-leaf.pem -noout -checkhost payroll.example.net
openssl x509 -in portal-leaf.pem -noout -fingerprint -sha256
```

If the hostname check reports a mismatch, inspect the full certificate text and the Subject Alternative Name extension. Confirm the application is being accessed under the hostname from the ticket, rather than a load balancer alias or direct IP. Do not edit the certificate's displayed subject; a certificate is signed data, so changing a field invalidates its signature.

Then test chain construction against the organization's designated trust roots. The intermediate bundle is untrusted chain input, not a new trust anchor.

```sh
openssl verify -show_chain \
  -CAfile org-roots.pem \
  -untrusted issuer-chain.pem \
  portal-leaf.pem
```

A successful result means this certificate validated under these inputs and the OpenSSL verification rules in use. If it fails with an issuer lookup error, confirm that the intermediate bundle contains the issuer named by the leaf, and that the approved root file is the correct one. If it fails on time, check both host time and certificate dates. Do not respond by adding an arbitrary root or using a flag that skips time checks in a production acceptance test.

For a certificate that must remain valid through a scheduled maintenance window, convert the remaining interval to seconds and use `-checkend`. For example, 30 days is 2,592,000 seconds.

```sh
openssl x509 -in portal-leaf.pem -noout -checkend 2592000
```

The command returns a nonzero status if the certificate expires within the requested interval. Automation should treat that status as a signal to investigate or renew, not as proof that the chain is healthy. A useful script captures the certificate subject and expiry date alongside the command status, while avoiding private-key contents.

Before a reload, compare the candidate's fingerprint with the approved deployment artifact and inspect the service configuration for the certificate and key paths. Use the daemon's documented validation and reload procedure. Afterward, query the live listener using the service hostname and verify the certificate it actually presents. If a reverse proxy terminates TLS, inspect that proxy's endpoint rather than an application backend that does not serve TLS. Record the observed fingerprint, time, hostname, verification trust source, and reload result in the ticket.

The OpenSSL 3.5 verification command can apply the intended TLS server purpose and hostname during certificate path validation. Use the approved production trust roots as `-CAfile` and supply intermediate certificates as chain-building inputs through `-untrusted`. The example validates local certificate files for a documentation hostname. After installation, test the deployed endpoint from an authorized client to confirm the service presents the expected chain for that hostname.

```console
$ openssl verify -purpose sslserver -verify_hostname payroll.example.net \
    -CAfile org-roots.pem -untrusted issuer-chain.pem portal-leaf.pem
```

## Incomplete host and trust checks

- **Checking only the expiration date.** A current date range does not establish a hostname match or trusted chain. Perform all three checks.
- **Treating a readable PEM file as valid.** Successful parsing only means OpenSSL decoded the input. Verify the chain and expected identity separately.
- **Trusting an intermediate by mistake.** Use `-untrusted` for chain-building material when the approved trust anchor is elsewhere. Do not casually add intermediates to a root store.
- **Testing the wrong hostname.** Use the name clients request, including the proxy or virtual-host name, rather than a backend address.
- **Confusing local validation with live state.** An offline file check cannot show what a running listener currently serves. Test after the controlled reload.
- **Sharing a private key to debug a certificate.** Certificate inspection and chain verification do not require disclosure of the private key.

:::exam-lens Read, compare and verify a certificate
- Distinguish viewing certificate fields from verifying a certificate chain.
- Use a hostname check to diagnose identity mismatch and date fields to investigate validity.
- Explain the difference between trusted CA input and untrusted intermediate certificates.
- Choose verification inputs deliberately and interpret a successful result within that trust context.
- Confirm the running service's presented certificate after a configuration change.
:::

## Record identity and chain verification

- `openssl x509` inspects certificate fields and can check host identity and expiry windows.
- `openssl verify` validates a chain using explicitly selected trust inputs.
- Intermediates can help build a chain without being trust anchors.
- A good rotation check covers file identity, validity dates, chain trust, and the live listener.
- Protect private keys and document the exact certificate fingerprint and trust source used.
