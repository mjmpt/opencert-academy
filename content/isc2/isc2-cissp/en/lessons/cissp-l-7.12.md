---
id: cissp-l-7.12
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.12]
lang: en
title: "Test disaster recovery plans"
summary: "Why and how to test DR plans: read-through, walkthrough or tabletop, simulation, parallel and full interruption tests, how to choose among them, and how to measure and improve results."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/84/final
    title: "SP 800-84, Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities (NIST)"
    checked: 2026-11-25
    expect: ["exercise"]
  - url: https://csrc.nist.gov/glossary/term/tabletop_exercise
    title: "Tabletop exercise (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["tabletop"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An online travel agency's DR plan says its booking platform can fail over to a second cloud region in two hours. The plan has existed for three years and has never been tested beyond a review of the document. A new CTO asks for proof before peak season. The operations manager proposes switching off the primary region on a Saturday to see what happens. The CISO and the business continuity manager object: a full cut-over without any earlier testing could turn a test into a real outage at the worst time. They propose a test program that builds confidence step by step, from a document review to a full failover. This lesson covers those test types and how to choose among them.
:::

## What you need to know

### Why test

A DR plan that has not been tested is a set of assumptions. Testing shows whether the plan is accurate, whether people know their roles, whether the technology works and whether RTO and RPO targets can be met. It also trains the staff. NIST SP 800-84 describes test, training and exercise programs for IT plans and treats them as an ongoing cycle, not a one-time event.

### Test types

| Test type | What happens | Disruption | Confidence gained |
|---|---|---|---|
| Read-through (checklist) | Plan owners and team members review the plan and check contacts, steps and resources | None | Finds outdated or missing content |
| Walkthrough or tabletop | Team members meet and talk through a scenario step by step, guided by a facilitator | None | Tests understanding, roles and decisions |
| Simulation | A realistic scenario is played out; teams perform actions up to, but not including, actually switching production | Low | Tests procedures, tools and coordination |
| Parallel | Systems are brought up at the alternate site and run alongside production, which keeps running | Low to moderate | Proves the recovery site and data actually work |
| Full interruption (cut-over) | Production is shut down and operations move to the alternate site | High | Strongest proof; real risk of outage |

### Tabletop and functional exercises

NIST SP 800-84 describes a **tabletop exercise** as a discussion-based exercise where personnel meet to discuss their roles and responses to a scenario. **Functional exercises** let personnel perform their duties in a simulated operational environment. Both are useful: tabletops are cheap and good for decisions and communications; functional tests check that procedures and systems really work.

### Choosing a test

The choice depends on the maturity of the plan, the risk the business will accept, and what needs proving.

- New or changed plans start with read-throughs and tabletops.
- Once the plan is stable, simulations and parallel tests prove the technology.
- Full interruption tests are reserved for mature plans, carefully scheduled, with management approval and a tested rollback.
- Different components can be tested separately: a restore test for one database, a failover test for one application, a call-tree test for communications.

### Planning a test

A test plan states the objectives (for example, "restore booking database within the RPO of 15 minutes"), scope, scenario, participants, schedule, success criteria, safety measures and rollback, observers and how results will be recorded. Management approves tests that carry risk.

### Measuring and improving

During the test, observers record times, problems and deviations from the plan. Afterward, an **after-action report** compares results with objectives, lists gaps and assigns improvement actions with owners and dates. The plan is updated, and the next test checks that the fixes work.

### When to test

Test at a regular interval, such as at least annually for critical systems, and after major changes: new systems, new sites, reorganizations or significant changes to infrastructure. Results feed the security process data reported to management.

### Who takes part

A useful test involves the people who would act in a real event, not only the IT team. Business owners confirm that recovered systems really support their work, communications staff practice their messages, and suppliers that run part of the service join where contracts allow. Independent observers, often from internal audit or the BC office, record what happened without taking part, which keeps the after-action report honest.

## How it works in practice

### The travel agency's test program

```text
Month 1  Read-through: owners update contacts, runbooks, cloud account details
         Found: runbook uses an old database name; two contacts left the company
Month 2  Tabletop: scenario "primary region outage at 10:00 on a peak Saturday"
         Found: unclear who declares; marketing would keep sending promo emails
Month 3  Simulation: teams execute runbooks in a staging copy of the DR region
         Result: app tier up in 70 min; database restore took 3 h (target 2 h)
         Fix: switch from nightly backup restore to continuous replication
Month 4  Parallel: DR region runs with replicated data; synthetic bookings tested
         Result: RTO 85 min, RPO 2 min; payment provider allow list was missing DR IPs
Month 6  Full interruption (approved, low-traffic window, rollback plan ready):
         production region traffic moved to DR for 4 h; real bookings processed
         Result: RTO 52 min; one reporting job failed; fixed in plan v3.1
```

### Success criteria example

```text
Objective 1: booking API available in DR region within 2 h of declaration
Objective 2: data loss not more than 15 minutes of bookings
Objective 3: customers notified within 30 min using the approved template
Objective 4: all security controls (WAF, logging, MFA) active in DR region
```

### Select a test that proves the missing claim

The travel agency's plan says regional failover takes less than two hours. A read-through confirms that contact names and cloud account details are current, but it does not measure recovery. The team next runs a simulation in a staging copy and records that the application starts in 70 minutes while the database restore takes three hours. That result misses the target, so the team assigns a change to the recovery method and schedules a second simulation. After the simulation meets its timing criteria, a parallel test can verify that the alternate environment accepts replicated data while production remains active. Before any full interruption, management reviews the scope, customer impact, success criteria and rollback steps. Observers record the declaration time, service availability, data point and business validation. The after-action report names each gap, owner and due date. A later test checks whether the change worked. Each step answers a different question, so the team does not treat a current runbook or a successful staging startup as proof that a production cut-over is safe. The observer also records decisions and communication delays, since the exercise evaluates people and coordination as well as technical recovery. The report should distinguish a target missed during the exercise from a test that stopped early for safety. The distinction guides remediation and determines what the next exercise must prove.

:::predict The travel agency's staging simulation starts the application in 70 minutes, but database restore takes three hours against a two-hour objective. What should the test lead recommend next?
Record the missed target, assign an owner to change the recovery method, and repeat the simulation against the same criteria. Once the procedure is stable, use a parallel test to prove the alternate environment. Consider a full interruption only with approval, defined rollback and clear success measures.
:::

:::warning Common pitfalls
- **Starting with a full interruption test.** Build confidence with lower-risk tests first.
- **Only testing on paper.** Tabletops do not prove that systems can be restored.
- **No success criteria.** Without targets, every test can be called a success.
- **Testing without management approval.** Risky tests need explicit approval and rollback.
- **Not fixing findings.** The value of a test is in the improvements that follow.
- **Testing once.** Systems and people change; test regularly and after major changes.
:::

:::exam-lens Exam focus
- Order DR test types from least to most disruptive.
- Choose a test type for a plan's maturity and the business's risk tolerance.
- Distinguish tabletop (discussion-based) from functional or parallel tests.
- Describe test planning, success criteria and after-action reporting.
:::

## Summary

- Untested DR plans are assumptions; testing proves and trains.
- Read-through and tabletop tests cause no disruption and find plan and role gaps.
- Simulations and parallel tests prove procedures and recovery technology.
- Full interruption tests give the strongest proof but carry real risk.
- Every test needs objectives, success criteria, approval and an after-action report.
- Test regularly and after major changes, and track fixes to closure.
