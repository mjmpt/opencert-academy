---
id: ocif-l-3.2
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-3.2]
lang: en
title: "Cloud Guard, Security Zones, and Vault key management"
summary: "Learn how OCI Cloud Guard detects and remediates misconfigurations, how Security Zones prevent unsafe resource changes, and how OCI Vault protects keys and secrets."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/cloud-guard/home.htm
    title: "Cloud Guard (Oracle)"
    checked: 2026-12-30
    expect: ["Cloud Guard"]
  - url: https://docs.oracle.com/iaas/Content/security-zone/using/security-zones.htm
    title: "Overview of Security Zones (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Security Zones"]
  - url: https://docs.oracle.com/iaas/Content/KeyManagement/Concepts/keyoverview.htm
    title: "Overview of Vaults and Key Management (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Vaults and Key Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security operations morning triage
During a busy release week, a developer accidentally sets an Object Storage bucket to public read access, another team creates a Compute VM with a public IP inside a restricted production compartment, and security compliance mandates rotating database master encryption keys inside customer-controlled HSMs. Relying on quarterly manual audits catches these issues too late. OCI provides **Cloud Guard**, **Security Zones**, and **Vault** to detect, prevent, and protect against these exact risks.
:::

## OCI Cloud Guard: continuous posture monitoring and remediation

**OCI Cloud Guard** is a cloud security posture management (CSPM) service that continuously monitors your OCI tenancy for security misconfigurations and suspicious user or resource activity, then triggers automated or manual remediation.

Understanding Cloud Guard's four core components is essential for `ocif-3.2`:

1. **Targets**: Define the scope of compartments Cloud Guard monitors (typically the root compartment so all child compartments are covered across regions).
2. **Detector Recipes**: Rules that continuously inspect configuration state and activity logs to identify **Problems**. Oracle provides managed recipes covering:
   - **Configuration Detectors**: Spot insecure setups such as a public Object Storage bucket, a Security List allowing `0.0.0.0/0` on port 22, an IAM user without MFA, or an unencrypted/unmanaged resource.
   - **Activity Detectors**: Spot suspicious actions in OCI Audit logs such as API calls from malicious IPs, stopped audit logging, or unusual IAM privilege changes.
   - **Threat Detectors**: Correlate anomalous patterns indicating compromised accounts or potential data exfiltration.
3. **Problems and Risk Score**: Each finding produces a Problem with a severity level (Critical, High, Medium, Low, Minor) contributing to a unified tenancy **Risk Score**.
4. **Responder Recipes**: Define automated remediation actions triggered when a Detector identifies a Problem, such as automatically making a public bucket private, stopping a compromised Compute instance, rotating/disabling a suspicious IAM user's key, or sending an alert through OCI Events and Notifications.

Note that **Cloud Guard is detective and reactive**: it discovers a misconfiguration *after* a resource is created or changed (or suspicious activity occurs) and then alerts or remediates it.

## OCI Security Zones: preventive policy guardrails

While Cloud Guard detects and fixes misconfigurations *after* they happen, **OCI Security Zones** operate **preventively** at creation or update time.

A **Security Zone** links a compartment (and its child compartments) to a **Security Zone Recipe** made up of strict security policies. Whenever a user, Terraform script, or API client tries to create or modify a resource inside a Security Zone in a way that violates a recipe policy, **OCI blocks the API operation before the resource is created or changed**.

Examples of preventive rules enforced by Oracle-managed Security Zone recipes include:

- Deny making an Object Storage bucket **public**.
- Deny creating resources inside a Security Zone without **customer-managed Vault encryption keys** (when specified).
- Deny moving sensitive resources **out** of a Security Zone compartment into a less secure compartment.
- Deny creating public IP addresses or insecure internet-facing rules on restricted subnets.
- Require automated Block Volume and database backups.

| Security service | Primary enforcement timing | Scope | Core action |
|---|---|---|---|
| **OCI Cloud Guard** | **Detective / Reactive** (monitors continuously after changes) | Tenancy or selected compartment targets | Flags **Problems**, computes **Risk Score**, runs **Responders** |
| **OCI Security Zones** | **Preventive** (blocks non-compliant API calls before creation/update) | Compartment and its subcompartments | Rejects forbidden actions matching the **Security Zone Recipe** |
| **OCI Vault** | **Cryptographic lifecycle protection** | Regional vault holding HSM keys and secrets | Stores **CMKs**, encrypts data keys, stores application **Secrets** |

:::exam-lens Cloud Guard versus Security Zones
Memorize the clean contrast between these two services for `ocif-3.2`:
- Need to **detect existing public buckets, monitor suspicious login activity across the tenancy, and auto-remediate findings** -> **OCI Cloud Guard**.
- Need to **block anyone (even an administrator) from creating a public bucket or launching a public-IP VM inside a production compartment in the first place** -> **OCI Security Zones**.
Together, Security Zones enforce preventive guardrails on sensitive compartments while Cloud Guard monitors posture across the whole tenancy.
:::

## OCI Vault: encryption keys and secrets management

**OCI Vault** is a managed cryptographic service that centrally stores and manages **master encryption keys** and **secrets** (passwords, API tokens, certificates, SSH keys) backed by **FIPS 140-2 / 140-3 Level 3 validated Hardware Security Modules (HSMs)**.

Key OCI Vault concepts to know:

- **Vault**: A regional logical container holding keys and secrets. OCI offers two vault types:
  - **Virtual Private Vault**: Provides a **dedicated, isolated partition on an HSM** exclusively for your tenancy, suited for strict compliance or high-throughput cryptographic operations.
  - **Default (Shared) Vault**: Runs on multi-tenant HSM infrastructure shared logically across customers at lower cost (no hourly dedicated HSM partition fee).
- **Master Encryption Keys**: Used with OCI services (Block Volume, Object Storage, File Storage, Autonomous Database, OKE) to enforce **Customer-Managed Keys (CMKs)** instead of Oracle-managed keys. You can generate keys inside OCI Vault or **import your own keys (BYOK)**, rotate key versions on demand or automatically, and disable or schedule deletion of keys to revoke access immediately.
- **Software-protected vs HSM-protected keys**: Master encryption keys can be stored in HSMs (keys never leave the HSM in plaintext) or software-protected (for lower-cost dev/test needs).
- **Secrets**: Encrypted credentials (such as database passwords or third-party API keys) stored inside a Vault so applications fetch them dynamically over IAM-authenticated APIs instead of hardcoding secrets in source code or environment files.

## How Vault envelope encryption protects data

OCI Vault uses **envelope encryption** so services encrypt terabytes of disk blocks or objects quickly without sending entire payloads across the network to the HSM:

1. You create a **Master Encryption Key (MEK)** inside an OCI Vault (either generated in the HSM or imported via BYOK). The MEK never leaves the HSM boundary in plaintext.
2. When Object Storage or Block Volume writes data, it generates a local **Data Encryption Key (DEK)** to encrypt the actual bytes using AES-256.
3. OCI Vault encrypts the small DEK using your Master Encryption Key inside the HSM and stores the encrypted DEK alongside the resource metadata.
4. When an authorized workload reads the data, the service calls OCI Vault to unwrap the DEK in memory. If an administrator disables or revokes the Master Encryption Key in Vault, decrypting the DEK fails immediately across every dependent volume or bucket.

For automated compliance verification, security teams query Vault key metadata and Security Zone posture from the OCI Console or CLI, verifying that every production volume points to the expected Vault OCID rather than default keys.

## Interactive decision lab: Cloud Guard, Security Zones, and Vault

Walk through three security operations tickets below and select the OCI service that solves each requirement directly.

```oca-lab
{
  "id": "ocif-l-3-2-security-services-branch",
  "type": "branch",
  "title": "Match security controls to Cloud Guard, Security Zones, and Vault",
  "prompt": "Triage three security requirements for the regulated production compartment and pick the right OCI security service.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "t1",
  "nodes": {
    "t1": {
      "prompt": "Ticket 1: Compliance mandates that NO developer or script may ever create a public Object Storage bucket inside the ProdFinance compartment; the API call itself must be rejected immediately.",
      "choices": [
        {
          "label": "Create a Security Zone on ProdFinance with a recipe forbidding public buckets",
          "next": "t2",
          "verdict": "best",
          "outcome": "Preventive enforcement blocks public buckets before creation",
          "explain": "OCI Security Zones evaluate policies at request time and reject non-compliant resource creations or updates."
        },
        {
          "label": "Enable Cloud Guard Detector Recipes without Security Zones",
          "next": "t2",
          "verdict": "avoid",
          "outcome": "Detective only; bucket becomes public briefly before remediation",
          "explain": "Cloud Guard detects and remediates misconfigurations after they occur rather than blocking the creation API call."
        },
        {
          "label": "Store a warning note inside OCI Vault Secrets",
          "next": "t2",
          "verdict": "avoid",
          "outcome": "Vault manages keys and secrets, not bucket policy enforcement",
          "explain": "OCI Vault handles cryptographic keys and secrets rather than compartment configuration guardrails."
        }
      ]
    },
    "t2": {
      "prompt": "Ticket 2: The SOC team wants a single tenancy-wide dashboard scoring configuration drift, alerting on suspicious IAM logins from unusual countries, and auto-disabling exposed user keys.",
      "choices": [
        {
          "label": "Configure OCI Cloud Guard with Configuration, Activity, and Threat Detector/Responder recipes",
          "next": "t3",
          "verdict": "best",
          "outcome": "Continuous CSPM detection, risk scoring, and automated remediation",
          "explain": "Cloud Guard continuously inspects configurations and Audit activity across compartments, assigns a Risk Score, and executes Responder recipes."
        },
        {
          "label": "Deploy OCI Bastion across every subnet",
          "next": "t3",
          "verdict": "avoid",
          "outcome": "Bastion secures SSH/port forwarding, not tenancy-wide CSPM",
          "explain": "OCI Bastion provides temporary private SSH access rather than monitoring IAM logins or configuration drift."
        },
        {
          "label": "Attach an NSG to every Compute VNIC",
          "next": "t3",
          "verdict": "avoid",
          "outcome": "NSGs filter VCN packet traffic only",
          "explain": "Network Security Groups control VCN ingress/egress packets, not tenancy-wide posture scoring or IAM anomaly detection."
        }
      ]
    },
    "t3": {
      "prompt": "Ticket 3: Auditors require storing database passwords securely out of source code and encrypting Block Volumes with customer-controlled HSM keys that reside on a dedicated HSM partition.",
      "choices": [
        {
          "label": "Create an OCI Virtual Private Vault holding Customer-Managed Keys (CMKs) and Secrets",
          "verdict": "best",
          "outcome": "Dedicated HSM partition for CMKs plus centralized Secrets",
          "explain": "A Virtual Private Vault provides an isolated HSM partition for customer-managed encryption keys and manages application secrets securely."
        },
        {
          "label": "Rely on default Oracle-managed Block Volume encryption and store passwords in Compute metadata",
          "verdict": "avoid",
          "outcome": "Misses customer HSM key ownership and exposes plaintext metadata",
          "explain": "Default encryption uses Oracle-managed keys, and instance metadata is readable inside the VM rather than protected as a Vault Secret."
        },
        {
          "label": "Enable a Security Zone without creating a Vault",
          "verdict": "avoid",
          "outcome": "Security Zones enforce policies but do not store keys or secrets",
          "explain": "Security Zones require a Vault to supply customer-managed keys; they do not generate or store cryptographic keys themselves."
        }
      ]
    }
  }
}
```

:::predict A developer deploys a new application inside a Security Zone compartment and attempts to launch a public Object Storage bucket. The request fails immediately with an authorization/policy violation error before the bucket appears in the Console. Which OCI service blocked the request?
**OCI Security Zones** blocked the request. Security Zones enforce preventive security policies on a compartment at API evaluation time, rejecting non-compliant creations or updates before they take effect.
:::

:::warning Operational details to keep straight
- **Cloud Guard Responders do not run silently without enabling them**: When setting up Cloud Guard, confirm whether responders are set to notify only or auto-remediate so automated actions never surprise application teams during testing.
- **Vault key deletion has a safety delay**: Deleting an active master encryption key in OCI Vault enforces a configurable pending deletion waiting period (7 to 30 days) because permanently destroying a key renders all data encrypted by that key unreadable forever.
:::

Combining **Security Zones** for preventive compartment guardrails, **Cloud Guard** for tenancy-wide detection and remediation, and **OCI Vault** for dedicated HSM key ownership and secrets keeps production environments compliant continuously.
