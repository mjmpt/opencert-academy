---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: en
title: "Static testing basics: work products, value, and contrast with dynamic testing"
summary: "Recognize which work products suit manual reviews and automated static analysis, explain the economic and quality value of static testing, and distinguish static testing from dynamic testing on the ISTQB CTFL v4.0 exam."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - static analysis
      - source code
      - false positive
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - dynamic
      - automated
      - vulnerabilities
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief A billing rule defect found before a single line of code existed
During sprint refinement for a regional invoicing platform, a tester reads a draft user story covering value-added tax rounding. One paragraph states that tax rounds half-up per line item; a footnote specifies rounding half-even at the invoice total. Nobody has written application code or stood up a test environment yet. Catching that contradiction during backlog refinement costs fifteen minutes of conversation instead of days of debugging disputed penny differences across thousands of production invoices.
:::

## What defines static testing

Static testing evaluates a software work product without executing the software under test. Instead of supplying inputs and observing runtime outputs, teams inspect artifacts directly through two complementary approaches: manual examination (reviews) and tool-assisted evaluation (static analysis).

Manual reviews rely on human judgment to assess clarity, accuracy, completeness, consistency, readability, and testability. Static analysis relies on automated tools that parse structured artifacts such as source code, infrastructure templates, API schemas, or formal models against rule sets. Spell checkers and readability analyzers also belong to static analysis because they examine document structure automatically without running a program.

Static testing supports both **verification** (checking whether the work product conforms to specified requirements and standards) and **validation** (checking whether the work product satisfies actual stakeholder needs). Testers frequently join product owners, business analysts, and developers during example mapping, collaborative story writing, and backlog refinement to verify that backlog items meet a team's Definition of Ready and include testable acceptance criteria before coding begins.

In modern delivery pipelines, static analysis runs automatically inside continuous integration (CI) workflows on every pull request. Teams configure linters, type checkers, complexity analyzers, and static application security testing (SAST) scanners to flag defects, maintainability issues, and security weaknesses immediately when code is committed.

## Work products examinable by static testing (FL-3.1.1)

Almost any readable work product can undergo static testing, though manual reviews and automated static analysis place different prerequisites on artifact format. Reviews apply to virtually any artifact a human can read and interpret. Static analysis requires a formal structure or syntax that software rules can parse reliably.

| Work product | Suitable for manual review? | Suitable for static analysis? | Typical defects uncovered |
|---|---|---|---|
| Requirement specifications and user stories | Yes | Limited (readability, spelling, format rules) | Ambiguities, contradictions, missing acceptance criteria, untestable statements |
| Source code and unit test code | Yes | Yes (linters, SAST, type checkers) | Undeclared variables, unreachable code, high complexity, injection sinks |
| Architecture and design models | Yes | Yes (if expressed in formal modeling syntax) | Poor modularization, inefficient data schemas, broken interface contracts |
| Test plans, test cases, and test charters | Yes | Limited (template compliance, grammar) | Missing test basis coverage, unclear expected results, duplicate cases |
| Product backlog items and contracts | Yes | Limited (spelling, structural linting) | Scope gaps, conflicting legal or SLA obligations, unrealistic assumptions |
| Third-party compiled executables | No (hard to interpret) | Generally no (often barred by legal or license terms) | Not appropriate targets for standard static testing |
| Raw encrypted payloads or opaque binaries | No | No | Lacks human readability and permissible structural parsing |

When an exam question asks whether a specific document can be statically tested, apply a two-part filter. First, can a knowledgeable stakeholder read and evaluate it? If yes, it is reviewable. Second, does it follow a formal syntax that a parser can inspect legally? If yes, static analysis applies as well. Opaque third-party executables fail both tests because humans cannot readily read them and license agreements often prohibit reverse engineering or tool-based inspection.

:::predict A team inherits an unmaintained third-party payment SDK distributed only as a signed binary library with a strict end-user license agreement prohibiting decompilation. Which static testing technique should they apply to the SDK itself?
Neither manual review nor static analysis is appropriate for the third-party binary itself. Human reviewers cannot reliably interpret compiled machine code, and legal terms bar decompiling or analyzing the binary. Instead, the team should statically test its own wrapper code and integration contracts while applying dynamic testing (such as API integration and contract tests) against the SDK at runtime.
:::

## The practical value of static testing (FL-3.1.2)

Teams sometimes hesitate to schedule formal reviews or maintain static analysis rules because those activities consume visible engineering hours upfront. Yet across real projects, static testing usually produces substantial net savings in schedule, defect counts, and maintenance effort.

Five core benefits explain why static testing repays its investment:

1. **Early defect detection in the SDLC**: Reviews catch flawed requirements, faulty designs, and vague acceptance criteria long before code exists. This directly applies the foundational principle of early testing, preventing defects from propagating into downstream implementation and test artifacts.
2. **Detection of defects invisible to dynamic testing**: Running a program cannot expose defects inside non-executable documents such as contracts or architecture diagrams. Even in executable code, dynamic tests struggle to spot dead or unreachable branches, deviations from coding standards, or architectural patterns that were not implemented as designed.
3. **Evaluation of quality and increased confidence**: Stakeholders review specifications to confirm the text reflects what users actually need, not merely what someone assumed. Passing clean static checks builds confidence in both requirements and code before expensive system environments are booked.
4. **Shared understanding and stronger communication**: Involving diverse roles (developers, testers, business analysts, operations engineers, and security specialists) in reviews creates a common vocabulary and exposes hidden assumptions early.
5. **Lower total project cost and less rework**: Although running reviews requires upfront time, fixing an ambiguity during refinement takes minutes compared with rewriting integrated services, migrating corrupted data, and retesting after system testing. Automated static analysis also finds specific coding defects faster and with less effort than writing full dynamic test suites.

:::warning Static analysis alerts still require human triage
Automated static analysis tools frequently report **false positives**, flagging code patterns that look risky syntactically even though runtime context makes them safe. Treating every warning as an automatic release blocker without triage trains developers to ignore the tool entirely. Teams should tune rule sets, baseline legacy findings, and focus human review on high-severity categories.
:::

## Static testing versus dynamic testing (FL-3.1.3)

Static testing and dynamic testing share a common goal: finding defects and improving software quality. They are **complementary**, not interchangeable. A mature quality strategy combines both because each technique excels at exposing different classes of problems.

| Dimension | Static testing | Dynamic testing |
|---|---|---|
| **Execution required?** | No; the work product is never executed | Yes; the software must be compiled, deployed, or run |
| **How defects surface** | Finds defects directly in the artifact | Causes failures; subsequent debugging locates the underlying defect |
| **Artifact scope** | Executable and non-executable work products | Executable software only |
| **Hard-to-reach paths** | Easily inspects rare error handlers and dead code paths | Requires specific test inputs and environment states to reach paths |
| **Quality characteristics measured** | Non-execution qualities (readability, maintainability, complexity, standards compliance) | Runtime qualities (performance efficiency, memory consumption, live concurrency, usability) |
| **Primary inputs needed** | Work product, standards, checklists, analysis rules | Executable build, test environment, test data, test cases |

Understanding what static testing finds **directly** versus what dynamic testing reveals **indirectly** is a frequent point of confusion. When a reviewer reads `if (discount > 100)` and spots a logic flaw, they have identified the defect itself. When an automated end-to-end test applies a coupon and receives a negative invoice total, the test observes a **failure**. An engineer must then debug the system to trace that failure back to the responsible defect.

### Defect types easier or cheaper to find statically

The CTFL v4.0 syllabus highlights specific defect categories where static testing outperforms dynamic testing in speed, reliability, or coverage:

- **Requirement defects**: Contradictions, ambiguities, omissions, duplications, inaccuracies, and inconsistencies across user stories and specifications.
- **Design defects**: Poor modularization, tight coupling, circular dependencies, or inefficient database structures visible in diagrams and schemas.
- **Specific coding defects**: Undefined or undeclared variables, unreachable code, duplicated logic blocks, and excessive cyclomatic complexity.
- **Standards deviations**: Violations of naming conventions, formatting guidelines, documentation templates, or mandatory API patterns.
- **Incorrect interface specifications**: Mismatched parameter counts, incompatible data types, or reversed argument ordering between caller and callee.
- **Certain security vulnerabilities**: Static patterns such as buffer overflows, hard-coded secrets, SQL string concatenation, or unsafe deserialization calls.
- **Test basis coverage gaps**: Missing test cases for a stated acceptance criterion, regulatory clause, or boundary condition discovered during testware review.

Dynamic testing remains indispensable for validating runtime behavior under realistic load, confirming database locking under concurrent traffic, measuring latency, checking browser rendering, and exercising external third-party integrations where source code is unavailable.

### Combining both in one workflow

Consider a pull request introducing a retry loop for an external tax API. Automated static analysis immediately flags a hard-coded fallback timeout, an unreachable `catch` block, and an unlogged exception variable. A human reviewer spots a specification gap: the retry logic ignores HTTP `429 Retry-After` headers. Once fixed, dynamic integration tests spin up a mock API returning `429`, `503`, and slow responses to confirm that actual wall-clock backoff delays stay within SLA bounds. Neither technique alone catches all four defects efficiently.

:::exam-lens Recognizing static versus dynamic wording on CTFL v4.0
Exam items for **FL-3.1.1** through **FL-3.1.3** typically describe a defect or activity and ask you to classify it:
- Keywords like *unreachable code*, *coding standard violation*, *ambiguous requirement*, *found directly*, *non-executable document*, and *maintainability* point to **static testing**.
- Keywords like *runtime failure*, *response time*, *load*, *executed test case*, and *requires debugging to locate the defect* point to **dynamic testing**.
- Remember that **static testing detects defects directly** while **dynamic testing produces failures** that must be analyzed to locate the underlying defects.
- Remember that reviews require only human interpretability, whereas static analysis requires a formal syntax and legal permission to inspect the artifact.
:::

## Practical checklist for adopting static testing

Teams starting from scratch can introduce static testing in lightweight steps without stalling delivery:

- Enable automated formatting, linting, and SAST rules inside CI so basic syntax and security checks run continuously before human review time is spent.
- Add a five-minute requirement sanity check during backlog refinement to catch contradictions, missing negative cases, and untestable phrasing early.
- Keep pull request diffs small enough that reviewers can evaluate logic and interface contracts carefully rather than skimming hundreds of lines.
- Pair static findings with targeted dynamic tests whenever runtime timing, concurrency, external services, or user workflows determine correctness.
