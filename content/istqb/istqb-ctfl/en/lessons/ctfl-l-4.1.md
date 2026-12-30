---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: en
title: "Test techniques overview: black-box, white-box, and experience-based categories"
summary: "Understand how systematic test techniques guide test analysis and test design, distinguish black-box, white-box, and experience-based categories, and choose the right combination of techniques for any project context."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Testing a mortgage calculator with guesswork versus structure
A fintech team launches a mortgage affordability calculator accepting applicant income, credit score, down payment percentage, loan term, and property type. Testing every possible combination of numeric inputs is mathematically impossible. Ad hoc clicking hits a few happy paths and misses an edge case where zero-down veteran loans collide with a maximum debt-to-income threshold. Systematic test techniques replace blind guesswork with a compact, defensible set of test cases tied directly to measurable coverage items.
:::

## Why systematic test techniques exist

Exhaustive testing is impossible for non-trivial software. Test techniques help testers solve two core problems in a disciplined, repeatable way:

- **Test analysis ("what to test")**: Extracting testable **test conditions** and defining explicit **coverage items** from the test basis or internal design.
- **Test design ("how to test")**: Selecting concrete **test data** and assembling a relatively small yet sufficient set of **test cases** that exercise those coverage items.

Instead of inventing fifty random scenarios that all verify the same rule while leaving another branch untouched, a structured technique eliminates redundancy and gives teams a clear stopping metric called **coverage**: the percentage of identified coverage items exercised by a test suite.

The **ISO/IEC/IEEE 29119-4** standard catalogs formal software testing techniques across industry. The CTFL v4.0 syllabus organizes the foundational techniques into three complementary categories: **black-box**, **white-box**, and **experience-based** (followed by collaboration-based approaches focused on preventing defects before code is written).

## Comparing the three test technique categories (FL-4.1.1)

Every category looks at the test object through a different lens, relies on different artifacts, and exposes distinct classes of defects.

| Characteristic | Black-box (specification-based) | White-box (structure-based) | Experience-based |
|---|---|---|---|
| **Primary basis** | Specified external behavior (requirements, user stories, API specs, models) | Internal structure and processing (source code, control flow, architecture) | Tester knowledge, domain intuition, historical defects, and investigative skill |
| **References internal implementation?** | No | Yes | Not strictly required; may inspect either external or internal clues |
| **When tests can be created** | As soon as specifications or requirements exist (early in SDLC) | Only after internal design or source code is written | Anytime, especially valuable under tight schedules or thin documentation |
| **Resilience to refactoring** | High; tests remain valid if code changes while required behavior stays constant | Lower; internal restructuring or branch changes often require updating tests | Moderate; relies on human adaptation and ongoing defect learning |
| **Objective coverage measure?** | Yes (partitions, boundaries, decision rules, states/transitions) | Yes (statements, branches, paths) | Limited (checklist items, charter completion, session coverage notes) |
| **Blind spot** | Unimplemented or undocumented defensive branches and dead code | Defects of omission (requirements that developers forgot to code) | Strongly depends on individual tester skill; harder to repeat identically |
| **CTFL v4.0 techniques** | Equivalence partitioning, boundary value analysis, decision tables, state transitions | Statement testing, branch testing | Error guessing, exploratory testing, checklist-based testing |

### Black-box test techniques (specification-based)

Black-box techniques derive tests strictly from the **specified behavior** of the test object, without looking inside its code or internal architecture. Because tests depend only on inputs, preconditions, and expected external outcomes, they stay valuable even when developers completely rewrite the underlying implementation. For example, replacing a legacy Python pricing module with a compiled Rust service keeps every equivalence partition, boundary value, and decision table test valid as long as business pricing rules remain unchanged.

Because black-box tests need only a clear specification, teams can design them early in the SDLC, even before coding starts. That directly supports shift-left practices and test-first development.

### White-box test techniques (structure-based)

White-box techniques derive tests by analyzing the **internal structure and processing** of the test object. Examples include control flow graphs inside functions, conditional branches, loops, and internal data flows. Because these techniques require knowing how the software is structured internally, tests can only be designed after the design or implementation exists.

Their major strength is completeness relative to what was actually built: white-box coverage checks expose dead branches, obscure fallback handlers, and unexercised error paths even when requirements documents are vague or outdated. Their corresponding blind spot is **defects of omission**: if a developer forgets to implement a required loyalty discount entirely, 100% branch coverage of the existing code will still show green because the missing code simply does not exist to be measured.

### Experience-based test techniques

Experience-based techniques leverage the **knowledge, intuition, and pattern recognition** of skilled testers. Testers draw on how the application behaved historically, common mistakes developers make in a given language, and failure modes seen in similar systems.

Because effectiveness hinges heavily on tester expertise, experience-based techniques are less repeatable than formal black-box or white-box methods. Yet they consistently uncover subtle, unexpected bugs that formal models overlook, such as unusual Unicode characters, double-click race conditions, browser back-button corruption, or confusing error wording. They **complement**, rather than replace, specification-based and structure-based testing.

:::predict A payment microservice is refactored internally to replace nested loops with a streaming library, while the API contract stays identical. Which category of existing tests remains directly usable without rewriting?
**Black-box tests** remain directly usable because they depend solely on specified external behavior rather than internal implementation. By contrast, white-box tests tied closely to internal code structure or mocked private functions often require updates after refactoring, and coverage must be re-measured against the new control flow.
:::

## How to choose and combine techniques in context

No single technique fits every risk or artifact. Experienced testers layer techniques based on what information is available, what risks dominate, and what phase of delivery they are in.

| Project scenario | Best primary category | Complementary technique(s) | Why this blend works |
|---|---|---|---|
| Well-documented checkout discount engine | **Black-box** (decision tables, EP, BVA) | **White-box** (branch coverage) + **error guessing** | Decision rules cover combinations, BVA catches off-by-one thresholds, branch coverage exposes hidden defensive code, error guessing tests stale coupons |
| Legacy utility library with outdated docs and complex branching | **White-box** (statement & branch testing) | **Exploratory testing** | White-box builds an objective safety net over actual code paths; exploratory testing probes real-world usage scenarios |
| Brand-new consumer UI prototype under a tight deadline with sparse specs | **Experience-based** (exploratory & checklists) | Lightweight **black-box** (EP on key forms) | Simultaneous learning and testing finds high-impact usability and workflow issues without waiting for thick specs |
| Safety-critical medical device state controller | **Black-box** (state transition testing, all transitions) | **White-box** (strict branch/path coverage) | Verifies required state sequences, checks invalid transitions safely, and confirms zero unexercised safety logic |
| High-volume REST API input validator | **Black-box** (EP & 3-value BVA) | **Fault attacks** (injection, oversized payloads) | Systematic range tests verify contract compliance while fault attacks probe security resilience |

### Factors that guide technique selection

When deciding how much time to invest in each category on a real project, weigh these practical factors:

- **Type and criticality of the component**: Regulatory, financial, and safety-critical features demand rigorous black-box models paired with objective white-box coverage targets.
- **Quality and availability of the test basis**: Complete, unambiguous specifications support decision tables, state models, and BVA. Sparse specs push teams toward exploratory testing, checklists, and collaborative workshops.
- **Access to source code and design**: Closed-source vendor binaries restrict teams to black-box and experience-based approaches; in-house code enables white-box coverage tooling.
- **Knowledge and skills of the team**: Formal modeling requires training, while exploratory testing depends on strong domain knowledge, curiosity, and analytical skill.
- **SDLC phase and time pressure**: Early planning favors black-box design; unit testing favors white-box checks; tight release windows call for risk-prioritized checklists and time-boxed exploratory charters.
- **Common defect types expected**: Off-by-one errors point to BVA; complex business combinations point to decision tables; lifecycle workflow bugs point to state transitions; omitted error recovery points to branch coverage and fault attacks.

:::warning High coverage from one category does not prove low risk
Achieving 100% equivalence partition coverage tells you every input class was sampled once, but says nothing about boundary precision, multi-parameter interactions, or hidden internal code paths. Conversely, 100% branch coverage guarantees nothing about missing requirements. Combine categories deliberately so each compensates for the others' blind spots.
:::

:::exam-lens Core distinctions for CTFL v4.0 FL-4.1.1
- **Black-box = specification-based**: Based on *specified behavior*, independent of *internal implementation*. Survives code refactoring if behavior is unchanged.
- **White-box = structure-based**: Based on *internal structure and processing*. Requires design or code to exist first. Cannot automatically reveal missing requirements (defects of omission).
- **Experience-based**: Depends heavily on *tester knowledge and skill*. Always **complementary** to black-box and white-box techniques, not a full replacement for regulated coverage needs.
- **Test analysis vs test design**: Test analysis answers **what to test** (test conditions); test design answers **how to test** (test cases, test data, coverage items).
:::

## Putting the three lenses together on one feature

Return to the mortgage calculator from the opening brief. Applying all three categories creates a compact, high-value suite instead of hundreds of ad hoc clicks:

1. **Black-box**: Partition applicant income, credit score, and loan term (EP); probe exact thresholds such as credit score 619/620/621 (BVA); map property type against down-payment eligibility rules (decision table).
2. **White-box**: Run coverage tooling on the amortization module during unit testing to verify every branch, including zero-interest edge handling and leap-year escrow adjustments, is exercised.
3. **Experience-based**: Run a 45-minute exploratory session testing browser refresh mid-application, pasted currency symbols, international decimal commas, and stale cached interest rates.

Each layer uncovers faults the other two leave behind, turning finite testing time into broad, measurable confidence.
