---
id: pmp-l-ppl-1
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-ppl-1]
lang: en
title: "Develop a common vision"
summary: "Create and keep a shared project vision that key stakeholders can repeat and use for decisions."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "180 questions", "4 hours"]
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
A regional hospital group starts a project to replace appointment scheduling across nine clinics. The sponsor describes success as fewer empty slots. Clinic managers describe success as shorter phone queues. Surgeons describe success as protected theatre time. The project manager finds three different slide decks in circulation, each claiming to state the project vision, and the steering group cannot agree whether a proposed self service booking feature supports the vision or distracts from it. The manager must build one shared vision sentence, test it against live decisions, and keep it current as clinic priorities shift during rollout.
:::

## Shared vision fundamentals

### A shared vision names the outcome in plain words

**A shared vision names the outcome in plain words**: A common vision is a short statement of the future state the project exists to create, written so a busy stakeholder can repeat it accurately without opening the charter. It names the beneficiary, the outcome that improves, and the measure that proves improvement, while avoiding product features and internal method language. In the hospital case a usable vision might read: patients in every clinic get a suitable appointment sooner, with empty slots cut by half within six months. Every word there can be checked against clinic data. A vision that names only the new software cannot settle arguments about features, because each group pictures a different system behind the same words.

Judge a vision by asking two stakeholders to repeat it separately, then compare the repeat against the measure on the page.

### Promoting the vision means using it in decisions

**Promoting the vision means using it in decisions**: Promotion is not a launch poster or a single kickoff speech. The project manager repeats the vision at steering meetings, opens decision papers with the outcome it serves, and asks each proposal to state which part of the vision it advances. When a self service feature is proposed, the test is whether it shortens the path to a suitable appointment for patients who struggle with phone booking, not whether the feature is modern or cheap to build. Repeated use teaches stakeholders that the vision is a working filter. Within two meeting cycles, people begin bringing proposals already mapped to the vision, which reduces late surprises and protects scarce analysis time for genuine trade offs.

Judge promotion by whether proposals arrive already mapped to the vision, rather than by how many posters were printed.

### Keeping the vision current is a managed activity

**Keeping the vision current is a managed activity**: A vision written at initiation goes stale when regulations, funding, demand patterns, or organisational priorities change. Keeping it current means reviewing it at stage gates and after significant external events, then recording what stayed the same and what wording changed. If empty slot reduction stops mattering because waiting lists become the binding constraint, the vision should shift toward waiting time and say so openly. Silent drift is the danger: teams keep building toward the old sentence while leadership quietly expects the new one. A dated vision line in the project record, reviewed each quarter, prevents that drift and gives new joiners the current reason for the work.

Judge currency by the review date on the vision statement, not by confidence in the original workshop.

### Misunderstanding usually traces to a hidden root cause

**Misunderstanding usually traces to a hidden root cause**: When stakeholders repeat the vision differently, the gap rarely comes from carelessness. The usual causes are an outcome word that means different things to different groups, a beneficiary left implicit, or a measure nobody owns. Breaking the situation down means interviewing the parties who disagree, comparing their repeats word by word, and naming the exact term that diverged. In one clinic, sooner meant sooner on the phone, while in another it meant sooner clinically. Once the divergence is named, the manager rewrites that term with a shared definition and a clinic agreed measure. Treating the symptom with more communication repeats the confusion; fixing the root term removes it.

Judge diagnosis by whether you can point to the single term or measure where the repeats diverged.


## Aligning the team around one outcome

Build the shared vision record for the hospital scheduling project and test it against the disputed self service proposal.

1. Collect the three existing vision wordings and list every outcome, beneficiary, and measure each one claims.
2. Draft one vision sentence with beneficiary, outcome, measure, and time horizon, then read it aloud to one person from each clinic group.
3. Rewrite any term the readers interpret differently, adding the shared definition beside the sentence in the project record.
4. Map the self service proposal to the vision in two lines: the outcome it advances and the measure that would move.
5. Put the vision line, its review date, and its owner at the top of the steering pack template.
6. Record the steering decision on the proposal against the vision, so the filter is seen to work in public.

```text
vision: patients in every clinic get a suitable appointment sooner
measure: empty slots down 50 percent within 6 months
owner: project manager, reviewed at each steering meeting
proposal test: self service booking for patients who struggle by phone
decision rule: approve only if the appointment measure improves
```

At each steering meeting, compare the empty-slot measure with the same baseline and report it across all nine clinics, not only as a regional total. A regional improvement can hide a clinic where access worsened, so the owner should show both the aggregate result and the clinic-level pattern before asking the group to scale self service. The proposal is not successful merely because the feature shipped or bookings moved online. The decision record should state whether the agreed measure moved, which patients benefited, and what accessibility or phone support evidence remains open. If the six-month target is missed, review the wording and assumptions with clinic representatives before changing the vision; do not lower the target just to describe delivery as success.

| Vision element | Good form | Failure form |
|---|---|---|
| Outcome | Fewer empty slots, shorter waits | New scheduling software delivered |
| Beneficiary | Patients in all nine clinics | Users, unnamed |
| Measure | Empty slots down 50 percent in 6 months | Success defined at launch only |

## Common missteps to avoid

- **Writing the vision as a product list.** Features cannot settle priority disputes because each group imagines a different product behind them.
- **Treating promotion as a launch event.** A vision used once at kickoff has no force when the first contested decision arrives.
- **Letting the vision drift silently.** Teams build toward old wording while leaders expect new outcomes, and both sides feel betrayed.
- **Repeating communication when terms diverge.** More messages with the same ambiguous word deepen the misunderstanding.
- **Leaving the measure unowned.** Nobody watches the number, so nobody notices when the vision stops matching reality.

:::predict Midway through a hybrid rollout, a sub-team optimizes its sprint velocity by skipping accessibility checks that belong to the shared product vision. What should the project manager revisit first?
Revisit the shared vision and Definition of Done with the whole team so local efficiency targets stay anchored to the customer outcome everyone agreed to deliver.
:::

:::warning Keep vision statements testable
A slogan that cannot resolve a real trade-off between scope, speed, and quality fails when delivery pressure rises. Anchor the vision in measurable success criteria and revisit it whenever sponsors, regulations, or key AI assumptions shift.
:::

:::exam-lens What the July 2026 ECO tests
- State beneficiary, outcome, measure, and horizon in one sentence a stakeholder can repeat.
- Use the vision as the opening test for every contested proposal, in public.
- Review the vision at gates and after major external change, and date the change.
- When repeats diverge, find the exact term or measure that caused it and fix that term.
:::
