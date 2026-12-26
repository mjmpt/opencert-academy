---
id: sap-l-2.1
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.1]
lang: en
title: "Design identity security architectures: principals, federation and least privilege"
summary: "People federate, workloads assume roles, keys are exceptions. Temporary credentials expire and limit leak damage. Permission sets map jobs to accounts centrally. Boundaries stop delegated administrators from minting excess rights. Unused access found by Access Analyzer should be removed, not filed."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS)"
    checked: 2026-12-10
    expect: ["security best practices in iam", "least privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
    title: "IAM roles (AWS)"
    checked: 2026-12-10
    expect: ["iam roles"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
    title: "AWS multi-factor authentication in IAM (AWS)"
    checked: 2026-12-10
    expect: ["multi-factor authentication"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center (AWS)"
    checked: 2026-12-10
    expect: ["iam identity center"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_access-keys.html
    title: "Access keys for IAM users (AWS)"
    checked: 2026-12-10
    expect: ["access keys"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A company with 300 staff and 20 AWS accounts still uses one shared administrator access key per project, stored in a wiki. Former contractors retain working keys months after leaving, and a developer who can create roles can grant a role full administrator rights. Leadership requires single sign in for people, short lived credentials for workloads, and permissions limited to each job. You need an identity architecture that removes standing keys and prevents privilege escalation.
:::

## What you need to know

### Principals and temporary credentials

Every AWS request is made by a principal: the root user, an IAM user, an IAM role session, or a federated identity mapped to a role. The root user exists once per account, can do anything including closing the account, and must carry MFA with no access keys, used only for the few tasks reserved to it. IAM users are long lived identities with passwords or access keys. They remain necessary for some legacy paths, but they are the identity type most likely to leak, because a key copied to a laptop or repository grants access until someone remembers to rotate or remove it. IAM roles carry permissions without permanent credentials, so a workload or a person assumes a role and receives credentials that expire.

Temporary credentials change the risk calculation. A leaked session credential expires in minutes to hours instead of working until manual revocation. Roles can be scoped per workload, per task and per environment, which makes least privilege practical. For compute, instance profiles attach roles to EC2 instances, task roles scope ECS tasks, and Lambda execution roles scope functions. For people, federation through IAM Identity Center or an external identity provider hands out role sessions after corporate authentication and MFA, and removes the need for per account IAM users. The architectural rule is simple to state and hard to retrofit: people enter through federation, workloads run through roles, long lived keys are exceptions with owners and rotation dates.

### Federation and single sign on

IAM Identity Center is the AWS service for central sign in across accounts in an AWS Organization. Users authenticate through Identity Center itself or through a connected external identity provider such as Microsoft Entra ID or Okta, with MFA enforced by the provider. Access is granted by permission sets attached to a principal for specific accounts, and each sign in produces a role session with those permissions only. Deactivating a user in the provider removes access everywhere at once, which solves the former contractor problem in the scenario. Permission sets are versioned and can be managed as code, and groups from the provider can map to permission sets instead of hand maintained account by account lists.

Federation for workloads follows the same instinct through trust policies. A GitHub Actions workflow, a Kubernetes service account or an on premises application can assume a role when the external identity presents verifiable claims, under conditions such as repository, branch or cluster. The trust policy, not a stored key, is the credential. Short lived web identity tokens and instance metadata services are sources of such claims. Where a legacy system truly cannot federate, isolate it with one narrow IAM user, deny interactive console sign in, rotate keys automatically, and record an expiry plan. Exam answers that store keys in code, images or environment files fail the identity objective outright.

### Least privilege as a design loop

Least privilege means a principal receives only the permissions its task requires, for the resources it requires, under the conditions that apply. It is achieved iteratively: start from a job function managed policy, instrument actual usage with IAM Access Analyzer policy generation from CloudTrail history and last used data, remove unused permissions, and add conditions such as source organisation, MFA presence, region or resource tags. Permissions boundaries cap what a delegated administrator can grant, which solves the scenario where a role creator could mint administrators: the creator may attach only policies inside the boundary, and the boundary itself requires separation of duties to modify.

Privilege escalation paths need deliberate review. Creating a role and attaching a powerful policy, updating a policy version, passing a role to a service, or modifying a trust policy can each become escalation steps when combined. Control these with boundary policies, deny sensitive IAM actions in workload accounts, centralise IAM administration in a security account, and alert on policy changes through CloudTrail event rules. Root hardening, MFA enforcement for human principals, removal of unused credentials and quarterly access reviews are baseline controls. The exam expects least privilege answers to name the mechanism, the scoping condition and the review loop, not merely to repeat the phrase.

## How it works in practice

Remove shared keys and reissue access through Identity Center permission sets. The command block simulates a principal policy before granting it, which is the safe order for least privilege changes.

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:role/DeployOrders \
  --action-names dynamodb:PutItem,s3:PutObject \
  --resource-arns arn:aws:dynamodb:us-east-1:111122223333:table/orders,arn:aws:s3:::deploy-artifacts/orders/app.zip
```

Step 1: inventory every IAM user with keys, every root key, and every role trust that allows broad external principals. Disable keys for departed users immediately, and set a removal date for each remaining key with a named owner.

Step 2: connect Identity Center to the corporate provider, enforce MFA at the provider, and define permission sets per job and account, such as DeveloperReadOnly in sandbox and Deployer in production with no console administrator by default.

Step 3: replace workload keys with roles. Attach instance profiles and task roles with policies scoped to the exact tables, buckets and queues the workload uses, then delete the keys from configuration stores and rotate any credential that was ever shared.

Step 4: apply a permissions boundary to delegated role creators so created roles can never exceed the boundary. Turn on Access Analyzer findings for external access and unused permissions, and review them monthly with removal tickets, not reports alone.

### Comparison

| Identity type | Use for | Credential life |
| --- | --- | --- |
| Root user | Account reserved tasks only, with MFA | No keys, vault stored break glass only |
| Federated person via Identity Center | Staff access across accounts | Session expires, provider MFA enforced |
| IAM role session | Workloads on EC2, ECS, Lambda and CI systems | Temporary credentials rotate automatically |
| IAM user with keys | Legacy exception with owner and expiry | Long lived, rotate and monitor or remove |

:::predict The contractor account is disabled in the corporate identity provider, but an old IAM access key still appears in the account inventory. What should the administrator do, and how should future staff access work?
Disable and remove the contractor key, then confirm CloudTrail and credential reports show no remaining use that requires an exception. Route staff through IAM Identity Center permission sets mapped to job groups, with MFA enforced by the identity provider. Workloads should assume narrowly scoped roles and receive temporary credentials. A role permissions boundary should cap delegated role creation, and only a separate trusted team should change that boundary. This closes both observed gaps: offboarding becomes central, and creating a role no longer grants unrestricted authority. Review last used data and policy activity after migration to trim permissions that the job does not need.
:::

```oca-lab
{
  "id": "sap-c03-identity-key-offboarding",
  "type": "branch",
  "title": "Close the offboarding gap and constrain delegated roles",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The corporate identity provider shows a contractor as disabled, but an IAM access key for that person is still active in the account inventory. What should the administrator do first?",
      "choices": [
        {
          "label": "Disable the key now, preserve its use evidence, check for any approved dependency, and remove it once the check is complete.",
          "verdict": "best",
          "outcome": "The former contractor can no longer use the active key while the team records whether any legitimate workload still depends on it.",
          "explain": "A disabled identity-provider account does not deactivate a separate IAM access key. Disable the key, investigate CloudTrail and credential-use evidence, and remove the credential after resolving any documented dependency.",
          "next": "second"
        },
        {
          "label": "Leave the key active until the next routine rotation because the identity-provider account is already disabled.",
          "verdict": "avoid",
          "outcome": "The offboarded person still has a usable credential that is outside the identity-provider disable action.",
          "explain": "IAM access keys authenticate directly to AWS and may remain usable after the federated identity is disabled. The key needs its own immediate control and an evidence-based removal."
        }
      ]
    },
    "second": {
      "prompt": "A team may create application roles, and the design requires a permissions boundary to limit those roles. Who should be able to change the boundary itself?",
      "choices": [
        {
          "label": "Allow each role creator to edit or remove the boundary when a deployment needs more permissions.",
          "verdict": "avoid",
          "outcome": "A delegated role creator could remove the cap that is supposed to limit the permissions they can grant.",
          "explain": "If the same principal can change the boundary, the guardrail does not constrain delegated role creation. Keep boundary changes under a separate trusted security role and review them."
        },
        {
          "label": "Keep boundary changes with a separate trusted team, and verify newly created roles remain within the approved cap.",
          "verdict": "best",
          "outcome": "The application team can create bounded roles while a separate authority controls changes to the guardrail.",
          "explain": "A permissions boundary limits the maximum permissions a role can receive. Separate authority over the boundary preserves that limit, and review confirms the deployed role still observes it."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Sharing one administrator key per project in a wiki, which survives staff changes and cannot be attributed.
- Letting role creators attach any policy, which turns role creation into administrator creation.
- Storing access keys in code, container images or instance user data.
- Granting a broad job policy and never reviewing last used data to prune it.
- Federating sign in but granting an administrator permission set to every group by default.
:::

:::exam-lens Exam focus
- Keep the root user keyless, MFA protected and reserved for break glass tasks.
- Federate people through Identity Center with permission sets per account and job.
- Run workloads on roles with temporary credentials and scoped trust policies.
- Achieve least privilege with Access Analyzer, conditions, boundaries and review loops.
- Control escalation actions around role creation and policy attachment.
:::

## Summary

- People federate, workloads assume roles, keys are exceptions.
- Temporary credentials expire and limit leak damage.
- Permission sets map jobs to accounts centrally.
- Boundaries stop delegated administrators from minting excess rights.
- Unused access found by Access Analyzer should be removed, not filed.
