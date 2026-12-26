---
id: kca-l-003
exam: kca
objective_ids:
- kca-1.2
lang: en
title: Read Kyverno policies as Kubernetes manifests
summary: Identify the YAML fields that define a policy's identity, scope, rule, and validation behavior.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/policy-types/cluster-policy/
  title: Kyverno ClusterPolicy overview
  checked: '2026-12-13'
  expect:
  - A Kyverno ClusterPolicy contains a list of rules
  - Each rule can contain only a single
- url: https://kyverno.io/docs/policy-types/cluster-policy/validate/
  title: Kyverno validation rules
  checked: '2026-12-13'
  expect:
  - The `spec` defines properties of the policy
  - The `match` statement sets the scope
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
A regional health network has started managing Kubernetes controls as code. During a review, an engineer submits a policy that appears to require an owner label, but the policy matches Namespaces while the label is nested under the Pod template. The platform operator must read the manifest structure before deciding whether the rule expresses the ticket correctly.
:::

:::predict KCA case: A reviewed YAML policy appears to target the right namespace, but its test Pod is unaffected. Evidence: metadata.name is unique, the resource is a namespaced Policy, and the rule match selects namespace team-a while the Pod is created in team-b. Which manifest field should be checked first, and what evidence would distinguish a scope mismatch from a malformed policy?
Compare the rule match namespace with the test Pod namespace first. The evidence already shows team-a versus team-b, which is a direct scope mismatch. Confirm the submitted object namespace as well as the rule selector, then inspect policy status and events. A malformed manifest usually produces an API or policy error rather than silently selecting a different namespace. Keep identity fields, policy scope, and rule resource matching separate during review.
:::

## What you need to know

### YAML is structured data

YAML expresses Kubernetes objects in a readable form. Indentation establishes nesting. A key belongs to the nearest enclosing mapping at the indentation level above it. A misplaced indent can change the object represented even when every word looks plausible. Kubernetes does not infer that a field was intended to be elsewhere.

Most Kubernetes manifests begin with `apiVersion`, `kind`, and `metadata`. `apiVersion` identifies the API group and version used to interpret the object. `kind` names the resource type. `metadata` carries the object's name, namespace when applicable, labels, and annotations. The `spec` field normally holds desired configuration. Some resources, including custom resources, use a specification defined by their installed API schema.

A Kyverno `ClusterPolicy` is itself a Kubernetes resource. Its `apiVersion` is `kyverno.io/v1`, its `kind` is `ClusterPolicy`, and its `metadata.name` identifies the policy. Policy rules are nested under `spec.rules`. Each rule has a name, a match declaration, and one rule action such as `validate`, `mutate`, `generate`, or `verifyImages`. A rule is not a free-standing YAML document: its position under `spec.rules` determines how Kyverno interprets it.

### Read from the outside inward

Start with the object's identity, then follow indentation into its specification. For a policy, read `spec`, then `rules`, then the individual rule. A `match` block describes resource selection. A `validate` block describes a condition to check. A `message` can explain a failed validation to the requester. The names are meaningful only in their structural location. For example, `message` under `validate` is different from a `message` placed at the policy's top level.

The following shortened example requires an owner label on Namespace objects. The API version and kind identify the custom resource. The policy name belongs to metadata. The rule is a list item, which is why the dash aligns under `rules`.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: require-owner-label
spec:
  rules:
    - name: namespace-owner
      match:
        any:
          - resources:
              kinds:
                - Namespace
      validate:
        failureAction: Enforce
        message: Add an owner label before creating the Namespace.
        pattern:
          metadata:
            labels:
              owner: "?*"
```

The pattern is nested beneath `validate`, and `metadata.labels.owner` is the resource path being checked. Moving `owner` to `spec.metadata` would describe a different path in the policy object. The YAML parser might accept the syntax, but the Kyverno schema or the policy's behavior would not match the operator's intent.

### Lists and mappings

A mapping associates keys with values. `metadata.name` is a mapping path. A list contains repeated entries, each introduced by a dash. `rules` is a list because one policy can contain multiple rules. `kinds` is also represented as a list, even when it contains only one kind. A single-item list still needs its dash because that defines its sequence type.

Indentation also separates sibling fields from children. In the example, `match` and `validate` are siblings within one rule. If `validate` is accidentally indented beneath `match`, it becomes part of the wrong object and is not the rule action expected by the policy schema. Tabs should not be used to visually align YAML. Use spaces consistently and inspect parsed nesting when a copied fragment is unclear.

### Custom resource fields and API versions

A Kyverno policy is a custom resource, so the cluster needs the matching Kyverno custom resource definition (CRD) before the API server can validate and store it. The CRD supplies the schema for fields such as `spec.rules`. A manifest can be valid YAML but still fail Kubernetes API validation because the custom resource kind is unknown or a field has the wrong type. These are separate checks: YAML parsing tests syntax, while API validation tests whether the object conforms to the served resource schema.

### Compare policy scope and resource paths

A `Policy` is namespaced and applies within its namespace. A `ClusterPolicy` can target matching resources across namespaces. The kind and match selectors work together: the policy type defines the broad policy scope, while the rule's `match` narrows which resource kinds and other selectors are considered. A cluster-wide object does not mean every rule necessarily matches every object.

The structure on the policy side must also line up with the structure on the resource side. A Namespace has labels in `metadata.labels`. A Pod created from a Deployment template has labels in `spec.template.metadata.labels`. A rule aimed at one path does not automatically inspect another. When debugging a result, compare the policy's pattern path with the submitted resource's actual YAML tree.

| Manifest element | Meaning | Review question |
|---|---|---|
| `apiVersion` and `kind` | API identity and resource type | Does the cluster serve this resource version? |
| `metadata` | Name and object metadata | Is the name unique in the relevant scope? |
| `spec.rules` | Ordered collection of policy rules | Is each rule a list entry at the correct indent? |
| `match` | Resources selected for evaluation | Does it select the intended kind and scope? |
| `validate` | Validation action and condition | Does the condition address the actual resource path? |

## How it works in practice

A change ticket asks the team to require `team=payments` on newly created Namespaces. The reviewer first identifies the resource under review: it is a Namespace, not a Pod or Deployment. They then trace the policy tree and confirm that `match.any.resources.kinds` contains `Namespace`. Finally, they confirm that the pattern targets `metadata.labels.team` and that the failure action aligns with the rollout decision.

A practical review sequence is:

1. Parse the document with a YAML-aware editor or parser. This catches malformed indentation and scalar/list mistakes.
2. Confirm `apiVersion`, `kind`, and `metadata.name`. Compare the API version with the Kyverno version installed in the target cluster.
3. Walk the nesting from `spec` through `rules` and into one action block. Confirm the action is a child of the intended rule.
4. Compare the `match` kind and selector with a sample resource manifest from the ticket.
5. Trace the validation path in that resource. Labels on a Namespace and labels on a Pod template occupy different paths.
6. Review a diff after editing. A small indentation-only diff can still change meaning, so inspect the parsed object rather than relying on visual alignment alone.

For example, the following Namespace has the label in the location selected by the policy pattern:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: payments-prod
  labels:
    team: payments
```

A Deployment instead places Pod labels under its Pod template. Copying the Namespace pattern into a Pod policy without changing the path would test the wrong part of the object. Build the policy against the resource kind in the ticket and inspect representative objects, including one that should pass and one that should fail. This confirms the relationship between the rule tree and the resource tree.

When a policy is rejected at apply time, classify the failure. A YAML parser error points to syntax. An unknown kind or API version points to resource availability. A schema error points to invalid field placement or type. A policy that installs but produces unexpected outcomes may have a structurally valid but semantically wrong match or pattern. Distinguishing these cases avoids changing the wrong layer.

:::warning Common pitfalls
- **Treating YAML validity as schema validity.** Parse the document, then validate it against the target cluster's served API.
- **Misreading indentation.** Trace nested keys from `spec` down instead of scanning names without their parent fields.
- **Changing a list into a scalar.** Preserve list dashes under `rules`, `kinds`, and other sequence fields.
- **Checking the wrong resource path.** A Namespace label and a Pod template label are stored in different branches.
- **Assuming ClusterPolicy means every object matches.** Inspect the rule's `match` selectors and resource kind.
- **Copying an old API version without checking.** Confirm the CRD and API version for the installed Kyverno release.
:::

:::exam-lens Exam focus
- Identify the standard identity fields in a Kubernetes manifest.
- Trace nested fields and list entries in a Kyverno policy YAML document.
- Distinguish a policy's broad type from the resources selected by its rule.
- Match a validation path to the corresponding field in the target Kubernetes object.
- Recognize why syntactically valid YAML can still fail API schema validation.
:::

## Summary

- YAML indentation defines mappings and lists, so it changes object meaning.
- Kyverno policies are Kubernetes resources with identity fields and a nested `spec`.
- Rules belong under `spec.rules`, with selection and one action block per rule.
- A manifest can parse correctly but fail CRD schema or API-version checks.
- Compare policy paths with the actual structure of the resource being evaluated.
