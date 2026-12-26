---
id: awsscs-l-011
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: en
title: Build response plans and controlled automation
summary: Turn response roles and service capabilities into documented plans, runbooks,
  and controlled actions.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/incident-manager/latest/userguide/runbooks.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - a runbook drives incident response and mitigation
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/OpsCenter.html
  title: AWS official technical documentation
  checked: '2026-12-13'
  expect:
  - automatically create an OpsItem in OpsCenter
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
A software company operates customer workloads in 18 AWS accounts. A compromised deployment credential could affect several accounts, yet responders currently share a broad administrator role that is rarely used and has not been exercised. The security architect must design a response plan that gives responders timely access, defines safe automated actions, and leaves an auditable record.
:::

## What you need to know

### Separate coordination from permission

A response plan names the workflow and people involved. It does not itself grant every participant unlimited account access. For member accounts created through AWS Organizations, AWS creates an IAM role named `OrganizationAccountAccessRole` by default, unless another name is specified. Invited accounts may not have this role automatically. Provisioning approaches such as Control Tower can use a different role name. Never assume every account has an identical access path; inventory and test the actual one.

Use a dedicated responder role or an approved incident access mechanism with permissions matched to tasks. Read access for investigation differs from authority to isolate a resource, change a security group, disable a key, or delete an object. Separate the ability to investigate from the ability to make high-impact changes where practical. Scope trust policies to intended principals and permission policies to required actions and resources. Keep emergency escalation deliberate and logged.

### Write runbooks as controlled procedures

Systems Manager Automation runbooks define workflows that perform actions on managed nodes or other AWS resource types. A runbook can support maintenance, deployment, or remediation. Incident Manager can associate a runbook with a response plan and can start it when an incident begins. This makes routine work faster, but automation expands the impact of a bad assumption. Define allowed inputs, validate target identity, and use a service role with only the permissions the workflow needs.

Start with read-only or reversible steps. A runbook might collect resource metadata, tag a resource for investigation, or apply a predefined containment control. Destructive actions such as terminating an instance should require stronger approval or a separate workflow. Record execution identifiers, inputs, outputs, and failures in the incident record. Include a safe failure path so partial completion does not leave responders believing that containment succeeded.

OpsCenter provides a place to view and investigate OpsItems and can surface Automation runbooks for remediation. CloudWatch alarms and EventBridge events can create OpsItems when configured. An OpsItem helps route operational work; it is not proof that a security incident has been validated. Triage its source and context before a response action begins.

### Handle multi-account scope explicitly

If responders work across accounts, document the central account, target role, trust relationship, and logging destination. AWS Organizations' automatically created role is a starting point for some account creation paths, not a universal incident architecture. Member accounts invited into an organization and accounts provisioned by other mechanisms may require separate setup. Test new accounts as part of onboarding and account vending.

Role permissions should reflect the response decision. A central investigator may need to query findings and logs across accounts. A workload responder may need to alter a network control in one account. If a team uses a break-glass path, document its activation criteria, notification, monitoring, and post-use review. Avoid embedding long-lived access keys in a runbook or copying credentials into incident tickets.

### Keep humans in consequential decisions

Automation is best for steps with stable inputs and predictable consequences. A response to an exposed test instance may be safely automated after checking a tag and account boundary. Isolating a shared production database or revoking a credential used by many services may require a human decision. The plan should state what can run automatically, what requires approval, and how responders halt or roll back the workflow.

## How it works in practice

The company defines three response capabilities. The first is a read-only investigation role for approved security responders. The second is a narrowly scoped containment role for a small set of reversible network and credential actions. The third is a break-glass role that requires incident commander approval and generates an immediate notification. The account inventory records which provisioning path created each member account and which responder role it contains.

For a suspected compromised EC2 workload, the responder opens the incident and confirms the account, Region, instance ID, and owner. A runbook validates that the target belongs to an approved account and has the expected environment tag. It gathers instance metadata, records the current security group configuration, and asks for an incident commander approval before attaching the quarantine security group. The workflow then confirms the new association and reports the result. If validation fails, it stops without changing the resource.

A simplified Automation document outline might look like this. Production documents need a schema-valid document and an explicitly configured service role; this outline shows the control flow rather than a deployable complete document.

```yaml
parameters:
  InstanceId:
    type: String
  IncidentId:
    type: String
mainSteps:
  - name: ValidateTarget
    action: aws:executeAwsApi
  - name: CaptureCurrentControls
    action: aws:executeAwsApi
  - name: AwaitApprovedContainment
    action: aws:approve
  - name: ApplyQuarantineControl
    action: aws:executeAwsApi
  - name: ConfirmIsolation
    action: aws:executeAwsApi
```

The workflow owner tests denied and error cases, not only the successful path. The target might be in an unsupported Region, have an unexpected tag, or already be isolated. The service role must be authorized for each API action, and the responder who starts the workflow must be authorized to start that document. This avoids granting a human broad permissions merely because the automation needs them.

The team also configures an event to create an OpsItem for a selected alarm, with a deduplication key that prevents repeated copies of the same operational issue. The OpsItem includes the finding identifier, resource ARN, and link to the runbook. The analyst still confirms whether the event is malicious and whether containment is justified. The distinction between signal routing and incident declaration prevents a noisy alarm from triggering a disruptive action.

### Compare response execution patterns

| Pattern | Appropriate use | Main control |
|---|---|---|
| Manual documented step | Rare action needing context or judgment | Role ownership and checklist |
| Approved Automation runbook | Repeatable action with a defined target | Input validation, least privilege, approval gate |
| Automatic remediation | Stable, low-risk action with reliable conditions | Guardrails, idempotency, monitoring, tested rollback |
| Break-glass access | Exceptional action outside routine permissions | Activation criteria, logging, notification, review |

:::predict The new payment account has an unfamiliar provisioning path and no tested responder role. Should the runbook attempt containment there?
No. The incident lead should pause before the mutating step, confirm the account identity and approved responder access path, and use the read-only investigation role to establish scope. The account inventory must identify how the account was created and which role is actually configured. If the runbook cannot validate its target and caller, it should stop without changing resources. The team can then provision or approve the correct role, test its trust and permissions, and resume under incident command with an execution record.
:::

:::warning Common pitfalls
- **Assuming `OrganizationAccountAccessRole` exists everywhere.** Invited and differently provisioned accounts may not receive it. Inventory account creation methods and test access.
- **Giving a runbook administrator permissions.** Its service role should cover only the actions and resources required by the workflow.
- **Automating based on an unvalidated alarm.** A signal can be stale, duplicated, or benign. Validate target and incident context before disruptive remediation.
- **Treating an OpsItem as an incident verdict.** OpsCenter organizes operational work. Human triage or defined logic must establish the security response.
- **Ignoring partial failure.** Confirm the resulting resource state and make failures visible in the incident record.
:::

:::exam-lens Exam focus
- Distinguish response coordination from IAM authorization.
- Select a runbook when remediation is repeatable and its inputs and permissions can be bounded.
- Identify account provisioning differences that affect cross-account responder access.
- Balance automatic remediation with approval for high-impact actions.
:::

## Summary

- Test responder access in every account and Region where response is expected.
- Scope human roles and Automation service roles to their separate responsibilities.
- Validate runbook inputs and resulting state before reporting containment success.
- Route operational signals to responders without treating every signal as a confirmed incident.
- Reserve high-impact actions for explicit decision and audit controls.
