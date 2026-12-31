---
id: cism-l-2.a3
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-2a3]
title: Assess information risk with consistent business context
summary: "Use assets, scenarios, impact, likelihood, and assumptions to produce useful risk decisions."
scenario: "A hospital must prioritize risks across a patient portal, payroll system, and aging imaging service. Teams submit different rating scales, and the executive committee needs a defensible order for treatment."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["risk assessment and analysis"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "Guide for Conducting Risk Assessments"
    checked: 2026-12-31
    expect: ["Guide for Conducting Risk Assessments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Start from a defined decision

Risk assessment supports a decision. A team may need to decide which service to improve first, whether to launch a change, or whether a control reduces exposure enough for an owner to accept the remaining risk. If the assessment has no decision purpose, it can become a collection of ratings without a clear management use.

The hospital’s committee needs to prioritize treatment. That requires more than placing three systems on a heat map. The portal may affect patient access, payroll may affect staff compensation, and imaging may support clinical decisions. The business consequences differ. Owners need to describe how a disruption or compromise affects services, people, legal duties, and recovery options.

Define scope and time horizon. Identify the systems, business processes, information, interfaces, locations, and dependencies included. State what is excluded. Make clear whether the assessment covers current operations, a planned change, or a future threat scenario. Two teams cannot compare results fairly if one assessed a whole service and another assessed a single server.

## Build a risk scenario

A risk scenario describes an event or condition, the assets or processes affected, and the consequence to the organization. It should be specific enough to analyze. “Cyberattack” is too broad. “An attacker uses a compromised support identity to alter portal configuration, delaying patient access and exposing records” gives owners a path to examine.

Identify the relevant threat sources and events, vulnerabilities or conditions, existing controls, and likely effects. Do not assume a threat becomes an incident simply because it exists. Consider whether the organization is exposed and whether current safeguards prevent, detect, or reduce the impact. Note dependencies such as identity services, suppliers, networks, and staff procedures.

For the imaging service, one scenario might involve a failed storage component combined with an untested recovery procedure. Another could involve unauthorized alteration of an imaging workflow. These scenarios require different controls and business owners. Combining them into one high score makes it harder to assign action.

## Estimate likelihood and impact with stated assumptions

Likelihood and impact are estimates. A method should define its scales and evidence requirements. Likelihood may consider threat capability, exposure, frequency, and control performance. Impact may include patient care, operational delay, financial loss, legal consequences, customer trust, or safety. Do not use a numeric scale without explaining what each level means.

| Dimension | Questions for the service owner | Example evidence |
| --- | --- | --- |
| Threat and exposure | Is the path reachable, used, or controlled by an external party? | Architecture, access logs, supplier boundary |
| Vulnerability | What condition enables the scenario? | Test results, configuration, process walkthrough |
| Existing controls | What reduces chance or consequence? | Operation records, alert samples, restore tests |
| Impact | Which business outcomes could be affected? | Process owner analysis, service dependencies |
| Uncertainty | Which assumptions are not yet verified? | Open evidence items, owner statements, test limits |

Use consistent criteria across services, but do not force identical risk assumptions. A common rating method supports comparison. It does not erase differences in business context. A hospital may use a shared impact scale while documenting why imaging availability affects clinical operations differently from payroll processing.

Avoid false precision. If evidence does not support a precise probability, use the organization’s defined qualitative categories and state confidence. A score of 17 is not more accurate than “high” if the inputs are guesses. Explain the basis, source, date, and uncertainty. Sensitivity analysis can show how a decision changes if an assumption shifts.

## Evaluate controls and residual risk

Assess controls in relation to the scenario. A control may reduce likelihood, impact, or both. Its existence does not prove effectiveness. Ask whether it is designed for the relevant path, implemented across the stated scope, and operating as intended. Separate control evidence from risk conclusions.

For the portal, multifactor authentication may reduce some account compromise paths. It does not by itself address service availability, privileged configuration changes, or supplier access. For imaging, a backup job may not establish that the service can be restored within the time the business requires. Map each safeguard to the risk scenario and identify coverage gaps.

Residual risk is what remains after considering current controls. Compare it with the organization’s risk appetite and tolerance. The risk owner decides whether to accept it or pursue treatment. The security analyst supports the decision with evidence and options. Do not treat the assessment score as automatic approval or rejection.

## Compare and prioritize without hiding uncertainty

Prioritization should reflect impact, likelihood, urgency, dependencies, and available response. A high-impact service may warrant attention even if likelihood is uncertain. A known regulatory deadline may affect timing. A shared identity weakness may affect several services at once. Explain why an item ranks ahead of another rather than relying only on a color.

The committee can review a portfolio view that shows scenario, affected service, current controls, residual rating, confidence, owner, and proposed treatment. Include dependencies so a single initiative can address several risks or create a bottleneck. If teams used inconsistent methods, normalize the inputs before comparing ratings. Do not average incompatible scores to create a false enterprise value.

Consider the cost of delay and the cost of treatment. Some actions can reduce exposure quickly while a larger redesign is planned. Others may be ineffective if they do not address the root cause. A short-term safeguard should have an owner and review date. The risk register should show both the interim response and the target state.

## Validate with owners and evidence

Risk assessment is not a spreadsheet-only activity. Confirm the scenario and impact with the people who operate the service. Ask whether the system map is current, whether the control works during a realistic failure, and whether the consequence matches actual business priorities. A system owner may know technical dependencies, while a clinical leader understands service impact. Both perspectives matter.

Resolve disagreements by examining evidence and definitions. If a team assigns “unlikely” because no incidents were reported, ask whether detection and reporting are reliable. If another team assigns “severe” based on a hypothetical worst case, ask whether the scenario and impact assumptions are plausible. The goal is a supported assessment, not forced consensus.

Record changes to assumptions. If a restore test fails, update the control analysis. If the hospital adds a new imaging site, revise the scope. If a supplier changes support access, reassess that boundary. The assessment should be revisited when its facts change, not only on a yearly schedule.

## Report for decisions

A risk report should be concise enough for leaders to use. Present the business scenario, affected services, evidence, uncertainty, control gaps, options, owner, and decision needed. Define acronyms and avoid technical detail that does not change the choice. Keep detailed evidence available for the people who need it.

Separate exposure from action status. “Remediation is 80 percent complete” says little about residual risk if the remaining work covers the key path. Report whether the control objective is met and what evidence supports that conclusion. If a risk exceeds delegated authority, state who must decide and by when.

## Apply the exam lens

When asked to assess risk, start with context and a specific scenario. Identify assets, threats, vulnerabilities, controls, impact, and assumptions. Use consistent criteria, validate with owners, and show uncertainty. Then compare residual risk with appetite and route the decision to the right owner.

The most useful assessment explains why a risk matters and what action is available. A heat map, scanner count, or unqualified score cannot replace a clear scenario and accountable decision. Avoid claiming precision beyond the evidence.

:::brief Prioritization meeting
The committee receives three service-specific scenarios with common rating definitions. Imaging recovery receives first funding because the restore test failed and clinical dependency is high. The portal keeps a monitored interim safeguard while its identity path is redesigned. Each owner has a review trigger tied to new evidence.
:::
