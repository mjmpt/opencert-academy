---
id: awsdop-l-039
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-3
lang: en
title: Security monitoring across accounts
summary: Security monitoring across accounts. Covers audit coverage, findings, and investigation workflow.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: 'Content Domain 6: Security and Compliance'
  checked: '2026-12-13'
  expect:
  - Implement security monitoring and auditing solutions
  - Configuring alerting based on unexpected or anomalous security events
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts
  checked: '2026-12-13'
  expect:
  - same Amazon S3 bucket, CloudWatch Logs, and Amazon EventBridge
  - uniform event logging strategy for your organization
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
  title: AWS Config terminology and concepts
  checked: '2026-12-13'
  expect:
  - An aggregator collects AWS Config configuration and compliance data
  - Aggregators provide a read-only view
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-enabling.html
  title: Enabling log file integrity validation for CloudTrail
  checked: '2026-12-13'
  expect:
  - starts delivering digest files
  - CloudTrail starts delivering digest files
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
A healthcare software company has grown from four AWS accounts to thirty. During an audit, responders discover that each account retained API activity differently, and one production Region has no centrally reviewed trail. The security lead needs evidence that covers account changes and a practical route from detection to investigation. This lesson builds a monitoring design with clear ownership, coverage checks, and response evidence.
:::

## What you need to know

### Start with the question the evidence must answer

Security monitoring combines records of actions, records of resource state, and detections of suspicious behavior. These sources answer different questions. CloudTrail records AWS API activity, including who made a request, when it occurred, and which service received it. AWS Config records configuration items and evaluates resource state against rules. GuardDuty analyzes supported signals and produces security findings. None replaces the others. A useful investigation often joins them: a finding identifies an affected resource, CloudTrail shows the API activity around it, and Config shows when its settings changed.

### Centralize CloudTrail without losing account context

An organization trail can deliver events from the management account and member accounts to a common destination. A multi-Region trail covers enabled Regions in the partition, but opt-in Regions and account enrollment require attention. Central delivery reduces the chance that each application team quietly chooses different retention or event settings. Keep the log archive controlled by a security or audit role, separate from workload administrators. Verify bucket policy, encryption permissions, delivery status, and access logging as part of deployment. A trail that exists but cannot deliver is not audit coverage.

### Select event coverage deliberately

Management events describe control-plane operations. Read and write selectors affect which management events are recorded. Data events describe resource-level operations such as object access and are selected separately; enabling every high-volume data event without a use case can increase ingestion and storage. Network activity events can also be selected for supported sources. Define what evidence is required for each workload, document exclusions, and review selectors after new services or data stores are introduced. A coverage matrix can name account, Region, event category, destination, owner, and last successful delivery check.

### Preserve evidence and make it searchable

CloudTrail can deliver log files to S3 and can send selected events to CloudWatch Logs. S3 supports durable retention and lifecycle management; CloudWatch Logs supports query and alert workflows. Integrity validation causes CloudTrail to deliver digest files. Validation is a separate operation: enabling digest delivery alone does not prove that a particular file is intact. Use the AWS CLI validation workflow during audit or investigation and preserve validation output with the case record. Protect the archive from routine operator deletion, and test that the investigator role can retrieve evidence without granting it permission to alter the trail.

### Use Config for state and compliance context

AWS Config records configuration changes and evaluates resources against managed or custom rules. An aggregator provides a read-only view of configuration and compliance data from authorized source accounts and Regions. It does not let the aggregator deploy rules into those sources. This distinction matters in a multi-account design: use organization-wide deployment or account automation for rules, and use the aggregator for central review. A rule detecting public access or missing encryption reports a configuration condition; it does not establish who made the change. Pair the compliance timeline with CloudTrail.

### Treat findings as leads, not verdicts

GuardDuty identifies supported threats and anomalous activity and presents findings with affected resources and supporting details. Findings can be sent to EventBridge, where a rule can route them to a notification topic, case system, or controlled automation. Preserve the finding JSON and its identifiers when creating a case. Validate the resource, account, Region, timestamps, and surrounding activity before containment. An automated action should have a narrow, reversible scope and an audit record. Suppression rules reduce alert flow, so broad suppression can hide useful findings from downstream EventBridge consumers.

### Separate detection from remediation

A detection rule should produce a useful signal and enough context for a responder to decide what to do. Automatic remediation is appropriate only where the condition and safe response are well bounded. For example, an approved runbook might isolate a test instance after a high-confidence event, while a production role change might require human approval. Keep the response role separate from the monitoring role. Record the original state, action, initiating finding, and result. This separation prevents a detection pipeline from silently becoming an unreviewed privilege path.

## How it works in practice

### Investigate across timelines

Build a timeline around the finding time, not only around the moment an alert arrived. Event delivery and analysis are asynchronous. Search CloudTrail for the affected identity, resource, event source, and nearby event names. Compare Config history for the resource and inspect the finding details. Where a trail sends to CloudWatch Logs, Logs Insights can narrow the event set; where evidence is in S3, query tooling can analyze the archived records. Correlate by account, Region, resource identifier, and time window. State which source supports each conclusion, and record gaps rather than treating missing data as proof that no activity occurred.

### Confirm ongoing coverage

Monitoring must include checks for the monitoring system itself. Alert on trail logging interruptions, delivery errors, unexpected changes to trail configuration, and gaps in Config recording. Run periodic tests that create a harmless event in a controlled account and confirm that it reaches the archive and downstream alert path. Review new accounts and Regions during onboarding. A central dashboard should show coverage status, not merely the volume of events. When an account leaves the organization or a Region is enabled, update the coverage inventory and verify the resulting feed.

### Make investigation handoffs repeatable

An incident record should include the originating finding, affected account and Region, resource identifiers, UTC timestamps, CloudTrail event IDs, Config resource history, and links to immutable evidence. Record the query and filters used so another responder can reproduce the result. Distinguish observed facts from hypotheses. If a data event was not enabled, state that explicitly. That note informs the response team about uncertainty and helps the owner decide whether to change event selectors. Close the loop by tracking corrective controls and assigning an owner for any telemetry gap.

### Apply least privilege to evidence

Central monitoring creates sensitive data. Event records can include identity and resource details, while application logs might contain customer data if applications are poorly designed. Restrict archive read access to approved roles and use separate permissions for trail administration, evidence retrieval, and downstream analysis. Use encryption and retention settings appropriate to the organization’s policy. Test access from the investigation role and verify that ordinary workload roles cannot delete or rewrite archived evidence. Avoid placing credentials or secrets in application log messages. Monitoring quality includes both visibility and protection of the records.

### Connect the services to the objective

The objective asks you to implement security monitoring and auditing solutions. In a scenario, identify whether the requirement is to record API actions, evaluate resource state, detect suspicious activity, or notify a responder. CloudTrail, Config, and GuardDuty solve different parts of that problem. Organization trails and Config aggregators support multi-account visibility, but their delivery and permission boundaries still need validation. EventBridge routes detections, while log analysis supports investigation. The best design states what each source observes, where evidence is retained, who can query it, and how alerts are verified.

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"]
}
```

## Comparison

| Service or feature | Main evidence | Operational use |
| --- | --- | --- |
| CloudTrail | AWS API activity | Attribute recorded requests and retain audit events |
| AWS Config | Resource configuration and compliance | Review state changes and rule evaluations |
| GuardDuty | Security findings from supported signals | Prioritize suspicious activity for investigation |
| EventBridge | Matching service events | Route findings to a case or notification target |

:::predict Trail evidence covers 29 of 30 listed accounts and misses a production Region. Is coverage complete?
No. Verify configuration and delivery for the missing account and Region, and retain a harmless test event.
:::
```oca-lab
{
  "id": "awsdop-39-branch-01",
  "type": "branch",
  "title": "Check CloudTrail coverage",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Expected trail coverage is 30 accounts and all production Regions, but delivery evidence covers 29. What next?",
      "choices": [
        {
          "label": "Find the missing account and Region, verify delivery, and run a harmless coverage check.",
          "verdict": "best",
          "outcome": "The gap becomes a testable work item.",
          "explain": "Compare observed delivery to inventory and validate the missing path.",
          "next": "second"
        },
        {
          "label": "Mark the trail complete because most accounts deliver.",
          "verdict": "avoid",
          "outcome": "Evidence remains incomplete for the unverified account.",
          "explain": "Every required account and Region needs evidence."
        }
      ]
    },
    "second": {
      "prompt": "A read-only management event is generated in the missing Region. What proves that the expected trail delivered it?",
      "choices": [
        {
          "label": "Find the matching event ID, account and Region in the configured destination.",
          "verdict": "best",
          "outcome": "The team verifies the previously missing delivery path.",
          "explain": "The event identity links the controlled action to a record at the required destination."
        },
        {
          "label": "Use a successful delivery from another Region in the same account.",
          "verdict": "avoid",
          "outcome": "The regional coverage gap remains open.",
          "explain": "Evidence from another Region cannot establish that the specific test event reached storage."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a trail that cannot deliver as complete coverage. Verify status and destination permissions.
- Assuming a multi-Region trail automatically includes every opt-in Region. Check account Region enablement.
- Using Config aggregation as if it could deploy rules or change source resources. Deploy controls separately.
- Suppressing a finding class without checking downstream EventBridge consumers. Suppression can stop delivery.
- Treating digest delivery as proof of file validation. Run the validation procedure and retain its result.
:::

:::exam-lens Exam focus
- Choose CloudTrail for API activity, Config for recorded resource state, and GuardDuty for supported threat findings.
- Design organization-wide collection with explicit account, Region, event selector, and destination checks.
- Route findings with EventBridge and preserve enough identifiers for a responder to investigate.
- Correlate findings with API events and configuration history; document telemetry gaps.
:::

## Summary

- Central audit requires verified delivery and controlled retention.
- Different services answer different investigative questions.
- Alert routes need testing, ownership, and a safe response boundary.
- Suppression and event selection affect downstream visibility.
- Preserve evidence and record limitations in each investigation.
