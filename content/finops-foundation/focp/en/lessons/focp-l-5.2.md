---
id: focp-l-5.2
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-5.2]
lang: en
title: "Turning a wiki page into a working rule: policy, guardrails and the risks behind them"
summary: "How governance, policy and risk work as three separate jobs, how guidelines, guardrails and automation implement a policy, and how the FinOps practitioner classifies and escalates technology risk."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/governance-policy-risk/
    title: "Governance, Policy & Risk (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "governance is the set of mechanisms (bodies, processes, accountabilities, and controls)"
      - "policy translates governance direction into actionable, authoritative statements that guide behavior"
      - "guardrails are formal processes, architectural controls, and structural constraints"
      - "the proportion of governance implemented through automation should increase"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "the fourth describes the activities required to make the finops practice, itself, successful"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Contoso Logistics: three audit findings and a wiki page
An internal audit of Contoso Logistics software and cloud spend returned three findings. A data visualization subscription had been bought on a team card and appears in no approved catalog. Sixteen storage volumes had gone untouched for ninety days while the storage bill grew. A discount commitment had lapsed without renewal because no one owned the calendar entry. Each finding was covered by a sentence in the FinOps wiki. None of the sentences had a trigger, an owner, an exception route or a review date. The audit committee asked for a governance plan before the next quarter.
:::

## Three words that are not synonyms

The framework treats governance, policy and risk as related but distinct, and the exam expects you to keep them apart.

Governance is the set of mechanisms (bodies, processes, accountabilities, and controls) through which an organization evaluates options, sets direction, and monitors performance and compliance against agreed objectives. In enterprise contexts it often maps to frameworks such as COBIT, maintained by ISACA, which treats governance as a board level responsibility distinct from day to day management. A FinOps practitioner does not own that structure. The practitioner needs to know where technology governance authority sits and make the FinOps work visibly connect to it.

Policy translates governance direction into actionable, authoritative statements that guide behavior. A good policy is specific enough to be useful, proportionate in the cost it imposes relative to the risk it addresses, and backed by genuine organizational authority. Policies that are poorly scoped, unenforced or disconnected from governance bodies produce compliance theater rather than real control. That sentence describes the Contoso wiki exactly.

Risk management is the practice of identifying, assessing, and responding to the risks that technology use creates or remediates. The FinOps team is not the sole owner of risk management, but it has a clear role in surfacing and contextualizing technology risk and checking that governance and policy structures address it.

## What a policy statement has to contain

Contoso's wiki sentence said that idle volumes should be removed. A policy with the same intent but a working shape looks like this:

```yaml
policy: idle-volume-decommission
scope: all cloud accounts, all technology categories
trigger: storage volume below 1 percent average utilization for 30 days
default_action: notify owning team, then delete on the next scheduled run
exception_path: retention justification form, reviewed by the service owner
owner: platform engineering lead
review: quarterly, with the exception log
measure: zero-utilization remediation rate
```

The framework's own examples of well formed policies follow the same pattern. One sets a proportion of optimized compute usage that must be covered by a discounted commitment instrument at all times, with coverage targets reviewed as usage patterns change. Another retires resources with sustained zero or near-zero utilization unless a documented business justification is approved by the appropriate stakeholder personas. A third requires architectural review and a FinOps impact assessment for any service not on the approved catalog, regardless of cost or scope. All three name a default action and a route for exceptions, which is what the wiki sentence lacked.

## Guidelines, guardrails, automation: how a policy reaches behavior

Governance brings policy to life through three mechanisms. They differ in how much judgment they remove.

| Mechanism | What it is | Example | Removes judgment? |
|---|---|---|---|
| Guidelines | Advisory best practice approaches and recommended methods | A design checklist that suggests a cheaper storage tier | No |
| Guardrails | Formal processes, architectural controls and structural constraints | A provisioning template that only offers approved instance families | Partly, for the options it excludes |
| Automation | Policy compliance encoded in systems and processes | A scheduled job that flags and then deletes unused volumes | Yes, except for exceptions |

Guidelines are most useful where the right approach varies by context, because they leave the decision with the engineer. Guardrails define mandatory pathways and reduce the need for human judgment on lower value decisions by removing non-compliant options from consideration. Automation removes the dependency on individual knowledge or behavior. The framework is explicit that as a FinOps practice matures, the proportion of governance implemented through automation should increase.

One warning is built into the framework's own example of governance in action. Teams are notified at month end of cloud and SaaS resources with zero utilization, and those resources are decommissioned automatically the following Tuesday unless a documented retention justification is submitted. The example combines automated detection, transparent communication, a default action aligned to policy, and a defined exception pathway. Remove the exception pathway and the same automation becomes a source of incidents.

## Shift left: write the rule before the resource exists

Shifting left in this capability means writing the rule before the resource exists, not after it appears in a bill. The three maturity levels describe the same progression.

At crawl, policy is documented and staff are informed, but enforcement is a manual check, such as a tagging standard referenced during design review. At walk, policy is embedded into the delivery pipeline so a pull request or provisioning template is checked against the standard automatically before it merges or deploys. At run, enforcement extends into runtime, with thresholds, escalation paths and exception records that feed back into the next design cycle. At run the framework also expects FinOps risk inputs to appear in enterprise risk registers and management reporting, and the FinOps team to be a recognized participant in governance, risk and compliance processes.

## The risk categories a practitioner is expected to recognize

The framework lists a wide set, and questions often describe a situation and ask which category it belongs to. Financial risk is spend that exceeds budgeted authority. Forecasting and planning risk is variance large enough to undermine budgeting or capacity planning. Governance and control risk covers shadow IT and unauthorized procurement. Compliance risk is failure to meet regulatory, audit or certification requirements. Contractual and vendor risk covers obligations in cloud, SaaS or third party contracts and exposure from poorly monitored commitments. Business alignment risk is investment that does not support stated strategy. Operational risk covers decisions that compromise performance, reliability or scalability. Security risk is technology used inconsistently with the security posture. Cultural risk is an organization unable to adapt. Reputational risk is harm to standing with the public, regulators or stakeholders. Decision transparency risk is missing visibility into plans, spend or commitments.

Thresholds and tolerance levels are defined in collaboration with finance, leadership and other FinOps personas, so that everyone knows when a risk needs escalation, remediation or acceptance. The capability also asks for a continuous monitoring and review process that tracks emerging risks and evaluates whether existing controls still work.

:::exam-lens Which of the three mechanisms, and which of the three concepts
Two confusions appear often. The first is treating policy and governance as one thing: a governance body sets direction and monitors, a policy states the rule, and risk management names and tracks the exposure. The second is reaching for automation when a guideline fits. If the right approach varies by context, the framework points to guidelines. If the policy must hold regardless of context, a guardrail or automation is the match. A question that describes a checklist or a recommendation is not describing a guardrail.
:::

:::predict A team wants every tagging standard enforced by blocking deployments. What does the framework suggest instead?
A guardrail or automation for the rules that must always hold, with an exception pathway for the rest, and guidelines where the right approach varies by context. Blocking everything raises false positives and service impact.
:::

:::warning A block without an exception route
The capability tracks breach rate, violations prevented, false positive rate and service impact, meaning the rate at which enforcement actions disrupted a legitimate deployment or service. A guardrail that blocks work with no documented exception path will be bypassed, and the bypass becomes a governance and control risk of its own. The framework's example of good governance includes a default action and a defined exception pathway in the same sentence.
:::

## Closing the Contoso audit

Contoso rewrote the three wiki sentences as policy statements with a trigger, a default action, an exception route, an owner and a review date. The subscription rule became a guardrail in the procurement workflow, so a purchase outside the approved catalog now needs architectural review and a FinOps impact assessment. The storage rule became a scheduled automation with a retention form attached. The commitment renewal moved into the monthly decision model with a named owner. At the next audit the committee saw a policy adherence rate, a remediation rate for flagged volumes and an exception log, instead of three sentences and a promise.
