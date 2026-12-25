---
id: snowcsa-l-5.5
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.5]
lang: en
title: "Apply Security Center guidance and shared responsibility"
summary: "Use Security Center tools and hardening guidance, patch promptly, and separate customer duties from ServiceNow duties."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/security-center/sec-center-v2.html
    title: "Security Center (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["tools that help your organization maintain the security of your ServiceNow"]
  - url: https://www.servicenow.com/docs/r/platform-security/security-center/best-practices.html
    title: "General security guidelines (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Shared Responsibility Model defines the partnership"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security audit finding: an external assessment flags three gaps across your ServiceNow estate. Default hardening properties remain unchanged, production is two security patches behind, and three administrators share a single generic `sn_admin_ops` account. Your task is to run Security Center hardening checks in sub-production, retire the shared account, schedule patching, and document clear ownership under the Shared Responsibility Model.
:::

## Consolidating posture checks in ServiceNow Security Center

**ServiceNow Security Center** is a centralized application that brings together security posture monitoring, configuration hardening guidance, compliance scoring, and risk metrics inside one administrative workspace. Instead of manually hunting through hundreds of `sys_properties` records or running ad-hoc background queries before an annual audit, platform administrators use Security Center to govern security continuously:

- **Security Hardening**: evaluates active instance settings against ServiceNow's recommended baseline across authentication, session management, attachment handling, script sandboxing, and logging. Each check explains the exact security rationale, displays current versus recommended values, and highlights potential behavioral impacts before you modify a property.
- **Security Scanner and Compliance Metrics**: monitors high-risk conditions continuously, such as excessive `admin` role holders, dormant accounts that have not signed in for 90 days, empty or overly permissive ACLs, unencrypted integration endpoints, and disabled audit logs.
- **Security Insights and Posture Trends**: tracks hardening score progression over time across sub-production and production instances, giving security governance teams measurable evidence rather than anecdotal assurances.

### High-impact customer hardening categories

When triaging Security Center findings in a sub-production `DEV` or `TEST` instance, focus first on the control families that close common real-world exposure paths:

1. **Authentication and Session Controls**: enforce enterprise Single Sign-On (SAML 2.0 or OIDC) for human users, require Multi-Factor Authentication (MFA) for any local break-glass administrator accounts, tune idle session timeout properties (`glide.ui.session_timeout`) appropriately, and flag non-interactive integration identities with `web_service_access_only = true` so API accounts cannot open interactive UI sessions.
2. **Attachment and File Upload Restrictions**: restrict allowed attachment extensions, enforce MIME type validation (`glide.security.file.mime_type.validation`), and cap upload sizes so employees or portal requesters cannot attach executable scripts or oversized payloads.
3. **Network and Integration Governance**: configure IP Address Access Controls (`sys_ip_access`) where corporate policy requires allowlisted ranges, enforce OAuth 2.0 or mutual TLS for inbound REST integrations rather than shared Basic Auth credentials, and tighten Cross-Origin Resource Sharing (CORS) rules to authorized domains only.
4. **High Security Settings and Script Guardrails**: confirm **High Security Settings** (`security_admin` elevation requirement and deny-by-default ACL behavior) remain active, review `Client callable` Script Includes for strict ACL coverage, and eliminate unsafe patterns such as unvalidated `GlideEvaluator` / `eval()` calls in custom global scripts.

Apply each hardening adjustment first in **DEV/TEST**, capture before-and-after `sys_properties` values inside a Change Request, exercise affected integrations and portal widgets, and promote only after verification passes. Findings without a named owner become repeat audit citations; convert every high-priority Security Center alert into a tracked remediation ticket with a target date.

## Dividing duties under the Shared Responsibility Model

Security in a cloud SaaS platform is a joint operational contract. Audits routinely stall when a customer organization assumes ServiceNow automatically secures custom tables or manages internal user deprovisioning, or assumes security patches deploy to production automatically without customer change scheduling.

| Security domain | Customer responsibility | ServiceNow responsibility |
|---|---|---|
| **Instance security & hardening** | Configure ACLs, roles, Security Center hardening settings, IP access controls, and encryption options | Provide platform security controls, hardening tools, and security guidance |
| **Identity & access management** | Provision/deprovision named users, enforce SSO/MFA, audit groups, eliminate shared admin accounts | Operate platform authentication frameworks and identity services |
| **Patching & upgrades** | Schedule, test customisations in sub-production, and execute patches and family upgrades promptly | Develop, publish, and support security patches and platform releases |
| **Data governance** | Classify data, manage retention, validate third-party integrations, and protect exports | Protect platform infrastructure, physical datacenters, and cloud host layers |

Notice how cleanly the line falls: **ServiceNow secures the platform layer and delivers security tooling**, while **the customer owns everything configured inside the instance**, including Roles, Groups, ACLs, Catalog User Criteria, custom Script Includes, outbound/inbound API secrets, IP allowlists, and operational scheduling of patches and family upgrades. Even when ServiceNow publishes an urgent security patch, if a customer delays scheduling it across DEV, TEST, and PROD for months, the instance remains exposed to known vulnerabilities until the customer applies the patch.

## Patch cadence and eliminating shared admin accounts

Two operational habits close a disproportionate share of enterprise ServiceNow audit findings:

1. **Patch promptly on a tracked cadence**: unpatched instances remain vulnerable to issues for which ServiceNow has already published remediations. Maintain an accurate estate inventory recording the exact family release, patch number, and hotfix status across **DEV**, **TEST**, and **PROD**. Pair scheduled patching with **Upgrade Center** (or Upgrade Monitor) to inspect skipped customizations alongside an **Automated Test Framework (ATF)** regression suite so sub-production verification takes hours rather than weeks and security patches move into production inside predictable maintenance windows.
2. **Named accounts only**: shared administrator accounts such as `sn_admin_ops` destroy audit attribution because `sys_updated_by`, `sys_audit`, and system logs cannot prove which engineer changed an ACL, disabled an authentication property, or exported confidential HR rows. Lock and deactivate shared accounts (`active = false`, `locked_out = true`), provision individual named administrator accounts tied to enterprise SSO/MFA, manage privileges through governed groups, require **`security_admin`** session elevation for ACL and security property modifications, and rotate non-human service account credentials through governed secret policies.

```text
Audit remediation evidence summary:
- Security Center baseline scan run in TEST: 6 customer-owned hardening settings remediated
- Before/after sys_properties values + regression test notes recorded on CHG0041208
- Shared account sn_admin_ops locked and deactivated; 3 named admins onboarded via group roles
- Patching schedule approved: DEV (Mon), TEST (Wed), PROD maintenance window (Sat 02:00 UTC)
```

Notice that the illustrative remediation summary above pairs every technical fix with verifiable change evidence: exact Change Request number (`CHG0041208`), before-and-after property values recorded prior to promotion, named-account migration, and a sequenced DEV -> TEST -> PROD maintenance calendar. Presenting structured evidence like this during an audit proves ongoing operational control rather than one-time cleanup.

### Governing encryption, certificates, and recurring instance reviews

Customer data governance does not stop at login and patching. Under the Shared Responsibility Model, administrators also track **certificate expirations** (for SSO SAML identity providers, MID Server mutual TLS, and outbound REST integrations), apply **Platform Encryption** or column-level masking where regulated HR or financial fields demand stricter protection, and enforce **read/export auditing** on sensitive tables (`sys_export_history` and attachment access logs). Schedule a monthly recurring review inside **Security Center** right alongside your patch calendar so newly installed Store applications, added roles, or relaxed IP rules surface immediately rather than waiting for an annual external assessment.

:::warning Hardening changes can break legacy integrations
Enabling stricter Security Center settings (such as restricting attachment MIME types, enforcing TLS/authentication rules, disabling legacy Basic Auth on specific endpoints, or tightening cross-scope permissions) directly alters runtime behaviour. Always apply and test hardening settings in a cloned sub-production instance first so legacy inbound integrations, MID Server connectors, and Service Portal widgets are verified before production rollout.
:::

:::predict Predict the ownership boundary: after a security audit reveals that an overly broad table ACL allowed standard employees to read sensitive custom payroll records, the platform owner argues ServiceNow is responsible for securing hosted customer tables. Is that correct under the Shared Responsibility Model?
**No.** ServiceNow secures the underlying infrastructure and provides the ACL and Security Center tooling, but **configuring roles, ACLs, and data access inside the instance is strictly the customer's responsibility**.
:::

:::exam-lens CSA Security Center and Shared Responsibility checkpoints
- **ServiceNow Security Center** centralizes **Security Hardening** checks, **Security Scanner** alerts, and compliance posture monitoring across instances.
- Under the **Shared Responsibility Model**, the **customer** owns instance configuration (named users, groups, roles, ACLs, Security Center hardening properties, IP/API rules, custom script hygiene, and scheduling/testing patches), while **ServiceNow** owns physical datacenters, infrastructure, and releasing security patches/platform controls.
- Always apply and regression-test Security Center hardening changes in **sub-production first** with documented before/after property records.
- Install security patches promptly on a tracked DEV -> TEST -> PROD cadence and eliminate shared administrator accounts to preserve `sys_audit` attribution.
:::
