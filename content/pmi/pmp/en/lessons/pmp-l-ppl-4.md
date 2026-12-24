---
id: pmp-l-ppl-4
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-ppl-4]
lang: en
title: "Engage stakeholders: identification and analysis"
summary: "Identify stakeholders, analyse their needs and influence, and tailor engagement to each group."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["Business Environment 26%", "180 questions", "4 hours"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A flood resilience programme affects farmers, a water utility, two councils, an environmental regulator, and a national funding body. Early consultation events draw mostly farmers, while the utility, whose assets sit at the centre of the design, sends junior staff with no mandate. The programme manager discovers that the stakeholder list names organisations but not the actual people whose decisions matter, and that communication has been identical for every group despite wildly different needs. Before the next design gate she must identify the real stakeholders, analyse power, interest, and need for each, and tailor an engagement approach per group.
:::

## Identifying and analyzing stakeholders

### Identification means people and roles, not just organisations

**Identification means people and roles, not just organisations**: A stakeholder list that names organisations cannot drive action, because organisations do not attend meetings or approve designs. Identification finds the specific roles and, where possible, named individuals who hold decision rights, control resources, bear impacts, or can block progress. For the flood programme that means the utility asset manager rather than the utility, the farmers union water spokesperson rather than farmers in general, and the regulator case officer rather than the agency. Each entry also records why this stakeholder matters to this project, which prevents the list becoming a directory of everyone the organisation has ever met. The list is revisited at each gate, because personnel and influence shift as the project becomes real.

Judge the list by whether every entry names a role, a reason, and a decision or impact that ties it to the project.

### Analysis weighs power, interest, and need together

**Analysis weighs power, interest, and need together**: Stakeholder analysis examines at least three dimensions: the power to influence outcomes, the interest they hold in the results, and the need the project must meet for them. The funding body holds high power and moderate interest. Farmers hold low formal power individually but high interest and the highest need, since their land floods first. The regulator holds gate power through consents and low interest in design details. Plotting these dimensions separately stops the common error of engaging only the powerful: farmers engaged late become opponents with local press support, while the funding body engaged daily gains nothing it needs. Analysis output is a priority order for engagement effort, reviewed as the project moves.

Judge analysis by whether power, interest, and need are scored separately before priorities are set.

### Tailored communication respects how each group works

**Tailored communication respects how each group works**: Different stakeholders need different content, channel, timing, and language. The regulator needs formal submissions with evidence packs on a statutory timetable. Farmers need plain language field level maps, evening sessions, and answers about compensation before they can engage with hydraulic modelling. The utility needs engineering workshops with its asset data on the table. Sending one newsletter to all three wastes the regulators time, misses the farmers constraints, and never reaches the utility decision maker. Tailoring is not favouritism: each group receives what it needs to play its part, and the project manager records the tailoring so deputies can maintain it.

Judge tailoring by whether each group receives the content, channel, and timing its role actually requires.

### Engagement is executed and adjusted, not announced once

**Engagement is executed and adjusted, not announced once**: An engagement plan that sits in a drawer engages nobody. Execution means scheduled interactions per group, named owners for relationships, and feedback captured into the design process. When the utility stops sending mandated staff, that is engagement data: the current channel is failing, and the manager escalates to the asset manager directly rather than repeating invitations. Optimising alignment means periodically checking whether stakeholder needs, expectations, and project objectives still coincide, and adjusting the plan where they drift. Trust built through kept promises on small items, such as compensation answers arriving on the promised date, is what carries the programme through the contested design gate.

Judge execution by scheduled interactions per group with owners, and evidence that feedback changed a design or plan item.


## Mapping power, interest and impact

Rebuild stakeholder identification, analysis, and tailored engagement for the flood resilience programme.

1. Rewrite the stakeholder list with named roles, the reason each matters, and the decision or impact they hold.
2. Score each stakeholder for power, interest, and need, and set engagement priority from the combined picture.
3. For the top six stakeholders, write the tailored approach: content, channel, timing, owner, and next interaction date.
4. Deliberately schedule the utility asset manager session, replacing junior attendance with a mandated decision maker.
5. Set farmer engagement for evenings with field maps and compensation answers prepared in advance.
6. Review the analysis at the design gate and record every change in priority with its reason.

```text
stakeholder analysis (extract, gate 2)
water utility asset manager: power high, interest high, need design data access
tailor: engineering workshop, asset data on table, monthly
farmers union spokesperson: power medium, interest high, need field maps and compensation
tailor: evening sessions, plain language maps, answers before modelling
regulator case officer: power gate, interest low, need evidence pack
tailor: statutory submission timetable
```

The analysis separates organisational names into accountable people with distinct needs. The utility entry explains why junior attendance failed: the channel never reached the decision right. The farmer entry pairs high need with a format they can actually attend, while the regulator entry protects the consent timetable. Priority now follows need and power together instead of volume of emails received.

| Stakeholder | Dominant need | Engagement form |
|---|---|---|
| Utility asset manager | Design data access | Engineering workshop |
| Farmers union | Maps and compensation answers | Evening sessions |
| Regulator officer | Evidence pack | Statutory timetable |

## Practical pitfalls in delivery

- **Listing organisations instead of people.** Nobody owns the relationship, and attendance stays junior and mandate free.
- **Engaging only the powerful.** High need groups ignored early return later as organised opposition.
- **Sending identical communication to all.** One newsletter misses every distinct need at once.
- **Announcing the plan and filing it.** Engagement that is not scheduled and owned does not happen.
- **Scoring only influence.** Power without interest and need misorders the entire engagement effort.

```oca-walkthrough
{
  "id": "pmp-l-ppl-4-stakeholder-engagement",
  "mode": "flow",
  "platform": "PMI Stakeholder Engagement",
  "title": "Stakeholder identification to ongoing monitoring cycle",
  "caption": "Continuous process for mapping stakeholders, planning engagement, and closing expectation gaps.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "id",
      "label": "Identify",
      "sub": "Register & roles"
    },
    {
      "id": "ana",
      "label": "Analyze",
      "sub": "Power / Interest grid"
    },
    {
      "id": "plan",
      "label": "Engage",
      "sub": "Tailored strategy"
    },
    {
      "id": "mon",
      "label": "Monitor",
      "sub": "Adjust as project shifts"
    }
  ],
  "steps": [
    {
      "label": "1. Identify Early",
      "note": "Capture every affected group, sponsor, end user, and regulator in the stakeholder register.",
      "activeNodes": [
        "id"
      ]
    },
    {
      "label": "2. Analyze Influence",
      "note": "Assess power, interest, impact, and current vs desired engagement levels.",
      "activeNodes": [
        "ana"
      ]
    },
    {
      "label": "3. Tailor Engagement",
      "note": "Focus active collaboration on high-power stakeholders while keeping low-impact groups appropriately informed.",
      "activeNodes": [
        "plan"
      ]
    },
    {
      "label": "4. Monitor & Adapt",
      "note": "Re-evaluate stakeholders at phase gates or major changes so newly affected voices are never missed.",
      "activeNodes": [
        "mon"
      ]
    }
  ]
}
```

:::predict Midway through a CRM deployment, a newly appointed legal counsel raises data-residency objections nobody tracked earlier. What process step prevents surprises like this?
Maintain the stakeholder register as a living artifact. Re-run stakeholder identification and analysis at every phase gate, leadership change, vendor addition, or AI feature expansion so newly affected authorities enter your engagement plan before they block delivery.
:::

:::warning Do not confuse loud voices with high impact
A stakeholder who sends frequent emails may hold low decision authority, while a quiet regulator or operations lead can halt go-live entirely. Plot both power and interest objectively, and review current versus desired engagement levels in every milestone check.
:::

### Keeping stakeholder analysis current

Before the next design gate, verify that the utility’s asset manager has the mandate to approve access to the design data; the junior delegate who attended earlier workshops cannot stand in for that decision right. Keep the farmers union water spokesperson on the evening-session route and give the regulator case officer the evidence pack on the statutory timetable. The programme manager owns the refreshed register, while each engagement owner records the response and unresolved need. The gate pack should show who reviewed each option, what evidence they received, and which consent or design decision remains open. If a new counsel, landholder group, or operational role appears, add it before the gate decision rather than after a challenge.

:::exam-lens What the July 2026 ECO tests
- Identify named roles with a reason tied to a decision, resource, or impact.
- Analyse power, interest, and need separately, then set engagement priority.
- Tailor content, channel, timing, and owner to each key stakeholder group.
- Execute on schedule, capture feedback into decisions, and reanalyse at each gate.
:::
