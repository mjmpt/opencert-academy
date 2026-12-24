---
id: pmp-l-prc-10
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-10]
lang: en
title: "Manage project closure: approval and transition"
summary: "Obtain completion approval, validate transition readiness, and close activities cleanly."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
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
A city archives service digitises forty years of council records across two phases. Phase one ends with scanning complete and the public portal live. Phase two, metadata enrichment, depends on phase one outputs but has separate funding. The sponsor asks whether phase one is closed. The supplier claims completion. The archive operations team has not yet hired the two staff to run the portal. The catalogue metadata handover format was never agreed. The project manager must determine closure criteria, obtain stakeholder approval of completion, validate readiness for transition to operations and phase two, and conclude procurement, financial, and learning activities properly.
:::

## Formal acceptance, transition and closure

### Closure criteria are agreed before completion is claimed

**Closure criteria are agreed before completion is claimed**: Determining criteria to close a project or phase means defining, in advance, what done means: deliverables accepted, defects below threshold, documentation complete, financial reconciliation finished, and transition owners named. The digitisation phase one criteria were never written, so completion became an argument between scanning counts and operational readiness. Written criteria convert the closure meeting into a verification exercise. Criteria also distinguish phase closure from project closure: phase one can close with portal live and metadata format agreed as the phase two entry condition, without pretending the whole programme finished. Agreeing criteria early is what prevents closure becoming a negotiation held hostage by whoever fears signing.

Judge criteria by whether done conditions per deliverable type were written before completion was claimed.

### Stakeholder approval is recorded against the criteria

**Stakeholder approval is recorded against the criteria**: Obtaining stakeholder approval means the roles holding acceptance rights sign completion evidence: the sponsor for business outcomes, operations for supportability, and users or their representatives for usability. Phase one approval records portal acceptance by the archive service, sponsor confirmation of scanning volumes against contract, and operations acceptance of the support model once staffing is funded. Dissent is recorded with conditions rather than blocking indefinitely: operations signs with the staffing hire as a tracked condition and date. Recorded approval protects everyone later, because disputes about what was accepted eighteen months afterwards resolve against the signed criteria and evidence, not against memory.

Judge approval by whether dated signatures from each acceptance right holder attach to the criteria evidence.

### Transition readiness is validated, not assumed

**Transition readiness is validated, not assumed**: Validating readiness for transition tests whether the receiving team or next phase can actually take over. The portal transition fails readiness on two counts: unfilled operator posts and an unagreed metadata format for phase two enrichment. Readiness validation uses checklists and rehearsals: operations staff run the portal support playbook, phase two team consumes a sample metadata batch in the agreed format. Gaps found become closure conditions with owners and dates, escalated to the sponsor when they block transition. Declaring transition ready on supplier completion alone transfers risk invisibly to operations, where it surfaces as service failure attributed to the wrong team.

Judge readiness by whether receivers performed the work in rehearsal, not by whether documents were handed over.

### Closure concludes procurement, finance, resources, and learning

**Closure concludes procurement, finance, resources, and learning**: Concluding activities closes every open thread: supplier contracts settled with final acceptance and payment, financial accounts reconciled with actuals against baseline, resources released with thanks and records complete, and lessons learned captured while memory is fresh. The digitisation closure settles scanning invoices against accepted batches, releases the scanner contract, archives project records accessibly, and holds a retrospective whose actions feed the organisational process assets for phase two. Open threads left at closure become expensive archaeology later. A closure checklist owned by the project manager, reviewed at the approval meeting, ensures the project ends as a managed conclusion rather than a team dispersing while loose ends invoice themselves for years.

Judge closure by whether contracts, accounts, resources, records, and lessons all show concluded status with owners.


## Completing contracts, archives and lessons learned

Close digitisation phase one against written criteria, with transition validation for operations and phase two.

1. Write phase closure criteria per deliverable type, distinguishing phase completion from programme completion.
2. Verify each criterion against evidence and list gaps with owners before the approval meeting.
3. Rehearse portal operations with the receiving team and test a metadata sample with the phase two team.
4. Obtain dated approval from sponsor, operations, and user representatives against the criteria evidence.
5. Settle supplier contract and payments against accepted batches, reconcile final accounts, release resources.
6. Archive records, hold the retrospective, and transfer lessons into organisational process assets.

```text
closure checklist (extract, phase 1)
criteria met: scanning volumes accepted, portal live, defects below threshold
conditions: 2 operator posts to fill by month 2, metadata format agreed day 30
approval: sponsor signed, operations signed with staffing condition, users accepted
transition rehearsal: support playbook run, metadata sample consumed by phase 2 team
concluded: supplier settled, accounts reconciled, records archived, retrospective held
```

The checklist shows closure as verification rather than ceremony. Conditions are explicit and dated, so operations staffing risk is owned before go live pressure peaks. The transition rehearsal proves receivers can operate and consume, which documents alone never prove. Financial and procurement conclusion sits beside approval, preventing the common tail where a closed project keeps generating invoices and record requests for years.

| Closure element | Evidence | Status |
|---|---|---|
| Deliverables | Accepted volumes, live portal | Criteria met |
| Transition | Rehearsal with receivers | 2 conditions dated |
| Closeout | Supplier and accounts settled | Concluded, lessons filed |

## Common missteps to avoid

- **Completion by announcement.** Supplier claims and sponsor optimism substitute for criteria verification.
- **Approval without evidence.** Signatures detached from criteria protect nobody in later disputes.
- **Transition assumed ready.** Receivers discovering gaps at handover convert closure into service failure.
- **Loose ends at dispersal.** Open contracts and accounts invoice themselves long after the team leaves.
- **Lessons skipped.** Retrospective value decays within weeks while the next phase repeats the errors.

```oca-walkthrough
{
  "id": "pmp-l-prc-10-closure-flow",
  "mode": "flow",
  "platform": "PMI Project Closure",
  "title": "Structured project closure and transition sequence",
  "caption": "Ensuring formal acceptance, clean contract closeout, operations handover, and lessons archived.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "acc",
      "label": "Formal Acceptance",
      "sub": "Verify criteria met"
    },
    {
      "id": "ops",
      "label": "Handover",
      "sub": "Transition to ops"
    },
    {
      "id": "proc",
      "label": "Close Contracts",
      "sub": "Final payments & release"
    },
    {
      "id": "ll",
      "label": "Archive & Lessons",
      "sub": "Update org assets"
    }
  ],
  "steps": [
    {
      "label": "1. Confirm Acceptance",
      "note": "Obtain signed deliverable acceptance from the sponsor or customer against agreed criteria.",
      "activeNodes": [
        "acc"
      ]
    },
    {
      "label": "2. Transition Ownership",
      "note": "Hand documentation, runbooks, and support responsibilities cleanly to operations.",
      "activeNodes": [
        "ops"
      ]
    },
    {
      "label": "3. Close Procurement & Team",
      "note": "Settle vendor invoices, archive records, and release team members formally.",
      "activeNodes": [
        "proc"
      ]
    },
    {
      "label": "4. Capture Lessons",
      "note": "Record successes, pitfalls, and AI/process metrics in the lessons learned repository.",
      "activeNodes": [
        "ll"
      ]
    }
  ]
}
```

:::predict A project finishes its final technical milestone and the team celebrates, yet two vendor contracts remain open and the operations team has never received runbooks. Is the project closed?
No. Formal closure requires **signed customer acceptance**, completed **operations handover**, **closed procurements** and final payments, **released team resources**, archived project records, and documented **lessons learned**.
:::

:::warning Run closure even on canceled projects
If a sponsor terminates a project early because external market conditions shifted, still execute formal closure to archive work products, settle supplier obligations cleanly, capture why the stop decision happened, and release staff properly.
:::

### Auditing closure readiness systematically

Use a short closure checklist covering deliverable acceptance, open defect disposition, operations training, vendor invoice settlement, contract closure, archive indexing, access revocation, team recognition, and lessons-learned capture. Walking every item explicitly prevents lingering open charges or unowned support work from resurfacing months after launch.

### Close phase one with dated transition conditions

The project manager owns the phase closure checklist and evidence pack. The sponsor owns the business acceptance decision, archive operations owns operational readiness, and the phase two lead owns acceptance of the metadata handoff. The supplier’s claim that scanning is complete is not enough: the sponsor verifies accepted scan volumes against contract evidence, users confirm the portal outcome, and operations rehearses the support playbook. The metadata format must be agreed and a sample batch consumed by phase two before the handoff is called ready. Any exception is written as a condition with an owner and date, not hidden inside a general approval.

The approval packet records that the sponsor signed, users accepted, and operations signed with the staffing condition. The two operator posts remain due by month two, and the metadata format remains due by day 30. Operations reports staffing and rehearsal evidence; the phase two lead records whether the sample imports in the agreed format; procurement and finance record accepted batches, final invoice reconciliation, and supplier settlement. The project manager closes phase one only when the written criteria are met or the authorized approver has accepted each dated condition. The transition owner confirms the support route, access, records location, and escalation contact. A final audit checks that project records are indexed, accounts reconciled, resources released, and retrospective actions assigned before the team disperses. If a condition misses its date, the sponsor reviews the impact and ownership rather than letting an incomplete transition silently become business as usual.

:::exam-lens What the July 2026 ECO tests
- Define closure criteria per deliverable before completion is claimed.
- Record acceptance approval from each right holder against criteria evidence.
- Validate transition by rehearsal with receivers, with gaps as dated conditions.
- Conclude procurement, finance, resources, records, and lessons on one checklist.
:::
