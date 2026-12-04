---
id: cbr-l-2.11
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.11]
lang: en
title: "\"Certificate components: subject, issuer, validity, key, signature, SAN\""
summary: "The fields of an X.509 certificate (version, serial number, signature algorithm, issuer, validity, subject, subject public key info, extensions such as SAN, key usage and basic constraints) and how to read them in a scenario to spot a misissued, expired or malicious certificate."
origin: ai-draft
sources:
  - url: https://datatracker.ietf.org/doc/html/rfc5280
    title: "RFC 5280, Internet X.509 PKI Certificate and CRL Profile"
    checked: 2026-11-25
    expect: ["certificate", "subject public key info"]
  - url: https://csrc.nist.gov/glossary/term/certificate_authority
    title: "Certificate authority (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["certificate authority"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An analyst investigating a suspected phishing site and a strange internal service collects three certificates. The first is presented by `login.micr0soft-support.example`, which users reached from a phishing email. The second is presented by an internal web server that users say "suddenly shows a warning". The third is presented by an outbound HTTPS connection from a workstation to an IP address with no DNS name. The shift lead asks the analyst to read each certificate field by field and explain what it reveals.

## What you need to know

### The X.509 certificate

A **certificate** binds a public key to an identity, and is digitally signed by a **certificate authority (CA)**. The format used on the internet is **X.509 version 3**, profiled in RFC 5280. A certificate has three parts: the to-be-signed content (tbsCertificate), the signature algorithm, and the CA's signature value.

### The main fields

| Field | Meaning | What to check |
|---|---|---|
| Version | Usually v3 (value 2) | v3 is needed for extensions |
| Serial number | Unique number assigned by the issuing CA | Used in revocation lists; identifies the certificate |
| Signature algorithm | Algorithm the CA used to sign (for example sha256WithRSAEncryption, ecdsa-with-SHA256) | Weak algorithms such as SHA-1 or MD5 are a red flag |
| Issuer | Distinguished name of the CA that signed it | Who vouches for the certificate; self-signed if same as subject |
| Validity | Not Before and Not After dates | Expired or not-yet-valid certificates fail; very new certificates on suspicious sites are notable |
| Subject | Distinguished name of the owner (for example CN=www.example.com, O=Example Corp) | Who the certificate is for |
| Subject public key info | The public key and its algorithm (RSA 2048, EC P-256) | Key type and strength |
| Extensions | Additional information (v3) | See below |
| Signature value | The CA's signature over the content | Verifies the certificate was issued by the issuer and not altered |

### Important extensions

- **Subject Alternative Name (SAN)**: the DNS names, IP addresses or email addresses the certificate is valid for. Browsers check the hostname against the SAN, not the common name. A wildcard such as `*.example.com` covers one level of subdomains.
- **Key usage**: what the key may do (digital signature, key encipherment, certificate signing).
- **Extended key usage (EKU)**: purposes such as server authentication, client authentication, code signing.
- **Basic constraints**: whether the certificate is a CA (CA:TRUE) and may sign other certificates.
- **Authority key identifier and subject key identifier**: link a certificate to its issuer's key.
- **CRL distribution points and authority information access**: where to check revocation (CRL, OCSP) and where to fetch the issuer certificate.

### Self-signed versus CA-signed

A **self-signed** certificate has the same issuer and subject and is signed with its own private key. Root CA certificates are self-signed by design. A self-signed certificate on a public website or an unknown C2 server is not trusted by browsers and is a common indicator of test systems or attacker infrastructure.

### Reading certificates for security

- **Phishing sites** often use valid, free, domain-validated certificates. A padlock means the connection is encrypted to that domain, not that the domain is legitimate. Check the subject and SAN names carefully for lookalikes.
- **Expired or mismatched certificates** on internal systems cause warnings that train users to click through, which helps attackers.
- **C2 servers** may use self-signed certificates with default or random subjects, or very recent certificates.
- **Certificate transparency logs** record publicly issued certificates, so you can search for certificates issued for your own domains, including lookalikes.

### Certificate formats you will meet

Certificates are stored in different encodings. **PEM** files are Base64 text between `BEGIN CERTIFICATE` and `END CERTIFICATE` lines, common on Linux and web servers. **DER** is the same content in binary. **PKCS#12** files (.pfx or .p12) bundle a certificate with its private key, protected by a password; finding one on a file share or in an email is a serious finding, because it contains the private key.

## How it works in practice

The analyst examines the three certificates with openssl.

```text
$ openssl x509 -in cert1.pem -noout -subject -issuer -dates -ext subjectAltName
subject=CN = login.micr0soft-support.example
issuer=C = US, O = Example Free CA, CN = Example DV CA 2
notBefore=Nov 21 08:12:00 2026 GMT
notAfter=Feb 19 08:11:59 2027 GMT
X509v3 Subject Alternative Name:
    DNS:login.micr0soft-support.example, DNS:www.micr0soft-support.example
```

Certificate 1: valid and CA-signed, but for a lookalike domain using a zero instead of the letter o, issued three days ago. The padlock is real; the site is a phishing page. Add the domain to block lists and report it.

```text
$ openssl x509 -in cert2.pem -noout -subject -issuer -dates -ext subjectAltName
subject=CN = intranet.corp.example
issuer=DC = example, DC = corp, CN = Corp Issuing CA 01
notBefore=Nov 24 2025 GMT
notAfter=Nov 24 2026 GMT
X509v3 Subject Alternative Name:
    DNS:intranet.corp.example
```

Certificate 2: issued by the internal CA, correct name, but expired on 2026-11-24. That explains the warning. It is an operations problem, not an attack, but it should be renewed quickly so users do not learn to ignore warnings.

```text
$ openssl x509 -in cert3.pem -noout -subject -issuer -dates -text | grep -E "Signature Algorithm|CA:"
subject=C = XX, ST = Default, O = Default Company Ltd
issuer=C = XX, ST = Default, O = Default Company Ltd
notBefore=Nov 22 2026 GMT   notAfter=Nov 22 2036 GMT
Signature Algorithm: sha256WithRSAEncryption
CA:TRUE
```

Certificate 3: self-signed (issuer equals subject), default placeholder values, ten-year validity, created two days ago, and marked as a CA. On an outbound connection to a bare IP address from a workstation, this strongly suggests attacker infrastructure. The analyst escalates the workstation for investigation.

## Common pitfalls

- **Treating a padlock as proof of legitimacy.** It proves encryption to a domain, not who runs it.
- **Checking only the common name.** Browsers validate against the SAN.
- **Ignoring issue dates.** Brand-new certificates on suspicious domains are a useful signal.
- **Overlooking self-signed certificates on outbound traffic.** They often indicate test systems or C2.
- **Letting internal certificates expire.** Warnings teach users to click through.

## Exam focus

- Identify certificate fields: version, serial number, signature algorithm, issuer, validity, subject, public key, extensions and signature.
- Explain SAN, key usage, extended key usage and basic constraints.
- Recognize self-signed, expired, mismatched and lookalike certificates in a scenario.

## Summary

- An X.509 certificate binds a public key to a subject and is signed by an issuer CA.
- Validity dates, issuer and signature algorithm show who vouches for it, when, and how strongly.
- The SAN lists the names the certificate is valid for; browsers check it.
- Self-signed and newly issued certificates on unknown servers are investigation leads.
- A valid certificate only proves encryption to a name; check the name itself.
