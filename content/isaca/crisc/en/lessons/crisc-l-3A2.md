---
id: crisc-l-3A2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3A2]
title: "Assigning risk and control ownership that holds"
summary: "Separates the risk owner from the control owner, shows how to assign and validate both roles, and explains how ownership records support risk decisions and control assurance."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect:
      - "risk and control ownership"
      - "establish accountability by assigning and validating appropriate levels of risk and control ownership"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk owner the person in whom the organization has invested the authority and accountability for making risk-based decisions"
      - "control owner a person to whom the enterprise has assigned the authority and accountability for making control-related decisions"
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "risk executive function"
      - "authorizing official"
  - url: https://csrc.nist.gov/pubs/ir/8286/r1/final
    title: "NIST IR 8286, Integrating Cybersecurity and Enterprise Risk Management (ERM)"
    checked: 2027-01-01
    expect:
      - "use of risk registers to set out cybersecurity risk"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A payment gateway with two owners and no agreement

A mid-sized insurer launches a new payment gateway. The project manager lists the infrastructure team as the owner of "security risks" in the launch checklist. The risk register names the head of claims as owner of the payment fraud risk, but she has never seen the entry. The gateway's web application firewall is owned by a network engineer who inherited it from a contractor. During a review, an auditor asks who accepted the residual risk of card-not-present fraud and who can show that the firewall rules are tested. No one in the room can answer both questions with the same name.

:::

## Two roles that are easy to blur

Risk and control ownership are two different jobs, and organizations that merge them lose the ability to see who decided what. The risk owner is the person the organization has invested with the authority and accountability for making risk-based decisions, including the loss if the risk is realized. The control owner is the person assigned the authority and accountability for control-related decisions, including whether the control is implemented and keeps working. One person can hold both roles for a small area, but the roles are still separate duties with separate evidence.

The distinction matters most when something goes wrong. If a payment fraud loss occurs, the risk owner answers for the decision to accept or treat the fraud exposure. The control owner answers for whether the transaction monitoring rules were configured, tuned, and tested. An investigation that asks only one of those questions will miss half the story.

The CRISC outline places risk and control ownership under risk response, beside vendor risk and issues management. That position is deliberate. Ownership is how a response becomes real. A committee can approve a treatment plan, but until a named person accepts the risk and another accepts the control work, the plan has no owner in the operating model.

## What a risk owner decides

A risk owner decides what level of risk the business process can carry within the appetite and tolerance set by senior management. That includes proposing a response, funding it, accepting a residual level when authorized, and bringing the decision back when conditions change. The role belongs close to the business outcome, not automatically to the technology team. The head of claims owns payment fraud because she owns the claims process and the customer promise. The infrastructure team may own the systems that process payments, but it does not own the business loss from a fraudulent claim.

A risk owner needs three things to do the job: authority to change or stop the activity, access to the budget that the response requires, and a clear view of the exposure in business terms. If one of the three is missing, the assignment is incomplete. A common failure is to name a manager as risk owner while the budget and the service design sit with another division. The manager then becomes a recorder of risk rather than a decision maker.

## What a control owner delivers

A control owner is accountable for the control's design, operation, and evidence. That means the control owner can answer four questions without asking someone else: what the control is meant to achieve, how it is configured, who operates it, and how its effectiveness is tested. For the payment gateway, the network engineer who owns the firewall should be able to show the rule set, the change history, the alert review process, and the latest test evidence. If the firewall is managed by a contractor, the contract needs to name the internal control owner who remains accountable for the service.

Control ownership follows the control, not the org chart. A control that runs inside a cloud platform may be owned by the platform team even when the application team owns the risk. A manual approval step may be owned by the business operations manager who performs it. The key test is whether the named person can change the control's configuration, schedule its testing, and sign its evidence.

## A worked example: mapping a risk to its controls

The insurer's payment fraud risk has one risk owner and several control owners. The table shows how the register separates them.

| Element | Owner | Decision or deliverable | Evidence |
|---|---|---|---|
| Card-not-present fraud exposure | Head of Claims Operations | Accept residual fraud loss, fund monitoring, set review date | Signed risk decision and loss threshold |
| Web application firewall | Network Security Lead | Rule design, tuning, block policy | Rule review and alert sample |
| Transaction monitoring rules | Fraud Analytics Manager | Rule thresholds, case triage, tuning | Monthly threshold review and case log |
| Payment tokenization | Platform Engineering Manager | Token vault configuration and key rotation | Configuration export and rotation record |
| Quarterly control test | Internal Control Team | Independent test of rule operation | Test report and exceptions |

The table makes two points visible. First, the risk owner is not the person who runs every control. Second, each control has a person who can produce evidence. When the auditor asks who accepted the fraud risk and who can prove the firewall is tested, the answer comes from two rows, not one.

## Assigning ownership across business and technology

Assignment is not a name in a spreadsheet. It is a conversation that ends with an explicit acceptance. Use a short sequence.

1. Define the risk or control in plain language and state the business process it affects.
2. Identify the person who can decide to change, stop, or fund work on that process.
3. Confirm the person has the authority, budget, and access the role requires.
4. Ask the person to confirm acceptance in writing, including the date and the scope.
5. Record the owner, the delegate if any, and the review trigger in the risk register.
6. Validate the assignment by asking the owner to describe the exposure, the response, and the evidence without notes.
7. Repeat the validation when the process, system, or organization changes.

Step 6 is where many programs stop short. A name on a report proves that someone was listed. A short walkthrough proves that the owner understands the risk and can act. NIST IR 8286 describes the use of risk registers to set out cybersecurity risk and roll that information into enterprise risk management. That roll-up only works if the register's owners are real decision makers; otherwise the enterprise receives names without accountability.

## Governance roles around the owners

Owners do not work alone. NIST SP 800-37 describes a risk executive function that provides a strategic view across the organization, and an authorizing official who accepts risk on behalf of the organization for a system. These roles set the boundaries in which operational risk and control owners work. They do not replace the business owner of a process. They provide escalation, consistency, and a second look when a residual risk crosses a threshold.

A practical governance model has three layers. Business and process owners hold the risk decisions and the control work. A risk function sets the method, aggregates the register, and challenges the ratings. An executive or committee sets appetite, approves acceptances above a threshold, and resolves conflicts between objectives. When an auditor finds an owner who has no authority, the fix is usually at the governance layer: clarify the delegation or move the risk to the person who can actually decide.

:::predict A control owner retires and the firewall rules continue to work for six months. No new owner is named. Is the control still owned?

No. The control continues to operate, but ownership has lapsed. No one is accountable for tuning, testing, or responding to a change in traffic patterns, and no one can sign the evidence for the next assessment. The gap may stay invisible while nothing changes. It becomes visible during an incident or an audit, when the organization cannot show who decided to keep the rule set or who reviewed the alerts. Name a new owner and validate the handover before the next reporting cycle.

:::

:::exam-lens Assigning risk ownership separately from control ownership

Assigning and validating risk and control ownership means testing whether each named person has the authority and the evidence the role requires. A question may describe a risk register with an owner who has no authority, a control with no named operator, or an auditor asking for two different accountabilities. Separate the person who decides the risk from the person who runs the control, and separate both from the committee or executive who approves a threshold. Common confusions include assuming the technology team owns every technology risk, treating a control owner as the risk owner, and treating a signature on an assignment memo as validation. Validation means the owner can explain the exposure and produce the evidence.

:::

:::warning Ownership without authority is a reporting exercise

If the named risk owner cannot stop the activity, move the budget, or change the service, the register will show a name and nothing will change. Look for the warning signs: owners who forward every question to a project manager, acceptances signed by people who cannot approve spending, and controls with no one who can change their configuration. Fix the delegation before you spend another cycle improving the register's format.

:::

## Back to the insurer's launch review

The insurer rewrites the ownership records before launch. The head of claims accepts the fraud risk in writing and sets a review date. The network security lead takes the firewall, confirms the contractor handover, and schedules a rule review. The fraud analytics manager owns the monitoring rules, and the internal control team schedules an independent test. The auditor's two questions now have two clear answers, and the risk committee can see which decisions belong to which person.
