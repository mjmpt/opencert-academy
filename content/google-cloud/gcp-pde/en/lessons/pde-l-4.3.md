---
id: pde-l-4.3
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-4.3]
lang: en
title: "Sharing data inside the organization: BigQuery sharing, views and secure access"
summary: "Referenced sharing keeps ownership and updates with the publisher. Authorised views expose safe columns without base table grants. Listings make shared assets findable, owned, and contracted. Revocation works instantly when subscribers hold references. Minimise what is shared to the shape the question needs."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/analytics-hub-introduction
    title: "Introduction to BigQuery sharing (Google Cloud)"
    checked: 2026-12-10
    expect: ["sharing"]
  - url: https://cloud.google.com/bigquery/docs/views-intro
    title: "Introduction to views in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["views"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Three business units need the same customer aggregate, each with different column permissions, and legal requires that sharing never copy sensitive tables into personal projects. The old pattern emails extracts landing in everyone personal drives. The data platform lead must design internal sharing with BigQuery sharing exchanges and listings, authorised views that expose only safe columns, and expiry and ownership rules so shared assets remain governed after the first successful handover.
:::

:::predict A business unit needs only regional customer counts and risk segments. The publisher can create an authorised aggregate view; an older proposal grants direct access to the base table, while an emailed extract cannot be revoked. Which option best matches the stated need?
Publish the aggregate authorised view through a governed listing and approve a subscription. It limits the shared shape and preserves publisher control; the base grant is broader and the extract survives revocation.
:::

## What you need to know

### Share references, not copies

BigQuery sharing, formerly Analytics Hub, lets publishers create data exchanges containing listings that reference shared datasets, views, and tables owned by the publisher. Subscribers discover and request access, then query the shared assets in place without receiving physical copies in their projects. The publisher retains ownership, applies updates centrally, and can revoke access, which ends the extract sprawl pattern. Internal sharing uses the same machinery as external sharing, with exchanges scoped to the organisation audience. Exam stems that complain about stale emailed copies and uncontrolled duplicates expect referenced sharing with publisher ownership. The property to state in answers is no replication: subscribers query the governed asset, so corrections propagate instantly and deletion at source ends every downstream read.

### Authorised views shape safe columns

An authorised view runs with the permissions of its owner for the underlying tables, while the consumer needs permission only on the view. Sharing a view that selects safe aggregate columns exposes exactly that shape, hiding identifiers and sensitive fields that never enter the view definition. Views can also apply row filters, such as one region consumer at a time, without splitting tables. The pattern needs care: view owners must hold access to base tables, and view changes require the same testing as table changes because consumers depend on the shape. Exam scenarios that need different teams to see different columns of one governed table describe authorised views with least privilege column selection. Granting direct table access to achieve the same result over exposes every column.

### Listings carry contracts and ownership

A listing is the sharing unit consumers browse: title, description, owner, schema preview, and terms of use. Exchanges organise listings for audiences such as one business unit or the whole group. Subscription approval workflows let publishers approve subscribers, record purpose, and set expiry where supported by the arrangement. Ownership in the listing routes questions and access requests to accountable stewards. The exam pattern mirrors catalog lessons: findable, owned, classified assets share safely, anonymous tables dropped into a project do not. Publishers curate listings like products, with freshness promises and support contacts. Subscribers stop hunting personal drives because the exchange is the governed front door.

### Expiry and revocation close the lifecycle

Sharing arrangements end: projects finish, staff move, regulations change. Publisher controls let access be revoked centrally, which referenced sharing makes effective immediately because subscribers hold no copies to retain. Expiry dates on subscriptions and periodic access reviews catch arrangements outliving their purpose. Data minimisation applies throughout: share aggregates where aggregates answer the question, views where shape differs, and raw tables only where the consumer genuinely needs row level data under contract. Exam stems that ask how to end access when a vendor contract terminates expect publisher revocation of the shared reference. Deleting subscriber copies by request is unverifiable. Revoking the reference is absolute, which is why referenced sharing wins these scenarios.

### Subscription lifecycle and purpose recorded at approval

Internal sharing arrangements decay unless subscriptions carry purpose and expiry from approval day. A listing subscription approved for a quarter end analysis becomes permanent access by inertia, widening exposure to data the owner no longer expects to share. Approval records state business purpose, requesting owner, approved shape, and review date, stored with the listing rather than in email threads. Automated reminders route renewals to stewards who revalidate need against current projects. Dormant subscriptions with no queries in ninety days flag for revocation review. Exam stems stress revocation power at contract end, which only works when the arrangement was structured as a revocable reference from the start. Purpose limitation also guides shape minimisation at renewal: a project that only needs region aggregates should not retain row level access because the first request asked broadly. Subscription governance turns sharing from a one time grant into a managed lifecycle with owners, reviews, and endings.

Listing quality determines whether shared assets get reused or routed around. Publishers should treat descriptions, example queries, freshness notes, and column definitions as product copy reviewed like release notes. A listing whose preview hides grain and sensitivity units forces consumers into trial queries against governed assets, generating support load the publisher then resents. Usage telemetry shows which listings earn subscriptions and renewals, while search terms that return nothing reveal unmet demand. Quarterly listing reviews retire duplicates and merge rivals under steward arbitration. Exam sharing scenarios focus on mechanics, yet adoption decides whether mechanics matter. A governed exchange with poor listings loses to personal extracts on convenience, recreating the sprawl the platform exists to end. Invest in listing craft, measure reuse, and assign stewards who answer consumer questions inside the exchange surface. Sharing is a product with customers, not a permission bit.

## How it works in practice

The publisher defines a safe view over the customer aggregate, then prepares the exchange listing for the three business units. The SQL below creates the authorised view shape with regional filtering columns only.

```sql
CREATE OR REPLACE VIEW `bank-prod-01.sharing.customer_summary`
AS
SELECT
  country_code,
  risk_segment,
  COUNT(DISTINCT customer_id) AS customers,
  SUM(balance) AS total_balance
FROM `bank-prod-01.integration.customer`
GROUP BY country_code, risk_segment
```

Business units subscribe to the listing and query the view in place, applying their own regional filters in permitted ways while identifiers never enter the shared shape. A correction to the integration table appears in every subscriber query at once, and revoking a finished unit subscription ends its access the same day. Extract emails stop because the exchange delivers fresher data than any inbox could. Sharing became a governed product with an owner instead of a favour between analysts.

Adding purpose and expiry to subscription approvals, the platform flags forty dormant arrangements in the first review. Stewards revoke unused access and narrow three row level subscriptions to aggregate views after purpose review. Business units keep their needed data without interruption because renewals happen before expiry with owner confirmation. Sharing audits become export exercises over recorded purposes instead of reconstruction from memory.

### Comparison

| Sharing need | Mechanism | Why it fits |
| --- | --- | --- |
| Same table, safe columns only | Authorised view in a listing | Consumers lack base table access |
| Many teams, current data | BigQuery sharing exchange | Referenced access, no copies |
| Temporary project access | Subscription with expiry review | Publisher revokes centrally |
| Discoverable ownership | Curated listing metadata | Steward routes questions and approvals |

If revocation must work, the subscriber must hold a reference rather than a copy. That single property decides most sharing questions.

```oca-lab
{
  "id": "internal-sharing-branch",
  "type": "branch",
  "title": "Choose a governed internal share",
  "prompt": "Use the case evidence to select the next administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A department requests regional counts and risk segments, not customer identifiers. A publisher-owned authorised view can provide both fields, while direct table access would expose names and account details. What should the platform publish?",
      "choices": [
        {
          "label": "List the authorised aggregate view in the governed exchange and approve the department subscription for that purpose.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The department can query the approved aggregate.",
          "explain": "The view limits available columns by construction. A usage request is not an enforcement boundary, and referenced subscription remains revocable."
        },
        {
          "label": "Grant the department direct base-table access and ask analysts to avoid selecting identifiers.",
          "verdict": "avoid",
          "outcome": "The grant also exposes identifiers.",
          "explain": "A request to omit columns leaves the base table readable by the department."
        }
      ]
    },
    "followup": {
      "prompt": "A project ends and its owner confirms there is no continuing need. The department still has an active listing subscription, and no extract was created. What action ends access cleanly?",
      "choices": [
        {
          "label": "Leave access in place because the data was never copied into the department project.",
          "verdict": "avoid",
          "outcome": "The department can continue querying after the agreed end date.",
          "explain": "A live subscription permits reads without a local copy."
        },
        {
          "label": "Revoke the subscription and verify that subsequent access is denied in the publisher audit evidence.",
          "verdict": "best",
          "outcome": "The publisher can demonstrate when access ended.",
          "explain": "A reference is still an active grant. Revocation ends the authorization; absence of a local copy does not end an active subscription."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Emailing table extracts that go stale and leak uncontrolled copies.
- Granting direct table access when a safe view would answer.
- Sharing ownerless assets with no steward for access questions.
- Forgetting expiry and reviews until projects outlive their purpose.
- Publishing raw identifiers where aggregates would satisfy the need.
:::

:::exam-lens Exam focus
- Share referenced assets through exchanges instead of copies.
- Use authorised views to expose safe shapes with owner permissions.
- Curate listings with owners, terms, and freshness promises.
- Revoke centrally and review expiry to close sharing lifecycles.
:::

## Summary

- Referenced sharing keeps ownership and updates with the publisher.
- Authorised views expose safe columns without base table grants.
- Listings make shared assets findable, owned, and contracted.
- Revocation works instantly when subscribers hold references.
- Minimise what is shared to the shape the question needs.
