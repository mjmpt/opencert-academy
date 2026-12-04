---
id: cdl-l-5.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: en
title: "\"Network and data protection products, and how Google Cloud earns trust\""
summary: "What Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection and Confidential Computing do, and how transparency, audits, sovereignty and data residency build trust."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["VPC network", "firewall"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud VPN", "IPsec"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Dedicated Interconnect", "Partner Interconnect"]
  - url: https://cloud.google.com/armor/docs/cloud-armor-overview
    title: "Cloud Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DDoS", "WAF"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Identity-Aware Proxy"]
  - url: https://cloud.google.com/certificate-manager/docs/overview
    title: "Certificate Manager overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Certificate Manager"]
  - url: https://cloud.google.com/security/compliance
    title: "Compliance resource center (Google Cloud)"
    checked: 2026-11-24
    expect: ["compliance", "Compliance Reports Manager"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Assured Workloads", "data residency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An insurance company in Germany is moving its policy administration system to Google Cloud. The works council, the data protection officer and the regulator each have questions. The network team must connect the head office datacenter. The web team must protect the customer portal from attacks. Claims adjusters working from home need access to an internal app without a clunky VPN. And the data protection officer asks: "How do we know Google does what it says, and can we keep our data in the EU?"

## What you need to know

### Network security products

- **Cloud VPC (Virtual Private Cloud)**: a private, software-defined network for your Google Cloud resources. VPC networks are global, with subnets in the regions you choose. Resources talk over internal IP addresses without going over the internet.
- **Firewalls**: VPC firewall rules and policies allow or deny traffic to and from resources based on IP ranges, protocols, ports, tags and service accounts. Default-deny for incoming traffic, with only needed ports opened, follows least privilege.
- **Cloud VPN**: securely extends your on-premises network to your VPC network through an encrypted **IPsec** tunnel over the internet. Quick to set up, good for moderate bandwidth.
- **Cloud Interconnect**: a private, high-bandwidth connection between your network and Google's that does not go over the public internet. **Dedicated Interconnect** is a direct physical link in a colocation facility; **Partner Interconnect** connects through a supported service provider.
- **Cloud Armor**: protects internet-facing applications behind Google's load balancers against **DDoS** attacks and, as a **web application firewall (WAF)**, against common web attacks such as SQL injection and cross-site scripting.
- **Identity-Aware Proxy (IAP)**: controls access to applications and VMs based on user identity and context, instead of network location. A zero-trust way to reach internal apps without a VPN.
- **Certificate Manager**: obtains, deploys and manages TLS certificates for your services, including automatic renewal, so encrypted connections do not break when a certificate expires.

| Need | Product |
|---|---|
| Private network for cloud resources | Cloud VPC |
| Allow or block traffic by rule | Firewall rules and policies |
| Encrypted link to the office over the internet | Cloud VPN |
| Private, high-bandwidth link to a datacenter | Cloud Interconnect |
| Stop DDoS and web attacks at the edge | Cloud Armor |
| Reach internal apps by identity, no VPN | Identity-Aware Proxy |
| Manage and renew TLS certificates | Certificate Manager |

### Data, identity and visibility products

- **IAM**: who can do what on which resource.
- **Cloud Logging**: collects, stores and searches logs, including Cloud Audit Logs, for investigation and compliance evidence.
- **Sensitive Data Protection**: discovers, classifies and de-identifies sensitive data, such as names, tax IDs or health data, for example by masking it in test datasets.
- **Confidential Computing**: keeps data encrypted while it is being processed.

### How Google Cloud earns and keeps trust

Trust is built with evidence, not promises. The exam guide names several mechanisms:

- **Transparency reports**: Google publishes data about government requests for user data and how it responds, and documents its policies for such requests.
- **Third-party audits**: independent auditors check Google Cloud against standards such as ISO/IEC 27001, SOC 1, SOC 2 and SOC 3, and PCI DSS.
- **Compliance resources**: the compliance resource center lists certifications and regulations, and customers can download audit reports through the **Compliance Reports Manager**.
- **Digital sovereignty**: giving customers control over their data, operations and software, for example over who can access data and where keys are held.
- **Data residency**: choosing the geographic location where data is stored. **Assured Workloads** helps enforce this with data boundaries, for example restricting resources to EU regions, together with access and personnel controls.

| Trust question | Mechanism |
|---|---|
| Does Google follow its own rules? | Third-party audits and certifications |
| Can we get the evidence? | Compliance Reports Manager |
| What about government requests? | Transparency reports and published policies |
| Can our data stay in the EU? | Data residency with regional data boundaries (Assured Workloads) |
| Do we keep control? | Sovereignty options: key control, access controls |

## How it works in practice

The insurer's cloud architect writes the security design.

```text
Connectivity
  head office  -> Partner Interconnect (2 links) to europe-west3
  branch sites -> Cloud VPN (IPsec) as backup path
Network
  one VPC, subnets in europe-west3 and europe-west4
  firewall: deny all ingress; allow 443 from load balancer ranges only
Customer portal
  external Application Load Balancer + Cloud Armor (DDoS, WAF rules)
  certificates: Certificate Manager, auto renewal
Adjuster app
  behind Identity-Aware Proxy; group claims-adjusters; managed devices only
Data
  Sensitive Data Protection masks customer data in test projects
  Cloud Logging keeps audit logs for 1 year
Compliance
  Assured Workloads folder with EU data boundary
  download ISO 27001 and SOC 2 reports from Compliance Reports Manager
```

### Answering the data protection officer

Data stays in EU regions because the Assured Workloads boundary blocks resources elsewhere. Independent audit reports show that controls are tested. Transparency reports show how Google handles government requests. Audit logs show who accessed what. The regulator receives the same evidence.

### Answering the adjusters

They open the internal app in a browser. IAP checks their identity and that their device is managed, then lets them in. No VPN client, and the app is never exposed to the open internet.

## Common pitfalls

- **Choosing VPN when the need is a large, private, steady link.** Cloud Interconnect gives higher bandwidth and does not use the public internet.
- **Using firewall rules to stop web attacks.** Network firewalls filter ports and addresses; Cloud Armor's WAF inspects web requests.
- **Opening internal apps to the internet or a broad VPN.** IAP gives identity-based access instead.
- **Letting certificates expire.** Certificate Manager automates renewal.
- **Confusing data residency with sovereignty.** Residency is where data is stored; sovereignty is broader control over data, access and operations.

## Exam focus

- Match Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, IAP and Certificate Manager to use cases.
- Recognize the roles of IAM, Cloud Logging, Sensitive Data Protection and Confidential Computing.
- Describe how transparency reports, third-party audits, compliance resources, digital sovereignty and data residency build customer trust.

## Summary

- VPC and firewalls create and guard private cloud networks.
- Cloud VPN uses IPsec over the internet; Cloud Interconnect is a private, high-bandwidth link.
- Cloud Armor blocks DDoS and web attacks; IAP gives identity-based access without VPN.
- Certificate Manager keeps TLS certificates valid.
- Sensitive Data Protection finds and masks sensitive data.
- Audits, transparency reports, compliance reports, sovereignty and data residency earn trust.
