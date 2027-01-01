---
id: crisc-l-3C6
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3C6]
title: "Emerging risks: watching weak signals before they reach the register"
summary: "Shows how to identify, monitor, and report emerging risks such as new AI uses, zero trust shifts, and cloud adoption, with indicators, triggers, and honest uncertainty."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect:
      - "monitoring and reporting of emerging risks"
      - "evaluate emerging technologies and changes to the environment for threats, vulnerabilities, and opportunities"
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "NIST AI Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "voluntary artificial intelligence risk management framework (ai rmf 1.0, or framework 1.0)"
      - "manage risks associated with"
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2027-01-01
    expect:
      - "zero trust (zt) is the term for an evolving set of cybersecurity paradigms that move defenses from static, network-based perimeters to focus on users, assets, and resources"
      - "zero trust assumes there is no implicit trust granted to assets or user accounts"
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145, The NIST Definition of Cloud Computing"
    checked: 2027-01-01
    expect:
      - "cloud computing is a model for enabling ubiquitous, convenient, on-demand network access to a shared pool of configurable computing resources"
      - "five essential characteristics, three service models, and four deployment models"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Crestview Bank's board question about AI

Crestview Bank's board asks the chief risk officer what the bank is doing about staff using public generative AI tools to draft customer letters. The risk register has no entry because no incident has occurred and no policy covers the tools. The bank is also moving its contact center to a cloud service and testing a zero trust access model for remote staff. The board wants a view of these changes by the next meeting, including what the bank is watching and what would cause it to act.

:::

## An emerging risk has no loss history yet

A mature risk has evidence: incident counts, loss data, test results, and a trend. An emerging risk has a signal and uncertainty. The change may be a new technology, attacker behavior, regulation, vendor dependency, or business model. The organization cannot yet estimate frequency from experience.

That does not make the risk unmanaged. It makes it a different kind of report. The risk team must describe what is changing, why it matters, what it is watching, and what would move the item into the register with an owner, score, and response.

The outline asks practitioners to evaluate emerging technologies and changes to the environment for threats, vulnerabilities, and opportunities. Notice the last word: an emerging technology is not only a threat. It can also reduce exposure or create a business advantage.

## How an emerging risk enters the view

Build the routine from four feeds:

1. Technology intake: new tools, pilots, cloud services, and AI use requested by business units.
2. Threat and vulnerability sources: vendor advisories, regulator warnings, industry sharing groups, and incident reports from peers.
3. Architecture and change records: new integration patterns, remote access models, and data flows.
4. Legal and contractual changes: new obligations, audit rights, and supplier terms.

NIST SP 800-145 defines cloud computing as on-demand network access to a shared pool of configurable computing resources, built from five essential characteristics, three service models, and four deployment models. That definition forces a watch list entry to name the service and deployment model in use, so a generic cloud risk entry cannot be monitored.

The same discipline applies to AI. NIST published the AI Risk Management Framework 1.0 as voluntary guidelines to help organizations manage risks associated with AI systems. A watch list entry can cite it for questions to ask, while the organization names its own owner, use case, and trigger.

## Separating signal from noise

A watch list that grows without limit becomes a second register with none of the discipline. Keep it small and make entry criteria explicit. An item earns a place when it meets three tests:

- It connects to a business objective, service, or regulatory obligation.
- There is a plausible path to impact, even if the probability is unknown.
- Someone can watch a named indicator and recognize a change.

Give each entry a review date and an exit. An item leaves the watch list when it becomes a registered risk, is closed because the change did not materialize, or is merged into an existing risk.

## Monitoring tools for new technology

Emerging risk monitoring borrows techniques from control monitoring but changes the question: is the environment moving in a direction that changes exposure?

| Technique | What it watches | Example for an AI pilot |
|---|---|---|
| Use case inventory | Where the technology is actually used | Staff tools approved and unapproved by department |
| Pilot review | Design, data flows, and failure modes before scale | Test of a document drafting tool with customer data |
| Leading indicator | Early movement in exposure or behavior | Share of staff uploading customer text to external tools |
| Threat and vendor watch | New attacks, advisories, and terms | Vendor notice of model change or data retention update |
| Tabletop exercise | Whether response and ownership work | Scenario of a wrong AI-generated letter sent to a customer |

NIST SP 800-207 describes zero trust as an evolving set of cybersecurity paradigms that move defenses from static, network-based perimeters to focus on users, assets, and resources. It assumes there is no implicit trust granted to assets or user accounts. A zero trust program moves access decisions from firewall rules into identity policy, so monitoring has to follow the control.

## Reporting uncertainty without hiding it

An emerging risk report that presents a single red score invites two mistakes. The board treats a guess as a measurement, or the risk team waits for enough data, which is usually after the impact has arrived.

Report four things for each item: the signal, the plausible outcome, the indicator being watched, and the trigger that changes the response. Add a confidence level in plain words and state the assumption that would change the view.

The report asks for a decision even when the decision is to keep watching: approve the watch list, assign an owner, or fund a control review.

## Worked example: Crestview's watch list

Crestview's risk team builds a watch list in five steps.

1. Inventory the changes underway: AI tool use, the cloud contact center migration, and the zero trust pilot.
2. Write one entry per use case, not per technology. The AI entry names the departments and data involved.
3. Name an indicator that can be collected now. For AI, use monthly network logs and expense reports; for cloud, a residency checklist and vendor assurance report.
4. Set a trigger and response. Any confirmed customer data upload triggers an incident review; missing residency evidence pauses the cloud cutover.
5. Assign a review date and owner. The information risk manager reviews the AI entry monthly; the program lead reviews the cloud entry at each migration gate.

At the next board meeting, the report has three entries and no risk score. One entry has moved to the register because the bank decided to roll out the AI drafting tool to all branches. The risk owner is named, the score comes from a small pilot, and the response is a data loss prevention rule plus a usage policy. The other two entries remain on watch.

## When an emerging risk becomes a registered risk

The transition should be a decision with criteria, not a promotion by seniority. Use criteria such as:

- A decision has been made to scale the technology or change the process.
- An indicator has crossed its trigger more than once.
- The organization can estimate impact against a business process or asset.
- A risk owner has accepted accountability for the exposure.

When the item moves, carry the evidence with it. The register entry should link to the watch list history, indicators, and assumptions, and take the standard fields: owner, score, response, action plan, and review date.

:::predict The risk team presents an emerging risk report with a single overall score of 14 out of 25 for generative AI and no other detail. The chief risk officer asks what the score means and what the board should do. What should the team provide next?

Replace the single score with the signal, use case, business exposure, indicator, trigger, and decision requested. A score built without loss data implies precision the team does not have. The board can act on a named use case and clear trigger, not an untraceable number.

:::

:::warning A watch list with no exits

If every item added to the emerging risk watch list stays there forever, the list stops being a warning system and becomes a second risk register with weaker ownership. Give every item an owner, a review date, and one of three outcomes at review: promote to the register, close, or merge. Report the outcomes to the committee so the list stays a live decision tool.

:::

:::exam-lens Reporting emerging risks before they enter the register

An emerging risk is not yet a registered risk, and reporting it means working under uncertainty. A scenario may describe a new technology already in use without a register entry, a watch list that never closes items, a report that gives a precise score with no evidence, or a control that moved from a firewall rule to an identity policy. The calls cover naming the use case, defining indicators and triggers, stating confidence and assumptions, assigning an owner and review date, and deciding when the item moves into the register. Common confusions include treating adoption as automatically high risk, waiting for incident data, using the precision of a mature risk score, and treating the AI RMF or zero trust as a certification.

:::

## Back to Crestview's board

Crestview's board receives a short report with three items, each linked to a business change, an indicator, a trigger, and a named owner. The AI drafting tool has moved to the register with a treatment plan. The cloud migration and zero trust pilot stay on the watch list with dates for the next decision.

The board does not get a promise that the new technologies are safe. It gets a clear view of what the bank is watching, what would cause it to act, and who is accountable for the next decision. Objective 3C6 asks you to build that view and keep it current.
