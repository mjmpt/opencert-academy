---
id: itil-l-3.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: en
title: "Transition activities"
summary: "Explain transition work that moves offerings safely into live use."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Summer Exam-Timetabling Cutover Failure
A school network migrates its exam-timetabling service to a new platform over the summer break. Functional software tests passed in May, teacher webinars finished in June, and the vendor stamped "Ready" in July. On August registration morning, dozens of examination rooms are missing from migrated data, screen-reader accessibility fails for candidates, and the service desk is still reading troubleshooting scripts written for the retired system. **Transition** failed because passing feature tests is only one slice of moving an entire service safely into live use.
:::

## Transition prepares all four dimensions for live use

**Transition** activities bridge the gap between a tested build and safe, confident daily operation. Checking only whether code works leaves people, migrated data, support procedures, and external vendors exposed on launch morning.

| Readiness dimension | Transition evidence required before go-live | August failure it would have caught |
|---|---|---|
| **Information & Technology** | Reconciled room/exam data signed off by school offices; peak registration load and assistive accessibility tested | Missing examination rooms and failed accessibility checks |
| **Organizations & People** | Support analysts trained and rehearsed on real registration incidents; schools briefed on launch-day contacts | Confused help desk agents quoting outdated procedures |
| **Value Streams & Processes** | Updated runbooks, clear communication notices, and a **rehearsed rollback plan** with named decision trigger and owner | Improvised panic and revival of old paper workarounds |
| **Partners & Suppliers** | Confirmed vendor peak-window staffing, escalation contacts, and response times | Slow supplier escalations during peak registration morning |

## Readiness gates beat calendar pressure

A **readiness gate** evaluates objective evidence against pre-agreed go/no-go criteria before cutting over to production. Gates are not red tape when every criterion maps directly to a real operational failure mode (reconciled data, defect threshold, trained support cover, rehearsed rollback, confirmed supplier cover).

When a fixed calendar date collides with failed readiness evidence, pushing ahead anyway converts optimism into live consumer risk. Either fix the blocking gap, narrow the launch scope, or execute the contingency plan explicitly under the accountable owner.

## Early Life Support (ELS) closes the learning loop

Even well-rehearsed transitions meet surprises in production: real traffic spikes, unexpected user questions, and vendor handoff delays behave differently than test labs. **Early Life Support (ELS / hypercare)** provides temporary heightened protection during the first live window:

- Dedicated extra support staffing and fast escalation directly to build engineers.
- Daily review of incident themes, data quality, and consumer outcomes.
- Structured routing of real-world findings back into **Design**, **Build**, and **Continual Improvement** before small transition hiccups harden into permanent user distrust.

Scale Early Life Support to match **risk and peak demand**: a school timetabling platform used heavily during August registration needs intense cover during registration week and lighter normal operations afterward.

```text
Rebuilt transition readiness checklist (Exam Timetabling):
- Data gate:       100% room & candidate tables reconciled + signed by school registrars
- Peak & access:   Load-tested at 2x peak registration + assistive screen-reader pass
- Support gate:    New help desk scripts live; top 10 incident drills rehearsed
- Rollback gate:   Rehearsed fallback trigger + named Service Owner go/no-go authority
- Early life:      Daily ELS huddle during registration week; taper only after 5 stable days
```

:::predict Predict before checking: a project sponsor argues that because the vendor's QA suite passed 100% of functional test cases, the service desk does not need updated scripts or rollback rehearsals before launch day. Which two readiness areas are missing?
**People/Process readiness (updated support scripts and rehearsed desk drills) and Transition risk control (rehearsed rollback trigger and owner).** Functional testing proves software behaviour in isolation; it never proves that support staff can recover live users or fall back cleanly if peak registration breaks.
:::

:::warning Transition anti-patterns that break launch week
- **Equating software QA with service readiness**: untested data migrations, outdated support scripts, and unconfirmed supplier peaks sink technically working releases.
- **Letting launch dates override failed gates**: a calendar deadline without readiness evidence turns hope into public outage.
- **Training end users while forgetting the service desk**: agents holding yesterday's scripts lose user trust within the first hour.
- **Writing rollback plans without rehearsing triggers**: an untested rollback becomes guesswork under peak pressure.
- **Ending attention at go-live**: skipping Early Life Support leaves early friction unaddressed until staff revert to shadow spreadsheets.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-3.4 transition checkpoints
- Distinguish **build/feature testing** from **Transition readiness** across people, processes, migrated data, technology, and partners.
- Gate go-live on **objective readiness evidence** rather than calendar pressure alone, including a **rehearsed rollback plan** with a named trigger and owner.
- Use **Early Life Support (ELS)** scaled to risk and peak usage to stabilize live service and feed real operational evidence back into design and continual improvement.
:::
