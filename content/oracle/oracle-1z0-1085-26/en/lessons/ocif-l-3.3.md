---
id: ocif-l-3.3
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-3.3]
lang: en
title: "IAM concepts: tenancies, compartments, identity domains, users, and groups"
summary: "Understand OCI IAM architecture: tenancies, root and nested compartments, identity domains, users, groups, and how authentication and authorization work."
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

:::brief New enterprise tenancy onboarding
A multi-division company just activated its OCI tenancy and expects three business units (Payments, Analytics, and Shared Networking) to deploy workloads independently without stepping on each other's virtual networks or viewing sensitive production storage buckets. Without a structured compartment hierarchy and clear identity domain boundaries, every administrator either sees everything or gets blocked by missing permissions.
:::

## Authentication versus Authorization in OCI IAM

**OCI Identity and Access Management (IAM)** controls **who** can sign in to your OCI environment and **what** actions they may perform on which resources. Every API request, Console action, and CLI command passes through two distinct checks:

1. **Authentication (AuthN) ("Who are you?")**: Verifies the identity of a human user (Console username/password + MFA, or federated corporate SSO) or a software workload (API signing key, Auth Token, or short-lived Instance/Resource Principal certificate).
2. **Authorization (AuthZ) ("What are you allowed to do?")**: Evaluates **IAM Policies** attached to the tenancy or compartments to decide whether the authenticated principal may perform the requested API verb on the target resource.

By default, OCI enforces **implicit deny (zero privilege)**: newly created users belong to no groups, have zero permissions, and cannot view or create any cloud resource until an administrator places them in a group granted access by an IAM policy. (The only exception is the initial **Administrators** group created with the tenancy.)

## Tenancies and Compartments

At the top of your OCI account sits the **Tenancy**, which is your isolated root container created when you sign up for Oracle Cloud Infrastructure. Your tenancy owns a unique Oracle Cloud Identifier (**OCID**, formatted like `ocid1.tenancy.oc1..<unique_id>`) and serves as the **root compartment**.

A **Compartment** is a logical collection of related OCI resources used to isolate access, organize workloads, and track billing. Compartments are one of OCI's most distinctive governance concepts:

- **Logical, not physical**: A compartment is not tied to a single region. Resources inside one compartment (such as `ProdPayments`) can span Ashburn, Frankfurt, and Tokyo simultaneously.
- **Cross-compartment interaction works cleanly**: A Compute instance inside the `AppCompartment` can attach cleanly to a VCN subnet inside the `NetworkCompartment` as long as IAM policies allow the group to use that network resource.
- **Hierarchical nesting (up to 6 levels deep)**: You can nest child compartments inside parent compartments (for example, `Root -> Production -> Payments -> Database`). Policies attached to a parent compartment **inherit downward** automatically to all child compartments underneath it.
- **Moveable resources**: Most OCI resources (Compute instances, VCNs, Object Storage buckets) can be moved from one compartment to another after creation without downtime.

| Compartment rule | Behavior in OCI | Practical design benefit |
|---|---|---|
| **Nesting depth** | Up to **6 levels** below the root compartment | Mirrors enterprise org charts (Env -> BU -> Team) |
| **Policy inheritance** | Child compartments inherit parent policies | Write global audit/network baselines once at parent level |
| **Regional scope** | Global across all subscribed regions in the realm | One compartment structure works across every region |
| **Resource isolation** | Controls Console visibility and IAM permission boundaries | Prevents dev teams from modifying prod databases |

:::exam-lens Key Compartment behaviors on 1Z0-1085-26
Remember these three facts for `ocif-3.3`:
1. **The Tenancy IS the root compartment** (`ocid1.tenancy...`), created automatically at signup.
2. **Compartments span regions**; creating a compartment in your home region makes it available globally across every subscribed region in your realm.
3. **Policies inherit downward** from parent compartments to child compartments (up to 6 levels deep), never upward from child to parent.
:::

## Identity Domains, Users, and Groups

Modern OCI tenancies organize identities using **IAM Identity Domains**. An **Identity Domain** is a self-contained identity and access management container inside your tenancy representing a distinct user population, authentication configuration, MFA policy, and federation setup.

- **Default Identity Domain**: Created automatically when your tenancy is provisioned. Contains your initial tenancy administrators, standard groups, and local or federated users.
- **Additional (Secondary) Identity Domains**: Useful when separating completely different audiences inside one tenancy (for example, keeping **Workforce** employees federated with corporate Okta/Microsoft Entra ID in one domain, while isolating **External Partners** or **Test Sandbox** users in a separate domain with distinct password/MFA rules).

Inside an Identity Domain, administrators manage two core human identity building blocks:

- **Users**: Individual human accounts (or service accounts) with a persistent name and OCID. Users authenticate via Console passwords, MFA factors, API signing keys (for OCI CLI/SDK), Auth Tokens (for OCIR or Swift), or Customer Secret Keys (for S3-compatibility APIs).
- **Groups**: Named collections of users who share the same job function and access requirements (such as `NetworkAdmins`, `DBAs`, or `SecurityAuditors`). **OCI IAM policies never grant permissions directly to individual users**; policies always grant permissions to **Groups** (or **Dynamic Groups**). When an employee changes teams, you simply move their user account from one group to another rather than rewriting policy statements.

## Designing a clean enterprise compartment hierarchy

Before creating resources for the three business units in our opening scenario (Payments, Analytics, and Shared Networking), design a predictable compartment tree under the root compartment rather than dropping VCNs and databases directly into root:

1. **Create top-level functional or environment compartments**: Separate shared infrastructure (`SharedNetwork`, `SecurityTools`) from workload environments (`Production`, `NonProduction`).
2. **Nest business-unit compartments underneath**: Inside `Production`, create `Payments` and `Analytics` child compartments (level 2). Inside `Payments`, optionally create `PaymentsApp` and `PaymentsDB` (level 3), staying well within the 6-level depth cap.
3. **Delegate administration per compartment**: Assign `NetAdmins` to manage `SharedNetwork`, `PaymentsDBAs` to manage `PaymentsDB`, and `SecurityAuditors` to inspect everything from the root compartment downward. Because resources can reference objects across compartments (with matching IAM policies), VMs in `PaymentsApp` attach safely to private subnets in `SharedNetwork` without giving app developers permission to modify VCN gateways or route tables.

Administrators can verify the tenancy compartment tree and OCIDs quickly using the OCI CLI:

```bash
oci iam compartment list \
  --compartment-id ocid1.tenancy.oc1..exampletenancy \
  --compartment-id-in-subtree true \
  --output table
```

Notice the `--compartment-id-in-subtree true` flag, which traverses all nested child compartments beneath the root tenancy rather than returning only top-level compartments.

:::predict A newly hired database engineer receives an OCI Console login inside the Default identity domain and signs in successfully with MFA, yet sees zero Compute instances or Autonomous Databases in the `ProdDB` compartment. Why can the user sign in yet see nothing?
The user passed **Authentication** (valid credentials + MFA) inside the identity domain, but failed **Authorization** because new users start with **implicit deny** and are not yet assigned to a **Group** referenced by an IAM **Policy** on the `ProdDB` compartment.
:::

:::warning Compartment and Identity Domain traps
- **Do not confuse a Compartment with a VCN**: Compartments control **who can manage or view resources** (IAM governance and cost grouping); VCNs control **network IP routing and packet boundaries**. Placing two teams in different compartments does not isolate network traffic if both deploy into the same VCN subnet.
- **Keep the root compartment clean**: Avoid deploying day-to-day workloads directly into the root tenancy compartment. Create dedicated child compartments (`SharedNetwork`, `Security`, `Production`, `Sandbox`) so policies remain clean and least-privilege.
- **Prefix secondary domain groups in policies**: When referencing a group residing in a non-default identity domain inside an IAM policy, qualify the group with the domain name (`Allow group 'PartnersDomain'/'Auditors' to inspect all-resources in tenancy`).
:::

Organizing your tenancy with a clean multi-level compartment tree, isolated Identity Domains per user population, and role-based Groups sets the foundation for writing clear, least-privilege IAM policies.
