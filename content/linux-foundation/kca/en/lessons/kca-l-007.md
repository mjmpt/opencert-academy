---
id: kca-l-007
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-2.2
lang: en
title: Kyverno custom resources and their definitions
summary: Distinguish Kyverno custom resources from the CRDs that register their schemas, and plan safe inspection
  and upgrades.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/installation/installation/
  title: Installation (Kyverno)
  checked: '2026-12-13'
  expect:
  - CustomResourceDefinitions
  - define the custom resources
- url: https://kyverno.io/docs/policy-types/overview/
  title: Policy Types Overview (Kyverno)
  checked: '2026-12-13'
  expect:
  - All policy types below use
  - PolicyReport / ClusterPolicyReport
- url: https://kyverno.io/docs/installation/upgrading/
  title: Upgrading Kyverno (Kyverno)
  checked: '2026-12-13'
  expect:
  - an upgrade cannot be done by bumping the tag of any image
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
A healthcare software team installs a Kyverno update in its staging cluster. The deployment becomes ready, but a policy manifest fails with “no matches for kind.” The on-call administrator needs to determine whether the policy API is missing, whether its definition is registered, and how to verify the change before production.
:::

:::predict KCA case: A staging apply fails with “no matches for kind ValidatingPolicy.” Evidence: the manifest names policies.kyverno.io/v1, API discovery does not list ValidatingPolicy, and the similarly named CRD is present but its Established condition is False. What is the safest next diagnostic step?
Inspect the CRD conditions, events, and installed Kyverno release instructions to learn why the definition is not established. Presence of a CRD object is not proof that the API server serves the resource. Since discovery lacks the kind and Established is False, focus on API registration and version compatibility before editing the policy. Avoid deleting the CRD or applying a definition copied from an unrelated release. Recheck discovery after correcting the documented installation state.
:::

## What you need to know

### A custom resource and its definition

Kubernetes has built-in resource kinds such as Pods and Deployments. An operator can add an API kind through a CustomResourceDefinition, usually called a CRD. The CRD tells the Kubernetes API server the resource’s group, names, versions, scope, and schema. After the CRD is established, clients can submit objects of that kind and the API server can validate and store them.

A custom resource (CR) is an instance of a kind introduced by a CRD. A Kyverno policy manifest is a custom resource. The CRD is the API definition that makes that policy kind available. This distinction matters during troubleshooting: seeing a policy in a YAML file does not prove that the API server recognizes its kind, and installing a CRD does not create any policy objects by itself.

The API server accepts and stores custom resources. Kyverno controllers watch relevant resources and process them. A CRD does not enforce policy; admission webhooks and controllers handle processing according to policy type and operation.

### Kyverno APIs and policy families

Kyverno documentation describes policy resources in API groups such as `kyverno.io` and `policies.kyverno.io`. Current CEL policy types in the overview use `policies.kyverno.io/v1`. The list includes `ValidatingPolicy`, `MutatingPolicy`, `GeneratingPolicy`, `DeletingPolicy`, and `ImageValidatingPolicy`. Namespaced variants apply within their namespace. Other resource types support policy processing, including `PolicyException` and report resources. The exact kinds and API versions depend on Kyverno release and policy family, so inspect the versioned documentation and the installed cluster rather than assuming all kinds share one API group.

The `apiVersion` field combines a group and version. For example, `policies.kyverno.io/v1` identifies a versioned API group. The `kind` names the resource type. A mismatch between group, version, or kind can cause the API server to reject an object even when a similarly named CRD exists. API discovery and CRD inspection help isolate such errors.

CRDs also define schemas. The API server validates fields and types against the schema. A resource accepted by the API server is not necessarily semantically valid for Kyverno. Treat successful submission and successful policy behavior as separate checks.

### Scope, versions, and lifecycle

CRDs declare whether a custom resource is namespaced or cluster-scoped. Scope determines whether an object requires a namespace and how it is listed. Check the CRD or API discovery rather than inferring scope from a policy name.

CRDs can serve more than one version and identify a storage version. During an upgrade, supported CRDs and served versions can change. Updating the controller image without the expected CRD lifecycle can leave code and API registration out of sync. Follow the release instructions and the team’s recovery procedure before a production change.

Do not delete a CRD as a casual repair. Deleting a CRD removes the API endpoint and can delete all custom resources stored under that definition. It can disrupt policies, exceptions, reports, and related workflows. First identify what resources exist, what owns their lifecycle, and whether the vendor upgrade process expects a CRD update or migration. A missing-kind error after installation usually calls for checking installation state and API registration, not removing all definitions and hoping a reinstall restores the objects.

### A focused inspection sequence

Start with API discovery. `kubectl api-resources` reports resource names, API groups, namespaced scope, and supported verbs known to the current API server. Filter the output for Kyverno kinds. Then inspect the CRD objects and their conditions. An Established condition indicates that the API server has accepted the definition for serving; it does not prove the Kyverno controllers are healthy.

Check the manifest API version and kind against the definition. If the object is accepted but not processed, inspect controller deployments, logs, events, and resource status. Test in a non-production cluster with the same Kyverno release and CRDs.

## How it works in practice

The team has approved an update in staging, but a `ValidatingPolicy` manifest is rejected. The administrator first checks discovery and the relevant CRD without modifying cluster state:

```sh
kubectl api-resources --api-group=policies.kyverno.io
kubectl get crd validatingpolicies.policies.kyverno.io -o yaml
kubectl get crd validatingpolicies.policies.kyverno.io \
  -o jsonpath='{.status.conditions[?(@.type=="Established")].status}'
```

If the resource is absent, compare the installed chart and Kyverno versions with the upgrade guide. Confirm that the installation process applied the CRDs required by the target version. Avoid applying an arbitrary CRD file from a different release. If the definition exists but discovery does not list the resource, inspect CRD conditions and API server events. A definition that is not established is not ready for normal use.

If discovery lists the kind, check the manifest header. The API group and version must correspond to an actually served version, and the kind must match its spelling and capitalization. Check whether a namespace is required. Then run a server-side dry run in staging to ask the API server to validate the object without persisting it:

```sh
kubectl apply --dry-run=server -f policy.yaml
```

A successful dry run establishes that Kubernetes accepts the object’s API shape at that point. It does not show that the policy will produce the intended result for every workload. The administrator next checks the policy status and controller logs, then exercises representative resources in a test namespace. Review the resulting reports or admission behavior before promoting the manifest.

If the dry run rejects the object, inspect the error and CRD schema for an unsupported field, incorrect type, or stale manifest. Correct the source and retry. If Kubernetes accepts the object but Kyverno reports an error, review policy status and controller logs. The API server and Kyverno own different stages of the workflow.

For a release change, record the old and new Kyverno versions, the CRD changes required by the vendor guide, and the observed API resources before and after the operation. Include rollback conditions. If a target API version is being retired, plan how affected objects will be updated before changing the controller. Do not assume that changing only `apiVersion` is safe when policy semantics also change.

The verification order can be summarized as follows:

| Check | What it establishes | What it does not establish |
|---|---|---|
| CRD exists and is established | API registration is available | Kyverno evaluates a policy correctly |
| API discovery lists the kind | The API server serves that resource version | The manifest has valid policy logic |
| Server-side dry run succeeds | The API server accepts the object shape | The object is persisted or tested against workloads |
| Policy status and test workload are reviewed | The intended behavior is observed in the test path | Every production workload has been covered |

Keep production verification read-only until the missing API layer is understood. If staging lacks a definition, repair the release process through its documented installation path and repeat the checks. This keeps policy objects and their definitions under controlled change management.

:::warning Common pitfalls
- **Confusing a policy object with its CRD.** The policy is an instance. The CRD registers its kind and schema.
- **Assuming the controller pod creates every API definition automatically.** Confirm the installation method and version-specific CRD procedure.
- **Treating a listed CRD as proof of policy execution.** Check controller health, status, and a representative test resource.
- **Using an API version from another Kyverno release.** Compare manifests with the served versions in the cluster and the matching documentation.
- **Deleting a CRD to clear an error.** First inventory stored resources and follow the release upgrade or migration instructions.
- **Assuming server-side dry run is a functional policy test.** It checks API acceptance, not every runtime outcome.
:::

:::exam-lens Exam focus
- Distinguish a CRD from a custom resource instance.
- Explain how CRDs make a custom kind available through the Kubernetes API.
- Identify API group, version, kind, and scope as separate manifest details.
- Separate API server validation from Kyverno controller evaluation.
- Choose discovery and CRD inspection as safe first steps for an unknown-kind error.
:::

## Summary

- A CRD registers a custom kind and its schema; a custom resource is an object of that kind.
- Kyverno uses several API groups and resource families, so verify the exact version and kind.
- API registration, object acceptance, and policy execution are separate operational checks.
- CRD scope and version affect how resources are addressed and upgraded.
- Deleting a CRD can remove the custom resources it defines, so follow the release procedure.
- Use API discovery, CRD conditions, dry run, and controlled workload testing in sequence.
- Match the installed CRDs and served API versions to the target Kyverno release during upgrades.
