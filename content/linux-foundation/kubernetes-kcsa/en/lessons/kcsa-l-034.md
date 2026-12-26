---
id: kcsa-l-034
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.2
lang: en
title: Secure image repositories and image selection
summary: Control who can publish and retrieve images, and make Kubernetes image references
  predictable during deployment and recovery.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images
  checked: '2026-12-13'
  expect:
  - imagePullPolicy
- url: https://kubernetes.io/docs/tasks/configure-pod-container/pull-image-private-registry/
  title: Pull an Image from a Private Registry
  checked: '2026-12-13'
  expect:
  - kubectl create secret docker-registry regcred
  - imagePullSecrets field in the configuration file specifies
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
A retail platform team is moving its checkout service from a shared public registry to a private company registry. During a test rollout, some nodes can pull the image while newly provisioned nodes report an authorization failure. The security review also finds production manifests using the `latest` tag. The team must fix access and make the selected image consistent across nodes and restarts.
:::

## What you need to know

### A repository is both a distribution service and a trust boundary

A container registry stores image manifests and layers and serves them to clients such as Kubernetes node runtimes. Repository security includes publisher permissions, reader permissions, credential handling, transport security, retention, audit records, and controls on which artifacts may be promoted. A private repository reduces public exposure, but private does not mean trustworthy by itself. A compromised publisher can place harmful content in a private registry, and an overbroad reader credential can expose every repository it can access.

Separate permissions for publishing and pulling. Build identities generally need write access only to their target repositories. Cluster workloads usually need pull access, not permission to overwrite images. Use distinct credentials by environment where practical, and remove access when a workload or team no longer needs it. Registry audit records can help connect a publishing event or credential to a digest, but logs do not substitute for authorization controls.

### Image names, tags, and digests

An image reference identifies a registry, repository, and optionally a tag or digest. A tag is a convenient name that can be moved to another image. Kubernetes documents that `latest` is used when a tag is omitted, and the default pull policy is `Always` for an image with the `:latest` tag or no tag. For another explicit tag, the default is `IfNotPresent`. The pull policy is set when the object is first created and is not automatically changed if the image reference later changes.

A digest identifies content. Using `repository@sha256:...` makes the requested content explicit even if someone changes a tag. Digest pinning improves repeatability and gives incident responders an exact artifact identifier. It also means updates require a manifest change to a new digest. Teams can keep a release tag in documentation or annotations for readability, while the workload uses the digest as its deployment reference.

Pull policy affects when a node contacts the registry. `Always` asks the runtime to resolve the image on each launch, although cached layers may be reused when the resolved digest matches. `IfNotPresent` uses a local copy if present and pulls when absent. `Never` requires the image to be present locally and will not fetch it. These choices do not validate provenance. A pull policy governs availability and freshness behavior, not whether the artifact was approved.

### Private registry credentials

Kubernetes supports providing registry credentials through a Secret of type `kubernetes.io/dockerconfigjson` and referring to it through `imagePullSecrets` in a Pod specification. The Secret must be available in the Pod's namespace. A reference to a Secret in another namespace does not grant access. The node runtime uses the configured credential to pull the image; application containers do not need to receive that credential as an environment variable.

Credentials are sensitive data. Limit who can create and read them, avoid committing encoded Docker configuration to source control, and use the platform's supported secret management and rotation process. Base64 encoding in a Secret data field is not encryption. Cluster controls for encryption at rest and access authorization should be evaluated separately. For a managed registry, a cloud-native node identity or workload integration may reduce static secrets, but its exact behavior depends on the provider and runtime configuration.

### Availability and repository hygiene

A production pull path depends on DNS, network routes, TLS trust, registry health, authorization, and image retention. A successful pull on one node does not prove that every node pool has equivalent network reachability or credentials. Test a new node as well as a warm node with cached layers. Keep required release digests available for rollback and disaster recovery. Garbage collection or retention rules should not remove an image that an active workload or recovery plan needs.

| Choice | Behavior | Typical use and caution |
|---|---|---|
| Mutable tag | Resolves to content selected by registry state | Convenient for humans; can drift between deployments |
| Digest reference | Selects content by immutable digest | Reproducible rollout; requires explicit update for new content |
| `Always` | Consults registry whenever a container starts | Useful when tag resolution must be refreshed; not a signature check |
| `IfNotPresent` | Uses local image if available, otherwise pulls | Efficient for pinned images; node caches can differ |
| `Never` | Does not contact registry | Controlled preloaded environments; fails when image is absent |

## How it works in practice

The administrator first creates a pull Secret in the `checkout` namespace using the documented kubectl command. Run it in a protected terminal so credentials do not enter shell history or shared logs. The values below are placeholders; use the approved registry endpoint and a narrowly scoped pull identity.

```sh
kubectl create secret docker-registry regcred \
  --docker-server=registry.example.org \
  --docker-username=checkout-puller \
  --docker-password='<supplied-securely>' \
  --docker-email=platform@example.org \
  --namespace=checkout
```

Then the Pod template refers to the same namespace-local Secret and pins an approved digest:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: checkout-smoke
  namespace: checkout
spec:
  containers:
  - name: app
    image: registry.example.org/retail/checkout@sha256:REPLACE_WITH_APPROVED_DIGEST
    imagePullPolicy: IfNotPresent
  imagePullSecrets:
  - name: regcred
```

For a Deployment, place `imagePullSecrets` and the container image under `spec.template.spec`, so newly created Pods inherit the settings. Do not copy the password into the Pod specification. Confirm the Secret exists in the same namespace, the registry hostname matches the image reference, the pull identity has read access, and each eligible node can resolve and reach the registry over its required TLS path. A test on a node with a cached image can hide a broken credential, so perform a controlled test with a digest not already cached or on a fresh node.

When a pull fails, read the Pod event before changing credentials. `unauthorized` usually points toward identity, scope, or Secret linkage. A name-resolution or timeout event suggests network or DNS. A certificate error points toward TLS trust or endpoint configuration. An image-not-found response may indicate repository, tag, or digest error. Diagnose the reported layer rather than granting broader access as a shortcut.

After recovery, rotate any exposed credential, validate that the old credential no longer works, and audit where it was used. Record the approved image digest and retention requirement with the release. A rollback is safe only when the old digest remains retrievable and compatible with the current configuration. Check both the new image pull and the application readiness signal; a successful image download alone does not establish service health.

### Two replicas with the same tag

A scheduled restart follows an image rollout. The workload specification uses a mutable `stable` tag, and the two replicas report different image identities after the restart. The deployment owner says both Pods use the same tag, so the replicas must be equivalent. The incident record also shows that the registry tag moved during the maintenance window. The tag is a pointer and can resolve to different content over time. Compare the observed identities and the intended release digest, then pin the approved digest in the workload specification. Record the change and confirm the replicas converge. This resolves the disagreement without assuming that either replica is compromised or that the registry is unavailable.

:::predict What evidence best explains why two replicas using `stable` can run different image contents?
The registry record shows the tag moved, and the replicas report different image identities. A tag can resolve to changing content, so matching tag text does not prove matching bytes. Compare against the release digest and pin that digest to make the intended artifact explicit.
:::

:::warning Common pitfalls
- **Using `latest` for a controlled production rollout.** Pin the manifest to the release digest.
- **Assuming a private repository is automatically safe.** Restrict publishers and validate artifacts before promotion.
- **Creating the pull Secret in the wrong namespace.** Create it where the Pod runs and reference it in the Pod template.
- **Putting registry passwords in manifests or source control.** Use a Secret and limit its access and lifetime.
- **Testing only on a warm node.** Verify pulls on a node without the image cached.
- **Treating `Always` as an integrity control.** It changes pull behavior; use separate verification policy for trust.
:::

:::exam-lens Exam focus
- Explain how registry permissions and image pull credentials differ from artifact verification.
- Compare tag and digest references and predict the effect of pull policies.
- Identify why an `imagePullSecret` must be available to the Pod in its namespace.
- Diagnose pull failures using Pod events and the relevant registry, network, or credential layer.
:::

## Summary

- Registries distribute images and form an important access boundary.
- Tags can move; digests identify specific image content.
- Pull policy controls registry contact and cache use, not artifact trust.
- Private registry credentials belong in controlled Secrets referenced by the Pod.
- Test cold-node pulls and retain approved digests for rollback.
