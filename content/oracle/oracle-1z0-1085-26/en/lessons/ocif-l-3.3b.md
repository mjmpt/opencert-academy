---
id: ocif-l-3.3b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-3.3]
lang: en
title: "Policies, dynamic groups, federation, MFA, and least privilege"
summary: "Write OCI IAM policy statements using verbs and resource types, configure dynamic groups for workloads, federate corporate SSO, and enforce MFA."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/overview.htm
    title: "Overview of Identity and Access Management (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Identity and Access Management"]
  - url: https://docs.oracle.com/iaas/Content/Identity/policyreference/policyreference.htm
    title: "Policy Reference (Oracle)"
    checked: 2026-12-30
    expect: ["Policy Reference"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IAM least-privilege audit finding
An internal security audit flagged two issues in an OCI tenancy: a custom Python script running on an application VM stores an administrator's long-lived static API key on disk to upload Object Storage logs, and operations staff keep separate local OCI passwords instead of using the company's single sign-on provider. Replacing static keys with **Dynamic Groups**, integrating **Federation + MFA**, and tightening **IAM policy verbs** resolves both findings cleanly.
:::

## Anatomy of an OCI IAM policy statement

An **OCI IAM Policy** is a document containing one or more human-readable `Allow` statements that specify what a group can do and where. Unlike some cloud providers, **OCI IAM policies have no explicit `Deny` statement**: all access starts denied implicitly, and policies only grant (`Allow`) specific permissions.

Every standard OCI policy statement follows this syntax:

`Allow <subject> to <verb> <resource-type> in <location> [where <conditions>]`

Each component serves a precise role:

1. **Subject**: A `group <group_name>`, `dynamic-group <dg_name>`, or `any-user` (avoid `any-user` for sensitive permissions).
2. **Verb**: Defines the level of access on the resource type, ordered strictly from least to most privilege:
   - **`inspect`**: List resources and view basic metadata (no confidential data or credentials).
   - **`read`**: Includes `inspect`, plus reading the actual resource contents and full metadata (for example, downloading objects or reading config files).
   - **`use`**: Includes `read`, plus using or updating existing resources (for example, launching a VM onto an existing subnet or starting/stopping VMs), **without** creating or deleting the target resource type itself (with minor service-specific exceptions).
   - **`manage`**: Includes `use` and full permissions to create, update, and delete the resource type.
3. **Resource-type**: Can be an aggregate family (`all-resources`, `virtual-network-family`, `instance-family`, `object-family`) or a specific resource (`buckets`, `objects`, `vcns`, `autonomous-databases`).
4. **Location**: Either `tenancy` (applies to the entire tenancy) or `compartment <compartment_name>` (or nested path `compartment Parent:Child`).
5. **Conditions (optional `where` clause)**: Narrows the statement by tags, target bucket name, IP **Network Source**, or request attributes (`where target.bucket.name='app-logs'`).

| OCI IAM Verb | View metadata / list | Read data / configs | Modify / attach existing | Create & delete resources |
|---|---|---|---|---|
| **`inspect`** | Yes | No | No | No |
| **`read`** | Yes | Yes | No | No |
| **`use`** | Yes | Yes | Yes (update/attach) | No |
| **`manage`** | Yes | Yes | Yes | Yes |

:::exam-lens Choosing the right IAM policy verb on 1Z0-1085-26
Pay close attention to the exact task described in exam questions:
- Auditors who only need to **list inventory and check resource names/tags without reading object contents** -> **`inspect`**.
- Application developers who must **attach VMs to an existing VCN/subnet without changing route tables or deleting the VCN** -> **`use virtual-network-family in compartment Network`**.
- Team leads who must **create, resize, and delete Compute VMs** inside their own compartment -> **`manage instance-family in compartment TeamApp`**.
:::

## Dynamic Groups, Instance Principals, and Resource Principals

Hardcoding user API keys or passwords inside Compute instances creates credential sprawl and rotation headaches. **Dynamic Groups** solve this by treating **OCI resources themselves** (such as Compute instances, Autonomous Databases, or OCI Functions) as security principals.

Instead of manually adding users to a group, you define a **matching rule** on the Dynamic Group using attributes such as compartment OCID, instance OCID, or defined tags:

- Example Compute matching rule: `All {instance.compartment.id = 'ocid1.compartment.oc1..exampleapp'}`
- Example Functions matching rule: `All {resource.type = 'fnfunc', resource.compartment.id = 'ocid1.compartment.oc1..examplefn'}`

Once a Dynamic Group matches a workload, you write an IAM policy referencing `dynamic-group <name>` (for example, `Allow dynamic-group app-workers-dg to manage objects in compartment AppLogs where target.bucket.name='daily-logs'`). Compute instances authenticate automatically via **Instance Principals** (short-lived certificates fetched locally from the OCI metadata service), while PaaS services like OCI Functions authenticate via **Resource Principals**. No static keys ever touch disk.

## Identity Federation, Single Sign-On (SSO), and MFA

Managing separate local cloud passwords for hundreds of employees increases support overhead and risk when staff leave the company. **Identity Federation** connects your OCI Identity Domain to an external enterprise **Identity Provider (IdP)** using **SAML 2.0** or **OIDC** (such as Oracle Identity Cloud Service, Microsoft Entra ID, Okta, or Ping Identity):

- **Centralized authentication and offboarding**: Employees sign in to the OCI Console using their corporate SSO credentials. Disabling an employee in the corporate directory immediately blocks their OCI Console sign-in without waiting for someone to manually deactivate a local OCI user account.
- **Group mapping**: SAML/OIDC group claims from the corporate IdP map directly to OCI IAM Groups inside the Identity Domain, keeping role assignments synchronized automatically when engineers join or leave project teams.
- **Multi-Factor Authentication (MFA)**: Enforces a second verification factor (authenticator app TOTP, FIDO2/WebAuthn hardware key, or push notification) during sign-in. In OCI Identity Domains, administrators configure **Sign-On Policies** requiring MFA for all administrators and human users (either enforced natively by OCI Identity Domains or by the federated corporate IdP).

## Putting least privilege together in practice

Writing clean IAM policies relies on pairing the narrowest **verb**, narrowest **resource-type**, and lowest **compartment** needed for the task:

- **Read-only compliance auditors**: `Allow group Auditors to inspect all-resources in tenancy` plus `Allow group Auditors to read audit-events in tenancy`. Auditors can inventory infrastructure and inspect API logs without downloading private customer objects.
- **Tag-restricted or compartment-restricted admins**: Attach workload policies directly to `compartment Production:Payments` rather than `tenancy`, and add `where` conditions (`where request.networkSource.name='CorpVPN'`) for privileged actions such as Vault key management or identity administration.
- **Workload automation**: Replace every static user API key on Compute VMs, OKE pods, or OCI Functions with **Dynamic Groups** using `instance.compartment.id` or `resource.type` matching rules so credentials rotate automatically in memory.

## Interactive decision lab: IAM least-privilege audit

Walk through three IAM audit tickets below and choose the OCI configuration that enforces least privilege without breaking operations.

```oca-lab
{
  "id": "ocif-l-3-3b-iam-audit-branch",
  "type": "branch",
  "title": "Resolve OCI IAM policy, dynamic group, and federation tickets",
  "prompt": "Review three IAM audit findings and select the least-privilege OCI IAM configuration for each case.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "i1",
  "nodes": {
    "i1": {
      "prompt": "Ticket 1: A Compute VM running a Python worker needs to upload log files to bucket app-logs inside compartment AppStorage without storing static API keys on the VM.",
      "choices": [
        {
          "label": "Create a Dynamic Group matching the VM's compartment and grant it permission to manage objects in AppStorage where target.bucket.name='app-logs'",
          "next": "i2",
          "verdict": "best",
          "outcome": "Keyless Instance Principal auth scoped to one bucket",
          "explain": "Dynamic Groups let Compute instances authenticate as Instance Principals using automatically rotated short-lived tokens with zero stored static keys."
        },
        {
          "label": "Create a dedicated IAM service user, download an API signing key, and copy it into /home/opc/.oci/",
          "next": "i2",
          "verdict": "avoid",
          "outcome": "Leaves long-lived static credentials on disk",
          "explain": "Static user API keys on Compute instances violate credential-hygiene best practices when Instance Principals are available."
        },
        {
          "label": "Make the app-logs bucket public with write access",
          "next": "i2",
          "verdict": "avoid",
          "outcome": "Allows anonymous internet uploads",
          "explain": "Never expose private logging buckets publicly to bypass IAM authentication."
        }
      ]
    },
    "i2": {
      "prompt": "Ticket 2: Developers in group DevTeam need to launch Compute instances into existing subnets inside the SharedNet compartment without creating, modifying, or deleting VCNs or subnets.",
      "choices": [
        {
          "label": "Grant Allow group DevTeam to use virtual-network-family in compartment SharedNet",
          "next": "i3",
          "verdict": "best",
          "outcome": "Allows attaching VNICs to existing subnets without network admin control",
          "explain": "The 'use' verb lets developers place instances onto existing subnets while blocking them from altering VCNs, route tables, or gateways."
        },
        {
          "label": "Grant Allow group DevTeam to manage virtual-network-family in compartment SharedNet",
          "next": "i3",
          "verdict": "avoid",
          "outcome": "Over-privileged; lets developers delete VCNs or open 0.0.0.0/0 gateways",
          "explain": "The 'manage' verb grants full create, edit, and delete privileges across the shared network."
        },
        {
          "label": "Grant Allow group DevTeam to inspect virtual-network-family in compartment SharedNet",
          "next": "i3",
          "verdict": "avoid",
          "outcome": "Too restrictive; launch fails because attaching VNICs requires 'use'",
          "explain": "The 'inspect' verb only lists metadata and does not permit attaching instance VNICs to subnets."
        }
      ]
    },
    "i3": {
      "prompt": "Ticket 3: Security requires blocking Console logins from outside the corporate VPN IP range for the FinanceAdmins group, even if a password is stolen.",
      "choices": [
        {
          "label": "Configure an IAM Network Source for the corporate VPN CIDRs, enforce MFA via Sign-On Policies, and add where request.networkSource.name='CorpVPN' to FinanceAdmins policies",
          "verdict": "best",
          "outcome": "Combines MFA with IP-restricted policy enforcement",
          "explain": "Network Sources restrict API/Console authorization to trusted corporate IP ranges, while MFA blocks stolen-password logins."
        },
        {
          "label": "Attach an NSG to the tenancy root compartment",
          "verdict": "avoid",
          "outcome": "NSGs attach to VCN VNICs, not IAM policies or Console logins",
          "explain": "Network Security Groups control VCN packet traffic, whereas IAM Network Sources and Sign-On Policies govern Console and API authorization."
        },
        {
          "label": "Add a Deny statement in the IAM policy blocking non-corporate IPs",
          "verdict": "avoid",
          "outcome": "Invalid syntax; OCI IAM policies only support Allow statements",
          "explain": "OCI IAM policies have no explicit Deny keyword; you restrict access via positive Allow statements with where conditions or Sign-On Policies."
        }
      ]
    }
  }
}
```

:::predict Where in the compartment hierarchy must a policy live to grant `NetAdmins` permission over `virtual-network-family` inside a child compartment named `Hub` located under parent compartment `Networking` (`Root -> Networking -> Hub`)?
The policy can attach to **`Root`**, **`Networking`**, or **`Hub`** directly (using `in compartment Networking:Hub` if attached at `Root`, or `in compartment Hub` if attached at `Networking` or `Hub`). Because policies inherit **downward**, attaching the policy at `Hub` itself keeps scope tightest, while attaching at `Networking` covers all sibling network compartments underneath `Networking`.
:::

:::warning Common IAM policy and federation mistakes
- **Forgetting there is no explicit `Deny` in OCI IAM policies**: Always write narrow `Allow` statements with `where` conditions rather than expecting a `Deny` rule to override a broad `Allow group ... to manage all-resources in tenancy`.
- **Creating a Dynamic Group without writing an IAM policy**: Matching rules only define *which instances belong to the group*; the Dynamic Group still has zero permissions until an `Allow dynamic-group` policy grants access.
- **Skipping MFA for emergency break-glass accounts**: Even when corporate SSO federation handles daily users, maintain a tightly protected local emergency administrator account with hardware/TOTP MFA enabled and credentials stored offline.
:::

Combining narrow `inspect`/`read`/`use`/`manage` verbs, Dynamic Groups for workloads, SAML/OIDC federation, and MFA keeps identity governance auditable and resilient across every compartment.
