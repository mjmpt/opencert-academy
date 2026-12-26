---
id: kca-l-002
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
title: Choose and reason about rule actions
summary: Map an operational requirement to a Kyverno rule action and reason about scope, evaluation order, and policy
  API generation.
sources:
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/overview/
  title: ClusterPolicy Overview (Kyverno)
  checked: '2026-12-13'
  expect:
  - Each rule can contain only a single
  - mutation rules are applied before validation rules
- url: https://kyverno.io/docs/policy-types/overview/
  title: Policy Types Overview (Kyverno)
  checked: '2026-12-13'
  expect:
  - Kyverno uses
  - All policy types below use
---

:::brief Scenario
A managed Kubernetes provider team receives two requests: add a standard cost-center label to newly created workloads, and reject a workload whose image is outside the approved registry. The administrator must explain why these are different policy rules, how Kyverno evaluates policy resources, and what should be verified before a policy change reaches a cluster. The key is to map each requested outcome to one rule action and then review the scope and evaluation sequence.
:::

:::predict KCA case: A namespace owner asks to add a missing label automatically, while a separate control must reject workloads that omit a required security setting. Evidence: the label can be added during admission, but the security setting must be present in the submitted object and violations must fail. Which actions fit these two distinct requirements?
Use mutation for the label that Kyverno can add, then use validation to evaluate the resulting resource against the required security setting. Keep the two responsibilities explicit, since a rule has one action. Verify the supported policy API and ordering for the installed release. Do not select generate because the request concerns the submitted workload, not creation of a separate resource. Do not use audit when the stated requirement is to reject a violation.
:::

## What you need to know

### A rule expresses one kind of operation

A Kyverno rule combines resource selection with an operation. In the legacy ClusterPolicy model, the rule contains a `match` declaration, optionally an `exclude` declaration, and exactly one of `validate`, `mutate`, `generate`, or `verifyImages`. These actions have different purposes. Validation checks whether a resource satisfies a condition. Mutation changes resource data. Generation creates or clones another resource in response to a trigger. Image verification checks image identity evidence such as signatures or attestations according to the configured verification rule.

The action should follow the desired outcome. If a ticket says “reject a noncompliant request,” validation is the likely action, but the configured failure behavior still matters. If it says “fill in a missing label,” mutation is the relevant action. If it says “create a related configuration object when a namespace appears,” generation may fit. If it says “accept images only from a trusted source with verifiable provenance,” image verification is the relevant area. A policy cannot infer intent from a vague business statement. The author should state the resource, condition, and desired response before writing YAML.

### Rules are evaluated in context

A rule is evaluated only for resources selected by its match criteria and not removed by its exclusions. Resource selection is part of correctness. A namespace wildcard can include future namespaces; a label selector can change its reach when teams edit labels. Use selectors whose ownership and lifecycle are understood. If one set of workloads must be exempt, document the reason and the narrowest approved exception. Avoid broad exceptions that become a permanent bypass.

For admission, Kyverno receives validating and mutating admission webhook callbacks from the Kubernetes API server. Mutation rules are applied before validation rules, which can allow validation to check the mutated result. This ordering is useful when a mutation supplies a default that validation then requires. It does not mean every policy is a single ordered pipeline: there is no general ordering across separate policies. All matching rules are considered. If a mutation or generation dependency exists, arrange and test it intentionally rather than relying on resource file order across policies.

Validation rules contribute pass or fail outcomes. A passing rule does not neutralize a failing one. This is why a good policy set separates concerns and uses meaningful names and messages. A clear validation message lets the workload owner correct the manifest without exposing internal implementation details. An action that changes data should be reviewed for side effects, especially if it might overwrite a value the developer intentionally supplied.

### Separate rule logic from policy scope

Policy kind defines a boundary. A namespaced policy is scoped to its namespace. A cluster-wide policy can select resources across namespaces. Neither choice replaces the need for precise match rules. A cluster-wide policy with a narrow match can have a smaller practical effect than a poorly scoped namespaced policy, while a broad selector can surprise a cluster owner. Review both the object boundary and the match criteria.

The current Kyverno documentation also presents CEL policy types under `policies.kyverno.io/v1`, including validating, mutating, generating, deleting, and image validating policies, plus namespaced variants. These policy types have their own fields and references. Use their documentation instead of translating legacy fields by intuition. The schemas are not interchangeable, so plan conversions with the migration and upgrade guidance.

### Configuration should be testable

A maintainable policy has a narrow purpose, readable names, clear selection, and tests for success, failure, and scope boundaries. Inspect the resulting object after mutation; check both the result and admission behavior after validation; verify the trigger and lifecycle after generation; and include representative image references and evidence for verification. Syntax validity does not prove correct behavior.

Store policy changes in version control and validate them against the installed Kyverno API. Rehearse effects in a nonproduction cluster or pipeline. If a policy does not run, investigate resource matching and controller health before weakening it. If it blocks unexpectedly, inspect the matched resource and rule result before adding an exception.

## How it works in practice

The team decomposes its requests. The cost-center label belongs to a mutation rule because the desired result is to alter an object. The approved-registry condition belongs to a validation rule because the desired result is to accept or reject an object based on its image. A simplified legacy policy can show the separation, though actual patterns must be verified for the deployed Kyverno release:

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: workload-baseline
spec:
  validationFailureAction: Enforce
  background: true
  rules:
    - name: add-cost-center
      match:
        any:
          - resources:
              kinds:
                - Pod
      mutate:
        patchStrategicMerge:
          metadata:
            labels:
              +(cost-center): platform
    - name: validate-image-registry
      match:
        any:
          - resources:
              kinds:
                - Pod
      validate:
        message: "Use an image from the approved registry."
        pattern:
          spec:
            containers:
              - image: "registry.example.internal/*"
```

This illustrates two rules, each with a distinct action. In admission processing, the mutation is applied before validation, but the validation here checks image data and does not depend on the added label. The `Enforce` setting makes the intended response explicit for the legacy validation example. Confirm the current field name and semantics in release-specific documentation before applying; configuration fields evolve, and newer CEL policy types use different schemas.

The example is intentionally not a complete organization policy. It does not cover init containers, ephemeral containers, namespace exceptions, image pull aliases, or the team's full registry naming rules. Those omissions are deliberate prompts for requirements gathering, not implicit claims that those cases are covered. Before enabling it, decide which container lists are in scope and how the pattern should handle approved mirrors. Test each case in policy fixtures and against the actual API version.

The change review can use a small matrix:

| Test resource | Expected selection | Expected behavior |
|---|---|---|
| Pod with approved image | Selected | Cost-center label is added and validation passes |
| Pod with unapproved image | Selected | Validation fails and enforcement follows configured mode |
| Pod in an excluded namespace | Not selected | Neither rule changes nor validates it |
| Pod with an existing cost-center label | Selected | Confirm whether mutation preserves or replaces it as designed |

During rollout, first verify matching with representative manifests and inspect the policy result. If the cluster's policy design supports an audit phase, use its documented configuration and observe reports before moving to enforcement. Keep rollback steps available, including how to restore a prior policy manifest and how to identify requests affected by a change. Do not use a broad exception as an emergency substitute for determining which rule caused a failure.

## Comparison

| Action | Typical goal | What to verify |
|---|---|---|
| `validate` | Check and optionally enforce a requirement | Failure behavior, message, and pass/fail examples |
| `mutate` | Change a matching resource | Whether supplied values are preserved or replaced |
| `generate` | Create or clone a related resource | Trigger, generated object, and lifecycle behavior |
| `verifyImages` | Check image signatures or attestations | Trust configuration and representative image evidence |
| CEL policy type | Use the newer policy API family | Its API group, schema, release support, and migration guidance |

```oca-lab
{
  "id": "kca-002-branch",
  "type": "branch",
  "title": "Select a Kyverno action from the requirement and evidence",
  "start": "action-evidence",
  "nodes": {
    "action-evidence": {
      "prompt": "The label is absent on incoming Pods and can be added at admission. A second rule must reject a Pod missing a required security setting. Which action mapping should the change use?",
      "choices": [
        {
          "label": "Use mutation to add the label, then validation to reject the missing required setting.",
          "outcome": "The proposed actions match the two requirements.",
          "verdict": "best",
          "explain": "Mutation changes the admitted object; validation checks a requirement and can reject a violation.",
          "next": "action-check"
        },
        {
          "label": "Use generation for the label and audit for the required setting.",
          "outcome": "The selected actions do not meet the stated behavior.",
          "verdict": "avoid",
          "explain": "Generation concerns a separate resource, and audit does not reject the violating request."
        }
      ]
    },
    "action-check": {
      "prompt": "The release documentation confirms the selected policy API supports these actions, and the test request shows the label is added before validation evaluates the resource. What should the reviewer approve?",
      "choices": [
        {
          "label": "Approve after recording a staging test for both the changed label and a rejected invalid Pod.",
          "outcome": "Both desired outcomes have direct evidence.",
          "verdict": "best",
          "explain": "Verify the mutation result and the validation denial in the target release before promotion."
        },
        {
          "label": "Approve based only on the YAML action names because the API accepts the policy.",
          "outcome": "The evidence is incomplete.",
          "verdict": "avoid",
          "explain": "API acceptance does not demonstrate runtime behavior for the two requirements."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing an action from a vague ticket.** Define the expected resource change or decision before selecting an action.
- **Assuming validation always blocks.** Confirm the failure mode and admission behavior explicitly.
- **Putting two actions in one legacy rule.** Use separate rules, each with one action declaration.
- **Depending on cross-policy ordering.** Kyverno does not promise a general ordering across policies. Test dependencies and design them deliberately.
- **Ignoring mutation side effects.** Test existing values as well as missing values to verify preservation behavior.
- **Applying legacy fields to a CEL policy.** Identify the API group and use the matching documentation and schema.
:::

:::exam-lens Exam focus
- Match a requested policy outcome to validate, mutate, generate, or image verification.
- Read a rule as selection criteria plus one action declaration.
- Explain that admission mutation occurs before validation and that separate policies do not have a general order.
- Distinguish cluster-wide and namespaced scope from the narrower rule match.
- Recognize the newer CEL policy API family and avoid mixing its schema with legacy ClusterPolicy syntax.
:::

## Summary

- Different operational outcomes require different rule actions.
- Each legacy rule has one action and a resource-selection condition.
- Admission mutation precedes validation, but do not assume ordering across separate policies.
- Policy scope, match conditions, exceptions, and failure behavior all affect production impact.
- Test positive, negative, and out-of-scope examples against the target Kyverno release.
