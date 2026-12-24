---
id: pmp-l-prc-1
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-1]
lang: en
title: "Develop an integrated plan: approach and strategy"
summary: "Assess project needs and complexity, then recommend a predictive, agile, or hybrid approach and execution strategy."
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
A national museum opens a three year programme with two very different halves. Building works for a new gallery follow fixed safety rules, seasonal weather windows, and a council consent date that cannot move. Digital exhibits, by contrast, depend on curators discovering what visitors enjoy, which nobody can specify fully at the start. The sponsor asks for one plan covering both halves. The programme manager must assess needs, complexity, and magnitude for each half, recommend an approach per half, and write an execution strategy the sponsor can approve, rather than forcing one method onto work that plainly differs.
:::

## Choosing predictive, adaptive or hybrid delivery

### Assessment starts with need, complexity, and change

**Assessment starts with need, complexity, and change**: The integrated plan begins by assessing what the work needs from management. Stable requirements, fixed external dates, and high regulatory consequence point toward predictive planning with detailed baselines. Requirements that emerge through use, low cost of change, and frequent stakeholder feedback point toward adaptive delivery in increments. Complexity matters separately: many interdependent parts need integration discipline regardless of approach. The museum building needs predictive control because consent and weather windows fix the sequence. The digital exhibits need adaptive cycles because visitor response is the specification. Recording the assessment factors per component prevents approach debates becoming fashion contests between camps.

Judge the assessment by whether each component lists requirement stability, external date pressure, and consequence of change.

### Approach is recommended per component, not per ideology

**Approach is recommended per component, not per ideology**: Recommending predictive, adaptive, or hybrid is a design decision made component by component. The gallery build gets a predictive plan with a baselined schedule and change control. Digital exhibits get agile iterations with a curated backlog and demo cadence. The interface between them, exhibit power and mounting points inside the fixed shell, gets hybrid treatment: predictive dates for shell readiness, adaptive content filling. The recommendation paper shows the sponsor the reasoning: what is fixed, what is discoverable, and where the seams sit. Sponsors approve reasoning they can follow. A single method imposed on both halves would either freeze the exhibits into wrong specifications or dissolve the build into weekly improvisation.

Judge the recommendation by whether fixed, discoverable, and seam components each carry a stated approach.

### Execution strategy connects approach to delivery reality

**Execution strategy connects approach to delivery reality**: An execution strategy states how work will actually flow: who delivers, in what sequence, through which environments, with which vendors, and under which governance points. For the museum it sequences shell construction to consent milestones, runs exhibit discovery in parallel from month two, and fixes integration checkpoints where adaptive content meets predictive structure. The strategy also names critical information needs, such as sustainability reporting for the funding body and accessibility standards for exhibits, so those requirements shape early design instead of arriving as late constraints. Without an execution strategy, an approach label stays abstract and teams improvise the connections that determine success.

Judge the strategy by whether sequence, owners, integration points, and critical information needs are all named.

### Magnitude and dependency sizing prevent false precision

**Magnitude and dependency sizing prevent false precision**: Estimates and plans must match the size and dependency profile of the work. A three year programme with council, utility, and curatorial dependencies needs consolidated planning across subprojects, while a two week exhibit prototype needs a one page plan. Assessing magnitude means mapping dependencies between components, identifying shared resources, and checking where one delay cascades. The museum shell delays every exhibit regardless of their agile progress, so the integrated plan protects shell dates with more contingency and governance attention than any single exhibit. Proportionality stops small components carrying programme grade paperwork and stops large dependencies hiding inside lightweight plans.

Judge sizing by whether dependency cascades are mapped and planning weight follows them.


## Matching the approach to uncertainty

Assess the museum programme components and draft the approach and execution strategy recommendation for sponsor approval.

1. For each component list requirement stability, fixed external dates, consequence of change, and dependency count.
2. Recommend predictive, adaptive, or hybrid per component, with the assessment factors stated beside each recommendation.
3. Write the execution strategy: sequence, delivery owners, integration checkpoints, vendor involvement, and governance points.
4. Name critical information requirements, including sustainability reporting and accessibility standards, and where each enters the plan.
5. Map cross component dependencies and mark which delays cascade, then set contingency and review weight accordingly.
6. Present the recommendation as a short decision paper with options, reasoning, and the sponsor decision requested.

```text
approach recommendation (extract)
gallery build: predictive, consent + weather windows fixed, baseline schedule
visitor exhibits: adaptive, backlog + demo every 3 weeks
exhibit power and mounts: hybrid, predictive shell dates, adaptive fit
critical info: sustainability report quarterly, accessibility standard EN 301 549
integration checkpoints: shell ready month 14, exhibits fit months 15 to 20
```

The recommendation earns sponsor approval because the reasoning is visible per component. The hybrid seam at power and mounts is where most programmes fail silently, since each side assumes the other owns the interface. Naming it as its own component with both disciplines assigned prevents that gap. The critical information line pulls sustainability and accessibility into month one planning instead of discovering them at audit.

| Component | Approach | Deciding factor |
|---|---|---|
| Gallery build | Predictive | Fixed consent and weather windows |
| Digital exhibits | Adaptive | Visitor response is the spec |
| Power and mounts | Hybrid | Fixed shell, adaptive content |

## Watch for these delivery traps

- **One method for the whole programme.** Fixed and discoverable work crushed into a single approach fails at both ends.
- **Choosing approach by fashion.** Camp loyalty replaces assessment factors, and the sponsor sees no reasoning to approve.
- **Skipping the execution strategy.** An approach label without sequence and owners leaves integration to improvisation.
- **Late critical information.** Sustainability and accessibility discovered at audit force expensive redesign.
- **Ignoring dependency cascades.** A delayed shell quietly invalidates every dependent exhibit plan.

```oca-lab
{
  "id": "pmp-l-prc-1-approach-selection",
  "type": "branch",
  "title": "Select predictive, adaptive, or hybrid delivery",
  "prompt": "Match the project delivery approach to requirements certainty and regulatory constraints.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "A bridge construction project has fixed safety codes, well-understood engineering specs, and high cost of late rework. Which approach fits best?",
      "choices": [
        {
          "label": "Predictive (waterfall) with gated phase approvals",
          "next": "d2",
          "verdict": "best",
          "outcome": "Matches low uncertainty",
          "explain": "Well-defined, compliance-heavy work with costly late changes suits predictive planning."
        },
        {
          "label": "Pure adaptive with no upfront design baseline",
          "verdict": "avoid",
          "outcome": "High rework and safety risk",
          "explain": "Skipping upfront structural specs invites dangerous and expensive changes."
        }
      ]
    },
    "d2": {
      "prompt": "An enterprise bank is modernizing a mobile app (evolving UX) while integrating with a core ledger subject to fixed quarterly regulatory audits. Which approach fits best?",
      "choices": [
        {
          "label": "Hybrid: iterative agile sprints for UX, predictive gates for compliance releases",
          "verdict": "best",
          "outcome": "Balances speed and control",
          "explain": "Hybrid tailoring applies agile learning where uncertainty is high and predictive governance where regulations demand fixed gates."
        },
        {
          "label": "Force the entire program into rigid annual phase gates",
          "verdict": "avoid",
          "outcome": "Misses customer feedback",
          "explain": "Locking mobile UX a year ahead ignores evolving user needs."
        }
      ]
    }
  }
}
```

:::predict A sponsor demands a fixed end-to-end delivery date for a brand-new AI research product whose user requirements are still shifting weekly. What planning guidance should the project manager offer?
Explain the trade-off transparently: use iterative or hybrid discovery increments with time-boxed milestones and regular re-prioritization so early findings reduce uncertainty before locking long-range commitments.
:::

:::warning Tailor methodology to project traits, not habit
Selecting agile simply because it sounds modern (or predictive simply because templates exist) undermines delivery. Match cadence, documentation depth, and governance gates to requirements stability, regulatory scrutiny, and cost of change.
:::

### Submit a component-level strategy for sponsor approval

The programme manager’s recommendation is to baseline the gallery shell predictively and run visitor exhibits adaptively, with a hybrid plan for power and mounting interfaces. This choice follows the evidence rather than a preference for a method: council consent and seasonal weather constrain the shell sequence; visitor reactions are not knowable until people use the exhibits; and the physical interface must be ready before adaptive content can be installed. The interface is therefore a named work component with owners from construction and curatorial technology, not an assumption hidden between two plans.

The sponsor owns approval of the integrated strategy and the decision paper. The construction manager owns the shell forecast and reports whether consent and the weather window still support the month-14 shell-ready checkpoint. The curator-product lead owns the exhibit backlog and a demonstration every three weeks. The integration lead owns the power and mount decision record, confirming predictive readiness dates for the shell while allowing adaptive fit decisions during months 15 through 20. A slip in shell readiness is reported as a dependency that affects exhibit installation, not merely as a construction variance.

The programme manager sets a monthly integration review and records the evidence: consent status, shell forecast, unresolved interface decisions, accessibility verification against EN 301 549, and the funding body’s quarterly sustainability report. Accessibility is checked during exhibit design and each demonstration, not deferred to an audit. Sustainability data has a named source and a quarter-end reporting owner. If a required interface decision is still open at the month-14 gate, the sponsor reviews options such as resequencing installation or holding the affected exhibit, with schedule and visitor-value impacts stated. The team does not conceal that uncertainty inside a single green programme status.

The strategy is accepted only when the sponsor has approved the component approaches, owners, integration checkpoints, critical information needs, and escalation path for a dependency slip. The record distinguishes the baselined shell dates and budget ceiling from the evolving exhibit backlog. That boundary permits discovery without implying that regulatory approvals or supplier commitments are also flexible. At each three-week demo, the curator lead updates the backlog from visitor evidence; at each monthly integration review, the sponsor sees whether the fixed shell and the changing exhibit work still meet at the planned seam.

:::exam-lens What the July 2026 ECO tests
- Assess stability, date pressure, consequence, and dependencies per component.
- Recommend predictive, adaptive, or hybrid per component with stated reasoning.
- Write an execution strategy naming sequence, owners, integration points, and critical information.
- Scale planning weight to magnitude and cascade risk, not to component visibility.
:::
