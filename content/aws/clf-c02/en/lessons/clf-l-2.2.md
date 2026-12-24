---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: en
title: "Security, governance and compliance: Artifact, encryption, CloudTrail and Config"
summary: "Where to find AWS compliance reports, how data is encrypted in transit and at rest with AWS KMS, and which services record activity, configuration and audit evidence."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Annual PCI DSS Assessment Checklist
A payments processor preparing for its PCI DSS audit must deliver three artifacts fast: (1) independent proof that AWS's underlying infrastructure meets PCI DSS, (2) proof that stored card data is encrypted with customer-controlled keys, and (3) a timeline showing *who* opened a Security Group port on the 14th of last month plus *what* the Security Group looked like before and after. Each question maps cleanly to a dedicated AWS governance service.
:::

## Matching compliance, encryption, and audit services to exact questions

| Audit or governance question | AWS Service | Key exam facts |
|---|---|---|
| *"Where do I download AWS SOC, ISO, or PCI DSS audit reports and sign a BAA?"* | **AWS Artifact** | **Free** on-demand self-service downloads of AWS security/compliance reports and agreements (proves **AWS's** side only) |
| *"How do we create and control keys encrypting data at rest in S3, EBS, and RDS?"* | **AWS KMS** | Hardware-backed key management (**AWS owned**, **AWS managed**, or **Customer managed keys** with custom key policies & rotation; never leaves KMS in plaintext) |
| *"Who made API call `AuthorizeSecurityGroupIngress`, when, and from what IP?"* | **AWS CloudTrail** | Records API/console/CLI/SDK activity; **Event History** keeps **90 days** free; create an **organization trail** to S3 (or CloudTrail Lake) for long-term retention |
| *"What did Security Group `sg-0a1b` look like before/after, and does it violate our rules?"* | **AWS Config** | Records resource **configuration history** over time; **Config rules** & **Conformance Packs** evaluate ongoing compliance |
| *"How is the API performing right now, and should ops be paged?"* | **Amazon CloudWatch** | Operational **metrics, logs, and alarms** (NOT API audit history) |
| *"How do we continuously gather and map evidence to PCI DSS or HIPAA frameworks?"* | **AWS Audit Manager** | Automated continuous audit evidence collection mapped directly to compliance frameworks |
| *"How do we aggregate security findings across accounts in one dashboard?"* | **AWS Security Hub** | Central posture view combining GuardDuty, Inspector, Macie, and standard checks |

For multi-account governance at scale, pair these tools with **AWS Organizations** (**Service Control Policies / SCPs** setting maximum account guardrails) and **AWS Control Tower** (automated landing-zone setup with pre-packaged guardrails).

## Encryption in transit, encryption at rest, and AWS KMS key types

- **In transit**: enforce **TLS** between clients, load balancers, AWS endpoints, and internal databases.
- **At rest**: Amazon S3 encrypts new objects by default; pair EBS, RDS, and S3 with **AWS KMS** for centralized key governance:
  - **AWS owned keys**: managed transparently by AWS across accounts (zero key visibility/cost).
  - **AWS managed keys**: created in your account for a specific AWS service (viewable and auditable, policy managed by AWS).
  - **Customer managed keys**: full customer control over **key policies**, rotation schedules, enabling/disabling, and CloudTrail usage logs (ideal for PCI DSS evidence).

## Querying API changes during an audit investigation

The audit needs two separate records. CloudTrail shows the API action and its caller. The full event record can also include the source IP. AWS Config shows recorded resource configurations and the results of applicable rules. Compare both records within the same Region and time window before attributing a change.

:::predict Predict before checking: an auditor needs the recorded history of an EC2 security group over the past six months and an evaluation of whether EBS volumes meet the account's encryption rule. Which AWS service addresses both?
**AWS Config.** Its recorder needs to have covered the relevant resources, Region and period. The configuration history shows captured resource states, and a configured rule evaluates EBS encryption. Use CloudTrail when the auditor needs to identify the API caller.
:::

:::warning Compliance & audit exam traps
- **Treating AWS Artifact as proof of your own application compliance**: Artifact covers **AWS-managed infrastructure** only; check each compliance program's *Services in Scope* list too.
- **Confusing CloudTrail, Config, and CloudWatch**: **CloudTrail = Who did what (API audit)**; **Config = What it looked like & rule compliance**; **CloudWatch = Performance metrics, logs, and alarms**.
- **Relying solely on CloudTrail Event History for 1-year audits**: Event History retains only **90 days**; configure a **trail** writing to S3 for multi-year retention.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.2) checkpoints
- Know **AWS Artifact** (free on-demand compliance reports & agreements) and **AWS Audit Manager** (continuous framework evidence collection).
- Separate **CloudTrail** (API activity audit, 90-day Event History vs S3 trail), **AWS Config** (configuration timeline & compliance rules), and **CloudWatch** (operational metrics/logs/alarms).
- Know **AWS KMS** for creating/controlling encryption keys (**AWS owned**, **AWS managed**, **Customer managed**) and TLS for encryption in transit.
:::


## Separate audit evidence from configuration evaluation

An auditor asks two different questions about Security Group `sg-0a1b`: who called the API that changed it, and what the resource looked like before and after the call. CloudTrail is the activity record. A management event can show event time, actor, source address, API operation, and request details. AWS Config is the resource configuration history and rule evaluation service. Its resource timeline can show recorded configuration items over time, and a Config rule can label a resource `COMPLIANT` or `NON_COMPLIANT` against a defined check. A Config result does not, by itself, identify the human who made a change. Correlate time, resource ID, and Region across the two evidence sources.

CloudTrail Event history is available without creating a trail and displays up to 90 days of management events in one Region. It does not show data events such as every object read in S3. A six-month investigation cannot be completed from a current Event history view alone. The organization needs a trail or event data store configured for the required retention and event types before the incident. Logs are not retroactively collected for periods before the recording configuration. A CloudTrail record also shows that an API request was made; it does not prove that the resulting resource stayed in a compliant state afterward.

AWS Config evidence has its own prerequisite. The recorder must be enabled for the relevant resource type and Region. If a security group was not recorded, its full history may not exist. Current Config rule status and historical configuration items answer different questions: a compliance status evaluates current or scheduled conditions, while a configuration item describes the recorded resource state. The auditor should preserve the rule name, resource ID, capture time, compliance result, and the precise finding or configuration item used. A rule result is evidence of the rule's evaluation, not proof that every control in a framework is satisfied.

Use read-only requests within the approved audit account. For recent management activity, constrain the lookup to the expected event and Region, then compare the event timestamp with the Config timeline. For a resource history, use the resource type and ID; do not dump unrelated account configuration into a ticket. If either call returns AccessDenied, keep that error and ask the account owner for a suitably scoped evidence role. Do not request broad write permissions merely to read audit evidence.

Encryption is a separate control from governance evidence. TLS protects data while a client and service communicate; a KMS key supports encryption at rest for an integrated resource. Creating a KMS key does not automatically apply it to every S3 bucket, EBS volume, or RDS database. Confirm the resource's actual encryption setting and the key policy or service permissions required to use that key. Customer-managed keys provide additional customer control over policy and lifecycle, but they also create an operational responsibility to avoid disabling or deleting a key that protected live data.

AWS Artifact answers a different audit question. It provides AWS compliance reports and agreements, such as reports an auditor can review to understand AWS's controls and agreements the customer may accept. Those documents do not certify the customer's application or prove its account configuration is compliant. Keep the report title, coverage period, applicable services, and agreement status with the evidence package. If the auditor asks about the customer's own Security Group or encryption status, use account-level activity and configuration evidence instead of presenting an Artifact report as a substitute.

A practical evidence packet for the six-month ticket contains the original audit request, the account and Region, the CloudTrail event or archive query result, the Config resource timeline and relevant rule evaluation, and the encryption finding for the EBS volume. If CloudTrail retention does not cover the date, record that limitation rather than infer an actor from the current configuration. If Config recording was not enabled, record the missing historical evidence and state what prospective recorder or rule coverage is needed. This makes the distinction between an observed event, a resource state, and a policy evaluation clear.

### Read only the evidence needed for the ticket

The commands below retrieve recent CloudTrail management activity and the recorded Config timeline for one Security Group. They do not change AWS resources. CloudTrail Event history is limited to management events in a single Region and the last 90 days. The Config history call is limited to one resource and a short result page. For a six-month audit, an investigator must use a previously configured trail or event data store with suitable retention, then query the required time range. A Config history response is available only for recorded resource types and retained configuration items.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

The sample date is a fictional audit window. Replace it with the approved date range and resource ID in an authorized account. If the event lookup is empty, check the selected Region, event name, time range, and the 90-day limit before concluding that no change occurred. If the Config query reports that the resource was not recorded, do not claim a clean history. Ask the account owner whether the recorder covered `AWS::EC2::SecurityGroup` at that time. Keep customer-specific account identifiers in protected audit storage rather than publishing them in a learning page.
