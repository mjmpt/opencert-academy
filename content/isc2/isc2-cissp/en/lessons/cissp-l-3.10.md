---
id: cissp-l-3.10
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.10]
lang: en
title: "Manage the information system lifecycle"
summary: "Security work in every lifecycle stage, from stakeholder needs and requirements through design, build, verification, transition, operations and retirement, linked to NIST systems engineering and the Risk Management Framework."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/160/v1/r1/final
    title: "SP 800-160 Vol. 1 Rev. 1, Engineering Trustworthy Secure Systems (NIST)"
    checked: 2026-11-25
    expect: ["systems security engineering"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework (NIST)"
    checked: 2026-11-25
    expect: ["risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A claims-processing system built ten years ago still runs in a regional insurer's data center. Nobody can find its original security requirements. Four of its administrator accounts belong to people who left years ago. Its operating system is past end of support, and the business now wants to move the data to a new cloud platform within a year. The new CISO asks a simple question in the steering meeting: "At which point in this system's life did we decide what 'secure enough' meant, and who checked it?" The honest answer is "never". This lesson walks through the information system lifecycle and shows the security work that belongs in each stage, so the next system does not end up the same way.
:::

## What you need to know

### Why a lifecycle view

Security problems that are cheap to fix in requirements become expensive in design, very expensive in production and sometimes impossible to fix after data has been exposed. A lifecycle view puts security tasks at every stage, with clear owners and evidence. NIST SP 800-160 Volume 1 treats this as **systems security engineering**: security is part of engineering the system, not an add-on. The **Risk Management Framework** in NIST SP 800-37 supplies the governance steps that run alongside it.

### Stage 1: stakeholder needs and requirements

The lifecycle starts with understanding what the system is for and who cares about it: business owners, users, legal and privacy teams, regulators, operations. Security work here:

- identify the data and its classification, including personal data;
- identify laws, regulations and contracts that apply;
- state the organization's **risk tolerance** for this system;
- define protection needs for confidentiality, integrity and availability.

### Stage 2: requirements analysis

Needs are turned into **security requirements** that are specific and testable. "The system must be secure" cannot be tested. "All administrator access requires phishing-resistant MFA and is logged to the central SIEM" can. Requirements cover functions (what security features must exist), assurance (how much evidence is needed that they work) and constraints (what must never happen).

### Stage 3: architecture and design

Designers apply secure design principles: least privilege, defense in depth, fail secure, separation of duties, minimal attack surface, secure defaults. **Threat modeling** looks for how the design could be attacked. Controls are selected to meet the requirements, often from a catalog such as NIST SP 800-53. Design decisions and accepted risks are documented.

### Stage 4: development and implementation

Builders follow secure coding standards, harden configurations against baselines, manage secrets properly, and run security tests during development. Third-party components are checked for vulnerabilities and licenses.

### Stage 5: integration

Components are joined: applications, databases, identity systems, external services. Security work checks that interfaces enforce authentication and authorization, that trust between components is limited, and that interconnections with other organizations are covered by agreements.

### Stage 6: verification and validation

| Activity | Question it answers | Examples |
|---|---|---|
| **Verification** | Did we build the system right, as specified? | Requirement tests, code review, configuration checks |
| **Validation** | Did we build the right system for its purpose? | Acceptance tests with users, mission scenarios, risk review |

Both produce evidence for the decision to put the system into service.

### Stage 7: transition and deployment

The system moves into production. Data is migrated securely, test data and test accounts are removed, operations staff receive runbooks, and documentation is handed over. In government settings, the RMF **authorize** step produces an authorization to operate (ATO), where a senior official accepts the remaining risk.

### Stage 8: operations and maintenance

Most of a system's life is spent here. Security work includes patching, vulnerability scanning, logging and monitoring, configuration and change management, access reviews and periodic reassessment. The RMF **monitor** step keeps the risk picture current, and major changes can trigger a new assessment.

### Stage 9: retirement and disposal

When a system is retired, security work includes:

- migrating or archiving data according to retention rules;
- revoking accounts, API keys and certificates;
- removing firewall rules, DNS entries and integrations;
- sanitizing or destroying media;
- updating the asset inventory and system records.

### How the RMF steps line up

| RMF step (SP 800-37) | Lifecycle stages where it fits |
|---|---|
| Prepare | Before and during needs and requirements |
| Categorize | Needs and requirements |
| Select | Requirements and design |
| Implement | Development and integration |
| Assess | Verification and validation |
| Authorize | Transition |
| Monitor | Operations, through to retirement |

## How it works in practice

### Fixing the claims system and the new platform

The CISO splits the work into two tracks.

```text
Track 1: the old claims system (operations and retirement)
  * disable the four orphaned admin accounts today; review all accounts monthly
  * compensating controls for the unsupported OS: isolate on its own segment,
    restrict inbound access to the application tier, increase monitoring
  * plan retirement: data archive per retention schedule, certificate revocation,
    firewall rule removal, media sanitization, inventory update

Track 2: the new cloud platform (start of a new lifecycle)
  * stakeholder workshop: data classes, regulations, risk tolerance
  * written, testable security requirements, signed by the business owner
  * threat model of the design before build
  * verification and validation evidence before go-live
  * named owner for operations, with access reviews and patch targets
```

### A requirement that can be tested

```text
REQ-SEC-014: Every change to a claim amount is logged with user, time, old value
and new value. Logs are retained for seven years and cannot be modified by
application administrators.
Verification: automated test changes a claim and checks the log entry.
Validation: claims auditors confirm the log answers their investigation needs.
```

:::predict Evidence: A release meets its functional tests, but the audit log omits the administrator who changed a regulated record. Is the system ready for approval?
Hold approval until the regulated-record change is attributable in the audit log, or an authorized risk owner accepts a documented exception. Test with a synthetic record and named test account, and confirm the event captures actor, time, record, action, and result in protected central storage. Functional test success does not close this control gap.
:::

### Worked example: Applying the decision

No. The evidence shows a security requirement is not met, so the team should hold approval until the logging behavior is corrected or an authorized risk owner accepts a documented exception. Trace the requirement to the design, implementation, and test case. Confirm that the event contains an attributable identity, time, affected record, action, and result, and that access to the log is controlled. A useful test uses a designated test account and synthetic record, then checks the event in the central repository. The test should also confirm that ordinary application administrators cannot rewrite the retained evidence. Validation asks whether the resulting record supports the auditor’s actual investigation task. Verification asks whether the implementation meets the stated requirement. Keep those claims distinct. If a shared identity service supplies the actor name, document that dependency and test its failure behavior. A release decision should state open findings, affected assets, compensating measures, accountable approver, and expiry date. After correction, rerun the test and attach its result to the change record. Passing general functional tests cannot substitute for evidence that a specific control works.



:::warning Common pitfalls
- **Adding security at the end.** Requirements set after design force expensive rework or weak compensating controls.
- **Writing untestable requirements.** "Secure" or "robust" cannot be verified; write measurable statements.
- **Confusing verification and validation.** Verification checks the build against the specification; validation checks fitness for purpose.
- **Treating go-live as the finish line.** Operations is the longest stage and needs ongoing security work.
- **Retiring hardware but not accounts and certificates.** Leftover credentials and rules outlive the system.
- **Losing ownership.** Every system needs a named owner for its whole life.
:::

:::exam-lens Exam focus
- Place security activities in the correct lifecycle stage.
- Distinguish verification from validation.
- Relate RMF steps to lifecycle stages, including authorization before operation.
- Describe what secure retirement and disposal must cover.
:::

## Summary

- Security belongs in every stage, from stakeholder needs to disposal.
- Requirements must be specific and testable, and set before design.
- Design applies secure principles, threat modeling and selected controls.
- Verification asks "built right?"; validation asks "right system?".
- Operations needs patching, monitoring, change control and reassessment.
- Retirement covers data, accounts, certificates, rules, media and records.
