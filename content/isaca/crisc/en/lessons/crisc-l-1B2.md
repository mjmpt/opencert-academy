---
id: crisc-l-1B2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1B2]
title: "Lines of defense: who owns the risk, who challenges it, who audits it"
summary: "Describes how the lines of defense divide ownership, oversight, and independent assurance, and how to spot gaps and conflicts when roles blur in a real organization."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["lines of defense"]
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
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "risk executive function"
      - "authorizing official"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northbank Payments cannot find the owner of a patch

A critical patch for the payment gateway was released on a Friday and was still missing from two production nodes three weeks later. The application team says the platform team runs the servers. The platform team says the security team owns the patch policy. The security team says internal audit identified the gap last year. Internal audit says it only tests whether controls work. The chief risk officer is asked to brief the board after a near miss with a card network. She starts by drawing the three lines of defense and asking each group one question: what did you own, what did you check, and what did you assure?

:::

## Three lines, three different jobs

The lines of defense model separates three kinds of work that are easy to blur: operating the business and its controls, overseeing risk across the business, and giving independent assurance to the governing body. The lines are not a rank order. They are a division of responsibility, and the division matters because each line answers a different question.

| Line | Who sits there | Question it answers | Main output | What it must not do |
|---|---|---|---|---|
| First line | Business process owners, operations, application and platform teams | What risk do we take in running this process, and what controls do we operate? | Controls operating in the process, evidence, risk entries, incidents | Outsource accountability to risk or audit |
| Second line | Risk management, compliance, security policy, architecture | Is risk being identified and managed within the framework and appetite? | Frameworks, limits, aggregate reporting, challenge, guidance | Operate first-line controls and then claim independence |
| Third line | Internal audit | Does the control system work as designed and as described? | Independent assurance, findings, opinion to the board | Design or operate the controls it audits |

The governing body sits above all three. It sets appetite, appoints the risk and audit leadership, receives assurance, and holds the first line accountable for outcomes. A model that shows the board as a fourth line of management misses the point. The board is the owner of the governance system, not a participant in day-to-day control work.

## First line: the risk owner runs the process and owns the exposure

The first line is where the organization actually takes risk. A loan officer approves credit. A hospital unit admits patients. An application team deploys code. Each of those activities creates exposure, and the people who run the activity are best placed to manage it.

The ISACA glossary defines a risk owner as the individual the organization has given both the authority and the accountability to make risk-based decisions. A control owner is the person the enterprise has tasked with the authority and accountability to decide on controls. In a well-run first line these are often different people, and the difference is useful. The risk owner decides whether the process should continue at the current level of exposure. The control owner makes sure the control that keeps that exposure within limits is designed, operated, and evidenced.

Northbank's payment gateway shows the distinction. The head of payments is the risk owner for card transaction processing. The platform lead is the control owner for patching the servers that run the gateway. The application lead is the control owner for the deployment gate that should have blocked the unpatched release. None of them is a spectator. If the patch is missing, the first line has a control failure and the risk owner has an exposure to decide about.

First-line accountability cannot be delegated to a risk function or an auditor. A risk team can provide a framework, and an auditor can test the result, but neither can run the process. When a business leader says the risk team owns the risk, the model has already failed.

## Second line: frameworks, limits, and challenge

The second line provides oversight and specialist challenge. It builds the risk framework, translates appetite into thresholds, defines how risk is assessed, aggregates results, monitors indicators, and asks hard questions of the first line. Compliance performs a similar role for legal and regulatory obligations. Security architecture and policy functions often sit here as well.

The CRISC practitioner usually works in or alongside the second line. That placement explains the supporting tasks in the outline: helping stakeholders select appetite and tolerance thresholds, evaluating whether risk exceeds them, reviewing control assessment results, and reporting to stakeholders. The work is advisory and analytical. It does not transfer ownership of the risk.

NIST SP 800-39 calls for a single integrated program that spans the organization and manages information security risk. That program needs roles and responsibilities that reach across the organization. The second line is usually the part that makes the program consistent, but consistency is not the same as control. A second-line team that starts approving changes, operating access reviews, or running the vulnerability scanner has stepped into the first line. It can still be useful, but it can no longer give independent oversight of that work.

The practical test is simple. If the second line designs or operates a control, it should say so and arrange oversight for that control elsewhere. The common failure is silent: a risk team builds a control, monitors it, reports on it, and then certifies its own effectiveness.

## Third line: independent assurance

Internal audit is the third line. It provides independent assurance to the board and audit committee that risk management and controls are working. It tests design and operation, compares what the organization says with what it does, and reports findings without owning the response.

Independence has two parts. The auditor must not design or operate the control being tested, and the auditor must report to a level that is not the subject of the audit. That is why internal audit usually reports to the audit committee rather than to the chief financial officer or the chief information officer. NIST SP 800-37 describes a risk executive function and an authorizing official as part of its framework, and it establishes responsibility and accountability for controls across the organization. Those roles show the same principle: someone must be able to challenge the system from outside the team that built it.

Third-line assurance is not a substitute for second-line monitoring. An audit once a year cannot tell a bank whether its payment gateway is patched this week. The third line gives a periodic, independent opinion. The second line gives continuous oversight. The first line gives daily operation. All three are needed, and each produces different evidence.

## Worked example: who answers for the payment gateway patch

Northbank's chief risk officer reconstructs the failure with a table. The question is not only what happened, but which line was responsible for which part of the answer.

| Step | Line | Person or team | Evidence expected | What went wrong |
|---|---|---|---|---|
| Patch released and risk assessed | First line | Platform lead as control owner | Patch risk rating, maintenance window, rollback plan | Patch was rated routine and queued without a deadline |
| Patch applied to production | First line | Platform team | Change record, deployment log | Two nodes were excluded from the rollout group |
| Policy and exception process | Second line | Security policy and risk | Patching standard, exception register, overdue report | Standard allowed a 30-day window with no escalation at day 21 |
| Independent test | Third line | Internal audit | Sample test of patch compliance | Prior audit sampled a different system and missed the gateway |

The table changes the conversation. Nobody is asked to accept blame for a vague shared responsibility. Each line has a specific failure: the first line missed two nodes and rated the patch routine, the second line's standard had no early warning, and the third line's sample did not cover the payment gateway. The board can now ask for three different fixes, each owned by the right group.

The risk owner, the head of payments, still owns the residual exposure. She decides whether to suspend the two nodes, accept the risk for a short period, or require compensating controls such as enhanced monitoring. The second line advises on the decision and records it. Internal audit later tests whether the new rollout check works. That is the model operating as intended after the fact.

## Where the model breaks

Small organizations rarely have three full teams. The model still applies as a set of functions, but combining roles creates conflicts that need explicit management. A single risk manager who writes policy, operates security controls, and audits them has taken all three lines. The organization may have no choice at its size, but it should document the conflict and obtain independent review for the highest-risk areas.

Outsourced services complicate ownership. A cloud provider or managed service provider often operates first-line controls on the customer's behalf. The customer remains the risk owner, and the contract must provide the evidence and audit rights needed for second-line oversight and third-line assurance. Saying the vendor owns the risk is usually wrong unless the contract transfers the exposure in a way the organization has consciously accepted.

Another failure is treating the second line as a gatekeeper that signs off every change. When risk teams become approvers, business teams learn to route around them or to treat the approval as a formality. The second line's value is in standards, challenge, and aggregated visibility, not in becoming a bottleneck with no authority for outcomes.

The last failure is auditing the wrong thing. An internal audit function that reviews policies without testing transactions gives the board comfort and little assurance. The third line should test whether controls operate in practice, including the first line's evidence and the second line's oversight. If the board only hears about policy updates, the assurance is thin.

:::predict The second-line risk team builds a new access review process, runs the reviews each quarter, and reports a 98 percent completion rate to the board. What should change?

The risk team has moved into the first line for that control. It should transfer operation of the review to the business or platform owner, keep the standard and the oversight, and arrange independent testing of the review by internal audit. Otherwise the board is receiving a report from the same group that performed the work, with no independent check on whether the reviews were meaningful.

:::

:::exam-lens Distinguishing the three lines by the question they answer

Each line of defense answers a different question: operating the process and owning the exposure, overseeing risk and challenging the business, and providing independent assurance to the governing body. A scenario may describe a control failure where teams point at each other, or an organization that has combined roles in a way that removes independence. Your judgment should place accountability with the risk owner, keep the second line out of operating controls it oversees, and protect the third line from designing or running what it audits. Common confusions include treating the lines as a seniority ladder, assuming the risk function owns every risk, and accepting an audit finding as proof that the first line has fixed the control.

:::

## Back to Northbank's briefing

The chief risk officer brings the table and one page of decisions to the board. The first line will add a deployment gate that blocks releases to excluded nodes and will rate patches with a deadline. The second line will revise the standard to escalate patches still open at day 14 of the 30-day window and will report the overdue list monthly. Internal audit will add the payment gateway to its next sampling cycle.

The board now sees a working model instead of a dispute. Each group has a question it answers and evidence it produces. The near miss becomes a set of assignments rather than a search for someone to blame.
