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

- **Product**: a tangible or digital offering that an organization makes available, such as a payroll software application, a managed cloud tenant, or a corporate laptop.
- **Service**: a means of delivering value to consumers by facilitating outcomes they want to achieve without requiring them to own or manage all underlying operational costs and risks (for example, pay-run support, access administration, hosting operations, and incident recovery).
- **Outcome**: the tangible result the consumer actually cares about (employees paid accurately on payday).
- **Resources**: finite inputs consumed or applied during management, including people, budget, facilities, suppliers, and information.

Many real offerings blend goods and services together. A laptop is a physical good, while imaging, security patching, warranty replacement, and help desk support are the surrounding services that keep the employee productive.

| Governance layer | Payroll platform example | Core management question |
|---|---|---|
| Product | Payroll application, reporting module, hosting tenant | What exact configuration was built or bought? |
| Service | Pay-run support, access provisioning, incident recovery | What ongoing capability protects the consumer every cycle? |
| Outcome | Staff paid accurately and on time | What value breaks if this fails? |
| Resource | Specialist engineering hours, vendor fees, reliable HR data | Which scarce inputs constrain delivery and carry cost? |

## Full-lifecycle management and measurable value creation

Product and service management spans the entire lifecycle: deciding what to build or acquire, designing and transitioning it, operating and supporting it in live use, measuring performance, improving continuously, and retiring or replacing it when value declines.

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
