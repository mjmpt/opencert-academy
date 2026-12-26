---
id: pcse-l-1.1
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-1.1]
lang: en
title: "Managing Cloud Identity"
summary: "Configure Cloud Identity, Google Cloud Directory Sync, third-party SSO, super administrator safeguards, automated user lifecycle management, Admin SDK scripting, and Workforce Identity Federation."
origin: ai-draft
sources:
  - url: https://cloud.google.com/identity/docs/overview
    title: "Overview of Cloud Identity (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud identity", "groups"]
  - url: https://support.google.com/a/answer/106368
    title: "About Google Cloud Directory Sync (Google Workspace Help)"
    checked: 2026-12-08
    expect: ["google cloud directory sync"]
  - url: https://support.google.com/a/answer/172176
    title: "Make a user an admin (Google Workspace Help)"
    checked: 2026-12-08
    expect: ["super admin"]
  - url: https://cloud.google.com/iam/docs/workforce-identity-federation
    title: "Workforce Identity Federation (Google Cloud)"
    checked: 2026-12-08
    expect: ["workforce identity federation", "identity provider"]
  - url: https://cloud.google.com/architecture/identity/single-sign-on
    title: "Single sign-on architecture (Google Cloud)"
    checked: 2026-12-08
    expect: ["single sign-on", "saml"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise bank acquired a regional lender with 2,400 employees managed in an on-premises Active Directory domain. The security team just opened a high-priority ticket with four findings from an internal readiness review. First, engineers are creating unmanaged personal consumer accounts to access Google Cloud projects. Second, three former contractors still appear in Google Cloud IAM bindings because offboarding from Active Directory never removes their cloud access. Third, six engineers hold the Cloud Identity super administrator role for daily tasks. Fourth, an external audit firm needs temporary console access for 30 auditors without provisioning Google Cloud Identity user accounts for them. You must design a Cloud Identity and federation architecture that fixes all four findings.
:::

## What you need to know

### Cloud Identity as the identity foundation

**Cloud Identity** is Google Cloud's Identity as a Service (IDaaS) platform for managing users, groups, devices, and security policies under a verified organization domain. Every Google Cloud organization resource is anchored to a Cloud Identity or Google Workspace domain. Without Cloud Identity, teams fall back to unmanaged consumer `@gmail.com` accounts, which you cannot enforce MFA, session timeouts, or automated offboarding on.

Cloud Identity comes in Free and Premium editions. Both editions manage users, groups, SAML single sign-on (SSO), and 2-step verification (2SV). Cloud Identity Premium adds enterprise features such as automated user provisioning for third-party apps, endpoint management controls, and Context-Aware Access.

### Synchronizing directories with Google Cloud Directory Sync

When an organization already maintains an authoritative user directory such as Microsoft Active Directory or another LDAP server, **Google Cloud Directory Sync (GCDS)** synchronizes users, groups, organizational units, and aliases from the LDAP directory to Cloud Identity.

Key properties of GCDS:

- **One-way synchronization**: LDAP is always the source of truth. GCDS reads LDAP and updates Cloud Identity; changes made in the Google Admin console are overwritten on the next sync unless excluded.
- **No password sync**: GCDS does not synchronize user passwords. Authentication either uses Cloud Identity passwords or, more commonly, delegates authentication to an external identity provider (IdP) through SAML 2.0 SSO.
- **Scheduled and simulated runs**: Always run a sync simulation first and configure safety limits (such as maximum deletions per run) so a temporary LDAP outage or misconfigured search base does not suspend your entire workforce.

### Single sign-on and automated user lifecycle management

Syncing directory entries with GCDS solves account creation and suspension for LDAP directories, while modern cloud IdPs such as Microsoft Entra ID, Okta, or PingFederate typically use **SCIM** (System for Cross-domain Identity Management) or Google Cloud's automated provisioning connectors alongside **SAML 2.0** or **OIDC** SSO.

- **User lifecycle automation**: When HR creates a new employee in the HRIS or IdP, provisioning automatically creates the Cloud Identity user and places them in role-based Google Groups. When HR marks the user as terminated, provisioning immediately suspends or deletes the Cloud Identity user, and SAML SSO blocks new sessions.
- **Super administrator bypass**: In Google Cloud Identity and Workspace, **super administrators bypass third-party SAML SSO** and always authenticate directly against Google. This prevents an IdP outage from locking out organization recovery, which makes protecting the super administrator account critical.

### Managing super administrator accounts

A **super administrator** has full administrative control over the Cloud Identity domain, including user accounts, SSO settings, security policies, and the ability to grant themselves the Organization Administrator role in Google Cloud. Because this role is the ultimate recovery path, follow strict operational rules:

- **Never use super admin for daily work**: Assign granular delegated admin roles (such as User Management Admin or Groups Admin) or Google Cloud IAM roles for routine work.
- **Keep a small, dedicated set**: Maintain two or three break-glass super administrator accounts (not tied to a single person) stored in a physical safe or enterprise vault, or monitor them heavily with login alerts.
- **Enforce phishing-resistant MFA**: Require hardware security keys (FIDO2/WebAuthn) on every super administrator account.
- **Separate super admin from Google Cloud IAM**: By default, a super admin can assign themselves Organization Admin (`roles/resourcemanager.organizationAdmin`) in Google Cloud, so keep super admin credentials strictly isolated and audited.

### Programmatic administration with Admin SDK and Cloud Identity APIs

For large environments, security teams automate user, group, and license administration programmatically instead of clicking in the Admin console:

- **Google Workspace Admin SDK Directory API**: Manages users, organizational units, aliases, and classic group settings via REST, Python/Go SDKs, or automation tools.
- **Cloud Identity Groups API**: Manages Cloud Identity groups, dynamic security groups (whose membership automatically updates from user attributes like department or location), and nested group memberships, and supports `gcloud identity groups` commands.
- **GAM or Terraform**: Teams often wrap these APIs in infrastructure-as-code providers (`googleworkspace` or `google` Terraform providers) so group creation and membership changes pass peer review.

### Workforce Identity Federation

**Workforce Identity Federation** lets employees, contractors, and partners use an external identity provider (Okta, Microsoft Entra ID, PingFederate, or any OIDC or SAML 2.0 provider) to authenticate directly to Google Cloud via IAM without creating or syncing Cloud Identity user accounts.

How it differs from Cloud Identity plus SAML SSO:

- **No Cloud Identity account required**: Users exist only in the external IdP. Google Cloud represents them using workforce pool principal identifiers (`principal://iam.googleapis.com/locations/global/workforcePools/...`).
- **Fine-grained attribute mapping**: Claims from the IdP token (email, department, group membership) map to Google Cloud attributes (`google.subject`, `google.groups`, `attribute.*`), which you can reference in IAM Conditions.
- **Access scope**: Workforce Identity Federation grants access to the Google Cloud console, `gcloud` CLI, and Google Cloud APIs. It does not grant access to Google Workspace apps like Gmail or Drive, nor does it provide Google Group email lists inside Cloud Identity.

### Choosing between Cloud Identity + SSO and Workforce Identity Federation

| Capability | Cloud Identity + GCDS / SAML SSO | Workforce Identity Federation |
|---|---|---|
| Google Cloud account created | Yes, managed user in Cloud Identity | No, external IdP identity only |
| Primary use case | Core employees, long-term staff, Workspace users | Multi-cloud teams, contractors, external auditors |
| IAM principal type | `user:alice@bank.example` or `group:...` | `principal://.../workforcePools/...` |
| Google Workspace / Cloud Groups | Full support for Google Groups and Admin SDK | No Workspace apps; groups mapped via claims |
| Super admin recovery | Dedicated Google-managed super admin accounts | Google Cloud IAM governed by org admins |
| Console and CLI sign-in | Google sign-in redirects to SAML IdP | Dedicated workforce federation sign-in URL |

## How it works in practice

You address all four audit findings in a staged rollout.

First, verify your domain (`bank.example`) in Cloud Identity so consumer accounts using that domain can be migrated or evicted via the Unmanaged Users transfer tool. Then configure **GCDS** on a dedicated Windows or Linux sync host inside your corporate network with a read-only Active Directory bind account, and run a simulation before enabling scheduled sync:

```bash
# Run GCDS in simulation mode to inspect planned user and group changes
/opt/GoogleCloudDirSync/sync-cmd -c /etc/gcds/bank-sync.xml

# Apply changes only after verifying simulation output has no unexpected deletes
/opt/GoogleCloudDirSync/sync-cmd -c /etc/gcds/bank-sync.xml -a
```

Second, lock down **super administrator** accounts. Create two break-glass accounts (`breakglass-1@bank.example`, `breakglass-2@bank.example`), enroll two FIDO2 hardware keys per account, remove super admin from the six engineers, and assign them delegated Google Cloud IAM roles on their folders instead.

Third, automate group administration with the Cloud Identity API via `gcloud` so project teams only receive access through managed groups:

```bash
# Create a security group in Cloud Identity using gcloud
gcloud identity groups create cloud-sec-ops@bank.example \
  --organization=bank.example \
  --display-name="Cloud Security Operations" \
  --with-initial-owner=with-initial-owner-empty \
  --labels="cloudidentity.googleapis.com/groups.security="
```

Marking the group with the `groups.security` label blocks non-security groups from being nested inside it and enforces stricter change controls.

Fourth, onboard the 30 external auditors using **Workforce Identity Federation** so they never receive persistent Cloud Identity accounts. Create a workforce pool at the organization level and register the audit firm's OIDC or SAML IdP:

```bash
# Create an organization-level workforce pool (30-minute session duration)
gcloud iam workforce-pools create external-auditors-pool \
  --organization="123456789012" \
  --location="global" \
  --display-name="External Auditors Pool" \
  --session-duration="1800s"

# Add an OIDC provider to the workforce pool and map subject and group attributes
gcloud iam workforce-pools providers create-oidc auditor-idp \
  --workforce-pool="external-auditors-pool" \
  --location="global" \
  --issuer-uri="https://idp.auditfirm.example" \
  --client-id="gcp-pcse-audit-client" \
  --attribute-mapping="google.subject=assertion.sub,google.groups=assertion.groups" \
  --attribute-condition="assertion.audit_engagement == 'bank-2026'"
```

Now grant read-only IAM roles (such as `roles/viewer` or `roles/logging.viewer`) to the mapped workforce pool group principal. When the engagement ends, disable the provider or update the `attribute-condition`, revoking all 30 auditors in one change.

:::predict The lender's directory team reports that GCDS completed a simulated run with 312 proposed suspensions after a new LDAP search base was entered. The HR roster still shows those users as active, while the Google Admin audit log shows no corresponding termination events. What should the administrator do before the scheduled sync?
Do not apply the proposed suspensions. Keep the last known good synchronization configuration, compare the LDAP search base and filters with the authoritative HR population, and rerun a simulation. The count is evidence of a scope or source discrepancy, not evidence that 312 employees left. Confirm representative users and groups in both directories, then approve a bounded sync only after the proposed changes match the roster.
:::

### Reading identity evidence before changing access

A directory integration should be treated as a controlled data pipeline. When a user is missing from a group, first determine which system owns that attribute. GCDS is commonly configured as a one-way synchronization process, so a group edited in the Admin console may be reset at the next run. An SSO failure has a different evidence trail: the user may exist and be active in Cloud Identity while the IdP rejects the authentication request. Check the user state, group membership, sync report, and IdP event separately. A single symptom such as “cannot open the console” does not identify which layer failed.

The bank's 312 proposed suspensions illustrate why a preview is operational evidence. The administrator should compare the exact scope, not merely the total. A changed base DN can make valid users invisible to the sync query. A changed filter can omit a whole OU. A genuine HR termination batch can also create a large count, but that explanation requires matching source records and a change record. Use a small sample across departments and employment states. Confirm that expected employees remain in scope and that known terminated accounts are selected. Safety limits reduce the impact of a bad run, but they do not prove that the run is correct.

Access for the 30 auditors presents a separate identity boundary. Workforce Identity Federation can let external identities reach Google Cloud resources through a workforce pool without creating Cloud Identity accounts. The pool provider must validate the external issuer and map stable claims to Google attributes. IAM bindings should target the intended workforce pool principal or principal set and the specific resource. A broad group claim from the audit firm's tenant should not automatically mean project-wide access. Agree on the claim value with the partner, test it with a non-production resource, and grant only the read permissions required for the audit. Federation to Google Cloud does not create Google Workspace accounts or grant Drive access.

Keep recovery independent from routine federation. Two protected super administrator accounts provide a way to repair domain settings if the external IdP or its network path is unavailable. Their use should be exceptional, monitored, and reviewed after each event. Daily cloud administration should use delegated roles and named identities. The reason is accountability as well as availability: if a shared emergency account is used for ordinary work, the log can show the account but not reliably establish which operator made a change. Store recovery credentials under an approved custody process and test the documented recovery procedure without weakening the controls.

Lifecycle automation should also be verified end to end. A termination in HR may suspend an IdP account, remove a directory group, or trigger a provisioning action. Those are related but distinct events. Verify that the relevant process removes Google Cloud access, including direct IAM bindings and memberships that were granted outside the normal group workflow. A suspended identity cannot start a new SSO session, but already issued sessions and separately provisioned credentials may have their own expiration and revocation behavior. Keep the offboarding checklist explicit about each access path.

For scripts, prefer an auditable API workflow with narrow scopes, a service identity designed for automation, and logs that identify the initiating actor. The Admin SDK Directory API and Cloud Identity Groups API address different directory resources, so select the API that owns the object being changed. A script that edits group membership should validate the target group, report proposed changes, and use an approval boundary for high-impact removals. Store configuration in reviewed source control, but do not place user secrets or recovery credentials in the repository.

The competing explanations in this case are a real termination wave, an LDAP query error, and a change in GCDS configuration. The evidence currently favors a configuration scope problem because HR still lists the people as active and no matching termination events appear in the audit record. That conclusion is provisional until the exact LDAP query and sample records are checked. Separating source-of-truth evidence from destination symptoms prevents a fast but damaging “fix,” such as deleting accounts manually in Google Admin.

:::warning Common pitfalls
- **Running GCDS without deletion thresholds.** An unreachable LDAP container can look empty to GCDS and suspend every user in Cloud Identity. Always configure safety limits and test with simulation mode first.
- **Using super administrator accounts for routine IAM work.** Super administrators bypass SAML SSO and hold full control over the domain and organization link. Keep them strictly as break-glass accounts with hardware security keys.
- **Expecting GCDS to migrate passwords.** GCDS syncs user objects and group memberships, not Active Directory password hashes. Plan SAML SSO or Password Sync separately before onboarding users.
- **Using Workforce Identity Federation when Google Workspace or native Google Groups are required.** Workforce Identity Federation only issues credentials for Google Cloud APIs, `gcloud`, and the Cloud console; it does not provision Workspace mailboxes or Cloud Identity managed groups.
- **Allowing unmanaged consumer accounts on corporate domains.** Without domain verification and consumer-account transfer, engineers can create personal accounts with corporate emails that escape offboarding and MFA policies.
:::

:::exam-lens Exam focus
- Choose **GCDS** for one-way sync from Active Directory or LDAP, and choose **SCIM / IdP provisioning** with SAML SSO for automated cloud user lifecycle management.
- Remember that **super administrators bypass SAML SSO** and must be minimized, protected with hardware 2SV keys, and separated from daily administrative duties.
- Use the **Admin SDK Directory API** and **Cloud Identity Groups API** (including security-labeled groups) to administer users and groups programmatically.
- Distinguish **Cloud Identity + SSO** from **Workforce Identity Federation** (which removes the need to manage Cloud Identity accounts for external or multi-cloud users).
:::

## Summary

- Cloud Identity establishes a managed identity boundary tied to a verified domain and replaces unmanaged personal accounts.
- GCDS performs one-way synchronization of users and groups from LDAP or Active Directory without syncing passwords.
- Super administrator accounts bypass third-party SSO and must be limited to break-glass recovery protected with phishing-resistant MFA.
- Programmatic user and group lifecycle automation via the Admin SDK, Cloud Identity APIs, and security groups prevents stale access.
- Workforce Identity Federation lets external IdP users access Google Cloud directly via IAM without creating Cloud Identity accounts.
