---
id: awsscs-l-038
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: en
title: Enforcing deployment rules before resources change
summary: Combine template validation and deployment-time controls so insecure configurations
  are found early and blocked at the enforcement point.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cloudformation-guard.html
  title: Validate templates with Guard
  checked: '2026-12-13'
  expect:
  - policy-as-code tool
  - policy-as-code tool
- url: https://docs.aws.amazon.com/cloudformation-cli/latest/hooks-userguide/creating-and-managing-hooks.html
  title: Creating and managing CloudFormation Hooks
  checked: '2026-12-13'
  expect:
  - evaluate your CloudFormation resources before allowing stack creation, modification,
    or deletion
  - Set the Hook mode to either warn users about non-compliance or prevent non-compliant
    operations
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: SCS-C03, in use beginning 2025-12-02
---

:::brief Scenario
A financial services team discovers that infrastructure templates have inconsistent encryption and public-access settings. The build pipeline checks syntax, but a developer can still submit a valid template that creates an exposed storage resource. The security lead wants fast feedback during development and a central control that evaluates stack operations even when a team uses a different pipeline.
:::

## What you need to know

### Separate feedback from enforcement

Secure deployment needs controls at more than one point. A local or CI check catches mistakes close to the author and can return a useful explanation in a pull request. A control at the CloudFormation operation boundary evaluates the resource when a stack is created, updated, or deleted. These layers address different failure modes: an early check improves correction speed, while an enforcement point reduces dependence on every team adopting the same workflow.

AWS CloudFormation Guard is a policy-as-code tool. A Guard rule describes required or prohibited configuration and evaluates JSON or YAML data. It can validate CloudFormation templates, change sets, and other supported configuration documents. A rule can check that a resource has an encryption setting or that a network rule does not expose an administrative port broadly. Guard evaluates the data it receives; it does not itself make an AWS API call or guarantee that a deployment cannot bypass the check.

Guard can run in an editor, as a pre-commit hook, or in an automated build. The CI job should fail on a policy violation and make the result visible to reviewers. Rules need tests and ownership. If an exception is legitimate, represent it with a narrow, reviewed condition and an expiration or follow-up process. A broad exception that silently permits every resource defeats the purpose of the control.

### Guard and CloudFormation Hooks

CloudFormation Hooks provide evaluation before CloudFormation allows stack creation, modification, or deletion. A Guard Hook uses Guard rules as its evaluation logic. Other Hook options include proactive controls from the AWS Control Tower Control Catalog, data protection and business continuity controls, Lambda Hooks, and custom Hooks. Select the mechanism based on the control source and operational ownership.

Hooks can be configured to warn or to prevent noncompliant operations. Warning mode supports observation and tuning before enforcement, but it does not block a risky change. A deliberate rollout can begin with warnings, review findings and false positives, then move selected resource types to blocking mode. Enforcement scope matters: specify which resource types, stacks, and actions are evaluated, and verify that the Hook is active in every account and Region where the policy must apply.

Guard Hooks can evaluate resource types, entire stack templates, change sets, or Cloud Control API resources, depending on configuration. They can apply to create, update, and delete actions. This makes them useful for controls that must cover more than one authoring pipeline. However, a Hook is not a substitute for IAM authorization, service control policies, or runtime monitoring. It evaluates configuration under its defined scope and policy. It does not answer every question about identity, data access, or later configuration drift.

### Make rules precise and maintainable

A rule should state a control in terms the team can verify. “Every bucket must be secure” is too vague. A useful rule identifies the resource type and the property or condition that expresses the intended control. Use named rules for reusable checks and keep them simple enough to review. AWS notes that complex rules can be difficult to maintain and test.

Test against compliant and noncompliant examples. Include boundary cases, such as a resource whose encryption uses a customer managed key, or a storage policy that grants access to a specific service principal. Do not write a rule that assumes a property is always present if templates can validly omit it and rely on a service default. Confirm the AWS resource specification and service behavior before defining the policy semantics.

## How it works in practice

The team defines a policy requiring its approved encryption configuration for selected storage resources. Authors run Guard locally, and CI runs the same versioned rules against templates before merge. The pipeline publishes machine-readable results and makes policy failure a required check. Rule tests include a compliant example and cases for missing encryption, a weaker setting, and a valid exception.

Separately, the cloud security team configures a Guard Hook for the relevant resource types in production accounts. It begins in warning mode while the team measures findings. The team examines each warning, fixes templates, and narrows any necessary exceptions. After the rollout criteria are met, the Hook changes to blocking mode. A stack operation that fails the Hook is investigated through the Hook result and deployment event; operators do not work around the control by deploying through a second path.

A representative rule might express intent as follows. The precise Guard syntax depends on the resource properties and rule version, so validate the rule with the installed Guard CLI and test templates before use:

```guard
let storage = Resources.*[ Type == "AWS::S3::Bucket" ]

rule storage_requires_encryption when %storage !empty {
    %storage.Properties.BucketEncryption exists
}
```

This simple check only asserts that the encryption property exists. Production policy may need to inspect the configured algorithm, key reference, exceptions, and interactions with existing resources. A syntactically valid rule can still be semantically weak. Keep rule tests beside the rule and require review when either changes.

| Control | When it evaluates | Primary value | Main limitation |
|---|---|---|---|
| Guard in CI | Before merge or deployment | Fast feedback and repeatable policy tests | Only covers workflows that run it |
| Guard Hook | At supported CloudFormation or Cloud Control operations | Central warning or prevention at operation time | Applies only to configured scope and actions |
| IAM and organization policies | When an API request is authorized | Limits who can perform classes of actions | Does not validate every resource property |
| AWS Config evaluation | On recorded resource configuration | Detects and reports compliance state | Usually evaluates after configuration exists |

A mature workflow tracks both policy status and rollout coverage. A green CI result does not prove that the production Hook is active. A Hook warning does not prove that all templates are checked in source control. Record the rule version, Hook configuration, target accounts and Regions, mode, and exception owner. During a control review, compare those records with actual deployment paths and account inventory.

:::predict A template passes local Guard syntax checks, but teams can deploy through different pipelines. What provides a central operation-time decision?
Use an appropriately configured CloudFormation Hook to evaluate stack operations, and confirm enforcement mode and coverage for the relevant operations.
:::

:::warning Common pitfalls
- **Treating Guard validation as deployment prevention.** A CLI check only blocks an operation if the pipeline honors its result; use a Hook for operation-time evaluation.
- **Leaving a Hook in warning mode indefinitely.** Warnings are evidence, not enforcement. Define a transition criterion and owner.
- **Writing vague or overbroad rules.** Test specific resource properties and valid exceptions to avoid both false negatives and unnecessary blocked changes.
- **Assuming Hook coverage is global.** Confirm resource types, actions, accounts, Regions, and stack filters in the actual configuration.
- **Using policy checks instead of access controls.** Guard and Hooks do not replace IAM, organization guardrails, or runtime detection.
- **Ignoring rule maintenance.** Version rules, test changes, and document who approves exceptions so the control remains understandable.
:::

:::exam-lens Exam focus
- Distinguish template validation in a development pipeline from evaluation during stack operations.
- Choose Guard for policy-as-code checks over JSON or YAML configuration.
- Recognize that Hooks can warn or prevent noncompliant operations.
- Evaluate control scope, including resource types, actions, and deployment locations.
- Pair deployment policy with identity controls and post-deployment monitoring.
:::

## Summary

- Guard checks configuration against explicit policy rules and can run before a deployment.
- CloudFormation Hooks evaluate configured operations and can warn or block.
- Enforcement depends on Hook mode and scope, which must be reviewed across accounts and Regions.
- Rules need tests, clear ownership, and narrow exceptions.
- Policy checks complement IAM authorization and compliance monitoring.
