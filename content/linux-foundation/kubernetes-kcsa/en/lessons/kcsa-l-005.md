---
id: kcsa-l-005
exam: kubernetes-kcsa
objective_ids:
- kubernetes-kcsa-1.5
lang: en
title: Trace a container image from build to cluster
summary: Assess artifact repository and image security across build, publication,
  and Kubernetes deployment.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images (Kubernetes)
  checked: '2026-12-13'
  expect:
  - imagePullPolicy
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Pod template
  - rollout
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CNCF KCSA Curriculum (unversioned)
---

:::brief Scenario
A regional retailer is preparing a release for its inventory API. The build pipeline publishes an image tagged `stable`, and the cluster pulls from an internal registry. During an incident review, two nodes are found running different image contents under that same tag. The platform engineer must make the release identity reproducible and ensure only reviewed artifacts reach production.
:::

## What you need to know

### The image is a deployable artifact

A container image packages a filesystem and metadata used to start a container. A registry stores and serves images, usually organized by repository and reference. The cluster does not understand whether application code is safe merely because the image can be pulled. Security work therefore begins before deployment: control source access, review changes, build in a controlled environment, scan dependencies, and restrict who can publish release artifacts.

The artifact should move through a defined promotion path. A developer build can be tested in a lower environment, while production consumes an artifact that has passed the required review. Rebuilding separately for production can undermine that evidence because the resulting bytes may differ. A stronger process promotes the tested artifact and records its immutable identity and provenance. Provenance describes where and how an artifact was built, while a signature can help a verifier establish that a trusted identity approved the artifact. These controls need a verifier or admission policy; storing metadata alone does not enforce anything.

### Names, tags, and digests

An image reference commonly contains a registry, repository, and tag or digest. A tag is a human-friendly name that can be reassigned. If a team moves `stable` to a new image, future pulls by that tag may resolve to the new contents. Existing containers do not spontaneously replace their image because a tag moved. This creates ambiguity when workloads or nodes resolve a mutable tag at different times.

A digest identifies image content by its content-addressed value. Pinning a workload to a digest makes the intended artifact explicit and supports repeatable rollout and rollback. Digest pinning does not prove that the image is benign, current, or approved. It gives the team a stable identity to validate against scanning, signature, provenance, and release records. A digest can still point to a vulnerable image, so review remains necessary.

Kubernetes has an `imagePullPolicy` that controls when the kubelet tries to retrieve an image. The setting is separate from the reference’s trustworthiness. A pull policy cannot turn a mutable tag into an immutable release identity. Also, Kubernetes sets a default pull policy when the object is first created based on the image reference; later changing the image reference does not automatically recalculate that field. Inspect the rendered Pod template rather than assuming a changed tag also changed its policy.

### Repository security and access

Treat the registry as a production control plane for software artifacts. Require authenticated publishing, grant write access only to build identities and release operators, and separate read permissions where the image is private. Protect credentials as secrets and avoid placing long-lived registry passwords in a Pod specification or source repository. Use the cluster’s supported credential integration and scope credentials to the required repositories.

Separate repositories or namespaces can help distinguish development output from approved release artifacts, but names are not security boundaries by themselves. Enforce access policy in the registry. Record who published or promoted an image and retain logs long enough for incident investigation. Configure retention with care: deleting old tags can remove a convenient label, while deleting the underlying content can impair rollback or forensic work.

Scanning is useful at more than one point. A build-time scan can block known vulnerable dependencies before publication. A registry scan can identify findings in stored artifacts as vulnerability data changes. Neither scan proves the application is safe. Results depend on the scanner’s database, package visibility, and configuration. Define how the team triages severity, exceptions, and remediation deadlines. Do not equate “zero findings” with “trusted”; review source, build process, configuration, and runtime privileges too.

### Deployment and runtime boundaries

A Deployment’s Pod template contains the image reference and related container settings. A change to that template creates a rollout. Review the exact reference, service account, environment configuration, mounted data, and security context together. Image security is not isolated from runtime security: a trustworthy image can be exposed by excessive permissions, and a constrained Pod can still run vulnerable application code.

Use a controlled release identity and policy to connect artifact evidence with admission. For example, an organization may require a signature from its release pipeline before accepting a production Pod. The policy must define which issuer or key is trusted, what repository is allowed, and how failures are handled. Test enforcement in a non-production namespace first. An annotation claiming “verified” is not equivalent to cryptographic verification by a trusted component.

| Reference or control | What it provides | Limitation to remember |
|---|---|---|
| Mutable tag such as `stable` | Readable channel for humans and automation | The tag can later point to different content |
| Image digest | Stable content identity for a selected image | Does not establish safety or publisher identity |
| Vulnerability scan | Findings known to the scanner at scan time | Cannot guarantee absence of defects |
| Signature and provenance policy | Evidence that a trusted workflow approved an artifact | Useful only when a verifier enforces the policy |

## How it works in practice

The retailer’s release pipeline builds the API once, tests it, scans it, and publishes it to a protected release repository. The release record captures the digest and links it to the source revision and build identity. A deployment review checks that same digest and the policy result. An operator can inspect the live Pod specification and image ID to compare what was requested with what the node started.

The following illustrative template pins a digest. The digest value is intentionally a placeholder and must be replaced with a real value emitted by the organization’s trusted pipeline.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory-api
  namespace: production
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inventory-api
  template:
    metadata:
      labels:
        app: inventory-api
    spec:
      containers:
      - name: api
        image: registry.example.internal/inventory/api@sha256:REPLACE_WITH_VERIFIED_DIGEST
        imagePullPolicy: IfNotPresent
        ports:
        - name: http
          containerPort: 8080
```

Before applying this manifest, verify that the digest belongs to the expected repository and release record. Confirm the cluster can authenticate to the private registry and that the required admission verifier is active. Then use the normal review and deployment process. After rollout, inspect status and events, and verify that each new Pod reports the expected image. If the rollout fails, do not quietly switch to a mutable tag. Investigate pull authorization, digest availability, and policy results, then make an explicit reviewed change.

For incident response, preserve the manifest revision, deployment events, registry audit events, scan output, and release provenance. If an image must be withdrawn, coordinate registry access and workload remediation. Removing a tag alone may not stop already running containers, and cached content may remain on nodes. Replace or scale down affected workloads through the controlled deployment process. Rotate credentials if registry credentials may have been exposed.

The right controls depend on the threat model. A public open-source image may have a different access model than an internal proprietary service, but both need an accountable source and update process. Teams should define who may build, who may approve, and who may deploy. Automating those checks reduces reliance on memory, but the policy itself must be maintained as keys, repositories, and release processes change.

```oca-lab
{
  "id": "kubernetes-kcsa-005-case-branch",
  "type": "branch",
  "title": "Image provenance response",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "A rollout references a digest different from the approved build record and shows ImagePullBackOff. What is the best next action?",
      "choices": [
        {
          "label": "Retry the mutable tag until the registry responds.",
          "outcome": "The release identity is still uncertain.",
          "verdict": "avoid",
          "explain": "Retrying a mutable tag may retrieve different content without establishing which image was approved."
        },
        {
          "label": "Stop rollout and restore the approved digest through the release process, preserving manifest and event evidence.",
          "outcome": "The rollout now refers to the approved artifact.",
          "verdict": "best",
          "explain": "Compare the deployment reference with the recorded release digest before allowing new replicas.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "The approved digest is restored, but the Pod still cannot pull it. Which evidence should guide the next check?",
      "choices": [
        {
          "label": "Inspect the pull event and registry access configuration for the authorized workload identity.",
          "outcome": "The team can distinguish a rejected pull from an unapproved image.",
          "verdict": "best",
          "explain": "The pull event records the registry response. Check it against the workload identity and repository access policy."
        },
        {
          "label": "Replace the digest with a newer tag to test whether the Pod starts.",
          "outcome": "The rollout would use a different artifact.",
          "verdict": "avoid",
          "explain": "Changing the image reference cannot explain a registry authorization failure."
        }
      ]
    }
  }
}
```

:::predict Image provenance case: A release Pod reports ImagePullBackOff after a tag was changed. The deployment manifest now names a familiar repository, but the digest differs from the approved build record. What evidence decides whether to retry or roll back?

The changed digest is the decisive provenance mismatch. Compare the deployment reference with the approved build record and registry image metadata, then stop rollout and restore the known approved digest through the release process. The pull error alone could be connectivity or authorization, but neither explains why the requested content differs from the recorded artifact. Preserve the manifest revision, digest, and event text. Do not keep retrying a mutable tag, since that can fetch different content while obscuring the release identity.
:::

:::warning Common pitfalls
- **Treating a tag as a fixed release.** Record and deploy the digest when repeatability matters.
- **Assuming a scan proves safety.** Use scan results as one input alongside source and build review.
- **Storing registry passwords in manifests.** Use an approved credential mechanism and restrict access.
- **Assuming signing automatically blocks bad images.** Confirm a verifier enforces the required trust policy.
- **Changing a tag without checking pull policy.** Inspect the Pod template and understand its effective policy.
- **Deleting a compromised tag and stopping there.** Find running workloads and remediate them explicitly.
:::

:::exam-lens Exam focus
- Distinguish a mutable tag from a digest that identifies image content.
- Explain why repository access and a controlled promotion process matter.
- Recognize scanning, signing, and provenance as related but distinct controls.
- Relate the image in a Deployment template to the artifact that runs in Pods.
:::

## Summary

- Registry controls protect the path from build output to deployment.
- Tags are convenient labels, while digests give a stable content identity.
- Scanning finds known issues but does not certify an image as safe.
- Signatures and provenance help only when trusted policy verifies them.
- Review image identity and runtime settings together during a rollout.
