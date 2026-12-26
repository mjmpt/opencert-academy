---
id: kca-l-020
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-5.3
lang: en
title: Choose mutation or generation for policy automation
summary: Distinguish resource mutation from generated supporting objects, and assess synchronization and ownership.
origin: ai-draft
sources:
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/generate/
  title: Generate Rules (Kyverno)
  checked: '2026-12-13'
  expect:
  - generate a new RoleBinding or ClusterRoleBinding resource
  - synchronize property
  - generate existing
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/mutate/
  title: Mutate Rules (Kyverno)
  checked: '2026-12-13'
  expect:
  - Mutations using patchesJson6902 which match on Pods are not translated to higher-level Pod controllers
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
A software company creates namespaces through a central service catalog. Each new namespace needs a standard `ResourceQuota` and a `NetworkPolicy` before an application team deploys workloads. The platform group wants Kyverno to create those support objects from an approved policy definition. They also need to decide whether later edits to generated objects should be preserved or corrected automatically.
:::

## What you need to know

### Mutation and generation solve different problems

A mutate rule changes a matching resource. It is useful when an admitted object needs a field added or adjusted, such as setting a default label or image pull behavior. Mutation occurs before validation, so validation should test the resulting object rather than reject the value the policy itself supplies. A patch can use strategic merge behavior or JSON Patch, according to the policy API and supported rule type.

A generate rule creates another Kubernetes resource in response to an eligible event or from a policy applied to existing trigger resources. A namespace can trigger creation of a quota or network policy. This is a relationship between a source or trigger resource and a generated resource. It is not simply another way to edit fields on the submitted object.

Generation has two useful source patterns. `data` defines the resource content in the rule. `clone` copies an existing ConfigMap or Secret as the source. These sources are mutually exclusive within one rule. Choose `data` when the desired object is a fixed policy-owned template. Choose `clone` when an existing object is the approved source of copied content and synchronization behavior is understood.

### Trigger behavior and existing resources

Standard generate rules react to admission events such as creation of a namespace. Generate-existing behavior can apply to preexisting trigger resources. This distinction matters when a policy is introduced to a cluster that already has many namespaces. A policy intended only for future namespaces will not automatically answer the separate question of how to populate existing namespaces unless the supported generate-existing behavior is configured.

Generation is handled by Kyverno's background controller. The controller service account needs permission to create or update the target resource kinds. A policy may be syntactically valid and still fail operationally if the controller lacks the required RBAC. Kyverno can report insufficient permissions when installing the rule or policy. Verify permissions and generated outcomes in a nonproduction namespace before broad rollout.

### Synchronization and ownership

With `synchronize: true`, Kyverno keeps the generated resource in sync with its source. Changes to the source can propagate. Manual edits to the generated object can be reverted, and if the trigger stops matching or is deleted, the synchronized generated resource can be removed. This behavior creates a clear desired-state relationship, but it can surprise an operator who expects an emergency manual edit to persist.

Leave synchronization disabled when the generated object is intended as a one-time copy or will be independently managed after creation. That choice trades automatic correction for reduced coupling. Document who owns each field and what happens when the source changes. In cases where another controller must manage fields on the generated object, the documentation describes server-side apply support through `spec.useServerSideApply`. Confirm the exact API and version behavior before enabling it in a production policy.

### Comparison

| Policy behavior | Changes | Typical use | Lifecycle question |
|---|---|---|---|
| Mutate | The matched resource itself | Add a default or normalize a field | Will validation accept the mutated result? |
| Generate with `data` | A new resource from rule-defined content | Standard namespace baseline | Who can update the generated resource? |
| Generate with `clone` | A copy based on an existing ConfigMap or Secret | Replicate an approved shared object | Which source is authoritative? |
| Synchronized generation | Keeps the generated resource tied to its source and trigger | Continuously enforced baseline | What happens when the trigger changes or disappears? |

## How it works in practice

The platform team chooses a generated quota with `data` because its limits belong to the reviewed policy. The following legacy `ClusterPolicy` example shows the essential shape. Kyverno documentation marks this policy family as deprecated in favor of newer policy types, so teams should use the current recommended API for new deployments and adapt the example to the installed version.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: namespace-baseline
spec:
  rules:
    - name: create-team-quota
      match:
        any:
          - resources:
              kinds:
                - Namespace
      generate:
        apiVersion: v1
        kind: ResourceQuota
        name: team-default
        namespace: "{{request.object.metadata.name}}"
        synchronize: true
        data:
          spec:
            hard:
              requests.cpu: "8"
              requests.memory: 16Gi
```

Before applying it, the team checks several details. The target namespace is derived from the triggering Namespace name. The generated object name is stable within that namespace. The quota fields fit the cluster's workload profile. The controller identity has permission to create and update ResourceQuota objects. The policy selector does not match system namespaces that have separate ownership. A test namespace confirms the expected object appears.

The rollout uses controlled stages. First, create a disposable namespace that matches the selector. Second, observe the policy and controller events, then inspect the generated quota with `kubectl get resourcequota -n <namespace>`. Third, verify that an attempted manual change behaves as expected under synchronization. Fourth, update the reviewed policy source and confirm that the intended change propagates. Finally, test deletion or loss of the trigger in a disposable environment so the team understands cleanup behavior before relying on it.

For preexisting namespaces, plan separately. Use the supported generate-existing option for the installed policy API, or follow the vendor's current migration guidance. Inventory the namespaces first and exclude those with bespoke ownership. A bulk change can create objects across many teams, so use a maintenance window, alert owners, and monitor controller capacity. The policy itself should live in version control with review and rollback instructions.

Mutation is the better tool for a default on an incoming Pod. For example, a mutate rule can set `imagePullPolicy` on matching containers, then validation evaluates the modified Pod. Generation is the better tool when the namespace itself needs a distinct ResourceQuota object. Keeping these cases separate helps reviewers reason about the affected object and the controller permissions needed.

:::predict A namespace creation triggers a generated `ResourceQuota` with `synchronize: true`. Minutes later, an operator raises the quota manually during an incident, and a subsequent policy reconciliation restores the earlier values. The namespace still exists and the source policy data is unchanged. Which ownership behavior explains the observation, and what should the incident owner do next?
Synchronized generation keeps the generated resource tied to the policy source and trigger. A manual edit to the generated quota can therefore be overwritten by reconciliation. The evidence does not indicate that namespace creation failed or that the policy source changed. Check the generated resource's current values, policy rule, synchronization setting, and controller status. Record the required temporary capacity change through the approved policy or source-of-truth change process, with an expiry or rollback plan, instead of repeatedly editing the generated object. If the quota is intended to become independently managed after creation, review whether synchronization should be disabled and assess the consequences before changing it. Verify the resulting resource and workload behavior after the authorized change.
:::

:::warning Common pitfalls
- **Using mutate to create a separate object.** Mutation edits the matched resource; use generation for supporting resources.
- **Expecting a rule for new triggers to cover old namespaces.** Plan generate-existing evaluation or a controlled migration.
- **Enabling synchronization without lifecycle review.** It can revert manual edits and remove output when the trigger no longer matches.
- **Using `data` and `clone` together.** They are alternative source forms in one generate rule.
- **Ignoring controller RBAC.** Confirm the background controller can create the target kind and namespace-scoped object.
- **Applying a deprecated policy example unchanged.** Check the current policy API and version guidance before creating a production resource.
:::

:::exam-lens Exam focus
- Choose mutation when the matching resource itself needs a field changed.
- Choose generation when a trigger should cause creation of a separate resource.
- Distinguish rule-defined `data` from a cloned source object.
- Explain standard generation versus behavior for preexisting trigger resources.
- Predict synchronization effects on source changes, manual edits, and trigger deletion.
:::

## Summary

- Mutate rules modify a matching resource, while generate rules create another resource.
- Generate rules can respond to admission events or cover existing trigger resources when configured.
- `data` and `clone` are alternative generation sources.
- Synchronization maintains a desired relationship and can revert or remove generated output.
- Kyverno's background controller needs permissions for generated resource types.
- Validate policy API version, scope, ownership, RBAC, and lifecycle in a disposable namespace first.
