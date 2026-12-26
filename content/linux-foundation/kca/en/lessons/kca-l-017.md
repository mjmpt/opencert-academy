---
id: kca-l-017
exam: kca
objective_ids:
- kca-4.3
lang: en
title: Rule settings for safe policy rollout
summary: Choose policy settings that control admission behavior and background evaluation during a staged rollout.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/policy-types/cluster-policy/overview/
  title: ClusterPolicy overview (Kyverno)
  checked: '2026-12-13'
  expect:
  - A Kyverno ClusterPolicy contains a list of rules
  - Each rule can contain only a single
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/validate/
  title: Validate rules (Kyverno)
  checked: '2026-12-13'
  expect:
  - The behavior of how Kyverno responds to a failed validation check is determined by the failureAction field
  - periodic scans of Kubernetes resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A regional hospital platform team must require an ownership label on newly created namespaces. Existing namespaces lack the label, and teams have different remediation windows. The platform lead wants immediate visibility into existing gaps while preventing new noncompliant namespaces only after the rule has been observed in audit mode.
:::

## What you need to know

### A policy has settings and rules

A Kyverno policy is a Kubernetes resource with policy-level settings and one or more rules. A `ClusterPolicy` can match resources across namespaces. A namespaced `Policy` is scoped to the namespace where that policy lives. Each rule has a name, resource selection, and one rule body such as `validate`, `mutate`, `generate`, or `verifyImages`. A rule does not combine several rule bodies. If validation and mutation are both needed, define separate rules and understand their evaluation order.

The distinction between policy-wide and rule-level fields matters during review. A policy setting can affect several rules, while a field inside one rule controls only that rule. Keep related checks together when that makes ownership clearer, but do not assume that putting rules in one policy changes their final validation result. The policy is an organizational container; matching scope and rule behavior determine what happens.

### Validation failure behavior

For a validation rule, `failureAction` determines how a failed check is handled. `Audit` permits the request and records the violation in a policy report. `Enforce` rejects an admission request that violates the rule. Audit is useful for discovering current violations and measuring the impact of a proposed requirement. Enforce is appropriate when the owner is prepared to block invalid changes and the control has been tested.

This setting does not repair existing resources. A background scan can evaluate existing objects and produce report results, but it does not rewrite a resource to satisfy a validation rule. If a namespace is missing a required label, an administrator or a separate mutation workflow must address it. Do not treat a report as proof that admission is already blocked, or treat an enforcing admission response as a migration plan for old objects.

### Background evaluation and admission

Admission evaluation happens when a request reaches the Kubernetes API server. Background scanning evaluates existing resources periodically for applicable policy checks. These mechanisms answer different operational questions. Admission protects the next create or update. A background report helps inventory what is already present. Not every rule can be evaluated in the background: checks that depend on request-only information do not have the same input for an old object. Verify the rule's documented background support before relying on scan results.

Policy-level background behavior can be disabled where appropriate, and validation rules can also have settings that affect background processing. Select these deliberately. Disabling background evaluation may be suitable when the policy depends on admission context, but it removes that inventory signal. Leaving it enabled does not mean every existing object is automatically changed or every request is blocked.

### Mutation and validation ordering

During admission, Kyverno applies matching mutation rules before validation rules. A validation rule can therefore check the result after mutation. All mutation rules are applied before validation rules across policies. Do not build a hidden dependency on the order of separate policies. When cascading mutation behavior matters, keep dependencies explicit and verify the resulting resource using policy tests or a controlled cluster.

### Choosing a rollout state

The safest first phase for an unfamiliar validation is often `Audit`, paired with review of policy reports and representative admission tests. This gives operators evidence about existing and new requests while allowing teams to plan remediation. Moving to `Enforce` is a change in availability behavior: a bad selector or overly strict pattern can block production deployments. Before changing it, confirm the rule scope, expected exceptions, owner communications, and a rollback path.

| Decision | Audit | Enforce |
|---|---|---|
| Invalid admission request | Allowed and recorded | Rejected |
| Use during impact discovery | Suitable | Usually too early |
| Does it edit the resource? | No | No |
| Main operational risk | Violations can continue | Valid workloads can be blocked by a faulty rule |

## How it works in practice

The hospital first targets Namespace objects and checks that `metadata.labels.owner` exists. The following abbreviated rule uses audit behavior so the team can collect results before enforcement. The pattern expresses the expected field, while the message gives the namespace creator an actionable explanation.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: require-namespace-owner
spec:
  failureAction: Audit
  rules:
    - name: owner-label-required
      match:
        any:
          - resources:
              kinds:
                - Namespace
      validate:
        message: "Set metadata.labels.owner to the responsible team."
        pattern:
          metadata:
            labels:
              owner: "?*"
```

This example shows the intent, but field names and accepted policy versions can vary across Kyverno releases. Before applying it, check the installed CRD schema and current version documentation. A team should not copy a setting from a different release without checking whether the schema accepts it. The current documentation describes `failureAction` for validation behavior; use the field documented for the selected policy API version.

The platform team tests the rule against one compliant namespace and one missing the label. It reviews the generated report, identifies old namespaces without owners, and assigns each to a service team. It also submits a new namespace request missing the label and verifies that audit permits it while exposing the violation. After remediation and a change review, the team switches to enforcement and repeats both admission cases. A compliant request should pass; a noncompliant request should be rejected with the stated message.

The rollout record should include the policy revision, tested Kyverno version, report sample, affected resource count, owners, and planned enforcement date. If reports show a broad unintended scope, correct the selector before enforcement. If one resource must be exempt, prefer a narrow documented exception process with an owner and expiry review rather than weakening the common rule for every namespace.

### Operational verification

Check more than the YAML parse. Confirm the policy resource is accepted by the API server, inspect policy status, and make representative admission requests in a nonproduction namespace. Check policy reports for the expected resource kind and result. For a cluster-wide policy, verify that the intended namespaces are included and that system namespaces are not accidentally selected. A successful apply only means Kubernetes accepted the policy object. It does not prove that the selector expresses the intended population.

When moving to enforcement, use a controlled change window if teams depend on automated deployments. Monitor admission denials and the owning teams' rollout signals. If the policy blocks a critical deployment, follow the approved incident and rollback procedure. Removing a policy immediately may stop future evaluation, but it does not correct a workload or explain why the denial occurred. Keep the report and event evidence with the incident record.

:::predict A validation rule is configured for audit, and a matching new Pod missing `owner` is admitted. An existing Pod missing `owner` appears in a report as failed. The team says the policy is broken because one path allowed the object and another marked it noncompliant. Which distinction resolves the report?
The evidence is consistent with audit behavior. Admission evaluation can report a failed validation without rejecting the request, while background evaluation can assess an already stored resource and record a report result. The report is not an admission denial and does not change the stored Pod. Check the policy's validation action and confirm that the admission request matched the intended rule. Then inspect background configuration and report freshness for the existing object. Keep the two outcomes separate in the rollout record: one describes the request path, and one describes the resource's later assessment. If enforcement is required, change it through a reviewed rollout after owners have had a chance to remediate findings and after a controlled negative admission test demonstrates the intended denial.
:::

:::warning Common pitfalls
- **Treating Audit as enforcement.** Audit records violations but permits the request. Verify the action before claiming a control blocks creation.
- **Assuming Enforce fixes old objects.** Enforcement applies to matching admission requests. Remediate existing objects through an owned change.
- **Disabling background checks without understanding the loss.** This can remove visibility into existing resources. Decide whether admission-only inputs justify the setting.
- **Combining multiple rule bodies in one rule.** Use separate rules, each with its own single rule body.
- **Relying on policy ordering.** Policies have no general ordering contract. Express dependencies explicitly and test outcomes.
- **Changing to enforcement after only checking syntax.** Test both allowed and denied examples and inspect scope first.
:::

:::exam-lens Exam focus
- Distinguish the cluster scope of `ClusterPolicy` from namespaced `Policy` scope.
- Explain what `Audit` and `Enforce` do when validation fails.
- Separate admission checks from background scans of existing resources.
- Recognize the single rule body constraint and mutation-before-validation behavior.
- Choose settings based on whether the requirement is discovery, enforcement, or both.
:::

## Summary

- Policies contain rules, and each rule has one action body.
- Audit permits a violating request and records a result; Enforce rejects it.
- Background evaluation reports on existing resources but does not repair them.
- Admission evaluation and background scanning provide different signals.
- Test rule scope, schema compatibility, and both outcomes before enforcement.
