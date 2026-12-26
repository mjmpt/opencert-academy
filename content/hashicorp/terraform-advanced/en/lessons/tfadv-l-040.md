---
id: tfadv-l-040
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-6d
lang: en
title: Enforce infrastructure policy with HCP Terraform
summary: Compare policy frameworks, enforcement levels, and scope when governing workspace runs.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement
  title: Policy enforcement overview
  checked: '2026-12-13'
  expect:
  - Policies are rules that let you validate that Terraform plans comply with security rules and best practices.
  - Sentinel and OPA policy sets only support workspaces.
- url: https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/define-policies/custom-sentinel
  title: Define Sentinel policies in HCP Terraform
  checked: '2026-12-13'
  expect:
  - create and manage custom policies using Sentinel policy language
  - validate that all EC2 instances
- url: https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement/define-policies/opa
  title: Define Open Policy Agent policies for HCP Terraform
  checked: '2026-12-13'
  expect:
  - Open Policy Agent
  - Rego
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
A finance company has many HCP Terraform workspaces managed by separate application teams. A recent review found production resources being created outside approved regions. The platform group needs a policy check during runs, a clear exception path for an urgent migration, and visibility into which workspaces receive each rule.
:::

## What you need to know

### What policy enforcement evaluates

HCP Terraform policy enforcement checks proposed Terraform changes against rules during a run. Policies can validate security requirements and operating standards before infrastructure changes are applied. A rule might inspect planned regions, resource settings, or other data available to its framework. Policy is therefore a governance layer over plans. It does not replace configuration validation, provider permissions, code review, or cloud-side controls.

Policy enforcement supports multiple frameworks. Terraform policy is an HCL-based framework. Sentinel is HashiCorp's policy-as-code language. Open Policy Agent (OPA) policies use Rego. The framework affects how policies are authored, tested, and packaged, so an organization should choose based on its team skills and existing policy investment. Each policy set contains policies from one framework, although a workspace or Stack can receive multiple policy sets using different frameworks.

There is an important scope detail: Terraform policy can be used with workspaces and Stacks, while Sentinel and OPA policy sets support workspaces. Terraform policy requires Terraform v1.17 or later according to the current HCP Terraform documentation. An organization maintaining configurations at Terraform 1.6 must check this version boundary before planning to adopt Terraform policy. It should not infer support merely because the policy configuration is visible in an organization account.

### Enforcement and exceptions

Policies can be set to different enforcement levels. A mandatory policy can prevent a run from proceeding when it fails. A soft-mandatory policy allows an authorized user to override a failure, typically with a reason. Advisory policy results inform the team but do not block the run. The available modes and controls depend on the chosen framework and HCP Terraform configuration. Administrators should verify current account behavior in the policy-set documentation before relying on an exception path.

Enforcement mode is a risk decision. A rule for legal data residency may need a blocking result, while a new naming convention may begin as advisory to measure existing violations. A soft override is not the same as a pass. It creates a governance event that should be reviewed and retained. An emergency exception should record the reason, approver, affected workspace, and follow-up remediation in the organization's change process.

### Policy sets and targeting

A policy set groups policy files and associates them with target workspaces or broader scopes. HCP Terraform checks applicable policy sets during runs. Policy sets may be managed from a VCS repository, which supports review and change history, or through other documented management mechanisms. A VCS workflow lets policy authors use pull requests and testing before a policy change reaches an organization.

Scope is as important as policy logic. An organization-wide policy is suitable for a standard that truly applies everywhere. A project or workspace target is better when requirements differ by environment or ownership. Broad targeting can unexpectedly block unrelated teams. Narrow targeting can leave a workspace ungoverned. Maintain an inventory of workspace targets and test policy behavior against representative plans before raising enforcement.

Policies evaluate a plan, so their inputs and semantics matter. A resource may have computed values that are unknown until apply. A policy must handle unknown data deliberately rather than treating missing values as safe. Explain violation messages in terms of actionable resource addresses and expected changes. A cryptic denial leads operators to seek bypasses instead of correcting the configuration.

## How it works in practice

The finance platform team chooses a rule requiring production workloads to use approved regions. It starts with a VCS repository that contains the policy source, tests, and a short ownership note. A reviewer verifies the intended production workspace set. The team initially assigns the policy an advisory level to observe current violations and refine the rule against actual plan data.

The run workflow then looks like this:

```text
configuration change submitted
        |
HCP Terraform creates a plan
        |
applicable policy sets evaluate the plan
        |
policy results appear with the run
        |
mandatory failure blocks, or an allowed override is recorded
```

During the observation period, the platform team reviews policy results and confirms the region attribute is available in the policy input for the resource types in scope. It fixes false positives and tests edge cases, including modules, computed values, and resources that are not being created. Once the rule reliably distinguishes approved from disallowed regions, owners approve a change to stronger enforcement.

Before enabling mandatory enforcement, the team tests a compliant plan and a deliberately non-compliant plan in a safe workspace. It checks that the failure identifies the offending resource and explains the correction. It then applies the policy set to the intended projects or workspaces and monitors early runs. When a migration requires a temporary exception, an authorized person records the business reason and a deadline. The security team tracks the follow-up change rather than treating the override as closure.

If the organization has existing Rego policies used elsewhere, OPA may reduce duplicated policy authoring, but the team must account for its workspace-only policy-set scope in HCP Terraform. A new deployment modeled as a Stack cannot assume those Sentinel or OPA policy sets apply. For Stacks, use the supported Terraform policy framework if its version and requirements fit. Verify supported features and enforcement modes in current vendor documentation because these evolve independently of Terraform configuration syntax.

## Comparison

| Framework | Policy language | HCP Terraform scope noted in current docs | Useful decision point |
|---|---|---|---|
| Terraform policy | HCL | Workspaces and Stacks | Prefer when the native framework and Terraform version meet requirements |
| Sentinel | Sentinel | Workspaces | Use existing Sentinel policy investment for workspace runs |
| OPA | Rego | Workspaces | Reuse Rego expertise while accounting for workspace scope |

| Enforcement choice | Run effect | Appropriate starting point |
|---|---|---|
| Advisory | Reports a result without blocking | Measure or refine a new standard |
| Soft-mandatory | Can be overridden through authorized process | Standard with a documented exception path |
| Mandatory | Failure blocks the run | Requirement that must not be bypassed in ordinary workflow |

Framework availability and mode details are product features. Check the relevant documentation for the specific workspace or Stack configuration.

### Observe before enforcing a regional rule

The finance team introduces a policy for production region selection. Its first advisory runs show three violations. One resource is intentionally in an approved recovery region, one belongs to a non-production workspace that was targeted by mistake, and one is genuinely outside the approved list. These results create competing explanations for the apparent violation count: the rule may be wrong, or its target scope may be too broad. The team checks each run's workspace, resource address, and planned region against the policy's intended production boundary. That evidence confirms both a targeting error and a real configuration issue.

The policy owner narrows the target set and updates the documented approved-region rule to account for the explicitly authorized recovery region. They rerun representative compliant and non-compliant plans in a safe workspace. The expected result is an advisory pass for the compliant case and a clear failure for the disallowed region. Only after owners review the results does the organization decide whether stronger enforcement is appropriate. The exception workflow names the approver, reason, affected workspace, and remediation deadline; an override does not erase the policy result. The team checks whether every target workspace uses a supported policy framework and whether the intended plan data is available. It keeps Sentinel and OPA scope assumptions separate from Terraform policy support for Stacks. The final inventory records policy set, framework, target, enforcement mode, owner, and review date so that a later workspace move does not silently remove governance.

:::predict Advisory policy results show one disallowed production region and two findings from an out-of-scope non-production workspace and an approved recovery region. What should the policy owner do before enabling blocking enforcement?
Correct the target scope and the documented exception for the approved recovery region, then rerun representative compliant and deliberately non-compliant plans. The genuine disallowed production resource remains a violation to remediate. Review clear results with workspace owners before raising enforcement, and preserve an authorized exception path for urgent changes.
:::

:::warning Common pitfalls
- Assuming a successful plan means policy passed. Read the policy results attached to the run and understand which sets were evaluated.
- Attaching a Sentinel or OPA policy set to a Stack and assuming workspace behavior carries over. Confirm framework support for the target object type.
- Enabling a blocking rule before observing existing plans. Test representative plans and communicate the remediation path first.
- Treating soft-mandatory overrides as policy success. Track the reason and follow-up as an exception requiring review.
- Writing a policy that treats unknown planned values as compliant. Handle computed or unavailable attributes explicitly.
- Targeting every workspace without validating scope. Keep an inventory and test that intended teams are included while unrelated workspaces remain unaffected.
:::

:::exam-lens Exam focus
- Describe where policy checks fit in the HCP Terraform run lifecycle.
- Distinguish Terraform policy, Sentinel, and OPA by language and supported scope.
- Select enforcement strength based on whether violations should block, permit an override, or only report.
- Explain why policy sets need deliberate workspace or project targeting.
- Recognize version and plan-data constraints before adopting a framework.
:::

## Summary

- HCP Terraform policies evaluate plans against governance rules during runs.
- Terraform policy supports workspaces and Stacks; Sentinel and OPA policy sets support workspaces.
- Policy framework choice determines authoring language and scope.
- Advisory, override-capable, and blocking enforcement carry different operational effects.
- Test representative plans and target policy sets deliberately before making them mandatory.
