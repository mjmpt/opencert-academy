---
id: sx-l-2.2
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.2]
lang: en
title: "Build security into the system life cycle"
summary: "Turn business and security needs into requirements, reviewable design decisions, and release evidence throughout a system's life."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, Secure Software Development Framework"
    checked: 2026-12-19
    expect: ["Secure Software Development Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional utility is replacing a customer billing application. The project already has a launch date, but its requirements say only that the service must be “secure.” Developers need to know what controls apply, operations needs a safe deployment process, and service owners need evidence before approving production use. The security architect joins the project early to turn that vague requirement into decisions the team can implement and verify.
:::

## What you need to know

### Define functional and non-functional requirements

Functional requirements describe what a system must do. They can include user approval, payment calculation, or an account change. Security functions are also functional requirements. Examples include enforcing role-based access, recording approval of a billing adjustment, or requiring an authorized reviewer before a high-impact account change.

Non-functional requirements describe qualities and constraints such as performance, availability, privacy, auditability, recoverability, and interoperability. A requirement should be measurable or reviewable. “The system will be secure” is not testable. “A billing adjustment requires a named operator and a separate approver, and the decision is recorded” gives the team a control to design and verify.

Security and usability can pull in different directions. A control that creates excessive friction may lead staff to share workarounds. A control that removes useful checks can make mistakes harder to catch. Ask who performs the task, what failure would cost, which interactions need stronger assurance, and what accessibility requirements apply. Test with representative users before approving the workflow.

Document assumptions and acceptance criteria with the requirement. Identify its owner, data classification, affected services, dependencies, and evidence expected at release. If a legal or contractual interpretation is uncertain, route it to the authorized specialist. Do not hide uncertainty by writing an absolute technical requirement that the business owner has not approved.

### Place software assurance in the development process

Software assurance activities provide different views of a system. **Static application security testing (SAST)** evaluates source or compiled artifacts without running the application. **Dynamic application security testing (DAST)** evaluates a running application from an external testing perspective. **Interactive application security testing (IAST)** gathers observations while an application runs with instrumentation. **Runtime application self-protection (RASP)** can monitor an application during operation and respond to selected conditions.

These names do not guarantee quality. Coverage, configuration, technology support, and reviewer skill affect results. A team should define why each activity is used, which build or environment it covers, how results are triaged, who can approve an exception, and how a correction is verified. This lesson covers program integration and decision ownership, not operational vulnerability discovery or attack testing procedures.

Other assurance records add context. Software composition analysis identifies included third-party components for dependency governance. A software bill of materials (SBOM) records software components and relationships in a defined product or release. Formal methods apply mathematical reasoning to selected system properties, but they require expertise and a narrow, explicit assurance goal. None replaces review of requirements, architecture, access, change, deployment, and operations.

### Use a controlled delivery pipeline

A CI/CD pipeline moves approved changes through build, validation, and deployment stages. Establish branch protection so that designated reviews and automated checks occur before a protected branch changes. Coding standards and linting improve consistency, but a clean style result does not prove that the system meets every security requirement.

Different tests answer different questions. Unit tests check a small behavior in isolation. Integration tests check communication between components. Regression tests help show that a change did not break previously supported behavior. Canary deployment exposes a change to a limited portion of service use before wider release. Automated retest confirms a specific correction or expected control behavior. These activities should have a defined owner and clear pass or escalation criteria.

Keep production approval separate from the ability to submit code when the risk and staffing model require that separation. Protect build identities, signing material, deployment credentials, artifact storage, and release records. A pipeline should use the minimum permissions required for its task. Restrict changes to pipeline definitions and record who approved them. Build output should be traceable to reviewed source and the release request.

Deployment planning includes maintenance windows, dependencies, rollback triggers, monitoring, and communication. A canary that has no rollback criteria is only a smaller deployment, not a controlled release. A rollback should account for data schema changes and external side effects. Operations staff need to know how to recognize an unhealthy release and who can stop or reverse it.

### Review the life cycle after release

Security requirements continue after deployment. Track support dates, owners, approved configurations, access, dependencies, and changes. Review service telemetry for expected operation. When a security defect or supplier change affects a system, record its scope and prioritize remediation according to business impact and applicable policy. Avoid treating the mere existence of a scan as proof that no defect remains.

End-of-life planning starts before support ends. Identify replacement options, data export and retention needs, migration dependencies, contract terms, and the owner who can authorize shutdown. If retirement is delayed, document the residual risk and compensating safeguards. At final removal, revoke identities and routes, preserve required records, remove data according to policy, and update inventories and dependency maps.

## How it works in practice

The utility's billing application has customer, operator, approver, and service-account roles. The architect helps the team write release criteria and place them in the project workflow.

1. Meet with billing, privacy, operations, and development owners. Confirm the business purpose, data classes, obligations, and recovery need.
2. Convert “secure billing changes” into testable requirements for approval, access, audit records, backup, availability, and exception handling.
3. Assign each requirement to a design element, responsible owner, and evidence source. Record requirements that need legal or privacy interpretation.
4. Protect the source branch and pipeline definition. Require a second reviewer for high-impact billing logic and the designated automated checks for each change.
5. Promote a build through a test environment, integration and regression checks, and an approved limited release. Define monitoring and rollback triggers first.
6. Record the artifact version, approvals, test results, deployment time, and person who authorized production release.
7. Review service ownership, dependencies, support status, and access during operation. Start migration planning while the service remains supported.

A release criterion can be written as:

```text
Requirement: A production billing adjustment has a named operator and separate approver
Design owner: Billing application lead
Evidence: Approved change record and immutable application audit event
Release check: Integration test and reviewer sign-off
Exception: Written risk acceptance with expiry and compensating approval
Rollback trigger: Missing audit events or inconsistent billing totals
```

The exact tools may vary. The control is the approved, traceable process that links a requirement to a design, test, release decision, and operating owner.

## Comparison table

| Activity | Main question answered | Useful stage | Limitation |
|---|---|---|---|
| SAST | Does the analyzed artifact match configured code rules? | Build or review | Does not establish runtime behavior or complete coverage |
| DAST | How does the running application respond under an authorized test plan? | Test environment | Does not show every internal code path |
| IAST | What does instrumentation observe during selected application behavior? | Instrumented test run | Coverage depends on exercised workflows and setup |
| RASP | Can the deployed application observe and respond to selected runtime conditions? | Production or preproduction | Adds runtime dependency and does not replace design controls |
| SBOM | Which software components are included in this release? | Build and supplier governance | Does not show that every listed component is safe or affected |
| Canary release | Does a limited release remain healthy before wider rollout? | Deployment | Needs monitoring, decision criteria, and rollback capability |

:::predict A release review has a signed acceptance test and a clean static analysis summary, but the test was run against a build from two revisions earlier than the release candidate. Is the evidence enough to approve release?
No. The evidence does not establish that the release candidate was assessed. Link the tested artifact and source revision to the candidate, review intervening changes, and rerun required checks against the correct build. The clean result may be valid for the earlier revision, but it cannot be generalized without a documented basis.
:::

```oca-lab
{
  "id": "sx-securityx-22-release-evidence",
  "type": "branch",
  "title": "Match assurance evidence to the release",
  "start": "revision",
  "nodes": {
    "revision": {
      "prompt": "The signed test and clean analysis summary cover a build two revisions behind the release candidate. What should be checked first?",
      "choices": [
        {
          "label": "Approve using the earlier signed summary because it came from the same project.",
          "verdict": "avoid",
          "outcome": "The candidate remains untested.",
          "explain": "A signature authenticates the earlier record only."
        },
        {
          "label": "Map evidence to exact artifact and revision, inspect intervening changes, and run required checks against the candidate.",
          "verdict": "best",
          "outcome": "Results identify the candidate.",
          "explain": "Intervening changes can alter the packaged build.",
          "next": "follow"
        }
      ]
    },
    "follow": {
      "prompt": "The candidate changes a dependency manifest but not application source. What next?",
      "choices": [
        {
          "label": "Assess the dependency change under release criteria, capture candidate-specific results, and obtain the required owner decision.",
          "verdict": "best",
          "outcome": "The review covers the new manifest.",
          "explain": "A dependency selection can change runtime behavior."
        },
        {
          "label": "Reuse the old result because application source files did not change.",
          "verdict": "avoid",
          "outcome": "A dependency change escapes review.",
          "explain": "Unchanged source can still load different libraries."
        }
      ]
    }
  },
  "trademark": "Illustrative security administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Writing a requirement that cannot be observed. Define a measurable result and expected evidence.
- Treating a test tool as a complete security review. Use multiple assurance views and maintain requirements, design, and operations review.
- Ignoring usability and accessibility. Test the control with the people who will perform the work.
- Allowing unreviewed changes to pipeline definitions. Protect, review, and trace the delivery configuration.
- Promoting a canary without stop criteria. Set health measures and rollback authority before release.
- Waiting until support ends to plan replacement. Track lifecycle and dependencies while a migration is still possible.
:::

:::exam-lens Exam focus
- Translate business objectives into functional and non-functional security requirements.
- Compare assurance activities by what they examine and when they run.
- Place reviews and tests in the development workflow with clear owners and exception handling.
- Use branch, build, and deployment controls to preserve approval and traceability.
- Include support, migration, and end-of-life actions in the system's security life cycle.
:::

## Summary

- Security requirements should be testable, owned, and connected to business outcomes.
- Assurance activities provide different evidence and each has limits.
- CI/CD controls should protect source, build identities, artifacts, deployment, and approvals.
- A controlled release includes monitoring, stop criteria, rollback, and traceable evidence.
- Security ownership continues through support, migration, and retirement.
