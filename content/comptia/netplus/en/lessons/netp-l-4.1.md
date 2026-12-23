---
id: netp-l-4.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.1]
lang: en
title: "Basic network security concepts: CIA, authentication, encryption and segmentation"
summary: "The security ideas behind network design: confidentiality, integrity and availability, authentication, authorization and accounting, MFA, encryption in transit and at rest, PKI, least privilege, defense in depth, segmentation, zero trust and compliance."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense in depth (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["authentication"]
  - url: https://www.rfc-editor.org/rfc/rfc8446
    title: "RFC 8446, The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-11-24
    expect: ["transport layer security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Shared admin password stops auditors from tracing a config wipe
An accounting firm with 60 staff has a flat network: every PC, printer, server and the Wi-Fi share one subnet, everyone has the same Wi-Fi password, admin accounts are shared, and the client file server is reachable from the guest Wi-Fi. A client's audit questionnaire asks how the firm protects confidentiality and integrity, who can access client files, how access is logged, and whether data is encrypted. The office manager asks the IT contractor for a plain explanation and a plan.
:::

## Apply CIA triad, zero trust, MFA, segmentation, and encryption

### The CIA triad

- **Confidentiality**: only authorized people can read data. Tools: encryption, access control, segmentation.
- **Integrity**: data is not changed without detection. Tools: hashing, digital signatures, change control.
- **Availability**: systems and data are there when needed. Tools: redundancy, backups, DDoS protection, patching.

Security decisions often trade one against another; for example, stronger controls can slow access.

### AAA

- **Authentication**: proving who you are (password, certificate, token, biometric).
- **Authorization**: what you are allowed to do once authenticated (roles, groups, permissions).
- **Accounting**: recording what you did (logs, session records).

Network devices use central AAA servers: **RADIUS** (UDP 1812/1813, common for network access and VPN) and **TACACS+** (TCP 49, separates authentication, authorization and accounting, common for device administration). **LDAP** (389, LDAPS 636) queries directories such as Active Directory. **Kerberos** issues tickets for single sign-on in Windows domains. **SAML** and **OpenID Connect** federate identities to cloud apps.

### Multi-factor authentication

MFA combines factors from different categories: something you **know** (password), something you **have** (phone, token, smart card), something you **are** (fingerprint). Two passwords are not MFA. MFA blocks most attacks that use stolen passwords.

### Encryption

- **In transit**: TLS (HTTPS, LDAPS, SMTPS), IPsec VPNs, SSH, WPA3 on Wi-Fi.
- **At rest**: disk and database encryption, encrypted backups.
- **Symmetric** encryption (AES) uses one shared key and is fast; **asymmetric** encryption (RSA, ECC) uses a public and private key pair, used for key exchange and signatures.
- **PKI (public key infrastructure)**: certificate authorities issue **certificates** that bind a public key to a name. Browsers and devices trust certificates signed by trusted CAs. Certificates expire and can be revoked.

### Design principles

- **Least privilege**: give users and systems only the access they need.
- **Defense in depth**: layers of controls (firewall, segmentation, endpoint protection, MFA, monitoring), so one failure does not expose everything.
- **Segmentation**: split the network into zones (VLANs, subnets, firewalls) with rules between them; a compromised PC then cannot reach everything.
- **Zero trust**: never trust by network location alone; verify user, device and context for every access request (NIST SP 800-207).
- **Separation of duties** and **need to know** for sensitive work.

### Physical and other controls

Locks and badges, cameras, and secure disposal protect hardware. **Deception technologies** such as **honeypots** attract attackers and alert defenders.

### Compliance

Laws and standards set network security requirements: **PCI DSS** for card data, **GDPR** and similar privacy laws for personal data, sector rules for health or finance. They often require segmentation, encryption, logging, access reviews and data locality.

### Authentication methods compared

| Method | How it works | Typical use |
|---|---|---|
| Password | Shared secret | Everywhere, weakest alone |
| One-time code (TOTP, SMS) | Code from an app or message | Second factor; app codes are stronger than SMS |
| Push notification | Approve on a registered phone | Second factor; use number matching against fatigue attacks |
| Hardware key or smart card | Private key on a device (FIDO2, PIV) | Strongest common factor, phishing resistant |
| Certificate | Device or user certificate checked by the server | 802.1X EAP-TLS, VPNs |
| Biometric | Fingerprint or face, usually releasing a key stored on the device | Laptops and phones |

**Single sign-on (SSO)** lets users sign in once and reach many applications through an identity provider, which also gives one place to enforce MFA and remove access when someone leaves.

### Risk vocabulary

A **vulnerability** is a weakness; a **threat** is something that could exploit it; an **exploit** is the method; **risk** combines likelihood and impact. Security controls reduce risk; they rarely remove it, which is why monitoring and response remain necessary.

## Enforce least privilege and non-repudiation across teams

The contractor's plan for the firm:

| Area | Change |
|---|---|
| Segmentation | VLANs for staff PCs, servers, printers, guests and management; firewall rules between them; guests internet only |
| Authentication | Individual accounts, MFA for email, VPN and remote access; WPA3-Enterprise for staff Wi-Fi with RADIUS |
| Authorization | Client folders by team group; admins get separate admin accounts used only for admin work |
| Accounting | Central logging of file access, sign-ins and firewall events, kept 12 months |
| Encryption | HTTPS everywhere, BitLocker on laptops, encrypted backups, VPN for remote staff |
| Availability | Two internet links, UPS, nightly backups with an off-site copy |

Example firewall rule set between zones (simplified):

```
Allow  STAFF   -> SERVERS   TCP 445, 443      (file shares, web apps)
Allow  STAFF   -> PRINTERS  TCP 9100, 631
Allow  MGMT    -> ALL       TCP 22, 443       (admins only)
Allow  GUEST   -> INTERNET  any
Deny   GUEST   -> any internal
Deny   any     -> any       (log)
```

The audit answers become concrete: segmentation and access groups protect confidentiality, logging and change control protect integrity, and redundancy and backups protect availability.

Eliminate shared local accounts immediately in favor of individual TACACS+ or RADIUS logins backed by MFA so every configuration edit ties to a named engineer.

For the audit, do a small access review before changing the whole office. Name the resource first, then list which role needs it and why. Staff need client shares and approved web applications. Printers need print traffic from staff and management, but no connection to the file server. Guest devices need DNS and internet access, but no route to internal subnets. Network administrators need management access from a controlled admin workstation, with named accounts and MFA. A deny log for a guest-to-server attempt is useful evidence; a successful connection would show that the boundary is still wrong. Record the test device, source and destination zones, rule result, timestamp, and change ticket. This is a safe validation plan because it checks reachability with approved test accounts and does not probe unknown systems or alter production data.

When a contractor leaves, the identity provider should disable the named account, revoke active sessions where supported, and remove group membership. The network team should also review local switch accounts and VPN access, since those may not follow the cloud identity automatically. Test the result with an approved account that should now be denied, then confirm the denial appears in the central log. Keeping the approval, test result, and log event together makes the review repeatable and helps distinguish a blocked request from a missing route or a failed login.

:::predict Which security concept ensures every request is verified regardless of whether it comes from the LAN or WAN?
Zero trust eliminates implicit network-location trust and validates identity, device health, and authorization on every connection.
:::

:::warning Avoid keeping default vendor credentials on switches, APs, or cameras
- **Flat networks.** One infected PC reaches every server. Segment and filter.
- **Shared admin accounts.** No accountability and passwords spread. Use individual and separate admin accounts.
- **Calling two passwords MFA.** Both are "something you know". Add a second factor type.
- **Expired certificates.** Services break and users learn to click through warnings. Track expiry dates.
- **Encryption in transit only.** A stolen laptop exposes everything. Encrypt at rest too.
- **Treating zero trust as a product.** It is an approach: identity, device health and context checks for each access.
:::

:::exam-lens Connect core security principles to real network architectures
- Apply the CIA triad and AAA to scenarios, and know RADIUS, TACACS+, LDAP, Kerberos, SAML.
- Identify MFA factor types.
- Explain encryption in transit and at rest, symmetric versus asymmetric, PKI and certificates.
- Apply least privilege, defense in depth, segmentation and zero trust.
- Recognize compliance drivers such as PCI DSS and GDPR.

Key takeaways:

- Confidentiality, integrity and availability are the goals; AAA controls and records access.
- MFA uses different factor types and stops most stolen-password attacks.
- Encrypt in transit and at rest; PKI makes public keys trustworthy.
- Least privilege, defense in depth, segmentation and zero trust shape secure designs.
- Compliance rules often turn these principles into requirements.
:::
