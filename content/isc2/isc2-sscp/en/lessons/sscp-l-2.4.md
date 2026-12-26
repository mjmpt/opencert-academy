---
id: sscp-l-2.4
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-2.4]
lang: en
title: "Access control models and administration"
summary: "Access control decides who may perform which actions on which objects under what conditions. Discretionary, mandatory, role based and attribute based models allocate authority differently. Permissions need least privilege, permit by default only within a role, and regular review. Access lists and policies must be tested from the user side, not only read as configuration. Denied access needs a request path that is faster than sharing accounts or files."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/162/final
    title: "NIST SP 800-162, Guide to Attribute Based Access Control (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Attribute Based Access Control"]
  - url: https://csrc.nist.gov/glossary/term/access_control
    title: "NIST glossary, access control (NIST)"
    checked: 2026-12-10
    expect: ["access control"]
  - url: https://csrc.nist.gov/glossary/term/authorization
    title: "NIST glossary, authorization (NIST)"
    checked: 2026-12-10
    expect: ["authorization"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html
    title: "OWASP Authorization Cheat Sheet (OWASP)"
    checked: 2026-12-10
    expect: ["Authorization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A library restricts some records by branch, some by staff role, and some by legal sensitivity, while managers keep adding exceptions through shared folders because the request process takes a week. Patrons complain about slow service, auditors complain about broad shares, and staff complain that the rules change with every supervisor. This lesson explains the main access control models, how administrators express them in permissions and policy, and how to keep the system usable enough that staff stop routing around it.
:::

## What you need to know

### Models that allocate authority

Access control models differ in who decides rights. In discretionary access control, the resource owner grants permissions, as with file sharing settings where the creator chooses readers and writers. Flexibility is high and consistency is low, since owners grant generously to avoid complaints. In mandatory access control, a central authority labels subjects and objects with security clearances, and rules enforce compartments regardless of owner wishes, a pattern common in classified environments. Role based access control groups permissions into roles such as librarian, branch manager or auditor, and people gain rights through role membership that follows job duties. Attribute based access control evaluates claims about the user, resource, action and context, such as branch equals record branch and time is within opening hours, implementing policy dynamically. Exam stems signal models with clues about who sets labels, whether owners share freely, and whether decisions mention role or attributes. Choosing the model that matches the governance story matters more than naming fashionable technology.

### Permissions, groups and least privilege

Administration turns models into settings: groups for roles, nested groups for organisation structure, permission entries for read, write, execute or approve actions, and deny rules used sparingly for hard exclusions. Least privilege applies at every layer. A role needs the actions its duties require, on the objects those duties touch, for the duration of the assignment. Broad groups such as all staff with write access to shared drives are administrative convenience purchased with audit findings. Group nesting needs care because rights inherited through deep chains surprise everyone during incident response. Temporary elevation should expire automatically, and break glass paths should alarm. Testing from the user side catches errors that reading configuration misses, since effective permissions combine group membership, object settings and inheritance. Practitioners should test representative accounts for each role after changes, including a denied case. Exam answers that test effective access for each role beat answers that merely inspect the permission screen.

### Attribute and context based decisions

Attribute based systems shine when rights depend on combinations that roles alone express badly: a clinician may read records from their own clinic during their shift, an auditor may read any branch record during an audit window, and nobody may export regulated data to unmanaged devices. Policy engines evaluate attributes from identity providers, directory groups, device state and time, then permit or deny with conditions. Logging the decision inputs matters because disputes after denial need explanations. ABAC complexity is real: attribute quality, policy testing and fallback behaviour decide whether the system helps or blocks work. A sensible rollout starts with role based foundations, adds attributes for the few high risk context rules, and keeps deny by default so missing attributes fail closed. Exam stems mentioning time, location, device health or data sensitivity alongside role point toward attribute based decisions. Choose ABAC where context truly changes the right, and keep simpler models where duties are stable.

### Exceptions, reviews and user paths

Every access system accumulates exceptions, and unmanaged exceptions become the real policy. Exceptions need an owner, a business reason, an expiry date and compensating limits such as read only access or supervised sessions. Reviews should examine effective access per role, dormant memberships, owners who grant discretionary rights too broadly, and shared folders that grew by accretion. Equally important is the legitimate request path. If grants take a week while sharing takes a minute, staff will share, and controls will govern only the honest. Publish entry level access quickly, sensitive access through manager approved tickets, and emergency access through alarmed paths. Communicate decisions with reasons so denied users can correct attributes such as wrong branch or expired training. In exam stems, look past the model name to operability. The best model is the one staff can follow daily with reviews that find drift before auditors do.

## How it works in practice

The library maps each record type to a model and tests effective access with representative accounts. The extract below shows the resulting permission checks.

```text
Access test extract, library records system
Role based core:
  librarian -> read and edit catalogue records for home branch
  branch_manager -> librarian rights plus approve purchases under limit
  auditor -> read all branches, no edit rights, audit window dates required
Attribute conditions applied:
  Export of patron lists requires role auditor or manager AND audit window active
  Records marked restricted deny all roles except security officer
  Access from unmanaged device allows catalogue search only
Effective access tests with dummy accounts:
  Librarian from branch A editing branch B record: denied, reason logged
  Auditor inside audit window exporting patron list: allowed, event logged
  Auditor outside audit window exporting patron list: denied, reason logged
Exception register: one read only share for supplier delivery notes, owner named, expires in 30 days
```

The design keeps role based access for stable duties and adds attribute conditions where context changes rights, such as audit windows and device management. Effective access tests prove the combination behaves as intended, including denied cases with logged reasons that staff can act on. The exception register entry shows the discipline that keeps one supplier share from becoming permanent folklore. For the exam, identify the model from governance clues, then demand least privilege settings, effective access testing, exception expiry and a request path staff will actually use. A model label alone never secures anything.

### Comparison

| Model | Who decides rights | Best fit clue |
| --- | --- | --- |
| Discretionary | Resource owner grants permissions | Creator shares a folder with chosen colleagues |
| Mandatory | Central authority labels and clearances | Classified compartments set by policy |
| Role based | Administrator assigns roles by job duties | Librarian, manager and auditor bundles |
| Attribute based | Policy evaluates user, object and context attributes | Branch, time, device and sensitivity conditions |
| Hybrid | Roles form the base, attributes add conditions | Stable roles plus audit window exports |

Read the stem for who decides and what conditions matter. Owner sharing signals discretionary control, job bundles signal roles, and context conditions signal attributes.

:::predict A user gains access through the analyst role only when the device is managed and the request comes from an approved location. Which condition would a role-membership review miss?
The device and location attributes are evaluated in addition to the role. Test the same authorized identity under permitted and excluded conditions to verify that the contextual restrictions take effect.
:::

```oca-lab
{
  "id": "sscp-2.4-review",
  "type": "branch",
  "title": "Trace a report permission",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A former analyst still reads reports after removal from the role. Which record should the owner inspect?",
      "choices": [
        {
          "label": "Trace the effective permission through groups and direct grants.",
          "verdict": "best",
          "outcome": "The review can identify another path to the report.",
          "explain": "Removing one membership does not revoke a separate assignment.",
          "next": "second"
        },
        {
          "label": "Delete the analyst role for every user.",
          "verdict": "avoid",
          "outcome": "Other analysts lose their role.",
          "explain": "The action affects colleagues without testing the former analyst’s remaining grants."
        }
      ]
    },
    "second": {
      "prompt": "A direct exception expired yesterday. Its owner approves removal. How should the operator verify the result?",
      "choices": [
        {
          "label": "Remove the exception and test both the former analyst and an authorized control user.",
          "verdict": "best",
          "outcome": "The test checks denial and continued service.",
          "explain": "A control user distinguishes a corrected permission from a general outage."
        },
        {
          "label": "Consider a failed page load sufficient evidence.",
          "verdict": "avoid",
          "outcome": "The cause of the failure is unknown.",
          "explain": "The service could be unavailable to everyone."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Granting all staff write access to shared drives for administrative convenience.
- Reading permission screens without testing effective access as representative users.
- Letting discretionary owners grant broadly with no review of their shares.
- Making legitimate requests so slow that staff share accounts and folders instead.
- Keeping exceptions permanently with no owner, reason or expiry date.
:::

:::exam-lens Exam focus
- Distinguish discretionary, mandatory, role based and attribute based models by decision clues.
- Apply least privilege through roles, groups and scoped permission entries.
- Test effective access for allowed and denied cases after every change.
- Add attribute conditions only where context genuinely changes the right.
- Control exceptions with owners and expiry plus a usable legitimate request path.
:::

## Summary

- Access control decides who may perform which actions on which objects under what conditions.
- Discretionary, mandatory, role based and attribute based models allocate authority differently.
- Permissions need least privilege, permit by default only within a role, and regular review.
- Access lists and policies must be tested from the user side, not only read as configuration.
- Denied access needs a request path that is faster than sharing accounts or files.
