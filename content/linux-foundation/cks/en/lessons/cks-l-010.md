---
id: cks-l-010
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.5
lang: en
title: Verify Kubernetes release signatures before deployment
summary: Validate a Kubernetes binary with its signature and certificate, enforce the expected release identity,
  and retain provenance evidence for a controlled deployment.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/administer-cluster/verify-signed-artifacts/
  title: Verify Signed Kubernetes Artifacts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Kubernetes release process signs all binary artifacts
  - cosign verify-blob
- url: https://kubernetes.io/releases/download/
  title: Download Kubernetes (Kubernetes)
  checked: '2026-12-17'
  expect:
  - download Kubernetes components (and their checksums)
  - Download Kubernetes component binaries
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
A regional health network is adding a new control-plane maintenance host. The security change board requires evidence that each Kubernetes executable came from the project release process, not merely that the file arrived without corruption. An engineer has downloaded a binary, a `.sig` file, and a certificate, but the runbook does not define the identity constraints or the response to a verification failure. You need to make verification reproducible before the binary is installed or copied to other administrators.
:::

## What you need to know

### Integrity and publisher identity answer different questions

A digest comparison checks whether file bytes match a reference digest. A digital signature check validates a cryptographic relationship among the file, signature, and signing identity. The deployment decision should constrain the signer identity and the identity provider issuer that the project documents. A signature that is mathematically valid but belongs to an unexpected identity is not sufficient for this release. The verification command therefore includes explicit certificate identity and OIDC issuer values. Those constraints make the expected release workflow part of the decision.

Kubernetes documents keyless signing for its binary artifacts. The release procedure supplies a binary together with its signature and certificate, then verifies the blob with `cosign`. Keyless verification does not mean that identity checks are optional. The verifier validates the signing certificate and signature under the named identity and issuer conditions. Use the exact values from the current official instructions, and review them when the release process changes. Do not substitute an identity copied from an unrelated project or from an old local script without checking the current documentation.

The verification tool itself is part of the trusted process. Kubernetes documentation lists required tools and a minimum Cosign version. Use an approved installation method for the verification utility and keep its version in the maintenance record. A compromised verifier could report a false result. The host doing verification should have controlled administrative access, a trustworthy clock and network path, and a known configuration. These are operational controls around the cryptographic check, not properties supplied by the binary signature.

### Signature, checksum, and provenance

A signature attests that a signer possessing the relevant signing identity signed the exact artifact bytes. A checksum is a comparison value and does not by itself identify a publisher. Signed provenance adds information about how an artifact was built, including a digest and source or builder details where supported. The Kubernetes documentation distinguishes artifact signature verification from provenance verification and identifies provenance availability by release range. Do not assume every release has every attestation type. Check the release-specific documentation and files before making a claim in a ticket.

The safe sequence is to select and pin the release and platform, retrieve the artifact and its associated verification material, verify the signature against the expected identity, and confirm the artifact is the one named by the approved change. If provenance is available and required, validate it separately and inspect its resolved dependencies. A successful signature does not automatically mean a reviewer has approved the version or that it matches a node's architecture. A successful provenance verification does not replace checking the exact file that will be installed.

### Failure handling and evidence

Verification must fail closed. A missing certificate, wrong identity, issuer mismatch, invalid signature, or unavailable verification material means the binary is not cleared for deployment. Do not override the failure because a checksum matches or because the executable reports a plausible version. Preserve command output, source URLs, release version, architecture, tool version, and operator identity in the change record. Retrieve the artifact and associated materials again through the documented source if a transient download problem is suspected, then repeat from a clean staging location.

| Evidence | What it supports | What it does not establish alone |
|---|---|---|
| Published checksum | Local file bytes match a stated digest | Who produced the digest |
| Signature plus identity constraints | Artifact was signed under the expected release identity | That the selected version is approved for this host |
| Signed provenance | Release process attests to build information and artifact digest | That the local file was installed without later replacement |
| Client version output | The command reports a particular build version | Authenticity or integrity of that executable |

## How it works in practice

Start with a change-approved version and architecture. The Kubernetes signed-artifact page provides an example for `kubectl` at version `v1.37.0`. Use an isolated staging directory and retrieve the binary, signature, and certificate from the same version and platform path. The example below follows the documented flow. Keep downloaded verification material together with the artifact until the result has been recorded.

```sh
VERSION=v1.37.0
URL="https://dl.k8s.io/release/${VERSION}/bin/linux/amd64"
BINARY=kubectl

for FILE in "$BINARY" "$BINARY.sig" "$BINARY.cert"; do
  curl -sSfL --retry 3 --retry-delay 3 "${URL}/${FILE}" -o "$FILE"
done

cosign verify-blob "$BINARY" \
  --signature "${BINARY}.sig" \
  --certificate "${BINARY}.cert" \
  --certificate-identity krel-staging@k8s-releng-prod.iam.gserviceaccount.com \
  --certificate-oidc-issuer https://accounts.google.com
```

A successful `cosign verify-blob` exit status means the blob's signature verifies under the specified identity and issuer constraints. Capture the full output and exit status in the ticket. If the command fails, stop. Do not use the binary, move it into `/usr/local/bin`, or distribute it while investigating. Check that the release path, filename, and architecture are correct. A network error may justify a clean retry. An identity or signature error requires a security review, not a bypass.

Next confirm the downloaded file matches the approved change. Record the exact version and architecture, and check the client-reported version. If policy requires a checksum too, run the checksum procedure from the previous lesson. The checks complement each other: signature verification adds publisher identity, while the digest offers a straightforward integrity comparison and can assist with file transfer checks. Do not interpret one check as a replacement for every other required gate.

For a release with a signed provenance bundle, retrieve the documented `provenance.json` and the selected binary, then verify the attestation with the release identity and issuer. The Kubernetes documentation shows this procedure for releases where provenance is published. A successful command verifies the attestation and checks that its statement includes the digest of the artifact. Review the resolved dependencies if the ticket requires source commit traceability. Keep this step separate from the signature check in the evidence record because they make different claims.

Before copying a verified file to a target host, control the handoff. Restrict write access to the staged artifact, calculate a local digest for transfer comparison if the organization uses one, and verify that the target host receives the same bytes. If the file is re-downloaded on each node, repeat the signature check on each copy. If one verified file is distributed, compare the destination digest with the verified staging digest before installation. The validation evidence describes particular bytes at a particular point in time. Replacing the file invalidates the association between that evidence and the executable.

:::warning Common pitfalls
- **Verifying a signature without constraining identity.** Use the documented certificate identity and issuer so the result is tied to the expected release process.
- **Using materials from different versions.** Retrieve the binary, signature, and certificate from the same pinned release and architecture path.
- **Treating a valid signature as deployment approval.** Confirm the version and target host against the reviewed change record.
- **Ignoring tool requirements.** Use a supported Cosign version and a controlled verification host.
- **Assuming provenance is published for every release.** Confirm availability for the selected release and state only what the verified attestation supports.
- **Continuing after any verification error.** Stop installation, investigate the source of failure, and repeat only through a clean documented path.
:::

:::exam-lens Exam focus
- Explain how signature validation differs from a checksum comparison.
- Identify why signer identity and OIDC issuer constraints belong in verification.
- Select matching artifact, signature, certificate, version, and architecture.
- Treat a failed signature or identity check as a deployment blocker.
- Distinguish artifact signature evidence from build provenance and runtime version output.
:::

## Case evidence and resolution

Signature review adds a signer identity check to the artifact intake record. The release ticket should capture the pinned version, platform, binary name, signature and certificate sources, verifier version, expected certificate identity, issuer, and complete result. A mathematically valid signature from an unexpected identity is not acceptable evidence for this deployment. A network timeout differs from an identity mismatch: retry a transient retrieval problem from a clean staging location, but send an identity or signature failure to security review. Do not install the candidate while waiting. After verification, ensure the exact verified file is the one transferred to the target host. Compare its digest across the handoff or repeat the signature check at the destination. This closes the gap between a trustworthy staging result and the executable actually placed in the privileged search path.

:::predict Cosign reports a valid signature, but the certificate identity does not match the Kubernetes release identity specified in the runbook. What is the deployment decision?
Block installation and distribution. Preserve the verification output, confirm the pinned release materials and runbook identity with the authoritative Kubernetes instructions, and escalate the unexpected signer. A valid signature alone does not meet the identity constraint.
:::

## Summary

- Kubernetes release binaries can be verified with the project's documented Cosign workflow.
- Verification must name the expected signing identity and OIDC issuer.
- Retrieve the binary and its signature materials from the same pinned release path.
- A valid signature supports publisher and integrity claims, but does not approve the deployment version.
- Provenance is a separate attestation and must be checked when it is available and required.
- Stop on verification failure, preserve evidence, and install only the exact bytes that passed validation.
