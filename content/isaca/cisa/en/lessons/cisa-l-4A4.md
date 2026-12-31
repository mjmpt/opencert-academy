---
id: cisa-l-4A4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A4]
title: "Audit interfaces from source through destination"
summary: "A retailer's order platform sends sales, payment, and shipping records to several services. Customer support sees mismatched statuses, but each system owner says its own application is healthy."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["System Interfaces", "Evaluate the organization's database management practices"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Communications Protection", "Audit and Accountability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A retailer's order platform sends sales, payment, and shipping records to several services. Customer support sees mismatched statuses, but each system owner says its own application is healthy.
:::


## An interface is a control boundary

System interfaces transfer information or requests between applications, databases, devices, organizations, and providers. They can be batch files, APIs, message queues, database links, or manual exchanges. A service can fail at an interface while each endpoint appears healthy.

The retailer's order platform sends sales, payment, and shipping records to several services. Customer support sees mismatched statuses. The audit should map the information flow, identify source and destination owners, and determine how records are validated, transmitted, received, and reconciled.

:::brief An order is accepted but payment status never arrives
The payment provider processed a transaction, but the callback to the order platform timed out. The provider shows a completed payment, while the order remains pending. The interface needs an exception path that detects the mismatch, assigns an owner, and reconciles the transaction before another payment is requested.
:::

## Document the interface and its purpose

For important interfaces, record source, destination, owner, data elements, direction, frequency, method, authentication, error handling, and business purpose. Identify whether the exchange is synchronous or scheduled and whether a provider or intermediary processes it. The documentation should reflect current operation, not only original design.

Compare interface inventories with architecture diagrams, contracts, application settings, and operating logs. Look for undocumented data extracts, support connections, and local integration scripts. A file transfer may have started as a temporary workaround and become a critical business path without formal ownership.

Determine which data fields are authoritative. A status code can mean different things in two applications. A mapping table should define translations and be controlled when changed. If data is transformed, document logic and test whether the meaning is preserved.

## Protect data in transit and at the endpoints

Interfaces should use approved identities, access, and transmission protections appropriate to the data and risk. The source should send only necessary information. The destination should validate the sender and data. Credentials and keys need controlled storage, rotation, and revocation. These controls can be shared across teams, so responsibilities should be explicit.

Review who can create or change an interface, destination, mapping, and schedule. A developer who can redirect a feed may expose information or alter business records. Changes should be authorized, tested, and logged. Provider changes can also affect customer interfaces and need notification and impact review.

Inspect logs for connection attempts, failures, retries, and administrative changes. Logs should support investigation without exposing unnecessary sensitive data. If a provider keeps the source logs, establish how the organization requests them and how long they remain available.

## Validate completeness and accuracy

Interface controls should detect missing, duplicate, altered, or out-of-sequence records. Techniques include control totals, record counts, checksums, acknowledgements, sequence numbers, validation rules, and reconciliations. The design should match the transaction and system. A count can reveal missing records but not wrong values.

Reconcile source and destination using identifiers and important attributes. If an order export contains 500 records, confirm that the destination received 500 and that key values match. Investigate rejects and partial loads. A file marked delivered may still contain invalid records that the destination excluded.

Test error handling. Determine whether invalid messages are rejected, queued, retried, or silently discarded. Check that the queue has an owner and threshold. Repeated retries can create duplicates if the destination cannot recognize a previously processed request. The system should have a defined way to distinguish a new transaction from a replay where this matters.

| Interface control | Risk addressed | Evidence to inspect |
| --- | --- | --- |
| Authentication | Untrusted party sends or receives data | Service identity, access configuration, connection logs |
| Validation | Invalid or incomplete data enters processing | Rules, rejected records, test results |
| Reconciliation | Records are lost, duplicated, or changed | Counts, totals, identifiers, exception resolution |
| Error queue | Failures remain unnoticed | Queue metrics, alerts, ownership, tickets |
| Change control | Mapping or destination is altered without approval | Change request, review, test, deployment record |
| Monitoring | Interface degradation affects the business | Service measures, alerts, incident records |

## Monitor availability and timing

Interface availability includes timely transfer and processing, not just network connection. A batch that completes after a business deadline may be functionally unavailable. Define service expectations, monitor latency and queue age, and alert owners when thresholds are exceeded.

Time synchronization affects event ordering and incident analysis. Check whether source and destination timestamps use consistent time zones and whether the system records when an event occurred versus when it was received. A delayed message can be valid or stale depending on business rules.

Capacity matters as volumes grow. A queue may handle ordinary activity but fail during a seasonal peak. Review trends, thresholds, backlog, and resource plans. If a service provider limits throughput, confirm that contractual performance and monitoring reflect the organization's needs.

## Evaluate manual interfaces

Manual transfers also create interfaces. A staff member may export a file, edit columns, and upload it to another system. Risks include incorrect selection, unauthorized changes, insecure storage, and missed uploads. The process should define roles, verify totals, preserve evidence, and protect temporary copies.

Observe a manual exchange and trace sample records. Compare the source output, transformation, destination import, and reconciliation. Determine whether staff can alter data without independent review. If a spreadsheet is used as an integration tool, identify its owner, version, formulas, access, and change controls.

## Work through the payment callback

The audit team traces a sampled payment through the order platform, provider, callback, and final order status. It compares identifiers, timestamps, messages, retries, and reconciliation records. The team finds that a timeout leaves the order pending, while a later callback is not matched because its reference format differs.

The auditor should determine how many transactions were affected, whether customers were charged twice, and whether staff identified and resolved mismatches. It should inspect the mapping change process and test the correction. The finding should focus on the interface matching and exception control, not claim that either endpoint was unavailable.

## Review interface governance over time

Interfaces evolve as business processes and providers change. Review whether owners reassess mappings, destinations, credentials, volumes, and error conditions after material updates. Retire obsolete connections and remove their credentials. When an interface is replaced, reconcile records across the transition period so a brief overlap does not create duplicates or omissions. Document review results and assign correction of discovered gaps to a named service owner.

## What this objective tests

Look for mapped ownership, protected transfer, controlled configuration, validation, reconciliation, error handling, and monitoring. The strongest response follows a record across the interface and checks that exceptions reach an accountable owner.

:::exam-lens Test both endpoints and the handoff
Choose the response that validates source and destination data, checks error and retry behavior, and confirms reconciliation. A successful connection does not prove that records arrived complete and correct.
:::
