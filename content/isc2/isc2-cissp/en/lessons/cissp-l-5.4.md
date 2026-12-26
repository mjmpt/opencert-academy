---
id: cissp-l-5.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-5.4]
lang: en
title: "Implement and manage authorization mechanisms"
summary: "How RBAC, rule-based access control, MAC, DAC, ABAC and risk-based access control work, where each fits, and how to manage authorization at scale without role explosion."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/162/upd2/final
    title: "SP 800-162, Guide to Attribute Based Access Control (NIST)"
    checked: 2026-11-25
    expect: ["attribute based access control"]
  - url: https://csrc.nist.gov/glossary/term/role_based_access_control
    title: "Role-based access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["role"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A trading firm with 2,000 staff discovers that its role model has grown to 4,000 roles. Every exception became a new role: "Trader EU with read access to Asia research", "Trader EU with read access to Asia research, temporary". Access reviews take months, managers approve without reading, and auditors cannot tell who can do what. At the same time, the firm wants extra checks for high-value trades placed from unusual locations. The head of identity must propose a model that keeps roles for the common cases, handles edge cases without new roles, and adapts to live risk.
:::

## What you need to know

### Authorization in one sentence

Authorization decides what an authenticated subject may do with an object. The **access control model** defines who makes that decision and on what basis. A **reference monitor** concept sits behind every model: an always-invoked, tamper-proof mechanism that checks each access against policy.

### Discretionary access control

In **DAC**, the owner of an object decides who can access it. File systems that let a user share a folder with colleagues are classic DAC, implemented with access control lists. DAC is flexible and familiar, but hard to control at scale: owners share too widely, and malware running as the user inherits the user's rights.

### Mandatory access control

In **MAC**, a central authority assigns **labels** to objects (classification, such as Confidential or Secret, plus compartments) and **clearances** to subjects. The system compares them, and users cannot change labels or share access on their own. MAC suits environments with strict classification, such as military and some government systems, and is the basis of models like Bell-LaPadula. It is strong but rigid and administratively heavy.

### Role-based access control

In **RBAC**, permissions are assigned to roles that reflect job functions, and users are assigned to roles. When someone changes job, they change role. RBAC works well where jobs are stable and similar. It supports **separation of duties** through rules that prevent one user from holding conflicting roles. Its weakness is **role explosion**: if every exception becomes a role, the model becomes unmanageable, as in the scenario.

### Rule-based access control

**Rule-based access control** applies global rules to all subjects, regardless of identity, such as firewall rules, "no logins outside 06:00 to 22:00" or "uploads above 100 MB are blocked". Rules often complement other models.

### Attribute-based access control

**ABAC**, described in NIST SP 800-162, decides based on attributes of the **subject** (department, clearance, training), the **object** (classification, owner, region), the **action** (read, approve) and the **environment** (time, location, device health). A policy might say: "Analysts in the EU may read EU research reports from managed devices during business hours." ABAC handles fine-grained and changing conditions without new roles. It needs good attribute data and a policy engine: a **policy decision point** that evaluates policy and a **policy enforcement point** that applies the result.

### Risk-based access control

**Risk-based** (or adaptive) access control adds a live risk score to the decision, based on signals such as a new device, unusual location, impossible travel, threat intelligence or the value of the transaction. The result can be allow, deny or ask for **step-up authentication**.

### Comparison

| Model | Who decides | Basis | Strength | Weakness | Typical use |
|---|---|---|---|---|---|
| DAC | Object owner | ACLs set by owner | Flexible | Hard to control; malware inherits rights | File shares, personal data |
| MAC | Central authority | Labels and clearances | Strong, consistent | Rigid, heavy admin | Classified systems |
| RBAC | Administrators | Job roles | Scales for stable jobs; SoD | Role explosion | Enterprise applications |
| Rule-based | Administrators | Global rules | Simple, uniform | Not identity-aware | Firewalls, time limits |
| ABAC | Policy authors | Attributes and policy | Fine-grained, dynamic | Needs attribute quality | Data-centric, cloud |
| Risk-based | Policy plus risk engine | Live risk signals | Adapts to threats | Tuning, false positives | Sign-in and transactions |

### Managing authorization

Whatever the model, management needs: clear owners for roles and policies, documented approval of access, periodic review, separation of duties checks for toxic combinations, and logging of authorization decisions for high-value actions.

## How it works in practice

### The trading firm's hybrid design

```text
Layer 1: RBAC for the common case
  ~120 business roles (Trader EU, Trader Asia, Risk Analyst, Ops Settlement)
  owned by business heads, reviewed quarterly, SoD rules between Trader and Settlement

Layer 2: ABAC for exceptions
  Policy: subject.department = Trading AND subject.region = object.region
          OR subject.research_entitlement CONTAINS object.region
  Research entitlements granted per person with an end date, no new roles

Layer 3: risk-based checks for high-value trades
  IF trade.value > threshold AND (device.unmanaged OR location.unusual)
     THEN require step-up authentication with security key
  IF impossible travel detected THEN block and alert
```

The 4,000 roles shrink to about 120. Exceptions become attributes with end dates. Risky trades get extra checks without slowing normal ones.

### A policy decision step by step

1. A trader requests to open an Asia research report.
2. The enforcement point (the research portal) asks the decision point.
3. The decision point reads the trader's attributes, the report's region and the device state.
4. The policy allows it because the trader has an active Asia research entitlement and a managed device.
5. The decision is logged with the attributes used.

:::predict A trader has an active regional research entitlement, but the access request comes from an unmanaged device. The policy permits access based on the entitlement alone. What should the policy owner change?
Require both the valid entitlement and an acceptable device state for this sensitive report. The policy should evaluate the subject, object, action, and relevant environment attributes, then deny or step up the request when the device is unmanaged. The entitlement should have an owner, a business reason, and an end date. The decision log should record the attributes and policy version used, while avoiding unnecessary sensitive values. The owner should test a permitted case and a denied case with representative identities before deployment. Review those results with the research data owner, because the technical policy cannot decide whether a business entitlement is appropriate. A broad role can be useful for ordinary access, but an exception should not silently bypass a device condition. If a business need requires access from an unmanaged device, document the exception and add a compensating control such as read-only access or an approved managed workspace. Recheck the exception at its expiry rather than carrying it forward by default.
:::

:::warning Common pitfalls
- **Creating a role for every exception.** It leads to role explosion; use attributes for exceptions.
- **Using DAC for sensitive data.** Owners overshare and malware inherits rights.
- **Deploying ABAC with poor attribute data.** Wrong attributes give wrong decisions.
- **Ignoring separation of duties in role design.** Conflicting roles on one person enable fraud.
- **Making risk-based rules so strict that users find workarounds.** Tune with real data.
- **Never reviewing policies.** Roles and rules drift away from the business.
:::

:::exam-lens Exam focus
- Identify DAC, MAC, RBAC, rule-based, ABAC and risk-based models from a description.
- Choose a model for a scenario and explain the trade-offs.
- Explain role explosion and how ABAC reduces it.
- Describe policy decision and enforcement points.
- Apply separation of duties in authorization design.
:::

## Summary

- DAC lets owners decide; MAC enforces labels and clearances centrally.
- RBAC maps permissions to job roles and supports separation of duties.
- Rule-based controls apply global rules to everyone.
- ABAC evaluates subject, object, action and environment attributes for fine-grained decisions.
- Risk-based control adapts to live signals and can require step-up authentication.
- Combine models: roles for the common case, attributes for exceptions, risk for high-value actions.
