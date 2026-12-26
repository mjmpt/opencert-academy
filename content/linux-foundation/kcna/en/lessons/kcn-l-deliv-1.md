---
id: kcn-l-deliv-1
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-deliv-1
lang: en
title: Building a traceable Kubernetes delivery path
summary: Connect source changes, built images, registry artifacts, declarative configuration,
  and deployment evidence.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images
  expect:
  - image digest
  - imagePullPolicy
  - registry
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments
  expect:
  - RollingUpdate
  - maxSurge
  - desired state
  checked: '2026-12-12'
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
A regional payment processor has a Kubernetes service that is deployed manually from engineers’ laptops. During a Friday change window, one team applies a new image while another updates a ConfigMap, and the production version cannot be reconstructed. The platform lead wants a repeatable application delivery path that records what changed, builds a deployable artifact once, and promotes that artifact through environments with review and rollback evidence.
:::

## What you need to know

### Delivery is a chain of controlled transformations

Application delivery covers the steps from source change to a running workload. A typical path includes source control, build and test, image creation, artifact storage, deployment configuration, rollout, and observation. Each stage should leave evidence that the next stage can use. The chain is easier to reason about when a source revision, build result, image digest, and deployed workload can be connected.

A container image packages an application and its runtime filesystem. A registry stores and distributes images. Kubernetes does not build an image from source as part of a normal Pod deployment. Instead, a Pod specification refers to an image, and a node's container runtime obtains that image when needed. This separation means build tools belong in a build system, while the cluster runs the resulting artifact.

A tag such as `payments:2026.12.12` is a human-readable reference. Tags can be moved unless registry policy prevents it. A digest identifies image content by its cryptographic content address. When a release process needs strong traceability, recording the digest helps show exactly which artifact was tested and deployed. A tag remains useful for discovery, but a mutable tag alone can make later reconstruction ambiguous.

The build should not silently fetch arbitrary dependencies or embed deployment credentials. Pinning dependencies and using controlled build inputs improves repeatability. Credentials should be provided through the build platform's secret mechanism and scoped to the operation. They should not be committed in a Dockerfile, source file, image layer, or build log. A production delivery process also scans and signs artifacts according to organizational policy, but those controls do not replace testing or review.

### Declarative configuration describes desired state

Kubernetes manifests describe API objects such as Deployments, Services, ConfigMaps, and Ingresses. A manifest records the desired configuration that a controller reconciles with current cluster state. A Deployment template can name an image and define replicas, labels, probes, and resource settings. Applying a changed manifest asks the API server to store the new desired state; controllers then work toward it.

Keep application source, build instructions, and environment-specific deployment configuration understandable and reviewable. Some teams store all of these in one repository. Others maintain a separate configuration repository. The choice depends on ownership and release controls. In either case, reviewers should be able to identify the source revision, image version, configuration changes, and intended environment before promotion.

A CI pipeline commonly validates source, runs tests, builds an image, and publishes it to a registry. A CD process delivers the selected artifact and configuration to an environment. The terms continuous delivery and continuous deployment are often distinguished by whether a human approval is required before production. Exam questions may use these labels broadly, so reason from the stated control: automated preparation and an explicit production approval is delivery with a gate; automatic production promotion after checks is deployment.

A GitOps controller follows a declarative source of truth and reconciles the cluster toward it. In this pattern, an operator changes version-controlled configuration, and the controller observes and applies the desired state. The cluster state is not the only record of intent. This can improve auditability and reduce ad hoc changes, though it does not guarantee that the repository is correct or that every change is safe. Access controls, review rules, and drift alerts still matter.

### Separate build and deploy responsibilities

A build pipeline runs in a controlled environment and produces an artifact. A deployment process selects an artifact and configuration for a target environment. Rebuilding separately for development, staging, and production can create different bytes from the same source revision. Promoting one tested image digest reduces that risk. Configuration can vary by environment, but the application artifact should remain identifiable.

The cluster's image pull behavior affects when an image is retrieved. A registry must be reachable and the workload must have suitable image pull authorization where required. Image pull secrets and service account configuration are sensitive operational details. A successful build does not prove that the target cluster can pull the image. Preproduction checks should exercise the target registry path and workload permissions.

Deployment configuration should be validated before it reaches production. Useful checks include manifest schema validation, policy checks, unit and integration tests, and a review of resource and security settings. A deployment controller can report that a rollout has completed, but that is not proof that business behavior is correct. Synthetic checks, application metrics, and error rates provide additional evidence after the rollout.

The boundary between pipeline and cluster should be explicit. A pipeline identity with permission to administer every namespace creates a large blast radius. Prefer a scoped deployment identity and separate permissions for production promotion. The process should also make it possible to pause or reject a release when checks fail. A green build is evidence about the build stages that ran, not a blanket authorization for every environment.

### Track provenance and protect the artifact

Provenance connects a deployed artifact to its source and build process. Record the source revision, build identifier, image reference or digest, and deployment change. If a security investigation discovers a vulnerable library, this information helps identify affected releases. If a rollback is needed, the team can select a previously tested image rather than guessing which tag was active.

An image registry is part of the delivery system's trust boundary. Limit who can push production tags, retain required versions, and define cleanup rules that do not delete rollback candidates. Pull access and push access serve different purposes and should be granted separately. A cluster should not need broad permission to overwrite images merely to download them.

A manifest can refer to an image by tag or digest. Digest references make the intended content explicit, while tags can make configuration easier for people to read. A common pattern records both in release metadata or uses a digest in the deployment and a tag in the release record. Whichever approach is selected, the release process should ensure that the referenced artifact is the one that passed validation.

## How it works in practice

The payment team stores deployment configuration in a reviewed repository. A pipeline checks the commit, builds an image, pushes it, and records the digest. The following commands illustrate a local build and registry push; authentication is assumed to be configured through the approved credential helper, not embedded in the command or Dockerfile.

```sh
docker build -t registry.example.net/payments/api:2026.12.12 .
docker push registry.example.net/payments/api:2026.12.12
docker image inspect registry.example.net/payments/api:2026.12.12 --format '{{index .RepoDigests 0}}'
```

The pipeline captures the returned digest and updates the reviewed Deployment manifest. In Kubernetes, an image reference can use that digest:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payments-api
  namespace: payments
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payments-api
  template:
    metadata:
      labels:
        app: payments-api
    spec:
      containers:
      - name: api
        image: registry.example.net/payments/api@sha256:REPLACE_WITH_BUILT_DIGEST
        ports:
        - name: http
          containerPort: 8080
```

The placeholder must be replaced with a real digest by the release automation. A reviewer checks the diff and the build record. After approval, the deployment controller applies the desired state. The team observes rollout status and then checks application-level indicators. A command that reports all replicas updated confirms controller progress, while service-level checks determine whether requests succeed.

```sh
kubectl rollout status deployment/payments-api -n payments
kubectl get pods -n payments -l app=payments-api
kubectl describe deployment payments-api -n payments
```

If the rollout causes increased errors, the operator uses the recorded prior digest and configuration revision to restore the previous release through the normal reviewed path. A rollback should preserve evidence about the failed version and the reason for reverting. Simply deleting Pods is not a release rollback because the Deployment controller recreates Pods from its current template.

### Compare delivery approaches

| Approach | How desired state changes | Useful when | Main operational concern |
|---|---|---|---|
| Imperative pipeline command | Pipeline sends a deployment command to the cluster | A small system needs a straightforward controlled release | Pipeline credentials and command history need careful control |
| Declarative apply | Pipeline applies versioned manifests | Teams want reviewed configuration and repeatable changes | Repository and cluster state can drift if edits bypass the process |
| GitOps reconciliation | Controller watches declared configuration and reconciles it | Teams want cluster changes tied to repository state | A bad approved commit can still be reconciled automatically |

These approaches can coexist. For example, CI can build and publish an image, while a GitOps controller handles deployment. The important boundary is that the build output is traceable and the deployment intent is reviewed. Do not assume that a named tool automatically supplies security, approval, or rollback controls. Those properties depend on configuration and operating practice.

:::warning Common pitfalls
- Building a different image separately for each environment. Promote the same tested artifact and vary only the configuration that should differ.
- Treating a mutable image tag as proof of artifact identity. Capture the digest or another immutable artifact identifier.
- Putting registry passwords in a Dockerfile or command history. Use the build system's secret handling and scoped identity.
- Assuming Kubernetes builds source code during deployment. Build and publish the image before a Pod references it.
- Treating a completed rollout as proof that the service works. Check application behavior and service indicators after controller status is healthy.
- Granting the CI identity cluster-wide administrative access. Scope permissions to the intended deployment target and operation.
:::

:::exam-lens Exam focus
- Trace the relationship between source, build, image registry, manifest, and running workload.
- Distinguish the role of CI from the role of CD and identify where a human approval can occur.
- Explain how declarative desired state and reconciliation support repeatable delivery.
- Select artifact promotion and provenance practices that make a release reproducible.
- Recognize that successful Kubernetes rollout status and successful application behavior are different checks.
:::

:::predict At 16:40, the release record says image tag `api:release-42` passed staging, but the registry shows that tag was pushed again after staging and the production manifest still names the tag; what should the release reviewer require before promotion?

Require the production manifest and release record to identify the exact tested image digest, then verify the deployment uses that digest. The tag’s later movement means the staging evidence no longer proves which image production would pull.
:::

## Summary

- Application delivery transforms a reviewed source change into a traceable running workload.
- Build systems create images; Kubernetes schedules and runs the images referenced by workload specifications.
- Image digests identify content more precisely than mutable tags.
- Declarative manifests record desired state, and controllers reconcile actual state toward it.
- CI credentials, registry permissions, and production approvals should be scoped to their roles.
- Verify both rollout progress and application behavior, and preserve the prior artifact and configuration for recovery.
