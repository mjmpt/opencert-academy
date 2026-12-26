---
id: cnpa-l-021
exam: cnpa
objective_ids:
- cnpa-4.3
lang: en
title: Provision external infrastructure through Kubernetes APIs
summary: Trace how Kubernetes custom resources and Crossplane providers turn declarative platform requests into
  managed external infrastructure.
origin: ai-draft
sources:
- url: https://docs.crossplane.io/latest/packages/providers/
  title: Providers
  checked: '2026-12-13'
  expect:
  - Providers enable Crossplane to provision infrastructure on an external service
  - Providers create new Kubernetes APIs and map them to external APIs
- url: https://docs.crossplane.io/latest/managed-resources/managed-resources/
  title: Managed Resources
  checked: '2026-12-13'
  expect:
  - managed resource
  - managementPolicies determine which actions Crossplane can take
- url: "https://docs.crossplane.io/latest/composition/compositions/"
  title: Compositions
  checked: '2026-12-13'
  expect:
  - "A Composition composes individual resources together into a larger"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A media company asks its platform team for a private object store and an application identity. Developers should request these through the Kubernetes API without receiving direct cloud console access. The team must decide how Kubernetes objects cause external resources to be provisioned, where credentials belong, and how deletion affects the cloud account.
:::

## What you need to know

### Kubernetes as a provisioning interface

Kubernetes is an API and control plane, not a cloud provider. A standard Kubernetes cluster cannot create every external network, database, or storage service merely because a YAML file describes one. Provisioning requires an installed controller that understands the requested kind and has a supported connection to the target system. A custom resource adds an API kind. A controller watches instances of that kind and acts on them.

Crossplane applies this model to infrastructure. A provider package installs Kubernetes APIs for supported external services and runs provider controllers. A managed resource is the Kubernetes representation of one such external service. For example, an S3 bucket managed resource describes an AWS bucket. The provider handles authentication, API calls, and reconciliation. The Kubernetes object and the cloud object are related but distinct: one lives in the cluster API, the other in the provider's environment.

### Declarative request and reconciliation

A user submits desired settings in a managed resource specification. The provider observes the object, compares desired and observed state, then takes supported actions to move the external service toward the request. The controller repeats this work as relevant inputs or external state change. A successful API submission therefore does not prove that the bucket already exists. Readiness and synchronization conditions provide operational evidence of progress and outcome.

The provider defines the resource schema. Field names, allowed values, region identifiers, and API versions are provider-specific. Check the installed provider documentation and CRD schema before authoring a manifest. A valid Kubernetes YAML document can still be rejected because the kind, version, or field is unavailable in the installed package.

### Direct managed resources and platform APIs

Direct managed resources are useful for platform engineers and controlled automation. Their schemas can expose provider details such as account region or storage class. That may be too much choice for an application developer. A platform team can define a higher-level composite API and a Composition that creates several lower-level resources. A developer can then request an application storage capability using a small stable contract, while the platform chooses the provider, naming policy, encryption configuration, and network arrangement.

### Credentials and authority

The provider needs permission to call the external service. Configure credentials using the provider's supported authentication mechanism and restrict those permissions to the intended account and operations. Do not put secret values in a workload manifest or commit them to source control. Kubernetes Secret access itself requires access controls, and a secret-based configuration is not the only authentication method supported by all providers. Follow the specific provider's current authentication documentation.

The identity used by a provider can often provision more than one object. Treat it as a platform control-plane identity. Limit who can create managed resources and who can change provider configuration. Use admission policy, namespace boundaries, review, and cloud-side controls to constrain impact. Kubernetes RBAC determines who can submit API requests; cloud IAM determines what the provider identity can do in the external account. Both layers matter.

### Lifecycle and deletion

Management policy controls can restrict provider actions when the provider supports them. Crossplane documents policies such as Observe, Create, Update, and Delete. Observe-only behavior is useful when the platform needs to inspect an existing external object without changing it. Removing deletion authority can protect an external object when its Kubernetes representation is deleted, but it can also leave an unmanaged resource behind. Policy names and support vary with provider capability and release. Verify them before relying on them.

Deletion is a cloud operation, not merely removal of a YAML file. A provider can use a finalizer so Kubernetes retains the managed-resource object while the external deletion completes. Operators should inspect dependents, data retention obligations, protection policies, and costs before deleting production infrastructure. For stateful resources, define backup and recovery expectations before provisioning. A stuck finalizer may indicate a provider or cloud API problem; removing it without understanding the external state can orphan resources.

## How it works in practice

The platform engineer first confirms that the intended provider and resource API are installed, then reviews its schema and authentication guide. The following illustrates the shape of a Crossplane managed resource from its current getting-started material. It is an AWS S3 bucket example, not a universal Kubernetes resource. The provider API version and fields must match the installed package.

```yaml
apiVersion: s3.aws.m.upbound.io/v1beta1
kind: Bucket
metadata:
  namespace: platform-requests
  name: media-archive
spec:
  forProvider:
    region: us-east-2
```

The engineer applies the manifest through the normal approved deployment path. The provider observes the object and attempts the external operation using its configured identity. The team then checks the specific managed-resource kind and its conditions. For the documented Crossplane example, `READY` and `SYNCED` values report readiness and synchronization. A false condition should prompt inspection of its reason and message, provider pod logs, credentials, permissions, quotas, and cloud API errors. Reapplying the same file repeatedly does not repair an incorrect provider configuration.

For a higher-level API, a Composition can combine several managed resources as one composite request. The consumer sees the composite kind; Crossplane runs the selected composition logic to produce the desired child objects. Functions in a pipeline are invoked in declared order. The platform should make the resulting resources observable so a developer can tell whether a request is pending, ready, or blocked. Avoid hiding useful failure details behind a custom status message.

### Trace the control path

1. A user or GitOps controller submits a custom resource to the Kubernetes API.
2. The API server validates it against the installed schema and admission controls.
3. The provider controller observes the resource and reconciles it.
4. The provider authenticates to the external API and creates or changes the external object when authorized.
5. The controller records observed state and conditions for users and automation.
6. Later changes or deletion cause further reconciliation, subject to supported policy and finalizer behavior.

## Comparison

| Approach | Request surface | Typical control | Main operational concern |
| --- | --- | --- | --- |
| Direct managed resource | Provider-specific Kubernetes kind | Provider schema and resource policy | Consumers may need provider knowledge |
| Composite platform API | Platform-defined custom kind | Composition, schema, and admission policy | Platform team must version and support the abstraction |
| Manual cloud console | Provider's native console or API | Human identity and account permissions | Harder to review and reproduce through Git |
| Observe-only managed resource | Kubernetes representation of existing external object | Provider observes without changing it | It does not imply ownership or safe deletion |

### Worked case: diagnose a managed bucket request

An application team submits a managed bucket object for a media archive. The Kubernetes API accepts it, but after several reconciliation intervals the object is not Ready. The requester assumes the bucket exists because the manifest applied cleanly. The platform operator captures the resource conditions, events, provider controller logs, and the relevant cloud-side object listing before changing credentials or deleting the request.

The object condition says the provider cannot create the bucket because its configured identity lacks permission for the requested operation. The provider pod is running and the resource schema matches the installed API version. These observations weaken two competing explanations: a controller crash and a manifest rejected by an incompatible schema. A cloud audit record shows the attempted request was denied. The team checks the provider identity's role and confirms the needed action is absent. It does not grant broad administrator access. The cloud owner proposes a narrowly scoped permission for the target account and operation, then reviews the change under the normal access process.

After the permission is corrected, the provider reconciles the same managed resource. Its conditions progress to Ready and Synced, and the cloud-side listing shows the expected object. The team still checks the external properties required by the ticket, rather than treating a condition alone as proof that all business requirements were met. The platform engineer records the resource name, provider revision, observed condition, and verification result. The application team receives the namespace-level status without receiving cloud credentials.

Before accepting the request as complete, the team reviews lifecycle authority. The resource uses management settings that allow creation and updates, while deletion behavior is explicitly considered. If the Kubernetes object is removed, a finalizer may keep it present while the provider handles external cleanup. If deletion is prohibited or the provider cannot complete it, the external object may remain and continue to incur cost. The ticket therefore states whether the archive is disposable, how retention is handled, and who approves deletion. A finalizer is not removed merely to make a terminating object disappear.

The case also clarifies the difference between direct managed resources and a platform composite API. A direct bucket resource exposes provider-specific fields and is appropriate for a controlled platform operator. For general application teams, a composition could expose a smaller request with approved retention and access settings, then create the required lower-level resources. In either design, Kubernetes RBAC limits who can submit requests, while cloud permissions limit what the provider identity can do. Readiness, authority, and lifecycle evidence must all agree before a request is declared complete.

:::predict The managed resource is accepted by the API, the provider is running, and its condition reports an authorization denial. Which evidence should guide the next change?
Inspect the denied operation and provider identity permissions, then request the narrow required permission through the cloud access process. Confirm the same object reconciles to Ready and Synced and verify the external resource. Reinstalling the provider or deleting the resource does not address a demonstrated authorization boundary.
:::

:::warning Common pitfalls
- Assuming Kubernetes provisions external infrastructure by itself. Install and configure a controller or provider that supports the resource kind.
- Treating a custom resource as proof that the external object is ready. Inspect conditions and provider events.
- Copying a manifest from another provider version without checking the installed schema. Validate the API version and fields against the package in use.
- Giving the provider broad cloud administrator privileges. Scope the external identity and restrict who can submit provisioning requests.
- Assuming deletion of a Kubernetes object is harmless. Establish external deletion, retention, backup, and finalizer behavior first.
- Treating an observe-only policy as import into full management. Observation does not itself grant update authority or establish the desired lifecycle contract.
:::

:::exam-lens Exam focus
- Identify the provider or controller that translates a Kubernetes API request into an external infrastructure action.
- Distinguish the in-cluster custom resource from the external resource it represents.
- Explain why a provider needs external credentials and why Kubernetes RBAC alone does not constrain cloud permissions.
- Select direct managed resources for provider-level control and a composite API when a platform needs a smaller consumer contract.
- Evaluate readiness, synchronization, deletion, and management policy before declaring a provisioning request complete.
:::

## Summary

- Kubernetes custom resources provide API shapes; controllers implement their behavior.
- Crossplane providers connect supported Kubernetes APIs to external service APIs.
- Managed resources represent external services, while compositions can assemble multiple resources behind a platform API.
- Provider credentials and Kubernetes request permissions are separate security boundaries.
- Reconciliation reports progress over time, so inspect conditions rather than assuming an apply completed provisioning.
- Deletion policies, finalizers, and data retention need explicit review before production use.
