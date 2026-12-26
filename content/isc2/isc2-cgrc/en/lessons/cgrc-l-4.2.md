---
id: cgrc-l-4.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-4.2]
lang: en
title: "Implementing selected controls: build, configure and integrate"
summary: "Secure implementation belongs in pipelines and golden images. Baselines plus drift monitoring keep settings honest. Secrets need managed issuance and rotation. Integration testing proves controls work together. Operations handover makes controls durable."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management of Information Systems (NIST)"
    checked: 2026-12-10
    expect: ["configuration management"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["cis controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An insurer deploys a new claims portal. The development team enables encryption but leaves default administrator credentials active during testing. The configuration baseline exists in a document nobody applies automatically. Penetration testing finds logging disabled on two servers. The insurer needs implementation discipline that builds controls into the delivery pipeline and proves integration before production release.
:::

## What you need to know

### Controls are built in, not bolted on after defects

Secure implementation integrates controls into design, build and deployment pipelines. Identity integration, encryption defaults, logging standards and configuration baselines should be templates and automated checks, not manual reminders. Bolt on reviews find design flaws late when change is expensive. Exam scenarios reward early integration, such as secure defaults in golden images and policy as code checks in deployment gates.

Implementation records should capture intended configuration so assessors can compare reality to design. Infrastructure as code, pipeline definitions and configuration baselines form that record. Manual console changes outside the record create drift that monitoring must catch. Where manual changes are unavoidable, ticket them with approval and reconciliation steps.

### Configuration baselines and hardening

Configuration management selects approved settings for platforms and applications, then monitors drift. Baselines draw on vendor guidance, CIS Benchmarks and organizational standards, tailored to context. Hardening choices need functional testing because aggressive settings can break required services. Document deviations with risk decisions instead of silent exceptions in build scripts.

Secrets and credentials deserve special implementation care. Default accounts, embedded keys and shared service passwords appear repeatedly in findings. Secret management, rotation duties and pipeline scanning should be part of the build standard. Implementation security includes how credentials are created, stored and retired.

### Integration testing before production

Controls interact, so integration testing must exercise authentication, logging, backup and recovery together. A control that passes alone can fail with real load, clock skew or network segmentation. Test plans should include negative cases such as denied access, expired sessions and failed restore. Production readiness reviews collect test evidence, open defect tracking and go or no go decisions by accountable owners.

Handover to operations completes implementation. Runbooks, monitoring alerts, on call duties and evidence collection routines must exist before launch. A control without an operator is a design aspiration. CGRC implementation closes when operations can run, review and evidence the control without the project team.

### Built in controls that survive the pipeline

The insurer claims portal defects share one cause: controls were described in documents instead of built into delivery. Default administrator credentials stayed active during testing because removal was a manual step nobody owned. The configuration baseline lived in a document applied by hand when remembered. Logging was disabled on two servers because pipeline stages never verified it. Moving controls into golden images and pipeline checks removes memory from the system.

Golden images and infrastructure definitions carry baselines into every build. Settings cease to depend on the engineer on duty, and drift becomes measurable against a declared image. Secret management belongs in the same built in layer: vault issued credentials with rotation replace keys embedded in code or configuration files. Repository scans at the gate catch secrets before they become history that rotation must chase.

Integration testing proves controls work as a set. Identity, logging, backup and recovery interact under failure conditions that isolated tests never create. A denied access case, an expired session case, a log forwarding outage and a restore drill exercise the chain the way assessors and attackers will. Readiness gates with defect thresholds and a named go or no go authority prevent schedule pressure from silently waiving the suite.

Handover completes implementation. Runbooks, alerts, evidence routines and trained operations owners determine whether built in controls keep operating after the project team leaves. Launches without handover produce the erosion pattern in the next lesson. Exam answers that end at deployment are incomplete. The professional sequence ends with operations accepting duties, evidence jobs scheduled and defect ownership assigned.

Objective 4.2 decision pattern: build controls into pipelines, golden images and identity integration, remove default credentials, manage secrets with rotation, and test the integrated set including failure cases before production. Operating routines for patching by exposure, account lifecycle from authoritative events, drift detection and privileged recertification keep implemented controls effective after launch. Handover of runbooks, alerts and evidence duties completes implementation, and options that end at deployment are incomplete.

Two traps recur in implementation stems. The first ends the sequence at deployment, leaving operations without runbooks, alerts or evidence routines. The second tests each control alone and declares readiness, missing the identity, logging and recovery interactions that fail under real conditions. Answers that build in pipelines, gate on integrated negative tests with a named go or no go authority, and complete operational handover are the complete implementations.

## How it works in practice

Move the claims portal controls into the pipeline and readiness gate.

1. Replace manual settings with golden image and pipeline enforced baselines.
2. Remove default credentials and integrate secret management with rotation.
3. Test identity, logging, backup and recovery as one integrated suite.
4. Hold a readiness review with defect thresholds and go or no go authority.
5. Hand over runbooks, alerts and evidence routines to operations with training.

```text
IMPLEMENTATION GATE (excerpt)
Build controls: Golden image v14, CIS based settings, drift check hourly
Identity: Enterprise IdP integration, default admin disabled and removed
Secrets: Vault issued, 90 day rotation job, pipeline scan clean
Integration tests: Denied access, session expiry, log forwarding, restore drill
Defects: 0 critical open, 3 medium with owners and dates
Handover: Runbooks RB-11 to RB-13, on call rota updated, evidence jobs scheduled
Decision: Go live approved by system owner, assessor notified
```

Move the portal controls into the pipeline and the readiness gate. Replace manual settings with pipeline enforced baselines, remove defaults, integrate vault secrets with rotation, run the integrated negative test suite, hold a readiness review with thresholds, and hand over runbooks with training. The fence record in this lesson is the gate checklist written as evidence.

### Comparison

| Implementation area | Built in form | Bolt on symptom |
| --- | --- | --- |
| Configuration | Pipeline enforced baseline | Document applied by hand |
| Identity | IdP integration at build | Default accounts in test and prod |
| Secrets | Vault with rotation | Keys embedded in code |
| Testing | Integrated negative cases | Each control tested alone |

The table contrasts built in form with bolt on symptoms. Document applied settings, default accounts in production adjacent environments, keys in code and isolated tests are the four symptoms to name when a stem describes them. Each maps to a pipeline remedy with an owner. That mapping is the practical skill the exam is sampling.


### Case review and decision evidence

Implementation evidence should connect a control's intended state to the actual release and to the team that will operate it. The insurer's baseline document is valuable as a specification, but the disabled logging on two servers shows that publication did not enforce it. A competing explanation is that the penetration test found only two exceptions, so the portal can launch while those servers are corrected later. That conclusion depends on what those servers support, whether logs can be recovered and whether the issue is isolated. Resolve those facts through authorized configuration review and release evidence, then apply the organization's defect thresholds. Do not infer low impact from a small count. Default administrator credentials require removal and verification in every environment that can reach production data. Secret handling also needs lifecycle evidence: issuance, access, rotation and retirement. Integration testing should exercise identity decisions, event forwarding and recovery together, including expected failures. A passing test run is meaningful only when inputs, build version, results and unresolved findings are retained. Before handover, operations should accept runbooks, alert routes and evidence schedules. This makes implementation a controlled transition from build team to service owner, with defects and exceptions still visible after launch.

:::predict The claims portal build passes its unit checks, but the release record shows logging disabled on two servers and default administrator credentials still active in test. Should the team approve production because only two servers are listed?
No. Verify the affected server roles and required logs, remove and test the default credentials, and run the integrated readiness checks against the release build. Apply the documented defect threshold and obtain the accountable go or no-go decision with evidence. A small count alone does not establish low impact.
:::

:::warning Common pitfalls
- Enabling controls manually per server so drift accumulates unseen.
- Shipping default credentials into any environment that touches production data.
- Testing controls in isolation without identity, logging and recovery together.
- Launching without operational runbooks, alerts or trained owners.
- Embedding secrets in code or configuration files committed to repositories.
:::

:::exam-lens Exam focus
- Integrate controls into build and deployment pipelines.
- Enforce configuration baselines and remove default credentials.
- Test controls as an integrated set including failure cases.
- Complete operational handover before production release.
:::

## Summary

- Secure implementation belongs in pipelines and golden images.
- Baselines plus drift monitoring keep settings honest.
- Secrets need managed issuance and rotation.
- Integration testing proves controls work together.
- Operations handover makes controls durable.
