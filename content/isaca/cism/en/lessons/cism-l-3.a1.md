---
id: cism-l-3.a1
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-3a1]
title: Design security architecture around trust and information paths
summary: "Translate service risks into architecture decisions for identity, data, boundaries, and recovery."
scenario: "A university is building a research data platform that combines student records, health study data, and external partner files. The design review has network zones but no clear identity or data-use boundaries."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["information security architecture"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "Risk Management Framework for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Risk Management Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Design from the service and its information

Security architecture expresses how an organization protects systems and information across the technology that supports business services. It turns security objectives into design patterns, boundaries, and control placements. Good architecture aligns with enterprise architecture and the service’s risk. A collection of products or zones is not enough if the design does not explain identity, data use, ownership, or failure behavior.

The university platform combines different information with different purposes. Student records support administration. Health study data supports research. Partner files arrive from external organizations. The architecture must show which users and workloads can access each set, how data moves, and what prevents a research workflow from exposing student records to an unrelated service.

Begin with service outcomes and constraints. Identify the business owner, user groups, information assets, obligations, technology dependencies, and availability needs. Then map current state and target state. If the system is new, describe the intended information lifecycle and assumptions. Do not select controls before the relevant paths are understood.

## Map identity and trust boundaries

A trust boundary is where the design must reassess identity, authorization, data protection, or responsibility. Boundaries may exist between the internet and a service, between research teams, between a university and partner, or between a workload and an administrative plane. The boundary should be visible in the architecture and have an owner.

For each boundary, ask who or what can initiate access, how identity is verified, what permissions are needed, and how the action is recorded. User identities and workload identities may require different controls. A data processing job should not use a human’s long-lived credentials simply because that is convenient. An external partner should not inherit the university’s internal trust assumptions.

Network segmentation can limit paths, but network position alone does not establish authorization. Review application roles, service identities, administrative access, and data permissions. A design should explain how privileged activity is constrained and how access changes are approved. If partners need an upload path, define exactly which data can enter and where it goes after validation.

## Protect information across its lifecycle

Information protection should reflect classification, purpose, sensitivity, and use. Consider collection, transfer, storage, processing, sharing, archival, and deletion. A control that protects storage may not protect an export or a temporary analytics copy. Architecture reviews should trace copies and derived data, including logs, test files, and backups.

The research platform should distinguish approved study datasets from student administration records. It should define whether a dataset is de-identified, who can re-identify it, and how partner data is validated. Those decisions need qualified privacy and business input. The security architect can design access and monitoring around approved rules, but should not invent data-use authority.

Design controls around the threats and consequences. Authentication, authorization, encryption, key management, logging, data validation, and recovery can all matter. Select each control for a stated objective. If the design uses encryption, identify key ownership and recovery dependencies. If it uses logging, define which actions need recording, who reviews the records, and how long evidence is retained under approved requirements.

## Build failure behavior into the design

Systems fail. A secure architecture should consider how services behave when identity, network, logging, or external dependencies are unavailable. Fail-open behavior may preserve workflow but expose information. Fail-closed behavior may protect data but stop a critical process. The right choice depends on the service outcome and risk owner decision.

For a research data pipeline, decide what happens if partner identity verification is unavailable. The system might queue files for later validation rather than release them into a shared workspace. That design preserves an integrity boundary while avoiding data loss. Document who can release queued files and what evidence is required.

Recovery planning also depends on architecture. Identify service dependencies and their recovery order. Check whether backup data is protected and whether restoration reintroduces stale permissions or compromised configurations. A recovery test should validate the business service, not just component startup.

| Design view | Questions to answer | Example evidence |
| --- | --- | --- |
| Identity | Which users and workloads access each service? | Identity flows and role model |
| Data | What information crosses each boundary and why? | Data flow and classification record |
| Operations | Who changes, monitors, and supports the service? | Responsibility map and privileged access path |
| Failure | What is the safe behavior when a dependency fails? | Failure scenario and recovery test |
| Supplier | Which party operates each component and control? | Service boundary and contract mapping |

## Create usable architecture decisions

A diagram helps teams reason only if its labels and scope are clear. Include owners, version, date, service boundary, data flows, external dependencies, and important assumptions. Use different views for executives, architects, and operators. The executive view emphasizes business outcomes and material risk. The technical view shows identities, interfaces, controls, and failure paths.

Record significant decisions separately. A decision record should state context, options, constraints, consequences, and approving authority. If a design deviates from an enterprise pattern, document the reason and route the exception. If the deviation is temporary, set the review trigger and end condition. Do not let an emergency workaround become a permanent undocumented design.

Design choices can move risk. Centralizing identity can improve consistency but create a shared dependency. Separating research and administrative environments can reduce exposure but increase operational complexity. Partner-hosted analysis may reduce local infrastructure burden while increasing supplier oversight needs. Present tradeoffs to the business owner rather than describing one topology as universally secure.

## Test architecture against real paths

Review a representative workflow from start to finish. For example, trace an external partner upload through identity verification, quarantine, validation, approved research storage, analysis, export, and deletion. At each step, compare the architecture view with the implementation and identify control owners. This can reveal missing boundaries that a static diagram hides.

Use threat scenarios to challenge assumptions. What if a partner account is compromised? What if a researcher exports records to a personal device? What if an identity service fails during a project deadline? What if the logging service is unavailable? The design should state which safeguards still operate and which decisions require human escalation.

Before launch, test the controls that matter to the service. Validate access paths, verify that data is routed to approved locations, confirm monitoring, and exercise a recovery case. After launch, review significant changes. New data, partners, or workflows may invalidate assumptions.

## Apply the exam lens

When asked about security architecture, identify service objectives, assets, data flows, identities, trust boundaries, dependencies, and failure behavior. Architecture should align with enterprise capabilities and approved obligations. A technical control is meaningful when its placement and owner address a defined risk.

The strongest response clarifies design assumptions and validates the real workflow. It does not confuse network zones with complete access control or a diagram with operating evidence. If a design tradeoff affects business risk, present options to the authorized owner and document the decision.

:::brief Research platform review
The university separates administration and research identities, validates partner files before analysis, and restricts exports to an approved review path. A recovery exercise tests both the data pipeline and authorization rules. The architecture record names owners for each boundary and identifies conditions that require redesign.
:::
