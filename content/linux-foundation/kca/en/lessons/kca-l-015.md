---
id: kca-l-015
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-4.1
lang: en
title: Apply a Kyverno policy in a Kubernetes cluster
summary: Apply a policy resource safely and verify admission, audit, and report behavior.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/guides/applying-policies/
  title: Applying Policies in Clusters
  checked: '2026-12-13'
  expect:
  - On installation, Kyverno runs as a dynamic admission controller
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

:::brief Scenario
A regional logistics company has a Kubernetes platform team and several application teams. The security team approves a policy requiring a workload owner label, but the platform team must roll it out without interrupting existing deployments. You need to install the policy resource, understand where enforcement happens, and confirm the resulting behavior before the next change window.
:::

## What you need to know

### A policy is a Kubernetes resource

Kyverno policies are custom resources stored by the Kubernetes API server. A policy contains named rules. Each rule identifies resources to evaluate and describes an action such as validation, mutation, or generation. Applying a manifest creates or updates the policy object. It does not itself edit every existing workload manifest.

Kyverno runs as an admission controller. When a client submits a matching create or update request, the API server sends an admission review to Kyverno. Kyverno evaluates applicable rules and returns a response. A validation configured to enforce can reject the request. A mutation can change the object before it is stored. The API server remains the point through which clients submit Kubernetes objects; Kyverno is an admission participant, not a replacement API server.

There are two distinct operations people often call “apply.” `kubectl apply -f policy.yaml` sends a policy resource to the Kubernetes API. The Kyverno CLI can also evaluate policy against YAML resource manifests in a pipeline. The CLI evaluation is useful before a commit, while cluster admission protects requests sent to that cluster. A successful local evaluation does not prove that the cluster has the same policy version, configuration, or permissions.

### Scope and effect

A namespaced `Policy` is scoped to its namespace. A `ClusterPolicy` can target matching resources across namespaces. Scope of the policy object does not eliminate the need for rule-level selection. A cluster-wide policy still needs carefully bounded resource criteria when it should affect only a subset.

The behavior depends on the rule and its settings. Audit-style validation reports noncompliance without rejecting the request; enforcement rejects a matching request that fails validation. Mutation and validation interact: during admission, mutations run before validations, so validation can inspect the resulting object. A policy may also be used for background scans, with results recorded in policy reports. A report finding about an existing object is not the same as a rejected admission request.

The current Kyverno documentation presents newer policy types and marks the older `ClusterPolicy` material as deprecated. Existing clusters and certification objectives may still describe ClusterPolicy. Before authoring for production, select documentation for the installed Kyverno release and confirm which API kind and fields it supports. Do not copy an old example into a newer cluster without checking its version context.

### Apply, then verify

A policy object can be accepted by the API server while producing a broader or narrower match than intended. Admission controller availability and webhook configuration also affect the experience of client requests. For a safe rollout, inspect the policy definition, validate representative workloads in a pipeline, apply the policy during an approved window, then observe policy status and reports. Test both a compliant object and a deliberately noncompliant object in a controlled namespace. Do not use a production workload as the first negative test.

The person operating the rollout needs permission to create or update the policy kind. Kyverno's controllers need their own permissions to read or mutate the resources required by the policy. A failure to apply the policy may be an authorization or API schema problem. A policy that exists but does not behave as expected can instead have a selector, webhook, rule, or controller issue. Separate these failure classes during diagnosis.

## How it works in practice

The platform team has already reviewed a policy manifest named `require-owner.yaml`. The team runs a local policy check against sample resource manifests, reviews the diff, and then applies the policy resource to the cluster. The following commands illustrate the handoff. The exact CLI options for policy testing should match the installed Kyverno CLI release.

```shell
kubectl config current-context
kubectl auth can-i create clusterpolicies.kyverno.io
kubectl apply --dry-run=server -f require-owner.yaml
kubectl apply -f require-owner.yaml
kubectl get clusterpolicy require-owner
kubectl describe clusterpolicy require-owner
```

First, confirm the active context. A correct policy sent to the wrong cluster is still an operational failure. Next, check authorization for the resource kind used by the manifest. Server-side dry run asks the API server to validate the proposed object without persisting it. It can catch schema and access problems, but it does not demonstrate that every rule has the intended semantic effect.

After applying, inspect the returned object and events. Confirm its generation and conditions if the installed version exposes them. Then submit a known compliant test object and a controlled object missing the required label. In audit mode, expect an admission to proceed while a report records the violation. In enforcement mode, expect the invalid request to be denied. Record the observed result with the policy revision and cluster context.

For an existing cluster, begin in audit mode when the policy supports that rollout pattern. Use reports to identify teams that need remediation. Communicate a cutover date, allow owners to correct manifests, and then change the policy to enforcement in a reviewed change. An exception should be narrow, documented, and time-bounded. Do not solve widespread selector mistakes by creating broad exceptions.

If the policy is present but admissions appear unaffected, check that the submitted resource matches the rule, that the request operation is covered, and that Kyverno's admission components are healthy. If the API server rejects the policy object, inspect the kind, API version, schema, and caller permissions. If a valid request is denied unexpectedly, inspect the rule result and its message, then reproduce it with a minimal manifest in a nonproduction namespace.

## Comparison

| Evaluation path | What it evaluates | Useful evidence | Limitation |
| --- | --- | --- | --- |
| Kyverno CLI in a pipeline | Resource YAML against supplied policies | Repeatable pre-merge result | Does not prove cluster state or admission wiring |
| Cluster admission | Matching API requests at create or update time | Allow, mutation, or denial response | Covers only requests reaching configured admission webhooks |
| Background scan and report | Existing resources that policy settings include | Policy report results | A report finding does not retroactively reject an object |

Use the path that answers the operational question. Pipelines give developers early feedback. Admission enforcement is the cluster guardrail. Reports help find older resources that were not submitted after policy installation.

:::predict At 09:10 the platform team applies `require-owner` to the staging cluster; the API accepts it and `kubectl get clusterpolicy` shows the object, but a test Deployment without `owner` is admitted. A second test in another namespace behaves the same. The policy condition is reported healthy, while a previously saved CLI evaluation of the same manifest fails as expected. Which evidence should you inspect first to resolve the apparent mismatch?
The object being stored proves only that the API accepted the policy resource. Compare the test Deployment's apiVersion, kind, namespace, labels, and operation with the rule match and exclusions, then inspect the admission response and Kyverno rule result for the live request. The CLI result proves the supplied policy and input can produce a failure in that evaluation context; it does not prove that the cluster loaded the same revision or that the live request matched. If the resource does match, check the installed policy kind and version, webhook coverage, and controller health. Reproduce in a controlled namespace with one minimal matching object and one object that should be outside scope. Do not switch a broad policy to enforcement until the match and observed behavior agree with the reviewed intent.
:::

:::warning Common pitfalls
- Treating policy creation as proof of coverage. Verify a matching request and inspect the resulting evidence.
- Confusing CLI policy evaluation with cluster admission. Keep the two paths and their inputs explicit.
- Enabling enforcement before measuring existing violations. Start with a reviewed audit period where practical.
- Assuming a cluster-scoped policy automatically selects every desired object. Inspect the rule filters and exclusions.
- Applying examples from a different Kyverno release. Check the API version and installed documentation before using a manifest.
- Testing a deny rule against a live workload first. Use a disposable namespace and a representative test object.
:::

:::exam-lens Exam focus
- Distinguish applying a policy custom resource from evaluating resource YAML with the CLI.
- Explain how Kyverno participates in Kubernetes admission and how an enforced validation affects requests.
- Identify the difference between namespaced and cluster-scoped policy resources.
- Choose evidence appropriate to admission behavior, background findings, and pipeline checks.
- Diagnose schema or RBAC failures separately from a rule that simply does not match.
:::

## Summary

- Kyverno policies are Kubernetes resources containing rules.
- Cluster admission evaluates matching API requests through Kyverno's admission controller.
- CLI evaluation, admission, and background reports answer different operational questions.
- Audit and enforcement have different effects on a noncompliant request.
- Verify context, authorization, policy schema, selectors, and observed outcomes during rollout.
- Confirm version-specific API kinds and fields before using older policy examples.
