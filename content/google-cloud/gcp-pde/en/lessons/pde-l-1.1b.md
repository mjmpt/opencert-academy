---
id: pde-l-1.1b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.1]
lang: en
title: "Protecting sensitive data: classification, DLP, encryption and retention"
summary: "Classification tells every later control how to treat a field. Masking, tokenization and generalization trade risk against usefulness. Customer managed keys put rotation and revocation under company control. Envelope encryption is the default pattern behind managed keys. Retention rules per data class make expiry automatic and auditable."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/kms/docs/concepts
    title: "Cloud Key Management Service concepts (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Key Management Service"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support analytics team wants to share call transcripts with a vendor that measures sentiment. Legal agrees only if direct identifiers and payment references never leave the company, approved fields stay encrypted with keys the company controls, and raw transcripts disappear after ninety days. The data engineer must classify fields in the transcript store, transform the risky values before sharing, confirm the encryption model the vendor contract requires, and set retention that deletes on schedule without a manual ticket each week. A single pipeline redesign has to carry all four duties.
:::

## What you need to know

### Classify before you protect

Protection starts with knowing where sensitive values sit. Sensitive Data Protection, the service formerly called Cloud Data Loss Prevention, provides inspection that scans text and structured data for patterns such as card numbers, email addresses, and government identifiers, and it can classify fields so downstream jobs know which columns carry risk. Classification is not the same as access control: a column tagged as containing personal identifiers still needs a role restriction, but the tag tells pipelines, sharing tools, and retention rules how to treat it. In a transcript store, free text is the hard case, because a customer name can appear in any sentence. The practical pattern is to inspect a sample, measure how often each finding type appears, then choose transforms per finding type rather than banning the whole field. Exam stems often hide the classification step inside a sharing request. The correct design classifies first, transforms second, and shares last. Reversing that order leaks data during the gap.

### Transformations that keep data useful

Inspection finds risk. Transformation reduces it while preserving the analytic purpose. Masking replaces characters so a human can still read context, tokenization replaces a value with a surrogate that maps back only inside the company, generalization replaces an exact age or postcode with a band, and hashing with a company held salt supports joins without revealing the original value. De-identification jobs in Sensitive Data Protection combine these methods and can record which profile and rules produced each output, which matters when an auditor asks why a field was changed. The choice depends on the use. Sentiment analysis needs words, not names, so names and card references can be masked or tokenized before the vendor sees a transcript. Joins across tables need a consistent surrogate, so tokenization beats random masking when keys must align. Over redaction is also a failure: deleting every word that resembles a name destroys the sentiment signal the vendor was hired to measure. State the analytic need first, then pick the weakest transform that removes the identified risk.

### Encryption models and key control

Google Cloud Storage and BigQuery encrypt data at rest by default with envelope encryption: a data encryption key protects the data and a key encryption key protects that key. The management question is who controls the key encryption key. With Google managed keys the provider operates the keys. With customer managed encryption keys (CMEK) the key lives in Cloud Key Management Service under the customer account, so the customer controls rotation, audit, and disabling. Disabling a CMEK key makes protected data unreadable, which is a powerful recovery and revocation lever and also a powerful way to break a pipeline by accident. Exam scenarios phrase the requirement in contract language, for example a clause that the company must be able to revoke vendor access to ciphertext or must hold its own keys for regulatory reasons. That wording points to CMEK. A scenario that only asks for encryption at rest with no key control requirement is already satisfied by the default and needs no extra design. Do not present encryption as a sharing control: a vendor with the key and permission can read plaintext, so encryption complements classification and access rules rather than replacing them.

### Retention that runs itself

Retention rules decide how long each class of data may exist. Storage lifecycle rules can move objects between storage classes and delete them after a set age, and bucket retention policies can lock objects for a minimum period when legal hold applies. BigQuery tables support partition expiration and dataset defaults that remove old partitions automatically. The design pattern is per class, not per table: raw transcripts expire quickly, de-identified transcripts last longer for trend analysis, and system logs follow the audit schedule. Deletion must be automatic because manual cleanup tickets fail exactly when teams are busy, which is when old sensitive copies accumulate in forgotten buckets. Two errors recur in exam stems. The first is keeping a single retention period for raw and transformed data, which either keeps risk too long or destroys useful history too early. The second is applying a lock to data that must be erasable on request, which creates a compliance conflict. Match the retention mechanism to the class, test the rule on a copy, and record the rule beside the classification that justified it.

### Data minimisation across the lifecycle

Protection duties compound across the lifecycle, so minimisation applies at every stage rather than only before sharing. Collection minimisation asks whether a field needs to enter raw storage at all, because data never collected cannot leak, breach, or require deletion certificates later. Storage minimisation applies classification tags at landing so retention and access inherit the right handling without per table reinvention. Processing minimisation prefers aggregates and tokenised keys inside pipelines, releasing identifiers only where a feature genuinely requires them. Publication minimisation shares the smallest shape that answers the business question, a rule that turns many sharing debates into view definitions. Examination items reward designs that remove fields early over designs that protect bulky sensitive copies perfectly. The economics also favour minimisation: uncollected data costs no storage, no inspection compute, and no incident exposure. Legal review focuses on purpose limitation, so each retained field should name the purpose that justifies its retention period. Fields without a live purpose join the deletion schedule, whatever their original collection reason was.

## How it works in practice

The engineer builds a de-identification job that reads transcripts from Cloud Storage, inspects for person and payment patterns, masks those spans, writes the cleaned text to a vendor bucket protected by a customer managed key, and relies on lifecycle rules to expire both copies on schedule. The gcloud calls below create the vendor bucket with a CMEK key and a ninety day lifecycle delete rule.

```bash
gcloud storage buckets create gs://transcripts-vendor-01 \
  --project=data-prod-01 \
  --location=us-central1 \
  --default-storage-class=standard \
  --default-encryption-key=projects/data-prod-01/locations/us-central1/keyRings/support/cryptoKeys/vendor-share
gcloud storage lifecycle set gs://transcripts-vendor-01 lifecycle.json
```

The lifecycle file holds one rule that deletes objects ninety days after creation, so the vendor copy cannot outlive the agreement even if nobody runs a cleanup job. A matching rule with a shorter life sits on the raw bucket, and the de-identified internal copy keeps a longer life for trend work. Before the first vendor delivery, the engineer runs the inspection on a sample, reviews finding counts with Legal, and checks that masked transcripts still score correctly in the sentiment model. The contract duty about key control is met because the vendor bucket uses the company key ring, and disabling that key would revoke readable access at once.

Applying minimisation to the transcript redesign, the engineer drops two collected fields with no analytic purpose, tokenises the caller reference inside the pipeline rather than landing it raw, and stores only the masked text in the vendor zone. Inspection counts on the first production run confirm the dropped fields carried the highest identifier density, which validates the collection change with the support team. Retention rules then run per class automatically, and a quarterly field review removes two more fields after the sentiment vendor confirms they add no model value. Legal receives the field inventory with purposes and retention mapped, closing the audit conversation before it starts.

### Comparison

| Duty | Mechanism | What goes wrong without it |
| --- | --- | --- |
| Know what is risky | Inspection and classification | Share decisions are made blind |
| Reduce risk before sharing | Masking, tokenization, generalization | Identifiers travel with useful text |
| Control the keys | Customer managed encryption keys | The company cannot revoke ciphertext access |
| Let data expire | Lifecycle rules and partition expiration | Old sensitive copies linger unmanaged |

A complete answer usually needs all four rows. Options that offer only encryption, or only masking, leave one duty undone.

```oca-lab
{
  "id": "pde11b-data-minimization",
  "type": "branch",
  "title": "Review the regional support export",
  "prompt": "The export has customer identifiers and notes, but the report needs regional weekly counts. Decide how to prepare it and then verify the retention control.",
  "start": "fields",
  "nodes": {
    "fields": {
      "prompt": "The export has customer identifiers and notes, but the report needs regional weekly counts. Decide how to prepare it and then verify the retention control.",
      "choices": [
        {
          "label": "Keep every field because the bucket is encrypted, and leave the 180-day lifecycle rule unchanged.",
          "verdict": "avoid",
          "outcome": "Storage protection is mistaken for data minimization",
          "explain": "Encryption helps protect copies at rest and in transit. It does not justify exposing unneeded identifiers or retaining them without an approved purpose."
        },
        {
          "label": "Remove direct identifiers, inspect free text for identifying details, and publish only regional counts to the report.",
          "next": "retention",
          "verdict": "best",
          "outcome": "The reporting copy contains only needed fields",
          "explain": "The stated report needs aggregates. Removing direct identifiers and checking notes addresses re-identification risk before data reaches the consumer."
        }
      ]
    },
    "retention": {
      "prompt": "At review, the data owner finds the 180-day rule has no approval record. What should be recorded before changing the lifecycle policy?",
      "choices": [
        {
          "label": "Set the shortest available lifecycle immediately and let the report team request restoration if a record is needed.",
          "verdict": "avoid",
          "outcome": "Unreviewed deletion can break a valid obligation",
          "explain": "The evidence shows no approved period, not that immediate deletion is permitted. Confirm the obligation before changing the schedule."
        },
        {
          "label": "Confirm the approved retention period with the data owner and compliance contact, then document the purpose, expiry, and deletion evidence.",
          "verdict": "best",
          "outcome": "Retention becomes tied to an approved purpose",
          "explain": "A lifecycle setting should reflect an approved retention requirement. Recording the owner and deletion evidence makes the control reviewable."
        }
      ]
    }
  }
}
```

:::predict A support export contains customer email addresses and free-text notes. The scheduled report needs only weekly counts by region, and the export is retained for 180 days without a documented business need. Which two controls should the data owner prioritize?
Classify the export as sensitive, remove or transform direct identifiers before the reporting boundary, and set retention to the approved business and regulatory period. Validate that free-text notes do not reintroduce identifiers. Encryption protects stored and transmitted copies, but it does not make unnecessary fields or indefinite retention acceptable.
:::

:::warning Common pitfalls
- Sharing first and planning classification later, which leaks during the gap.
- Masking a join key with random values, which breaks record linkage across tables.
- Presenting CMEK as a substitute for access control on the decrypted data.
- Keeping raw and de-identified copies on the same retention period.
- Locking objects that a privacy rule may require the company to erase.
:::

:::exam-lens Exam focus
- Order the work as classify, transform, protect with keys, then share.
- Pick the transformation that preserves the stated analytic use.
- Read key control wording as a CMEK requirement, and default encryption as already satisfied.
- Set retention per data class with automatic rules, not manual tickets.
:::

## Summary

- Classification tells every later control how to treat a field.
- Masking, tokenization and generalization trade risk against usefulness.
- Customer managed keys put rotation and revocation under company control.
- Envelope encryption is the default pattern behind managed keys.
- Retention rules per data class make expiry automatic and auditable.
