---
id: cism-l-2.a1
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-2a1]
title: Reassess risk when threats and dependencies change
summary: "Turn changes in technology, suppliers, and threat conditions into timely risk decisions."
scenario: "An insurer plans to enable an AI feature inside its claims platform. The supplier adds a new subprocessor and changes how support-ticket attachments are retained, but the original assessment describes only the prior service."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["emerging risk and threat landscape"]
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

## Treat change as a signal, not as a conclusion

Emerging risk is a condition that may affect the organization’s objectives or information assets as the environment changes. New technology, threat activity, supplier arrangements, regulation, and business practices can alter assumptions. A signal does not automatically prove that a control has failed. It tells the organization to determine whether its earlier assessment still describes the current service.

The insurer’s original review covered the claims platform before a new subprocessor was added. That change can affect data location, access, retention, support, and incident handling. The security manager should identify what changed and which assumptions relied on the prior design. The right response is not to reject all AI use by default or to accept the supplier’s assurance without review. The manager should route the changed exposure to the accountable service and risk owners with relevant evidence.

Monitor more than vulnerability feeds. Useful signals include supplier notices, architecture changes, new business uses, changes in data types, incidents, regulatory updates, threat intelligence, audit results, and control performance. Different signals need different owners. Procurement may receive a contract notice. Engineering may discover a new integration. Privacy may identify a new use purpose. Define how those signals reach the risk process.

## Build a change inventory

For each signal, record the affected service, asset, process, owner, source, date, and decision needed. Compare the change with the current risk assessment. Ask whether it affects threat likelihood, impact, exposure, control performance, or the organization’s ability to respond. Keep facts separate from assumptions. If the supplier says it retains records for a new duration, verify the contract and implementation instead of treating a sales statement as operational evidence.

A useful review traces the change across dependencies. The AI feature may call an external service. That service may retain prompts, use a support provider, or share telemetry. The insurer needs to know which data crosses each boundary, the purpose, who can access it, and how the organization can obtain evidence. The review should include failure paths and fallback behavior. A product description often omits those details.

| Change signal | Risk question | Next evidence |
| --- | --- | --- |
| New subprocessor | What information and access does it receive? | Service map, contract terms, and assurance scope |
| Retention change | Does the lifecycle still meet approved requirements? | Configuration, deletion evidence, and data inventory |
| New AI purpose | Are input and output uses within approved scope? | Data flow, use terms, and sampled processing records |
| Threat shift | Does exposure or likely impact change? | Current threat analysis and control coverage |

## Avoid stale assessments

An assessment becomes stale when important assumptions no longer match operations. It can also become stale when an asset owner changes, a control no longer operates, or the business impact changes. A risk register should show its date, scope, owner, assumptions, and review trigger. “Reviewed this year” is insufficient if a material change occurred yesterday.

The organization can set periodic reviews, but it should also define event triggers. A new provider, new location, expanded information use, major control failure, acquisition, or significant incident can require prompt reassessment. Assign someone to monitor each trigger. A trigger that no team owns is easy to miss.

Do not confuse awareness with analysis. A team may read threat reports and still fail to identify whether the organization is exposed. Start with the asset and business process, then assess relevant threats and vulnerabilities. General threat intelligence becomes useful when it connects to actual architecture and control conditions.

## Assess new technology without guessing

Emerging technologies can create unfamiliar dependencies and data paths. A manager can ask concrete questions even when the technology is new. What information enters the service? What outputs influence business decisions? Who can change the model or configuration? How are failures detected? Which provider components are involved? What evidence can the organization inspect? What is the approved fallback?

For an AI-assisted claims feature, assess whether staff may place sensitive notes into prompts, whether generated summaries are reviewed, and whether outputs can affect claim disposition. Identify the service owner who decides how the feature is used. Security and privacy teams advise on safeguards, data handling, and monitoring. The business owner retains accountability for the service and its risk within delegated limits.

Use a pilot where it helps validate assumptions. Define data scope, user group, safeguards, logs, output review, incident route, and stop conditions before enabling real data. A pilot is not automatically low risk. It can expose production information or influence decisions. Record what the pilot will prove and what remains uncertain afterward.

## Connect threat information to decisions

Threat intelligence should help prioritize action. A new campaign matters more if the organization uses the affected service, has an exposed path, or lacks a relevant control. Record the source, confidence, relevance, and time sensitivity. Avoid treating every threat headline as a material enterprise risk.

The threat process can combine external reports with internal telemetry, incidents, vulnerability findings, and supplier information. Security analysts may identify patterns. System owners verify exposure. Risk owners decide how to respond. Management reports should state what changed, which services are affected, and what decision or resource is needed.

A useful threat brief is short. It names the scenario, affected assets, evidence of exposure, available response options, and an owner. If evidence is incomplete, state the gap and how it will be resolved. This supports a measured decision without overstating certainty.

## Reassess and communicate

When the insurer confirms the new subprocessor and retention practice, update the data flow, contract map, and risk assessment. Evaluate whether existing controls still address access, deletion, incident notification, and evidence. If a new control is needed, assign an owner and due date. If residual risk changes, route it to the authorized business owner.

Communicate risk in terms of service effect. Executives need to know what could happen, what is changing, what decisions are available, and whether the current response fits appetite. Avoid a technical score without context. A supplier risk rating can summarize evidence, but it cannot replace an explanation of the affected claims process.

Track unresolved assumptions and review dates. If the supplier cannot provide evidence, the organization may need to limit data, delay the feature, choose a different service, or accept a defined exposure with safeguards. Do not let an unanswered question disappear from the register because the project is already underway.

## Apply the exam lens

When a scenario includes a new technology, provider, threat, or business use, identify the changed assumption and affected service. Determine whether the current assessment still applies. Validate evidence with the owner, assess options against risk appetite, and route the decision to someone with authority.

A current threat feed is not enough. A signed supplier report is not enough. The organization needs a connection between the signal, its own exposure, the control response, and an accountable decision. Reassessment should occur when conditions change, not only on a calendar schedule.

:::brief Supplier update
The insurer pauses production use of the AI feature while it confirms the subprocessor’s access and retention practices. It narrows the pilot data, updates its service map, and asks the named risk owner to review the residual exposure before the next release gate.
:::
