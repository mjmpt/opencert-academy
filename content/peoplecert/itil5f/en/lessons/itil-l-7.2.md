---
id: itil-l-7.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.2]
lang: en
title: "ITIL with PRINCE2 and project management"
summary: "Explain why project management matters in ITIL and how PRINCE2 complements the product and service lifecycle."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks", "What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-Launch Case-Management Disappointment
A municipal council runs a nine-month case-management system upgrade as a fixed-budget project. The project hits every milestone on time and on budget, closes its project board, and disbands. Three months later, frontline operations struggles with workflows that clash with shift rotas, support lacks training that was cut late in the budget to stay "on cost", and nobody can confirm whether the promised business-case savings ever materialized. The project succeeded on outputs, yet the service failed on outcomes because **project management (PRINCE2)** and **service management (ITIL)** were disconnected at the handover seam.
:::

## Why Project Management and PRINCE2 complement ITIL

Major new offerings, platform replacements, and complex regulatory overhauls rarely happen through routine daily operations alone. They require a **temporary project organization** with bounded funding, clear milestones, and formal risk control, which is exactly what **PRINCE2** provides alongside the ongoing **ITIL** product and service lifecycle:

| Lifecycle seam | PRINCE2 (Project Management) focus | ITIL (Product & Service Management) focus | Why both are required |
|---|---|---|---|
| **Initiation & Business Case** | Temporary project charter, business case viability, roles (directing, managing, delivering), and **tolerances** (cost, time, scope, quality, risk, benefits) | **Discover** consumer demand, baseline current service metrics, and define measurable **service outcomes** | Grounds project funding in real baseline metrics and post-launch service outcomes |
| **Controlled Delivery** | **Management by stages**, **manage by exception** within tolerances, and stage-gate continuation reviews | **Design, Acquire/Build, and Transition** activities including operational readiness, runbooks, training, and supplier cover | Stops mid-flight scope drift while ensuring operability products are never cut to save budget |
| **Handover & Closure** | **Closing a project**: formal transfer of outputs, documentation, open risks, and lessons learned | **Service Owner acceptance**, Early Life Support, Incident/Problem management, and ongoing operations | Prevents orphaned outputs from landing unready on unprepared support teams |
| **Value Realization** | Post-project **Benefits Review Plan** ownership handoff | Measuring live outcomes, experience, and cost against baseline, feeding **Continual Improvement** | Proves whether promised value actually arrived months after the temporary project closed |

## Protecting the handover seam past go-live

The single most common failure point between project teams and service teams happens right at **project closure**:
- A project finishes when its **outputs** (configured software, migrated data, runbooks, trained staff) are accepted into live use.
- **Value and benefits** only emerge *after* closure, once live users operate the changed service over months under ITIL practices.

Cutting staff training, monitoring, or support runbooks in month eight to keep a project "green on budget" pushes far larger hidden costs onto operations for years afterward. Treating **operational readiness deliverables as mandatory PRINCE2 stage-gate products**, co-signed by the receiving **Service Owner**, closes that gap permanently.

```text
Integrated PRINCE2 + ITIL governance seam (Case Management Upgrade):
- Business case:   Baseline current case cycle time & cost; tie project case to live service outcomes
- Stage gates:     Require training, support runbooks, and shift-rota fit as mandatory gate products
- Tolerances:      Cost/time/scope thresholds trigger exception escalation before cutting operability
- Project closure: Formal handover of service, open risk register, and Benefits Review Plan to Service Owner
- Post-closure:    90-day & 180-day benefits review against baseline; lessons routed to Continual Improvement
```

:::predict Predict before checking: a PRINCE2 project manager delivers a new HR payroll platform two weeks early and 5% under budget, but deferred service-desk training and dropped rollback testing to hit the date. Can the organization declare full value realized at project closure?
**No.** Delivering software outputs on time and under budget only proves project output delivery. Without operational readiness accepted by the Service Owner and post-launch **benefits review** proving live outcomes against the starting baseline, value has not been realized, and cutting operability shifts risk directly onto daily operations.
:::

:::warning Common Project + Service seam failures
- **Declaring value realized on go-live day**: projects deliver outputs; ongoing service operation realizes and proves benefits over time.
- **Cutting training or runbooks to stay inside project budget**: sacrificing operability saves pennies in build and costs pounds in years of incidents.
- **Running project and service governance in separate worlds**: shared investment logic must weigh build cost and multi-year operating cost together.
- **Forgetting to capture a pre-project baseline**: without before measures, post-closure benefits reviews cannot prove whether outcomes improved.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-7.2 checkpoints
- Recognize that **ITIL works alongside PRINCE2** and project management frameworks: projects deliver bounded changes safely, while ITIL governs the ongoing product and service lifecycle.
- Know core **PRINCE2** strengths: **business-case justification**, **management by stages**, **management by exception via tolerances**, and **clear directing/managing/delivering roles**.
- Always look past project closure for **formal operational handover to a named Service Owner**, **operational readiness products**, **post-launch benefits review against baseline**, and **operational lessons feeding Continual Improvement**.
:::
