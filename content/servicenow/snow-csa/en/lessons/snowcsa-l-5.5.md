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

**ServiceNow Security Center** is a centralized application that bundles security monitoring, compliance checks, and hardening guidance into one workspace. Instead of stitching together ad-hoc system property queries, administrators use Security Center to:

- **Measure security hardening score**: evaluate instance properties against recommended security baselines (session timeouts, password/MFA policy, attachment/MIME restrictions, high-security plugin enforcement, and admin hygiene).
- **Apply hardening settings safely**: review the impact description of each recommended setting, apply it first in **DEV/TEST**, exercise affected integrations and end-user workflows, and record before-and-after values before promoting to production.
- **Monitor privileged access and scanner metrics**: surface misconfigured ACLs, overly broad `admin` grants, and non-compliant authentication settings on a recurring schedule rather than only once a year before an audit.

Findings without an owner become audit evidence against the team. Triage every high-priority Security Center alert into a tracked change ticket with a named owner and target remediation date.

## Dividing duties under the Shared Responsibility Model

Security in a SaaS platform is a joint contract. Audits stall whenever the customer assumes ServiceNow configures instance-level access controls, or assumes patching happens without customer scheduling.

| Security domain | Customer responsibility | ServiceNow responsibility |
|---|---|---|
| **Instance security & hardening** | Configure ACLs, roles, Security Center hardening settings, IP access controls, and encryption options | Provide platform security controls, hardening tools, and security guidance |
| **Identity & access management** | Provision/deprovision named users, enforce SSO/MFA, audit groups, eliminate shared admin accounts | Operate platform authentication frameworks and identity services |
| **Patching & upgrades** | Schedule, test customisations in sub-production, and execute patches and family upgrades promptly | Develop, publish, and support security patches and platform releases |
| **Data governance** | Classify data, manage retention, validate third-party integrations, and protect exports | Protect platform infrastructure, physical datacenters, and cloud host layers |

## Patch cadence and eliminating shared admin accounts

Two operational habits close the largest percentage of real-world audit findings:

1. **Patch promptly on a tracked cadence**: unpatched instances remain exposed to publicly documented fixes. Maintain an estate inventory listing the exact family release and patch level of DEV, TEST, and PROD, and run Automated Test Framework (ATF) or smoke tests in sub-production so patching stays routine rather than delayed for quarters.
2. **Named accounts only**: shared administrator logins destroy accountability because `sys_updated_by` and audit logs cannot identify which engineer modified an ACL or exported a table. Retire shared accounts, assign named accounts to governed admin groups, and require `security_admin` elevation for security-sensitive edits.

```text
Audit remediation evidence summary:
- Security Center baseline scan run in TEST: 6 customer-owned hardening settings remediated
- Before/after sys_properties values + regression test notes recorded on CHG0041208
- Shared account sn_admin_ops locked and deactivated; 3 named admins onboarded via group roles
- Patching schedule approved: DEV (Mon), TEST (Wed), PROD maintenance window (Sat 02:00 UTC)
```

:::warning Hardening changes can break legacy integrations
Enabling stricter Security Center settings (such as restricting attachment MIME types, enforcing TLS/authentication rules, or tightening cross-scope permissions) directly alters runtime behaviour. Always apply and test hardening settings in a cloned sub-production instance first so legacy inbound integrations and portal widgets are verified before production rollout.
:::

:::predict Predict the ownership boundary: after a security audit reveals that an overly broad table ACL allowed standard employees to read sensitive custom payroll records, the platform owner argues ServiceNow is responsible for securing hosted customer tables. Is that correct under the Shared Responsibility Model?
**No.** ServiceNow secures the underlying infrastructure and provides the ACL and Security Center tooling, but **configuring roles, ACLs, and data access inside the instance is strictly the customer's responsibility**.
:::

:::exam-lens CSA Security Center and Shared Responsibility checkpoints
- **ServiceNow Security Center** centralizes hardening recommendations, security metrics, and compliance monitoring for an instance.
- Under the **Shared Responsibility Model**, the customer owns instance configuration (users, roles, ACLs, hardening properties, integration credentials, and scheduling/testing patches), while ServiceNow owns underlying infrastructure and platform security tooling.
- Apply hardening settings in **sub-production first** with documented before/after values and regression tests.
- Install security patches promptly and replace shared administrator accounts with named accounts to preserve audit attribution.
:::
