---
id: vaultadv-l-036
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-7c
lang: en
title: Apply Sentinel policy enforcement in Vault Enterprise
summary: Compare RGPs and EGPs, choose enforcement levels, and trace the policy evaluation sequence.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/sentinel
  title: Manage Vault policies with Sentinel (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Role Governing Policies
  - Endpoint Governing Policies
- url: https://developer.hashicorp.com/vault/api-docs/system/policies
  title: System policies API (HashiCorp)
  checked: '2026-12-13'
  expect:
  - soft-mandatory
  - /sys/policies/egp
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
A financial services operator has separate Vault Enterprise namespaces for application teams. Security requires every production write to carry an approved change identifier, while a contractor identity must not operate outside its assigned organization. ACL policies already restrict paths, but the audit team wants contextual rules that apply across requests or follow a token regardless of path.
:::

## What you need to know

### Sentinel adds contextual policy checks

Vault Enterprise integrates Sentinel with the ACL system. ACL policies remain the path and capability layer. Sentinel adds rules that can use request, token, identity, and other supported context to decide whether a request satisfies an organizational control. This is defense in depth. Sentinel does not replace the ACL grant: an ACL denial still denies the request, even if a Sentinel rule would otherwise pass.

Sentinel execution is slower than normal ACL evaluation. A policy that runs on a broad set of requests adds work to the request path. Keep rules understandable and test the performance effect before expanding their scope. The feature requires an appropriate Vault Enterprise license or HCP Vault Dedicated cluster. Root tokens are not subject to Sentinel checks, so root-token handling remains a separate break-glass control.

### Select the governing policy type by attachment point

A Role Governing Policy (RGP) attaches to a token, identity entity, or identity group. It has no target path. Use it when the rule should follow a principal across the paths that principal accesses, such as requiring identity metadata to match an allowed organization. RGPs can express guardrails over token and identity properties.

An Endpoint Governing Policy (EGP) attaches to a path. It can evaluate request information for that endpoint and can apply to unauthenticated paths, including login routes where supported. This makes an EGP useful for endpoint-specific conditions such as requiring a request parameter on selected writes. Not every unauthenticated path supports EGPs. Root token generation endpoints are an explicit exception because they are a recovery mechanism if clients are locked out by misconfiguration.

For an authenticated request, Vault first evaluates the token's ACL policies. The request must receive the needed path capability. Vault then evaluates applicable RGPs and EGPs. For an unauthenticated request, ACL and RGP processing is skipped and applicable EGPs are evaluated. Every applicable Sentinel policy must pass according to its enforcement level. A failure at any stage denies the request.

### Enforcement levels change rollout behavior

`advisory` allows a request even when the policy fails. It is useful for observing or teaching a control before enforcement, but it does not block the behavior. `soft-mandatory` blocks a failing request unless an override is specified. `hard-mandatory` requires a pass and does not permit the normal policy override. Choose the level to match the control's maturity and impact.

An override is an explicit exception path, not an ordinary solution to a broken policy. Vault records override requests in audit logs and writes warnings in server logs, including whether the override was ultimately required. Define who may request one, what evidence they provide, and how the event is reviewed. If an organization cannot monitor those records, a soft-mandatory rule may become an invisible bypass.

### Comparison table

| Control | Attachment | Best fit | Example decision |
|---|---|---|---|
| ACL | Vault path and capability | Whether an operation is granted | Can this token read this secret path? |
| RGP | Token, entity, or group | Principal-wide contextual control | Does this identity belong to the permitted organization? |
| EGP | Endpoint path | Request or endpoint condition | Does this write contain an approved change reference? |
| Advisory level | Sentinel policy | Observe before blocking | Would the new rule reject current traffic? |
| Hard-mandatory level | Sentinel policy | Non-bypassable policy requirement | Must every applicable request satisfy the rule? |

## How it works in practice

Suppose a production write must contain a change identifier. The platform team first confirms the exact endpoint paths used by its clients, then attaches an EGP to those paths. It starts at advisory to identify legitimate requests that do not yet meet the requirement. After remediation and review, the team can move to a mandatory level according to its exception policy.

An EGP deployment is represented through the policies API. The policy body is Sentinel source and the path list defines the endpoints that invoke it. A simplified request shape is:

```json
{
  "policy": "rule main = request.data.change_id is not empty",
  "paths": ["kv/data/prod/*"],
  "enforcement_level": "advisory"
}
```

This abbreviated rule illustrates the attachment and enforcement fields; validate Sentinel syntax and available request fields against the supported Vault version before deployment. An administrator can create or update an EGP with `POST /v1/sys/policies/egp/<name>`. Updating it is immediate for requests on its paths, so first use a controlled test namespace and a narrowly scoped path set.

For the contractor control, attach an RGP to the contractor group and test with representative identities. The policy should evaluate the supported identity attributes and return a clear pass or fail. Then trace a test request: authenticate, confirm the ACL grants the target operation, inspect the attached RGP, and check any EGP attached to the endpoint or a matching prefix. This sequence narrows failures without weakening the ACL layer.

Use three test cases for a rollout: a compliant contractor request, a request with the wrong organization metadata, and a request that lacks the required change identifier. Record the expected result at each policy layer. An ACL failure should remain denied regardless of the Sentinel outcome. An advisory Sentinel failure should be observable but allowed; a hard-mandatory failure should be denied. Verify that audit and server logs show override activity when an override is deliberately exercised.

If a policy causes unexpected denials, identify whether it is an RGP or EGP, read its attachment and enforcement level, and reproduce the request with a test identity. Avoid changing several policy types at once. For an EGP, check path matching and prefix behavior. For an RGP, check the identity or group association, namespace relationships, and the attributes the rule actually reads. Keep a break-glass procedure tested, while remembering that root-token generation has special behavior and root tokens bypass Sentinel checks.

## Worked case: A policy blocks a planned mount change

During a maintenance window, a Vault write is rejected by a Sentinel policy attached to the relevant operation. The operator's ACL token has the expected capability, the request targets the approved namespace, and the policy evaluation identifies a required metadata value as absent. The application owner says the change is urgent and asks to switch enforcement to advisory for this request. The evidence distinguishes the ACL authorization layer from Sentinel's contextual policy check: the token can be authorized at the ACL layer while a governing Sentinel policy still rejects the operation. First verify the policy attachment point, the input fields evaluated, and the enforcement level. If the missing metadata is genuinely required, correct the change request and rerun the same operation. If the policy input is wrong, use the policy owner's reviewed change process. Do not relax enforcement based only on urgency, and do not infer that a successful ACL capability check means the Sentinel condition passed. Record the evaluation result and the corrected input so the next reviewer can reproduce the decision.

:::predict ACL capability is present, but the attached Sentinel evaluation rejects the request because required change metadata is absent. What should happen next?
Complete and validate the required metadata, then repeat the operation under the existing enforcement level. ACL capability does not override Sentinel evaluation, and urgency alone does not justify changing enforcement.
:::

:::warning Common pitfalls
- **Treating Sentinel as a replacement for ACLs.** Preserve the ACL grant and use Sentinel as an additional condition.
- **Using an RGP for one endpoint condition.** Attach an EGP to the relevant path when the control is endpoint-specific.
- **Starting with hard enforcement before observing traffic.** Test at advisory or in a nonproduction scope first.
- **Assuming every unauthenticated endpoint supports EGPs.** Check endpoint support, especially recovery paths.
- **Ignoring Sentinel evaluation cost.** Benchmark broad policies and avoid unnecessary request-path work.
- **Treating soft-mandatory override as routine access.** Audit and review every exception.
:::

:::exam-lens Exam focus
- Distinguish ACL, RGP, and EGP attachment and purpose.
- Trace authenticated and unauthenticated policy evaluation order.
- Select advisory, soft-mandatory, or hard-mandatory based on rollout and control needs.
- Explain override visibility, root-token behavior, and performance implications.
- Recognize the Enterprise licensing requirement.
:::

## Summary

- ACL policies remain the path capability gate; Sentinel adds contextual policy layers.
- RGPs follow tokens or identities, while EGPs attach to endpoints.
- Applicable policies must pass at their configured enforcement level.
- Advisory supports observation, soft-mandatory permits override, and hard-mandatory requires success.
- Test scope, request fields, logs, and performance before broad enforcement.
