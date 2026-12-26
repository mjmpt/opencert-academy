---
id: ccsp-l-4.2
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.2]
lang: en
title: "The secure software development life cycle"
summary: "How the secure SDLC works: business and security requirements, phases from planning and design through coding, testing, deployment and maintenance, waterfall versus agile and DevOps methodologies, and where security activities fit."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, Secure Software Development Framework"
    checked: 2026-11-24
    expect: ["secure software development framework"]
  - url: https://owasp.org/www-project-application-security-verification-standard/
    title: "OWASP ASVS"
    checked: 2026-11-24
    expect: ["asvs"]
  - url: https://owasp.org/www-community/Threat_Modeling
    title: "OWASP Threat Modeling"
    checked: 2026-11-24
    expect: ["threat model"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A public sector agency is commissioning a citizen portal from a contractor, while its own team builds internal cloud services in two-week sprints. The audit office asks how security is built into software development for both. The agency's secure development standard is ten years old and assumes a waterfall project with a single security test before go-live. The cloud security manager must describe a secure SDLC that works for contracted and agile work.
:::

## What you need to know

### Business and security requirements

Security starts with requirements. Business requirements (what the system must do for users) come with **security requirements**: authentication strength, authorization rules, data protection, logging, availability, privacy and compliance. Sources include risk assessments, regulations, data classification, and standards such as **OWASP ASVS**, which defines verification requirements at three levels (from basic to high assurance). Requirements must be testable.

### SDLC phases and security activities

| Phase | Security activities |
|---|---|
| Planning and requirements | Security and privacy requirements, risk assessment, compliance needs |
| Design | Threat modeling, secure architecture review, selection of security controls and patterns |
| Development (coding) | Secure coding standards, peer review, static analysis, dependency checks, secrets scanning |
| Testing | Security test cases, dynamic testing, penetration testing, abuse cases |
| Deployment | Secure configuration, infrastructure as code checks, signed artifacts, approval gates |
| Operations and maintenance | Monitoring, vulnerability management, patching, incident response |
| Disposal | Data deletion, decommissioning of resources and credentials |

NIST's **Secure Software Development Framework (SSDF)** groups practices into: prepare the organization, protect the software, produce well-secured software, and respond to vulnerabilities.

### Methodologies

- **Waterfall**: sequential phases; security reviews happen at phase gates. Clear documentation, slow feedback.
- **Agile**: iterative sprints; security work must fit each iteration: security stories, definition of done including security checks, threat modeling of new features.
- **DevOps and DevSecOps**: continuous integration and delivery; security automated in pipelines (SAST, SCA, secret scanning, IaC checks, DAST in staging) with fast feedback, plus security in operations.

Security should **shift left** (earlier in the lifecycle, where fixing is cheaper) without abandoning later checks such as penetration tests and production monitoring.

### Contracted development

For outsourced development, include security in contracts: required standards (ASVS level, secure coding), evidence (test reports, scan results), vulnerability fix timelines, right to test, ownership of code and secrets, and secure handover.

### Security in each agile ceremony

Agile teams can embed security without slowing down by attaching it to existing ceremonies:

- **Backlog refinement**: add security acceptance criteria to stories that touch authentication, payments, personal data or external integrations; create security stories from threat model findings.
- **Sprint planning**: reserve capacity for security fixes with deadlines, just like bugs.
- **Daily stand-up**: raise security blockers like any other blocker.
- **Review and demo**: show security behavior (for example that an unauthorized user receives a 403).
- **Retrospective**: discuss security findings and how to prevent the category next time.

Release planning for regulated systems may still need formal security sign-off, but the evidence (scan results, test results, threat model updates) is collected automatically during sprints rather than in a separate phase at the end.

### Choosing a level of rigor

Not every application needs the same depth. Use data classification and exposure to set the level: an internal tool with Internal data may need baseline checks and peer review; a public payment application with Restricted data needs ASVS level 2 or 3, threat modeling, penetration testing and formal approval. Documenting this mapping avoids debates for every project and shows auditors a risk-based approach.

### Maintenance never ends

After go-live, security work continues: dependencies need updates, new vulnerabilities are disclosed, configurations drift, and new features change the threat model. Budget for maintenance and assign an owner for every application in production, including a plan for its eventual retirement.

## How it works in practice

The agency's updated secure SDLC:

1. **Requirements**: every project picks an ASVS level based on data classification (level 2 for the citizen portal); security requirements are written as user stories with acceptance criteria.
2. **Design**: threat modeling workshop for each new service and for major features; security architecture review for internet-facing systems.
3. **Agile teams**: definition of done includes passing SAST, dependency and secret scans, peer review with a security checklist, and updated threat model when the data flow changes.
4. **Contractor**: contract requires ASVS level 2 compliance, monthly scan reports, critical vulnerabilities fixed within 7 days, and an independent penetration test before go-live paid by the agency.
5. **Operations**: vulnerability management with fix SLAs; incident response playbooks for the portal.

A security user story:

```
As a citizen, I want my session to end after inactivity,
so that someone using a shared computer cannot access my records.
Acceptance criteria:
- Session expires after 15 minutes of inactivity and 8 hours absolute.
- Expired sessions require full re-authentication with MFA.
- Logout invalidates the session server-side.
(ASVS 2 session management requirements)
```

### Cost of late fixes

Defects found in design cost far less to fix than defects found in production, where fixes need emergency releases, data clean-up and sometimes breach notification. This is the business case for investing in threat modeling and automated checks early.

:::predict The agency uses two-week sprints, but its contractor is still governed by a ten-year waterfall standard. What evidence should the agency require at release?
Require evidence gathered throughout development: approved security requirements with testable acceptance criteria, a current threat model for changed data flows, peer review and pipeline results for code, dependencies, secrets and infrastructure, and security test results against the selected ASVS level. The contractor should provide the agreed scan reports and remediation status, while the agency retains its independent pre-release test and formal approval for the public portal. A final report cannot replace missing design or operational evidence. The agency should also verify that critical findings are resolved or formally accepted by the right risk owner, and that operations has an owner, monitoring and vulnerability response plan before deployment. This gives iterative teams a release record without pretending their work followed sequential phases.
:::

:::warning Common pitfalls
- **Security only at the end.** Late findings delay launch or are accepted unfixed. Build in from requirements.
- **Untestable security requirements.** "Must be secure" cannot be verified. Use specific requirements such as ASVS items.
- **Agile without security in the definition of done.** Security debt accumulates.
- **Contracts silent on security.** Contractors deliver without evidence. Specify standards and evidence.
- **Shift left only.** Production monitoring and pen tests are still needed.
- **Forgetting disposal.** Old services keep credentials and data. Decommission properly.

- **Same rigor for every application.** Low-risk tools get heavy process and high-risk ones get too little. Set the level by classification and exposure.
:::

:::exam-lens Exam focus
- Translate business requirements into testable security requirements, using standards like ASVS.
- Place security activities in each SDLC phase.
- Compare waterfall, agile and DevOps approaches and adapt security to each.
- Apply secure SDLC requirements to contracted development.
:::

## Summary

- Security requirements start with business requirements and risk.
- Each SDLC phase has security activities, from threat modeling to decommissioning.
- The SSDF organizes secure development practices.
- Agile and DevOps need security in every iteration and pipeline.
- Contracts must require security standards and evidence from suppliers.
- Attach security to agile ceremonies and set rigor by data classification and exposure.
- Budget for maintenance and assign an owner to every production application.
