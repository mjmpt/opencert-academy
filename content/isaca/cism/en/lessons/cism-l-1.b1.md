---
id: cism-l-1.b1
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-1b1]
title: Build a security strategy around enterprise outcomes
summary: "Translate organizational goals, risk appetite, and change into a measurable security direction."
scenario: "A regional bank plans same-day digital account opening. Its security roadmap emphasizes tool replacement, while executives are asking how the program will protect customer trust and keep the service available."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["information security strategy development"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "Managing Information Security Risk"
    checked: 2026-12-31
    expect: ["Managing Information Security Risk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Start with business direction

A security strategy describes how the organization will use governance, people, processes, and technology to support its objectives while managing information risk. It should connect to enterprise direction. A list of products is an implementation plan, not a strategy. Tools may be necessary, but leaders need to know which business outcomes the investments support and what risk they are intended to change.

The bank’s new account service depends on identity proofing, fraud review, application availability, and clear customer communication. A security strategy can support those outcomes by setting direction for identity assurance, fraud signals, resilience, access governance, and incident coordination. It should not promise that fraud will disappear or that every service will have zero downtime. It should define realistic outcomes and how leaders will assess progress.

Begin with the organization’s purpose, goals, operating model, and constraints. Review current business plans, planned acquisitions, major technology changes, customer expectations, and commitments to regulators and partners. Ask leaders which services matter most, what failures would materially affect them, and where risk appetite creates boundaries. If the strategy starts from a security team’s preferred toolset, it may optimize activity that does not matter to the enterprise.

## Establish a baseline before selecting initiatives

A strategy needs a candid view of current capability. Use risk assessments, architecture reviews, audit findings, incident patterns, workforce needs, supplier dependencies, and control performance. Check the quality and coverage of the information. A mature endpoint program does not prove that the bank’s identity proofing or recovery arrangements are effective.

Separate confirmed conditions from assumptions. For example, “the onboarding service depends on two identity providers” is a design fact if the architecture confirms it. “The second provider will be available during a regional outage” is an assumption until resilience evidence supports it. Record uncertainty, owner, and method to resolve it. Strategic decisions often precede complete information, but they should not hide uncertainty.

A baseline should consider internal and external factors. Internal factors include staffing, technical debt, acquisition plans, business process changes, and management priorities. External factors include threat activity, legal requirements, market shifts, supplier concentration, and changes in technology. The strategic environment changes. Establish review triggers so the strategy can respond when an important assumption no longer holds.

## Convert goals into a small set of outcomes

Security objectives should express a result that business leaders can understand. “Reduce time to remove access after termination” is clearer than “modernize IAM.” “Maintain a tested recovery path for digital account opening” is clearer than “improve resilience.” The objective should identify the service, risk, or behavior that should change, with a way to observe the change.

| Enterprise concern | Strategic security outcome | Example signal |
| --- | --- | --- |
| Customer trust | Sensitive account data is accessed only through approved roles | Sampled access exceptions and unresolved owner reviews |
| Digital availability | Critical onboarding dependencies have tested recovery paths | Exercise results and open dependency findings |
| Fraud exposure | Identity and transaction controls adapt to material threat changes | Risk review completion and observed control gaps |
| Regulatory confidence | Required decisions and evidence are traceable | Sampled obligation records with current owners |

Do not turn every operational metric into a strategic objective. Choose a small set of outcomes that explain direction. A metric is useful when it leads to a decision. If the number rises or falls and no one knows what action follows, it is not a management measure yet.

## Choose strategic initiatives as a portfolio

An initiative should address a documented gap or opportunity. Options may include policy changes, process redesign, architecture work, staff development, supplier changes, or technical controls. Compare options by expected risk reduction, business value, dependencies, cost, delivery time, and operational burden. Consider whether a proposal creates a new concentration risk or makes recovery harder.

For the bank, one proposal replaces the fraud platform. Another improves the review path for high-risk identity evidence. A third tests recovery of the identity provider dependency. These initiatives are not interchangeable. The strategy should identify which business risk each option addresses, how success will be judged, and which work must precede another. A platform purchase without data quality, staffing, and process plans can make the program more expensive without changing the outcome.

Prioritization should reflect risk appetite and constraints. If customer harm is possible, leaders may prioritize a control even when it does not produce immediate revenue. If a service has a low impact and the risk is within approved tolerance, the organization may monitor it while funding a higher priority. The risk owner should explain the tradeoff. The security manager should present the consequences and feasible responses in plain language.

A portfolio view reveals dependencies. Identity improvements may need authoritative employee data. Recovery testing may require supplier participation. Logging improvements may need storage and privacy decisions. Identify critical path work and avoid claiming benefits before the enabling capabilities are ready. When budget or staffing changes, reassess the portfolio rather than cutting work randomly.

## Make strategy executable

Each outcome needs a sponsor, accountable owner, supporting teams, time horizon, and evidence. Assign resources that fit the work. A strategy that relies on expertise the organization does not have needs a hiring, training, or sourcing decision. An initiative without an owner is an aspiration, not planned work.

Use a strategy map or portfolio register to connect goals to initiatives. For every initiative, document the business rationale, risk addressed, key assumptions, dependencies, decision owner, expected cost, and measurement plan. Identify any interim exposure. If an initiative will take a year, define what safeguards apply during the transition and who monitors them.

Communicate the strategy differently to different audiences while keeping its meaning consistent. Senior leaders need choices, impact, and decisions. Engineering teams need architecture direction and constraints. Business owners need responsibilities and service implications. Employees need practical policies and routes for seeking guidance. A slide deck sent once does not establish common understanding.

## Measure direction and adjust

A strategy review should ask whether the organization is achieving intended outcomes, whether risk has changed, and whether assumptions remain sound. Combine quantitative indicators with evidence from exercises, audits, incidents, and stakeholder feedback. Show coverage, trend, exceptions, and business effect. Do not equate project completion with risk reduction.

Suppose the bank reports that a new platform is deployed to all branches. That is a delivery measure. To assess the strategic outcome, sample whether risk decisions are accurate, whether high-risk cases receive suitable review, and whether the service remains usable during a dependency failure. If the intended result is not achieved, revisit the design and operating assumptions.

Define review cadence and triggers. A quarterly executive review may be appropriate for portfolio oversight, but a material acquisition, new regulation, incident, supplier change, or major technology shift can warrant an earlier review. Give the security leader authority to raise a trigger, but route changes in appetite or enterprise priorities to the proper executive or governance body.

## Apply the exam lens

When a question describes a strategy that is disconnected from business goals, begin by identifying the enterprise outcome and risk context. Then align initiatives, owners, resources, and measures. Avoid choosing a product before the business need is clear. Avoid metrics that reward deployment volume without showing whether exposure or service impact changed.

The strongest strategic response makes the tradeoff visible. It explains what risk will be reduced, what remains, which business owner is accountable, and how the organization will know whether the work succeeded. If new information invalidates a key assumption, reassess the strategy through the defined governance path rather than treating the old plan as fixed.

:::brief Strategy review
The bank retains the identity proofing improvement and recovery exercise as its first priorities. The fraud platform replacement is staged until data quality and staffing gaps are addressed. Executives approve named owners, interim safeguards, and measures that connect delivery to customer and resilience outcomes.
:::
