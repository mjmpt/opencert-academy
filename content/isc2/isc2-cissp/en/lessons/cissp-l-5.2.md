---
id: cissp-l-5.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-5.2]
lang: en
title: "Design an identification and authentication strategy"
summary: "Groups and roles, authentication factors and biometrics errors, MFA, NIST assurance levels, session management, registration and proofing, credential management, SSO, JIT access, and identities for devices and services."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "SP 800-63-4, Digital Identity Guidelines (NIST)"
    checked: 2026-11-25
    expect: ["digital identity"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/b/4/final
    title: "SP 800-63B-4, Authentication and Authenticator Management (NIST)"
    checked: 2026-11-25
    expect: ["authenticator"]
  - url: https://csrc.nist.gov/glossary/term/biometrics
    title: "Biometrics (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["biometric"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail bank sets three goals for next year. Customers should be able to sign in without passwords. Staff should use one sign-in for all internal applications, with stronger checks for payment approvals. And the 300 service accounts that run batch jobs, many with passwords stored in scripts, must stop using shared static secrets. The CISO asks the identity architect for one strategy that covers people, devices and services. The architect starts with the NIST Digital Identity Guidelines and builds the strategy around assurance levels, authenticator choice and lifecycle management.
:::

## What you need to know

### Identification versus authentication

**Identification** is the claim of an identity: a username, an email address, a customer number. **Authentication** proves the claim. A strategy must define both: how identities are created and named, and how they are proven at each sign-in.

### Registration, proofing and establishment

Before a credential is issued, the organization must know who it is issuing it to. **Identity proofing** collects and verifies evidence, such as government ID checks, database lookups or in-person verification. NIST SP 800-63-4 describes **identity assurance levels (IAL)**: higher levels need stronger evidence and stronger verification. A bank opening accounts online needs strong proofing; a newsletter signup needs none.

### Authentication factors

| Factor | Examples | Notes |
|---|---|---|
| Something you know | Password, passphrase, PIN | Phishable and guessable; NIST favors length and breach checks over complexity rules and forced rotation |
| Something you have | Authenticator app, hardware security key, smart card, passkey on a device | Strength varies; one-time codes can be phished, cryptographic authenticators resist phishing |
| Something you are | Fingerprint, face, iris, voice | Usually activates a local authenticator; cannot be changed if compromised |

Additional context, such as location, device health or behavior, is often used as a risk signal, not as a factor by itself. **Multi-factor authentication (MFA)** combines different factor types. Two passwords are not MFA.

### Biometric accuracy

Biometric systems make two kinds of errors:

- **False rejection rate (FRR)**, Type I error: a legitimate user is rejected. It annoys users.
- **False acceptance rate (FAR)**, Type II error: an impostor is accepted. It is the more serious error for security.
- **Crossover error rate (CER)**, or equal error rate: the setting where FRR equals FAR. A lower CER means a more accurate system and is used to compare products.

Tightening sensitivity lowers FAR but raises FRR. High-security doors accept more false rejections to keep false acceptances very low.

### Authentication assurance

NIST SP 800-63B-4 defines **authentication assurance levels (AAL)**. Higher levels require MFA and, at the top, hardware-backed, phishing-resistant authenticators. **Phishing resistance** matters most today: FIDO2 security keys and passkeys, and PIV or smart card certificates, bind the sign-in to the real site, so a fake site cannot reuse it.

### Session management

Authentication is not a one-time event. Sessions need idle and absolute timeouts, protection of session tokens (secure cookies, binding to the device where possible), re-authentication for sensitive actions such as payment approval, and reliable sign-out that invalidates tokens on the server.

### Groups, roles and scale

Assigning access to individuals does not scale. **Groups** and **roles** let administrators grant access once to a job function. The identity strategy defines who owns each role, how people are placed in roles, and how often membership is reviewed.

### Credential management

- Store user passwords only as salted, slow hashes on the server side.
- Use enterprise password vaults for shared administrative credentials, with checkout and rotation.
- Remove hard-coded secrets from code and scripts; use secret managers.
- For services and workloads, prefer **managed identities**, certificates or **workload identity federation**, which issue short-lived credentials instead of static keys.

### SSO, federation and just-in-time access

**Single sign-on** lets a user authenticate once to an identity provider and reach many applications. It reduces password sprawl and makes MFA and leaver processing consistent, but it concentrates risk on the identity provider, which needs the strongest protection. **Federation** extends SSO across organizations. **Just-in-time (JIT) access** grants higher rights only when needed and removes them automatically afterward, shrinking the window for misuse.

## How it works in practice

### The bank's strategy on one page

```text
Customers
  Proofing: online ID document check + bank record match (higher IAL for new accounts)
  Sign-in:  passkeys on the customer's phone; fallback with app-based approval
  Payments: re-authentication with the passkey for new payees

Staff
  Proofing: HR onboarding with ID check in person
  Sign-in:  SSO with phishing-resistant MFA (security keys or platform passkeys)
  Payments: step-up re-authentication for approvals; 15-minute idle timeout
  Admins:   separate admin identities, JIT elevation via PAM, session recording

Services and devices
  Batch jobs: managed identities or certificates; no passwords in scripts
  Devices:    certificates issued by the bank's PKI, checked at network access
  Secrets:    central secret manager, automatic rotation, access logged
```

### Comparing authenticators for staff

| Authenticator | Phishing resistant | User effort | Notes |
|---|---|---|---|
| Password only | No | Low | Not acceptable for staff |
| SMS code | No | Medium | Vulnerable to SIM swap and phishing |
| Authenticator app code | No | Medium | Better than SMS; still phishable |
| Push with number matching | Partly | Low | Reduces push fatigue attacks |
| FIDO2 key or passkey | Yes | Low | Preferred for staff and admins |

:::predict A payroll clerk receives an unexpected approval prompt while entering no transaction, then a manager reports the same prompt on a second device. What should the identity team advise?
Tell the clerk to deny the request and report it through the approved channel. The manager should do the same, and the identity team should review the sign-in and approval records before resetting credentials or changing access. Repeated prompts are evidence of an authentication event that the users did not initiate, not a reason to approve one for convenience. If logs show a successful sign-in, revoke relevant sessions and investigate the account under the incident process. Check whether the account has privileged or payment approval rights, because impact depends on authorization as well as authentication. For staff and administrators, prefer phishing-resistant authenticators such as security keys or passkeys. Configure recovery paths with comparable scrutiny, since a strong primary method can be undermined by a weak fallback. The team should also explain how users report prompts and ensure the help desk does not ask them to disclose one-time codes. Record the outcome and tune alert handling so that repeated unrequested prompts reach an analyst promptly.
:::

:::warning Common pitfalls
- **Calling two knowledge factors MFA.** A password and a security question are the same factor type.
- **Forcing frequent password changes.** NIST guidance prefers long passphrases, breach checks and change on evidence of compromise.
- **Treating SSO as a weakness instead of protecting the IdP.** SSO is strong when the identity provider has phishing-resistant MFA and monitoring.
- **Ignoring non-human identities.** Service accounts and API keys often outnumber people and carry high privileges.
- **Skipping proofing.** A strong authenticator issued to the wrong person protects nothing.
- **Setting biometrics for convenience in high-security areas.** Tune for low FAR where the asset demands it.
:::

:::exam-lens Exam focus
- Distinguish identification, authentication and identity proofing.
- Classify authenticators by factor type and judge phishing resistance.
- Interpret FRR, FAR and CER and choose a biometric setting.
- Design session management and step-up authentication.
- Recommend credential management for people, devices and services, including SSO and JIT access.
:::

## Summary

- Identification claims an identity; authentication proves it; proofing happens before credentials are issued.
- MFA combines different factor types; phishing-resistant authenticators are the strongest choice.
- FAR (Type II) is the security-critical biometric error; lower CER means a better system.
- Sessions need timeouts, token protection and step-up for sensitive actions.
- Services and devices need managed, short-lived credentials, not static secrets.
- SSO and JIT access reduce risk when the identity provider is well protected.
