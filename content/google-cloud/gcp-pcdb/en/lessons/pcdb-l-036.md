---
id: pcdb-l-036
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-3.1
lang: en
title: Convert database schemas before a heterogeneous migration
summary: Assess engine differences, use conversion tooling as a draft, and validate converted objects before moving
  production data.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/database-migration/docs/overview
  title: Database Migration Service overview
  checked: '2026-12-13'
  expect:
  - Heterogeneous migrations
  - Conversion workspaces
  - interactive SQL editor
- url: https://docs.cloud.google.com/database-migration/docs
  title: Database Migration Service documentation
  checked: '2026-12-13'
  expect:
  - From Oracle to Cloud SQL for PostgreSQL
  - supported databases
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A logistics company is consolidating an Oracle order system into Cloud SQL for PostgreSQL. The initial data copy is not the hard part. The system depends on Oracle-specific packages, sequences, triggers, and stored procedures that calculate freight charges. The migration lead must separate objects that convert cleanly from code that needs redesign, then decide when the data move is safe to rehearse.
:::

:::predict A converted Oracle procedure compiles in PostgreSQL, but uses source package state with no direct equivalent. Is compilation sufficient for acceptance?
No. Treat compilation as syntax evidence only. Map the package behavior to an explicit redesign, test boundary cases and permissions under the application role, and have the business owner accept results before the object passes the migration gate.
:::

## What you need to know

### Heterogeneous migration includes semantic conversion

A heterogeneous migration changes database technology. The destination engine may represent data types differently, implement functions differently, or lack an equivalent for a source feature. A schema conversion tool can translate supported objects and flag objects that need attention. Conversion output is not proof of functional equivalence. The team must understand the source behavior and verify that the destination behaves the same for the business cases that matter.

For example, Oracle packages may group procedures and state in ways PostgreSQL does not reproduce directly. A team might move logic into application services or redesign it as PostgreSQL functions. Either choice affects deployment, permissions, transaction handling, and test coverage. The correct destination design depends on the system, so do not mechanically rename syntax and assume the result is safe.

Data type conversion deserves special review. Numeric precision and scale, timestamps and time zones, character encodings, large objects, and empty versus null values can affect calculations or comparisons. A conversion that loads every row can still alter meaning. Create test cases around boundary values, daylight-saving transitions where relevant, and values close to declared precision limits.

### Use conversion workspaces as an assessment loop

DMS conversion workspaces support initial schema conversion, review in an interactive SQL editor, and customization directives for cases where standard rules need adjustment. Use the workspace to expose conversion issues and estimate remediation effort. Review generated SQL with database engineers who understand both engines. Track each issue with a disposition: accepted conversion, manual rewrite, application change, unsupported feature requiring redesign, or removal after owner approval.

Do not migrate production data before deciding how unresolved objects will be treated. A procedure used only by an obsolete report may be retired, but that decision needs an application owner. A trigger that enforces a business invariant cannot simply be dropped because the target lacks identical syntax. Identify its callers and move the invariant to a deliberate replacement location.

### Rehearse data and application behavior together

Schema checks and data checks answer different questions. Schema comparison checks object definitions. Data comparison checks whether the expected records and values arrived. Application tests check behavior across queries, transactions, error handling, and concurrency. The test plan should use representative workflows, including failure paths such as duplicate order submission and retry after timeout.

For continuous movement, the initial load and ongoing CDC must both be tested. Verify that updates and deletes are represented correctly, and determine whether any source tables need special handling. Check how sequences or generated identifiers behave after the migration. Confirm that destination roles have least-privilege access and that application connection configuration uses the intended identity.

| Review area | Conversion question | Evidence to collect |
|---|---|---|
| Schema objects | Did tables, indexes, constraints, views, and routines convert as intended? | Conversion report and reviewed target definitions |
| Data meaning | Are values preserved under destination types and collation? | Counts, sampled comparisons, boundary-value tests |
| Application logic | Do transactions and business rules still produce correct outcomes? | Automated workflow tests and owner sign-off |
| Operations | Can the team monitor, back up, and restore the target? | Runbook rehearsal and recovery evidence |
| Security | Do users and applications have the correct permissions? | Role matrix and connection tests |

### Establish a migration rehearsal gate

A rehearsal should use a production-like copy with sensitive data protected according to policy. Measure duration for snapshot loading, conversion deployment, validation, and cutover steps. Confirm the target has enough capacity for load and expected steady-state use. The goal is not only to estimate runtime. It is to find blockers while the source remains authoritative.

Classify every difference by severity and owner. A cosmetic naming difference might be accepted. A changed rounding result in freight calculation is a release blocker. The migration lead should publish a decision log with issue, impact, fix, test, and approver. Re-run conversion after directives or schema changes so that the reviewed output corresponds to the version that will be used.

## How it works in practice

The logistics team inventories Oracle schemas and maps dependencies from the order API, billing batch, and reporting jobs. It creates a conversion workspace and runs the available automatic conversion. Engineers inspect generated PostgreSQL definitions, then categorize unsupported packages and functions. One freight calculation becomes an application service with tests; an unused report procedure is removed after its owner confirms retirement.

The team then deploys the converted schema in a rehearsal project and migrates a recent database copy. A comparison job checks counts and selected values for orders, line items, and freight totals. The QA team runs order creation, amendment, cancellation, and retry workflows against the destination. Test results are attached to the migration record. The production plan includes an explicit stop condition if a critical calculation differs or a required object remains unowned.

```text
Conversion assessment
  source inventory -> generated conversion -> engineer review
  -> remediation register -> revised conversion -> target schema test

Migration rehearsal
  source snapshot -> destination load -> CDC catch-up
  -> data validation -> application tests -> cutover timing review
```

The diagram is a sequence of review stages, not an instruction to enable a particular migration job. The DMS guide for the chosen source and target defines supported versions, prerequisites, and configuration. Before production, the team reruns conversion from the approved source definition and confirms the rehearsal result is still applicable. Any intervening schema change resets the affected validation gate.

The change authority receives a concise evidence package: source and target versions, conversion exceptions, test results, expected write pause, monitoring owner, and fallback decision. The database team does not declare success based only on a green conversion report. It declares readiness when object conversion, data correctness, application behavior, and operating procedures all have evidence.

:::warning Common pitfalls
- **Treating generated SQL as automatically correct.** Review semantics, not just syntax, with engineers who know both engines.
- **Dropping an unsupported object to clear a report.** Find its callers and obtain an owner-approved replacement or retirement decision.
- **Testing only ordinary values.** Include precision boundaries, null handling, date behavior, and retry paths.
- **Comparing row counts as the only data test.** Check representative values and business calculations as well.
- **Using rehearsal results after the source schema changes.** Re-run conversion and the tests affected by that change.
:::

:::exam-lens Exam focus
- Recognize that heterogeneous migration requires schema and object conversion in addition to data movement.
- Use conversion workspaces and generated output as review aids, not as an automatic correctness guarantee.
- Distinguish schema validation, data validation, application testing, and operational readiness.
- Identify incompatible routines and types as remediation decisions with application owners.
- Tie production readiness to a rehearsed cutover and explicit unresolved-issue gate.
:::

## Summary

- Cross-engine movement changes database semantics as well as storage location.
- Automated conversion helps discover and translate supported objects.
- Engineers must classify and remediate unsupported or behavior-changing objects.
- Validate schema, data values, application workflows, operations, and access separately.
- Rehearse with representative data and measure the complete cutover path.
- Re-run relevant checks whenever the approved source definition changes.
