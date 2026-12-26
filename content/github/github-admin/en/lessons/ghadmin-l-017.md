---
id: ghadmin-l-017
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.1
lang: en
title: Set enterprise security policies with clear scope
summary: Translate a security requirement into enterprise and organization policy decisions while checking current
  configuration and preserving accountable exceptions.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/security-and-compliance/enterprise-policies
  title: Enterprise policies
  checked: '2026-12-13'
  expect:
  - single point of management for all the organizations
  - By default, no enterprise policies are enforced
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/enforcing-policies/enforcing-policies-for-your-enterprise/enforcing-policies-for-security-settings-in-your-enterprise
  title: Enforcing policies for security settings in your enterprise
  checked: '2026-12-13'
  expect:
  - allow policies to be set in each organization
  - View your organizations' current configurations
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/enforcing-policies/enforcing-policies-for-your-enterprise/enforcing-policies-for-code-security-and-analysis-for-your-enterprise
  title: Enforcing policies for code security and analysis for your enterprise
  checked: '2026-12-13'
  expect:
  - policies for the use of GitHub Secret Protection
  - organization owners and security managers can always enable security features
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
A healthcare software company has six GitHub organizations. A new audit finding says repository administrators can disable certain security features in some organizations, while teams in another organization need a documented exception during a migration. The enterprise owner must set a consistent baseline without interrupting approved work or confusing policy availability with feature activation.
:::

## What you need to know

### Enterprise policy is a control over organization choices

Enterprise policies provide a central place to manage settings across organizations owned by an enterprise. For a policy, the enterprise owner may leave it unenforced so organization owners can make their own setting, or choose an available enforced value for the organizations in scope. This is a governance choice about who controls a setting and what values are permitted. It is not necessarily the same as turning on a product feature everywhere.

By default, enterprise policies are not enforced. That default matters during rollout. An organization may already have a setting that looks like the enterprise requirement, but an unenforced policy does not guarantee that the value will remain stable. Conversely, an enforced policy can restrict later organization-level changes. Before enforcing a policy, inspect the current configurations of the organizations so you understand which teams may experience a change.

### Define the control objective before selecting a setting

Translate the audit finding into a requirement that can be tested. For example, “repository administrators must not disable secret scanning” is more precise than “make security stronger.” Identify which repositories and organizations are in scope, which roles are affected, and who can approve an exception. Then locate the enterprise policy that governs the relevant security setting. Keep separate controls separate: a policy that governs whether repository administrators can toggle a feature is not a substitute for configuring the feature, validating alerts, or assigning response ownership.

Some security-feature policies include role-specific boundaries. GitHub’s documentation explains that a policy controlling repository administrators may not restrict organization owners or security managers from enabling security features. Your control design should reflect the roles that retain authority. Do not promise auditors that a dropdown blocks every possible change if the documented policy applies only to repository administrators.

### An allowed feature may still need local activation

A useful distinction is policy availability versus feature state. Allowing an organization to use a feature makes it available under the policy model; the organization administrator may still need to enable it. Some features also depend on prerequisites. For example, code scanning cannot run where GitHub Actions is unavailable, even if an Advanced Security policy permits the relevant product. A policy map should therefore record the setting, affected role, scope, prerequisites, and verification evidence.

Exceptions need a bounded design. If one organization has a migration requirement, use the policy’s supported targeting or selection options where available. Record the affected repositories, business owner, reason, compensating control, expiration or review date, and approver. Recheck the exception after migration. An indefinite exception hidden in a broad enterprise policy weakens the baseline and makes later audits difficult.

| Control choice | Organization owner behavior | Appropriate use |
|---|---|---|
| Do not enforce | Organization owners can configure the policy locally | Requirements intentionally delegated to organizations |
| Enforce a value | Organizations in scope follow the selected enterprise value | A mandatory baseline with no local choice for that policy |
| Allow selected organizations | Availability can be limited to chosen organizations when the policy supports it | Staged rollout or approved scope variation |
| Allow feature use | The feature can be enabled, subject to prerequisites and local activation | Policy permission where activation remains a separate step |

### Review change impact and prove the outcome

Enterprise policy work should have an inventory, a proposed state, and a verification plan. Start by reviewing available policies and current organization configurations. Test a policy change in a representative organization where practical. Note affected roles and existing settings. Communicate any change that can prevent repository administrators from controlling a feature, and coordinate with organization owners before the enforcement window.

After the policy is applied, verify the displayed policy value and representative organization behavior. If the requirement concerns actual feature operation, verify enablement and the expected signal separately. Preserve the request, approval, scope, before-and-after configuration, and validation result. The audit trail should distinguish “policy enforced” from “feature enabled” and from “alerts are being triaged.” These are related states, but each requires different evidence.

## How it works in practice

The security team defines a requirement: repository administrators must not turn off Dependabot alerts across production organizations. A research group has a temporary pilot organization where its security manager needs to control rollout. The enterprise owner first lists the organizations, their owners, and the policy’s documented role boundaries. The owner asks the security team to confirm that the requirement is about repository administrator changes, not a claim that organization owners lose all authority.

The owner opens enterprise settings and reviews policies, starting with repository management as the general enterprise-policy guidance recommends. For security features, the owner navigates to Policies, selects Advanced Security, and reads the relevant policy descriptions. Before changing the setting, they inspect current configurations for all organizations. The review finds that two organizations have alerts enabled, one has them disabled, and the pilot’s security manager is coordinating activation.

The owner records the baseline in a change request. It includes the policy value, affected organizations, role behavior, planned enforcement time, pilot scope, and verification checks. Because the pilot exception must be controlled, the owner chooses a supported scope that preserves the required baseline for production organizations while allowing the approved organization-specific approach if the policy permits it. The exception record names the security manager, limits the repositories, and sets a review date.

During the change window, the enterprise owner applies the policy from the enterprise Advanced Security policy page. The owner communicates the effect to organization owners. They do not assume that policy enforcement has enabled alerts in every repository. Organization administrators confirm activation in the pilot and verify the feature is present where expected. Production owners validate representative repositories against the requirement. If a repository’s behavior differs, the team checks its organization scope, role, applicable policy, product availability, and prerequisites before declaring a platform defect.

The change record captures four distinct checks:

```text
Policy: repository administrators cannot disable Dependabot alerts
Scope: production organizations; pilot exception has named owner and review date
Feature state: sampled repositories checked after the policy change
Evidence: enterprise policy view, organization configuration, validation ticket
```

The audit team receives the policy evidence and the feature verification evidence as separate artifacts. At the exception review date, the owner checks whether the migration ended. If it did, the exception is removed and the production baseline is revalidated. If it did not, the exception requires fresh approval and updated compensating controls. This avoids turning a temporary operational need into a permanent gap.

A policy change can have side effects beyond the original request. The owner checks whether a policy value removes a local option, whether a product needs separate enablement, and whether another policy or prerequisite affects behavior. They avoid applying a broad setting to every organization before understanding those effects. They also avoid relying on a screenshot alone: the record includes date, scope, change request, and the account that performed the change.

This method is useful beyond one security control. The same sequence applies to base permissions, repository creation, Actions, and other enterprise policies: define the requirement, inspect current configuration, identify scope and authority, select enforcement behavior, make the change, then prove the intended result. The interface and policy options differ by setting, so administrators must use the matching feature documentation rather than assume every policy has identical choices.

### Evidence review: a policy change with mixed organization settings

An enterprise security owner is asked to require a security feature across four organizations. The current configuration view shows that two organizations already use the feature, one permits local administrators to enable it, and one has a local configuration that differs from the requested enterprise baseline. The request asks for consistent protection, but the owner must understand how the policy will interact with current state before changing it.

One explanation is that the enterprise policy can establish a common boundary while leaving already enabled repository features active. Another is that the policy change may constrain future organization choices without enabling the feature everywhere. A third is that some organization settings need separate review because the enterprise policy allows local configuration. The evidence does not support a claim that applying a policy alone will remediate alerts or create complete repository coverage.

The enterprise owner inventories current configurations, confirms the relevant policy behavior in the cited documentation, and consults each organization owner about exceptions and rollout timing. The change proposal states which decisions are controlled centrally, which remain local, and how existing enabled features are treated. After approval, the owner applies the policy and revisits the organization configuration view. Repository level enablement and alert state are then checked with the responsible security managers. A small pilot can expose an unexpected interaction before all organizations are affected.

If the organization with a differing local setting cannot meet the baseline immediately, the owner records the reason, accountable owner, and review date. The exception stays visible and bounded. The policy report should distinguish “policy applied,” “feature enabled,” and “finding remediated.” Those are separate outcomes. Security operations can then measure actual coverage rather than counting a policy toggle as completed protection.

:::predict ghadmin-l-017-predict After the enterprise policy is applied, which evidence is needed before reporting that all four organizations have the feature active?
Recheck each organization’s current configuration and repository level enablement with its responsible owner. The policy establishes governance scope, but it does not prove that every repository has the feature enabled or that existing findings are remediated.
:::

```oca-lab
{
  "id": "github-admin-017-security-policy-scope",
  "type": "branch",
  "title": "Apply an enterprise security policy with verified scope",
  "prompt": "Use the organization configuration evidence to choose a policy rollout and verify the resulting coverage.",
  "start": "inventory",
  "nodes": {
    "inventory": {
      "prompt": "Four organizations have mixed security feature settings. Two already use it, one permits local enablement, and one differs from the requested baseline. What should the enterprise owner do first?",
      "choices": [
        {
          "label": "Apply the policy immediately and report that all repositories are protected because the enterprise setting is enabled.",
          "verdict": "avoid",
          "outcome": "Governance is confused with repository coverage",
          "explain": "Applying a policy does not prove feature activation in every repository or remediation of alerts. The current view already shows differing local states."
        },
        {
          "label": "Review the current configurations with organization owners and document the intended central policy, local choices, and exceptions before applying it.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Policy scope and current state are understood",
          "explain": "The evidence shows mixed configurations. The owner needs to understand existing state and documented policy behavior before concluding what the enterprise setting will enforce."
        }
      ]
    },
    "verify": {
      "prompt": "The policy is approved and applied. What evidence supports a defensible coverage report?",
      "choices": [
        {
          "label": "Use the enterprise policy change record as the only evidence and close the rollout task.",
          "verdict": "avoid",
          "outcome": "Repository state remains unverified",
          "explain": "The policy record proves a governance change, not the state of each organization or repository. The configuration view and owner checks remain necessary."
        },
        {
          "label": "Check each organization’s current configuration and repository enablement, record exceptions, and assign owners to any uncovered repositories.",
          "verdict": "best",
          "outcome": "Policy and operational coverage are reported separately",
          "explain": "The report must confirm actual enablement and identify ownership gaps. Policy status alone cannot establish repository coverage or alert remediation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the enterprise default is enforced.** Review the actual policy state because enterprise policies are unenforced by default.
- **Treating a permitted feature as an enabled feature.** Verify activation and prerequisites separately.
- **Overstating which roles are blocked.** Read the role-specific limits of the selected policy and document retained authority.
- **Changing policy before reviewing organization settings.** Inspect current configurations and plan communication before enforcement.
- **Leaving exceptions without an owner or review date.** Bound the exception and remove or reapprove it at review.
:::

:::exam-lens Exam focus
- Distinguish an unenforced policy from an enterprise-enforced value.
- Determine whether a policy governs availability, configuration authority, or actual feature state.
- Identify the role and organization scope affected by a policy.
- Use current configuration review and post-change validation to manage impact.
:::

## Summary

- Enterprise policies centralize control across organizations owned by the enterprise.
- Unenforced policies leave organization owners room to configure local settings.
- A policy that permits security functionality may not activate it or satisfy prerequisites.
- Role boundaries and supported organization targeting matter when planning exceptions.
- Verify policy state, feature state, and operational response as separate outcomes.
