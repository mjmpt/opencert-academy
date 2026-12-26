---
id: cgoa-l-004
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-2
lang: en
title: Make desired state complete and testable
summary: Define resource scope and relationships so a stored description represents the intended service outcome.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - desired state expressed declaratively
  - versioned and immutable
- url: https://fluxcd.io/flux/concepts/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - state specified in one or more Git repositories
  - Reconciliation refers to ensuring that a given state
- url: https://argo-cd.readthedocs.io/en/stable/
  title: Argo CD Documentation
  checked: '2026-12-13'
  expect:
  - compares the current, live state against the desired target state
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
A software company runs an order API for retail customers. Its staging cluster has a manually created Service that routes requests to the order pods, but the Git repository contains only the Deployment. A rebuild of the cluster leaves the API running with no stable service address. The platform team must decide what belongs in the desired state description and how to keep that description meaningful across environments.
:::

## What you need to know

### Model the managed result

Desired state describes the relevant properties that a managed system should have. For a service, those properties may include its identity, namespace, selector, port, and relationship to workload labels. A declaration gives the management system enough information to create or update the target object. It does not need to encode every internal API request as a hand-written sequence.

The description should represent an outcome that operators can review. “Expose the order API inside the cluster on port 8080” is a useful human requirement, but a controller needs concrete resource fields. An object with an explicit service type, port mapping, and selector is testable against the cluster. Choosing appropriate values remains an engineering responsibility. Declarative management cannot determine the business intent hidden in an ambiguous ticket.

### Scope, completeness, and references

A declaration is meaningful within a scope. A manifest can identify a Kubernetes object, but the namespace, cluster, source path, and ownership rules determine where that object is applied. Two environments may share a base description and use overlays or parameters for intentional differences. The team must understand the rendered result for each target; a reusable base does not imply identical production and staging values.

Completeness is relative to the intended outcome. If a team claims it manages an API endpoint, the source should include the resources and links that make the endpoint work. Omitting the Service means the stored desired state is incomplete for that claim, even when the Deployment is accurately described. Conversely, a team need not reproduce values owned by an external managed service if the boundary is documented and the dependency is represented appropriately.

References between objects matter. A Service selector must match workload labels. A deployment object can exist while routing selects no pods. The desired description may be syntactically valid yet fail to deliver the intended result. Review should check relationships, not only whether each file parses. Teams can validate schemas and render templates before publication, then check live status after reconciliation.

### Source of truth is an operational agreement

Calling Git a source of truth is useful only when the team has agreed which repository revision, path, and environment configuration define the target. A console change may be a valid emergency action, but it does not automatically update the reviewed declaration. If a managed controller corrects it, that behavior follows the declared target. If the human team intended to keep the console change, they must update and review the source or change ownership deliberately.

A source can also contain mistakes. A committed value is not inherently safe, approved, or correct. Review policies, access controls, validation, and deployment boundaries determine who can propose and apply changes. A declarative system makes intent easier to inspect; it does not replace operational judgment or protect a cluster from an authorized but faulty revision.

### Differences are useful signals

When actual state differs from desired state, the difference can reveal an accidental edit, a failed operation, a capacity issue, or a declaration that no longer matches requirements. The system may report a diff or status condition. Operators investigate the cause and decide whether to change the source, repair the environment, or revise the boundary. Blindly forcing either side to match can hide important evidence.

The desired state may include values that cannot currently be achieved. For example, three replicas may be requested while only two can schedule due to resource limits. A team should preserve the target if that remains the service objective, and record the constraint. If the business chooses a lower target during an incident, that decision should be represented as a deliberate revision with its rationale.

## How it works in practice

The team starts by identifying the missing routing object and confirming the service contract. They agree that the order API should be reachable within the cluster by the DNS name associated with a Service named `order-api`, in namespace `shop`, on port 80, forwarding to container port 8080. The selector must correspond to the Deployment's pod labels. This compact example shows the relation; it does not create an external load balancer.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: order-api
  namespace: shop
spec:
  type: ClusterIP
  selector:
    app: order-api
  ports:
  - name: http
    port: 80
    targetPort: 8080
```

The team checks the Deployment template for `app: order-api`; otherwise the Service would select no endpoints. It checks that port 8080 is the intended container port. It confirms the namespace and access scope with the application owner. These checks turn a vague requirement into a reviewable target without asserting that the object alone guarantees working requests.

Next, the owner adds the Service manifest alongside the Deployment in the environment's managed path. A reviewer inspects the rendered objects and the environment mapping. Validation checks syntax and expected object relationships. After merge, the GitOps controller observes the revision and attempts to create the Service. The operator then inspects the Service and its endpoints, and verifies a request from an authorized in-cluster test client. If the object exists but has no endpoints, check label matching and pod readiness before changing the service type.

The team also records which settings differ between staging and production. If both clusters use the same service contract, a common base can define it. If production intentionally needs a different selector or port, encode the difference in a reviewed overlay and test that rendered output. Do not rely on an undocumented console setting, since a recreated cluster would lose it and a controller might undo it.

A useful change review describes the desired outcome, the resource boundary, and evidence that selectors and ports match. It identifies the source revision and target environment. After rollout, status is reported separately from the source change: acceptance of the declaration indicates intent was recorded, while endpoint checks indicate whether the target is functioning. Keeping these as separate observations helps responders locate whether a failure lies in review, delivery, or runtime behavior.

### Compare declarations by usefulness

| Description | Can it be compared to cluster state? | Limitation |
|---|---|---|
| “Make orders work” | No direct field comparison | The requirement lacks concrete properties |
| Deployment only | Yes for workload fields | It omits the routing object in this scenario |
| Deployment and Service with matching labels | Yes for stated objects and fields | Runtime health and external dependencies still need checks |
| Ad hoc console procedure | Only if separately recorded | The durable target may remain unclear |

:::predict gitops-cgoa-004: The order API Deployment is present in Git and its pods are running, but after a staging cluster rebuild the stable Service address is missing. What evidence best explains the failure and what belongs in the source?
The Deployment proves that the workload declaration is present; running pods do not prove that a stable Service exists. Inspect the rendered resources and the managed path for a Service, then verify its selector matches the workload labels and its port configuration. If the Service is intended to be reproducible infrastructure, add its reviewed declaration to the appropriate source path and verify it after reconciliation. Avoid changing the Deployment image or restarting healthy pods without evidence connecting those actions to the missing address.
:::

:::warning Common pitfalls
- **Declaring only the most visible object.** Include all resources within the stated management boundary, including service discovery where required.
- **Confusing valid syntax with a valid design.** Check labels, selectors, ports, namespaces, and environment mappings.
- **Expecting Git to infer missing intent.** A repository cannot express a requirement that the team has not specified.
- **Treating a successful apply as proof of application health.** Verify endpoints and a suitable request path after reconciliation.
- **Assuming shared configuration means identical environments.** Inspect overlays and rendered output for every target.
- **Accepting drift without investigation.** Determine whether the change is intentional, temporary, or evidence of a fault before updating the source.
:::

:::exam-lens Exam focus
- Recognize concrete resource properties as part of a declarative desired state.
- Identify when a stored description is incomplete for the intended managed outcome.
- Distinguish a source revision from evidence that the runtime system works.
- Explain why scope, ownership, and relationships between resources affect correctness.
:::

## Summary

- A useful declaration expresses specific properties that can be reviewed and compared with reality.
- Completeness depends on the team's stated resource boundary and service requirement.
- Relationships such as selectors and labels are part of the desired result.
- Source control records intent, but review and validation determine whether it is suitable.
- Verify delivery status and runtime behavior after the controller processes a revision.
