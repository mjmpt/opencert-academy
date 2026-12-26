---
id: kca-l-001
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-1.1
lang: en
origin: ai-draft
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
title: Read Kyverno policies and rules
summary: Read a Kyverno policy as a scoped collection of rules, each with resource selection and one declared action.
sources:
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/overview/
  title: ClusterPolicy Overview (Kyverno)
  checked: '2026-12-13'
  expect:
  - A Kyverno ClusterPolicy contains a list of rules.
  - Each rule consists of a match declaration
- url: https://kyverno.io/docs/guides/applying-policies/
  title: Applying Policies (Kyverno)
  checked: '2026-12-13'
  expect:
  - On installation, Kyverno runs as a dynamic admission controller in a Kubernetes cluster.

---

:::brief Scenario
A regional healthcare software team has received an audit finding: new workloads sometimes arrive without the required owner label, while a separate set of workloads must remain unchanged during a migration. The platform administrator needs to explain how Kyverno policies and rules express these controls, and how the team can scope evaluation before enforcement. The example uses a cluster-wide policy to validate an owner label on selected Pods.
:::

:::predict KCA case: A Deployment request is rejected after a team adds a rule intended only for Pods. Evidence: the rule matches kind Pod, the request kind is Deployment, and the rule has a validate action with a deny condition. Which part of the rule explains why this request is outside its scope?
The match declaration is the first explanation to test. It selects Pods, while the rejected request is a Deployment. A validate action describes what happens to a matching request when the condition is evaluated. It does not expand the selected resource set. Check the admission event and the complete rule before changing the condition. If another rule matches Deployments, that rule may explain the denial. The observed message alone does not establish that the Pod rule caused it.
:::

## What you need to know

### Policy as a collection of rules

A Kyverno policy is a Kubernetes resource that groups related policy rules. In the current policy model, the cluster-wide legacy resource is `ClusterPolicy`, while a namespaced legacy resource is `Policy`. The newer CEL policy types have separate names such as `ValidatingPolicy` and `NamespacedValidatingPolicy`. Do not infer the resource kind from the word “policy” alone. Read the API group and kind in the manifest, because Kyverno supports more than one policy API family and the documentation version matters.

For this objective, a useful mental model is: a policy sets scope and groups rules; each rule identifies resources and declares one operation. In a ClusterPolicy, a rule has a `match` declaration, may have an `exclude` declaration, and has one action declaration such as `validate`, `mutate`, `generate`, or `verifyImages`. A rule cannot combine multiple action declarations as sibling actions. If the requirement says to add a label and also reject a missing owner value, express those as separate rules or policy resources using the correct supported policy type. This makes each behavior easier to review and test.

### Match, exclude, and action

`match` answers which resources are candidates for the rule. Selectors can scope by resource kinds, namespaces, names, labels, or other supported criteria. A match is a filter, not an action. `exclude` removes otherwise matching candidates. The action declaration then describes what Kyverno should do with a candidate: validate its contents, mutate it, generate another resource, or verify its image. A very broad match can have a large operational impact even when the action is simple, so review scope and behavior independently.

The word “rule” does not guarantee that the request will be blocked. For legacy validation rules, enforcement depends on policy settings such as the failure action. A validation rule can report a result during background evaluation without rejecting an admission request. A team should therefore ask both “what resources match?” and “what happens when the check fails?” before describing a policy as a gate. A report-oriented posture can reveal unexpected matches before controlled enforcement.

### Policy boundaries and ordering

A namespaced Policy applies within its own namespace. A ClusterPolicy can apply to matching resources across namespaces. That boundary is consequential: a shared cluster policy can affect teams that do not own its YAML file. Assign clear ownership and use narrow resource selectors where possible. A namespaced policy cannot override a cluster-wide policy. Use the approved exception process or ask the cluster policy owner to revise the rule.

Kyverno evaluates the rules in a policy in their defined order, but there is no general ordering guarantee across separate policies. During admission, mutation rules run before validation rules. That allows validation to examine an object after Kyverno mutation has run. If a mutate or generate rule depends on another rule, place the dependent rules in a deliberate order where supported and test the behavior. Validation rules express pass or fail conditions; they do not rewrite the object or cancel another validation result. The policy resource is a logical grouping, not a transaction that automatically coordinates unrelated policies.

### Keep the API generation clear

Kyverno documentation describes both established policy resources and newer CEL-based policy types. Their syntax and capabilities are not interchangeable. Before copying a manifest, identify the installed Kyverno version, the resource API version, and whether the intended policy type is available in that release. A manifest with a valid-looking `kind` can still be rejected if its CRD is absent or its API version is unsupported. In production, keep examples pinned to the cluster's supported release documentation and review upgrade notes before changing policy APIs.

When reading a manifest, identify its API group and kind first. A `policies.kyverno.io/v1` `ValidatingPolicy` needs its CEL reference; a `kyverno.io/v1` `ClusterPolicy` uses the corresponding legacy reference. This walkthrough uses the latter only to illustrate policy and rule structure, not to recommend a new deployment on a deprecated API.

## How it works in practice

The administrator first translates the ticket into a condition: selected Pods in application namespaces must have a non-empty `owner` label. The policy should report or enforce that validation according to the rollout decision. For a legacy ClusterPolicy example, a rule can be shaped as follows:

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: require-owner-label
spec:
  validationFailureAction: Audit
  background: true
  rules:
    - name: check-owner-label
      match:
        any:
          - resources:
              kinds:
                - Pod
              namespaces:
                - apps-*
      validate:
        message: "Set a non-empty owner label on the Pod."
        pattern:
          metadata:
            labels:
              owner: "?*"
```

This example illustrates the relationship between the resource and its rule. `metadata.name` identifies the policy. `rules` is a list. The rule has a name, a match block, and one validation action. The match selects Pods in namespaces matching the supplied pattern. The validation checks for a non-empty owner label. The failure action is explicitly set to Audit so the example does not silently imply that an audit finding immediately blocks admission. Confirm field names and behavior against the exact Kyverno version deployed, especially where newer releases introduce alternatives or deprecations.

Before applying it, review the match scope. If a production namespace is excluded from rollout, add the exception to the selector or use an explicit exclude supported by the selected rule syntax. Do not rely on a namespace name that happens to be absent today. A future namespace may match the wildcard. The policy owner should decide whether the scope is intentionally open-ended, and the change review should include sample resources from both in-scope and out-of-scope namespaces.

Review the supported CRD and release, state the match and exclude scope in plain language, identify the single action, and confirm what failure means. Test matching and nonmatching resources, then record ownership, rollout posture, and rollback steps.

For example, the team can test one Pod with `metadata.labels.owner: payments` and one Pod without that key. Also test a Pod in a namespace outside the match. The first should satisfy the validation, the second should produce a policy result, and the third should not be selected. These cases distinguish a correct condition from a correct scope. A policy that reports the right failure on an unintended workload is still a production defect.

## Comparison

| Resource or section | Responsibility | Review question |
|---|---|---|
| Policy kind and API version | Selects the Kyverno resource model | Is this API supported by the deployed release? |
| `match` | Selects candidate resources | Which kinds and namespaces are in scope? |
| `exclude` | Removes candidates from the selected set | Which otherwise matching resources are intentionally omitted? |
| Action declaration | Validates, mutates, generates, or verifies | What happens to a matching resource? |
| Failure behavior | Determines the effect of an unsuccessful validation | Does the request report or get rejected? |

:::warning Common pitfalls
- **Treating a policy and a rule as synonyms.** The policy groups rules. Read the nested rule fields to understand the behavior.
- **Assuming every validation blocks admission.** Check the configured failure behavior and whether evaluation occurs during admission or a background scan.
- **Combining several action types in one rule.** A rule has one action declaration. Separate behaviors into clear rules and test their ordering needs.
- **Assuming a namespaced Policy overrides a ClusterPolicy.** It does not cancel cluster-wide behavior. Use the approved exception or policy-owner workflow.
- **Copying syntax across API generations.** Confirm the kind, API group, CRDs, and version-specific docs before reuse.
- **Reviewing behavior but not scope.** Test both selected and unselected resources. Broad matching can cause a valid rule to affect unrelated teams.
:::

:::exam-lens Exam focus
- Explain that policies are logical collections of rules, and each rule has a selection and an action.
- Distinguish `match` and optional `exclude` from the rule's validate, mutate, generate, or image verification behavior.
- Identify the difference between namespaced and cluster-wide policy scope.
- Recognize that API group, kind, and Kyverno release determine which syntax applies.
- Explain why validation failure behavior must be checked before calling a policy an admission gate.
:::

## Summary

- A policy groups related rules and establishes a resource scope.
- A rule selects candidates with `match`, may narrow them with `exclude`, and declares one action.
- Cluster-wide and namespaced resources have different boundaries, and a local policy does not override a cluster policy.
- Mutation happens before validation during admission, while cross-policy ordering is not generally guaranteed.
- Confirm API generation and release support, then test matching and nonmatching examples before rollout.
