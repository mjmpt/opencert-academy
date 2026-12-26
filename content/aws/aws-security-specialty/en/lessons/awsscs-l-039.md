---
id: awsscs-l-039
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: en
title: Evaluate resource compliance with AWS Config
summary: Use AWS Config rules and conformance packs to evaluate resource configuration
  against security requirements.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/evaluate-config.html
  title: Evaluating resources with AWS Config rules
  checked: '2026-12-13'
  expect:
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
  - Use AWS Config to evaluate the configuration settings of your AWS resources.
- url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
  title: Conformance packs
  checked: '2026-12-13'
  expect:
  - conformance pack
  - AWS Config rules and remediation actions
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
A regional health services company receives an audit finding that several S3 buckets permit public access. The security team needs a repeatable way to identify affected resources, distinguish current violations from missing evidence, and show when the control passed. A spreadsheet exported once a quarter cannot establish whether a bucket changed after the export.
:::

## What you need to know

### Compliance is an evaluation result, not a general security score

AWS Config records configuration items for supported resource types and evaluates them against rules. A rule expresses a desired property, such as requiring encryption or prohibiting public read access. Its result applies to a particular resource and rule. `COMPLIANT` means the evaluated configuration satisfies that rule. `NON_COMPLIANT` means it does not. `NOT_APPLICABLE` means the rule does not apply to that resource. `INSUFFICIENT_DATA` means Config cannot determine the result from available information. Treating the last two states as passes hides evidence gaps.

A rule can be managed by AWS or authored as a custom rule. Managed rules expose AWS-defined parameters. Custom rules use Lambda or Guard policy language, depending on the rule type. Choose the simplest rule that precisely represents the control. A rule named `encrypted-volumes` does not prove that it checks the required encryption key or every volume type. Read its scope, trigger, and parameters before using its result as audit evidence.

### Evaluation timing affects what the result means

A configuration change can trigger evaluation, and some rules can run periodically. A periodic evaluation is useful for detecting resources that have not changed but must still be checked. Change-triggered evaluation can provide a faster response after a relevant configuration item arrives. Neither mechanism means the result is instantaneous. Recording and evaluation take time, and a control owner should define an acceptable evidence delay.

Config rules evaluate resource configuration. They do not prove that an application behaves safely, that a human followed an approval process, or that a vulnerability is absent. A compliant rule result is evidence for one stated property at one point in the evaluation history. Combine it with other evidence when a requirement concerns identity, runtime behavior, data classification, or operational process.

### Scope is part of the control

A rule's resource types and scope determine what it evaluates. A rule for S3 buckets says nothing about an unregistered resource type. Regional services require attention to AWS Region. An organization-wide requirement may need a rule deployed in every relevant account and Region, with results aggregated centrally. The central view is only as complete as the source accounts, Regions, recording configuration, and aggregation setup.

Conformance packs group rules and optional remediation actions into a deployable package. They can provide a consistent baseline across accounts and Regions. They do not eliminate the need to inspect each included rule's applicability and parameters. A pack that is deployed successfully may still report noncompliance, have resources outside its scope, or lack data because a recorder is not capturing the necessary resource types.

### Separate detection from correction

A rule reports whether a configuration matches a requirement. Remediation is a separate action, which can be manual or automated. Automatic correction may be suitable for a narrowly defined and reversible setting. It can also disrupt a workload if it changes a resource without understanding its purpose. Start with notification and a documented owner for high-impact controls. For low-risk, deterministic findings, test remediation in a nonproduction account and retain the change record.

A rule can also be evaluated in detective or proactive mode where supported. Detective evaluation uses recorded resources to identify current configurations. Proactive evaluation checks a proposed resource configuration before deployment when the relevant service and rule support that workflow. Do not assume every managed rule supports proactive evaluation. Choose the mode based on the control point and confirm its supported resource types.

## How it works in practice

The security team defines a requirement: S3 buckets must not allow public read access. It first checks that AWS Config is recording the relevant resource type in each in-scope account and Region. It then deploys a suitable managed rule, with parameters reviewed against the organization's definition of public access. The exact rule identifier and parameter choices must be verified in the current Config rule reference before deployment.

The operational sequence is:

1. Define the account and Region scope from the audit requirement.
2. Confirm that AWS Config is enabled and recording the resource types required by the rule.
3. Select a managed rule or a tested custom rule whose logic matches the control statement.
4. Configure any rule parameters and document their meaning.
5. Wait for evaluation, then inspect compliance by rule and resource.
6. Investigate `NON_COMPLIANT` resources and separately resolve `INSUFFICIENT_DATA` findings.
7. Record the evaluation time, rule version or parameters, affected resource identifiers, owner, and remediation evidence.
8. Re-evaluate after the change and retain the new result.

A conformance pack can package related controls, such as encrypted storage, approved network exposure, and required logging. Deployment should be version-controlled or otherwise recorded so reviewers can connect a result to the baseline that produced it. If the pack changes, note the change date and determine whether past evidence remains comparable. Comparing counts alone can mislead when rules, parameters, or scope changed between periods.

| Evaluation approach | Useful when | Evidence question |
|---|---|---|
| Managed Config rule | A built-in rule expresses the required property | Do its parameters and resource scope match the control? |
| Custom Lambda rule | The control needs logic that managed rules do not provide | Is the code tested, maintained, and least-privileged? |
| Guard-based rule | A policy-style expression fits the resource configuration | Are the supported resource types and evaluation mode confirmed? |
| Conformance pack | Multiple controls need consistent deployment | Which accounts, Regions, rule versions, and parameters are included? |
| Manual review | Evidence depends on context unavailable to a rule | Who performed the review, and what artifacts support it? |

:::predict The S3 public-access rule reports NON_COMPLIANT for two buckets and INSUFFICIENT_DATA for a third. What should the audit report say?
Report two evaluated violations and one unresolved evidence gap; do not count the third bucket as compliant until recording and evaluation produce usable evidence.
:::

```oca-lab
{
  "id": "awsscs-039-config-evidence-branch",
  "type": "branch",
  "title": "Resolve compliance evidence",
  "start": "status",
  "nodes": {
    "status": {
      "prompt": "The public access rule finds two noncompliant buckets and one bucket with insufficient data. How should the analyst classify the results?",
      "choices": [
        {
          "label": "Count all three as compliant until an owner responds.",
          "verdict": "avoid",
          "outcome": "The report hides both violations and missing evidence.",
          "explain": "A lack of evaluation cannot support a pass."
        },
        {
          "label": "Track two violations and one evidence gap separately.",
          "verdict": "best",
          "outcome": "The report preserves the evaluated and unknown states.",
          "explain": "Insufficient data does not establish a compliant configuration.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The recorder configuration is corrected for the unknown bucket. What closes the evidence gap?",
      "choices": [
        {
          "label": "Wait for evaluation, then record its status and timestamp.",
          "verdict": "best",
          "outcome": "The report uses a concrete evaluated result.",
          "explain": "Evidence requires the rule evaluation after recording is available."
        },
        {
          "label": "Reuse the previous quarter spreadsheet status.",
          "verdict": "avoid",
          "outcome": "The current resource state remains unverified.",
          "explain": "A stale export cannot establish the latest configuration."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating `INSUFFICIENT_DATA` as compliant.** Resolve missing recording or evaluation evidence and report the gap until a result exists.
- **Assuming a rule covers every account and Region.** Verify deployment and recording scope against the control inventory.
- **Using a rule name as proof of behavior.** Inspect its logic, parameters, resource types, and trigger.
- **Automatically changing production resources on first detection.** Test the action and assess workload impact before enabling automatic remediation.
- **Comparing compliance percentages across changed baselines.** Record scope and rule versions so trend reports use comparable populations.
:::

:::exam-lens Exam focus
- Select AWS Config when a requirement calls for evaluating recorded resource configurations against rules.
- Distinguish a rule result from an overall security assessment or proof of application behavior.
- Recognize the meaning of compliant, noncompliant, not applicable, and insufficient data results.
- Use conformance packs to package and deploy related Config rules consistently.
- Separate evaluation from remediation, and account for scope, Regions, and evidence delay.
:::

## Summary

- AWS Config rules evaluate resource configuration against defined requirements.
- Every result belongs to a rule, a resource, and an evaluation context.
- Missing evidence is not a pass; investigate insufficient data and out-of-scope resources.
- Conformance packs help deploy related controls consistently across environments.
- Remediation is separate from evaluation and requires impact review.
- Preserve scope, parameters, timestamps, owners, and follow-up results as audit evidence.
