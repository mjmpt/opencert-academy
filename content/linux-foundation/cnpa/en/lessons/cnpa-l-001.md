---
id: cnpa-l-001
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-1.1
lang: en
title: Declare resource intent with Kubernetes objects
summary: Model the resources a service needs in manifests and distinguish the requested configuration from the cluster's
  reported status.
origin: ai-draft
sources:
- url: "https://kubernetes.io/docs/concepts/architecture/controller/"
  title: Objects In Kubernetes
  checked: '2026-12-13'
  expect:
  - "control loops that watch the state"
  - desired state
- url: "https://kubernetes.io/docs/tasks/manage-kubernetes-objects/declarative-config/"
  title: Declarative Management of Kubernetes Objects Using Configuration Files
  checked: '2026-12-13'
  expect:
  - "configuration files"
  - configuration files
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

A regional online retailer has three teams deploying the same checkout service to separate clusters. One team edits replicas from the console during a traffic spike, while another commits a manifest that still requests the old count. The platform lead needs each environment to have an auditable desired configuration and a repeatable way to apply it.

## What you need to know

### A Kubernetes object records intent

Kubernetes objects are persistent API records describing cluster resources and workload behavior. A Deployment, Service, ConfigMap, or other object has a type and metadata that let the API identify it. Most objects also separate the desired configuration in `spec` from observed information in `status`. A manifest expresses the fields an operator wants the API to manage. The status is written by Kubernetes components and reports what they currently observe or have achieved.

That distinction is useful during an incident. A Deployment spec requesting three replicas does not mean three healthy Pods already exist. The status may show fewer available replicas while images download, nodes recover, or readiness checks fail. Conversely, an operator might see four Pods after manually scaling a ReplicaSet while the controlling Deployment still asks for three. Read both sides before deciding whether the system is converging or has competing ownership.

Kubernetes describes an object as a record of intent. Once created, the system works to ensure the object exists. This does not promise that every request succeeds immediately, or that the requested state is physically possible. Capacity, admission policies, invalid fields, unavailable images, and controller failures can prevent convergence. The API object provides the target and the observed status supplies evidence about progress.

### Declarative management

In a declarative workflow, a file describes the intended object configuration. The operator submits that configuration through the API, often using `kubectl apply`. The command does not encode every action to execute in a fixed sequence. It asks Kubernetes to manage the object represented by the submitted configuration. Controllers and other control-plane components determine the actions needed to move the actual cluster toward that intent.

Declarative files can live in version control, undergo review, and be applied consistently in multiple environments. A change to `replicas`, an image reference, or a Service selector becomes visible in a diff. Reviewers can compare the requested outcome with the ticket and inspect related resources before the API receives the update. The repository then gives responders a history of intended changes, although it does not automatically prove that a given revision was applied successfully.

Imperative commands can be appropriate for a one-time operational action, such as gathering diagnostics or scaling a workload during an incident. The risk appears when the lasting configuration remains elsewhere. A later declarative apply can restore the values in the manifest, while another operator may assume the console value is the approved one. For persistent settings, record the desired value in the resource definition and use the team’s normal review and deployment process.

### Object identity and scope

A manifest contains `apiVersion`, `kind`, `metadata`, and the resource-specific `spec`. The API version identifies the schema used for the object type. The kind names the type, such as `Deployment`. Metadata includes a name and can include a namespace. A name is unique within its relevant scope, so checking context and namespace is part of safe administration. Applying a valid file to the wrong cluster can still create an unwanted production change.

The API server validates requests and stores accepted objects. Kubernetes components then act on those records. Labels and selectors connect related objects, such as a Service selecting Pods created from a Deployment template. If label values change on only one side, all individual objects can be valid while the application stops receiving traffic. Declarative management does not remove the need to understand these relationships.

## How it works in practice

The platform team stores a Deployment manifest for checkout. It explicitly sets the desired replica count and labels. The Pod template carries the same selector label used by the Deployment. A reviewer checks the target context and the diff before applying the file.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: checkout
  namespace: retail
spec:
  replicas: 3
  selector:
    matchLabels:
      app: checkout
  template:
    metadata:
      labels:
        app: checkout
    spec:
      containers:
      - name: checkout
        image: registry.example.invalid/retail/checkout:2.4.1
        ports:
        - name: http
          containerPort: 8080
```

The example shows structure, not a real registry endpoint. In an actual repository, use the organization’s approved image reference and validate that the cluster can pull it. A safe operator starts by confirming the active context and reviewing the manifest. Then validate the file and inspect the proposed differences with the organization’s chosen workflow. For a local file, commands might include:

```sh
kubectl config current-context
kubectl diff -f checkout-deployment.yaml
kubectl apply --dry-run=server -f checkout-deployment.yaml
kubectl apply -f checkout-deployment.yaml
kubectl get deployment checkout -n retail
kubectl describe deployment checkout -n retail
```

The server-side dry run asks the API server to process the request without persisting the object. It can expose schema, admission, or authorization problems before a real apply. `kubectl diff` helps compare the local configuration with the live object, but output and permissions depend on the cluster and client version. Neither command replaces peer review for a risky change.

After applying, the operator checks the Deployment’s desired and available replica counts, events, and the status of the selected Pods. If the Deployment reports three desired replicas but only two available, do not immediately increase the count. Check Pod scheduling, readiness, image pull errors, node capacity, and events. Those observations determine whether the controller is still progressing or blocked by a separate problem.

Suppose an incident commander had scaled checkout to five replicas directly. The repository still says three. The platform team first confirms the five-replica value was an approved temporary response and measures current demand. If the extra capacity is still needed, they update the manifest in a reviewed change. If it is no longer needed, the team can restore three through the approved manifest workflow. In both cases, the team should state the decision rather than letting an unexplained difference persist.

For multiple environments, use an explicit overlay or other controlled configuration mechanism to express approved differences. Keep the base configuration understandable, and make environment-specific values visible in review. Avoid copying a production manifest into a development folder and assuming the only relevant difference is the namespace. Credentials, service accounts, image versions, resource requests, and network exposure can also differ.

## Comparison of management approaches

| Approach | Primary input | Strength | Main operational concern |
|---|---|---|---|
| Declarative manifest | Desired object fields | Reviewable, repeatable configuration | The file can become stale or be applied to the wrong target |
| Imperative command | Requested operation | Direct for focused tasks and diagnosis | The action may not be recorded as durable configuration |
| Console edit | UI action on a live object | Useful when the supported workflow requires it | The repository may not reflect the change |
| Status inspection | Observed API fields | Shows progress and reported conditions | Status explains outcome, not the approved intent |

Choose a workflow that leaves the team with both an understandable desired configuration and evidence of the resulting state. In an emergency, a direct action may be necessary. Follow it by recording the intended lasting configuration and reviewing the reconciliation plan before normal delivery resumes.

## Common pitfalls

- **Treating a successful apply as proof of health.** API acceptance confirms that the request was processed. Check readiness and application behavior separately.
- **Reading only `spec`.** The requested state may be correct while status shows an unresolved rollout or scheduling problem.
- **Editing live objects without updating the source of truth.** Record any persistent change in the reviewed configuration so it does not disappear in a later apply.
- **Applying to an unchecked context.** Verify cluster and namespace before every production operation, especially in terminals that retain prior context.
- **Changing selectors and labels independently.** Check the Deployment selector, Pod template labels, and any Service selectors as a connected set.
- **Assuming YAML validity guarantees policy acceptance.** Schema validation, authorization, admission policy, and controller behavior are separate checks.

## Exam focus

- Explain how a manifest describes desired object configuration.
- Distinguish an object’s spec from its controller-reported status.
- Identify when declarative management improves repeatability and review.
- Recognize that API acceptance does not guarantee workload readiness.
- Evaluate the risk of live changes that are absent from managed configuration.

## Summary

- Kubernetes objects are persistent API records that represent cluster resources and intent.
- The spec describes requested configuration; status reports observed information.
- Declarative manifests make resource intent easier to review and reuse.
- Controllers and other components act after the API accepts a resource change.
- Always verify the target context, related selectors, and resulting workload status.
- Record lasting emergency changes in the configuration workflow used by the team.
