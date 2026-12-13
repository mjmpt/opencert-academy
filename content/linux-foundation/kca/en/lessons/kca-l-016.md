---
id: kca-l-016
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-4.2
lang: en
title: Select resources for policy evaluation
summary: Use kinds, namespace labels, operations, match groups, and exclusions to target policy rules.
origin: ai-draft
sources:
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/match-exclude/
  title: Selecting Resources
  checked: '2026-12-13'
  expect:
  - kinds and namespaceSelector are peer elements under match.resources
- url: https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/overview/
  title: ClusterPolicy overview
  checked: '2026-12-13'
  expect:
  - Each rule consists of a match declaration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A healthcare software company runs shared Kubernetes clusters for development, quality assurance, and production. A new rule should validate Deployments in namespaces labeled `environment=production`, but must not affect batch Jobs or resources in developer namespaces. An overly broad match could delay releases; an overly narrow match could leave production workloads outside the control.

## What you need to know

### Selection begins with the resource identity

A Kyverno rule's selection determines which admission requests or resources reach its policy logic. In the ClusterPolicy model, a `match` statement is required for a rule. Resource criteria can include kinds, namespaces, names, operations, labels, and namespace labels. When the rule matches, Kyverno then evaluates its validation, mutation, generation, or image verification logic. A correct validate condition is irrelevant if the target object never reaches it.

Kinds identify Kubernetes resource types. A rule for `Deployment` does not automatically mean every Pod created by that Deployment is separately selected by the same rule. Kubernetes controllers create Pods through their own API requests, and a policy must select the resource kind whose properties it intends to assess. Kyverno can generate rules for some Pod-controller cases in ClusterPolicy configurations, but that behavior is version and rule dependent. Make the target kind explicit and inspect generated-rule behavior instead of assuming it.

Resource names and namespaces narrow the target further. Namespace selectors use labels on the Namespace object, while resource selectors use labels on the target object. These are different metadata locations. If a team labels a Namespace `environment=production`, a resource selector looking for that label on a Deployment will not match unless the Deployment itself carries it.

### Combining criteria

Within a resource filter, peer criteria such as kinds and namespaceSelector are combined as logical AND. Lists of kinds can express alternatives within the kind criterion. The `any` form means at least one match block must succeed; the `all` form requires each listed match block to succeed. This creates a useful mental model: first understand the grouping, then determine whether every criterion in each group is satisfied.

An optional `exclude` block removes part of the selected set. It is not a second way to broaden policy coverage. For example, a match can select all Pods, while an exclusion removes Pods in a dedicated namespace. The resulting target must meet the match conditions and avoid the exclusion. Exclusions should be narrow and reviewed because a broad exclusion can create an invisible governance gap.

Operations matter too. Admission-oriented rules commonly consider create and update requests when no operations list is set in the documented ClusterPolicy behavior. Explicit operations make intent easier to review, especially when updates should be checked but deletion is outside the rule's purpose. A background scan has no live user or admission operation in the same sense, so user- and role-based match criteria are unavailable there. Design admission selection and background applicability with those differences in mind.

### Scope is not selection

A namespaced policy limits its scope to the namespace where the policy object lives. A cluster-scoped policy can evaluate matching resources across namespaces. Neither fact specifies which kinds, labels, names, or operations the rule should target. Scope answers where the policy resource can operate; match and exclude answer which resources the rule evaluates.

The stable process is to write down a positive target set and a negative boundary. For example: “Deployments in Namespaces labeled `environment=production`, on create or update; no other kinds.” Then translate each phrase into a field and test positive and negative examples. This is safer than starting from `*` and trying to remove unwanted resource kinds afterward.

## How it works in practice

The following illustrative ClusterPolicy selection is based on the documented ClusterPolicy matching syntax. It selects Deployments in namespaces carrying a specific label and limits evaluation to create and update operations. Validate the API kind and fields against the Kyverno release installed in your cluster before adapting it.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: production-deployment-selection
spec:
  background: false
  rules:
    - name: select-production-deployments
      match:
        any:
          - resources:
              kinds:
                - Deployment
              operations:
                - CREATE
                - UPDATE
              namespaceSelector:
                matchLabels:
                  environment: production
      validate:
        failureAction: Audit
        message: "Review production Deployment settings."
        pattern:
          metadata:
            labels:
              owner: "?*"
```

The rule has one match group. The kind and namespaceSelector are peer conditions, so both must match. A Deployment in a namespace labeled `environment=production` is selected. A Job in that namespace fails the kind criterion. A Deployment in a namespace labeled `environment=development` fails the namespace criterion. A production Deployment with the owner label reaches validation and passes the shown pattern; one without a nonempty owner value produces an audit result under the chosen failure action.

Before rollout, test a matrix rather than only one manifest. Include a production Deployment with and without the required label, a development Deployment, and a production Job. For each, record whether selection should occur and the expected validation outcome. This catches confusion between namespace and object labels and exposes accidental coverage gaps.

```text
Production Deployment, owner present: selected, validation passes
Production Deployment, owner absent: selected, audit finding
Development Deployment: not selected
Production Job: not selected
```

If the production group later adds a `canary=true` label to selected namespaces, decide whether canary should be included or excluded. For positive targeting, use a namespace label expression with an explicit operator and values. For a carve-out, use a documented exclusion. Keep selectors consistent with the namespace labeling process; otherwise a namespace rename or missing label can silently change coverage.

Use namespace-level tests when the policy relies on namespace labels. Kubernetes admission processing may see namespace context differently for cluster-scoped resources or background evaluation. Check the Kyverno version documentation for those cases. Do not infer namespace selection behavior from a test that only supplies an isolated resource manifest without namespace metadata.

## Comparison

| Selector field | Metadata or property checked | Example intent |
| --- | --- | --- |
| `kinds` | API resource kind | Deployments only |
| `namespaces` | Namespace name | Named operational namespace |
| `namespaceSelector` | Labels on the Namespace | Namespaces marked production |
| `selector` | Labels on the target resource | Workloads marked tier=critical |
| `operations` | Admission operation | Evaluate creates and updates |
| `exclude` | A subset already in the match set | Omit a narrowly defined exception |

Choose the field based on where the distinguishing data lives. Similar-looking label keys can exist on a Namespace and on a Deployment, but Kyverno evaluates each selector against its stated object.

## Common pitfalls

- Selecting `Pod` when the requirement concerns fields on a Deployment. Match the API object that owns the field.
- Putting namespace labels under a resource selector. Use `namespaceSelector` for labels on Namespace objects.
- Assuming peer filters are alternatives. Kinds and namespaceSelector must both match when placed together.
- Using `any` where every listed match block must apply, or `all` where one alternative is sufficient. Trace the boolean grouping.
- Treating `exclude` as an additional target. It removes resources from the matched set.
- Using wildcard kinds for convenience. A rule must make sense for every selected type, and broad matching increases work and risk.

## Exam focus

- Translate a requirement into kind, namespace, label, name, and operation criteria.
- Distinguish labels on a Namespace from labels on a workload resource.
- Evaluate AND behavior among peer selectors and OR behavior within `any` alternatives.
- Explain how exclusions narrow a positive match and why broad exclusions need scrutiny.
- Separate the policy object's namespace scope from rule-level resource selection.

## Summary

- `match` defines the rule's positive target set; `exclude` narrows it.
- Resource kind, namespace, namespace labels, resource labels, and operations answer different questions.
- Peer selection criteria combine, while `any` and `all` control grouping among match blocks.
- Select the Kubernetes object whose fields the rule actually needs to inspect.
- Test both intended matches and near misses before cluster rollout.
- Check behavior against the Kyverno release and policy API used by the cluster.
