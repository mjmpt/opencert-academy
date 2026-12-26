---
id: ccsp-l-2.5
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.5]
lang: en
title: "Data classification: policies, mapping and labeling"
summary: "How to plan and implement data classification in the cloud: classification policies and levels, mapping data to classifications and controls, labeling and tagging resources and documents, and automating enforcement."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
  - url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
    title: "CSA Cloud Controls Matrix"
    checked: 2026-11-24
    expect: ["cloud controls matrix"]
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "NIST SP 800-122"
    checked: 2026-11-24
    expect: ["personally identifiable information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering firm has discovered where its sensitive data lives. Now it must decide how to protect each dataset: design drawings for defense clients, employee HR records, financial results before publication, and marketing material. Today every team decides on its own, so a public marketing bucket and a bucket with defense drawings have the same settings. The CISO asks for a classification scheme that people can apply and that cloud controls can enforce automatically.
:::

## What you need to know

### Classification policy

A **data classification policy** defines levels, criteria for assigning them, owners' responsibilities and the required controls per level. Keep it simple enough to use. A common four-level scheme:

| Level | Criteria | Examples | Minimum controls |
|---|---|---|---|
| Public | Intended for public release | Marketing pages, press releases | Integrity controls, approval before publishing |
| Internal | Low impact if disclosed | Internal procedures, org charts | Authentication, default encryption |
| Confidential | Significant harm if disclosed | Customer data, contracts, financials | Need-to-know access, customer-managed keys where required, logging, DLP |
| Restricted | Severe harm, legal or contractual obligations | Health data, defense drawings, cardholder data, M&A plans | Strict access with approval, CMEK or HYOK, isolated accounts, enhanced logging, DLP blocking |

Criteria usually consider **confidentiality**, **integrity** and **availability** impact, legal and contractual requirements, and data volume (one record versus a million).

### Roles

- **Data owner**: accountable for the data and its classification (usually a business role).
- **Data custodian**: operates systems that store and protect the data (often IT or the cloud team).
- **Data steward**: maintains quality and metadata.
- **Users**: handle data according to its label.

### Data mapping

**Data mapping** links each dataset to its classification, owner, location, systems and required controls, building on the data flows and discovery results. It also maps data between schemes, for example from an acquired company's categories to yours, or from regulatory categories (health data, personal data) to internal levels.

### Labeling and tagging

- **Resource tags and labels** on cloud resources (accounts, buckets, databases, VMs) carry classification, owner and environment. Policies can use them: deny public access to anything tagged Confidential or Restricted; require CMEK for Restricted.
- **Document labels** (in office suites and SaaS) mark files and emails, sometimes with visual markings and embedded metadata that DLP and IRM tools read.
- **Column and field labels** (policy tags) in databases and warehouses restrict sensitive fields.

Labels should be applied at creation, inherited where possible (a bucket's label applies to its objects), checked by discovery, and protected from removal by unauthorized users.

### Automation and enforcement

Classification only matters if controls follow it: policy-as-code that blocks non-compliant resources, default labels on new accounts based on their purpose, automatic DLP rules per label, and posture checks that compare actual settings with required controls for each level.

### Making classification easy for users

People classify data correctly when it takes little effort. Offer default labels by location (everything in the HR system is Confidential by default), suggest labels automatically based on content detection, keep label names short and clear, and show what each label means in a tooltip. Allow users to raise a label without approval and require justification to lower it. Monitor label use: a team that labels everything Public, or everything Restricted, needs help rather than punishment.

### Classification in the cloud estate

Apply classification at several levels: the account or project (what kind of data it may hold), the resource (bucket, database), and the content (documents, fields). Higher levels set the ceiling: a project approved for Internal data should not contain Restricted data, and posture checks can alert when discovery finds a mismatch. This layered approach lets most controls be enforced at account level, which is simpler than labeling every object correctly.

## How it works in practice

The firm's implementation:

1. **Policy** with the four levels above, approved by the executive committee; owners named for each data domain.
2. **Account structure**: Restricted data (defense drawings) lives only in dedicated accounts with network isolation, HYOK encryption and approved personnel; Confidential data in standard production accounts with CMEK.
3. **Tags**: every resource must carry `classification`, `owner` and `env` tags; resources without them are blocked at creation by policy.

```
Policy: require-classification-tag
Applies to: storage buckets, databases, VM instances
Rule: deny create if tag "classification" not in [public, internal, confidential, restricted]
Rule: deny public access if classification in [confidential, restricted]
Rule: require customer-managed key if classification = restricted
```

4. **Documents**: office suite sensitivity labels with the same names; Restricted labels apply encryption and block external sharing.
5. **Mapping**: the data map shows each dataset with its level and owner; discovery scans compare content with labels and report mismatches ("HR data found in a bucket labeled Internal").
6. **Training**: a 20-minute module and examples per department.

Within a quarter, all 900 buckets carry tags, and the marketing and defense buckets have very different settings driven by policy.

### Reclassification

Classifications change: financial results become public after publication, contracts become less sensitive when they expire, and aggregations can become more sensitive than individual records. Define who may change a classification (the owner), require a record of the change, and review classifications periodically.

:::predict The incident team finds that a shared cloud folder contains personal records and has no current access owner; what should the privacy owner establish first?
The owner should establish the data scope, lawful business purpose, accountable service owner, and authorized recipient group, then restrict access while those facts are confirmed. The team should preserve relevant evidence, assess notification and contractual duties, and set a review date. A broad policy statement alone does not resolve who may use this specific dataset.
:::

```oca-lab
{
  "id": "ccsp-2-5-privacy-review",
  "type": "branch",
  "title": "Review a shared customer dataset",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A folder contains customer records, and its business owner left the company. What is the first control decision?",
      "choices": [
        {
          "label": "Identify the data, purpose, and accountable replacement owner, then restrict access pending review.",
          "verdict": "best",
          "outcome": "The dataset has a controlled owner and a defined review scope.",
          "explain": "Classification and accountability guide proportionate handling.",
          "next": "recipient"
        },
        {
          "label": "Keep the existing broad group because the folder is internal.",
          "verdict": "avoid",
          "outcome": "Unneeded access remains without accountable approval.",
          "explain": "Internal location does not establish a valid need to know."
        }
      ]
    },
    "recipient": {
      "prompt": "The replacement owner confirms a partner needs four fields for reconciliation, while the folder has twelve. What should the owner approve?",
      "choices": [
        {
          "label": "Provide only the four needed fields through the approved restricted channel and record deletion terms.",
          "verdict": "best",
          "outcome": "The transfer matches purpose and recipient controls.",
          "explain": "Minimization and handling terms limit downstream exposure."
        },
        {
          "label": "Send all twelve fields to avoid a later request.",
          "verdict": "avoid",
          "outcome": "The transfer exposes data outside the confirmed purpose.",
          "explain": "Convenience does not justify unrelated fields."
        }
      ]
    }
  }
}
```

A practical review also distinguishes policy from evidence. The policy may require access reviews, while the evidence shows whether the review happened for this dataset and whether stale access was removed. The owner should retain an approval record, the recipient list, and a dated review outcome. When a provider supplies a control, the customer still checks that the evidence covers the relevant service and period. If a data use changes, the original approval cannot be treated as permanent authorization. Update the purpose, recipients, and retention decision, then communicate the change to affected teams. This keeps privacy requirements connected to routine cloud operations and makes later audits more direct.

:::warning Common pitfalls
- **Too many levels.** People cannot tell them apart and choose at random. Keep three to five.
- **Classification without controls.** Labels change nothing. Tie each level to enforced controls.
- **IT owning classification.** The business knows the impact. Make data owners accountable.
- **Labels that users can remove freely.** Protection disappears. Restrict downgrades.
- **No reclassification process.** Data stays over- or under-protected. Review and allow controlled changes.
- **Ignoring aggregation.** Many internal records together can be confidential. Consider volume.

- **Classifying only new data.** Old stores keep unknown data. Combine classification with discovery of existing data.

- **Different schemes per business unit.** Controls cannot be automated across the company. Use one scheme and map local categories to it.
:::

:::exam-lens Exam focus
- Write a classification policy with levels, criteria, roles and controls.
- Map data to classifications, owners, locations and controls.
- Apply labels and tags to resources, documents and fields, and enforce them with policy.
- Manage reclassification and aggregation effects.
:::

## Summary

- A simple, enforced classification scheme drives proportionate controls.
- Data owners decide classification; custodians implement controls.
- Data mapping links datasets to levels, owners and protections.
- Tags and labels let cloud policies and DLP enforce classification automatically.
- Review and reclassify as data and its value change.
- Make classification easy with defaults and suggestions, and enforce it in layers: account, resource and content.
