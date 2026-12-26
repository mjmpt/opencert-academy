---
id: pde-l-3.4b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.4]
lang: en
title: "Data platform governance: catalog, lineage, policy tags and ownership"
summary: "Ownership routes incidents, access, and lifecycle decisions. Lineage turns impact analysis into a graph query. Policy tags make column sensitivity enforceable per audience. Governance by product scales, governance by patrol does not. Evidence stored beside assets satisfies audits without archaeology."
origin: ai-draft
sources:
  - url: https://cloud.google.com/dataplex/docs/introduction
    title: "Knowledge Catalog introduction (Google Cloud)"
    checked: 2026-12-10
    expect: ["Knowledge Catalog"]
  - url: https://cloud.google.com/bigquery/docs/schemas
    title: "Specifying a schema in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["schema"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
After the platform launch, a regulator asks three precise questions about one dashboard number: which source rows produced it, who was allowed to see the sensitive columns behind it, and which team owns fixing it when it breaks. The bank can answer with heroics and three days of archaeology. The governance lead must make those answers routine with catalog entries, column lineage, policy tags for sensitive fields, and named ownership per asset, so evidence is a by product of daily operations.
:::

:::predict An auditor sees a dashboard total derived from a sensitive customer field. The catalog names a steward, lineage shows the source and transform, and query history confirms the dashboard audience, but the field has no policy tag. Which control gap must be fixed first?
Apply and test the appropriate policy tag and access policy on the sensitive column, then preserve the lineage and query evidence. Ownership and lineage answer who and where; they do not enforce who can read the field.
:::

## What you need to know

### Ownership is assigned per asset

Every curated dataset and serving asset needs a named owner accountable for its definition, quality, freshness, and access decisions. Ownership recorded in the catalog turns questions into routing: the dashboard number belongs to the finance serving owner, the customer entity belongs to the integration steward, the landing feed belongs to its source team. Without owners, incidents become debates and access requests stall. Ownership also carries lifecycle duties, including retiring assets nobody uses so they stop appearing as authoritative options in search. Exam stems that describe orphaned tables and unanswered access requests are testing this assignment. The fix is stewardship recorded beside the asset, with escalation paths, not a bigger search index.

### Lineage traces numbers to sources

Lineage records how data flows from landing through integration and serving into dashboards and exports. Column level lineage shows which source columns feed a sensitive derived field, which matters when a privacy question asks whether a prohibited field influenced a shared output. Knowledge Catalog lineage capabilities and BigQuery lineage features support this tracing when pipelines register their transformations. Lineage also serves incident response: when a source column changes meaning, every downstream asset containing it appears in one impact list. The bank regulator question, which source rows produced this number, needs lineage plus run identifiers that tie outputs to input partitions. Exam options that offer search alone cannot answer impact questions. Lineage is the graph that makes impact analysis a query instead of an excavation.

### Policy tags enforce column sensitivity

Policy tags classify BigQuery columns by sensitivity and attach access policies to the tags. A column tagged as containing personal identifiers can be restricted to roles holding the tag policy, while releases of the same table without that column serve broader analysts. Fine grained access at the column level lets one curated table support multiple audiences safely, instead of forcing copies per audience that drift apart. Taxonomies organise tags by domain with steward ownership, and classification jobs can suggest tags that stewards approve. The exam pattern is a shared table where some columns must stay restricted. The expected mechanism is policy tags with column access policies, ahead of splitting tables or trusting consumers to ignore columns. Classification without enforcement remains advice. Tags with policies become control.

### Governance by product, not by patrol

Sustainable governance rides on the platform defaults. Catalog registration happens at publish time, quality gates block promotion, policy tags attach during modelling, lineage registers from pipeline runs, and ownership is a required field on curated assets. Teams experience governance as the paved road rather than a separate compliance project. Patrol style governance, periodic manual reviews hunting for violations, collapses under asset growth. By product governance scales because evidence accumulates as a side effect of shipping. Exam scenarios describe this contrast in operational language: audits that take days versus audits satisfied from catalog records. Choose the design where evidence is generated by the publish path and stored beside the asset. External after the fact reports will always lag the estate they claim to govern.

### Retention, legal hold, and deletion evidence

Governance records must survive the lifecycle decisions they justify. Retention rules per asset class determine how long catalog entries, lineage, quality results, and underlying data persist, and legal hold overrides deletion where litigation requires preservation. Deletion itself needs evidence: which partitions expired, when, under which rule, and who approved exceptions. Search results must stop presenting deleted assets as available, or consumers build on ghosts. Policy tag taxonomies version classifications so yesterday access decisions remain explainable after today taxonomy changes. Exam stems combine audit timing with deletion schedules, testing whether evidence outlives the data it describes. The design keeps governance metadata on its own retention schedule, usually longer than raw data, with holds applied by stewards. Platforms that delete everything together lose the ability to prove lawful handling. Prove first, delete on schedule, and keep the proof.

Ownership succession matters when stewards change roles. Catalog ownership transfers through a documented handover that reassigns access approvals, quality disputes, and incident routing before the predecessor account is disabled. Orphan detection reports assets whose named owner left the organisation, routing them to platform stewards for adoption within a fixed window. Policy tag taxonomies follow the same rule, with taxonomy managers named and reviewed. Exam governance scenarios sometimes hide the fault in a departed owner whose assets nobody can approve access for, stalling legitimate work until escalation. Succession is a lifecycle event like joiner and leaver processing for datasets. Quarterly orphan reports keep the estate owned continuously. Governance that depends on remembered names decays silently. Governance recorded in catalogs with succession workflows survives the reorganisations real companies perform every year.

## How it works in practice

The governance team tags the sensitive column in the integration customer table where serving views inherit it, and restricts it through the taxonomy policy, while lineage registration runs with each publish. The SQL sketch below shows the column level intent in the table definition comments that modelling tools carry into the catalog.

```sql
ALTER TABLE `bank-prod-01.integration.customer`
ADD COLUMN IF NOT EXISTS national_id STRING
OPTIONS (description = 'Policy tag: PII_IDENTIFIER. Owner: customer-data-stewards. Source: landing.customer.national_id')
```

Analysts without the tag policy can query the serving view and simply lack access to the tagged column, while the catalog entry explains the restriction and names the steward team. When the regulator asks about a dashboard figure, lineage walks from the dashboard through serving and integration to landing partitions, and the run records show which pipeline version produced them. Ownership routes the follow up questions without a three day hunt. Governance stopped being an event and became a property of every publish.

Aligning retention schedules, the bank keeps catalog and lineage records seven years while operational partitions expire per policy, with legal holds pausing deletion on named assets. A regulator query about last year figure traces lineage and policy tags even though source partitions rotated under schedule. Deletion certificates list expired partitions by rule identifier, generated automatically from lifecycle runs. Governance outlives data deliberately, which is what makes the audit conversation finite.

### Comparison

| Governance artifact | Regulator question answered | Stored where |
| --- | --- | --- |
| Catalog ownership | Who owns fixing this asset? | Asset entry in Knowledge Catalog |
| Column lineage | Which sources produced this number? | Lineage graph from pipeline runs |
| Policy tags | Who may see sensitive columns? | BigQuery taxonomy and policies |
| Quality evidence | Was this output checked? | Quality results beside the asset |

If any row must be reconstructed by memory during an audit, governance is still by patrol. Move that row into the publish path.

```oca-lab
{
  "id": "bank-governance-branch",
  "type": "branch",
  "title": "Close the sensitive field audit gap",
  "prompt": "Use the case evidence to select the next administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A dashboard total traces to a customer income column. The catalog has an owner and lineage, but the column lacks a policy tag; authorized viewers are not documented. What control should the governance lead prioritize?",
      "choices": [
        {
          "label": "Rely on the dashboard being in a restricted project and close the audit finding.",
          "verdict": "avoid",
          "outcome": "The column remains untested outside the dashboard.",
          "explain": "A project restriction alone cannot show what another client can read from the table."
        },
        {
          "label": "Classify the column, apply the matching policy tag and access rule, then test with approved and unapproved identities.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The audit now has results for both permitted and denied reads.",
          "explain": "Project boundaries do not demonstrate column-level enforcement for every query path. Tagging and identity tests produce direct control evidence."
        }
      ]
    },
    "followup": {
      "prompt": "The tag is applied and an unapproved test identity is denied, but the audit packet still lacks an owner for quarterly access review. What closes the remaining gap?",
      "choices": [
        {
          "label": "Assign a named data steward and review cadence, then attach the test result and lineage evidence to the asset record.",
          "verdict": "best",
          "outcome": "A named steward can repeat the check at the next review.",
          "explain": "A successful denial verifies enforcement at test time; it does not assign ongoing review responsibility or preserve the evidence with the governed asset."
        },
        {
          "label": "Remove the policy tag because the test already proved the current dashboard is restricted.",
          "verdict": "avoid",
          "outcome": "The previous denial no longer describes the active configuration.",
          "explain": "Removing the tag changes the control that produced the test evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Leaving curated assets ownerless in the catalog.
- Answering impact questions with keyword search instead of lineage.
- Classifying sensitive columns without attaching access policies.
- Splitting tables per audience until copies drift apart.
- Running governance as quarterly manual patrols over a growing estate.
:::

:::exam-lens Exam focus
- Assign named ownership to every curated and serving asset.
- Use lineage for impact analysis and source tracing questions.
- Enforce sensitivity with policy tags and column policies.
- Generate governance evidence inside the publish path by default.
:::

## Summary

- Ownership routes incidents, access, and lifecycle decisions.
- Lineage turns impact analysis into a graph query.
- Policy tags make column sensitivity enforceable per audience.
- Governance by product scales, governance by patrol does not.
- Evidence stored beside assets satisfies audits without archaeology.
