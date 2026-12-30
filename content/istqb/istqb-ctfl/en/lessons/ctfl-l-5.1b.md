---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: en
title: "Estimation techniques, test prioritization, test pyramid, and testing quadrants"
summary: "Calculate test effort using ratios, extrapolation, Wideband Delphi, and three-point PERT estimation; prioritize test suites by risk, coverage, and requirements; and apply the test pyramid and testing quadrants."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estimating and ordering QA for a logistics route-optimizer release
A freight carrier prepares a major release of its dispatch route-optimizer platform. Management asks two immediate questions: how many tester person-hours are required, and which tests run first if the release window gets cut in half? Historical data shows past releases spent 2 hours testing for every 3 hours of development, while senior engineers disagree sharply over how long the new hazardous-materials routing engine will take to verify. Combining structured estimation, explicit prioritization rules, the test pyramid, and the testing quadrants gives stakeholders honest numbers and defensible execution order.
:::

## Estimating test effort accurately with four techniques

**Test effort estimation** predicts the amount of testing work needed to achieve the objectives of a project or release (FL-5.1.4, K3). Every estimate rests on assumptions and carries uncertainty, so teams should always present assumptions alongside the number. One practical rule improves accuracy immediately: **smaller tasks are easier to estimate than large ones**. Break broad initiatives ("test the billing rewrite") into smaller, concrete testing tasks before assigning hours.

ISTQB CTFL v4.0 covers four estimation techniques grouped into **metrics-based** (driven by historical or observed data) and **expert-based** (driven by human experience):

| Technique | Category | How it works | Worked example |
|---|---|---|---|
| **Ratios** | Metrics-based | Derives standard ratios from past internal projects (the most reliable source) and multiplies them against known estimates for the new project. | Historical dev-to-test ratio is `3:2`. If development takes 600 person-days, estimated test effort is `600*(2/3)=400` person-days. |
| **Extrapolation** | Metrics-based | Collects measurements early inside the *current* project and projects remaining effort mathematically. Fits iterative SDLCs especially well. | Testing took 38, 42, and 40 hours across the last three sprints. Extrapolated effort for the next sprint is the average: `(38+42+40)/3=40` hours. |
| **Wideband Delphi** | Expert-based | Iterative consensus technique: experts estimate independently in isolation, share results, discuss outliers outside agreed bounds, then re-estimate in isolation until consensus emerges. **Planning Poker** is its popular Agile card-based variant. | Five testers estimate a security migration individually (`4, 6, 8, 8, 21` hours). After discussing why one expert saw extra penetration-test setup, the second anonymous round converges at `13` hours. |
| **Three-point estimation (PERT)** | Expert-based | Collects three numbers per task: optimistic (`a`), most likely (`m`), and pessimistic (`b`). Calculates weighted mean `E=(a+4*m+b)/6` and standard deviation `SD=(b-a)/6`. | For `a=6`, `m=9`, `b=18` hours: `E=(6+4*9+18)/6=10` hours, `SD=(18-6)/6=2` hours, reported as `10±2` person-hours (`8` to `12`). |

Remember that **standard deviation (`SD`)** is the signature advantage of three-point estimation: unlike a single flat number, `SD=(b-a)/6` tells stakeholders how wide the uncertainty band is. Two tasks can share the exact same expected estimate (`E=10` hours), yet a task with `a=8, m=10, b=12` (`SD=0.67`) is far more predictable than a task with `a=2, m=8, b=26` (`SD=4`).

:::predict Suppose a migration test task has estimates `a=5`, `m=8`, and `b=23` person-hours. What are the expected effort `E` and measurement error `SD`?
`E=(5+4*8+23)/6=60/6=10` person-hours, and `SD=(23-5)/6=18/6=3` person-hours. Report the estimate as `10±3` person-hours (`7` to `13`). Notice how the skewed pessimistic estimate pulls `E` (`10`) above the most likely value (`8`).
:::

## Hands-on lab: fix the three-point PERT estimator in Python

Complete `pert_expected` and `pert_sd` in `estimate_pert.py` using the CTFL v4.0 weighted arithmetic mean and standard deviation formulas. Click **Run & Check** to verify your output across two estimation cases.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Calculate three-point PERT effort and standard deviation",
  "prompt": "Update pert_expected to compute (a+4*m+b)/6 and pert_sd to compute (b-a)/6 so both test cases print the expected integer results.",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "hint": "Use (a+4*m+b)/6 in pert_expected and (b-a)/6 in pert_sd. Keep int(...) around the returned values.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace both TODO calculations with the PERT weighted mean and standard deviation formulas."
    }
  ],
  "tests": [
    {
      "name": "Computes weighted PERT mean and SD accurately",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Case 1 (E=10, SD=2) and Case 2 (E=12, SD=4) match the PERT formulas.",
      "failMsg": "Expected output '10 2 12 4'. Check (a+4*m+b)/6 and (b-a)/6."
    },
    {
      "name": "Divides (b-a) by 6 for standard deviation",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "Standard deviation formula matches SD=(b-a)/6.",
      "failMsg": "Use (b-a)/6 inside pert_sd."
    }
  ]
}
```

## Prioritizing test cases when time runs short

Once test cases and procedures are assembled into test suites, the team must choose an execution order (FL-5.1.5, K3). Three strategies dominate practical testing:

1. **Risk-based prioritization:** Runs test cases covering the highest risk levels first, based on product risk analysis. In the logistics app, tests verifying hazardous-materials tunnel restrictions run before cosmetic map-pin color checks.
2. **Coverage-based prioritization:** Orders test cases by how much coverage (for example, statement or branch coverage) each case achieves. In its refined variant, **additional coverage prioritization**, the first test case selected achieves the highest total coverage, and each subsequent test case selected is the one adding the *most previously uncovered* lines or branches.
3. **Requirements-based prioritization:** Follows requirement priorities defined by business stakeholders, executing test cases linked to mission-critical requirements before lower-value enhancements.

Real schedules impose two practical **override constraints** on pure priority ordering:

- **Dependencies:** If a high-priority test case depends on a lower-priority test case (for instance, approving a shipment requires first creating a valid carrier account), the prerequisite lower-priority test *must* execute first.
- **Resource availability:** If a specialized test environment, hardware device, or subject-matter expert is booked only during Tuesday morning, dependent test cases run inside that window regardless of pure rank order.

## The test pyramid: balancing speed, isolation, and scope

The **test pyramid** (originally popularized by Mike Cohn) guides test automation effort allocation by organizing tests into layers of different granularity (FL-5.1.6, K1):

- **Bottom layer (unit / component tests):** Small, tightly isolated, fast checks exercising a single function, class, or module. Because each test covers a narrow slice, teams write **many** of them and run them on every commit in seconds.
- **Middle layer (service / component integration / API tests):** Moderate speed and scope, verifying contracts and business logic across interacting services or databases without driving a full graphical browser.
- **Top layer (UI / end-to-end tests):** Large, slow, lower-isolation checks traversing the whole system like an end user. Because each end-to-end test covers a wide swath of functionality and tends to be slower and more brittle, teams keep **few** of them focused on core flows.

As you climb upward from base to apex, **granularity drops** (each test exercises more combined code), **isolation drops** (more external dependencies can break the run), and **execution time rises**. Inverting the pyramid into an "ice-cream cone" heavy on slow UI checks delays feedback and spikes maintenance costs.

## Testing quadrants: mapping Agile test types to purpose

Proposed by Brian Marick and popularized by Lisa Crispin and Janet Gregory, the **testing quadrants** help Agile teams visualize test levels and test types across two axes (FL-5.1.7, K2): whether a test is **technology-facing** or **business-facing**, and whether it **supports the team** (guiding development forward) or **critiques the product** (evaluating finished behavior against expectations).

| Quadrant | Orientation & purpose | Typical test levels and types | Automation tendency |
|---|---|---|---|
| **Q1** | **Technology-facing**, **support the team** | Component (unit) tests and component integration tests | Should be automated and integrated directly into CI |
| **Q2** | **Business-facing**, **support the team** | Functional tests, examples, user story tests, UX prototypes, API tests, simulations (verifying acceptance criteria) | Automated or manual depending on context |
| **Q3** | **Business-facing**, **critique the product** | Exploratory testing, usability testing, user acceptance testing (UAT) | User-oriented and often manual |
| **Q4** | **Technology-facing**, **critique the product** | Smoke tests and non-functional tests *except* usability (performance, load, security, reliability, portability) | Often automated with specialized tooling |

Notice the one classic exam footnote inside Q3 versus Q4: **usability testing sits in Q3** (business-facing critique requiring human perspective), while **all other non-functional tests** (load, security, stress, compatibility) sit in **Q4** (technology-facing critique).

:::warning Quadrant labels describe purpose, not a strict checklist order
Teams do not finish Q1 completely, then proceed to Q2, Q3, and Q4 in strict sequence. Agile squads run Q1 and Q2 checks continuously while building stories, explore usability in Q3 as slices become usable, and execute Q4 smoke and non-functional checks regularly across CI and staging pipelines.
:::

:::exam-lens What CTFL v4.0 loves asking about Section 5.1.4 through 5.1.7
Expect at least one **K3 calculation** on three-point PERT (`E=(a+4*m+b)/6` and `SD=(b-a)/6`) or ratios/extrapolation. On **prioritization (K3)**, expect a tiny table of test cases with risk/coverage/dependency constraints where you must output the valid execution sequence respecting prerequisite dependencies. On the **test pyramid**, link higher layers with *lower isolation, lower granularity, slower execution, and fewer tests*. On **testing quadrants**, remember **Q1 = tech/support**, **Q2 = business/support**, **Q3 = business/critique (incl. usability)**, and **Q4 = tech/critique (smoke + non-functional minus usability)**.
:::
