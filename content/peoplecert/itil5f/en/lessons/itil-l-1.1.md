---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: en
title: "Product and service management concepts"
summary: "Define product, service, and product and service management in plain operational terms."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Executive Governance Review Case
A service desk manager opens a quarterly review after three departments describe the same payroll platform in conflicting ways. Engineering calls it a product because they build and release code. Support calls it a service because employees depend on it every pay cycle. Finance asks why software licenses sit under one budget while on-call staffing sits under another. Your goal is to create one shared operational vocabulary connecting what is built, what value consumers experience, and who owns lifecycle decisions from creation to retirement.
:::

## Separating product, service, outcome, and resources

In ITIL Foundation (Version 5), digital product and service management relies on a shared understanding of how value is defined and delivered across teams:

- **Product**: a tangible or digital offering that an organization makes available, such as a payroll software application, a managed cloud tenant, or a corporate laptop. A product is a configuration of resources created or acquired to be offered to consumers. By itself, an unconfigured software binary or unprovisioned cloud account sits idle without delivering day-to-day business results.
- **Service**: a means of delivering value to consumers by facilitating outcomes they want to achieve without requiring them to own or manage all underlying operational costs and risks (for example, pay-run support, access administration, hosting operations, and incident recovery). The consumer relies on the service so that payroll specialists focus on pay accuracy and statutory rules rather than database patching or server failover.
- **Outcome**: the tangible result the consumer actually cares about (employees paid accurately on payday, tax filings submitted cleanly, and audit records retrievable on request). Outcomes sit with the consumer's business goals, whereas technical availability or deployed features are **outputs** produced by the provider.
- **Resources**: finite inputs consumed or applied during management, including people, budget, facilities, suppliers, technology, and accurate information. Every change, support shift, and license renewal draws from this finite pool, so capacity and funding limits must shape lifecycle decisions from day one.

Many real offerings blend goods and services together. A laptop is a physical good, while imaging, security patching, warranty replacement, and help desk support are the surrounding services that keep the employee productive. In the same way, the payroll platform pairs a software product (calculation engine, tax tables, reporting screens) with ongoing services (release testing, identity access provisioning, pay-run monitoring, and urgent incident recovery). Separating what is built from what keeps it usable stops engineering and support from talking past each other.

| Governance layer | Payroll platform example | Core management question |
|---|---|---|
| Product | Payroll application, reporting module, hosting tenant | What exact configuration was built or bought? |
| Service | Pay-run support, access provisioning, incident recovery | What ongoing capability protects the consumer every cycle? |
| Outcome | Staff paid accurately and on time | What value breaks if this fails? |
| Resource | Specialist engineering hours, vendor fees, reliable HR data | Which scarce inputs constrain delivery and carry cost? |

### Connecting build choices, operational costs, and consumer risk

When engineering evaluates a payroll feature solely as a product release, hidden support work is easy to overlook. Suppose engineering ships a new tax-export screen without automated validation or clear error messages. The launch checklist looks green because the feature compiles and passes unit tests. Yet during each monthly pay run, payroll clerks encounter cryptic export failures, open 40 urgent tickets, and spend 30 staff hours reconciling CSV files by hand. Those 30 hours and the delayed filings are part of the true cost and risk of the offering.

Financing both licenses and support under one shared lifecycle view forces teams to weigh build shortcuts against ongoing operational effort. Investing two extra days in input validation and support runbooks during build can remove hundreds of support hours over the next three years. Conversely, keeping an aging custom payroll module alive only because its software license is already paid ignores the rising engineering hours, compliance risk, and staff burnout required to nurse it through every pay cycle.

## Full-lifecycle management and measurable value creation

Product and service management spans the entire lifecycle: deciding what to build or acquire, designing and transitioning it, operating and supporting it in live use, measuring performance, improving continuously, and retiring or replacing it when value declines. Treating launch day as the finish line leaves an offering without clear funding for upgrades, security compliance, or eventual decommissioning.

To govern the full lifecycle cleanly, each stage answers a concrete management question before work moves forward:
1. **Concept and funding**: Which consumer outcome justifies spending scarce people and money here, and what alternatives were rejected?
2. **Design and build or acquisition**: Does the design include operability (monitoring, access control, backup, runbooks) alongside functional features?
3. **Transition and live operation**: Are support teams trained, data feeds verified, and escalation triggers active before consumers depend on the offering?
4. **Measurement and continual improvement**: Do outcome timeliness, cost per pay cycle, operational risk, and user experience confirm that value is holding?
5. **Retirement or replacement**: When maintenance toil, vendor risk, or regulatory gaps outweigh benefits, how will historical payroll records be archived and users migrated cleanly?

```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "How product and service management links build decisions to ongoing value",
  "caption": "Value creation requires measurable outcomes and clear ownership from concept through retirement, not just at launch.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "plan", "role": "Decide", "label": "Scope & Resources" },
    { "id": "build", "role": "Create", "label": "Product Release" },
    { "id": "run", "role": "Operate", "label": "Service Delivery" },
    { "id": "eval", "role": "Govern", "label": "Measure & Retire" }
  ],
  "edges": [
    { "from": "plan", "to": "build", "label": "budget & owner" },
    { "from": "build", "to": "run", "label": "transition" },
    { "from": "run", "to": "eval", "label": "outcome metrics" }
  ],
  "steps": [
    {
      "label": "1. Name outcome, owner, and scarce resources upfront",
      "note": "Document people, supplier charges, and target outcomes before building so plans do not assume unlimited staff time.",
      "activeNodes": ["plan"],
      "states": { "plan": "Owner + budget set" },
      "badge": "Prevents unfunded support handoffs"
    },
    {
      "label": "2. Deliver product and transition into live service",
      "note": "A low-cost build that lacks monitoring or runbooks creates years of expensive support work after launch.",
      "activeNodes": ["build", "run"],
      "activeEdge": "build->run",
      "states": { "build": "App released", "run": "Support active" },
      "badge": "Product exists only as part of ongoing service value"
    },
    {
      "label": "3. Measure outcomes and decide continue, improve, or retire",
      "note": "Use measurable performance (cost, risk, user experience, outcome) to govern the offering over its full lifespan.",
      "activeNodes": ["run", "eval"],
      "activeEdge": "run->eval",
      "states": { "eval": "Quarterly review" },
      "badge": "Value is proven by outcomes, not launch applause or usage volume"
    }
  ]
}
```

## Interactive decision scenario: governing the payroll review

Step through the quarterly governance meeting below. Choose the management action that best aligns product, service, resources, and lifecycle accountability.

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Resolve the payroll product vs service ownership split",
  "prompt": "Make two consecutive governance decisions to establish measurable value and clear lifecycle ownership.",
  "trademark": "Illustrative management scenario. ITIL is a registered trademark of PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Step 1: Engineering argues that because the payroll app launched on schedule with zero release defects, their management job is complete. Support reports 40 urgent tickets every pay run. What should the service desk manager propose?",
      "choices": [
        {
          "label": "Define one shared service record tying product releases, ongoing support, scarce resources, and the payday outcome under a named owner",
          "outcome": "Strong lifecycle governance",
          "verdict": "best",
          "explain": "Product and service management spans build, operation, improvement, and retirement together. Tying releases to ongoing support cost and consumer outcome ends the build-vs-run split.",
          "next": "n2"
        },
        {
          "label": "Approve a separate budget silo so Engineering tracks launch metrics and Support tracks ticket counts independently",
          "outcome": "Reinforces organizational silos",
          "verdict": "avoid",
          "explain": "Splitting build metrics from operational outcomes hides the true cost of cheap launches that create heavy recurring support work."
        }
      ]
    },
    "n2": {
      "prompt": "Step 2: Six months later, usage volume is high because every employee must log in for payslips, but manual workarounds cost 30 staff hours per month and risk late filings. Finance asks whether the platform is delivering strong value. How should the owner answer?",
      "choices": [
        {
          "label": "Report that high login volume proves high value and defer changes until next year",
          "outcome": "Confuses mandatory usage with value",
          "verdict": "avoid",
          "explain": "Popularity or mandatory use does not prove value. Rising operational cost, manual toil, and compliance risk show declining value."
        },
        {
          "label": "Present measurable outcome, cost, risk, and staff-hour evidence to trigger an improvement or replacement decision",
          "outcome": "Evidence-based lifecycle decision",
          "verdict": "best",
          "explain": "ITIL Version 5 emphasizes measurable performance and informed decision-making across cost, risk, experience, and sustainability to decide whether to continue, improve, or retire."
        }
      ]
    }
  }
}
```

## Structuring a single shared management record

When aligning engineering, support, and finance on one offering, keep a concise, auditable record rather than a sprawling slide deck:

```text
offering: payroll platform
product: payroll application, reporting module, hosting tenant
service: pay-run support, access administration, incident recovery
outcome: employees paid accurately on payday
resources: 0.5 FTE support rota, vendor license fee, HR feed quality
decision owner: payroll service owner
next lifecycle review: end of quarter
```

This single record lets finance track both license and staffing inputs together, gives support clarity on the consumer outcome their rota protects, and names who holds authority to invest in fixes or retire the offering when risk outweighs value.

### Running the quarterly payroll review with verifiable evidence

During the quarterly governance review, the payroll service owner tests the shared record against four concrete evidence checks rather than relying on anecdotal confidence:

1. **Outcome verification**: Check whether all scheduled pay runs closed accurately on payday and whether statutory filings met deadlines without manual emergency adjustments.
2. **Resource and cost reconciliation**: Add vendor license fees, cloud hosting spend, 0.5 FTE support rota hours, and the 30 monthly hours of payroll clerk manual workarounds to see the true cost per pay cycle.
3. **Risk and resilience inspection**: Review near-miss incidents, unpatched dependencies, and single-point-of-failure knowledge gaps across the support rota.
4. **Experience and workaround check**: Interview payroll clerks directly to spot shadow spreadsheets or repeated help-desk complaints that uptime charts conceal.

If manual workarounds stay above threshold for two consecutive quarters or compliance risk climbs, the service owner uses this evidence to fund targeted automation or schedule orderly platform replacement, recording the decision, budget impact, and next review date in the shared service record.

### Differentiating similar exam options on itil-1.1

Exam scenarios on this objective frequently test whether you can separate **outputs** from **outcomes** and **isolated launch projects** from **full-lifecycle management**. When two options both sound constructive, compare them against three filters:
- If one option focuses on finishing software code on schedule while the other links build choices to live support capacity and payday outcomes, pick the lifecycle option.
- If one option uses login counts, feature velocity, or 99.95% server uptime as proof of value while the other weighs consumer outcome achievement against cost, risk, and experience, pick the measurable-value option.
- If one option treats an internal team's engineering hours as free because salaries are already paid while the other counts staff time as a finite resource, pick the resource-aware option.

:::predict Predict before checking: an application has 99.95% uptime and 10,000 daily logins, yet requires constant manual workarounds to avoid billing errors. Does high uptime prove the service delivers strong value?
No. Uptime measures a technical output of the product, and login volume can simply reflect mandatory use. Value depends on whether the consumer achieves the desired outcome at acceptable cost, risk, and experience.
:::

:::warning Audit and exam anti-patterns in service governance
- **Equating product with service**: a healthy software binary can still fail as a service if support, access provisioning, or recovery fails.
- **Stopping accountability at go-live**: lifecycle management continues through operation, improvement, and eventual retirement.
- **Omitting scarce resources**: plans that ignore staff capacity, supplier fees, or information quality fail under operational load.
- **Mistaking usage volume for value**: captive users create high traffic even when an offering is costly and error-prone.
- **Leaving decision ownership shared vaguely across committees**: collaboration is valuable, but one named owner must carry continue, change, or retire accountability.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-1.1 decision points
- Classify examples cleanly into product, service, outcome, and resource before selecting an answer.
- Favor answers reflecting end-to-end lifecycle management (concept through retirement) over one-off launch milestones.
- Recognize that informed decision-making relies on measurable performance across outcome, cost, risk, and experience rather than popularity alone.
- Prefer options that explicitly account for finite resources and named decision ownership.
:::
