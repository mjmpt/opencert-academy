---
id: kca-l-018
exam: kca
objective_ids:
- kca-5.1
lang: en
title: Validation rules and preconditions
summary: Build validation checks that select the right resources, state a clear requirement, and evaluate only when
  relevant.
origin: ai-draft
sources:
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/validate/
  title: Validate rules (Kyverno)
  checked: '2026-12-13'
  expect:
  - The behavior of how Kyverno responds to a failed validation check is determined by the failureAction field
  - For more advanced processing using tripartite expressions (key-operator-value), define a deny element in the validation rule
- url: https://kyverno.io/docs/policy-types/cluster-policy/preconditions/
  title: Preconditions (Kyverno)
  checked: '2026-12-13'
  expect:
  - Preconditions consist of one or more expressions
  - When preconditions are evaluated to an overall TRUE result, processing of the rule body begins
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
A retail company allows teams to create Kubernetes Services, but only `NodePort` Services require a specific external traffic policy. A broad validation would block unrelated ClusterIP services during a release. The cluster administrator needs a rule that first selects Service resources, then checks the relevant field only when the Service type makes the requirement applicable.
:::

## What you need to know

### The validation rule's job

A validation rule compares a resource with a requirement. Kyverno evaluates it when a matching admission request arrives. When the resource satisfies the rule, the request can proceed. When it fails, `failureAction` determines whether Kyverno blocks the request or permits it while reporting the violation. The rule should state a requirement that can be tested and understood by both the platform team and the workload owner.

Validation can use a `pattern` for expected resource structure. This is often clear for required labels, fields, and values. For more complex logic, a `deny` block expresses conditions under which a request should fail. Use the simplest form that describes the actual requirement. A complicated expression is harder to review and more likely to encode an unintended edge case.

### Selection has stages

`match` and `exclude` define the initial population. They select resource kinds and can constrain namespaces, names, labels, and other supported attributes. They do not generally inspect arbitrary values deep in a resource specification. Preconditions provide a later, more specific gate. Kyverno evaluates them after a resource has matched and has not been excluded. The rule body begins only when the preconditions evaluate to an overall true result.

This sequence helps avoid broad validation. First select the resource kind and operational scope. Then use a precondition to decide if the specific object needs the check. For example, select Services, then test whether `spec.type` equals `NodePort`. The validation pattern can then require `spec.externalTrafficPolicy: Local`. A ClusterIP service skips this rule body because the precondition is false; it is not a validation failure.

Preconditions contain expressions with keys, operators, and values. Multiple expressions can be grouped under `all` or `any`. `all` requires every contained condition to be true. `any` needs at least one true condition. Be precise about grouping: a policy that uses `all` for alternatives can accidentally skip resources, while `any` for requirements can allow a resource that meets only one of several mandatory conditions. Kyverno short-circuits evaluation where the result is already determined.

### Values and missing fields

Admission variables can read fields from the incoming object. A missing field needs deliberate handling. If a JMESPath expression expects a list but the resource may omit it, a default can provide a stable empty-list value. Without that, expression evaluation can behave differently from the author's mental model. Test resources with the field present, absent, and set to an unexpected value.

Preconditions are not a replacement for `match` and `exclude`. Use the selector for object identity and broad scope, and use preconditions for finer logic that depends on resource content or context data. This division helps another reviewer understand the policy's reach. It also avoids selecting every resource in the cluster and then hiding most behavior inside a large expression.

### Patterns, deny conditions, and messages

A pattern is suitable when the condition is a required structure or value. A `deny` rule is useful for conditional comparisons, such as rejecting a request when a value crosses a boundary only under a particular circumstance. In either case, provide a message that names the field and the action the user should take. A vague failure message generates support tickets because the resource owner must reverse engineer the policy.

The failure action is separate from the condition itself. A correct pattern can run in Audit or Enforce mode. Keep the distinction visible during reviews. A team discovering current noncompliance may start with Audit, examine reports, and later change to Enforce. The change should be tested because the same condition has a different availability impact when enforcement is enabled.

| Mechanism | Main question answered | Example use |
|---|---|---|
| `match` | Which broad resource set is in scope? | Services in application namespaces |
| `exclude` | Which otherwise matching objects are out of scope? | A controlled system namespace |
| `preconditions` | Does this matched object need this rule body? | Only Services whose type is NodePort |
| `pattern` | Does the resource contain the required form? | Require a label or field value |
| `deny` | Under what condition should the request fail? | Reject a risky value under a defined condition |

## How it works in practice

The retail team needs to require `externalTrafficPolicy: Local` only for NodePort Services. A ClusterPolicy rule uses match for the kind and a precondition for the field value. The validation pattern states the required field.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: nodeport-local-traffic
spec:
  failureAction: Audit
  rules:
    - name: validate-nodeport-trafficpolicy
      match:
        any:
          - resources:
              kinds:
                - Service
      preconditions:
        all:
          - key: "{{ request.object.spec.type }}"
            operator: Equals
            value: NodePort
      validate:
        message: "NodePort Services must set externalTrafficPolicy to Local."
        pattern:
          spec:
            externalTrafficPolicy: Local
```

This policy fragment follows the official precondition example's logic. Check the API version and setting schema against the Kyverno release installed in the target cluster before using it. In particular, do not infer a field spelling from a different release or policy type. The operational design is the important part: resource kind selection, content-dependent precondition, then validation.

Test three cases. First, submit a NodePort Service with `externalTrafficPolicy: Local`; it should pass. Second, submit a NodePort Service with `Cluster`; it should be reported in Audit and would be rejected in Enforce. Third, submit a ClusterIP Service with `Cluster`; it should not enter the validation body because its type does not satisfy the precondition. These cases reveal both false negatives and overbroad enforcement.

The team can use a policy test fixture or a nonproduction cluster. Include a Service with a missing `spec.type` to see how the expression behaves when input is incomplete. If missing values cause a policy evaluation error or unexpected selection, write an explicit guard or use a safe default where supported. Do not assume the API server has filled every optional field at the point where a policy expression runs.

### Review the logical structure

Read a rule in order: what matches, what is excluded, whether preconditions permit the body, and what the body validates. For an `all` block, every precondition must be true. If the policy should apply to either of two environment labels, that alternative belongs in an `any` group or a suitable matching expression. If it must require both a label and a field value, use `all`. Name the rule after the operational condition so policy reports and troubleshooting point toward the right check.

For conditional checks involving context data, keep the source and failure mode clear. A precondition can use variables and JMESPath expressions, and may draw from data retrieved through context. Such a dependency increases the information the rule needs at evaluation time. Confirm the data source access and behavior before relying on it in an admission control path. A validation that cannot evaluate reliably can disrupt writes even when the submitted resource is valid.

:::predict A validation rule should require `spec.containers[*].image` to be present and end in an approved registry path. The policy author reports that a Pod with no containers was denied, while a Pod with one container and an unapproved image passed. The rule has a precondition checking that `request.object.spec.containers` exists; its pattern is nested below `spec.template`; and the manifest is a Pod, not a controller. What should the reviewer inspect first?
The evidence points to two separate logical problems. A Pod's container list is under `spec.containers`, while `spec.template` belongs to workload controller templates. The reviewer should map the rule structure to the actual Pod object and inspect whether the precondition evaluates as intended for an empty or missing list. Then verify that the pattern checks each container image at the right path and that the image value is constrained to the approved registry. Test a compliant Pod, a Pod with a disallowed image, and a Pod with the field absent in a nonproduction namespace. The outcomes should distinguish selection, precondition, and validation rather than infer all three from a denial. Do not broaden the match or add an exception to mask a schema-path error.
:::

```oca-lab
{
  "id": "kca-l-018-validation-logic-branch",
  "type": "branch",
  "title": "Review validation paths and conditions",
  "prompt": "Use the object shape and observed results to separate selection, preconditions, and validation logic.",
  "start": "path",
  "nodes": {
    "path": {
      "prompt": "Evidence: the rule targets Pods. One Pod with no containers was denied. A Pod with one container and a disallowed image passed. The precondition checks whether `request.object.spec.containers` exists, but the pattern is nested under `spec.template`. What is the best first review action?",
      "choices": [
        {
          "label": "Map the pattern to the Pod schema and inspect how the precondition treats missing or empty containers, then test each case separately.",
          "next": "results",
          "verdict": "best",
          "outcome": "The reviewer isolates schema path and condition behavior.",
          "explain": "Pods place containers under spec.containers. A template path may not inspect the Pod being validated. Testing missing, empty, and populated lists distinguishes precondition behavior from the pattern result."
        },
        {
          "label": "Change the policy to audit and assume the disallowed image will be found on the next scan.",
          "verdict": "avoid",
          "outcome": "The incorrect field path remains and the image may still pass.",
          "explain": "Changing the action does not correct a pattern that reads the wrong object path. Audit mode also does not establish that the rule tests the intended value."
        }
      ]
    },
    "results": {
      "prompt": "Evidence: the pattern now checks each Pod container image at `spec.containers[*].image`. A compliant registry image passes, an unapproved registry image fails, and an absent image field fails. What should be confirmed before rollout?",
      "choices": [
        {
          "label": "Confirm the rule's match and precondition behavior for the intended resource set, then retain these positive and negative cases as controlled rollout evidence.",
          "verdict": "best",
          "outcome": "The validation behavior is tied to scope and repeatable cases.",
          "explain": "Correct value checks still need the intended match and condition semantics. The three outcomes demonstrate accepted, rejected, and missing-field behavior for later comparison."
        },
        {
          "label": "Remove the absent-field test because real workloads are expected to include an image.",
          "verdict": "avoid",
          "outcome": "A relevant edge case is discarded without evidence.",
          "explain": "A required field must be tested when absent. Assuming every submitted object is complete can leave a validation gap."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes validation exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation or Kyverno."
}
```

:::warning Common pitfalls
- **Using `match` for a field deep in `spec`.** Match broad resources, then use a precondition for content-dependent selection.
- **Putting required conditions under `any`.** If every condition is mandatory, use an `all` group.
- **Confusing a false precondition with a failed validation.** A false precondition skips the body; it does not mean the resource violated the validation.
- **Ignoring absent fields.** Test missing and null values, and provide safe expression handling where needed.
- **Using a pattern for every comparison.** Use `deny` conditions when the requirement is conditional logic that a structure pattern does not express clearly.
- **Writing an unhelpful message.** Tell the resource owner which field to change and the accepted value.
:::

:::exam-lens Exam focus
- Explain the order of match, exclude, preconditions, and rule-body evaluation.
- Choose `all` or `any` based on whether conditions are jointly required or alternatives.
- Distinguish pattern-based validation from conditional deny logic.
- Predict the effect of a precondition for matching and nonmatching resources.
- Separate validation criteria from the Audit or Enforce failure response.
:::

## Summary

- Validation rules state resource requirements and use failure action to determine response.
- Match and exclude define broad selection; preconditions add finer gates after selection.
- A false precondition skips the rule body.
- Patterns express required structure, while deny conditions express conditional rejection logic.
- Test expected, violating, unrelated, and incomplete resources before enforcement.
