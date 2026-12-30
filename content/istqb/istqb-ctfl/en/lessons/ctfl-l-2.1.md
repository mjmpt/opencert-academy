---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: en
title: "Testing across SDLC models: test-first approaches and DevOps pipelines"
summary: "Explain how sequential, iterative, and incremental lifecycles shape testing, recall universal SDLC good practices, distinguish TDD, ATDD, and BDD, and evaluate DevOps benefits and risks for testing."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Two delivery models inside one fintech company at LedgerLink
LedgerLink operates two very different products. Its core wire-settlement gateway ships twice a year under strict banking oversight using a phase-gated sequential lifecycle, while its customer-facing invoice web app deploys multiple times per day through a CI/CD pipeline. When a newly promoted engineering director tries to enforce identical sprint ceremonies, regression schedules, and manual sign-off sheets across both teams, the web app grinds to a halt and the settlement team panics about missing regulatory exit gates. Understanding how SDLC choice reshapes testing prevents this mismatch.
:::

## How the chosen SDLC shapes testing

A **software development life cycle (SDLC)** model describes the stages, sequencing, and feedback cadence used to turn ideas into deployed software. Whether a team follows a **sequential model** (such as Waterfall or V-model), an **iterative model** (such as prototyping or Spiral), or an **incremental/Agile model** (such as Scrum or Kanban), the chosen SDLC directly determines six aspects of testing:

- **Scope and timing of test activities**: Sequential models concentrate dynamic test execution near the end of the project after phases complete, whereas iterative and incremental models run test activities continuously inside every short cycle.
- **Level of detail in test documentation**: Phase-gated projects typically maintain detailed upfront test plans, traceability matrices, and formal exit reports; Agile teams favor lightweight living documentation, shared user story criteria, and automated executable checks.
- **Choice of test techniques and test approach**: High-assurance sequential deliveries emphasize formal specification-based design and complete audit evidence; fast-changing incremental teams lean heavily on risk-based checks, exploratory testing, and automated regression protection.
- **Extent of test automation**: Frequent releases make heavy automation essential so regression suites run in minutes rather than days. One-off or rarely changing builds may justify less automation investment.
- **Role and responsibilities of a tester**: In sequential teams, dedicated test teams often work in isolated phases after handoff. In Agile/DevOps teams, testers embed cross-functionally, pair on requirements, and coach developers on quality practices.

| SDLC style | Delivery rhythm | Dynamic execution timing | Typical documentation | Regression strategy |
|---|---|---|---|---|
| **Sequential (Waterfall / V-model)** | Linear phases; rare large releases | After implementation of each corresponding phase/build | Heavy, formal test plans, matrices, phase sign-offs | Manual or scheduled automated regression before major release |
| **Iterative** | Repeated cycles refining a whole system or prototype | Inside every iteration as features evolve | Moderate, updated as prototypes mature | Expanding regression suite across stabilized workflows |
| **Incremental / Agile (Scrum, Kanban)** | Short fixed iterations delivering shippable increments | Continuous inside every sprint; test levels overlap | Lightweight, acceptance criteria, living docs | Heavily automated CI regression on every merge or nightly |

## Good testing practices that hold across every SDLC

Despite differences in cadence and tooling, **four good testing practices apply to every SDLC model**, whether sequential, Agile, or DevOps:

1. **Every software development activity has a corresponding test activity**, ensuring quality control checks every artifact produced, from initial requirements to deployment packages.
2. **Each test level has test objectives specific to that level** (for example, component tests isolate single functions while acceptance tests validate readiness for real business users), preventing blind spots or needless duplication.
3. **Test analysis and design for a given test level begin during the corresponding development activity** (a concrete application of shift left: drafting system test conditions while system specs are written, not after code completes).
4. **Testers participate in reviewing work products as soon as drafts exist**, catching ambiguity, missing edge cases, and testability issues while changes remain inexpensive.

:::exam-lens Good practices vs. SDLC-specific choices
If a CTFL question asks which testing practice applies to **all SDLC models**, check for those four universal principles: paired test activities, level-specific objectives, early analysis/design aligned with dev phases, and early tester involvement in draft reviews. Heavy documentation and Scrum ceremonies are *context-specific*, not universal.
:::

## Test-first approaches: TDD, ATDD, and BDD

Three popular development approaches use tests to **drive** coding and design rather than treating tests as an afterthought written after implementation finishes. All three exemplify the **early testing principle** and **shift left** because teams define executable expectations *before* writing production code.

### Test-Driven Development (TDD)

**TDD** operates at the developer/component level in a tight red-green-refactor loop:
1. Write a small automated test describing a piece of desired behavior that currently fails (red).
2. Write just enough production code to make that test pass (green).
3. Refactor the code cleanly while keeping all tests passing.

TDD guides cleaner, more modular code design and produces a fast suite of component-level regression tests automatically.

### Acceptance Test-Driven Development (ATDD)

**ATDD** brings developers, testers, and business stakeholders (the "three amigos") together *before* coding a user story. Together they derive concrete acceptance criteria and executable acceptance tests describing how the feature must behave for real users. Coding proceeds against those shared tests, reducing misunderstandings between business expectations and implemented code.

### Behavior-Driven Development (BDD)

**BDD** expresses desired application behavior in **simple, structured natural language** (often Given/When/Then syntax) that non-technical stakeholders, product owners, testers, and developers can all read and agree on. Those readable scenarios often translate directly into automated acceptance tests, serving as living documentation of system behavior.

| Approach | Primary focus level | Main collaborators | Core artifact written first | Primary benefit |
|---|---|---|---|---|
| **TDD** | Code / component behavior | Developers | Failing unit/component test | Clean modular design and rapid developer feedback |
| **ATDD** | User story / acceptance | Business, dev, and test | Shared acceptance tests from story criteria | Eliminates misunderstood requirements before coding |
| **BDD** | System behavior in domain terms | Stakeholders, product, dev, test | Structured natural-language scenarios (e.g., Given/When/Then) | Shared plain-language understanding and living docs |

:::predict LedgerLink's invoice team wants product managers, compliance analysts, and engineers to agree on invoice-approval rules in plain English before any API code is written, then automate those exact scenarios. Which test-first approach matches best?
**Behavior-Driven Development (BDD)** (closely paired with ATDD collaboration). BDD explicitly uses natural-language scenarios that both technical and non-technical stakeholders understand and that tools can automate directly as executable checks.
:::

## DevOps and its impact on testing

**DevOps** is an organizational and cultural approach that aligns development (including testing) and operations around shared delivery goals. Rather than treating QA and ops as separate gatekeepers after coding ends, DevOps emphasizes **team autonomy, fast feedback loops, integrated toolchains, continuous integration (CI), and continuous delivery (CD)**.

### How DevOps benefits testing

- **Fast feedback on code quality**: Automated CI builds run unit, component, static analysis, and integration checks on every trunk commit, spotting regressions within minutes.
- **Stronger shift left**: Developers submit higher-quality code paired with automated checks before merging, preventing broken builds from blocking teammates.
- **Automated delivery pipelines and repeatable environments**: Infrastructure-as-code and deployment automation eliminate "works on my laptop" discrepancies between test and production environments.
- **Non-functional visibility**: Automated pipelines expose performance, security, and reliability metrics continuously rather than waiting for a late pre-launch test cycle.
- **Reduced repetitive regression risk**: Running automated regression suites frequently lowers the chance that minor commits break mature features.

### Risks and challenges DevOps introduces for testing

DevOps is not free magic; CTFL highlights concrete trade-offs teams must manage intentionally:

- **Pipeline setup and maintenance cost**: Designing, securing, and keeping a reliable CI/CD delivery pipeline running requires dedicated engineering investment.
- **Continuous integration tooling demands**: Teams must introduce, configure, and maintain automated test frameworks, ephemeral environments, and artifact registries.
- **Heavy automation effort and flakiness**: Achieving fast, trustworthy suites requires disciplined test maintenance; poorly built automated tests create false alarms and slow every merge.
- **Manual testing still matters**: High automation does **not** eliminate the need for manual exploratory testing, usability assessment, or evaluating complex user-facing workflows, especially when requirements shift rapidly.

:::warning A green CI pipeline does not mean zero manual testing
LedgerLink's invoice team sometimes celebrates 100% pipeline automation while ignoring exploratory sessions. Automated checks excel at catching known regressions rapidly; skilled humans are still needed to uncover unexpected workflow friction, confusing error messages, and unscripted edge cases.
:::

## Matching strategy to LedgerLink's two products

By recognizing how SDLC drives testing, LedgerLink stops forcing one rigid template across both products. Its twice-yearly wire-settlement gateway keeps structured V-model traceability, formal phase exit reports, and regulatory acceptance checks while still pulling static reviews and test analysis earlier into requirements drafting. Meanwhile, its invoice web app relies on TDD, BDD scenarios, automated CI/CD regression gates, and targeted exploratory testing inside short increments. Both products obey the four universal SDLC testing practices, expressed in the cadence and depth each context genuinely requires.
