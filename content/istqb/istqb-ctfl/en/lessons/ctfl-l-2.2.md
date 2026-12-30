---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: en
title: "Test levels, test types, confirmation testing, and regression testing"
summary: "Distinguish the five CTFL v4.0.1 test levels, classify the four core test types across levels, and separate confirmation testing from regression testing in real CI and release workflows."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - integration test
      - system test
      - regression
      - hermetic
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Holiday outage at PeakGear Commerce
PeakGear Commerce updates its inventory-reservation microservice ahead of a winter sale. Every developer unit test passes, yet during load testing the storefront drops 12% of orders when talking to the external warehouse ERP API. Confused managers ask why "testing passed" if the external API contract broke, whether performance testing belongs inside unit or system testing, and why the team keeps re-running old checkout checks after fixing just one line of reservation code. Separating **test levels**, **test types**, **confirmation testing**, and **regression testing** brings instant clarity.
:::

## The five CTFL v4.0.1 test levels

**Test levels** are groups of test activities organized and managed together. Each level operates as a cohesive phase or layer with distinct attributes so teams avoid gaps or wasteful overlap: **test object, test objectives, test basis, typical defects/failures, and approach/responsibilities**. Note that test levels frequently **overlap in time** (for example, component tests and acceptance test planning often run concurrently in Agile sprints).

Importantly, **CTFL v4.0.1 defines five distinct test levels** (splitting integration testing explicitly into component integration and system integration):

| Test level | Test object | Primary focus / objective | Typical test basis | Typical owner |
|---|---|---|---|---|
| **1. Component testing** *(unit testing)* | Individual modules, classes, functions in isolation | Verify internal logic, calculations, error handling; catch defects early | Detailed design, code, component specs, data models | Developers (usually with unit frameworks & harnesses) |
| **2. Component integration testing** *(unit integration)* | Interfaces and interactions between internal components | Find interface mismatches, data-format bugs, call-order flaws using top-down, bottom-up, or big-bang strategies | Software/system design, sequence diagrams, internal API contracts | Developers (often with mocks/stubs for neighbors) |
| **3. System testing** | The complete, integrated system or product | Validate overall end-to-end behavior, functional flows, and non-functional qualities in a representative environment | System specs, user stories, risk analysis, architecture docs | Independent test team or embedded QA (may simulate external subsystems) |
| **4. System integration testing** | Interfaces between the system under test and **external** systems/services | Verify real cross-system data exchange, auth, retries, timeouts with third-party ERPs, payment gateways, or partner APIs | Interface specs, OpenAPI/message schemas, SLAs, network protocols | Test team / integration specialists in prod-like environment |
| **5. Acceptance testing** | Complete system viewed through user/business/operational lenses | Validation and deployment readiness; build stakeholder confidence that needs are met | Business processes, user needs, contracts, regulations, operational procedures | Intended users, product owners, ops, customers, regulators |

### Sub-forms of acceptance testing

CTFL v4.0.1 highlights six common forms of acceptance testing depending on who validates readiness:

- **User acceptance testing (UAT)**: Real or representative business users verify daily workflows fit operational needs.
- **Operational acceptance testing (OAT)**: Ops/SRE teams validate backups, disaster recovery, failover, monitoring alerts, maintenance jobs, and security patching.
- **Contractual acceptance testing**: Confirms deliverables satisfy explicit acceptance criteria written inside a vendor or client contract.
- **Regulatory acceptance testing**: Demonstrates compliance with statutory, industry, or safety regulations (e.g., HIPAA, PCI DSS, aviation rules).
- **Alpha testing**: Conducted by potential/existing users or an independent group at the **developer's organization** before wide release.
- **Beta testing**: Conducted by external customers or users at their **own locations** under real-world conditions.

:::exam-lens Component integration vs. system integration
Watch the **boundary** in the question stem. Testing calls between two internal PeakGear classes (`OrderService` -> `DiscountCalculator`) is **component integration testing**. Testing calls between PeakGear's finished commerce platform and an **external** warehouse ERP or payment processor is **system integration testing**.
:::

## The four core test types (and how they cross levels)

While **test levels** define *where and at what scope* you test, **test types** group test activities targeting specific **quality characteristics**. Most test types can be applied at **every test level** (though some shine brightest at specific levels, such as usability at system/acceptance level).

CTFL v4.0.1 covers four core test types:

1. **Functional testing**: Evaluates *what* the software should do. Its core objectives are checking **functional completeness**, **functional correctness**, and **functional appropriateness** (for example, verifying PeakGear calculates sales tax accurately across states and blocks negative quantities).
2. **Non-functional testing**: Evaluates *how well* the software performs under realistic conditions rather than merely whether a feature exists. Examples include performance efficiency, reliability, security, usability, compatibility, maintainability, and portability (often mapped to ISO/IEC 25010 quality characteristics). PeakGear's check for surviving 5,000 concurrent holiday shoppers is non-functional testing.
3. **Black-box testing**: Specification-based testing that derives tests from **external documentation** (requirements, user stories, API specs, user flows) **without inspecting internal structure or source code**. Changing internal refactoring does not alter black-box expectations as long as external contracts remain unchanged.
4. **White-box testing**: Structure-based testing that derives tests from **internal implementation details** such as source code branches, control-flow graphs, database schemas, or system architecture. Measuring whether unit tests cover every `if/else` branch of `DiscountCalculator` is white-box testing.

### Combining levels and types in a 2D matrix

Students sometimes mistakenly treat test types and test levels as mutually exclusive. In reality, they form a **grid**:

| Test level | Functional example | Non-functional example | Black-box example | White-box example |
|---|---|---|---|---|
| **Component** | Tax calculator returns 8% for sample ZIP | Micro-benchmark checks loop executes under 1 ms | Boundary values from function docstring | Achieving 100% branch coverage on tax logic |
| **System** | Shopper completes checkout with saved card | Load test sustains 5,000 RPS under 300 ms p95 | End-to-end checkout scenario from user story | Checking logs confirm retry circuit-breaker path fired |
| **Acceptance** | Warehouse manager approves bulk return flow | Screen-reader accessibility audit passes WCAG | Business workflow checklist executed by UAT users | Rarely used; usually focuses on external value |

:::predict A developer inspects an internal payment-retry function's `catch` blocks and writes tests specifically to trigger every error-handling branch so latency stays under 50 ms on timeout. Which test level and which test types apply?
**Component testing** (single function in isolation). It combines **white-box testing** (derived from internal `catch` branch structure) with **non-functional testing** (latency/performance efficiency budget) and **functional** error-handling behavior.
:::

## Confirmation testing vs. regression testing

Whenever a code change lands (whether to fix a defect or add a feature), two distinct change-related checks protect release quality:

| Dimension | Confirmation testing *(re-testing)* | Regression testing |
|---|---|---|
| **Core purpose** | Confirm the **original defect was actually fixed** | Verify the change did **not break unchanged parts** of the software or connected systems |
| **What tests run** | The exact test(s) that previously **failed** (plus any new tests reproducing the bug) | Previously **passing** tests covering affected areas, shared dependencies, and critical flows |
| **Scope** | Narrow, targeted at the specific resolved defect | Broader, spanning the changed component, neighboring modules, and sometimes connected external systems |
| **When automation helps** | Useful if bug reproduces inside an automated script, though often run manually once for verification | **Ideal candidate for automation**: suites run repeatedly and grow continuously across releases |
| **Role of impact analysis** | Not usually needed (target defect is already known) | Critical for picking the right subset when running the entire suite on every commit is too slow |

At PeakGear Commerce, fixing the dropped ERP reservation order triggers **both**:
1. **Confirmation testing**: re-run the exact ERP timeout scenario that dropped 12% of orders and verify zero orders vanish.
2. **Regression testing**: run the broader automated suite covering cart totals, promo stacking, payment capture, email receipts, and inventory restocking to ensure the retry patch did not create duplicate holds or slow down checkout.

:::warning Remember Principle 5 with growing regression suites
Regression suites naturally expand with every release, so executing every test manually quickly becomes unaffordable. Automate stable high-value regression tests inside CI/CD (especially in DevOps), and use **impact analysis** plus risk prioritization to focus deeper runs where recent changes carry real blast radius.
:::

:::exam-lens Watch out for the word "re-test"
CTFL uses **confirmation testing** (sometimes casually called re-testing) strictly for verifying that a *known defect fix worked*. Checking whether *other features still work* after that fix is always **regression testing**. If a question describes re-running a test suite after an environment or OS patch to check side effects, that is **regression testing** (and part of maintenance testing, covered next!).
:::

## Keeping levels, types, and change tests aligned

Clear terminology prevents PeakGear's confusion instantly: unit tests stay focused on fast isolated logic (with high white-box precision), system integration tests explicitly guard the external ERP contract, non-functional load tests measure peak holiday capacity, acceptance tests confirm real operational readiness, and CI pipelines execute confirmation plus regression suites automatically on every patch.
