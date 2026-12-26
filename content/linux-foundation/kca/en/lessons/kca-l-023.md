---
id: kca-l-023
exam: kca
objective_ids:
- kca-5.6
lang: en
title: Patch resources precisely and understand Pod rule auto-generation
summary: Choose JSON Patch or strategic merge based on the change, validate patch paths and operations, and determine
  when Kyverno can derive controller rules from Pod rules.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/policy-types/cluster-policy/mutate/
  title: Mutate Rules
  checked: '2026-12-13'
  expect:
  - A mutate rule can be used to modify matching resources
  - RFC 6902 JSONPatch
- url: https://kyverno.io/docs/policy-types/cluster-policy/autogen/
  title: Auto-Gen Rules
  checked: '2026-12-13'
  expect:
  - automatic generation of policy rules
  - autogen-controllers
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
A platform team supports application teams that create Deployments through GitOps. An admission policy must add a standard annotation to each incoming Pod and a targeted patch must update one key in a ConfigMap without overwriting its other data. The team also wants the Pod rule to cover controller-created Pods, so it needs to know when Kyverno generates controller rules and when it does not.
:::

## What you need to know

### Mutation changes the admitted object

A Kyverno mutate rule changes a matching resource. During admission, the mutation is applied before validation, so a later validation rule can inspect the resulting object. This order matters when one policy standardizes a field and another requires that standard. A validation rule that rejects the old value before considering the mutation would express the wrong desired outcome.

Kyverno supports two mutation styles in the legacy ClusterPolicy API: JSON Patch using RFC 6902 and strategic merge patch. Both describe the desired modification, but they are not interchangeable. Strategic merge expresses a Kubernetes-shaped partial object and supports special anchors for conditional list behavior. JSON Patch expresses ordered operations against explicit paths. Use it when exact array selection or a specific operation is needed.

### JSON Patch operations and paths

The documented Kyverno JSON patch mutation form uses `patchesJson6902`. The supported operations are `add`, `replace`, and `remove`. Each operation applies at a JSON Pointer path. A path such as `/metadata/annotations/platform.example~1owner` selects an annotation whose key contains a slash. JSON Pointer escapes `~` as `~0` and `/` as `~1` within a path component. The slash in an annotation key is part of the key, not another path level.

Operation choice affects behavior. `add` adds a value and can replace an existing object member at the addressed path. For arrays, adding at a numeric index inserts; `/-` appends. `replace` requires the target to exist. `remove` deletes the target. A patch can therefore fail when its assumptions do not match the live object. If a parent object such as `metadata.annotations` is absent, adding a child path may fail because intermediate parents are not automatically created. Prefer a strategic merge patch for simple nested maps when that is clearer, or ensure the target shape exists through an appropriate earlier mutation.

JSON Patch is evaluated in operation order. A later operation sees the result of earlier operations. This is useful for precise transformations, but makes ordering and path correctness important. Keep each patch short and test against representative objects, including missing fields and already-compliant values.

### Strategic merge and JSON Patch comparison

Strategic merge is suited to expressing a partial Kubernetes object. It can merge list entries using Kubernetes merge behavior and Kyverno anchors can conditionally add or match values. JSON Patch is suited to addressing an exact path or array index with an explicit operation. A strategic merge patch does not behave like an arbitrary sequence of pointer operations, and a JSON Patch does not provide Kyverno conditional anchors.

For example, setting a container field by matching an image can be more readable as strategic merge. Updating a particular element in a list at a known path may need JSON Patch. Select based on object semantics, not because one format looks shorter in a small example.

### Auto-generation follows Pod templates

Kyverno can derive rules for supported higher-level Pod controllers from a policy rule that targets Pods. The documented built-in set includes Deployment, DaemonSet, StatefulSet, Job, CronJob, ReplicaSet, and ReplicationController. The controller rule evaluates its Pod template, such as `spec.template.spec` for a Deployment, before the controller creates a Pod.

Auto-generation is not activated when a rule matches Pods along with other kinds. Keep the Pod kind as the only kind in the rule if the intended pattern is to generate controller variants. Kyverno records generated rules under policy status, where administrators can inspect what it derived. An annotation, `pod-policies.kyverno.io/autogen-controllers`, can customize controller targets. Its value can list chosen controllers or be `none` to disable generation.

JSON Patch mutations on Pods are a key exception: Kyverno does not convert them to higher-level controller rules through auto-generation. A policy that needs a JSON Patch on Pods created by Deployments may require explicit controller rules, with paths adjusted for the Pod template. Do not infer that every Pod-only rule automatically covers every controller and every mutation method.

### Scope and field restrictions

A `Policy` is namespaced. A `ClusterPolicy` can match resources across namespaces. Scope should match the administrative boundary: a namespace team can manage a local default, while a cluster-wide standard belongs in a controlled cluster policy. Kubernetes prevents changes to immutable identity fields such as `name`, `namespace`, `uid`, `kind`, and `apiVersion`. A patch cannot bypass these API constraints.

Mutation applies to requests that Kyverno evaluates at admission. Existing resources are not retroactively changed merely because a policy was created. Kyverno has separate mutate-existing behavior for that use case. Keep the operational expectation explicit: admission mutation standardizes future matching requests; reconciliation of stored objects requires a different mechanism.

## How it works in practice

A team wants an annotation on Pods. This simplified example shows JSON Patch syntax and the escaped slash in a label-like key. The team must ensure the annotations map exists or use a merge strategy that creates it.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: add-team-owner
spec:
  rules:
    - name: add-owner-annotation
      match:
        any:
          - resources:
              kinds:
                - Pod
      mutate:
        patchesJson6902: |-
          - op: add
            path: "/metadata/annotations/platform.example~1owner"
            value: "platform"
```

Before deploying, test the policy against a Pod that has an annotations map. Then test a Pod with no annotations map. If the second object fails, revise the design rather than assuming patch application will create all missing parent objects. Review policy status to confirm generated rules. Because this example uses JSON Patch, explicitly account for controller templates if Deployments and Jobs must receive equivalent behavior.

A safe rollout starts in a test namespace. Submit a Pod directly and create a Deployment with a test Pod template. Inspect the admitted Deployment and resulting Pod. Confirm the annotation key and value, then examine policy status and events. Expand the match scope only after the rule handles both expected resource shapes. Since mutation precedes validation, pair it with validation that checks the final standardized value.

For a ConfigMap key, a path might be `/data/maintenance-window`. Use `add` if the key may be absent or present, and `replace` only when the key is guaranteed to exist. For nested content or lists, first confirm whether the resource's schema and the operation semantics match the intended result. A test that checks only the successful case can miss a patch that fails on a newly created object.

## Comparison

| Need | Better fit | Reason |
|---|---|---|
| Set a field in a partial Kubernetes object | Strategic merge | Object-shaped and can use Kyverno anchors |
| Address an exact JSON path or list index | JSON Patch | Explicit operation and path |
| Modify an existing stored object later | Mutate-existing workflow | Admission mutation only handles evaluated requests |
| Apply a Pod pattern to supported controllers | Pod rule with eligible mutation method | Kyverno derives template rules under documented conditions |

```oca-lab
{
  "id": "kca-l-023-evidence-branch",
  "type": "branch",
  "title": "Diagnose the mutation evidence",
  "prompt": "Use the supplied evidence to choose a narrow, verifiable administrative response.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "A GitOps Deployment template lacks `platform.example/owner`. Policy status shows a generated strategic merge controller rule, but no generated JSON Patch rule; direct Pod mutation succeeds. What is the next check?",
      "choices": [
        {
          "label": "Assume the generated rule must exist and repeatedly restart Kyverno without checking policy status.",
          "verdict": "avoid",
          "outcome": "Restarts leave the generated rule unverified.",
          "explain": "The different results map to mutation method support. Policy status and a controlled admission test distinguish generation from controller health."
        },
        {
          "label": "Inspect rule matching and generated rule status, then test the strategic merge rule against a fresh Deployment template and verify admission output.",
          "verdict": "best",
          "outcome": "Policy generation and template behavior are verified from evidence.",
          "explain": "The different results map to mutation method support. Policy status and a controlled admission test distinguish generation from controller health.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "The Deployment still has the old template after policy creation. The generated strategic merge rule is active, but the JSON Patch rule is absent. Which change best provides supported controller coverage while preserving precise path behavior where needed?",
      "choices": [
        {
          "label": "Keep the strategic merge rule for the simple template annotation and write explicit controller variants for the field that requires JSON Patch precision, then test each resource kind.",
          "verdict": "best",
          "outcome": "Coverage is explicit and the patch semantics remain testable.",
          "explain": "JSON Patch Pod rules are not auto-generated. Explicit kinds provide coverage, while existing objects still need a supported reconciliation or resubmission path."
        },
        {
          "label": "Replace the policy with a broad cluster mutation and assume it updates all existing Deployments.",
          "verdict": "avoid",
          "outcome": "The change affects unrelated workloads and still leaves existing templates unverified.",
          "explain": "JSON Patch Pod rules are not auto-generated. Explicit kinds provide coverage, while existing objects still need a supported reconciliation or resubmission path."
        }
      ]
    }
  },
  "trademark": "Illustrative Kyverno administration exercise. Kyverno is a trademark of the Kyverno project. OpenCert Academy is not affiliated with or endorsed by the project."
}
```

:::predict A Deployment submitted by GitOps has no `platform.example/owner` annotation. A Pod-only strategic merge mutation adds the annotation in the template, but a separate Pod JSON Patch rule is not visible in generated controller rules. The controller template remains unchanged. Which evidence points to the cause, and what should be checked before rollout?
The missing generated variant is consistent with the JSON Patch exception to Pod rule auto-generation. First inspect policy status and generated rules, then confirm the mutation method and rule matching. Do not infer that every Pod rule is converted. If controller coverage is required, use an eligible Pod-only strategic merge rule for the template mutation or author explicit controller rules when JSON Patch precision is necessary. Test both a directly created Pod and the Deployment template in an isolated namespace. Confirm the final admitted workload and avoid assuming policy creation retroactively patches existing objects.
:::

:::warning Common pitfalls
- **Treating `replace` like an upsert.** It requires an existing target. Use `add` when the member may be missing, then test both cases.
- **Forgetting JSON Pointer escaping.** A slash in a key must be encoded as `~1`. Verify the resulting key literally.
- **Assuming missing parents appear automatically.** Add parent objects safely or select a patch form that represents the nested map.
- **Expecting JSON Patch Pod rules to auto-generate.** Write explicit controller variants when that mutation method is required.
- **Matching Pod plus another kind and expecting auto-generation.** Keep eligible Pod rules isolated, or write each intended kind explicitly.
- **Expecting policy creation to rewrite stored resources.** Use mutate-existing or another controlled reconciliation process for existing objects.
:::

:::exam-lens Exam focus
- Choose between JSON Patch and strategic merge based on path precision, list behavior, and conditional anchors.
- Recognize `add`, `replace`, and `remove`, including their target-existence implications.
- Explain when Pod policy rules generate controller variants and where those variants appear.
- Identify the JSON Patch exception to automatic controller generation.
- Check scope and immutable fields before proposing a mutation.
:::

## Summary

- Kyverno mutation modifies matching resources, and admission mutation happens before validation.
- JSON Patch uses explicit paths and `add`, `replace`, or `remove` operations.
- Strategic merge expresses partial Kubernetes objects and supports Kyverno anchors.
- Eligible Pod-only rules can generate controller rules, but JSON Patch Pod mutations are not converted.
- Test missing fields, list paths, controller templates, and policy status before expanding scope.
