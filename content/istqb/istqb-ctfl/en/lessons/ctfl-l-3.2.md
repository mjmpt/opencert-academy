---
id: ctfl-l-3.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.2]
lang: en
title: "Feedback and the review process: activities, roles, review types, and success factors"
summary: "Apply early stakeholder feedback practices, walk through the five generic review process activities, distinguish the six principal review roles, compare four review types by formality and purpose, and recognize what makes reviews succeed."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/about-pull-request-reviews
    title: "About pull request reviews (GitHub Docs)"
    checked: '2026-12-30'
    expect:
      - pull request
      - review
      - approve
      - request changes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief A clinical alert redesign built without nurses in the room
A hospital software team builds a medication dosage alert screen over three sprints using an old specification document. On demo day, clinical nurses point out that critical red banners look identical to routine stock warnings and take four clicks to dismiss during an emergency. Because stakeholders gave no feedback while mockups and prototypes were drafted, the team loses an entire release cycle reworking the interface and retesting regulatory workflows.
:::

## Benefits of early and frequent stakeholder feedback (FL-3.2.1)

Building software without regular stakeholder checkpoints exposes teams to a predictable chain of failures: misunderstood needs, wasted engineering effort, late rework, missed deadlines, team friction, and occasionally outright project cancellation. Early and frequent feedback closes the gap between what the team assumes and what stakeholders actually require.

When stakeholders review specifications, wireframes, user stories, API contracts, and working increments continuously throughout the SDLC, organizations gain concrete operational benefits:

- **Earlier visibility of quality problems**: Potential defects, missing edge cases, and usability flaws surface while artifacts are cheap to revise.
- **Prevention of requirement misunderstandings**: Ambiguous phrasing is resolved through dialogue instead of silent guesswork during coding.
- **Faster handling of changing needs**: When regulations, market priorities, or customer expectations shift, frequent touchpoints help teams absorb and implement changes early.
- **Shared product understanding**: Developers and testers learn the business intent behind features rather than treating tickets as isolated checklists.
- **Focus on highest value and risk**: Continuous input directs limited engineering capacity toward features delivering the greatest stakeholder value and mitigating the most critical risks.

Feedback works best as a steady rhythm rather than a single end-of-project sign-off. In Agile contexts, backlog refinement, sprint reviews, and rapid mockup walkthroughs complement formal verification reviews for regulated deliverables.

## The generic review process (FL-3.2.2)

The **ISO/IEC 20246** standard defines a flexible five-activity review framework. Teams tailor the rigor of each activity to match their context: a quick pull request review keeps planning minimal, whereas a safety-critical inspection executes every step formally with documented exit criteria and metrics. Large work products are often split across multiple review cycles so reviewers stay focused.

Step through the five generic review activities below:

```oca-walkthrough
{
  "id": "ctfl-l-3-2-review-flow",
  "mode": "flow",
  "platform": "ISO/IEC 20246 Review Process",
  "title": "Five activities of the generic review process",
  "caption": "Every review scales these five sequential activities from lightweight team checks to formal inspections.",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "nodes": [
    {"id": "plan", "label": "1. Planning", "sub": "Scope, goals, exit criteria"},
    {"id": "init", "label": "2. Review initiation", "sub": "Access, roles, readiness"},
    {"id": "indiv", "label": "3. Individual review", "sub": "Examine & log anomalies"},
    {"id": "comm", "label": "4. Communication & analysis", "sub": "Discuss, classify, decide"},
    {"id": "fix", "label": "5. Fixing & reporting", "sub": "Update artifact & report"}
  ],
  "steps": [
    {"label": "1. Planning", "note": "Define review scope, purpose, target work product, quality characteristics, focus areas, measurable exit criteria, reference standards, effort budget, and schedule.", "activeNodes": ["plan"]},
    {"label": "2. Review initiation", "note": "Verify readiness before work begins. Distribute the artifact and supporting references, confirm access permissions, and ensure every participant understands their assigned role.", "activeNodes": ["init"]},
    {"label": "3. Individual review", "note": "Each reviewer inspects the artifact independently using chosen techniques such as checklist-based or scenario-based reviewing, logging anomalies, recommendations, and questions.", "activeNodes": ["indiv"]},
    {"label": "4. Communication and analysis", "note": "Because logged anomalies are not automatically confirmed defects, participants discuss each item to assign status, ownership, and required action, then evaluate overall quality and follow-up needs.", "activeNodes": ["comm"]},
    {"label": "5. Fixing and reporting", "note": "The author or owner corrects accepted defects, records updated defect status, checks exit criteria, and publishes the review results and collected metrics to stakeholders.", "activeNodes": ["fix"]}
  ]
}
```

Notice the critical distinction in step 4: **not every logged anomaly is a real defect**. A reviewer might raise a question caused by missing context, a harmless style preference, or a misunderstood business rule. Communication and analysis separate actual defects from false alarms, decide who fixes each accepted item, and determine whether the artifact passes exit criteria or requires a follow-up review.

On modern engineering teams, pull request workflows mirror this exact cycle at smaller scale. Opening a pull request with a clear scope and linking requirements mirrors planning and initiation; reviewers commenting line by line perform individual review; threaded discussions requesting changes classify anomalies; approving after commits and checks pass completes fixing and reporting.

:::predict During individual review of a payment API specification, three reviewers independently flag a paragraph as unclear. Should the scribe immediately log it as three confirmed defects?
No. During individual review, reviewers log **anomalies, recommendations, and questions**. Confirming whether an anomaly is a real defect happens during **communication and analysis**, where duplicates are consolidated and the team assigns one clear status, owner, and required action.
:::

## Principal review roles and responsibilities (FL-3.2.3)

Clear role ownership prevents duplicated effort and awkward silence during meetings. The CTFL v4.0 syllabus highlights six core review roles:

| Role | Primary responsibilities | Key distinction or constraint |
|---|---|---|
| **Manager** | Decides what gets reviewed, allocates time and budget, monitors progress, and ensures review alignment with project priorities | Owns resource commitment, not meeting facilitation |
| **Author** | Creates the work product under review and fixes accepted defects after analysis | Cannot act as review leader or scribe in a formal inspection |
| **Moderator (facilitator)** | Runs the review meeting effectively, keeps discussion focused, manages time, and maintains a safe space where everyone can speak freely | Controls meeting dynamics without dominating technical critique |
| **Scribe (recorder)** | Collates anomalies gathered from reviewers and documents decisions, action items, and any newly discovered anomalies during meetings | Captures objective records rather than debating fixes |
| **Reviewer** | Inspects the work product independently and participates in analysis; may be a peer, subject matter expert, tester, or other stakeholder | Brings domain, technical, or user perspective |
| **Review leader** | Holds overall operational responsibility for the review, including selecting participants and scheduling when and where it takes place | Coordinates logistics and overall execution end to end |

More granular roles exist in **ISO/IEC 20246**, and on small teams one person may fill more than one role during informal reviews. Formal inspections deliberately separate responsibilities so the author never serves as the review leader or scribe, protecting objectivity and metric accuracy.

## Comparing the four review types (FL-3.2.4)

Reviews span a spectrum from casual desk checks to rigorously documented inspections. Selecting the right type depends on your objectives, SDLC model, process maturity, artifact complexity and criticality, regulatory obligations, audit trail requirements, available resources, domain risk, and organizational culture. Teams often review the same artifact twice: informally during early drafting and formally before baseline approval.

| Review type | Formality | Typical leader | Main objective(s) | Individual prep & outputs |
|---|---|---|---|---|
| **Informal review** | Lowest | None required (peer or buddy check) | Detect anomalies quickly and cheaply | No defined process; no mandatory documented output |
| **Walkthrough** | Low to moderate | **Author** | Evaluate quality, build confidence, educate reviewers, gain consensus, generate ideas, improve author skills, detect anomalies | Individual prep optional; notes or action items often recorded |
| **Technical review** | Moderate to high | **Moderator** (with technically qualified peers) | Gain consensus and make decisions on technical problems, plus detect anomalies, evaluate quality, generate ideas, and build confidence | Individual prep typical; decisions and defect logs documented |
| **Inspection** | Highest | Trained **review leader** / moderator (**never the author**) | Detect the **maximum number of anomalies**, evaluate quality, build confidence, and collect metrics to improve the SDLC and review process | Follows all 5 generic activities completely; formal entry/exit criteria, logs, and metrics required |

Notice the distinguishing anchors tested frequently on CTFL v4.0:

- **Walkthroughs are led by the author** and uniquely emphasize educating participants and explaining how an artifact works.
- **Technical reviews** involve technically qualified peers seeking **consensus and technical decisions** under a moderator.
- **Inspections** are the most formal, collect **process-improvement metrics**, follow every activity of the generic process, and prohibit the author from acting as review leader or scribe.
- **Informal reviews** have no mandatory documented output or rigid process steps, making them ideal for rapid feedback such as pair programming checks or ad hoc draft critiques.

:::warning Never use reviews to evaluate individual staff performance
If managers turn review defect counts into individual performance ratings, authors become defensive, reviewers pull punches to protect colleagues, and critical defects stay hidden. Review objectives must focus strictly on **improving the work product and the process**, never grading employees.
:::

## Success factors that make reviews effective (FL-3.2.5)

Following a checklist of activities alone does not guarantee useful reviews. Successful teams consistently reinforce nine enabling factors:

1. **Clear objectives and measurable exit criteria**: Define upfront what the review must accomplish (for example, zero open critical defects) and never include employee evaluation as an objective.
2. **Appropriate review type selection**: Match formality to objectives, work product type, risk level, participants, and organizational context instead of running heavy inspections for trivial edits.
3. **Small review chunks**: Break large specifications or code changes into bite-sized pieces so reviewers maintain focus during individual preparation and meetings.
4. **Actionable feedback to authors and stakeholders**: Close the loop promptly so teams learn from findings and improve future artifacts.
5. **Adequate preparation time**: Protect time on calendars for individual review; unprepared meetings devolve into slow group reading sessions.
6. **Active management support**: Leaders must budget real hours for reviews and respect release holds when exit criteria are unmet.
7. **Supportive organizational culture**: Embed reviews as a normal learning and improvement habit so raising questions feels safe and constructive.
8. **Role training for participants**: Train moderators to facilitate, scribes to log clearly, and reviewers to apply structured reading techniques.
9. **Skilled meeting facilitation**: Keep discussions constructive, time-boxed, and solution-oriented without slipping into unfocused design debates.

:::exam-lens High-yield traps in CTFL v4.0 Chapter 3.2
- Match **author-led** with **walkthrough**, **consensus on a technical problem with qualified peers** with **technical review**, and **maximum anomaly detection plus metrics with strict role separation** with **inspection**.
- Check who owns *what*: the **manager** decides what gets reviewed and assigns resources; the **review leader** decides who participates and schedules logistics; the **moderator** facilitates the meeting environment; the **scribe** records anomalies and decisions.
- Watch for trick answer choices stating that reviews measure developer performance, that individual preparation is mandatory for walkthroughs, or that all logged anomalies must be fixed immediately without analysis. All three are false.
- Remember the exact five activities in order: **planning**, **review initiation**, **individual review**, **communication and analysis**, **fixing and reporting**.
:::
