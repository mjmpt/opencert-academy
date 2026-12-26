---
{
  "id": "tf-l-8b",
  "exam": "terraform-004",
  "exam_version": "Terraform 1.12",
  "objective_ids": [
    "tf-8b"
  ],
  "lang": "en",
  "title": "Collaborate and govern with HCP Terraform",
  "summary": "Organizations, projects, and workspaces serve different collaboration scopes. Teams and scoped permissions support least-privilege access. Run approval and policy enforcement are separate controls. Advisory policy results report findings; mandatory failures can block runs. Test policies and assign them only to the intended workspace scope.",
  "origin": "ai-draft",
  "sources": [
    {
      "url": "https://developer.hashicorp.com/terraform/cloud-docs/users-teams-organizations/permissions",
      "title": "Permission model in HCP Terraform",
      "checked": "2026-12-12",
      "expect": [
        "Permission model in HCP Terraform"
      ]
    },
    {
      "url": "https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement",
      "title": "Policy enforcement overview",
      "checked": "2026-12-12",
      "expect": [
        "Policy enforcement overview"
      ]
    }
  ],
  "review": {
    "expert": {
      "by": "",
      "date": ""
    },
    "second": {
      "by": "",
      "date": ""
    }
  },
  "status": "draft"
}
---
:::brief Scenario
A security review finds that every engineer has broad access to production workspaces, and an untagged public endpoint was proposed in a recent plan. The platform team must narrow access, apply a consistent policy, and preserve a workable approval path for routine development.
:::

## What you need to know


### HCP Terraform organizes shared ownership

Organizations provide a shared administrative boundary for users, teams, projects, workspaces, and policy configuration. Projects group related workspaces and support organization at a useful intermediate level. Workspaces connect a configuration and variables to state and runs. These are related but distinct scopes. Permissions and governance may be configured at different levels, so identify where a rule is defined and where it applies before making a change. A workspace is not a substitute for an organization-wide access model.

### Use teams and scoped permissions

HCP Terraform’s permission model supports assigning access through teams and scopes such as organizations, projects, and workspaces. A team can be given the capabilities needed for its work without granting all users broad administrative rights. Apply least privilege: developers may need to queue plans, reviewers may need to approve runs, and administrators may manage organization settings. Exact available roles depend on the platform plan and configuration, so consult the current permission model rather than relying on informal role names. Review inheritance and explicit workspace permissions to avoid unintended access.

### Separate run approval from authoring access

Collaboration involves more than allowing someone to edit Terraform files. A version-controlled change can be reviewed in a pull request, then its plan can be reviewed in HCP Terraform before apply. Run permissions and workspace settings control who can initiate or approve actions. For sensitive production scopes, separate duties where the organization’s policy requires it. This creates a traceable path from source change through plan and apply. It also avoids giving every contributor permission to change organization-wide controls.

### Use policies to evaluate planned infrastructure

HCP Terraform policy enforcement validates plans against organizational rules. Sentinel and Open Policy Agent are policy options supported by HCP Terraform. Policies can be configured with different enforcement strengths, including advisory behavior and hard-mandatory behavior. Advisory results inform reviewers but do not block a run. Mandatory failures can stop a run, while override behavior depends on permissions and policy configuration. Policy runs evaluate planned changes; they do not continuously inspect every resource after apply. Runtime monitoring and cloud controls remain relevant for detecting later drift.

### Apply rules at the right scope

A reusable policy set can provide consistent checks across selected workspaces, while workspace-specific settings can tailor behavior. Put a rule at the broadest scope that matches the actual requirement, then test it against representative plans. A policy that is too narrow leaves gaps. A policy that is too broad can block legitimate work or slow teams with noisy findings. Use clear failure messages that explain the required correction. For the untagged public endpoint, a rule should evaluate the planned resource attributes and state the required tags or network restriction.

### Know how policy checks affect a run

A remote run can include policy checks after planning. If a policy is advisory, the result is visible to reviewers and the run can continue under the configured process. A hard-mandatory failure blocks apply unless a permitted override path is available and used. Do not assume that every failed policy has the same effect. Inspect the policy set, enforcement level, result, and override permissions. The exam distinction is between a policy that reports a concern and an enforcement mode that prevents the run from applying.

### Keep credentials and sensitive variables controlled

HCP Terraform collaboration includes management of variables and credentials used by remote runs. Sensitive workspace variables should be marked and handled through protected platform settings. Limit who can manage them, and avoid exposing values in logs or source control. Provider credentials should use the supported secure integration for the deployment context. An organization-wide variable set can reduce duplication, but its scope should be deliberate because it may affect multiple workspaces. Governance is both the decision to permit a run and the safe provision of the credentials that run requires.

### Maintain a usable governance loop

Governance works when teams can understand what a rule requires and how to resolve a failure. Start by documenting the production risk, encode an appropriately scoped policy, test it with a known compliant plan and a known violating plan, then enable enforcement. Give teams a path to request review or an authorized override when a genuine exception exists. Review audit records after rollout and remove broad permissions that are no longer needed. On the exam, distinguish organization, project, and workspace scope, permission assignments, run approvals, and policy enforcement behavior.

## How it works in practice

The security team creates a policy set that checks planned production resources for required ownership tags and blocks a prohibited public network rule. A platform team tests the set, assigns it to production workspaces, and grants developers only the permissions needed to plan and submit changes.

1. Create a policy set containing the required Sentinel or OPA policy.
2. Test it against a compliant plan and a deliberately non-compliant test plan.
3. Assign the policy set to the intended production workspaces.
4. Set the enforcement level required by the security rule.
5. Review policy results in each run before apply.

Separate the permission to edit configuration from the permission to approve or apply a run. A contributor may need to propose a change without receiving authority to execute it. Teams and scoped permissions should match the workspace ownership boundary; broad organization access makes it harder to limit the impact of a compromised account. Review the effective scope, including inherited team permissions.

## Comparison

| Control | Question answered | Typical effect |
|---|---|---|
| Team permissions | Who may perform an action? | Allows or limits access at a scope |
| Run approval | May this planned run proceed? | Pauses or authorizes a run |
| Advisory policy | Does the plan violate a rule? | Reports a finding without blocking |
| Hard-mandatory policy | May this plan apply under the rule? | Blocks on failure unless an allowed override applies |

### Worked diagnostic: separate policy evaluation from human approval

A production run is blocked because a mandatory policy rejects a public network rule. The contributor can edit configuration but cannot approve runs. These are separate controls: changing team permissions would not make the plan compliant, and changing the policy assignment could broaden risk. Preserve the policy result and affected resource address, then compare the rule with the approved security requirement. Correct the configuration or request a narrowly reviewed exception if the policy supports one. Test the change against compliant and intentionally non-compliant plans in the intended scope before broadening enforcement. Keep run approval with the authorized reviewer and confirm that the policy set applies to the target workspace.

:::predict A production plan is blocked by a mandatory policy on a proposed public network rule. The author can edit code but lacks apply approval. Should the team grant broader permissions to clear the run?
No. Permission to approve and policy compliance are separate. Review the rejected resource against the security requirement, correct the configuration or follow the approved exception process, and keep approval with the authorized reviewer. Confirm the policy assignment is scoped to the intended workspace.
:::

:::warning Common pitfalls
- Giving organization-level admin access to solve a workspace-level task. Scope permissions narrowly.
- Assuming source review replaces plan review. Review the actual plan and run context.
- Treating advisory and hard-mandatory policies as equivalent. Check enforcement behavior.
- Deploying a policy without testing valid and invalid plans. Test before broad assignment.
- Assuming policy checks replace runtime security monitoring. They evaluate planned changes.
:::

:::exam-lens Exam focus
- Distinguish organization, project, and workspace scopes.
- Explain how teams and permissions govern actions.
- Compare advisory and mandatory policy enforcement.
- Describe how policy results affect a remote run and apply.
:::

## Summary

- Organizations, projects, and workspaces provide different governance scopes.
- Teams and scoped permissions control who can act on shared workspaces.
- Run approval and policy evaluation are separate controls.
- Advisory policies report results while mandatory enforcement can block a run.
- Test policy outcomes and assign them only to the intended scope.
