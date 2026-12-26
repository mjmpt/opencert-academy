---
id: awsscs-l-037
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: en
title: Deploying account baselines with StackSets
summary: Use organization-aware StackSets to deploy approved security baselines consistently
  as accounts join and change organizational units.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-orgs-associate-stackset-with-org.html
  title: Create CloudFormation StackSets with service-managed permissions
  checked: '2026-12-13'
  expect:
  - StackSet can target your entire organization
  - StackSet can target your entire organization
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: StackSets concepts
  checked: '2026-12-13'
  expect:
  - With service-managed permissions, you can deploy stack instances to accounts managed
    by AWS Organizations
  - automatic deployments to accounts that you add to your organization in the future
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
A healthcare software company has separate production, development, and security accounts in AWS Organizations. Auditors find that some accounts lack a standard configuration recorder and incident contact parameter. The platform team needs to deploy an approved baseline to existing member accounts and ensure newly created accounts receive it without relying on an engineer to remember a checklist.
:::

## What you need to know

### The StackSet model

AWS CloudFormation StackSets extend stacks across accounts and Regions. A StackSet contains a template and deployment settings. Each stack instance represents that StackSet deployed to a target account and Region. This model is useful when the same baseline must be managed centrally while application teams retain control of their own stacks.

For accounts in AWS Organizations, service-managed permissions let CloudFormation create and use the required service roles. Trusted access between CloudFormation StackSets and Organizations is required. The organization must have all features enabled; consolidated billing alone is insufficient. A management account administrator activates trusted access. Once enabled, the management account and registered delegated administrators can create and manage service-managed StackSets.

Service-managed permission scope is organization-bound. A StackSet can target the organization or selected organizational units (OUs), and a parent OU target includes child OUs. Account filters can refine targets. The management account itself is not a deployment target for service-managed StackSets, even if it is in the organization. Accounts outside the organization cannot be targeted. This boundary helps make the organization structure part of the rollout design.

### Choosing a deployment target

Use an OU when membership represents a stable policy boundary, such as production accounts. A broad organization target is appropriate for a genuinely universal baseline, but it can also make exceptions harder to manage. If a security resource should not appear in a sandbox OU, target the appropriate OUs instead of relying on operators to exclude accounts after deployment.

Automatic deployment can add StackSet instances when accounts join a targeted organization or OU. It can also handle accounts moved between OUs, subject to the StackSet automatic deployment settings. Treat this as lifecycle automation, not a substitute for testing the template or defining safe removal behavior. Deleting a stack instance can delete resources managed by the stack. Review retain and deletion policies, and stage target changes where a baseline owns persistent resources.

Delegated administration separates routine StackSet operations from the management account. It is not a narrow OU-scoped privilege: AWS documents that delegated administrators can deploy to any account in the organization, and the management account cannot restrict them to particular OUs or StackSet operations. Grant delegation only to a tightly controlled platform account and govern its operators with IAM permissions, reviews, and monitoring.

### Baseline contents and ownership

A baseline should contain resources with clear central ownership. Examples include standard IAM roles for security operations, configuration collection, and organization-wide logging destinations. Avoid putting application-specific resources into the same StackSet merely because deployment is convenient. Shared lifecycle ownership makes failures and removals harder to reason about.

StackSets with service-managed permissions have documented template constraints. They do not support nested stacks or templates containing macros or transforms. Check those constraints before adopting an existing template. Where a template needs unsupported features, simplify or split it, or use a different deployment model whose operational tradeoffs are understood.

## How it works in practice

The company first classifies accounts into OUs and approves a baseline template in source control. The security team tests it in a nonproduction OU. An administrator in the Organizations management account activates trusted access through CloudFormation StackSets. The platform team then creates a StackSet with service-managed permissions, selects only the production and development OUs, and chooses the Regions where the baseline is required.

For example, the template may create an IAM role used by the central security account. The trust policy must identify the approved central principal and constrain the role's permissions to the intended read or response tasks. Template review checks both resource configuration and the deployment target. An incorrect trust policy replicated to every account is a fleet-wide exposure, so the change process treats template review and rollout review as separate controls.

Before approving the first rollout, define an ownership boundary for each resource. StackSets tracks resources through stack instances, so direct edits to centrally owned resources can be overwritten or create drift that the next update must resolve. Tell account teams which resources are centrally managed and provide a request path for changes. For emergency edits, capture the reason, then reconcile the template and stack instance deliberately. This operating agreement reduces surprise during incident response and makes later audits easier.

A safe rollout proceeds in stages:

1. Validate the template syntax and security design, including IAM policy scope and resource deletion behavior.
2. Deploy to a dedicated test OU and inspect stack instance status in each target Region.
3. Confirm the resulting resources and expected central access using a test role session.
4. Expand to a limited production OU, monitor failures, then add further OUs after the operations team accepts the result.
5. Enable automatic deployment only after deciding what happens when accounts enter or leave the targeted OU.

If an instance fails, do not immediately broaden permissions or retry against the whole organization. Identify whether the cause is a template error, a Region choice, an account constraint, or an account-level conflict. Resolve the cause in the template or deployment plan, then retry a limited target. Keep the StackSet operation record with the change request so responders can identify the exact template version and affected account-Region pairs.

| Deployment approach | Permission setup | Target boundary | Account lifecycle |
|---|---|---|---|
| Service-managed StackSet | Trusted access and AWS-managed roles | Organization OUs or accounts within the organization | Can automatically deploy to eligible new accounts |
| Self-managed StackSet | Team creates administration and execution roles | Accounts where the roles and trust are configured | Team maintains role setup and target selection |
| Per-account manual stack | Local credentials and permissions | Individually selected account | New accounts require separate action |

:::predict Several existing member accounts lack the approved configuration recorder and incident contact parameter. What deployment approach addresses both current and future accounts?
Use a StackSet targeted to the approved organizational units for existing members and configure automatic deployment for new accounts, then verify instance status and resource presence.
:::

```oca-lab
{
  "id": "awsscs-037-stackset-branch",
  "type": "branch",
  "title": "Deploy the account baseline",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Existing production accounts lack the approved recorder. Which StackSets target should the platform team review before deployment?",
      "choices": [
        {
          "label": "Target the approved production organizational units and validate account coverage.",
          "verdict": "best",
          "outcome": "The baseline is scoped to intended workload accounts.",
          "explain": "OU targeting makes the deployment population explicit.",
          "next": "newaccounts"
        },
        {
          "label": "Target every organization unit without checking exclusions.",
          "verdict": "avoid",
          "outcome": "Resources may be deployed into unintended accounts.",
          "explain": "Confirm management and specialized account treatment before broad targeting."
        }
      ]
    },
    "newaccounts": {
      "prompt": "The current member accounts show the baseline. How should the team cover future accounts?",
      "choices": [
        {
          "label": "Enable supported automatic deployment and verify new StackSet instances.",
          "verdict": "best",
          "outcome": "New in-scope accounts receive the approved baseline workflow.",
          "explain": "Automatic deployment addresses account creation after initial rollout."
        },
        {
          "label": "Rely on account owners to remember the manual checklist.",
          "verdict": "avoid",
          "outcome": "Coverage depends on an informal step.",
          "explain": "A repeatable deployment process provides stronger evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Targeting the whole organization by habit.** First identify which OUs should own the resource and whether the management account is intentionally excluded.
- **Assuming delegated administrators are OU-limited.** AWS grants them broad organization deployment capability; secure the delegated account accordingly.
- **Forgetting trusted access prerequisites.** Verify Organizations all-features mode and activate access from an authorized management account administrator.
- **Treating automatic deployment as harmless.** Account moves and removals can change stack instances. Define resource retention and deletion behavior before enabling it.
- **Reusing unsupported template features.** Service-managed StackSets do not support nested stacks, macros, or transforms. Test the actual template path early.
- **Mixing central and application ownership.** Keep baseline resources separable so a StackSet update does not accidentally govern workloads owned by another team.
:::

:::exam-lens Exam focus
- Select service-managed permissions when centrally deploying to accounts managed by AWS Organizations.
- Distinguish organization and OU targeting from cross-organization deployment.
- Recognize trusted access and delegated administrator scope.
- Account for automatic deployment when accounts are added to or moved within targeted OUs.
- Identify template feature constraints before choosing StackSets.
:::

## Summary

- StackSets create and manage stack instances across accounts and Regions from a central definition.
- Service-managed permissions rely on trusted access with AWS Organizations.
- OU targeting can express security boundaries, while delegated administrators retain broad organization deployment scope.
- Automatic deployment supports new accounts but requires deliberate lifecycle and deletion planning.
- Test templates and rollout scope separately before expanding a baseline.
