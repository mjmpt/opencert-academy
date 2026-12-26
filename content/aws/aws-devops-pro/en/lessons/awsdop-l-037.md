---
id: awsdop-l-037
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-2
lang: en
title: Automating security controls across accounts
summary: Apply organization-wide security baselines with delegated administration, AWS Config, and staged remediation.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Automating the application of security controls in multi-account and multi-Region environments
  - Combining security controls to apply defense in depth
- url: https://docs.aws.amazon.com/config/latest/developerguide/remediation.html
  title: Remediating noncompliant resources with AWS Config
  checked: '2026-12-13'
  expect:
  - AWS Config applies remediation using AWS Systems Manager Automation documents
  - You can also create and associate custom automation documents
- url: https://docs.aws.amazon.com/securityhub/latest/userguide/orgs-policies-and-central-config.html
  title: Declarative policies and central configuration in Security Hub CSPM
  checked: '2026-12-13'
  expect:
  - The two mechanisms are mutually exclusive
  - move from central configuration to declarative policies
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
A healthcare software provider has grown to 40 AWS accounts across development, production, and shared services. Each account has a different security baseline, and a new account sometimes runs for days before required controls are enabled. The security team needs centrally assigned controls, evidence of resource compliance, and safe correction of a narrow set of known misconfigurations.
:::

## What you need to know

### Separate deployment from evaluation

A security baseline has at least three jobs: configure the service, evaluate resources, and respond to findings. AWS Organizations and AWS Control Tower can help establish and govern accounts. AWS Security Hub CSPM aggregates security posture findings and applies standards and controls. AWS Config records supported resource configuration and evaluates resources against rules. AWS Systems Manager Automation can perform defined remediation actions. These services work together, but one does not replace the others.

Security Hub CSPM organization policies provide centralized settings for accounts and organizational units. AWS documentation now recommends declarative policies for new organization-wide Security Hub CSPM management; central configuration is a legacy feature being replaced. Do not mix the two approaches. During migration, use the documented import process and confirm account coverage before attaching declarative policies. A deployment plan should identify the home and linked Regions, delegated administrator, target accounts, enabled standards, and exceptions.

AWS Config must record the resource types needed by the selected controls. Security Hub CSPM configuration alone does not ensure every Config recorder is configured as required. If the recorder omits a resource type, a control may lack evidence or fail to produce a useful evaluation. Build the baseline to enable recording, delivery, and rules before relying on compliance dashboards. Test the coverage in a representative account and Region.

### Rules and remediation

AWS Config rules evaluate configuration against a desired condition. A rule can be managed by AWS or custom. A noncompliant result is evidence that a resource violates the rule at evaluation time. It is not a guarantee that every change has already been observed, nor does it mean an automatic fix is safe for every workload. Eventual evaluation and service APIs can leave a short gap between a change and the recorded result.

Remediation actions use Systems Manager Automation documents. A managed document may cover a common correction. A custom document can implement an organization-specific sequence, such as notifying an owner before applying a change. Choose automatic remediation only when the target and change are predictable, reversible, and tested. Keep manual remediation for ambiguous cases, high-impact resources, or findings that require a business decision. Give the automation role only the actions its document needs.

An automation can fail partway through. Define retries carefully, inspect execution status, and make the operation safe to run again when practical. AWS Config remediation can use a prior compliance snapshot, so a resource that changed after that snapshot may still be selected for remediation. For disruptive changes, have the action recheck the current resource state immediately before changing it. Preserve the execution record and notify the resource owner.

### Defense in depth

Security controls should address different failure modes. A security group limits traffic associated with an elastic network interface. A network ACL filters traffic at a subnet boundary. AWS Network Firewall inspects and filters VPC traffic through managed firewall endpoints. AWS WAF filters web requests for supported services. AWS Shield addresses distributed denial of service protections. AWS Config evaluates configuration, while Security Hub CSPM correlates control findings. Layering controls reduces reliance on a single setting, but overlapping rules must be understood to avoid outages.

Sensitive data discovery is another layer. Amazon Macie can discover and report sensitive data in Amazon S3. Its findings help prioritize access review and protection work. Macie discovery does not itself fix public access or encrypt objects. Pair detection with access controls, encryption, response ownership, and an approved remediation path.

| Component | Primary purpose | Operational check |
|---|---|---|
| Organizations or Control Tower | Account structure and governance | New accounts inherit the correct baseline |
| AWS Config | Configuration recording and rule evaluation | Required resource types are recorded |
| Security Hub CSPM | Security standards and findings | Accounts and Regions are covered |
| Systems Manager Automation | Defined remediation procedure | Role scope, retries, and execution result |
| Amazon Macie | Sensitive data discovery in S3 | Findings have an owner and response path |

## How it works in practice

The provider creates a sandbox OU and onboards one nonproduction account. The baseline provisions the delegated Security Hub CSPM administrator, selects the organization's approved policy approach, enables the required Regions, and associates a baseline with the sandbox OU. It configures AWS Config recording for the resource types expected by enabled controls. The team checks both service configuration and actual findings before expanding to production accounts.

A Config rule identifies an S3 bucket that violates an encryption requirement. The first rollout uses manual remediation. The owner reviews the bucket's workload, validates client behavior, and applies the change through the standard deployment pipeline. The security team compares the next evaluation with CloudTrail and the deployment record. This proves that the rule detects the condition and that the planned change produces the intended result.

After repeated safe outcomes, the team enables automatic remediation for the narrow, well-understood case. The Systems Manager Automation document receives the bucket identifier, checks that the account and tags match the intended environment, applies the approved setting, and records the result. The automation role can modify the required S3 setting but cannot delete the bucket or alter unrelated policies. A retry limit and failure alert are configured. The team tests stale evaluation and API failure scenarios before enabling the action on a wider OU.

The account vending workflow applies security controls before application teams receive production access. It waits for the account to join the correct OU, confirms Config recording, confirms Security Hub CSPM association, and runs a compliance check. A failed prerequisite blocks the account's production readiness status. Exceptions require an owner, reason, and expiry review date, rather than a permanent untracked exclusion.

For a finding from Macie, the incident queue routes the bucket and object context to the data owner. The owner confirms whether the data is expected, checks bucket and identity access, and applies the organization's encryption and retention standards. Security automation can remediate a known public access setting, but it should not delete or move sensitive objects based only on a classifier result. The decision needs workload and retention context.

During a Region expansion, the team verifies service availability and account opt-in status, configures the selected Region, and confirms that the organization policy covers it. It then validates Config recorder status and finding aggregation. A green console in the home Region is insufficient proof that linked Regions and newly created accounts received the same controls. Use an account and Region matrix, then sample actual resource evaluations.

:::predict A new account lacks a baseline and Config compliance records. Does an empty aggregator view prove compliance?
No. Check enrollment, assignment, recording and rule deployment in the source account, then verify delivery.
:::
```oca-lab
{
  "id": "awsdop-37-branch-01",
  "type": "branch",
  "title": "Verify account onboarding",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A new account has no assigned baseline or Config data. What first?",
      "choices": [
        {
          "label": "Confirm enrollment and baseline assignment, then check recording and rules in that source account.",
          "verdict": "best",
          "outcome": "The onboarding gap is checked at its source.",
          "explain": "An aggregator reports data; it does not deploy controls.",
          "next": "second"
        },
        {
          "label": "Treat the empty aggregator view as proof of compliance.",
          "verdict": "avoid",
          "outcome": "An unobserved account has no compliance evidence.",
          "explain": "Missing data calls for source-side checks."
        }
      ]
    },
    "second": {
      "prompt": "The baseline is assigned and recording has started. What would demonstrate that aggregation is working?",
      "choices": [
        {
          "label": "Match a current rule evaluation in the account and Region to the corresponding aggregator entry.",
          "verdict": "best",
          "outcome": "The operator verifies the source and its reporting path.",
          "explain": "Matching a specific evaluation confirms that fresh evidence reaches the central view."
        },
        {
          "label": "Rely on the account name appearing in the organization.",
          "verdict": "avoid",
          "outcome": "Compliance reporting is still unverified.",
          "explain": "Membership does not demonstrate that a rule has run or that the result has been aggregated."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a security dashboard as the entire control plane.** Verify Config recording, organization assignments, and resource coverage separately.
- **Enabling auto-remediation before testing consequences.** Start manually, then automate narrow and reversible cases.
- **Ignoring stale compliance data.** Recheck the target before a potentially disruptive action.
- **Giving an automation broad administrator access.** Scope its role to the document's required API operations.
- **Mixing Security Hub management models.** Follow the migration path and do not assume legacy central configuration and declarative policies coexist.
- **Assuming Macie fixes detected data exposure.** Route findings to an owner and pair discovery with explicit access and protection controls.
:::

:::exam-lens Exam focus
- Select centralized account and Region controls for a multi-account organization.
- Distinguish Security Hub CSPM findings from AWS Config recording and evaluation.
- Choose manual or automatic remediation based on risk and predictability.
- Identify how Systems Manager Automation executes Config remediation.
- Combine network, configuration, and data discovery controls as defense in depth.
:::

## Summary

- Account baselines must configure controls, collect evidence, and route findings.
- Security Hub CSPM and AWS Config have related but distinct roles.
- New Security Hub organization deployments should consider declarative policies.
- Config remediation uses Systems Manager Automation documents.
- Stage remediation, constrain its role, and account for stale evaluations.
- Macie finds sensitive data; owners and other controls carry out protection.
