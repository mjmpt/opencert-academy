---
id: sap-l-2.3b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.3]
lang: en
title: "Governance operations: Config, Security Hub, Audit Manager and delegated administration"
summary: "Config records state history, CloudTrail records API activity. Security Hub unifies findings and scores accounts against standards. Delegated administration keeps daily governance out of the management account. Evidence must be retained where workload admins cannot tamper with it. Finding ownership and due dates turn dashboards into remediation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
    title: "AWS Config (AWS)"
    checked: 2026-12-10
    expect: ["aws config"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM (AWS)"
    checked: 2026-12-10
    expect: ["security hub"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager (AWS)"
    checked: 2026-12-10
    expect: ["audit manager"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty (AWS)"
    checked: 2026-12-10
    expect: ["guardduty"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
    title: "AWS Organizations (AWS)"
    checked: 2026-12-10
    expect: ["aws organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A security team receives findings from four different consoles and still cannot answer a simple auditor question: which accounts store cardholder data, are they encrypted, and who changed the network rules last month. Each workload account runs its own scripts. You need central governance operations with one evidence trail, continuous configuration checks and delegated administration that does not require the management account for daily work.
:::

## What you need to know

### AWS Config as the configuration record

AWS Config records configuration changes for supported resources and evaluates them against rules. A rule can express a baseline such as encrypted volumes, restricted security groups, or tags present on resources. Conformance packs package a baseline of rules and remediations that can be deployed across accounts and Regions. Configuration history answers what changed, when and by whom at the resource level, complementing CloudTrail which records API activity. Aggregators collect Config data into a central security account for organisation wide queries, so the auditor question becomes a query rather than forty account visits.

Config remediation can be automated with SSM Automation runbooks triggered by non compliant evaluations, for limited proven cases such as enabling encryption flags or removing public access settings. Automation boundaries matter: an auto remediation that attaches broad permissions becomes a new risk. Detective governance therefore pairs central aggregation, rule ownership, remediation runbooks with least privilege, and exception tracking for accepted non compliance. The exam expects Config to be described as continuous configuration evaluation with history, not as a logging service, and to be distinguished from CloudTrail API auditing.

Finding aggregation creates its own operational risks when ownership is vague. Security Hub scores can improve cosmetically while critical findings age, if teams suppress or archive findings without remediation evidence, which is why suppression rules need rationale, expiry and owner fields reviewed like exceptions. Config conformance packs deployed by StackSets can also drift in meaning across accounts when a central team updates the pack while workload teams pin older versions, so pack version becomes part of the evidence record. Inspector coverage deserves the same scepticism: instances and container images scanned are verifiable inventory, and unscanned workloads discovered in CMDB style reports are governance gaps rather than scanner features anyone should celebrate. Audit Manager evidence built from these sources inherits their quality, so a control marked satisfied by an automated check needs spot verification that the check still evaluates the resource class the auditor will sample. The professional operating pattern therefore treats governance tooling accuracy as a maintained system, with coverage reports and sampled revalidation alongside the headline scores leadership sees.

### Security Hub, GuardDuty and Inspector as finding sources

AWS Security Hub centralises findings from services such as GuardDuty, Inspector, Macie, AWS Config security checks and partner products into a common schema, scored against security standards such as CIS AWS Foundations Benchmark and AWS Foundational Security Best Practices. GuardDuty analyses CloudTrail, VPC flow and DNS logs for malicious activity patterns without agents. Amazon Inspector scans EC2 instances and container images for software vulnerabilities and network reachability exposure. Amazon Macie discovers sensitive data in S3. Security Hub standards produce compliance scores per account and per standard, which is the dashboard leadership actually reads.

Finding flow needs triage design. A central security account receives findings from delegated administration, routes high severity items to owning teams through EventBridge, and tracks remediation state in the ticketing system. Custom actions and automation rules can enrich or suppress known false positives with documented rationale. Scores without ownership decay into noise, so each standard failure needs an account owner and a due date. This operational layer is what turns detective services into governance: evidence is central, ownership is local, and progress is measured by standard score movement rather than by finding counts alone.

### Audit evidence and delegated administration

AWS Audit Manager collects evidence for audits against frameworks it provides or custom assessments you define. Assessments pull evidence from Config rules, Security Hub controls and manual evidence uploads, and organise them per control for an auditor. Delegated administration assigns service administration for the organisation to a member account, such as the security account for Security Hub and GuardDuty, the log archive account for CloudTrail organisation trails, and a network account for shared Route 53 resolver rules. Daily governance work then runs from member accounts with scoped roles instead of the management account root.

Evidence design starts before the audit. Retention periods for CloudTrail logs in S3 with Object Lock, Config history retention, and finding history retention determine what can be proven months later. Cross account evidence needs the log archive account to receive immutable copies that workload administrators cannot alter, which is an SCP and bucket policy design problem as much as a tool choice. The auditor question from the scenario is answered by joining three sources: Config for resource state history, CloudTrail for who did what, and Security Hub standards for control status. None of the three alone answers the full question.

## How it works in practice

Centralise Config aggregation and Security Hub delegated administration in the security account, then measure one standard. The command block creates an organisation Config rule evaluation view through the CLI shape for listing rules in the audit account.

```bash
aws configservice describe-rules --region us-east-1
aws securityhub get-findings --max-results 20 --region us-east-1
```

Step 1: designate the security account as delegated administrator for Security Hub, GuardDuty and Inspector. Enable the chosen standards such as AWS Foundational Security Best Practices and CIS AWS, and confirm findings aggregate from workload accounts.

Step 2: deploy Config conformance packs for encryption, public access and tagging baselines through StackSets from the security account. Aggregate results centrally and assign each failing account an owner and remediation date.

Step 3: route high severity findings through EventBridge to the ticketing system with account, resource and standard context. Add automation only for proven safe remediations, each running under a scoped SSM Automation role.

Step 4: build the audit evidence view in Audit Manager from Config and Security Hub controls for the next assessment, with retention on the log archive trail set to cover the audit window and Object Lock applied to evidence buckets.

### Comparison

| Service | Answers which question | Central owner pattern |
| --- | --- | --- |
| AWS Config | What is the resource state and how did it change | Aggregation into the security account |
| CloudTrail | Who called which API and when | Organisation trail to log archive S3 |
| Security Hub | How do accounts score against standards | Delegated administrator security account |
| GuardDuty and Inspector | Is something malicious or vulnerable | Findings flow into Security Hub |
| Audit Manager | Can we prove controls for an auditor | Assessments built from automated evidence |

:::predict A migration dashboard shows that replication lag is falling, but the application team has not validated writes during cutover or confirmed rollback time. Is the change ready?
No. Falling lag is one readiness signal, not proof that the application can safely change endpoints. Confirm the replication state is within the agreed threshold, pause or control writes as required by the migration method, validate representative data and application behaviour, and rehearse the endpoint switch and rollback within the change window. Record who owns the go or no-go decision and which metric triggers rollback. Keep the original data path available until the new path passes validation. A migration is ready only when data correctness, application connectivity and a timed recovery path are all demonstrated against the agreed window.
:::

```oca-lab
{
  "id": "sap-c03-governance-cutover-evidence",
  "type": "branch",
  "title": "Gate cutover on evidence and retain an auditable decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Replication lag has fallen below the agreed limit. The migration ticket has no target write results, and the rollback estimate exceeds the remaining window. What should the change owner do?",
      "choices": [
        {
          "label": "Hold the switch, validate representative writes, and rehearse a timed rollback with named go/no-go ownership.",
          "verdict": "best",
          "outcome": "The change remains gated until data behaviour and a practical recovery path are demonstrated.",
          "explain": "Record the accepted lag threshold, write validation, rollback duration, decision owner, and rollback trigger. Keep the original path available until the target passes the agreed checks.",
          "next": "second"
        },
        {
          "label": "Approve the switch because the falling lag shows that the target is ready.",
          "verdict": "avoid",
          "outcome": "The team would move traffic without proving write correctness or a timed recovery path.",
          "explain": "Lag is one signal. It does not show that representative writes work at the target or that rollback fits the change window. Hold the cutover until validation and rollback gates pass."
        }
      ]
    },
    "second": {
      "prompt": "After the rehearsal, the control owner approves cutover. How should the team retain evidence so the decision can be reviewed later?",
      "choices": [
        {
          "label": "Keep a screenshot in the workload team chat and close the change ticket after traffic moves.",
          "verdict": "avoid",
          "outcome": "The evidence lacks a durable control record and can be changed or lost with the chat.",
          "explain": "A transient screenshot does not establish a retained, reviewable record of the control and decision. Link the measured results and owner approval to the change record and protected evidence store."
        },
        {
          "label": "Store the validation results, lag measurement, approval, and rollback evidence in the central archive with workload-admin write access removed.",
          "verdict": "best",
          "outcome": "The review record links the operational result to an accountable approval and remains protected from the workload team.",
          "explain": "Governance evidence needs ownership and retention in a location workload administrators cannot alter. Central delegated collection and a protected archive support later audit sampling."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Visiting forty accounts by hand to answer one auditor question about encryption and changes.
- Collecting findings with no owner, due date or ticketing path, so scores never move.
- Auto remediating with broad permissions that create a new escalation path.
- Letting workload administrators alter the evidence bucket that proves their compliance.
- Treating Config as an API log, which loses the who and when detail CloudTrail provides.
:::

:::exam-lens Exam focus
- Aggregate Config history centrally and evaluate baselines with conformance packs.
- Centralise findings in Security Hub under delegated administration and score standards.
- Route findings to owning teams with remediation tracking.
- Build audit evidence from automated sources with immutable retention.
- Use delegated administrators so governance runs without the management account.
:::

## Summary

- Config records state history, CloudTrail records API activity.
- Security Hub unifies findings and scores accounts against standards.
- Delegated administration keeps daily governance out of the management account.
- Evidence must be retained where workload admins cannot tamper with it.
- Finding ownership and due dates turn dashboards into remediation.
