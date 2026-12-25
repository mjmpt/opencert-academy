---
id: itil-l-3.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
lang: en
title: "The product and service lifecycle"
summary: "Explain the lifecycle, its stages, and its iterative use in management decisions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Transit Platform Lifecycle Review
A public transport authority operates a passenger information platform that started five years ago as a small city pilot. Today, live bus timetables, disruption alerts, ticketing links, and accessibility notices come from four different suppliers, yet nobody can state which lifecycle stage governs each capability. Timetable updates require fast weekly releases, while accessibility and supplier procurement changes demand thorough assurance. Without a shared **product and service lifecycle** and clear iteration loops, every routine release feels like an ad-hoc crisis.
:::

## How the product and service lifecycle works iteratively

In ITIL Foundation (Version 5), the **product and service lifecycle** spans every stage from discovering a consumer need through design, acquire/build, transition, operate/deliver/support, continual improvement, and eventual retirement. Crucially, the lifecycle is **not a rigid one-way conveyor belt**: live operational feedback loops back into discovery, design, and build iteratively.

```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Iterative stages across the product and service lifecycle",
  "caption": "Stages overlap and iterate based on operational feedback and risk rather than running once in a rigid straight line.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "disc", "role": "Stage 1", "label": "Discover & Design" },
    { "id": "build", "role": "Stage 2", "label": "Acquire & Build" },
    { "id": "trans", "role": "Stage 3", "label": "Transition" },
    { "id": "ops", "role": "Stage 4", "label": "Operate, Deliver & Support" },
    { "id": "ret", "role": "Stage 5", "label": "Improve or Retire" }
  ],
  "edges": [
    { "from": "disc", "to": "build", "label": "validated scope" },
    { "from": "build", "to": "trans", "label": "operable release" },
    { "from": "trans", "to": "ops", "label": "readiness gate" },
    { "from": "ops", "to": "ret", "label": "live evidence" }
  ],
  "steps": [
    {
      "label": "1. Discover real demand and shape constraints",
      "note": "Validate passenger demand, accessibility laws, and funding scope before committing engineering or procurement spend.",
      "activeNodes": ["disc"],
      "states": { "disc": "Demand & design set" },
      "badge": "Wrong stage measures create wrong approvals"
    },
    {
      "label": "2. Acquire or build operable increments",
      "note": "Build timetable feed updates or procure partner modules with monitoring, runbooks, and rollback criteria included from day one.",
      "activeNodes": ["disc", "build"],
      "activeEdge": "disc->build",
      "states": { "build": "Increment built" },
      "badge": "Projects end; lifecycle accountability continues"
    },
    {
      "label": "3. Transition safely into live use",
      "note": "Match assurance speed to risk: fast automated checks for reversible weekly timetable updates; deeper readiness gates for major accessibility or contract changes.",
      "activeNodes": ["build", "trans", "ops"],
      "activeEdge": "trans->ops",
      "states": { "trans": "Gate passed", "ops": "Live service" },
      "badge": "Iteration speed matches reversibility and risk"
    },
    {
      "label": "4. Use live feedback to iterate or retire duplicate channels",
      "note": "Operating evidence routes back into Discover/Design for improvements, or triggers planned retirement of overlapping legacy alert channels.",
      "activeNodes": ["ops", "ret"],
      "activeEdge": "ops->ret",
      "states": { "ret": "Iterate or retire" },
      "badge": "Retiring redundant channels cuts cost and user confusion"
    }
  ]
}
```

## Matching iteration cadence to risk and reversibility

Iteration does not mean skipping governance or rushing high-risk changes without testing. It means selecting the right cycle length, evidence depth, and approval path for each class of work inside one continuous service frame. In the transit platform review, forcing weekly bus timetable updates through the same eight-week procurement board used for a ticketing supplier replacement wastes governance capacity and delays passengers. Equally dangerous, pushing a major accessibility layout change into production without screen-reader testing exposes the authority to legal failure and excludes riders.

Three practical criteria determine the right iteration speed for any lifecycle change:
1. **Reversibility**: Can the team roll back a timetable data import in five minutes without corrupting passenger records, or does the change alter physical hardware or binding supplier contracts?
2. **Consequence of failure**: Does an error confuse one bus stop notice briefly, or does it break statutory accessibility compliance or halt fare collection across the network?
3. **Feedback speed**: How quickly does live use reveal whether the change helped? Live passenger alert clicks arrive within hours, whereas supplier reliability patterns take weeks to verify.

Matching governance weight to these three criteria keeps fast updates fast while reserving deep readiness gates for high-consequence shifts.

| Lifecycle stage | Typical decision | Core evidence required | Iteration cadence example |
|---|---|---|---|
| **Discover & Design** | Is demand real? What outcome and boundaries fit? | Usage data, legal duties, feasibility, exclusions | Revisited continuously as live support themes arrive |
| **Acquire & Build** | Make, buy, or partner? Is it operable? | Total lifecycle cost, tests, runbooks, rollback plan | Weekly small builds for reversible timetable feeds |
| **Transition** | Are people, data, support, and partners ready? | Readiness gates, reconciled data, trained desk | Lightweight automated checks for low-risk updates; full gate for high-risk shifts |
| **Operate, Deliver & Support** | Are passengers achieving the outcome daily? | Outcome timeliness, alert accuracy, incident trends | Daily monitoring with structured feedback back to design |
| **Improve & Retire** | Should we refine, replace, or decommission? | Value vs cost/risk evidence, consumer notice plan | Scheduled retirement of duplicate legacy alert channels |

## Lifecycle ownership outlives temporary projects

Projects have fixed end dates; products and services keep running for years. When a project team disbands right after go-live and hands an undocumented service to operations, **orphan services** emerge: nobody owns ageing dependencies, accumulating workarounds, or eventual decommissioning. In the transit authority, four separate suppliers accumulated overlapping alert feeds precisely because earlier launch projects closed without transferring ongoing lifecycle accountability to one named owner.

Assigning one accountable **service owner** across all lifecycle stages guarantees continuity from initial concept through years of iterative releases right up to orderly retirement.

### Governing the transit platform across all five stages

To end ad-hoc crisis releases, the transit service owner establishes one lightweight lifecycle map covering every active feed and supplier:

```text
Transit platform lifecycle governance record:
- Service Owner:     Passenger Information Service Owner (cross-supplier accountability)
- Fast loop (weekly): Timetable feeds -> automated schema/rollback check -> Transition -> Live
- Gated loop (major): Accessibility/supplier contract shifts -> Discover/Design -> full readiness gate
- Feedback loop:     Support themes + missed-alert logs reviewed bi-weekly into Design backlog
- Retirement action: Duplicate legacy SMS alert feed scheduled for decommission in Q3 after user notice
```

Every quarterly review checks two concrete health indicators: whether weekly timetable releases stayed inside automated safety checks without emergency rollbacks, and whether overlapping legacy channels actually closed on schedule instead of draining ongoing supplier fees.

### Avoiding the twin traps of frozen plans and ungoverned speed

Teams adopting an iterative product and service lifecycle often fall into one of two opposite errors:
- **Waterfall disguised as lifecycle governance**: Treating Discover, Design, Acquire/Build, Transition, and Operate as a once-only conveyor belt means operational insights discovered six months after launch never enter the design backlog cleanly. Instead, frontline staff invent informal workarounds around stale alert formats.
- **Unchecked speed disguised as agility**: Bypassing Transition readiness checks and accessibility validation because "we release every week" turns fast iterations into recurring passenger disruptions. Reversibility and consequence must dictate assurance weight: automated schema validation and five-minute rollback cover weekly timetable data, whereas accessibility audits, multi-supplier SLA alignments, and contract changes require full readiness gates.

### Managing planned retirement as a first-class lifecycle stage

Leaving duplicate legacy channels running forever is one of the quietest value leaks in digital operations. In the transit authority, maintaining an older SMS alert feed alongside the unified passenger platform forces operations to update two feeds during every storm disruption, doubles supplier maintenance invoices, and confuses riders when two channels display conflicting arrival times. Planned retirement treats decommissioning with the same discipline as launch: verify passenger migration metrics, publish advance shutdown notices, archive compliance logs, terminate supplier licences, confirm downstream reporting feeds no longer query retired endpoints, and verify zero orphan dependencies remain.

### Differentiating similar exam options on itil-3.1

Exam scenarios on the product and service lifecycle often contrast rigid linear processes with iterative, risk-matched governance:
- Reject answers treating the lifecycle as a one-time straight line where Discovery and Design end permanently on go-live day.
- Reject answers imposing identical heavy governance boards on routine, reversible updates or skipping assurance on high-risk regulatory changes.
- Prefer answers that maintain **named lifecycle ownership** beyond initial projects, loop live operational feedback back into design, and govern **orderly retirement** when value declines.

:::predict Predict before checking: a transport manager proposes forcing every weekly bus timetable data refresh through the exact same 8-week governance board required for a multi-million-dollar ticketing supplier replacement. What lifecycle principle is being violated?
**Matching iteration speed to risk and reversibility.** Weekly timetable updates are frequent, low-risk, and easily reversible, so they belong in a fast, standardized iteration loop. Heavy multi-week assurance should be reserved for high-risk, hard-to-reverse changes such as major accessibility shifts or supplier contracts.
:::

:::warning Common lifecycle misconceptions
- **Treating the lifecycle as a one-pass waterfall**: live operating evidence routinely loops back into discovery, design, and build.
- **Running every change at one fixed speed**: high-risk regulatory changes need fuller assurance than routine reversible updates.
- **Disbanding ownership when the launch project closes**: orphaned services accumulate hidden support cost and never get cleanly retired.
- **Ignoring retirement**: leaving duplicate legacy alert channels running wastes supplier budget and confuses passengers.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-3.1 checkpoints
- Locate any scenario in the exact **product and service lifecycle stage** (Discover, Design, Acquire/Build, Transition, Operate/Deliver/Support, Improve/Retire) before choosing measures or approvals.
- Understand **iterative progression**: stages repeat in feedback-driven cycles sized to **risk, feedback speed, and reversal cost**.
- Keep **named lifecycle ownership** and explicit **retirement criteria** attached to the offering long after initial build projects close.
:::
