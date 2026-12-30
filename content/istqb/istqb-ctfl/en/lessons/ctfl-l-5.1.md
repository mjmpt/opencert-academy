---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: en
title: "Test planning, iteration contributions, and entry or exit criteria"
summary: "Structure a test plan across scope, schedule, risks, and approach; explain how testers add value during release and iteration planning; and contrast entry criteria (Definition of Ready) with exit criteria (Definition of Done)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Launch readiness dispute at a regional transit operator
A commuter rail operator plans a quarterly update to its mobile ticketing app, adding contactless tap-to-ride fare capping and offline ticket validation. Three weeks before the scheduled cutover, the development lead declares feature freeze complete and asks QA to sign off on production release. The test lead declines, pointing out that the staging fare-validator hardware arrived only two days earlier, three core API stories still lack agreed acceptance criteria, and regression automation for offline sync has not executed yet. Both teams worked hard, yet neither shared a written plan defining what had to be true before testing started or before release testing could end.
:::

## Why a test plan exists before test execution starts

A **test plan** captures the test objectives, available resources, schedule, risks, and overall approach for a test project or release. Writing it down forces the team to confront awkward practical questions early, while there is still time to hire specialists, provision hardware, negotiate scope, or adjust milestones.

In ISTQB CTFL v4.0 (learning objective FL-5.1.1, K2), a test plan fulfills four core purposes:

1. **Records the means and schedule for meeting test objectives.** Instead of relying on verbal hallway agreements, the team documents which activities run in each phase, who owns them, and when environments or data must be ready.
2. **Demonstrates that testing aligns with policy and strategy.** Organizations often maintain a high-level test policy and a test strategy across multiple products. A project test plan shows how this specific initiative follows those standards, or explicitly documents and justifies any deviation (for example, skipping a formal compatibility matrix because the app targets only one kiosk hardware revision).
3. **Coordinates expectations across stakeholders.** Product managers, developers, compliance officers, operations engineers, and external vendors all interpret "tested" differently unless the plan translates test objectives into concrete deliverables, milestones, and reporting cadences.
4. **Verifies that testing activities can satisfy agreed criteria.** By tying planned test levels, coverage targets, and staffing directly to entry and exit criteria, the plan provides a realistic check on whether the schedule actually supports the quality bar.

Notice that the *process* of creating the plan often yields as much value as the finished document. In a Waterfall program, the test plan may be a single baselined document following a template aligned with ISO/IEC/IEEE 29119-3. In an Agile delivery team, planning is lighter and continuous: parts of the plan live in a shared wiki, release board, or CI pipeline configuration, updated as the team learns more about the product and its risks. Either way, the thinking behind the plan cannot be skipped.

## Anatomy of a complete test plan

Although teams tailor depth and format to context, a comprehensive test plan typically addresses seven areas. Using these areas as a checklist prevents blind spots such as budgeting for test execution hours while forgetting test data anonymization or environment refresh time.

| Test plan section | Questions it answers | Concrete example (mobile ticketing app) |
|---|---|---|
| **Context of testing** | What is in scope, what is out of scope, what are the test objectives, and what serves as the test basis? | In scope: tap-to-ride fare capping and offline QR validation; out of scope: station turnstile firmware; test basis: fare tariff specification v3.2 and PCI DSS notes. |
| **Assumptions and constraints** | What must hold true for the plan to work, and what hard limits restrict execution? | Assumes staging validator terminals mirror production firmware; constrained to a six-week window before the autumn timetable shift. |
| **Stakeholders** | Who is involved, what roles do they hold, and are training or hiring actions required? | Names QA lead, iOS/Android engineers, transit security architect, and two contract accessibility testers needing screen-reader training. |
| **Communication** | How often does status move, through which channels, and using which templates? | Daily defect triage at 09:30 in chat, automated CI dashboard for smoke runs, weekly progress summary email to operations directors. |
| **Risk register** | Which product risks and project risks threaten quality, schedule, or compliance? | Product risk: double-charging commuters after a cellular dropout; project risk: late delivery of certified NFC test cards from vendor. |
| **Test approach** | Which test levels, types, techniques, deliverables, independence level, entry/exit criteria, metrics, test data, and environments are required? | API contract checks in CI, equivalence partitioning and boundary value analysis on fare caps, independent penetration test, synthetic commuter profiles. |
| **Budget and schedule** | How much effort and money are allocated, and when do key milestones occur? | 480 tester hours, $14,000 cloud device-farm quota, UAT window locked for October 12 through October 19. |

The **test approach** section is the operational core of the plan. It bridges organizational test strategy (general guidelines on automation, independence, and tooling) with the specific risks of the current release. It is also the exact place to state **deviations** from the test policy or strategy, along with who approved them.

:::predict Imagine a team decides to store its test plan as a short living Confluence page rather than a 40-page signed PDF. Does that still qualify as a valid test plan under CTFL v4.0?
Yes. A test plan is defined by its content and purpose, not its file format or page count. As long as it captures objectives, scope, approach, risks, criteria, roles, communication, and schedule, a lightweight living document (or structured board linked to CI configurations) works well in iterative and DevOps contexts.
:::

## How testers add value during release and iteration planning

In iterative and Agile SDLCs, planning happens on two nested horizons (FL-5.1.2, K1): **release planning** looks multiple iterations ahead toward a shippable product increment or major milestone, while **iteration planning** focuses tightly on what the team will commit to deliver inside a single upcoming sprint or iteration.

Testers should never wait until planning ends to receive a list of tickets. Waiting turns testing into a bottleneck and hides ambiguity until code already exists. Bringing testing expertise directly into both planning horizons shifts defect prevention left:

- **During release planning**, testers help shape the product backlog into clear, testable user stories and concrete acceptance criteria. They collaborate with product owners and architects to surface high-level product and project risks early, contribute effort estimates for testing work attached to upcoming backlog items, help establish the overall release test approach, and map out cross-iteration testing activities such as performance baselines, security reviews, or regulatory sign-offs.
- **During iteration planning**, testers examine individual stories in far sharper detail. They conduct fine-grained risk analysis on each candidate story, challenge untestable wording (such as "fast checkout" or "intuitive error messages"), decompose stories into explicit engineering and testing tasks (data setup, automated checks, exploratory charters, accessibility audits), estimate testing effort for each task, and clarify both functional and non-functional requirements before coding begins.

Consider the commuter rail app's fare-capping story. During release planning, the tester asks whether daily caps reset at midnight local time or 03:00 transit service day rollover. Answering that question at the release horizon prevents an architectural rework three sprints later. During iteration planning, the tester splits that story into concrete tasks: write unit/boundary checks around 02:59:59 and 03:00:00, prepare synthetic tap sequences crossing daylight saving transitions, and verify offline sync reconciliation when two taps arrive out of order.

## Entry criteria and exit criteria: gatekeeping quality at both ends

Every test level and test activity works best when bounded by explicit **entry criteria** and **exit criteria** (FL-5.1.3, K2). Entry criteria state the preconditions required to begin an activity responsibly; exit criteria state the conditions that must be met before declaring that activity complete.

| Dimension | Entry criteria | Exit criteria |
|---|---|---|
| **Core question** | Are we ready to start this test activity without wasting effort? | Have we gathered enough evidence to finish this test activity responsibly? |
| **Agile equivalent** | **Definition of Ready (DoR)** applied to user stories entering development or testing | **Definition of Done (DoD)** defining objective quality bars for a releasable increment |
| **Focus** | Readiness of inputs, people, tools, data, environments, and baseline build stability | Thoroughness of testing, residual risk level, defect posture, and completion of deliverables |
| **Typical examples** | Testable requirements or stories approved; test environment provisioned; anonymized test data loaded; smoke test suite green; test cases reviewed | Target requirements or code coverage met; zero open critical defects; all planned static reviews complete; regression suite automated and passing; all found defects logged |
| **Consequence if ignored** | Work stalls frequently, defects pile up in rework, testing costs more, and schedule slips unpredictably | Unverified risk leaks to the next test level or production customers, triggering costly hotfixes or outages |

Teams often write exit criteria using two complementary styles:

- **Thoroughness measures** track numeric thresholds, such as achieved statement or branch coverage, defect density remaining below a target ceiling, maximum allowable unresolved defects by severity, or percentage of failed test cases resolved.
- **Binary (yes or no) criteria** track unambiguous completion checkpoints, such as whether every planned test case executed, whether static reviews occurred, whether all discovered anomalies were logged in the defect tracker, or whether automated regression checks passed inside CI.

Notice one subtle rule from the CTFL syllabus: **running out of time or budget can also act as a valid exit criterion.** Nobody likes stopping testing early because a regulatory launch date arrived or funding ended. However, ending testing under those conditions is professionally acceptable *only* when stakeholders explicitly review the remaining coverage gaps and unresolved defects, understand the residual risk, and formally accept the risk of proceeding without further testing.

:::warning Avoid treating Definition of Ready as a rigid bureaucratic wall
In Scrum and similar iterative frameworks, **Definition of Done** is a formal commitment protecting the quality of the Increment, whereas **Definition of Ready** is a helpful shared checklist teams use during backlog refinement. If a team refuses to collaborate on an urgent story simply because one checkbox is blank, entry criteria hurt flow. Use entry criteria to expose risk and trigger fast conversations, not to hide behind process rules.
:::

## Applying entry and exit criteria to the transit app dispute

Returning to the commuter rail launch dispute makes the practical value of test planning clear. Had both teams agreed on a lightweight release test plan six weeks earlier, three facts would have surfaced automatically:

1. **Entry criteria for system testing were not met.** Missing acceptance criteria on three API stories meant the test basis was incomplete, and late delivery of NFC validator hardware meant the environment precondition was red. Instead of pretending testing was "on track," the team would have raised a project risk immediately.
2. **Exit criteria clearly distinguished testing completion from code freeze.** Development completing code freeze fulfills an *entry* condition for system regression testing, not an *exit* condition for production release.
3. **Stakeholders hold the risk decision.** If leadership insists on keeping the cutover date despite incomplete offline sync regression, the test lead records the unmet exit criteria, quantifies the commuter double-billing risk, and asks the product owner and operations director to either defer release or explicitly sign off on accepting that residual risk.

:::exam-lens How CTFL v4.0 tests Section 5.1.1 through 5.1.3
Expect scenario questions asking which section of a test plan holds a given artifact (for example, deviations from organizational test strategy belong in the **test approach**, while delayed vendor hardware belongs in the **risk register** or **assumptions and constraints**). Also expect K2 comparisons distinguishing **release planning** (long horizon, product backlog, overall test approach) from **iteration planning** (single sprint, story testability, task breakdown), and distinguishing **Definition of Ready** (entry criteria) from **Definition of Done** (exit criteria). When a question asks whether testing can legally stop before 100% of exit criteria pass, look for the option stating that time or budget exhaustion can stop testing *provided stakeholders review and accept the risk*.
:::
