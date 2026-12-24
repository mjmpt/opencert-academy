---
id: pmp-l-bus-5b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-bus-5]
lang: en
title: "Plan and manage risk: monitor, control, and communicate"
summary: "Monitor and control risks, execute responses, and communicate risk impact status to stakeholders."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
Six months after rebuilding the register, the flood programme mitigations are partly working. Dual sourcing qualification is two months behind, so steel exposure remains. Revised surge levels are absorbed into design with a modest cost increase. A new risk emerges: the fabrication yard reports labour shortages across the region. The council questions whether barrier completion before winter remains credible. The programme manager must monitor and control risks with current data, execute and adjust responses, and communicate risk impact status in terms the council and board can decide on.
:::

## Monitoring risks and executing responses

### Monitoring replaces register age with current exposure

**Monitoring replaces register age with current exposure**: Monitor and control risks runs on fresh inputs: response progress, trigger proximity, new information, and residual exposure recomputed at each review. Dual sourcing behind schedule means steel failure exposure stays near the original EMV despite money spent, a fact the manager reports plainly. Surge risk exposure falls after design absorption, freeing attention and some contingency rationale. Labour shortage enters as a new risk with cause phrasing from yard intelligence. Monitoring output is a delta report: exposures retired, exposures grown, responses slipping, and triggers approaching. Without recomputation, programmes celebrate mitigation activity while exposure stands unchanged, the most dangerous reporting pattern in risk management.

Judge monitoring by whether residual exposure is recomputed from response progress each cycle.

### Executing responses includes contingency and fallback activation

**Executing responses includes contingency and fallback activation**: Executing the risk management plan means carrying responses through: qualifying the second steel source, holding early fabrication slots, and engaging the council on closure windows. When triggers fire, fallbacks activate by pre agreement rather than emergency invention. Labour shortage trigger, yard utilisation above threshold for two consecutive months, activates the fallback of splitting fabrication across two yards at premium cost, approved in the original response plan within stated limits. Response execution tracks cost against the response budget so mitigation spending stays proportionate to exposure reduced. Responses that cost more than the exposure they retire get challenged at review, however diligent the activity feels.

Judge execution by whether triggers, fallbacks, and response spend against exposure are tracked per risk.

### Risk status is communicated as impact on objectives

**Risk status is communicated as impact on objectives**: Communicating the status of risk impact translates register movement into objective language: winter completion credibility, budget forecast, safety duty compliance. The council receives three numbers that matter: steel exposure after mitigation progress, surge design settled within contingency, and labour fallback cost if triggered. Board reporting mirrors the impediment discipline of ranking by objective impact. Communication also covers opportunities: early steel price lock exploited, saving against index movement, reported as realised benefit with evidence. Honest impact communication lets governance adjust dates, budgets, or acceptance levels while adjustment remains possible, instead of discovering risk reality at the winter deadline.

Judge communication by whether stakeholders receive objective impact and decisions, not register counts.

### Secondary risks and residual exposure stay visible

**Secondary risks and residual exposure stay visible**: Responses create their own risks. Dual sourcing introduces quality variance between suppliers, requiring inspection capacity the original plan did not budget. Early fabrication slots consume cash flow earlier than the funding profile assumed. Monitoring watches for response born risks and adds them to the register with owners. Residual exposure after all responses is reported as the accepted risk position the board funds through contingency. Sustainability risks follow the same pattern: steel from a second source may carry higher embodied carbon, a trade off the programme records explicitly rather than discovering in its sustainability report. Visible residuals turn risk acceptance into a governed decision.

Judge visibility by whether response born risks and residual exposure appear in the same report as mitigations.


## Tracking residual risk and reserves

Monitor flood programme risks through mitigation progress and communicate revised exposure to council and board.

1. Recompute residual exposure per risk from actual mitigation progress and trigger proximity.
2. Track response execution, spend against exposure retired, and fallback activation readiness.
3. Report objective impact: winter completion, budget forecast, safety duties, with decisions needed.
4. Add response born risks such as supplier quality variance and cash flow timing to the register.
5. State residual accepted exposure and contingency basis for board funding decisions.
6. Record realised opportunities with evidence alongside threats in the same status product.

```text
risk status report (extract, month 15)
steel: dual source 2 months behind, residual EMV still about 60000, fallback slots held
surge: design absorbed, cost +38000 inside contingency, exposure retired
labour: yard utilisation trigger 1 month from activation, fallback cost 55000
secondary: supplier quality variance, inspection resource added
board decision: approve fallback envelope, winter date credibility restated
```

The report refuses activity based comfort. Mitigation money spent without qualification progress leaves exposure unchanged, and the status says so. Surge retirement frees contingency rationale that the board can redeploy knowingly. The labour trigger approaching activation is reported with its fallback cost before the trigger fires, so the council hears the winter credibility question while options remain. Secondary risk from dual sourcing joins the register immediately, keeping response side effects governed.

| Risk | Residual position | Decision needed |
|---|---|---|
| Steel failure | EMV about 60000 remains | Hold fallback slots |
| Surge revision | Retired inside contingency | Redeploy rationale noted |
| Labour shortage | Trigger near, fallback 55000 | Approve envelope |

## Common missteps to avoid

- **Activity as progress.** Mitigation effort reported while exposure stands still manufactures false assurance.
- **Triggers without fallbacks.** Pre warning signals with no pre agreed activation waste the warning.
- **Register counts as communication.** Stakeholders need objective impact, not entry totals.
- **Invisible secondary risks.** Responses creating new exposures unmonitored compound quietly.
- **Residuals hidden.** Boards cannot fund accepted risk they cannot see.

```oca-lab
{
  "id": "pmp-l-bus-5b-risk-response",
  "type": "branch",
  "title": "Select the appropriate risk response strategy",
  "prompt": "Pick the strategy that matches each threat or opportunity.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "r1",
  "nodes": {
    "r1": {
      "prompt": "A critical third-party cloud supplier poses a high risk of missing regulatory certification. You switch to an already-certified provider before contract award. Which strategy is this?",
      "choices": [
        {
          "label": "Avoid",
          "next": "r2",
          "verdict": "best",
          "outcome": "Threat eliminated",
          "explain": "Changing the plan to remove the threat entirely is risk avoidance."
        },
        {
          "label": "Accept",
          "verdict": "avoid",
          "outcome": "Does not match active removal",
          "explain": "Acceptance takes no proactive action to eliminate the threat."
        }
      ]
    },
    "r2": {
      "prompt": "You spot an opportunity to save 20% in energy costs by adopting a more sustainable hosting region, provided your team gets certified quickly. Which strategy accelerates the gain?",
      "choices": [
        {
          "label": "Exploit (or Enhance)",
          "verdict": "best",
          "outcome": "Actively captures the opportunity",
          "explain": "Exploit takes decisive action to ensure the positive opportunity definitely happens."
        },
        {
          "label": "Mitigate",
          "verdict": "avoid",
          "outcome": "Applies to threats, not opportunities",
          "explain": "Mitigate reduces probability or impact of negative threats."
        }
      ]
    }
  }
}
```

:::predict After mitigating a vendor outage risk by adding a secondary supplier, the team discovers the dual-supplier integration introduces new schema-mismatch bugs. What kind of risk is this?
A **secondary risk**: a new risk created directly by executing a risk response. Record secondary risks and any remaining **residual risk** in the risk register immediately, assign owners, and update contingency reserves where justified.
:::

:::warning Check triggers proactively before reserves run dry
A response plan works only when someone watches the trigger condition. Review high-priority triggers and reserve burn rates at every status meeting, and close obsolete risks cleanly once their exposure window passes.
:::

### Reviewing residual and secondary risks

Every risk response changes the project landscape. After executing a mitigation or contingency plan, evaluate how much **residual risk** remains and whether the response introduced any **secondary risk** (for example, switching to a new cloud region adding latency or data-residency checks). Track reserve drawdowns against remaining project duration so sponsors never discover an empty contingency buffer late in execution.

For the next council review, separate evidence from forecast. The steel response has not yet retired the roughly $60,000 EMV because the second source remains two months behind; money spent on qualification is not proof of reduced exposure. The surge redesign adds $38,000, but the approved contingency still contains it, so record the cost and the exposure retired as separate facts. The labour trigger is one month from activation. Compare the $55,000 split-yard fallback with the winter completion objective now, name the approval owner, and record the date on which the trigger will be checked again. If the threshold is crossed, activate the pre-agreed fallback within its authority; do not wait for the next routine meeting. At the following review, verify supplier qualification evidence and update residual exposure before describing steel risk as improved.

:::exam-lens What the July 2026 ECO tests
- Recompute residual exposure from mitigation progress every cycle.
- Execute responses with triggers, fallbacks, and spend proportionate to exposure.
- Communicate risk as impact on objectives with decisions attached.
- Track secondary risks and residual exposure in the same status product.
:::
