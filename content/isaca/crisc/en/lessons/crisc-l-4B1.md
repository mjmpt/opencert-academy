---
id: crisc-l-4B1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4B1]
title: "Choosing controls from a framework without treating the catalog as a checklist"
summary: "Separates security concepts, frameworks, standards, and control catalogs, and shows how to select and test controls from risk and control objectives."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["security concepts, frameworks, and standards"]
  - url: https://www.nist.gov/cyberframework
    title: "NIST Cybersecurity Framework"
    checked: 2027-01-01
    expect:
      - "helping organizations to better understand and improve their management of cybersecurity risk"
      - "csf 2.0 resource center"
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "catalog of security and privacy controls for information systems and organizations"
      - "controls are flexible and customizable"
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2027-01-01
    expect:
      - "zero trust assumes there is no implicit trust granted to assets or user accounts"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Calder Manufacturing's 400-control spreadsheet

Calder Manufacturing is preparing for a certification audit in ten weeks. The new chief information security officer asks for the control environment and receives a spreadsheet with 412 controls copied from a published catalog. Sixty percent of the rows have no owner, no risk reference, and no test result. The previous team counted the rows as progress. The auditor will ask a different question: which risks do these controls address, and what evidence shows that they work? The risk practitioner is asked to rebuild the selection and the evidence trail before the audit window opens.

:::

## Concepts, frameworks, and standards are different tools

A security concept is an idea about how protection works. Confidentiality, integrity, and availability are concepts. Least privilege, defense in depth, and separation of duties are concepts. They guide design, and they do not tell you which product to buy or which control to test.

A framework organizes the work. The NIST Cybersecurity Framework is described as a way for organizations to sharpen their grasp of cybersecurity risk and strengthen how they handle it. It gives a common structure for outcomes, profiles, and priorities. A framework is not a certification and it does not replace the organization's own risk decisions.

A standard states a requirement. A configuration baseline, a password rule, or an encryption profile is a standard. Standards are where concepts become testable. A control is the mechanism that implements the requirement: a configuration setting, a review, a log, a backup, a training module, or a physical barrier.

Calder's spreadsheet collapsed all four into one list. That is why the rows had no risk reference. A control copied from a catalog is a mechanism without a purpose. When the auditor asks why it exists, the only honest answer is that the catalog contained it.

## A framework organizes risk work; it does not certify the outcome

The NIST Cybersecurity Framework has a resource center for version 2.0 and is built around outcomes that an organization can map to its own risks. A team can use it to structure a program, compare current and target states, and brief a board. It does not tell the team that a particular control is sufficient for a particular system.

NIST SP 800-53 Rev. 5 is a collection of controls for security and privacy, written for information systems and the organizations that run them. The publication states that its controls can be adjusted and tailored, and that organizations apply them through a risk management process that covers the whole enterprise. That sentence is the key to using it well. The catalog supplies options. The organization supplies the risk context, the tailoring, and the evidence.

Tailoring means deciding which controls apply, which are inherited from a common provider, which are not applicable, and which need a compensating measure. Each decision needs a reason and an owner. A control that is marked not applicable without a reason is a finding, not a decision.

## Select controls from risk and control objectives

Control selection starts with a risk and a control objective. The control objective is a statement of the result the process should achieve. The risk describes what could happen without it. The control is the mechanism chosen to reach the objective at an acceptable cost.

A simple sequence keeps the logic visible:

1. State the risk in business terms, with the asset, threat, and impact.
2. Write the control objective as the desired outcome.
3. List candidate controls, including preventive, detective, and corrective options.
4. Choose the design that fits the risk and the operating environment.
5. Assign a control owner and record the evidence the owner will produce.
6. Decide how and when the control will be tested.

Preventive controls stop an event. Detective controls find it. Corrective controls reduce the effect after it occurs. A mature selection usually combines them. A payment change process might require callback verification (preventive), a review of change logs (detective), and a reversal procedure (corrective). One control rarely covers the whole risk.

Common controls deserve special attention. If a central identity service enforces authentication for ten applications, one control supports ten risks. Record the inheritance so that an assessor can see both the shared control and the local reliance on it.

## Worked example: rebuilding Calder's matrix

The risk team picks one business unit and rebuilds its control view from four risks. The table connects each risk to an objective, a control, and evidence. The control owner is named in the register for each row.

| Risk | Control objective | Selected control | Type | Evidence |
|---|---|---|---|---|
| Vendor remote access is not reviewed | Access is granted only to approved vendors for approved windows | Time-bound remote access with approval ticket | Preventive | Ticket sample and access log |
| Unauthorized production change | Changes reach production only after approval and testing | Change record with peer review and rollback plan | Preventive and detective | Change records and test results |
| Backup cannot be restored | Recovery meets the agreed objective | Quarterly restore test with measured time | Detective | Test report with elapsed time |
| Shared administrator account | Actions are attributable to a person | Named accounts with privileged session logging | Preventive and detective | Session logs and access review |

The table does more than list controls. It gives the auditor a path from risk to objective to mechanism to evidence. For the production-change row, the change record and test results let an assessor check whether approval and testing occurred.

The team then reviews the remaining rows. A row that cannot name a risk is either a legal or contractual requirement, which should be labeled as such, or it is clutter. Clutter is not harmless. It consumes owner attention, inflates the evidence request, and hides the controls that matter.

## Zero trust as a design concept for access controls

Zero trust is a useful example of a concept changing control selection. NIST SP 800-207 states that under zero trust, an asset or an account receives no automatic trust merely because of where it sits or who owns it. Access is decided per session, based on identity, device state, and the resource being reached.

For Calder, that concept turns a network control into an identity and logging problem. Instead of trusting every device on the plant network, the team asks which users and devices need which application, what proves that the request is legitimate, and what record is kept. A firewall rule may still exist, but it is no longer the only decision point.

The concept does not name a product. Two vendors can both claim to support zero trust and implement different levels of session control. The control selection should describe the outcome: per-session authorization, least privilege, device posture, and logging. Then the product decision follows the requirement, not the other way around.

## Evidence and operating effectiveness

A control exists on paper when it is documented. It is implemented when it is configured. It is operating effectively when it produces the expected result over a period of time. These three states are different, and auditors test the third.

Evidence should be produced by the control as a normal part of operation. A change ticket, a restore report, an access review, or a log extract is stronger than a narrative written for the audit. Sample selection and test results should show who tested, what was examined, and what was found.

Mappings between frameworks are useful for planning, but they are not proof of equivalence. NIST warns that a mapping or crosswalk rarely lines up exactly, and that judging the relationship can involve subjective calls. A team that treats a mapping table as a guarantee will overstate its coverage.

:::warning A control catalog is not a control environment

A spreadsheet with 412 controls proves that someone can copy a standard. It does not show that the controls address the organization's risks, that owners understand them, or that they operate. When an auditor asks for evidence, a row with no owner and no test result is a finding waiting for a date. Cut the list to controls tied to a risk and a control objective, assign an owner, and record how each one will be tested.

:::

:::exam-lens Using security frameworks, standards, and catalogs in order

Security concepts, frameworks, standards, catalogs, and controls each play a different role, and the work is to use them in the right order. A scenario may describe a team that adopts a catalog wholesale, a board that treats a framework as a certification, or an auditor who asks for evidence that a documented control operates. The decision is usually to start from risk and control objectives, tailor the control set, assign ownership, and define the evidence. Common confusions include treating a framework as a standard, treating a catalog as a checklist, treating a mapping as equivalence, treating a documented control as an operating control, and treating zero trust as a product rather than an access design principle.

:::

## Back to Calder's audit

Ten weeks later, Calder brings 90 controls to the audit instead of 412. Each one is tied to a risk, a control objective, an owner, and an evidence source. The other rows were either mapped to legal or contractual requirements or retired with a note. The auditor still finds gaps, including a restore test that was not repeated after a platform change.

The difference is that the gaps now have a shape. Each one names the risk, the control objective, the owner, and the evidence that is missing. The chief information security officer can fund the fix and track it. A catalog copy could not do that, because it never said what the organization was trying to protect.
