---
id: pde-l-4.3b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-4.3]
lang: en
title: "Sharing data outside and across clouds: contracts, expiry and stream sharing"
summary: "Referenced listings keep external data under publisher revocation. Transformation and minimisation precede any external publication. Stream sharing delivers live events with central control. Expiry dates encode contract ends as technical facts. Audit logs evidence partner reads for contract files."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/analytics-hub-manage-exchanges
    title: "Manage data exchanges in BigQuery sharing (Google Cloud)"
    checked: 2026-12-10
    expect: ["data exchanges"]
  - url: https://cloud.google.com/bigquery/docs/analytics-hub-stream-sharing
    title: "Stream sharing with Pub/Sub (Google Cloud)"
    checked: 2026-12-10
    expect: ["sharing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A logistics platform must share live shipment events with carrier partners in other clouds, give an auditor read access for one quarter, and stop sharing yesterday with a partner whose contract ended. File drops arrive late and break downstream planning, while direct database access from partners is forbidden by policy. The architect must combine BigQuery sharing exchanges for governed datasets, stream sharing over Pub/Sub for live events, de-identification before anything leaves, and contractual expiry enforced by revocation rather than by trusting partners to delete copies.
:::

:::predict A carrier contract ended yesterday. Audit records show its subscription still active, and the partner has queried the publisher-owned shipment view; the stream also carries current status events. Which immediate action enforces the end date?
Revoke the partner subscription and verify access cessation in the audit record, then review any separately authorized stream subscription. Contract notice alone does not remove a still-active technical grant.
:::

## What you need to know

### External sharing still references the asset

Cross organisation sharing through BigQuery sharing exchanges follows the internal pattern with stronger boundaries. The publisher creates an exchange for the partner audience, lists approved assets with terms, approves subscriptions, and retains the authoritative data in the publisher project. Consumers query references through their own project identities, so audit logs record partner reads against publisher assets. Cross cloud consumers still need Google Cloud identities for BigQuery sharing, which the subscription grant provides under the exchange terms. The exam property remains revocation power: ending a contract revokes the subscription and partner queries stop, with no copy deletion request to verify. File based sharing cannot offer that property. Stems that stress contract end dates and partner misbehaviour point at referenced sharing as the only enforceable design.

### De-identify before data leaves

Anything shared externally passes classification and transformation first, the discipline from the protection lesson. Identifiers needed for operational joining may tokenise consistently under contract, while analysis sharing uses aggregates or masked fields. Sensitive Data Protection inspection jobs can validate outgoing views and files before publication, recording profiles for audit. The publisher shares the transformed shape, never raw tables, unless the contract explicitly requires row level data under heavy controls. Exam traps offer direct partner access to production tables for convenience. The perimeter and classification lessons refuse that shape. External sharing exposes a minimised, transformed, listed asset, with the publisher retaining the raw evidence.

### Stream sharing for live events

Shipment events lose value in hourly files. Stream sharing through Pub/Sub topics lets publishers distribute live events to subscribers across organisations with the same referenced model: the publisher owns the topic, subscribers consume through subscriptions, and access revokes centrally. BigQuery sharing supports stream listings that curate Pub/Sub topics for subscribers who need real time flows. Ordering, retention, and schema contracts apply as in internal streaming design, with partner consumers scaling independently. Exam stems that combine live operational need with partner boundaries describe stream sharing, where file drops fail latency and direct topic access fails governance. Choose stream sharing when freshness is the point of sharing and files arrive too late to matter.

### Contracts become technical controls

Sharing agreements specify purpose, allowed fields, retention by the consumer where copies are unavoidable, audit rights, and termination duties. Technical controls encode the enforceable parts: listing scope limits assets, view definitions limit fields, subscription approval records purpose, expiry dates end access, and audit logs evidence reads. Quarterly auditor access becomes a subscription with an end date and a read only view, reviewed at expiry rather than extended by inertia. The design lesson is alignment: every contract clause that can be a control should become one, and the remaining clauses become listing terms consumers accept. Exam answers that rely on partner promises where a technical control exists lose to answers that encode the clause. Governance you can enforce beats governance you can only request.

### Cross cloud identity and audit continuity

External sharing across clouds adds identity complexity that designs must state plainly. Partners authenticate with Google Cloud identities granted through the exchange subscription, while their internal systems map users to those identities under their own controls. Publisher audit logs record the granted identities and query activity, giving contract enforcement evidence even when partner internal attribution sits on their side. Data residency clauses follow the publisher asset location, because referenced queries execute against governed storage rather than copies in partner clouds. Network paths and egress charges for cross cloud queries belong in the commercial model before subscriptions launch. Exam stems sometimes imply that external consumers must copy data into their cloud to query it, which referenced sharing disproves. The publisher retains storage, identity grants, and revocation. Partners bring workloads to the asset under contract. That separation is the enforceable core of external sharing.

Contract renewals need technical preparation before legal signatures. Usage reports per partner, field level access logs, and residency evidence assemble automatically from exchange audit trails, turning renewal conversations into reviews of actual consumption. Dormant partner subscriptions surface before renewal signatures extend them by inertia. Deletion or return duties for any partner held copies, where contracts allowed copies at all, get verified against the assets actually shared. Exam scenarios stress termination enforcement, which referenced sharing provides, and renewal discipline is its quieter sibling. Platforms that cannot report partner usage negotiate blind and renew broadly. Encode reporting into the exchange operations rhythm quarterly, with stewards presenting consumption beside value delivered. External sharing then behaves like a managed product line with customers, contracts, and evidence, rather than a one time favour extended by correspondence. Renewal criteria stated in listing terms let both sides plan continuations or orderly exits.

## How it works in practice

The publisher defines the de-identified shipment view that carrier listings will reference, then publishes it in an exchange for carriers with a Pub/Sub stream listing for live events. The statement below creates the safe view shape the contract allows partners to query.

```sql
CREATE OR REPLACE VIEW `data-prod-01.sharing.shipments_partner`
AS
SELECT
  shipment_id,
  carrier_code,
  status,
  promised_date,
  delivered_date
FROM `data-prod-01.integration.shipments`
WHERE customer_ref IS NOT NULL
```

Carrier subscribers query the shipment view in place within the fields the contract allows, while live events flow through the stream listing subscriptions the platform operates. When the terminated partner subscription is revoked, its queries stop immediately and the audit log shows the last access date for the contract file. The auditor subscription carries a quarter end expiry that must be renewed deliberately. External sharing now behaves like internal sharing with harder contracts, which is exactly the posture legal asked for.

Onboarding a carrier in another cloud, the logistics platform grants subscription identities scoped to the shipment view and records the residency clause against the publisher location. Query audit logs show partner activity under those identities for the quarterly contract review. Egress estimates from the first month feed the commercial renewal. When a second carrier joins, onboarding repeats the same identity and listing pattern without new data movement.

### Comparison

| External need | Sharing mechanism | Enforcement property |
| --- | --- | --- |
| Partner dataset queries | Exchange listing over a safe view | Publisher revocation stops reads |
| Live event flows | Pub/Sub stream sharing | Topic owned by publisher, revocable |
| Quarterly auditor review | Subscription with expiry date | Access ends unless renewed |
| Identifier heavy contract | Tokenised transformed shape | Raw tables never leave the publisher |

Encode contract clauses as listing scope, view shape, expiry, and audit logs. Promises alone expire unenforced.

:::warning Common pitfalls
- Granting partners direct access to production tables for convenience.
- Sharing raw identifiers where tokenised or aggregated shapes suffice.
- Depending on partners to delete copies after contract termination.
- Sending hourly files for a live operational decision.
- Letting auditor subscriptions renew by inertia past their purpose.
:::

:::exam-lens Exam focus
- Publish external assets as referenced listings under publisher control.
- De-identify and minimise fields before anything leaves.
- Use stream sharing for live partner events instead of files.
- Translate contract clauses into technical controls and expiry.
:::

## Summary

- Referenced listings keep external data under publisher revocation.
- Transformation and minimisation precede any external publication.
- Stream sharing delivers live events with central control.
- Expiry dates encode contract ends as technical facts.
- Audit logs evidence partner reads for contract files.
