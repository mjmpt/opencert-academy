---
id: cism-l-1.b4
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-1b4]
title: Make security investments reviewable and fundable
summary: "Build a business case that connects cost, risk reduction, staffing, dependencies, and measurable outcomes."
scenario: "A public utility requests funding for a second recovery environment after a prolonged outage. Finance wants to know which services gain protection, what the project costs over time, and what operating staff must be available."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["strategic planning (e.g., budgets, resources, business case)"]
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

## Describe the decision before describing the product

A business case asks leaders to authorize a decision. It explains the need, available options, expected value, cost, risk, assumptions, and ownership. It should make clear what the organization gains and what remains uncertain. A list of technical features may support an option, but it does not explain why the organization should fund it.

The utility’s outage exposed a service dependency. Before proposing a second recovery environment, identify which services depend on the affected platform and what interruption means to customers, safety, and regulatory duties. The proposed environment may reduce recovery time, but only if data replication, identity, network connectivity, staffing, and operational procedures are ready. The business case should describe the outcome rather than assume that extra infrastructure automatically creates resilience.

State the problem in operational terms. Include the event or evidence that revealed it, the affected services, current exposure, and the decision deadline. Avoid exaggeration. If the outage caused a four-hour delay for two services, say that. Do not call it enterprise-wide failure unless evidence supports that scope.

## Compare realistic options

A sound case compares feasible alternatives. Options might include improving current backups, increasing recovery capacity, changing a supplier arrangement, reducing the service dependency, or accepting the risk for a defined period. The analysis should consider cost, time, risk reduction, implementation complexity, operational demands, and the consequences of doing nothing.

| Option | Cost and effort | Risk effect | Main dependency |
| --- | --- | --- | --- |
| Improve current recovery process | Training and engineering time | Better execution, same underlying capacity | Staff availability and tested procedures |
| Add a separate recovery environment | Build and recurring operations cost | May reduce interruption if dependencies recover | Replication, identity, network, and staffing |
| Reduce dependence on the affected service | Product and process change | Removes or limits one failure path | Business acceptance and application redesign |
| Accept current exposure temporarily | Low immediate spend | Exposure remains | Named owner, monitoring, and review date |

Numbers should show assumptions. A cost estimate can include implementation, licenses, connectivity, staffing, maintenance, testing, and future expansion. If the estimate has uncertainty, state a range and explain what drives it. A precise-looking total based on unknown workload is less useful than an honest range with a validation plan.

Risk reduction is also an estimate. Identify the scenarios addressed and the ones that remain. A second environment may not help if both environments depend on the same identity service or network path. It may create new configuration drift or increase the number of systems that need monitoring. Explain those tradeoffs before approval.

## Link resources to delivery capability

A funded initiative needs people, process, and technology. The utility must decide who builds the environment, who operates it, who can invoke recovery, and who approves return to service. If existing staff lack the necessary skills, the case should include training, hiring, or an external service. If a supplier will operate parts of the design, include contract management and assurance work.

Resource planning should account for competing priorities. A project may require application engineers, network staff, security architecture, procurement, business continuity, and operations. If those people are also committed to a regulatory deadline, the schedule may be unrealistic. Make the dependency visible and ask leaders to choose whether to change scope, sequence, staffing, or timing.

Define stages that produce evidence. A first stage could confirm service dependencies and requirements. A later stage could build a pilot and test selected recovery paths. Full rollout should depend on successful validation and acceptance criteria. Stage gates reduce the risk of committing the full budget before key assumptions are checked.

## Explain the business case to decision makers

Executives need a concise account of the business problem, options, recommendation, risk tradeoff, and decision requested. Technical appendices can hold detailed diagrams and estimates. The main narrative should answer: What outcome is needed? Why now? What will it cost? What will not be solved? Who owns delivery and residual risk? How will leadership know the investment worked?

Finance may ask for direct financial returns. Some security investments reduce uncertain loss or meet obligations rather than create revenue. Present the evidence that supports the case and distinguish measured facts from estimates. If a dollar value cannot be defended, do not invent one. Use service impact, regulatory duties, customer commitments, and risk appetite to explain why an option matters.

A strong recommendation names the accountable sponsor. The sponsor owns the intended outcome and secures decisions across business areas. Security advises on risk and safeguards. Finance validates cost assumptions. Architecture and operations test feasibility. The executive decision body approves funding or redirects the proposal. This arrangement prevents a technical team from carrying a business decision without authority.

## Set measures and decision points

Measures should test whether the investment changed the intended outcome. For recovery work, useful evidence may include the services covered, dependency failures exercised, time to restore a usable business function, data integrity results, and open corrective actions. A build completion date is necessary but does not demonstrate recovery capability.

Set a baseline and target only when the organization can measure them consistently. Define the test scenario, service boundary, measurement method, and owner. If a test cannot yet be performed, include a milestone to establish the method. Report exceptions and failures without hiding them in an average.

The utility should decide how to respond if a test misses the target. Possible actions include redesign, added safeguards, reduced scope, a temporary risk acceptance, or delayed launch. The decision path should be agreed before the test result is known. Otherwise, a missed target may be reinterpreted to protect the project schedule.

## Revisit assumptions as the environment changes

A business case is not frozen after approval. Costs change, suppliers change, service dependencies shift, and enterprise priorities compete. Establish review points during delivery and after deployment. Reassess the case if a key assumption becomes false or expected benefits do not appear.

If the utility changes its critical service platform, the recovery design may need a new dependency review. If the supplier changes data location or support, contracts and continuity plans may require adjustment. If operations cannot staff the recovery environment, the investment’s expected benefit is lower. The owner should raise these changes rather than treating them as unrelated operational details.

When a proposal is rejected, retain the rationale and any conditions for reconsideration. The organization may decide that the residual risk is within appetite for now. It should identify who owns that decision, how the exposure is monitored, and what event triggers a new request. “No funding” does not remove the risk.

## Apply the exam lens

When asked to support an investment, connect business need to options and expected risk effect. Show cost and capability requirements. Name the sponsor and decision owner. Define how results will be measured and what happens if assumptions fail. Avoid recommending a vendor product before understanding the service outcome.

If the best option is not funded, the risk remains a business decision. Document it, identify an authorized owner, and set a review trigger. A strong business case helps leadership make an informed choice. It does not guarantee approval or claim certainty where the evidence is limited.

:::brief Funding review
The utility approves a staged recovery project. The first release funds dependency validation and a pilot. Operations assigns a recovery lead, and the sponsor owns the service outcome. Full rollout depends on an exercise that restores a usable service and records unresolved gaps.
:::
