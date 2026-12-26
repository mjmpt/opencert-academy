---
id: ccsp-l-5.3
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-5.3]
lang: en
title: "Implementing operational controls and standards"
summary: "How operational standards apply to cloud operations: ITIL and ISO/IEC 20000-1 service management processes (change, incident, problem, release, configuration, service level, availability, capacity, continuity, information security management), and frameworks such as NIST, ISO, COBIT, COSO, CIS Controls and HIPAA."
origin: ai-draft
sources:
  - url: https://www.iso.org/standard/70636.html
    title: "ISO/IEC 20000-1 Service management"
    checked: 2026-11-24
    expect: ["20000-1"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls"
    checked: 2026-11-24
    expect: ["cis controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A managed service provider runs cloud platforms for 40 clients. Clients ask for proof of mature operations: how changes are controlled, how incidents and problems are handled, how service levels are measured, and which frameworks the provider follows. Some clients are in healthcare and ask about HIPAA; a listed client asks about controls relevant to financial reporting. The provider's security manager must show that operations follow recognized standards.
:::

## What you need to know

### Service management standards

**ITIL** (a framework of practices) and **ISO/IEC 20000-1** (a certifiable service management system standard) define processes for running IT services. The ones most relevant to cloud security operations:

| Process | Purpose | Security link |
|---|---|---|
| Change management (change enablement) | Assess, approve and schedule changes | Prevents unauthorized and risky changes |
| Continuity management | Keep services running through disruptions | BC and DR plans and tests |
| Information security management | Protect confidentiality, integrity, availability | Security policies, risk management, controls |
| Continual service improvement | Improve services based on measurement | Lessons from incidents and audits |
| Incident management | Restore service quickly after interruptions | Security incidents handled consistently |
| Problem management | Find and remove root causes | Prevents repeated incidents |
| Release and deployment management | Plan and control releases | Tested, approved releases with rollback |
| Configuration management | Maintain accurate records of configuration items (CMDB) | Know what exists, baseline for security |
| Service level management | Agree and measure service levels | SLAs include security and availability targets |
| Availability management | Ensure services meet availability needs | Redundancy and monitoring |
| Capacity management | Ensure enough capacity | Avoid outages, detect abuse |

### Control frameworks

- **NIST** publications (SP 800-53 controls, Cybersecurity Framework) provide control catalogs and outcomes.
- **ISO/IEC 27001 and 27002** define an ISMS and controls.
- **COBIT** is a governance and management framework for enterprise IT, linking IT goals to business goals and control objectives.
- **COSO** provides an internal control framework, widely used for financial reporting controls (relevant to SOX compliance).
- **CIS Controls** prioritize practical safeguards in implementation groups.
- **HIPAA** (United States) sets security and privacy requirements for protected health information, with administrative, physical and technical safeguards and business associate agreements.

Organizations often map one set of implemented controls to several frameworks, so one piece of evidence serves many audits.

### Integrating security into operations

Security is not a separate silo: the change process checks security impact, incident management includes security incidents with specific steps, configuration management feeds vulnerability management, and service level reports include security metrics.

### Choosing what to adopt

No organization needs every framework. Choose based on obligations and audience: ISO/IEC 27001 when customers ask for certification, SOC 2 for North American SaaS customers, NIST for US government work, HIPAA when handling US health data, COSO and SOX controls for listed companies, CIS Controls as a practical starting point for smaller teams, ITIL or ISO/IEC 20000-1 for structured service management. Build one control set, map it to the frameworks you need, and keep evidence that serves several audits at once.

### Security incidents inside service management

Security incidents follow the general incident process with extra steps: evidence preservation, legal and privacy involvement, regulator and customer notification decisions, and forensic analysis. Define severity criteria that include security impact (data exposure, privilege compromise) as well as service impact, so that a quiet data theft is not classified as low priority because services are still running.

### Configuration items in the cloud

Cloud resources change constantly, so a CMDB maintained by hand is always wrong. Populate it automatically from cloud inventory APIs and infrastructure as code, link each item to an owner and a service, and use it to scope vulnerability scans, incident impact and change risk.

## How it works in practice

The provider's operating model:

1. **ISO/IEC 20000-1 certification** for the managed cloud service, alongside ISO/IEC 27001, with a combined management system.
2. **Change management**: all client changes through a ticket with risk assessment; standard changes pre-approved; a change advisory board weekly for normal changes; emergency changes reviewed within two working days.
3. **Incident and problem management**: severity definitions agreed with clients; security incidents follow an additional playbook with client notification timelines; problem records for every major incident with root cause and actions.
4. **Configuration management**: CMDB populated automatically from cloud APIs and IaC, linked to vulnerability scanning.
5. **Service levels**: monthly reports per client with availability, incident response times, change success rate and patch compliance.
6. **Framework mapping**: one control set mapped to ISO/IEC 27001, NIST SP 800-53, CIS Controls and, for healthcare clients, HIPAA safeguards; financial clients receive a SOC 1 report built on COSO-based control objectives.

Mapping table extract:

```
Control: Privileged access with MFA and JIT
ISO/IEC 27001 Annex A: 5.15, 5.18, 8.2, 8.5
NIST SP 800-53: AC-2, AC-6, IA-2
CIS Controls: 5, 6
HIPAA: 164.312(a)(1) access control, 164.312(d) authentication
Evidence: monthly JIT report, MFA policy export
```

### Measuring operational maturity

Clients judge operations by outcomes: change success rate, mean time to restore, repeat incidents, SLA attainment and audit findings. Track and share them, and use continual improvement to raise them over time.

:::predict Evidence check: A managed service provider reports strong availability, but its change success rate has fallen and the same incident has recurred twice. Which operational evidence should the security manager request?

Request the linked change records, incident timelines, problem reviews, and corrective action status for the repeated failure. Availability alone can hide risky operational drift when users have not yet experienced a prolonged outage. The provider should show whether the changes were approved, whether configuration records matched deployed resources, and whether a root cause led to a verified improvement. Map the evidence to the relevant service management and security controls instead of creating a separate unsupported claim for each framework. Ask the provider to demonstrate one corrected change in the next maintenance window and compare the incident rate with the previous window.
:::

```oca-lab
{
  "id": "ccsp-5-3-service-evidence",
  "type": "branch",
  "title": "Review service evidence",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A client asks whether the provider's operational controls cover a repeated change failure. What do you review first?",
      "choices": [
        {"label": "Trace the change, incident, problem record, and mapped control evidence.", "verdict": "best", "outcome": "The review connects the failure to accountable processes.", "explain": "Linked records show approval, impact, recurrence, and corrective action.", "next": "improve"},
        {"label": "Send the client the framework names without records.", "verdict": "avoid", "outcome": "The client cannot verify control operation.", "explain": "A framework label does not demonstrate this event was handled."}
      ]
    },
    "improve": {
      "prompt": "The problem review has an action to update the change checklist. What closes the evidence gap?",
      "choices": [
        {"label": "Mark it complete when the checklist is published.", "verdict": "avoid", "outcome": "The action may not change operations.", "explain": "Publication alone does not show adoption or effectiveness."},
        {"label": "Assign an owner and verify use and results in later changes.", "verdict": "best", "outcome": "The improvement has accountable follow-up.", "explain": "A later sample can show whether recurrence risk decreased."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Security outside the change process.** Risky changes slip through. Include security review in change management.
- **Incidents closed without problem management.** The same failure repeats. Find root causes.
- **Stale CMDB.** Vulnerabilities and dependencies are missed. Populate it automatically.
- **Separate evidence for every framework.** Audit work multiplies. Map controls once to many frameworks.
- **SLAs without security metrics.** Clients cannot see security performance. Report it.
- **Treating HIPAA or SOX as purely technical.** They include administrative and governance requirements.

- **Severity based only on service impact.** A silent data theft looks minor. Include security impact in severity definitions.
- **Frameworks adopted without a reason.** Effort goes into irrelevant evidence. Choose frameworks by obligations and audience.
:::

:::exam-lens Exam focus
- Explain ITIL and ISO/IEC 20000-1 processes and their security relevance.
- Recognize NIST, ISO, COBIT, COSO, CIS Controls and HIPAA and what each addresses.
- Integrate security into service management processes.
- Map controls to multiple frameworks for efficient compliance.
:::

## Summary

- Service management standards give structure to cloud operations.
- Change, incident, problem and configuration management carry much of operational security.
- Control frameworks provide catalogs and governance models; map controls across them.
- Security metrics belong in service level reporting.
- Continual improvement raises maturity over time.
- Populate the CMDB automatically from cloud inventory and IaC.
