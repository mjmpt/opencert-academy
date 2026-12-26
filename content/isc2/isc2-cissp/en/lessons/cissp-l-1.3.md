---
id: cissp-l-1.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.3]
lang: en
title: "Security governance: alignment, roles, due care and due diligence, frameworks"
summary: "How security governance ties to business goals, who is accountable, the difference between due care and due diligence, and where control frameworks fit."
origin: ai-draft
sources:
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-23
    expect: ["cybersecurity framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "SP 800-39, Managing Information Security Risk (NIST)"
    checked: 2026-11-23
    expect: ["managing information security risk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mid-sized logistics company is bought by a larger group. The new owners ask for a one-page statement of who is accountable for security, how the program ties to business goals, and which framework the company follows. The existing arrangement is informal: the IT manager owns "security", nobody reports to the board, budgets are set once a year with no link to risk, and three business units run different tools. The new security manager has 90 days to propose a governance structure that the board can understand, fund and audit.
:::

## What you need to know

### Governance versus management

Governance sets direction and checks that it is followed. Management carries out the direction. The board and senior executives govern: they set objectives, risk appetite and accountability, and they receive assurance. Security managers run the program inside those limits. A common memory aid: governance asks "are we doing the right things", management asks "are we doing things right".

### Aligning security with the business

Security exists to support the mission, not to maximize security. That means:

- Objectives come from strategy. A hospital targets patient safety and privacy. A retailer targets payment trust and uptime.
- Security strategy is documented, approved by senior leadership and reviewed on a schedule.
- Budgets and priorities follow risk and business value, with an explicit statement of risk appetite and tolerance from leadership.
- Metrics speak the language of the business, such as hours of avoided downtime and audit findings closed, not only counts of blocked packets.

Strategic, tactical and operational plans nest. Strategic plans cover three to five years, tactical plans cover projects within a year or two, and operational plans cover daily routines.

### Roles and responsibilities

| Role | Core responsibility |
|---|---|
| Board of directors | Oversight, approves risk appetite, receives assurance |
| Executive management (CEO, CFO) | Ultimate accountability, funds the program, owns enterprise risk |
| CISO or equivalent | Leads the security program, advises leadership, reports on risk |
| Steering committee | Cross-functional group that prioritizes and resolves conflicts |
| Data or asset owner | Decides classification and access rules for their information |
| Custodian | Implements and operates controls day to day |
| Users | Follow policy and report issues |
| Internal audit | Independent assurance on controls and governance |

Accountability stays with senior management even when tasks are delegated. Responsibility can be delegated, accountability cannot.

### Due care and due diligence

These two terms appear often on the exam.

- **Due diligence** is investigating and understanding the risks before acting: researching a supplier, assessing a system, reviewing the threat picture.
- **Due care** is acting on that knowledge in a reasonable and prudent way: applying the patches, enforcing the policy, training people.

A short version: due diligence is the thinking and due care is the doing. Failing at either can be negligence. The "prudent person" standard asks what a reasonable professional in the same role would have done in the same situation.

### Frameworks and standards

Frameworks give structure so you do not invent a program from nothing. They differ in purpose.

| Framework or standard | Used for |
|---|---|
| ISO/IEC 27001 and 27002 | Information security management system and control catalogue; supports certification |
| NIST Cybersecurity Framework 2.0 | Outcome-based functions (Govern, Identify, Protect, Detect, Respond, Recover) to organize and communicate a program |
| NIST SP 800-53 | Detailed control catalogue, widely used in US government |
| COBIT | IT governance and management objectives |
| ITIL | IT service management practices |
| CIS Critical Security Controls | Prioritized practical safeguards |

Pick one as a primary frame and map others to it. Organizations tailor controls to their own context rather than adopting every item.

### Decision-making structures and oversight

Policy sets the rules. A steering committee decides conflicts. Escalation paths are written down. Regular reports to the board cover risk posture, incidents, audit findings and program progress. Independent audits check that the declared structure matches reality.

## How it works in practice

### The 90-day plan for the logistics group

1. **Days 1 to 15: understand.** Interview executives, list assets and business processes, collect current policies, past incidents and audit reports, and identify obligations such as customer contracts and data protection law.
2. **Days 15 to 30: choose a frame.** Select ISO/IEC 27001 for the management system and use the NIST CSF Govern, Identify, Protect, Detect, Respond and Recover functions as the reporting language. Record the reasoning.
3. **Days 30 to 60: draft governance.** Write a security charter that names the CISO, defines a steering committee, assigns data owners per business unit, states the risk appetite for approval, and sets reporting lines to the board risk committee.
4. **Days 60 to 90: operate.** Publish the policy set, run the first steering meeting, start a risk register, and agree three metrics.

A governance summary for the board can fit in a table.

| Item | Decision |
|---|---|
| Accountable executive | CEO, delegated to COO for operations |
| Program owner | CISO, reports quarterly to the board risk committee |
| Steering committee | CISO, CIO, COO, CFO, legal, HR, unit heads |
| Primary framework | ISO/IEC 27001 with NIST CSF 2.0 reporting |
| Review cycle | Policies yearly, strategy every three years, risk register quarterly |
| Metrics | Mean time to patch critical flaws, percent of staff trained, audit findings open past due |

### Showing due care in an incident review

After a breach caused by an unpatched server, regulators ask: did the company exercise due diligence and due care? The evidence: a vulnerability scan (diligence) found the flaw 40 days earlier, the ticket was open, and nobody applied the patch (no care). A governance fix is a rule that critical flaws have a defined deadline, an owner and an escalation if missed.

:::predict Evidence: after an acquisition, business units use different security tools, budgets have no link to risk, and no security report reaches the board. Who should set direction and what should the security manager present?
The board and senior executives should set objectives, risk appetite, and accountability. The security manager should propose a program aligned to business goals, assign operational responsibilities, and report meaningful risk and assurance measures for leadership oversight. A framework can organize the work, but selecting one does not itself establish governance. The manager should show how priorities address the logistics mission, where decisions belong, and how leaders will know whether agreed controls are working. That gives the board a basis to fund and review the program without shifting its governance responsibility to the IT team.
:::

:::warning Common pitfalls
- **Placing security under IT only.** The program needs authority and visibility across business units, and often a reporting line to a risk or audit function that is independent of operations.
- **Confusing accountability with responsibility.** The CISO may run the program, but the executive team stays accountable.
- **Writing strategy without business input.** A strategy that ignores revenue goals will not get funding.
- **Mixing up due care and due diligence.** One is research, the other is action.
- **Adopting a framework wholesale.** Tailor controls to risk and context and document the reasons for exclusions.
- **Measuring only technical activity.** Boards want risk and outcome measures.
:::

:::exam-lens Exam focus
- Choose the answer that ties security to business objectives and puts accountability with senior management.
- Distinguish due care from due diligence and recognize the prudent person standard.
- Match roles (owner, custodian, steering committee, auditor) to their duties.
- Know what the major frameworks are for, and that frameworks are tailored, not copied.
- Recognize that governance sets direction, oversight and appetite, while management implements.
:::

## Summary

- Governance directs and oversees; management executes within the approved appetite.
- Security strategy follows business strategy and nests into tactical and operational plans.
- Senior management stays accountable even when responsibilities are delegated.
- Due diligence is investigating risk, due care is acting prudently on what you learned.
- Frameworks such as ISO/IEC 27001, NIST CSF 2.0 and CIS Controls provide structure and need tailoring.
- Steering committees, written escalation paths and independent audit make governance real.
