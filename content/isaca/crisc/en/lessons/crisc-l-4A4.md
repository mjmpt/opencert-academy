---
id: crisc-l-4A4
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A4]
title: "Building security into every SDLC phase, not the last one"
summary: "Shows how to place risk and control work in each phase of the system development life cycle, from testable requirements and design threat models to build evidence, testing, and vendor development terms."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["system development life cycle (sdlc)"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, Secure Software Development Framework (SSDF)"
    checked: 2027-01-01
    expect:
      - "secure software development framework (ssdf)"
      - "core set of high-level secure software development practices that can be integrated into each sdlc implementation"
  - url: https://csrc.nist.gov/pubs/sp/800/64/r2/final
    title: "NIST SP 800-64 Rev. 2, Security Considerations in the SDLC"
    checked: 2027-01-01
    expect:
      - "building security into their it development processes"
      - "information security components of the system development life cycle (sdlc)"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A benefits portal finds its flaw at go-live

A public agency plans to launch a benefits application portal in eight weeks. The penetration test is scheduled for the week before go-live and finds that a document upload endpoint accepts files from any domain and stores them without a content check. The fix requires a redesign of the upload flow, a new storage policy, and a second test cycle. The project manager asks whether the finding can be accepted as a known risk and fixed in the first release. The risk practitioner looks at the project record and finds that no security requirements were written at the start, the design review had no security participant, and the test plan treated penetration testing as the only security activity. The launch date is now a risk decision rather than a schedule fact.

:::

## Why security work arrives late

Security work often lands at the end because development phases are treated as a delivery sequence with security as a verification step. Requirements come from the business, design from architects, code from developers, and security arrives at test, when change is most expensive.

NIST SP 800-64 Revision 2 describes the information security components of the system development life cycle and explains how to build security into IT development processes. Its purpose is to help organizations identify, develop, and test controls in a way that is cost-effective and appropriate to the risk. Early control work fits the design. Late control work is a retrofit.

NIST SP 800-218 provides the Secure Software Development Framework, a core set of high-level secure software development practices that can be integrated into each SDLC implementation. It notes that few models address software security in detail and gives buyers and suppliers a common vocabulary for secure development expectations.

## The phases and the risk questions they answer

A generic development life cycle has phases: initiation or planning, requirements, design, build, test, deployment, and operations with eventual retirement. Different methodologies name them differently and overlap them, especially in agile delivery. The risk questions stay stable. The table below maps each phase to the question a risk practitioner should be able to answer.

| Phase | Risk question | Evidence to expect |
|---|---|---|
| Initiation | Does the project change the risk profile, and who owns the risk? | Business case with risk section, named risk owner |
| Requirements | Which security, privacy, and regulatory requirements apply? | Control requirements with source and acceptance criteria |
| Design | What can go wrong in this design, and what controls address it? | Threat model, architecture review, data flow |
| Build | Are secure coding and dependency practices followed? | Code review, dependency scan, build records |
| Test | Do the controls work as designed? | Test cases, penetration test, defect closure |
| Deploy | Is the release authorized and can it be reversed? | Approval, rollback plan, configuration baseline |
| Operate and retire | Is the system monitored, and is data disposed of safely? | Monitoring, patch record, sanitization evidence |

## Requirements carry the risk forward

A security requirement that cannot be tested is a wish. Good requirements name the control, the asset or data it protects, the acceptance criterion, and the owner. "The portal must be secure" fails all four tests. "Uploaded documents must be limited to approved file types, scanned before storage, and retained for seven years" can be designed, built, tested, and audited.

Two sources are easy to miss. The data the system will hold brings obligations that may sit outside the security team. The contract or regulation brings certification, breach notification, or retention terms. These requirements belong in the project backlog, not in a folder reviewed after launch.

## Design is where the leverage is

A threat model at design time is cheaper than a penetration test at the end. The team lists the assets, the entry points, the trust boundaries, and the plausible threat actions, then chooses controls. The output can be a short document and a diagram. The value is that it forces a decision while the design can still change.

NIST SP 800-64 places security roles and responsibilities inside the development process. The risk practitioner should confirm that someone with authority reviewed the design, that the review covered data flows and trust boundaries, and that decisions are recorded. A review without a decision log is a meeting, not evidence.

## Build and test: verification has two meanings

Verification asks whether the system was built according to its specification. Validation asks whether the specification meets the need. Both matter, and they fail in different ways. A portal can pass every test case and still expose data because the requirements never addressed access control. That is a validation failure, not a coding failure.

Secure build practices include code review, dependency management, secure configuration, and protection of the build pipeline. NIST SP 800-218 treats these as practices that can be integrated into whatever development model the team uses. In agile teams, they become part of the definition of done: no story is complete until the security acceptance criteria pass.

Testing should match the risk. A public-facing payment service needs a penetration test and control testing. An internal reporting tool may need configuration checks and access review. The test plan should state which risk each test addresses and what a pass looks like.

## Acquisition and vendor development

Organizations buy more software than they build. The same development questions apply to a vendor: how the supplier develops, tests, and patches the product, what assurance evidence they provide, and what happens when a vulnerability is found. NIST SP 800-218 notes that a common secure development vocabulary helps purchasers communicate expectations to suppliers.

Put the answers in the contract and the acceptance process, not in a questionnaire filed after selection. Ask for the supplier's secure development practice, vulnerability disclosure process, patch timeline, and test evidence. A right to audit that is never used is not a control.

## Worked example: the benefits portal's late finding

The agency's project record shows the cost pattern clearly. Security requirements were absent at initiation. The design review had no security participant. The upload endpoint was built from a library sample. The penetration test found the flaw in the week before launch.

The team compares three paths:

| Option | What it takes | Risk left after the change |
|---|---|---|
| Launch on time and accept the finding | Document the risk, restrict uploads by network rule, add monitoring | A determined user can still upload a malicious file; the risk owner must accept it in writing |
| Delay four weeks and fix the flow | Redesign upload, add scanning, retest, update requirements | The flaw is removed, and the schedule and cost change |
| Launch with uploads disabled | Remove the feature, add it after launch | The business loses a promised service; the risk moves to adoption |

The risk practitioner does not choose for the agency. The practitioner makes the choice explicit: who owns the risk of launching, what compensating control is real, and what the cost of the fix is compared with the exposure. The project sponsor chooses the delay. The lesson is recorded in the next project's initiation checklist: security requirements and a design threat model before build starts.

:::warning A penetration test is not an SDLC control

A penetration test samples a system at one moment. It does not prove that requirements are complete, that the design is sound, or that the next release will be safe. Teams that rely on a single pre-launch test tend to find the same class of defect in the next release because nothing changed in the process that produced it. Put the control where the defect is created: requirements, design, and build. Use testing to confirm the control, not to replace it.

:::

:::exam-lens Placing controls in the right development phase

Security and risk work belongs inside each phase of the development life cycle, not in a single late gate. Check that you can separate a requirement from a test, verification from validation, a design threat model from a penetration test, and a supplier's assurance evidence from the organization's own acceptance decision. A scenario may describe a project that tests late, a control gap found after go-live, or a vendor that cannot explain its development practice. The decision is usually to move the control earlier, assign the risk to an owner, and record the evidence at the phase where it belongs. Common confusions include treating testing as the only security phase, treating a signed contract as proof of secure development, and treating a passed test as proof that the requirements were right.

:::

## Back to the benefits portal

The portal launches four weeks late with a redesigned upload flow, a content scan, and a test report that maps each finding to a requirement. The project record includes a threat model, a requirement for file handling, and a vendor checklist for the managed storage service. The next project starts with the same checklist.

The schedule slip was real. The alternative was a launch with a known flaw and an unwritten acceptance. The risk practitioner's work turned a last-minute surprise into a decision the sponsor could make with evidence.
