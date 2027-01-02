---
id: cplus-l-6.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-6.3]
lang: en
title: "Cipher suites, leaked credentials and privilege escalation"
summary: "Separates four security findings that look alike at the surface: cipher suite deprecation, leaked credentials, authorization gaps and vulnerable or unauthorized software, and shows which evidence identifies each one."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, The Transport Layer Security Protocol 1.3 (IETF)"
    checked: 2027-01-02
    expect:
      - "static rsa and diffie-hellman cipher suites"
      - "cipher suite concept has been changed"
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
    title: "About secret scanning (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "secret scanning automatically detects credential leaks"
      - "rotate the affected credential immediately"
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/boot-diagnostics
    title: "Use boot diagnostics (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "collecting serial log information and screenshots"
      - "diagnosis of vm boot failures"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Cinder Bay Credit Union two findings

An engineer at Cinder Bay Credit Union pasted a deployment token into a public repository while testing a mobile banking build. Ten weeks later the security team found the token in a branch that had been deleted from the main history. The token belonged to a service account with contributor access across three production projects. The bank rotated the token, then discovered a second problem: an old payment gateway offered only a cipher suite that the new load balancer no longer accepted, so one merchant integration stopped completing handshakes. Two findings, one change window, and a board asking which risk was larger.

:::

## Separate the handshake failure from the credential failure

Security troubleshooting fails when one symptom is treated as another. A TLS handshake failure happens before any user identity is checked: the client and server cannot agree on a protocol version, a cipher suite, or a key exchange method. A leaked credential is different because the handshake succeeds and the attacker authenticates as a valid identity. An authorization problem is different again because the identity is valid and the action is simply outside its allowed scope. Vulnerable or unauthorized software is a fourth case: the process itself should not be there or should not be that version.

Classify the finding before choosing a fix. A blocked handshake needs a negotiation change. A leaked credential needs revocation and rotation. An over-broad role needs a policy change and a review of what it did. A vulnerable package needs a patch or a rebuild, and unauthorized software needs removal and a control that prevents its return.

## Cipher suites after TLS 1.3

RFC 8446 changed how a cipher suite is described. In TLS 1.3 the list of symmetric algorithms keeps only authenticated encryption with associated data, and the suite separates authentication and key exchange from the record protection algorithm and hash. TLS 1.3 drops static RSA and Diffie-Hellman key exchange, so every public-key exchange provides forward secrecy. A TLS 1.3 cipher suite names only the symmetric cipher and hash, and it cannot be used with TLS 1.2; suites from TLS 1.2 and earlier cannot be used with TLS 1.3.

| Property | TLS 1.2 and earlier | TLS 1.3 |
|---|---|---|
| Suite contents | Key exchange, authentication, encryption, and MAC | AEAD algorithm and hash only |
| Static RSA key exchange | Present in older suites | Removed |
| Forward secrecy | Depends on the selected suite | Provided by all public-key exchange |
| Suite reuse across versions | Separate definitions per version | TLS 1.3 suites do not work with 1.2 |

RFC 8446 names TLS_AES_128_GCM_SHA256 as mandatory and recommends TLS_AES_256_GCM_SHA384 and TLS_CHACHA20_POLY1305_SHA256. When a server removes legacy suites and an old client still offers only those suites, the handshake fails with no shared suite. Inventory both endpoints, enable a modern suite both support, and test the supplier connection before the change window.

## Leaked credentials are an authentication incident

GitHub secret scanning automatically detects credential leaks so the secret can be secured before it is used. It scans the entire Git history on all branches for hardcoded credentials such as API keys, passwords, tokens, and other recognized secret types, and it also scans issue and pull request text. When a leak is found, the guidance is to rotate the affected credential immediately. Removing the secret from history is time consuming and is often unnecessary once the credential is revoked. Validity checks can ask the issuing service whether a credential has already been revoked, which helps prioritize the queue.

The arithmetic of exposure explains why rotation comes first:

```text
commit_date = 2027-01-03
detection_date = 2027-03-14
exposure_days = (31-3) + 28 + 14
              = 28 + 28 + 14
              = 70 days
```

Seventy days is the window in which anyone with repository access could have copied the token. Deleting a branch does not shorten that window, and a private repository is not a guarantee that the secret stayed inside it. Rotate, review the audit trail for use of the old credential, then decide whether history cleanup is still required.

## Authorization decides what a valid identity may do

Authentication answers who the caller is. Authorization answers what that caller may do. Privilege escalation occurs when an identity receives permissions beyond its task, often through a role copied from an administrator template, a wildcard action in a policy, or a service account reused across projects. The account still authenticates correctly, which is why a password reset does nothing for this finding.

Review the effective permissions against the task. If a vendor needs to upload files to one bucket, the role should allow that action on that bucket and little else. Remove the excess permissions, then read the audit trail for the period when the identity held them. Unauthorized access through a valid identity is easier to miss than a failed login because every request looks legitimate. The audit trail is the evidence that separates a permission mistake from misuse. Look for actions outside the expected pattern: role assignments, new credentials, changes to logging or billing, and access from unusual networks. If the extra permissions were never used, the finding is still an authorization defect and the role must be reduced. If they were used, treat the identity as compromised, rotate its credentials, and preserve the logs before rebuilding anything.

## Vulnerable and unauthorized software

A software vulnerability issue starts with a version. A host or container image may contain a package with a known flaw, a library that is no longer maintained, or a base image that has not been rebuilt since the last patch cycle. Compare the installed version with the vendor's fixed version, then patch in place or rebuild the image and redeploy. A finding that cannot name the installed version cannot be closed reliably.

Unauthorized software is a different control failure. The package may be current and patched, but it is not on the approved list, or it was installed by someone who should not have access. Inventory installed packages and running processes, compare them with the approved baseline, and remove what does not belong. On a virtual machine that will not boot after an unauthorized change, Azure boot diagnostics collects serial log information and screenshots so the console output can be reviewed. Managed boot diagnostics stops writing when total size reaches 1 GB and has no configurable retention period, so capture the evidence before a repair or reboot overwrites it.

:::warning Evidence before cleanup

A compromised virtual machine is often rebuilt immediately, which destroys the state needed to explain how the credential was used. Before deleting the disk, capture the boot diagnostics log and screenshot, export the relevant audit records, and note the network connections the host made. A clean rebuild removes the attacker's persistence and also removes the evidence that shows what else was touched.

:::

:::exam-lens Negotiation, identity, permission or package

Objective 6.3 tests whether you can name the failing control. A handshake that fails before authentication is a negotiation or deprecation problem; TLS 1.3 removed static RSA suites and defines its own suite names. A valid credential used from an unexpected place is a leaked credential, so rotate it before cleaning history. A valid identity that can do too much is an authorization problem, so reduce the role and review the audit trail. A known flaw in an installed version is a vulnerability, and software outside the approved list is unauthorized. The common wrong turn is treating a cipher failure as a bad password.

:::
