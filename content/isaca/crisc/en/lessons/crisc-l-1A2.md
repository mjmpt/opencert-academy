---
id: crisc-l-1A2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1A2]
title: "Who decides, who owns, and who tests: roles in risk and control"
summary: "Separates the decision rights of risk owners, control owners, operators, assessors, and senior risk roles, and shows how to assign and validate accountability when teams share work."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["organizational structure, roles, and responsibilities"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "disciplined, structured, and flexible process for managing security and privacy risk"
      - "risk executive function"
      - "authorizing official"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk owner the person in whom the organization has invested the authority and accountability for making risk-based decisions"
      - "control owner a person to whom the enterprise has assigned the authority and accountability for making control-related decisions"
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "NIST SP 800-39, Managing Information Security Risk"
    checked: 2027-01-01
    expect:
      - "integrated, organization-wide program for managing information security risk"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Health's backup ownership gap

A regional hospital group, Meridian Health, consolidates its IT operations into a shared services unit. The service catalog says the shared services team runs backups for the patient records system. The application team says it owns the recovery schedule because only it knows which files are critical. After a failed restore test in a change window, an audit finding asks who is accountable for the backup control. Two directors point at each other, and the finding remains open because no one can sign the remediation. The chief risk officer asks for a decision rights map before the next audit committee.

:::

## Structure follows decision rights, not org charts

An organization chart shows reporting lines. It does not show who may accept a risk, who must implement a control, or who can close a finding. Those are decision rights, and they are what the risk program depends on.

When decision rights are unclear, work still happens, but accountability attaches after the fact. The backup runs because someone schedules it. The restore fails because no one tested it. The finding stays open because the person with the knowledge has no authority to change the schedule and the person with the authority has no time to learn the system.

The fix is not another meeting. It is a short, written assignment for each risk and each control: one name with the authority to decide, one name with the duty to operate, and one route for escalation when the decision is outside their authority.

## Four roles that are easy to blur

Most confusion comes from using four words as if they meant the same thing. They do not.

| Role | Decision it owns | What it produces | Typical confusion |
|---|---|---|---|
| Risk owner | Whether to accept, treat, or escalate a risk | A risk decision and any treatment plan | Confused with the person who feels the impact |
| Control owner | How the control is designed, operated, and maintained | A control description and evidence of operation | Confused with the person who performs the task daily |
| Control operator | Executing the control step as designed | Records, logs, approvals | Asked to certify effectiveness |
| Assessor or auditor | Whether the control is designed and operating effectively | An assessment result and finding | Asked to design the fix |

A risk owner holds the authority and accountability for risk-based decisions, and in the ISACA glossary also owns the loss if the scenario occurs. A control owner holds authority and accountability for control decisions and is responsible for ensuring the control is implemented and operating effectively. These are different accountabilities, and one person can hold both for a small system, provided the assessment of that control is independent.

## A worked example: a failed backup control at Meridian

Meridian's audit finding gives you a concrete way to see the roles. Work through the sequence.

1. The assessor tests a restore from the previous night and finds the database backup is incomplete. The finding states that the control did not operate as designed.
2. The control owner, the shared services backup lead, decides how to repair the schedule and adds a verification step after each job.
3. The control operator, a platform engineer, runs the repaired job and keeps the output logs.
4. The risk owner, the director accountable for the patient records service, decides whether the exposure during the gap is acceptable, requests a compensating control if not, and accepts the residual risk in writing.
5. The assessor retests the control and closes the finding only when evidence shows the repair holds.

Notice that the assessor does not design the repair and the operator does not close the finding. If the same person did all five steps, the finding might close faster, but the evidence would be weaker and the next audit would ask the same question.

## The risk executive function and the authorizing official

NIST SP 800-37 lays out a disciplined, structured, and flexible way to handle security and privacy risk. Two roles in that framework are useful vocabulary even in organizations that do not follow the framework.

The risk executive function looks across the portfolio. It helps set risk tolerance, resolves conflicts between system owners, and gives senior leaders a coherent view. It does not approve every system; it makes the aggregate picture visible.

The authorizing official accepts the risk of operating a system on behalf of the organization. In a federal context that is a formal authorization decision. In a commercial setting the equivalent is the executive who signs the go-live approval and owns the residual risk statement.

When a program lacks either function, two failures repeat. System teams make local risk decisions that add up to an unacceptable portfolio exposure, and no one can say who accepted the risk of a system that is already live.

## Assigning and validating ownership

The CRISC supporting task asks the practitioner to make accountability real: assign the right level of ownership for each risk and control, then validate that the assignment holds. Both verbs matter. Assigning is a management act. Validating is the check that the assignment is real.

A practical assignment record has six fields: the risk or control, the owner, the authority the owner has (budget, schedule, or policy exception), the evidence the owner will see, the escalation route, and the review date. If the owner cannot name the budget or the exception route, the assignment is a label, not an authority.

Validation is a conversation, not a signature. Ask the owner to explain the risk in their own words and to describe what they would do if the likelihood doubled. An owner who cannot answer has been given a form, not a decision.

## What a RACI does not fix

A responsibility matrix is a useful artifact, but it does not solve structural problems by itself.

- A committee as risk owner diffuses accountability. Committees can advise; a single name should still decide.
- An owner without budget or schedule authority will escalate everything or quietly accept everything.
- A shared service that operates a control for another business unit needs a written service level and an evidence trail, or the business unit cannot rely on it.
- An assessor who reports to the control owner has a conflict of interest that weakens the finding.

Check these four points whenever a reorganization changes who does the work. Most ownership gaps appear at the seams between teams, not inside them.

:::warning Shared does not mean owned

When a control description lists two departments as jointly responsible, the practical result is that each waits for the other. Write one accountable name in the record and let the second department appear as a contributor or an operator. If the work genuinely splits, split the control into two controls with separate owners and separate evidence.

:::

:::exam-lens Matching risk and control duties to the right role

Four roles sit at the center of this objective: the person who decides on the risk, the person who decides on the control, the person who performs the control, and the person who assesses it. A scenario may give you a finding, a reorg, or an escalation and ask what should happen next. The decision usually turns on authority and evidence: the risk owner accepts the risk, the control owner designs and maintains the control, the operator produces records, and the assessor tests. Common confusions include giving the auditor responsibility for the fix, letting a steering committee hold the accountability that belongs to one owner, and assuming that an owner who knows the system also has the authority to change it. If an option describes the right task for the wrong role, it is not the best answer.

:::

## Back to Meridian's finding

The chief risk officer gets a one-page map before the audit committee. The patient records director is the risk owner for the exposure. The shared services backup lead is the control owner for the backup and restore control, with a documented service level to the application team. The platform engineer is named as operator, and the internal audit team retains the assessor role.

The finding closes two weeks later with a retest, not a promise. The map also settles a smaller question that had been open for a year: who pays for a second backup copy. The risk owner does, because the control owner presented the cost against the exposure. Structure did not remove the disagreement, but it gave the disagreement a place to end.
