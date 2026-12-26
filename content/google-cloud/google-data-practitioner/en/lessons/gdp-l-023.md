---
id: gdp-l-023
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.2
lang: en
title: Select storage classes from access patterns
summary: Match Cloud Storage classes to expected access frequency, latency, and cost constraints.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/storage/docs/storage-classes
  title: Storage classes
  checked: '2026-12-13'
  expect:
  - Storage class set for an object affects the object's availability and pricing model
- url: https://docs.cloud.google.com/storage/docs/lifecycle
  title: Object Lifecycle Management
  checked: '2026-12-13'
  expect:
  - configuration contains a set of rules which apply to current and future objects
- url: https://docs.cloud.google.com/storage/docs/managing-lifecycles
  title: Manage object lifecycles
  checked: '2026-12-13'
  expect:
  - Applying a configuration file replaces any existing lifecycle rules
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
A media research company stores daily analytics exports, monthly audit packages, and seven-year signed reports in Cloud Storage. Finance wants lower storage charges, but auditors need older files retrievable without a restore workflow. The data team must distinguish access frequency from retention duration, then apply transitions that do not undermine retrieval expectations.
:::

## What you need to know

:::predict A clinic's object inventory shows 18 reads in the last 30 days, 2 reads in the prior 60 days, and a contractual retrieval target under one day; the team proposes the lowest monthly storage price without checking retrieval terms. Which evidence should drive the storage-class decision?
Use the observed access pattern together with the retrieval deadline and the class's documented retrieval and operation charges. The lowest storage rate alone cannot establish the lowest workload cost or satisfy the clinic's recovery window.
:::

### Storage class is an object choice
Cloud Storage assigns a storage class to each object. The class affects availability and the pricing model, while bucket location is a separate choice about geographic placement and redundancy. New objects inherit the bucket default unless another class is specified. Changing a bucket's default later does not rewrite objects already stored there. For that reason, a class review must inspect existing objects, not just the bucket setting.

Standard is suitable when access is frequent or unpredictable. Nearline, Coldline, and Archive are designed for progressively less frequent access. Each colder class has a minimum storage duration and retrieval charges. The current published minimum durations are 30 days for Nearline, 90 for Coldline, and 365 for Archive. These are decision inputs, not a promise that a colder class always lowers total cost. Early deletion and retrieval activity can offset the lower storage rate.

Cold storage is still online storage. Cloud Storage documents low latency and no offline data retrieval for the storage classes. An operator does not request a tape restore simply because an object uses Archive. However, the retrieval fee, minimum duration, access pattern, and availability target still matter. Treat a class as a lifecycle and cost decision, not a substitute for a backup or retention control.

### Match actual access and retention
Estimate how often data is read, the typical time between reads, and how long each generation must remain. Analytics exports read several times each week are poor candidates for Archive, even if they are technically old. A signed report retained for years and rarely opened may fit Archive if the organization accepts its retrieval economics and the minimum duration. A monthly audit package that is occasionally queried may fit Nearline or Coldline, depending on measured access.

A retention rule answers how long an object must exist. A storage class answers the economics and service characteristics of keeping it. Do not equate an archival class with a retention lock. A lifecycle Delete action can remove data when configured conditions match. Compliance retention, legal holds, and object versioning require their own controls and review. Before automating class changes, document both the retention requirement and who may read or delete the data.

Autoclass can manage class transitions for a bucket when usage is variable or difficult to predict. It reduces the need to hand-author age thresholds, but it does not decide the business retention schedule or make a poor location choice safe. For stable, well-understood access cohorts, explicit classes and lifecycle rules may be easier to audit. Evaluate the policy against observed reads and the current product behavior before changing a production bucket.

## How it works in practice

The data owner classifies three prefixes after examining query logs and retention records. They keep active exports Standard, move weekly audit snapshots to Nearline after a defined period, and reserve Archive for signed annual reports that are seldom retrieved. They first test the policy on a representative nonproduction bucket and estimate early deletion and retrieval effects.

```text
active/          Standard, read throughout the month
weekly-audit/    Nearline after the operational window
annual-signed/   Archive after access review and approval
```

This is a classification plan, not a command that should be applied without checking existing rules. The Cloud Storage console exposes bucket details and lifecycle configuration. With the CLI, an authorized administrator can inspect bucket metadata using `gcloud storage buckets describe gs://BUCKET`. A class assigned at upload can also be selected by the producing job. The team records the bucket location, current default class, versioning state, existing lifecycle rules, and the number and size of objects in each prefix before implementing transitions.

A simple lifecycle configuration could move objects after a chosen age. The condition should express an approved access cohort, often by prefix, age, or both. A configuration update replaces the existing lifecycle configuration when applied from a file, so an operator must retrieve and merge existing rules before deployment. Review the rendered JSON in source control and use a change window. After deployment, verify the bucket policy and observe object metadata over time. Lifecycle processing is asynchronous, so an unchanged object shortly after a policy update does not establish failure.

For cost review, compare storage rate, retrieval charges, minimum duration exposure, operations, and expected read volume. Calculate a sample month using the actual distribution rather than the average object. A handful of large, frequently queried files may dominate retrieval costs. Keep a rollback plan that restores the prior complete lifecycle configuration, not just the new rule. Also tell downstream analysts which historical tables or files may become more expensive to read.

### Compare the classes

| Class | Typical fit | Key constraint to evaluate |
| --- | --- | --- |
| Standard | Active or unpredictable reads | Higher storage rate can be offset by frequent access |
| Nearline | Infrequent access, roughly monthly or less | 30-day minimum duration and retrieval charges |
| Coldline | Less frequent access, roughly quarterly or less | 90-day minimum duration and retrieval charges |
| Archive | Long-lived data rarely accessed | 365-day minimum duration and retrieval charges |
| Autoclass | Access patterns that vary over time | Validate that automatic transitions fit the use case and cost model |

These are planning descriptions, not rigid thresholds that make a class correct by age alone. Storage class selection should use observed reads, object lifetime, and the recovery or audit workflow.

:::warning Common pitfalls
- Moving objects to a colder class based only on age can raise total cost when analysts still read them often. Check read logs and retrieval costs first.
- Changing a bucket default does not update existing objects. Inventory object classes and use a controlled rewrite or lifecycle transition when needed.
- Treating Archive as offline tape leads teams to design unnecessary restore procedures. Confirm the documented access model while still accounting for retrieval fees.
- Deleting data as a proxy for retention can violate audit requirements. Separate storage class, lifecycle deletion, and retention controls.
- Replacing the whole lifecycle configuration with a one-rule file can erase existing safeguards. Fetch, review, and include all intended rules.
- Expecting a transition to occur immediately creates false alarms. Lifecycle configuration changes can take time to propagate and actions run asynchronously.
:::

:::exam-lens Exam focus
- Choose a class from read frequency and retention economics, not object age alone.
- Distinguish the class on an object from a bucket's default class.
- Recognize minimum storage durations and retrieval charges for colder classes.
- Use lifecycle rules for automatic transitions while preserving the complete existing configuration.
- Consider Autoclass when access varies, but keep retention and location decisions separate.
:::

## Summary

```oca-lab
{
  "id": "gdp023-class-review-branch",
  "type": "branch",
  "title": "Review a storage class change",
  "start": "usage",
  "nodes": {
    "usage": {
      "prompt": "A monthly report shows frequent reads for one object group and almost none for another. What should the analyst establish before recommending a class change?",
      "choices": [
        {"label": "Compare each group's access history, retention, retrieval needs, and the documented class charges", "verdict": "best", "outcome": "The recommendation is based on workload evidence and the full cost model.", "explain": "The groups have different use patterns, so one class assumption cannot be applied to both. Compare actual reads, required retrieval speed, retention, and charges before modeling the change.", "next": "retention"},
        {"label": "Move all objects to the class with the lowest listed storage rate", "verdict": "avoid", "outcome": "The estimate omits retrieval behavior and workload charges.", "explain": "A low monthly storage rate does not prove a low total cost. The frequently read group may incur costs or miss expectations that the storage-rate comparison ignores."}
      ]
    },
    "retention": {
      "prompt": "The less frequently read group includes records with a required retention period and a retrieval commitment. What is the next review step?",
      "choices": [
        {"label": "Check the retention obligation, retrieval commitment, and class-specific terms before proposing a transition", "verdict": "best", "outcome": "The transition proposal can be assessed against both governance and service needs.", "explain": "Age or low access frequency alone does not establish that a transition is appropriate. The records obligation and retrieval commitment remain part of the decision."},
        {"label": "Apply the transition immediately because the group had few reads", "verdict": "avoid", "outcome": "The change bypasses the stated retention and retrieval checks.", "explain": "The access count is only one part of the evidence. Confirm the applicable terms and obtain the required change review before changing the data's class."}
      ]
    }
  }
}
```

- Storage class affects object availability and pricing; location determines geographic behavior.
- Standard fits frequent or uncertain access; colder classes fit lower read frequency when total cost supports the choice.
- Nearline, Coldline, and Archive have minimum durations of 30, 90, and 365 days.
- A bucket default affects new objects, while existing objects need an explicit transition.
- Lifecycle management automates actions, but it is asynchronous and policy replacement must be handled carefully.
- A storage class does not replace backup, retention, or access governance.
