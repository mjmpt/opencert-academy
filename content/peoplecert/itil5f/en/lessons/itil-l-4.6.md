---
id: itil-l-4.6
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.6]
lang: en
title: "The continual improvement model"
summary: "Explain the continual improvement model and its role across the value system."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["continual improvement model's step-by-step approach", "Continual improvement"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Telecom Retail Recurring-Failure Cycle
A telecom retailer runs one big "service excellence burst" every autumn. Teams scramble to patch the loudest executive complaint, declare victory at launch, and disband. Six months later, the exact same checkout and provisioning failures return because nobody measured a starting baseline, nobody checked whether live metrics actually moved, and nobody owned sustaining the gain. Replacing annual bursts with permanent **Continual Improvement** requires applying the **ITIL Continual Improvement Model** as a closed, repeating loop across the entire Value System.
:::

## Walking the seven steps of the Continual Improvement Model

The **ITIL Continual Improvement Model** provides a structured, repeatable sequence that scales from a single help-desk queue fix up to an enterprise transformation:

```oca-walkthrough
{
  "id": "itil-l-4-6-ci-model",
  "mode": "flow",
  "platform": "ITIL (Version 5) Continual Improvement Model",
  "title": "The seven-step Continual Improvement loop from vision to sustained momentum",
  "caption": "Improvement starts with strategic vision and an honest baseline, verifies real movement against targets, and locks gains into daily habits before starting the next cycle.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "vis", "role": "Step 1", "label": "What is the vision?" },
    { "id": "now", "role": "Step 2", "label": "Where are we now?" },
    { "id": "tgt", "role": "Step 3", "label": "Where do we want to be?" },
    { "id": "plan", "role": "Steps 4-5", "label": "Plan & Take action" },
    { "id": "chk", "role": "Steps 6-7", "label": "Verify & Keep momentum" }
  ],
  "edges": [
    { "from": "vis", "to": "now", "label": "align goals" },
    { "from": "now", "to": "tgt", "label": "baseline gap" },
    { "from": "tgt", "to": "plan", "label": "owned actions" },
    { "from": "plan", "to": "chk", "label": "live check -> repeat" }
  ],
  "steps": [
    {
      "label": "1. Clarify strategic intent (What is the vision?)",
      "note": "Link the improvement directly to business vision, mission, goals, and stakeholder value so local tweaks do not undermine broader strategy.",
      "activeNodes": ["vis"],
      "states": { "vis": "Vision aligned" },
      "badge": "Prevents chasing the loudest complaint blindly"
    },
    {
      "label": "2. Measure an honest baseline (Where are we now?)",
      "note": "Perform objective baseline assessments of current outcomes, cost, risk, and experience before changing anything; without a baseline, progress cannot be proven.",
      "activeNodes": ["vis", "now"],
      "activeEdge": "vis->now",
      "states": { "now": "Baseline recorded" },
      "badge": "Opinions without baselines cannot verify improvement"
    },
    {
      "label": "3. Set measurable target states (Where do we want to be?)",
      "note": "Define concrete, measurable targets (CSFs and KPIs) and a realistic time horizon representing genuine value improvement.",
      "activeNodes": ["now", "tgt"],
      "activeEdge": "now->tgt",
      "states": { "tgt": "Measurable target" },
      "badge": "Targets are explicit hypotheses to test"
    },
    {
      "label": "4. Build the plan and take action (Steps 4 and 5)",
      "note": "Prioritize specific actions with named owners and funding, then execute iteratively through normal governance and change practices.",
      "activeNodes": ["tgt", "plan"],
      "activeEdge": "tgt->plan",
      "states": { "plan": "Executed iteratively" },
      "badge": "Launch date alone does not prove improvement"
    },
    {
      "label": "5. Verify results and sustain momentum (Steps 6 and 7)",
      "note": "Compare post-change live metrics against the baseline (Did we get there?). Celebrate verified gains, lock them into daily procedures, or revise targets/actions and feed the next loop (How do we keep the momentum going?).",
      "activeNodes": ["plan", "chk"],
      "activeEdge": "plan->chk",
      "states": { "chk": "Verified & sustained" },
      "badge": "Closes the loop so old failures do not creep back"
    }
  ]
}
```

## Why baseline discipline and honest target checks matter

Two steps separate real Continual Improvement from annual improvement theatre:

| Model checkpoint | What disciplined teams do | What breaks when skipped |
|---|---|---|
| **Step 2: Baseline (`Where are we now?`)** | Capture dated, verifiable current-state metrics (restoration time, defect rate, customer complaints, cost) | Teams argue endlessly after launch over whether performance actually improved |
| **Step 6: Verify (`Did we get there?`)** | Measure live production performance after bedding-in and compare objectively to baseline and target | Teams celebrate project go-live while customer failures continue unchanged |
| **Step 7: Momentum (`How do we keep the momentum going?`)** | Embed verified changes into standard procedures, share wins openly, and log remaining gaps in the **Continual Improvement Register (CIR)** | Old habits return within six months once the project team disbands |

Sometimes **Step 6 (`Did we get there?`)** reveals that the original target itself was unrealistic or overtaken by new market conditions. Revising the target explicitly with documented evidence is disciplined adaptation, whereas silently moving goalposts without recording the comparison violates the model.

### Walking the telecom checkout failure through all seven steps

To replace autumn emergency bursts with steady progress, the telecom retail service owner walks one concrete problem, repeated checkout and SIM-provisioning failures, through every step of the Continual Improvement Model:
1. **What is the vision?**: Align with the retail strategy of reliable self-service order completion so customers activate SIMs cleanly without flooding support lines.
2. **Where are we now?**: Measure two weeks of live telemetry before touching code: 11.4% checkout failure rate, 38% provisioning delays over two hours, and 620 weekly support calls traced to ambiguous error codes.
3. **Where do we want to be?**: Set a 90-day measurable target: cut checkout failures below 3%, keep provisioning under 15 minutes for 98% of orders, and halve provisioning support calls without raising fraud risk.
4. **How do we get there?**: Prioritize three concrete actions in the **Continual Improvement Register (CIR)** (fixing address validation, clarifying payment-retry errors, and automating provisioning status alerts), each with a named owner and change window.
5. **Take action**: Deploy the three fixes iteratively across standard Change Enablement windows, sampling error logs after each release rather than waiting for one big autumn rollout.
6. **Did we get there?**: Measure live traffic for four weeks post-change. Checkout failures drop to 2.7% and provisioning calls fall by 54%, proving the improvement against the dated Step 2 baseline.
7. **How do we keep the momentum going?**: Update the checkout support runbook and automated regression tests, share the verified result with retail ops, and promote the next highest-impact CIR item (SIM-swap verification friction).

## Continual Improvement operates across the whole Value System

Continual Improvement is not a single isolated team. Every component of the ITIL Value System (Governance, Value Chain activities, Management Practices, and services) feeds evidence into a prioritized **Continual Improvement Register (CIR)** with named owners and review cadence, ensuring steady incremental progress rather than sporadic crisis bursts.

To prevent the **CIR** from turning into a forgotten wish list, run a brief bi-weekly review checking three simple questions:
- Which active CIR items moved toward their measurable Step 3 target this cycle?
- Which completed changes still need Step 6 verification against their Step 2 baseline before closing?
- Which emerging incident trends, audit findings, or customer complaints merit adding as new ranked CIR entries?

### Preventing the return of autumn "improvement bursts"

Why do episodic improvement drives fade within six months? Because temporary task forces bypass normal operational ownership, never update standard runbooks, and disband right after launch day. In contrast, embedding Step 7 (**How do we keep the momentum going?**) requires locking three permanent habits into daily operations:
1. **Standardize verified changes into daily procedures**: After checkout failures drop to 2.7%, update automated CI/CD regression checks, support scripts, and supplier validation rules so future code releases cannot reintroduce the old address-validation bug.
2. **Publish before-and-after evidence openly**: Sharing the Step 2 baseline beside the Step 6 verified drop in support calls builds credibility with retail leadership and motivates frontline teams to submit practical CIR ideas.
3. **Retire stale CIR items honestly**: If market priorities shift or an improvement proves ineffective at Step 6, close or re-scope the entry transparently with recorded rationale instead of letting stale items clog the register.

### Linking Continual Improvement to everyday service practices

Notice that Continual Improvement never works as a detached quarterly workshop. Incident Management supplies recurring failure counts, Problem Management supplies root-cause trends, Change Enablement provides safe deployment windows, and Service Level Management supplies consumer experience feedback. Together, those inputs keep the **Continual Improvement Register** grounded in live operational evidence rather than executive guesswork.

:::predict Predict before checking: a telecom team skips measuring baseline provisioning error rates to save two weeks, deploys a new order screen, and declares a "major improvement" because checkout staff feel the new form looks cleaner. Which two steps of the Continual Improvement Model were broken?
**Step 2 (`Where are we now?`, baseline assessment)** and **Step 6 (`Did we get there?`, objective post-change verification against the baseline and target).** Subjective launch-day impressions cannot prove measurable improvement without before-and-after evidence.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-4.6 checkpoints
- Know all **seven steps** of the Continual Improvement Model in exact order:
  1. *What is the vision?*
  2. *Where are we now?*
  3. *Where do we want to be?*
  4. *How do we get there?*
  5. *Take action*
  6. *Did we get there?*
  7. *How do we keep the momentum going?*
- Demand **baseline evidence** before changes and **verified live outcome comparison** after changes rather than launch-day celebration.
- Use a maintained **Continual Improvement Register (CIR)** with named owners and recurring review rhythm to sustain gains across the entire Value System.

### Differentiating similar exam options on itil-4.6

Exam questions on the Continual Improvement Model test exact step sequencing and evidence discipline:
- Reject options jumping directly from complaint to solution (`Take action`) without clarifying strategic fit (**Step 1**) or measuring an objective **baseline** (**Step 2**).
- Reject options declaring improvement complete on go-live day or on subjective user impressions; demand post-implementation measurement against the starting baseline (**Step 6: Did we get there?**).
- Prefer options that embed verified gains into daily standards and feed the next cycle through a prioritized **Continual Improvement Register** (**Step 7: How do we keep the momentum going?**).
:::
