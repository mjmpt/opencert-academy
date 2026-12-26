---
id: ckad-l-3.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.1
lang: en
title: Replacing a removed API version before upgrade
summary: Replacing a removed API version before upgrade. Use a deliberate change,
  inspect the resulting resources, and verify the outcome.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/using-api/deprecation-guide/
  title: Deprecated API migration guide
  checked: '2026-12-12'
  expect:
  - the old API is deprecated and eventually removed
- url: https://kubernetes.io/docs/concepts/overview/kubernetes-api/
  title: The Kubernetes API
  checked: '2026-12-12'
  expect:
  - The Kubernetes API lets you query and manipulate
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
A retail company’s preproduction cluster rejects a manifest after a Kubernetes upgrade. The manifest still declares an API version that was accepted by an older cluster. The operations ticket requires you to identify the supported version, migrate the object fields, and check stored resources before the same removal affects production.
:::

## What you need to know

Kubernetes exposes a versioned API. An API version identifies the group and schema used to create or read a resource. During deprecation, an older version may remain served for a period while clients move to a newer version. Later, the deprecated version can stop being served. The resource kind may continue to exist even when one version is removed. Therefore, a failure mentioning an unsupported apiVersion is not automatically evidence that the resource kind was deleted.

The deprecation guide records which API versions are deprecated and when they are removed. Check the Kubernetes release documentation matching the target cluster version. Do not infer support from a manifest that worked on an earlier cluster. A client may also use generated API clients, Helm templates, or operators that emit old versions. Search source repositories and rendered manifests, not only live objects.

Discovery endpoints describe API resources served by the current API server. kubectl api-versions lists served group/version values. kubectl api-resources lists resource kinds and their short names, scopes, and API groups. These commands show current cluster support, while the deprecation guide explains migration timing and field changes. Use both. A replacement API can have a different schema, so changing only the apiVersion line may lose or misinterpret fields.

An API server can convert between served versions of a resource. Conversion does not make an unserved old endpoint available to clients. Stored objects may use a storage version different from the version used by a client. Operators and admission webhooks can also affect API behavior. For an application developer task, focus on manifests and client output. For a cluster administrator task, include storage migration and extension compatibility in the plan.

Use server-side validation before a change window when the cluster supports it. kubectl apply --dry-run=server sends a request for API validation without persisting the object. This can reveal schema errors against the target API server. A local dry run cannot validate against the server’s installed API discovery or admission configuration. The server-side check is especially useful after replacing a deprecated API version.

## How it works in practice

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: storefront
  namespace: web
spec:
  rules:
    - host: shop.example.test
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: storefront
                port:
                  number: 80
```

The old beta schema represented the backend differently. The current schema nests the Service name and port under `service`, and requires a path type for each path. The example is a shape illustration, not a claim that an Ingress controller or DNS record exists. Confirm those dependencies separately. To validate a file against a connected cluster without saving it, use `kubectl apply --dry-run=server -f ingress.yaml`. If valid, apply through the approved change process and inspect the resulting object and controller status.

For discovery, run `kubectl api-versions` and `kubectl api-resources --api-group=networking.k8s.io`. These commands report what the current API server serves. Then compare that result with the target version's deprecation guide. If a kind is missing, verify whether it is a built-in resource or depends on an installed extension.

| Symptom | Likely layer | First evidence |
|---|---|---|
| Requested version is not served | API lifecycle or missing extension | API discovery and deprecation guide |
| Kind exists but a field is rejected | Schema mismatch | Validation error and current schema |
| Request is forbidden | Authorization | Identity, role, and binding |
| Object is accepted but route fails | Controller or application behavior | Events, controller status, functional test |

In this worked example, an Ingress manifest uses networking.k8s.io/v1beta1. The current supported manifest uses networking.k8s.io/v1. The change is not a text-only substitution: the backend fields differ. Inspect the migration guide, update the structure, and validate against the target cluster. The example uses an explicitly named Service and port.

Before editing, capture the failing resource name and namespace. Query its current definition with kubectl get ingress storefront -n web -o yaml if the old API is still readable. Search manifests with ripgrep for the old group/version. Check Helm-rendered output and automation templates as well. If the API is no longer served, retrieve the object through a currently served version if available, or restore it from the authoritative repository.

Apply the converted manifest in a nonproduction namespace or cluster first. Run server-side dry run, then apply during the approved change window. Inspect the object using the new apiVersion and test the route. A successful apply proves schema acceptance, not that the Ingress controller implements the requested behavior. Check controller events and the resulting address or application path.

API version removal affects clients differently. A controller that watches an old version can fail to list resources. A manifest submitted directly can be rejected. A stored object may remain readable through a newer served version. Logs often identify the requested group/version, making the client or component easier to locate. Upgrade compatibility testing should include every controller and deployment tool that talks to the API server.

The comparison helps separate the failure classes. A deprecated version is an API lifecycle issue. A missing kind can mean the API is not installed or a CRD is absent. An invalid field is a schema mismatch. An authorization denial is an access control issue. Each has a different remedy, so inspect the exact API error before changing manifests.

Exam tasks may ask you to recognize a deprecated API or update a resource for a newer Kubernetes version. Identify the group, version, and kind first. Consult the release-specific deprecation guide. Check served resources on the target cluster. Update version and schema together, then validate. Do not guess from the current date or from a different cluster’s API list.

A deprecation plan should inventory producers as well as consumers. Search YAML, chart templates, CI output, controller logs, and API audit records where available. Prioritize resources used by automated deployment. Add validation to catch the old version before release. During a cluster upgrade, repeat discovery checks because installed APIs can vary with extensions and enabled features.

When an API disappears, editing a live object may not be enough. The next deployment can restore the obsolete version from source control. Fix the source template and the live resource through the normal delivery process. Record the Kubernetes version checked, the replacement version, and any field conversion. This gives the next upgrade reviewer evidence that the migration covers both current state and future releases.

When planning a minor Kubernetes upgrade, create an inventory before the maintenance window. List each API version used by source manifests and generated output. Compare the inventory with the deprecation guide for every version crossed by the upgrade. A cluster can skip multiple minor releases only according to its supported upgrade policy, so include each relevant release’s API changes in the review.

The API discovery view is cluster-specific. A CRD can add a custom group and versions, while an aggregated API server can provide another API group. Their presence does not mean they are part of the Kubernetes built-in API or supported by every cluster. If a kind is absent from api-resources, check whether its CRD or extension is installed before concluding that a built-in API was removed.

Client compatibility includes more than YAML. A controller may compile against a client library that no longer serves an API. A shell script may call an endpoint directly. A chart may render a deprecated kind based on an old template. Search for apiVersion strings, inspect deployment output, and review component release notes. The fix belongs where the obsolete request is generated.

Changing an API version can alter defaults and validation. Compare the old and new schemas for fields that moved, changed type, or became required. Preserve intended behavior rather than mechanically retaining every old field. Server-side dry run catches many schema issues, but it does not prove controller-specific semantics or end-to-end application behavior. Include both API validation and a functional test.

Use errors as evidence. "no matches for kind" can indicate the group/version is not served or an extension is missing. "unknown field" points toward schema mismatch. "forbidden" points toward authorization. A timeout may involve connectivity or API availability. Capture the full message and identify the requested group/version before editing. The shortest correct fix depends on the failure class.

After migrating a resource, verify both the new source and the served live object. Search the repository again for the removed version. Check rendered charts and confirm the workload controller accepts the resource. In a larger fleet, repeat discovery checks against each cluster version and extension set. Keep a small compatibility matrix so that a manifest’s supported range is explicit.

:::predict The converted Ingress passes server-side dry run with `networking.k8s.io/v1`, but the route still has no address and controller events report that the configured class is not handled. Does the API version migration explain the remaining symptom?
No. The dry run supports that the API server accepts the resource shape. The controller event points to handling or class configuration after API validation. Check the installed controller and intended IngressClass, then test the route. Do not revert a valid schema migration to address a separate controller-selection problem.
:::

```oca-lab
{
  "id": "ckad-3-1-ingress-api-migration-triage",
  "type": "branch",
  "title": "Resolve an Ingress migration failure",
  "prompt": "Use API and controller evidence to choose the next safe migration step.",
  "start": "api-error",
  "nodes": {
    "api-error": {
      "prompt": "A manifest apply reports that networking.k8s.io/v1beta1 is not served. The kind Ingress appears in current API discovery under networking.k8s.io/v1. What should be reviewed before retrying?",
      "choices": [
        {
          "label": "Compare the old and current Ingress schemas, update the backend and path fields, then run server-side dry run against the target cluster.",
          "next": "runtime",
          "verdict": "best",
          "outcome": "The endpoint and schema are migrated together",
          "explain": "Discovery shows the kind remains available at a different version. The migration must account for schema changes, and server-side validation checks the target API before persistence."
        },
        {
          "label": "Change only the apiVersion string and immediately apply to production.",
          "verdict": "avoid",
          "outcome": "Field incompatibilities and target behavior remain unchecked",
          "explain": "The replacement version can use a different field structure. Validate the converted object against the target API before applying through the change process."
        }
      ]
    },
    "runtime": {
      "prompt": "The converted resource passes server-side dry run and is applied. Controller events say its IngressClass is not handled. Which evidence should guide the next action?",
      "choices": [
        {
          "label": "Check the intended IngressClass and installed controller configuration, then verify controller status and route behavior.",
          "verdict": "best",
          "outcome": "A controller-selection issue is treated at its own layer",
          "explain": "API acceptance proves schema validation, not that a controller owns the object. The event names the class handling boundary, so inspect that configuration and verify the resulting route."
        },
        {
          "label": "Restore the removed beta apiVersion because the route has no address.",
          "verdict": "avoid",
          "outcome": "A separate runtime symptom is misdiagnosed as API lifecycle",
          "explain": "The target API already accepted the converted object. Reverting to an unserved version recreates the original failure and does not configure a controller to handle the resource."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Replacing only apiVersion when the replacement schema changed. Migrate fields from the current schema.
- Assuming every cluster serves the same APIs. Query discovery on the target cluster.
- Treating an absent CRD as a built-in API removal. Verify installed extensions.
- Confusing a schema error with an authorization denial. Read the complete API error.
- Fixing a live object but leaving the obsolete source template in deployment automation.
:::

:::exam-lens Exam focus
- Identify the API group, version, and kind named in a manifest or error.
- Compare supported API versions with the Kubernetes version in the task.
- Update the schema as well as the version where fields changed.
- Distinguish API removal from missing extensions, invalid fields, and authorization failures.
:::

## Summary

- Kubernetes API versions evolve independently of resource names.
- A deprecated endpoint can later stop being served.
- Discovery describes the current cluster; the migration guide explains compatibility changes.
- Validate against the target API server and test behavior after applying.
