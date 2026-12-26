---
id: kca-l-025
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-5.8
lang: en
title: CEL expressions in Kyverno policies
summary: Use Common Expression Language expressions to validate Kubernetes objects with current Kyverno policy APIs.
origin: ai-draft
status: draft
sources:
- url: https://kyverno.io/docs/policy-types/overview/
  title: Policy Types Overview
  checked: '2026-12-13'
  expect:
  - Common Expression Language (CEL)
  - ValidatingPolicy
- url: https://kyverno.io/docs/policy-types/validating-policy/
  title: ValidatingPolicy
  checked: '2026-12-13'
  expect:
  - validations
  - expression
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
---

:::brief Scenario
A regional health provider is standardizing workload labels after an audit found that teams used different names for the same cost center. The platform team wants new Deployments to carry a nonempty `cost-center` label, but the rule must not reject unrelated resources or silently accept missing metadata. The team will first validate the expression against representative manifests, then roll it out through its reviewed policy delivery process.
:::

## What you need to know

### CEL is an expression language inside a policy API

Common Expression Language, or CEL, is used by current Kyverno policy types to express validation and other policy behavior. A CEL expression is evaluated against an object or request context supplied by the policy type. CEL supplies operators and functions for checking values, while the policy resource supplies the selection and action around that expression. Do not confuse the language with the entire policy: an expression alone does not choose which objects should be evaluated or whether a failed evaluation blocks admission.

Kyverno's current policy overview lists `ValidatingPolicy`, `MutatingPolicy`, `GeneratingPolicy`, `DeletingPolicy`, and `ImageValidatingPolicy` as policy types using the `policies.kyverno.io/v1` API. A `ValidatingPolicy` is the appropriate current type when the task is to assert that an object meets a condition. A legacy `ClusterPolicy` can also contain validation rules, but its rule authoring has its own structure and variable conventions. Read the API version and `kind` before applying a syntax example from documentation.

### Separate selection, expression, and failure action

A policy has three related decisions. Selection identifies the resources and operations that are in scope. The CEL expression describes the condition those selected objects must satisfy. The policy's validation action determines how a noncompliant request is handled. Treating these as separate pieces makes a policy easier to review. A correct expression can still cause harm if selection is too broad or a rollout immediately denies a large class of requests.

In the label scenario, the desired condition is that a Deployment's metadata labels contain a nonblank `cost-center` value. The policy should match Deployments in the intended environment. A test set should include a valid label, a missing labels map, a missing key, and a whitespace-only value. These edge cases matter because YAML objects can omit optional fields entirely. An expression should account for absent fields in a way supported by the policy's CEL environment.

### CEL expressions are typed and composable

CEL expressions use boolean logic to return a result that a policy can interpret. Equality, membership, comparisons, and logical conjunction or disjunction make concise checks possible. Expressions should be small enough to explain during review. A long expression that mixes resource selection, defaulting, and multiple unrelated controls is difficult to test and diagnose.

When a field may be absent, do not assume that a direct field dereference behaves like reading a populated example. Use the CEL presence or optional-value patterns documented for the installed Kyverno API version. This is especially important when checking nested fields such as `metadata.labels`. A policy author should validate both the expression syntax and behavior using the versioned documentation and local test fixtures before cluster rollout.

### Current CEL policies and legacy policy authoring differ

Kyverno documentation retains older `ClusterPolicy` guides for existing installations. Those guides describe `{{ }}` variable substitution and JMESPath in many rule locations. Current CEL policy resources instead express logic as CEL expressions in the relevant fields. These approaches solve related policy problems, but their syntax and data model are not interchangeable. Copying a legacy variable expression into a current `ValidatingPolicy` can produce an invalid manifest or a condition that does not mean what the author intended.

| Authoring context | Expression approach | Review check |
|---|---|---|
| Current `ValidatingPolicy` | CEL in validation expression fields | Confirm the `policies.kyverno.io/v1` schema and expression context |
| Legacy `ClusterPolicy` | Rule structure with Kyverno variables and JMESPath where documented | Confirm legacy API version and variable substitution behavior |
| Kubernetes selection | Match or match-condition configuration | Verify only intended kinds, namespaces, and operations are selected |
| Enforcement | Validation action or enforcement settings | Choose audit or denial behavior appropriate to rollout stage |

### Testing is part of expression design

A syntactically valid expression can have an incorrect scope or miss an edge case. Build a small test matrix from the policy statement. For a required label, test a normal Deployment with the label, a Deployment without it, an empty string, and a non-Deployment. Add cases for namespace exclusions or operations if the selection logic uses them. Tests should make expected pass and fail outcomes explicit.

The policy should also have a message that tells an operator how to repair the object. A message such as “set metadata.labels.cost-center to the approved cost center” is actionable. Avoid messages that expose internal implementation details or merely say “validation failed.” When the policy is initially introduced, a nonblocking audit mode can show likely impact. After teams have corrected existing configurations and reviewed report results, the owners can decide whether to enforce denial for future admission.

## How it works in practice

The platform team starts with a `ValidatingPolicy` that targets Deployments. The following illustrates the expression responsibility, not a complete manifest for every Kyverno release. The match conditions, failure behavior, and field schema must be checked against the installed release's reference before use.

```yaml
apiVersion: policies.kyverno.io/v1
kind: ValidatingPolicy
metadata:
  name: deployment-cost-center
spec:
  validationActions:
    - Audit
  matchConstraints:
    resourceRules:
      - apiGroups: [apps]
        apiVersions: [v1]
        operations: [CREATE, UPDATE]
        resources: [deployments]
  validations:
    - expression: >-
        has(object.metadata.labels) &&
        'cost-center' in object.metadata.labels &&
        object.metadata.labels['cost-center'].size() > 0
      message: Set a nonempty cost-center label on the Deployment.
```

The example shows the logical test: labels must exist, the key must exist, and its value must not be empty. If whitespace-only values are prohibited, add a trimming or format rule supported by the CEL environment and test it explicitly. Do not claim that a simple length check rejects whitespace. The expression is deliberately limited to one requirement so the team can add a separate expression for an approved-value list if needed.

The author saves the manifest in the platform policy repository and runs the project's schema and policy validation steps. They apply it first to a nonproduction cluster or use the documented Kyverno CLI test workflow with representative resource manifests. They inspect a passing object and each negative case. They also verify that a ConfigMap and a StatefulSet are outside the target selection. If the policy schema or CEL environment rejects an expression function, the author consults the current reference rather than guessing a replacement.

Next, the team deploys the policy with audit behavior and watches the generated results and relevant admission telemetry. Reports can reveal existing noncompliant Deployments, but they are not a historical record of every attempted request. Once the responsible application teams have remediated the existing workloads, the platform owner reviews the change and considers whether denial should be enabled. That decision belongs in a controlled change with a rollback plan.

:::predict A CEL validation rejects a Deployment that the team believes is compliant. The request evidence shows the label value is the string `"true"`, while the expression compares the field with boolean `true`; a second test with the label absent produces an evaluation error. What should be corrected first?
Treat the two observations separately. The label is a string, so compare it with the string value expected by the Kubernetes object rather than a boolean. The absent-field case needs a guarded expression or a deliberate missing-field rule so evaluation remains defined. Reproduce both requests in policy tests, inspect the validation action and match scope, then verify the resulting pass or fail state. Do not weaken the rule globally to silence an expression error. Keep the condition typed to the actual object schema and cover absent and present values.
:::

:::warning Common pitfalls
- **Mixing CEL with legacy variable syntax.** Check the policy `apiVersion` and `kind`, then use the matching authoring guide.
- **Assuming the expression selects resources.** Keep resource matching explicit and test out-of-scope kinds.
- **Dereferencing optional fields blindly.** Test absent maps and keys, and use documented presence patterns.
- **Treating a nonempty check as a format check.** Add separate validation for whitespace, allowed values, or naming conventions.
- **Starting with denial on a broad policy.** Measure impact in audit mode and stage enforcement after remediation.
- **Trusting a successful parse as proof of behavior.** Evaluate positive, negative, and scope-boundary fixtures.
:::

:::exam-lens Exam focus
- Recognize CEL as the expression language used by current Kyverno policy types.
- Select a validating policy for an assertion about a Kubernetes object.
- Distinguish CEL expressions from legacy JMESPath variable substitution.
- Explain why resource matching and enforcement behavior are separate from expression logic.
- Identify missing-field cases that need explicit testing.
:::

## Summary

- Current Kyverno policy APIs use CEL for policy expressions.
- A validating policy expresses conditions that selected objects must satisfy.
- Resource selection, expression logic, and failure behavior are separate design decisions.
- Legacy `ClusterPolicy` examples use different authoring conventions.
- Test absent fields and scope boundaries as well as ordinary objects.
- Roll policy enforcement out only after reviewing observed impact.
