---
id: kcsa-l-033
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.1
lang: en
title: Build a verifiable Kubernetes software supply chain
summary: Trace source, build, image, and deployment evidence so an operator can assess
  where a workload came from and what was checked.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/administer-cluster/verify-signed-artifacts/
  title: Verify Signed Kubernetes Artifacts
  checked: '2026-12-13'
  expect:
  - Verify the SHA256 sum
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images
  checked: '2026-12-13'
  expect:
  - imagePullPolicy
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
A regional health service is preparing a release after a contractor account was found in an old build system. The running image still has a familiar tag, but the team cannot show which source revision produced it or whether the image changed after approval. The platform administrator needs a defensible chain of evidence before allowing the deployment controller to roll out the release.
:::

## What you need to know

### A chain is a set of linked claims

Software supply chain security covers the path from source code through build and packaging to deployment. Each stage can introduce risk: source can be changed, build credentials can be abused, dependencies can be substituted, an artifact can be overwritten, and a deployment can select the wrong artifact. A control at one stage does not prove every later stage is safe. A code review does not prove the builder used that revision. A clean vulnerability scan does not prove the scanned bytes are the bytes deployed.

Think in terms of claims and evidence. A source revision identifies the reviewed input. A build record identifies the builder and inputs. A container image digest identifies immutable content. A signature can bind a trusted identity to an artifact or statement. A verification policy decides whether that identity and statement are acceptable. The cluster then needs to deploy the same artifact that passed those checks. This linkage makes incident response practical: responders can identify the source, dependencies, and release process associated with a running workload.

### Identity, integrity, and provenance answer different questions

Integrity asks whether the bytes changed. A digest such as `sha256:...` identifies content, so changing one byte changes the digest. A digest alone does not say who created the image or whether it is approved. Identity asks which signer or workload produced a signature. Provenance describes how an artifact was produced, including the source and build process. A signature can protect a provenance statement from modification, but a verifier must still evaluate the signer and the statement's content.

A secure process establishes trust roots deliberately. The organization decides which signing identities are allowed, how their credentials are protected, and which claims must be present. A build service identity should be distinct from a human release approver where the workflow requires separation of duties. Verification should fail closed for a production deployment when required evidence is absent or invalid. Exceptions need an owner, scope, and expiration, with a record that can be audited.

### Kubernetes consumes images; it does not define the whole build chain

Kubernetes schedules Pods and asks a node runtime to obtain container images. Kubernetes does not automatically prove that source was reviewed or that a third-party build process is trustworthy. Image pull behavior is a delivery mechanism, not a provenance decision. Admission controls can enforce image policy before objects are persisted, while external build and signing systems create the evidence those policies evaluate.

The official Kubernetes documentation describes verification of signed Kubernetes release artifacts. The method illustrates a general principle: identify the trusted public key or signer, verify the signature against the artifact, and ensure the artifact is the expected one. For application images, organizations commonly use registry and admission integrations for signature and attestation policy. The exact product and policy syntax depend on the selected verifier; do not assume a generic Kubernetes API field performs signature validation.

### Separate build, registry, and cluster responsibilities

A build system should use controlled source inputs and limited credentials. It should record the source revision, builder identity, dependency resolution, and output digest. The registry stores the image and associated metadata. The cluster-side policy checks the image reference and required evidence at deployment time. Runtime monitoring then observes behavior that static checks cannot predict.

These boundaries matter during an incident. If a registry credential leaks, immutable digests help identify what ran, but access logs and credential rotation are still needed. If a builder is compromised, a valid signature only proves that the compromised identity signed the output. If an admission rule is too broad, a correctly signed but unapproved image may enter. Trust depends on the quality of each component and the connections among them.

| Control | Main question answered | Limitation |
|---|---|---|
| Image digest | Which exact image content is referenced? | Does not establish publisher or safety |
| Signature | Which identity signed this content? | Trust in the key and signing process remains necessary |
| Provenance statement | What inputs and process produced the artifact? | Claims need validation and trustworthy collection |
| Vulnerability scan | Which known issues matched the scanned artifact? | Does not prove origin or absence of unknown flaws |
| Admission policy | Should this workload request be accepted? | Only as strong as its scope, inputs, and enforcement |

## How it works in practice

The health service uses a controlled CI job to build an image and publish it to a private registry. The release record stores the source commit, build run, image digest, scan result, and signing identity. The deployment manifest references the digest rather than a mutable tag. An admission verifier checks the image against the team's accepted signer and required provenance before it admits the Deployment.

First, the release operator resolves the tag to the registry-reported digest and confirms that the build record names the intended repository and source revision. The operator does not infer approval from a tag such as `stable`, because tags can be reassigned. Next, the operator verifies the signature and checks that the signer is the expected CI identity. The operator inspects the provenance fields required by policy: repository, revision, builder, and build workflow. Finally, the change review compares the verified digest with the manifest change.

A simplified manifest illustrates immutable selection:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: patient-api
  namespace: production
spec:
  replicas: 3
  selector:
    matchLabels:
      app: patient-api
  template:
    metadata:
      labels:
        app: patient-api
    spec:
      containers:
      - name: api
        image: registry.example.org/health/patient-api@sha256:REPLACE_WITH_VERIFIED_DIGEST
        imagePullPolicy: IfNotPresent
```

The digest placeholder must be replaced with a real digest from the approved release record. The example uses an illustrative registry domain, not a usable production artifact. The policy system is configured separately because Kubernetes does not interpret this digest as a signature check. After deployment, the operator confirms the admitted object uses the approved reference and watches rollout status and application health. A successful rollout proves that Pods became available according to the Deployment controller; it does not prove that the build was trustworthy.

For incident readiness, retain enough evidence to answer who built the image, from which revision, with which workflow and dependencies, which digest was signed, which policy accepted it, and which clusters ran it. Avoid putting signing secrets into manifests or image layers. Restrict CI credentials to the operations they need, rotate them through the organization's credential process, and log changes to signer configuration. A separate emergency process can restore service, but its exception should preserve the digest and reason for later review.

### Verify the release digest

A release ticket for `billing-api` contains a registry digest, an SBOM, a provenance record, and a signature verification result. The digest in the deployment approval differs from the digest named in the provenance record. The release manager says the tag is unchanged, while the auditor says the evidence chain is broken. A tag is not the identity that resolves this mismatch. The consumer must compare the immutable artifact identity across the records and verify the provenance issuer against policy. Pause promotion until the release record and deployment approval refer to the same artifact. Do not edit the evidence to make the mismatch disappear; determine whether the wrong artifact was approved or a record was attached incorrectly.

:::predict Should the team promote this release because the tag is unchanged, given that the approved digest differs from the provenance digest?
No. The digest mismatch means the approval does not identify the artifact whose provenance is supplied. A stable tag cannot repair that gap. Hold promotion, establish which digest was built and verified, and regenerate or correct the approval chain from authentic records.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-l-033-release-evidence-branch",
  "type": "branch",
  "title": "Resolve the artifact evidence mismatch",
  "prompt": "Use the release record before deciding whether to promote.",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "The approved Deployment digest differs from the provenance digest. The tag is unchanged. What next?",
      "choices": [
        {
          "label": "Hold promotion and reconcile the digest against authentic build and provenance records.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The identity gap is contained",
          "explain": "A tag can move and cannot resolve a digest mismatch. Promotion waits for matching evidence."
        },
        {
          "label": "Promote because the tag is unchanged and an SBOM is present.",
          "verdict": "avoid",
          "outcome": "The mismatch remains",
          "explain": "An SBOM inventories components and a tag is mutable. Neither matches approval to provenance."
        }
      ]
    },
    "verify": {
      "prompt": "Provenance is confirmed for one digest, but approval names another. What closes the gap?",
      "choices": [
        {
          "label": "Edit the approval to the confirmed digest without investigating its history.",
          "verdict": "avoid",
          "outcome": "The authorization trail is obscured",
          "explain": "A record edit could hide which artifact was authorized. Preserve evidence and use the approved correction process."
        },
        {
          "label": "Keep promotion blocked, establish which digest was authorized, then issue a traceable correction tied to verified evidence.",
          "verdict": "best",
          "outcome": "The approval chain becomes auditable",
          "explain": "Resolve the discrepancy and document a correction connecting authorization to the verified artifact."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes artifact governance exercise. Kubernetes is a registered trademark of The Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating a tag as immutable.** Pin the deployment to a digest and retain the human-readable release tag separately.
- **Assuming a digest proves publisher identity.** Verify a signature against a trusted identity and policy.
- **Treating a green scan as a complete security case.** Combine scanning with provenance, review, and deployment controls.
- **Checking an image before deployment but allowing another reference later.** Enforce policy at the cluster boundary and compare the admitted reference.
- **Trusting a signature without evaluating the signer.** Limit accepted identities and validate the statement's required claims.
- **Keeping no build evidence.** Retain source, workflow, digest, and policy results for investigation and audit.
:::

:::exam-lens Exam focus
- Distinguish integrity, publisher identity, provenance, vulnerability findings, and admission decisions.
- Trace the relationship between source revision, build process, image digest, and deployed workload.
- Explain why Kubernetes image pulling alone does not establish a trustworthy software supply chain.
- Identify the trust assumptions in signing and verification.
:::

## Summary

- Supply chain assurance links source, build, artifact, and deployment evidence.
- A digest identifies image content, while a signature identifies a signer under a trust policy.
- Provenance claims need validation and a trustworthy producer.
- Kubernetes can host enforcement integrations, but it does not create source or build trust by itself.
- Deploy the exact verified digest and retain evidence for response and audit.
