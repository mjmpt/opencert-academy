---
id: aip-l-3.3b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-3.3]
lang: en
title: "Enforcing guardrail policy at scale: versions, IAM conditions, organization enforcements and SCPs"
summary: "How to enforce immutable Amazon Bedrock Guardrails across applications, accounts, and AWS Organizations using guardrail versions, bedrock:GuardrailIdentifier IAM conditions, account and organization guardrail enforcements, and Service Control Policies."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-permissions-id.html
    title: "Enforce the use of specific guardrails in model inference requests"
    checked: 2026-12-06
    expect: ["bedrock:GuardrailIdentifier condition key", "guardrail input tags"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-enforcements.html
    title: "Apply cross-account safeguards with Amazon Bedrock Guardrails enforcements"
    checked: 2026-12-06
    expect: ["PutEnforcedGuardrailConfiguration API", "call DescribeEffectivePolicy"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-versions-create.html
    title: "Create a version of a guardrail"
    checked: 2026-12-06
    expect: ["CreateGuardrailVersion request", "Working draft"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "Service control policies (SCPs)"
    checked: 2026-12-06
    expect: ["permission guardrail", "logical intersection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise platform group manages 18 product teams operating in separate AWS member accounts under AWS Organizations. Security leadership requires a baseline corporate guardrail (blocking hate speech, prompt attacks, and PII leakage) on every Amazon Bedrock model invocation across all member accounts, while still letting product teams attach stricter domain-specific guardrails. An earlier attempt used an IAM identity-based policy checking the `bedrock:GuardrailIdentifier` condition key, which broke teams calling `RetrieveAndGenerate` and `InvokeAgent` and allowed callers to skip prompt checks using input tags. Platform engineering needs a scalable enforcement design combining immutable guardrail versions, account-level and organization-level guardrail enforcements, and Service Control Policies (SCPs).
:::

## What you need to know

### Immutable guardrail versions vs Working draft

When you create a guardrail, Amazon Bedrock provides a mutable **Working draft** (`DRAFT`) so you can iterate and test safeguards without affecting live traffic. Once tested, you call `CreateGuardrailVersion` (or choose Create version in the console) to capture an immutable numeric snapshot such as version `1` or `2`. Edits to `DRAFT` never alter deployed applications until they reference the new version.

For any centralized enforcement mechanism, always publish and reference a numeric version rather than `DRAFT`. A numeric version guarantees that member accounts or developers cannot alter the guardrail configuration after enforcement is enabled. Additionally, `DeleteGuardrail` blocks deletion of any guardrail currently referenced by an account-level or organization-level enforcement configuration.

### IAM condition enforcement with bedrock:GuardrailIdentifier

For single-account workloads calling `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, or `ConverseStream` directly, IAM policies can mandate a specific guardrail using the `bedrock:GuardrailIdentifier` condition key. You pair an `Allow` statement (matching a specific numeric version with `StringEquals`, `DRAFT` without a version suffix, any numeric version with `ArnLike` `...guardrail-id:*`, or all versions including `DRAFT` with `...guardrail-id*`) with an explicit `Deny` statement using `StringNotEquals` or `ArnNotLike` so no other IAM policy can bypass it, plus `bedrock:ApplyGuardrail` permission on the guardrail ARN.

However, `bedrock:GuardrailIdentifier` has three important limitations that explain why it breaks down in complex or multi-account platforms:

- **Incompatible with orchestrated APIs**: Roles enforced with `bedrock:GuardrailIdentifier` fail with `AccessDenied` when calling `RetrieveAndGenerate`, `InvokeAgent`, or `InvokeInlineAgent`, because those APIs make multiple internal `InvokeModel` subcalls on the user's behalf without attaching the guardrail.
- **Prompt bypass via guardrail input tags**: A caller can use guardrail input tags to bypass prompt evaluation on the input side, although the guardrail always runs on the model response.
- **Organization boundary**: Cross-account guardrail sharing is supported only within the same AWS Organization.

### Account-level and organization-level guardrail enforcements

Amazon Bedrock **Guardrails enforcements** solve the orchestration and bypass gaps by automatically applying a designated guardrail at the Bedrock service layer across all model invocations, without requiring callers to pass a guardrail ID in every API call:

- **Account-level enforcement**: Configured per Region in a single account via `PutEnforcedGuardrailConfiguration` (verified via `ListEnforcedGuardrailsConfiguration`).
- **Organization-level enforcement**: Managed centrally from the AWS Organizations management account using the `BEDROCK_POLICY` declarative policy type (`EnablePolicyType`, `CreatePolicy`, `AttachPolicy`), attaching to the organization root, OUs, or individual accounts. You must create the guardrail and numeric version in every Region you intend to enforce, attach a resource-based policy on the guardrail granting `bedrock:ApplyGuardrail` to the organization or member accounts, and grant member account IAM roles `bedrock:ApplyGuardrail` permission on the management account's guardrail.

Understand how policies combine in both directions:

- **Layered protection across tiers (union)**: When an organization-enforced guardrail, an account-enforced guardrail, and an application-supplied guardrail are all present on one request, all three run at runtime. The net effect is their **union**, with the most restrictive control winning for overlapping policies. Quota consumption is calculated per guardrail ARN applied (for example, 1,000 characters evaluated by 3 guardrails consumes 3 text units per guardrail per safeguard).
- **Multiple `BEDROCK_POLICY` attachments in Organizations (inheritance, NOT union)**: Because `BEDROCK_POLICY` is a declarative policy type rather than an SCP, attaching one `BEDROCK_POLICY` at the root and another at an OU resolves via declarative inheritance operators (such as `@@assign`) into a single effective policy per account. Do not assume both attach together; verify the winning guardrail for any account by calling `DescribeEffectivePolicy`.

Two configuration controls in enforcements prevent operational surprises. First, **selective content guarding** sets `system` and `messages` to either `comprehensive` (the safer default: evaluates everything regardless of caller input tags) or `selective` (honors caller guard content tags; when untagged, `system` skips evaluation and `messages` evaluates all content). Second, **model enforcement** uses `included_models` (specific IDs or `ALL`) and `excluded_models` to carve out exceptions (such as embedding models); if a model appears in both lists, exclusion wins. Finally, **never include an Automated Reasoning policy** in an enforced guardrail: it is unsupported for guardrail enforcements and causes runtime failures.

### Enforcement mechanisms compared

| Mechanism | Scope | Works with `InvokeAgent` / `RetrieveAndGenerate` | Stops caller input-tag bypass | How multiple policies combine |
|---|---|---|---|---|
| IAM `bedrock:GuardrailIdentifier` | Single IAM user or role | No (internal `InvokeModel` calls fail) | No (prompt tags can skip input check; output always runs) | Standard IAM Allow plus explicit Deny |
| Account-level enforcement | One AWS account per Region | Yes (applied automatically by Bedrock) | Yes when `selective_content_guarding` is `comprehensive` | Union with org and request guardrails |
| Organization `BEDROCK_POLICY` | Root, OUs, or accounts in Organizations | Yes (requires `ApplyGuardrail` resource and IAM policy) | Yes when `selective_content_guarding` is `comprehensive` | Inheritance resolves to one org policy; union with account/request |
| Service Control Policy (SCP) | Member accounts in Organizations | Controls API permissions, does not inject guardrails | Can deny `DeleteGuardrail` or unapproved APIs | Logical intersection from root down to account |

### Service Control Policies (SCPs) in AWS Organizations

**Service Control Policies (SCPs)** act as a **permission guardrail** across member accounts in an organization that has all features enabled (not consolidated billing only). An SCP **never grants permissions**; instead, it defines the maximum available permissions. Effective permissions for an IAM principal in a member account equal the **logical intersection** of the SCP, resource control policies (RCPs), any permissions boundary, and identity-based or resource-based policies. Even if a member account attaches `AdministratorAccess`, an action missing from Allow SCPs or explicitly denied by an SCP is blocked, including for the member account's root user.

Know four critical SCP boundaries for the exam:

- **Management account exemption**: SCPs never restrict users or roles in the management account, though they do apply to member accounts designated as delegated administrators.
- **Service-linked roles and external principals**: SCPs cannot restrict service-linked roles, and they do not restrict external accounts outside the organization accessing a resource via a resource-based policy.
- **Testing and `FullAWSAccess`**: Never attach a new SCP directly to the organization root without testing in a staging OU first, and never remove `FullAWSAccess` unless you replace it with an explicit allow list, or all member account AWS calls will fail. Use IAM service last accessed data and CloudTrail to refine least-privilege SCPs.
- **Complementing `BEDROCK_POLICY`**: Use SCPs to prevent member accounts from disabling `PutModelInvocationLoggingConfiguration`, removing account-level enforcements, calling unapproved Regions, or changing `bedrock:DataRetentionMode`.

## How it works in practice

In the management account, enable the `BEDROCK_POLICY` policy type and attach an organization-level guardrail policy that enforces version `1` of the corporate guardrail across all models in `us-east-1` except embedding models, while enforcing `comprehensive` guarding on `messages` so callers cannot bypass prompt filtering with input tags:

```json
{
  "bedrock": {
    "guardrail_inference": {
      "us-east-1": {
        "config_1": {
          "identifier": {
            "@@assign": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
          },
          "selective_content_guarding": {
            "system": {
              "@@assign": "selective"
            },
            "messages": {
              "@@assign": "comprehensive"
            }
          },
          "model_enforcement": {
            "included_models": {
              "@@assign": [
                "ALL"
              ]
            },
            "excluded_models": {
              "@@assign": [
                "amazon.titan-embed-text-v2:0",
                "cohere.embed-english-v3"
              ]
            }
          }
        }
      }
    }
  }
}
```

For a standalone application role that calls `InvokeModel` directly and must be locked to a single numeric guardrail version at the IAM layer, combine `StringEquals` and `StringNotEquals` on `bedrock:GuardrailIdentifier`:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "InvokeFoundationModelStatement1",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "InvokeFoundationModelStatement2",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringNotEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "ApplyGuardrail",
      "Effect": "Allow",
      "Action": [
        "bedrock:ApplyGuardrail"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id"
      ]
    }
  ]
}
```

After attaching the `BEDROCK_POLICY`, verify the winning policy from a member account with `DescribeEffectivePolicy` and confirm `ApplyGuardrail` permissions are present in both the management account guardrail's resource-based policy and the member account roles.

:::predict Evidence: a member account inherits an organization Bedrock policy, but the team cannot tell which policy is effective or whether the application can invoke the guardrail. What should the administrator verify?
Call DescribeEffectivePolicy from the member account to inspect the resolved policy. Check that the member role has the required ApplyGuardrail permission and that the guardrail resource policy allows the member account. Validate with an authorized, non-production request before relying on enforcement.
:::

```oca-lab
{
  "id": "policy-resolution",
  "type": "branch",
  "title": "Verify inherited policy",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A member account inherits a Bedrock policy, but the application reports that guardrail calls are denied. What should the administrator inspect first?",
      "choices": [
        {
          "label": "Check DescribeEffectivePolicy and verify the role and guardrail resource permissions.",
          "verdict": "best",
          "outcome": "The team can distinguish policy resolution from authorization failure.",
          "explain": "Effective policy and permissions are separate checks.",
          "next": "second"
        },
        {
          "label": "Attach another organization policy without inspecting the resolved policy.",
          "verdict": "avoid",
          "outcome": "The effective result and cause of denial remain unknown.",
          "explain": "Inspect the inherited result before changing policy attachments."
        }
      ]
    },
    "second": {
      "prompt": "The effective policy is correct, but the role lacks ApplyGuardrail permission. What is the next action?",
      "choices": [
        {
          "label": "Grant the required scoped permission and validate with an authorized test request.",
          "verdict": "best",
          "outcome": "The application can use the intended guardrail after verification.",
          "explain": "The role needs permission and the resource policy must allow the call.",
          "next": ""
        },
        {
          "label": "Disable the guardrail so the application request succeeds.",
          "verdict": "avoid",
          "outcome": "The intended control is removed.",
          "explain": "Resolve authorization while preserving the approved guardrail."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Including an Automated Reasoning policy in an enforced guardrail**: Enforced guardrails do not support Automated Reasoning policies and will fail at runtime if one is attached.
- **Using `bedrock:GuardrailIdentifier` IAM conditions on Agent or Knowledge Base roles**: `RetrieveAndGenerate`, `InvokeAgent`, and `InvokeInlineAgent` make internal `InvokeModel` calls without the guardrail, causing `AccessDenied` errors.
- **Assuming two `BEDROCK_POLICY` attachments in Organizations both execute**: Unlike layered org + account + request guardrails (which form a union), parent and child `BEDROCK_POLICY` documents resolve to a single effective policy via inheritance; verify with `DescribeEffectivePolicy`.
- **Forgetting member IAM or resource-based `bedrock:ApplyGuardrail` permissions**: Organization-level enforcement fails at runtime unless the management account guardrail grants cross-account access and member roles permit `bedrock:ApplyGuardrail`.
- **Expecting an SCP to restrict the management account or service-linked roles**: SCPs only restrict member accounts (including delegated administrators) and never apply to the management account or service-linked roles.
:::

:::exam-lens Exam focus
- Know the exact constraints of **`bedrock:GuardrailIdentifier`** IAM conditions: blocks `RetrieveAndGenerate`/`InvokeAgent`/`InvokeInlineAgent`, allows input-tag prompt bypasses (output always runs), and requires same-Organization sharing.
- Know the difference between **cross-tier union** (organization + account + request guardrails all run, most restrictive wins) and **within-Organization `BEDROCK_POLICY` inheritance** (resolves to one policy verified with `DescribeEffectivePolicy`).
- Know **`selective_content_guarding`** (`comprehensive` default prevents caller input-tag bypass; `selective` honors tags) and **`model_enforcement`** (excluded models override included models).
- Know **`CreateGuardrailVersion`** immutable numeric versions vs mutable `DRAFT`, and `DeleteGuardrail` protection on enforced guardrails.
- Know **SCP fundamentals**: permission guardrails (never grant permissions), logical intersection, management account and service-linked role exemptions, and staging-OU testing before root attachment.
:::

## Summary

- Immutable numeric guardrail versions created with `CreateGuardrailVersion` prevent production drift and tampering in enforced configurations.
- `bedrock:GuardrailIdentifier` IAM conditions enforce guardrail usage on direct `InvokeModel` and `Converse` calls, but fail on `RetrieveAndGenerate` and `InvokeAgent`.
- Account-level (`PutEnforcedGuardrailConfiguration`) and organization-level (`BEDROCK_POLICY`) enforcements apply guardrails automatically at runtime, excluding Automated Reasoning policies.
- Layered organization, account, and request guardrails combine as a union, while multiple `BEDROCK_POLICY` attachments resolve via declarative inheritance.
- Service Control Policies enforce maximum permission boundaries across member accounts (excluding the management account and service-linked roles) and complement `BEDROCK_POLICY` governance.
