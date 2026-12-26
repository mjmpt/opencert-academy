---
exam: google-cloud-devops-pro
id: gcd-l-023
title: Bind Security Evidence to Container Digests
lang: en
level: Professional
objective_ids:
- gcd-2.4
summary: Bind scan results, build provenance, and deployment attestations to an immutable image digest, then enforce
  the required evidence.
audience: Cloud engineers and SREs preparing for the Professional Cloud DevOps Engineer exam.
goal: Design a release gate that can distinguish a scanned artifact from an artifact authorized for deployment.
topics:
- gcd-2.4
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/artifact-analysis/docs/container-scanning-overview
  title: Artifact Analysis container scanning overview
  checked: '2026-12-13'
  expect:
  - images are scanned only once, based on the image's digest
  - prevent container images with known security issues from running
- url: https://docs.cloud.google.com/binary-authorization/docs/overview
  title: Binary Authorization overview
  checked: '2026-12-13'
  expect:
  - the attestation is a record that contains the registry path and digest of the image
  - Binary Authorization checks the policy and enforces any rule it finds
- url: https://docs.cloud.google.com/build/docs/securing-builds/generate-validate-build-provenance
  title: Generate and validate build provenance
  checked: '2026-12-13'
  expect:
  - Build provenance is a collection of verifiable data about a build
  - input source locations
status: draft
exam_version: Exam guide live November 23, 2026
---

:::brief Scenario
A healthcare software team promotes a container from test to production after a scanner reports no critical findings. A release engineer notices that the deployment uses a tag that was repointed after the scan completed. The team needs evidence that follows the exact image through review and a control that rejects an image when required evidence is absent.
:::

## What you need to know

### A tag is a locator, not a durable identity
A container image reference can use a human-readable tag such as `checkout:release`. A tag can be changed to refer to another image. A digest identifies image content and is the stable reference to use when connecting a scan, build record, approval, and deployment. The release system should capture the digest produced by the build and pass that exact digest to later stages. Re-resolving a tag in each stage can silently change the object under review.

Artifact Analysis scans supported images in Artifact Registry. Its container scanning overview explains that images are scanned based on their digest and that changing tags does not trigger a new scan. Findings represent known vulnerabilities or malicious packages from monitored sources. A clean result means no findings were returned under the service's coverage and data at that time. It does not prove that the image contains no defect, that every package is monitored, or that the image came from an approved source. Define how the pipeline handles pending analysis, unavailable data, severity thresholds, and exceptions.

### Scan, provenance, and attestation answer different questions
A vulnerability occurrence describes a finding associated with an artifact. Build provenance records verifiable facts about how an artifact was built, including image digests, source locations, build arguments, and duration. It helps establish what inputs and process produced the output. Provenance alone does not say that the artifact satisfies a security policy.

An attestation is a signed statement about an image digest. A trusted signer can attest that a required review or test passed. Binary Authorization checks attestations against configured policy when an image is deployed. The control is useful because the deployment decision is tied to policy and artifact identity, rather than a pipeline convention that operators can accidentally bypass. Configure the attestor trust carefully: the signer must be controlled by the process whose claim it represents.

| Evidence or control | Main question answered | Limitation |
|---|---|---|
| Artifact Analysis finding | What known package or image issues were detected? | Coverage depends on supported content and available vulnerability data. |
| Cloud Build provenance | Which inputs and build details produced this digest? | Provenance describes origin; it does not automatically approve deployment. |
| Attestation | Did a trusted process make a signed claim about this digest? | The claim is only useful if signer identity and statement meaning are trusted. |
| Binary Authorization policy | Is this image allowed to deploy under configured rules? | Policy must be configured for the actual deployment environment and identities. |

### Separate evidence creation from deployment authority
A secure design assigns narrow roles. The build identity writes the image and build metadata. A scanning or verification stage reads scan results and evaluates the release rule. A separate signer creates an attestation only after its required checks succeed. The production deployment identity can request deployment, but the platform enforcement point evaluates the configured policy. Do not let an ordinary build step impersonate the trusted signer or modify the policy that governs its own output.

Apply the same reasoning across environments. A test attestation can mean that integration tests passed. A production attestation can mean that a release review and required security checks passed. Avoid reusing a broad statement such as “approved” without defining who issued it, what evidence was checked, and which environment it authorizes. If a candidate changes, even by rebuilding from the same source, its digest may change and prior evidence may no longer apply.

### Decide how failures behave
A release gate must distinguish a negative finding from missing evidence. If scan analysis is still pending, the absence of findings is not a pass. If provenance is absent, the team cannot use it to establish the build inputs. If an attestation does not match the deployed digest or comes from an untrusted signer, the policy should reject it. Exception paths should record an owner, reason, scope, and expiration rather than weakening the general deployment rule.

The objective is not to maximize the number of scanners. It is to preserve a verifiable chain from source revision to built digest, evaluated findings, signed decision, and deployed workload. A dashboard can help a reviewer understand status, but a dashboard does not enforce a rule. Enforcement belongs at the point where deployment is authorized.

## How it works in practice

A platform team stores images in Artifact Registry and deploys a service to a production cluster governed by Binary Authorization. The build stage emits an image digest and provenance. The security stage waits for analysis of that digest, evaluates the team's documented severity policy, and records the result. A trusted attestor signs the digest only after required checks pass. Production deployment references the digest and Binary Authorization checks the attestation under the applicable policy.

For example, the release manifest should preserve the digest, not reconstruct an image from a tag:

```text
us-central1-docker.pkg.dev/acme-prod/apps/checkout@sha256:4d8c...e91a
```

The omitted characters above are illustrative. In an actual release record, retain the full digest returned by the registry. A useful release record links the source revision, build identifier, provenance, scan status and timestamp, attestation identity, deployment target, and final deployment result. Store those records in systems with appropriate access controls and retention.

A reviewer can trace a rejected release in this order:

1. Confirm that the deployment references the candidate digest recorded by the build, not a tag resolved later.
2. Check that provenance identifies the expected source and build process.
3. Confirm that Artifact Analysis has completed for that digest and apply the team's documented finding threshold.
4. Check whether the required signer created an attestation for the same digest.
5. Inspect the Binary Authorization policy result and its environment-specific rule.
6. If an exception is approved, document its scope and expiry, then preserve the normal policy for other releases.

Do not infer that a successful build implies successful scanning, or that a successful scan implies an approved deployment. Each stage has its own output and failure conditions. Alert on delays and failed stages so an operator knows whether the release is blocked by a real finding, missing data, or policy configuration. Re-run checks only against the captured digest; rebuilding changes the artifact and requires new evidence.

:::warning Common pitfalls
- **Deploying a mutable tag after scanning.** Carry the digest from the scan through deployment and compare it with the attested digest.
- **Treating no findings as proof of safety.** Check scan completion and understand the coverage and policy threshold.
- **Using provenance as an approval.** Provenance describes the build; a separate trusted decision must authorize release.
- **Signing before checks finish.** Restrict signing to the stage that evaluates all required evidence.
- **Letting the build edit its own enforcement policy.** Separate policy administration from build and deploy identities.
- **Reusing evidence after a rebuild.** Require evidence for the new digest, even when source revision appears unchanged.
:::

:::exam-lens Exam focus
- Distinguish vulnerability findings, build provenance, attestations, and deployment policy.
- Follow an artifact by digest through scanning, signing, and deployment.
- Select a control that enforces a release condition at deployment time.
- Identify why a pending scan or mismatched digest cannot satisfy an evidence requirement.
:::

:::predict A scanned container digest has no critical findings, but provenance names an unexpected source repository and a build identity with production IAM administration. Is the clean scan enough to approve promotion?
No. A vulnerability scan addresses supported known package findings, not source authenticity or build authority. The source mismatch and excessive build permissions are independent reasons to hold promotion. Verify the source revision and build provenance, narrow the build identity, then have the controlled signer attest the reviewed digest. The alternative explanation that the scanner found no issue does not resolve who built the image.
:::

## Summary

- A mutable tag can point to different content; a digest binds evidence to an image.
- Artifact Analysis findings, provenance, and attestations answer separate questions.
- Provenance supports traceability but does not itself approve a deployment.
- Binary Authorization evaluates configured policy when a governed workload is deployed.
- Separate build, signer, deployment, and policy administration permissions.
- Treat missing, pending, or mismatched evidence as a failed release condition.
