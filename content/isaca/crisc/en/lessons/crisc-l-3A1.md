---
id: crisc-l-3A1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3A1]
title: "Choosing among risk response options"
summary: "Explains the four risk response options (accept, avoid, mitigate, share or transfer), how each changes likelihood or impact, and how owners record the choice and its residual risk."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk response options"]
  - url: https://csrc.nist.gov/glossary/term/risk_response
    title: "NIST Glossary: risk response"
    checked: 2027-01-01
    expect: ["accepting, avoiding, mitigating, sharing, or transferring risk"]
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk mitigation the management of risk through the use of countermeasures and controls"
      - "residual risk the remaining risk after management has implemented a risk response"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A pharmacy system loses its vendor patch stream

A regional hospital group runs its inpatient pharmacy on a dispensing application whose vendor will stop issuing patches in eight weeks. The clinical team says the application is essential until a replacement goes live next year. The security team estimates that an unpatched internet-facing component would give an attacker a moderate chance of reaching patient records. The risk register entry has a high score, no response recorded, and a review date that has passed twice. The chief information security officer asks the risk practitioner to bring a decision to the risk committee, not another score.

:::

## The four options on the table

A risk response is the action an organization chooses to bring a risk inside its appetite. NIST describes risk response as accepting, avoiding, mitigating, sharing, or transferring risk. ISACA uses the same family of choices: avoidance, acceptance, mitigation, and sharing or transfer. The labels are short, and that is where much of the confusion starts. Two teams can both write "mitigate" in the register while proposing very different work with very different costs.

Start by naming the option precisely. Acceptance means the organization chooses to live with the risk as it stands, with the decision made by someone who has the authority and the budget to absorb the loss. Avoidance removes the activity or asset that creates the risk. Mitigation adds controls that lower the likelihood or the impact. Sharing or transfer moves part of the financial consequence to another party, usually through insurance or a contract. Transfer is not a synonym for fixing the problem, and acceptance is not a synonym for doing nothing.

The outline also puts risk response options beside risk and control ownership. That pairing matters. An option is only real when a named owner has accepted the work, the cost, and the remaining risk. A response plan without an owner is a suggestion in a document.

## What each option actually changes

Each option acts on a different part of the risk equation. Likelihood falls when a control blocks a path an attacker or an error would use. Impact falls when a control limits how much data, time, or money is lost. Avoidance removes the path entirely by stopping the activity. Transfer changes who pays after the event; it rarely changes the chance that the event happens.

| Option | What it changes | Typical evidence | Frequent mistake |
|---|---|---|---|
| Avoid | Removes the activity, asset, or connection | Retirement record, disabled service, cancelled project | Calling a pause an avoidance when the risk returns next quarter |
| Mitigate | Lowers likelihood or impact through controls | Control description, test result, implementation date | Treating a plan on paper as an implemented control |
| Share or transfer | Moves part of the financial consequence | Insurance policy, contract clause, service agreement | Assuming the contract also transfers accountability |
| Accept | Records an informed choice to bear the risk | Signed acceptance, amount, authority, review date | Recording acceptance because no one had time to act |

Read the last column as a set of tests. If a response does not produce evidence in the third column, it has not been executed. The risk register may show a decision, but the decision has not changed the organization's exposure.

## A worked example: the end-of-support payroll server

A payroll team runs an application on a server that loses vendor support in 60 days. The application holds bank account details for 4,200 staff. The team lists four candidate responses and prices them.

1. Replace the server operating system and keep the application. Cost is 90 days of engineering effort, so it would finish about a month after support ends even if work starts now; the vendor confirms the application runs on the newer platform.
2. Isolate the server on a management segment with no internet access and restrict logins to a jump host. Cost is two weeks of network work plus ongoing monitoring.
3. Move payroll processing to a managed service provider that accepts the platform risk in its contract. Cost is a 22 percent increase in annual fees.
4. Accept the risk for the 60 days until the replacement project delivers, with daily backups and a manual payroll fallback.

The team compares the options on three questions: does the option change likelihood or impact, what does it cost, and what residual risk remains. Option 2 lowers likelihood but leaves the unpatched code in place, so the residual risk is lower, not zero. Option 3 transfers some contractual liability, yet the hospital still needs to verify the provider's controls and keep its own data-quality checks. Option 1 removes the unsupported platform, but it lands after the support date even if work starts now. Option 4 is an acceptance with a date, a compensating backup, and a fallback process. That is a legitimate option only if the risk owner signs it and the committee accepts the exposure for a defined window.

A simple expected-loss comparison can help a committee see the trade-off. If the annualized loss exposure is estimated at 180,000 and the mitigation costs 60,000 with an expected residual exposure of 50,000, the mitigation looks attractive on cost alone. The numbers are estimates, not facts, so record the assumptions beside them. The decision is still a judgment about appetite, service continuity, and the credibility of the estimates.

## Who has authority to choose

The person who owns the risk holds the authority and accountability for the decision. A control owner can implement a control, and a project manager can schedule the work, but neither can accept a risk on behalf of the organization unless that authority has been assigned. This is why a response register should show three names: the risk owner who decides, the control owner who executes, and the approver who confirms acceptance when the remaining risk stays above tolerance.

For the payroll server, the payroll operations director owns the service and the data. The infrastructure manager owns the isolation control. The risk committee reviews the acceptance because the exposure crosses a threshold set by senior management. If the committee later learns that the isolation was never tested, the issue is not that the option was wrong. The issue is that execution was not verified.

## Recording the choice in the risk register

A useful register entry answers six questions without a meeting. What is the risk? Which option was chosen? Who owns the decision and the work? What is the target date? What is the expected residual risk? When will the owner review it again?

Write the option as an action, not a label. "Mitigate" tells a reader nothing. "Isolate the server on the management segment and restrict logins to the jump host by 15 March" tells the reader what will change and when. Add the evidence that will prove it, such as a firewall rule review or a jump-host log sample. Add the fallback if the date slips. The register is a decision record, so a future reviewer should be able to see what was known at the time.

ISACA's glossary describes risk response as a combination of avoidance, acceptance, sharing or transfer, and mitigation chosen so that residual risk falls within appetite limits, subject to the budget available. The word combination is deliberate. Real responses often mix options: isolate the server now, buy cyber insurance for the remaining exposure, and schedule the platform replacement. Record each part with its own owner and date.

## Residual risk and the next review

Residual risk is what remains after the response has been implemented. It is not the score someone hoped for when the project was approved. For the payroll server, the isolation control reduces likelihood, but the unpatched application still has vulnerabilities that a determined insider or a compromised administrator could exploit. The residual score should reflect that path. If the organization's tolerance for payroll data loss is lower than the residual score, acceptance is not available at that level. The committee must choose a stronger option, set a shorter acceptance window, or change the service design.

Review dates are part of the response. An acceptance that expires in 60 days needs a calendar entry, a named reviewer, and a trigger for what happens if the replacement slips. A mitigation needs a verification date, because a control that was installed is not the same as a control that works. Build the review into the register rather than relying on memory.

:::predict The risk committee accepts an unpatched payroll server for 60 days and records the decision. In week three the replacement project slips by two quarters. The server remains isolated. What should the risk practitioner do?

Bring the acceptance back to the risk owner and the committee before the 60-day window ends. The conditions that supported the decision have changed: the exposure now lasts far longer than the accepted period, and the replacement date that justified the acceptance is no longer credible. The practitioner should present the current residual risk, the cost of the original platform replacement, and any interim option. Extending an acceptance is a new decision, not an administrative edit to the old one.

:::

:::exam-lens Choosing a response option and justifying the choice

A risk response option has to be chosen and justified in a concrete situation, and the options have to be told apart by what each one changes. A scenario may describe a risk owner who wants to accept exposure without authority, a contract that is mistaken for a full transfer, or a mitigation plan that has no evidence of execution. Separate the option from the label: ask what changes, who decides, and what residual risk remains. Common confusions include treating acceptance as the absence of action, treating transfer as removal of accountability, and treating avoidance as a temporary pause. Another trap is choosing a response without checking whether the remaining risk sits inside the stated appetite and tolerance.

:::

:::warning Acceptance needs a signature and a date

An acceptance recorded in a register without the risk owner's name, the amount or level accepted, and an expiry date is not a decision. It is a gap in the record that looks like a control. Before you close a response as accepted, check that the person who signed has the authority to bear the loss, that the acceptance covers a defined period, and that a review is scheduled. If any of the three is missing, keep the item open.

:::

## Back to the pharmacy queue

The practitioner brings four options to the risk committee with costs, residual estimates, and owners. The committee chooses isolation now, approves a funded platform replacement for the next quarter, and signs a 60-day acceptance for the remaining exposure. The register shows the decision, the control owner, the acceptance date, and the review date. The score did not disappear. The organization now knows which part of the risk it chose to carry, for how long, and who answers if the choice fails.
