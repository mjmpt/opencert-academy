---
id: sap-l-2.4b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.4]
lang: en
title: "Compliance architectures for regulated workloads: frameworks, data protection and lifecycle"
summary: "Audit scope follows regulated data wherever copies land. Macie answers where sensitive data actually is. Shared central tooling can serve separate regulated scopes. Retention and disposal are controls with evidence, not housekeeping. Break glass paths need alarms and review to stay provable."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie (AWS)"
    checked: 2026-12-10
    expect: ["macie"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "Amazon Inspector (AWS)"
    checked: 2026-12-10
    expect: ["inspector"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty (AWS)"
    checked: 2026-12-10
    expect: ["guardduty"]
  - url: https://docs.aws.amazon.com/detective/latest/adminguide/what-is-detective.html
    title: "What is Amazon Detective (AWS)"
    checked: 2026-12-10
    expect: ["detective"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A health technology provider and a card payment processor share one platform team. Both face external audits, one for health data handling and one for payment card controls, and both store regulated data in the same accounts as ordinary application data. The team needs segregation, discovery of sensitive data, vulnerability evidence and retention that satisfies two different audit calendars. You need a compliance architecture that separates regulated scopes without duplicating the whole platform.
:::

## What you need to know

### Scope segregation for regulated data

Compliance scope is an architecture boundary. Regulated data belongs in dedicated accounts with stricter SCPs, private subnets only, customer managed KMS keys per data class, and no shared database with ordinary data. A cardholder data environment and a health data environment can share central logging and security tooling while keeping workload data separated, which keeps audit scope small and evidence focused. Network design supports scope: regulated tiers sit in private subnets reached through load balancers and endpoints, with egress controlled by endpoint policies and NAT inspection where required. Account separation by regulation is often the cheapest audit reduction available.

Framework mapping translates regulation text into controls the cloud can enforce. Payment card requirements map to MFA, encryption in transit and at rest, logging retention, vulnerability scanning and network segmentation evidence. Health data requirements map to access control, audit trails, encryption, integrity controls and workforce access reviews. The design document pairs each requirement with the AWS mechanism, the Config rule or Security Hub control that evidences it, and the retention period. Shared controls such as central logging serve both frameworks, while scope specific controls remain in the regulated accounts. The exam expects this mapping discipline rather than naming a framework and stopping.

Framework mapping gains credibility when shared and scope specific controls are distinguished explicitly. Central logging, MFA backed identity and Config aggregation are shared controls whose evidence serves both audit programmes, while segregation, encryption per dataset and scanning cadence differ by scope. Mixing the two categories in one control list causes teams to apply the stricter scope control everywhere at unnecessary cost, or the looser shared control inside regulated scope at audit risk. Data discovery findings need a disposition workflow with the same rigour: a Macie finding in a general bucket is either moved into regulated scope with its controls, masked or deleted under retention rules, or accepted as a documented exception with an owner, and each disposition leaves evidence. Vulnerability scanning cadence similarly maps to framework expectations, so scanner scope is provably complete for in scope assets, including containers and instances created by pipelines after the last manual inventory. Continuous scope proof, shared control reuse and dataset level retention together form the audit architecture both regulators can sample.

### Data discovery and protection services

Amazon Macie uses machine learning and pattern matching to discover sensitive data such as personal information and payment card numbers in S3, reporting findings per bucket and object. It answers where regulated data actually sits, which is frequently broader than the design assumed. AWS Config and Security Hub then track the protective state of those buckets, such as encryption and public access settings. Inspector provides vulnerability evidence for instances and container images, which audit programmes require on a cadence. Detective supports investigation by correlating GuardDuty findings, VPC flow logs and CloudTrail events when an incident touches regulated scope.

Data protection extends to lifecycle. S3 Object Lock supports retention and legal hold needs, lifecycle rules expire data whose retention ended, and backup plans under AWS Backup copy regulated snapshots only to approved vaults and Regions. Deletion is a compliance act too: expiring data on schedule, crypto shredding by destroying a dedicated KMS key where the design supports it, and recording deletion in the evidence trail. Discover, protect, monitor and expire are the four verbs a regulated data design must cover, and each maps to named services and evidence.

### Continuous evidence instead of audit season projects

External audits sample evidence across a period, so controls must operate continuously and retain proof. Security Hub standard scores trend over time, Config history shows configuration state at any sampled date, and CloudTrail in the log archive preserves API evidence beyond the window. Audit Manager assessments keep control evidence organised between audits, and change records from the pipeline link deployments to approvals. Quarterly access reviews through Identity Center outputs and Access Analyzer unused access reports provide the workforce access evidence both health and payment audits request.

Operational failure modes are predictable. Regulated data creeping into a general purpose bucket defeats account segregation until Macie finds it, which is why discovery runs continuously rather than at audit time. Emergency access paths bypassing MFA create unprovable gaps, so break glass access is vaulted, alarmed and reviewed after use. Vendor and support access into regulated accounts needs scoped permission sets with expiry. The professional compliance design treats audit readiness as a by product of daily architecture: segregated scope, central immutable evidence, continuous discovery and expiring exceptions.

## How it works in practice

Segregate regulated accounts, run Macie discovery over data buckets, and keep vulnerability evidence from Inspector current. The command block enables Macie for the account so discovery findings feed the compliance review.

```bash
aws macie2 enable-macie --status ENABLED --region us-east-1
aws macie2 get-macie-session --region us-east-1
```

Step 1: move regulated datasets into dedicated accounts with private only networking, per class KMS keys and Region restriction SCPs. Keep central logging, Config aggregation and Security Hub in the security account serving both scopes.

Step 2: enable Macie in the regulated accounts and review buckets with sensitive data findings. Remediate unexpected locations by moving data into scope or deleting it under retention rules, and repeat discovery on a schedule.

Step 3: enable Inspector for EC2 and container image scanning, route findings into Security Hub, and set remediation due dates that satisfy the audit cadence for each framework.

Step 4: apply lifecycle and Object Lock policies per dataset with retention aligned to the stricter applicable requirement, test a restore from the regulated vault, and assemble Audit Manager evidence for a sampled control from each framework.

### Comparison

| Control need | Health data mapping example | Payment card mapping example |
| --- | --- | --- |
| Access control and MFA | Workforce access reviews and unique identities | MFA for administrative and remote access |
| Encryption | At rest with managed keys, in transit with TLS | Strong cryptography for stored and transmitted account data |
| Audit logging | Information system activity records retained | Logs retained and reviewed for in scope systems |
| Vulnerability handling | Risk analysis and patching evidence | Quarterly internal and external scan evidence |
| Data lifecycle | Retention and disposal procedures | Retention limits and secure disposal proof |

:::predict A Macie finding places a payment card number in a general purpose bucket. The bucket is encrypted and has no public access. What is the next compliance action?
Treat the finding as an out of scope data placement issue even though encryption and privacy controls are enabled. Identify the dataset owner, determine whether the object must move into the dedicated regulated account or be deleted under the retention policy, and record the disposition with an owner and due date. Recheck discovery after remediation and retain the result as evidence. Encryption reduces exposure but does not restore account segregation or narrow the audit scope. Also verify that backup copies and replicas follow the same approved location rules, then update the data inventory so future scans can confirm the intended boundary.
:::

```oca-lab
{
  "id": "sap-c03-macie-data-disposition",
  "type": "branch",
  "title": "Disposition sensitive data and prove the regulated boundary",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Macie finds a payment card number in a general-purpose S3 bucket. The bucket is encrypted and has no public access. What should the data owner do next?",
      "choices": [
        {
          "label": "Treat encryption and blocked public access as sufficient, then close the finding as compliant.",
          "verdict": "avoid",
          "outcome": "The sensitive object remains in an account and bucket outside the intended regulated boundary.",
          "explain": "Encryption and public-access controls reduce exposure but do not resolve data placement or audit scope. Identify the owner and decide whether policy requires moving or deleting the object."
        },
        {
          "label": "Identify the dataset owner, choose a policy-based move or deletion, and record the disposition and due date.",
          "verdict": "best",
          "outcome": "The finding has an accountable decision that brings the object into approved scope or removes it under retention rules.",
          "explain": "Macie identifies where sensitive data exists; the owner must apply the retention and account-boundary decision. Record the disposition so remediation can be verified.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The object has been moved or deleted. What evidence should the compliance owner check before closing the finding?",
      "choices": [
        {
          "label": "Repeat discovery and verify that backups and replicas follow the same approved location and retention rules.",
          "verdict": "best",
          "outcome": "The owner verifies the original finding is resolved and that copies have not preserved the same scope gap.",
          "explain": "A disposition is incomplete if a backup or replica still places the data outside the approved boundary. Retain the follow-up discovery result and copy-location evidence."
        },
        {
          "label": "Close the finding as soon as the primary object is no longer visible in the original bucket.",
          "verdict": "avoid",
          "outcome": "The team may miss retained copies or lack evidence that the final disposition followed policy.",
          "explain": "A single object view does not prove that discovery is clear across copies or that the required retention action was recorded. Verify the disposition and retain evidence before closure."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Mixing regulated and ordinary data in shared buckets, which expands audit scope to everything.
- Running data discovery once before an audit and missing sensitive data that arrives later.
- Treating a vulnerability scan report as remediation, with findings ageing past audit deadlines.
- Keeping backups and replicas outside the approved Regions while the primary stays in scope.
- Using break glass access routinely with no alarm or post use review.
:::

:::exam-lens Exam focus
- Segregate regulated data into dedicated accounts with stricter preventive controls.
- Map each framework requirement to a mechanism, a detective control and retained evidence.
- Run Macie discovery continuously and remediate out of scope sensitive data.
- Govern retention, Object Lock, backup copies and secure deletion per dataset.
- Keep evidence continuous so audits sample history instead of triggering projects.
:::

## Summary

- Audit scope follows regulated data wherever copies land.
- Macie answers where sensitive data actually is.
- Shared central tooling can serve separate regulated scopes.
- Retention and disposal are controls with evidence, not housekeeping.
- Break glass paths need alarms and review to stay provable.
