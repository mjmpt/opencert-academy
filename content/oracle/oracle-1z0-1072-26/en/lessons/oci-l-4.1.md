---
id: oci-l-4.1
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-4.1]
lang: en
title: "OCI IAM architecture: tenancies, regions, identity domains, users and groups"
summary: "How Oracle Cloud Infrastructure organizes global IAM resources in the home region, separates user populations with identity domains, and maps federated users, MFA, and groups to policies."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/overview.htm
    title: "Overview of Identity and Access Management (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Identity and Access Management"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Identity/domains/overview.htm
    title: "Managing Identity Domains (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Identity Domains"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Tasks/managinggroups.htm
    title: "Managing Groups (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Groups"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-Region Onboarding Ticket
A logistics company opens a second OCI region in Frankfurt while all administrators work out of the Ashburn home region. At the same time, an external auditing firm needs temporary read-only access for six weeks under strict MFA rules without mixing contractor accounts into the internal workforce directory. Your team needs an IAM layout that keeps workforce federation intact, isolates partner identities, and replicates cleanly across subscribed regions.
:::

## Tenancy boundaries and global IAM replication

Every Oracle Cloud Infrastructure (OCI) environment starts with a **tenancy**, which is the isolated root account created when your organization signs up. When the tenancy is provisioned, Oracle assigns a **home region** and creates a **root compartment** whose Oracle Cloud Identifier (OCID) is identical to the tenancy OCID. A default group named `Administrators` is also created in the default identity domain, with a default policy granting that group full control over all resources in the tenancy.

Unlike compute instances or Virtual Cloud Networks (VCNs), IAM resources are **global**. You create and edit identity domains, users, groups, compartments, and IAM policies in your tenancy's **home region**. OCI automatically replicates those IAM definitions to every other region to which the tenancy subscribes. If the home region experiences a control-plane outage, workloads running in secondary regions continue authenticating against cached IAM data, though you cannot modify IAM policies or create new groups until the home region control plane is reachable again.

```text
Tenancy (OCID: ocid1.tenancy.oc1..aaaa...)
├── Home Region (us-ashburn-1)  <-- IAM writes happen here
│   ├── Root Compartment (same OCID as tenancy)
│   ├── Default Identity Domain (Workforce SSO + Admins)
│   └── Custom Identity Domain: Auditors (External MFA rules)
└── Subscribed Region (eu-frankfurt-1)  <-- IAM changes replicate here
    └── Regional Compute, VCN, Storage governed by replicated IAM
```

Every OCI resource receives a unique **OCID** formatted as `ocid1.<RESOURCE_TYPE>.<REALM>.<REGION>.<UNIQUE_ID>`. For global IAM objects such as users, groups, compartments, and policies, the `<REGION>` field is left blank (two consecutive dots, such as `ocid1.group.oc1..aaaa...`) because the identifier spans all subscribed regions.

:::predict Predict before checking: your tenancy home region is `us-ashburn-1`, and you subscribe to `eu-frankfurt-1`. You switch the Console region selector to Frankfurt and try to create a new IAM group. What happens?
The Console prompts or redirects you to create IAM resources in the home region (`us-ashburn-1`), or an API call sent directly to the Frankfurt IAM endpoint fails. IAM modifications must target the home region, after which OCI replicates the new group to Frankfurt.
:::

## IAM identity domains: Default vs custom domains

Modern OCI IAM uses **identity domains** as self-contained containers for users, groups, dynamic groups, federated identity providers, sign-on policies, and multi-factor authentication (MFA) settings. Every new tenancy includes a **Default** identity domain placed in the root compartment. If your organization only needs one workforce directory, you can keep all internal users, groups, and SSO integrations in that Default domain.

When you need separate authentication rules, password policies, branding, or administrative boundaries for distinct populations, you create **additional (custom) identity domains**. Each custom domain lives inside a designated compartment, so you can delegate domain administration to a compartment administrator without giving that person control over the Default domain or tenancy-wide `Administrators` group.

| Design dimension | Default identity domain | Custom identity domain |
|---|---|---|
| Creation and placement | Provisioned automatically in the root compartment | Created manually inside any chosen compartment |
| Primary use case | Internal administrators and primary workforce SSO | External partners, customer apps, or isolated dev/test identities |
| Authentication and MFA | Shares one set of sign-on and password policies | Independent sign-on policies, MFA rules, and external IdP links |
| Admin delegation | Controlled by tenancy or root domain admins | Can be delegated to domain admins scoped to a compartment |
| Policy group reference | `Allow group <GroupName> to ...` | `Allow group '<DomainName>'/'<GroupName>' to ...` |

OCI offers multiple identity domain types (such as Free, Oracle Apps, Oracle Apps Premium, Premium, and External User) that provide different tiers of lifecycle management, adaptive security, and application SSO limits. Check the OCI documentation for current domain type limits before choosing a domain type for external customer applications.

## Principals, users, groups, and credential types

An IAM **principal** is any entity allowed to interact with OCI resources. OCI recognizes three principal categories: **IAM users** (human or service accounts inside an identity domain), **instance principals** (Compute instances authenticated via dynamic groups), and **resource principals** (cloud services such as Functions or Data Science notebooks authenticated via dynamic groups).

For human access, you create **users** inside an identity domain and place them into **groups**. A critical rule of OCI IAM is that **policies never grant permissions directly to a user**. Every IAM `Allow` statement names a `group`, a `dynamic-group`, `any-user`, `any-group`, or an OCI `service`. A user acquires permissions strictly through membership in one or more groups. When a contractor leaves or moves teams, removing them from the group immediately revokes the group's policy grants.

| Credential type | Typical use case | Where configured |
|---|---|---|
| Console password | Interactive web sign-in to the OCI Console | User profile in the identity domain (paired with MFA) |
| API signing key | RSA public/private key pair for OCI CLI, SDKs, and REST calls | User settings -> API Keys (max 3 keys per user) |
| Auth token | Oracle-generated secret for Swift, OCIR Docker login, and SMTP | User settings -> Auth Tokens (max 2 tokens per user) |
| Customer secret key | Access key and secret key pair for the S3 Compatibility API | User settings -> Customer Secret Keys (max 2 per user) |
| Database password | Direct connection to Autonomous Database or OCI Database tools | User settings -> Database Passwords |

If an employee forgets their Console password or loses an MFA device, a domain administrator can reset the password or bypass MFA temporarily from the identity domain's Users page. Never share one user account or one RSA API signing key across multiple engineers, because OCI Audit logs attribute every API action to the calling principal's OCID.

## Federation and MFA inside an identity domain

Enterprises rarely maintain a second set of passwords inside OCI. Instead, you configure **identity federation** inside the relevant identity domain so employees sign in through an existing corporate identity provider (IdP) such as Microsoft Entra ID, Okta, or Ping Identity using **SAML 2.0** or **OpenID Connect (OIDC)**.

During federation setup, you establish a trust relationship between the external IdP and the OCI identity domain, then map external IdP groups to OCI groups inside that domain. When a user signs in via SSO, OCI reads the group assertion from the SAML or OIDC token and evaluates all OCI IAM policies attached to the mapped OCI groups. For the external auditing firm in the opening ticket, placing them in a separate `Auditors` identity domain lets you keep local domain accounts with mandatory TOTP or FIDO2 MFA enforcement while internal staff continue authenticating through corporate SAML federation in the Default domain.

## Managing domains, users, and groups with the OCI CLI

To inspect identity domains and provision an isolated `ExternalAuditors` group from an authorized workstation, target your home region and retrieve the domain endpoint URL first. Commands targeting an identity domain use the `oci identity-domains` namespace (which takes the domain's `--endpoint` URL) or `oci iam` for tenancy-level domain discovery.

```bash
# 1. List identity domains in the root compartment (run against home region)
oci iam domain list --compartment-id "$TENANCY_OCID" \
  --query "data[].{Name:displayName,State:\"lifecycle-state\",URL:url}" \
  --output table

# 2. Create a group inside the target identity domain endpoint
oci identity-domains group create \
  --endpoint "$DOMAIN_URL" \
  --display-name "ExternalAuditors" \
  --schemas '["urn:ietf:params:scim:schemas:core:2.0:Group"]'

# 3. Verify users in the domain before adding group members
oci identity-domains users list \
  --endpoint "$DOMAIN_URL" \
  --query "data.resources[].{User:userName,ID:id,Active:active}" \
  --output table
```

Notice the distinction: `oci iam domain list` queries the OCI control plane to return each domain's OCID and unique SCIM `--endpoint` URL, while `oci identity-domains` operations talk directly to that domain's endpoint to manage users, groups, and sign-on rules. When you later write an IAM policy for `ExternalAuditors` inside the `Auditors` domain, you must include the domain prefix `'Auditors'/'ExternalAuditors'`.

:::warning Common IAM domain and group mistakes
- **Forgetting the domain prefix in policies**: Writing `Allow group ExternalAuditors to ...` looks only in the **Default** identity domain. Groups in any non-default domain must be written as `'DomainName'/'GroupName'`.
- **Leaving local passwords enabled for federated admins**: If you configure SAML federation but do not enforce MFA or disable unneeded local passwords in the domain sign-on policy, attackers who guess a legacy local password bypass corporate SSO checks.
- **Trying to write policies per user**: OCI policy syntax rejects user names. Always place service accounts or individual engineers into a dedicated group even if the group has only one member.
:::

:::exam-lens Exam focus: IAM fundamentals and identity domains (oci-4.1)
Expect questions testing four core points: (1) IAM resources are global and managed only in the **home region**, replicating to all subscribed regions; (2) **identity domains** isolate user populations, federation, and MFA policies, and non-default domain groups require `'DomainName'/'GroupName'` syntax in policies; (3) permissions attach only to **groups** or **dynamic groups**, never directly to individual users; and (4) each credential type serves a distinct protocol (API signing key for CLI/SDK, Auth token for OCIR/Swift, Customer secret key for S3 compatibility).
:::
