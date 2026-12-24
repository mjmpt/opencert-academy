---
id: pmp-l-ppl-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-ppl-8]
lang: en
title: "Plan and manage communication"
summary: "Define a communication strategy with feedback loops and reports matched to audience needs."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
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
A regional rail operator introduces a new rostering system for 640 drivers and guards. Depot managers need rosters two weeks ahead. Union representatives need duty change patterns four weeks ahead. Drivers need personal notifications at least 48 hours before a changed duty. The project team meanwhile emails a weekly PDF that nobody opens, holds meetings drivers cannot attend during shifts, and discovers a serious misunderstanding about weekend duties only from a union grievance. The project manager must design a communication strategy per audience, build feedback loops that actually return answers, and produce reports each audience uses rather than files.
:::

## Communication planning and channel discipline

### Strategy starts from audience decisions, not from channels

**Strategy starts from audience decisions, not from channels**: A communication strategy exists to get the right information to each audience in time for the decisions they must make. Depot managers decide rosters, union representatives negotiate duty patterns, and drivers plan family life around changed duties. Each decision dictates content, lead time, and channel: managers need a planning pack two weeks ahead by email and system access, union representatives need aggregated duty patterns four weeks ahead in a formal pack, and drivers need personal notifications 48 hours ahead by text message and depot board. Starting from channels produces the weekly PDF nobody opens. Starting from decisions produces a matrix the manager can audit: audience, decision, content, lead time, channel, owner, and feedback route.

Judge a strategy by whether every entry ties an audience to a dated decision it must make.

### Transparency and collaboration need two way channels

**Transparency and collaboration need two way channels**: Broadcast communication breeds rumour when audiences cannot ask questions or challenge content. The rostering strategy pairs each outbound channel with a return path: depot managers comment in the planning system on roster feasibility, union representatives raise pattern concerns in a scheduled monthly session, and drivers reply to short codes on text messages or raise issues with depot champions. Collaboration also means co producing content where audiences hold expertise, such as drivers reviewing notification wording for clarity before launch. Two way design costs effort upfront and saves grievances later, because problems arrive as structured feedback rather than as formal complaints discovered weeks late.

Judge transparency by whether each audience has a working return path that produces a logged response.

### Feedback loops must close visibly and quickly

**Feedback loops must close visibly and quickly**: A feedback loop is complete only when the sender learns what happened to their input. The project manager sets response norms per channel: planning comments answered within two working days, driver short code queries answered same shift, union pattern concerns answered in the monthly session with written minutes. Loop closure is logged and sampled in the weekly review. When drivers flagged weekend duty wording as misleading, the text template changed within the week and a correction notice went to all depots citing the driver feedback. Visible closure teaches audiences that feedback works, which increases both honesty and volume of useful input.

Judge a loop by the percentage of inputs answered within the stated norm, sampled weekly.

### Reporting requirements and governance shape the products

**Reporting requirements and governance shape the products**: Reports serve governance when they match sponsor decisions and audit needs: a monthly steering pack with milestone status, budget variance, top risks, and decisions required, produced to a fixed template on a fixed date. Operational reports serve shifts: the depot planning pack is daily and exception based, listing only rosters that changed. Supporting governance processes means the project manager keeps the communication matrix, distribution lists, and report templates under version control in the project record, so an auditor or a successor can reproduce who was told what, and when. Alignment matters in both directions: stakeholder reports are shaped to audience needs, and governance evidence is shaped to audit needs, from the same underlying project data.

Judge reports by whether each has a named decision audience, a fixed template, and a versioned record.


## Keeping messages timely and verifiable

Design the communication strategy, feedback loops, and reporting products for the rail rostering rollout.

1. Build the audience decision matrix: audience, decision, content, lead time, channel, owner, feedback route.
2. Set lead times from the decisions: union patterns 4 weeks, depot packs 2 weeks, driver notice 48 hours.
3. Attach a return path to every outbound channel, with a named owner and a response norm in hours or days.
4. Co produce the driver notification wording with driver representatives and test short code replies before launch.
5. Create two report products: the monthly steering pack for governance and the daily exception pack for depots.
6. Sample loop closure in the weekly review and publish the answer rate and any template changes made.

```text
communication matrix (extract)
union representatives: duty patterns, 4 weeks ahead, formal pack, monthly session, answer in minutes
depot managers: roster pack, 2 weeks ahead, system plus email, comment in system, answer 2 days
drivers: personal change notice, 48 hours ahead, text message, short code reply, answer same shift
steering pack: monthly, fixed template, decisions page first
loop sample week 6: 94 percent answered within norm
```

The matrix replaces the unread weekly PDF with decision timed products per audience. Lead times come from the decisions each group must make, not from the project convenience. The loop sample proves feedback closes within stated norms, and the driver wording correction shows the loop changing content in public. Governance gets its fixed monthly pack while depots get a daily exception list they will actually open.

| Audience | Decision supported | Lead time |
|---|---|---|
| Union representatives | Pattern negotiation | 4 weeks |
| Depot managers | Roster planning | 2 weeks |
| Drivers | Personal planning | 48 hours |

## Where project plans break down

- **Starting from channels.** A weekly PDF designed for senders convenience reaches nobody decision in time.
- **Broadcast with no return path.** Misunderstandings surface as grievances instead of feedback.
- **Feedback collected, never closed.** Audiences learn input disappears and stop sending it.
- **One report for everyone.** Governance needs decisions, depots need exceptions, and drivers need personal notice.
- **Unversioned distribution lists.** Auditors and successors cannot reproduce who was told what and when.

```oca-walkthrough
{
  "id": "pmp-l-ppl-8-comm-planning",
  "mode": "flow",
  "platform": "PMI Communication Management",
  "title": "Targeted project communication feedback loop",
  "caption": "Turning raw project data into audience-appropriate messages with confirmed understanding.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "aud",
      "label": "Audience Needs",
      "sub": "Who needs what & when"
    },
    {
      "id": "fmt",
      "label": "Method & Channel",
      "sub": "Push, pull, interactive"
    },
    {
      "id": "send",
      "label": "Deliver Message",
      "sub": "Clear, concise, factual"
    },
    {
      "id": "fb",
      "label": "Confirm Receipt",
      "sub": "Feedback loop"
    }
  ],
  "steps": [
    {
      "label": "1. Define Audience Needs",
      "note": "Determine exact information needs, frequency, and format for sponsors, team members, and external partners.",
      "activeNodes": [
        "aud"
      ]
    },
    {
      "label": "2. Pick Channel",
      "note": "Use interactive meetings for complex decisions, push updates for alerts, and pull repositories for detailed reports.",
      "activeNodes": [
        "fmt"
      ]
    },
    {
      "label": "3. Craft & Send",
      "note": "Tailor detail level to the decision maker without burying key risks inside jargon.",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "4. Confirm Understanding",
      "note": "Verify key takeaways and actions were received and understood, adjusting the communication plan if confusion recurs.",
      "activeNodes": [
        "fb"
      ]
    }
  ]
}
```

:::predict An executive sponsor complains they missed a critical vendor slip buried on page four of a detailed weekly engineering PDF. What communication update fixes this?
Adjust the communication management plan to match audience needs: deliver a concise one-page executive summary highlighting red/amber variances, decisions required, and owner dates via push update, while linking the detailed technical report inside a shared pull repository.
:::

:::warning Confirm understanding, not just delivery
Sending an email proves transmission, not comprehension. For high-impact scope, compliance, AI governance, or schedule messages, use interactive confirmation asking affected leads to restate next actions, dates, and dependencies in their own words.
:::

### Make the rail communication matrix operational

For the next rostering release, the communications lead owns one versioned matrix rather than sending the same weekly PDF to every audience. The union representatives receive proposed duty patterns four weeks ahead through the formal pack, with a monthly session and written minutes as their return path. Depot managers receive the roster pack two weeks ahead in the scheduling system and by email; comments are assigned to a named depot-planning owner, with a two-working-day response norm. Each driver receives an individual change notice at least 48 hours before the change, with a short-code reply that the duty manager checks during the same shift.

The decision evidence is not simply a sent timestamp. The communications lead samples whether each channel produced a response within its stated norm and records the week-six result of 94 percent. The remaining six percent is reviewed by audience and reason; a missed response from a depot that must publish a roster is escalated before the two-week planning window closes. A driver reply that indicates a misunderstanding is routed to the duty manager that shift, not left in a general mailbox. Union pattern concerns are answered in the monthly session and captured in minutes so the negotiation record is reproducible.

The programme manager owns the monthly steering pack, which uses a fixed template with milestone status, budget variance, top risks, and decisions required. The depot product stays daily and exception-based, listing only roster changes. The comms owner reviews distribution lists and templates weekly, versions each change, and records the source of any wording correction. In week six, drivers reported that the weekend-duty text was misleading. The owner changed the template within the week and sent a correction to all depots with the reason attached. This is a closed loop because the audience can see the effect of its feedback.

A release is ready only when the three lead times are met, every outbound channel has a staffed return path, and the open responses have named owners. If the short-code service has not been tested or the depot comments have no assigned owner, the project should fix that gap before sending the notices. The one-page steering summary can point to the detailed pack in the shared repository, but it should put the vendor slip, variance, required decision, and owner date on the first page so an executive does not have to discover a critical issue on page four.

:::exam-lens What the July 2026 ECO tests
- Design communication from audience decisions, with lead times those decisions require.
- Pair every outbound channel with an owned return path and a stated response norm.
- Close loops visibly by logging answers and changing content when feedback warrants it.
- Produce fixed template reports for governance and tailored products for operational audiences.
:::
