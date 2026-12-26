---
id: ghactions-l-040
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-8
lang: en
title: Verify artifact provenance before deployment
summary: Create an artifact attestation and require a verifiable identity before accepting a release artifact.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds
  title: Using artifact attestations to establish provenance for builds (GitHub)
  checked: '2026-12-13'
  expect:
  - "Artifact attestations enable you to increase the supply chain security of your builds by establishing where and how your software was built"
  - gh attestation verify
- url: https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds#generating-artifact-attestations-for-binaries
  title: Generating artifact attestations for binaries (GitHub)
  checked: '2026-12-13'
  expect:
  - "uses: actions/attest@v4"
  - 'id-token: write'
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
A software supplier delivers a command-line utility to a regional bank for installation on controlled servers. A checksum confirms that the downloaded file matches the supplier’s published digest, but the bank cannot tell which repository workflow produced it. The release team wants a verifiable link between the artifact, its source repository, and the build process before deployment approval.
:::

## What you need to know

### Integrity and provenance answer different questions

A digest such as SHA-256 can detect whether bytes changed relative to a trusted digest. It does not identify who built those bytes or which source revision was used. If an attacker replaces both the artifact and the digest on the same untrusted channel, comparing the two does not establish trust. Artifact provenance addresses a different question: what workflow identity and source context are associated with this artifact?

GitHub artifact attestations provide signed claims about build provenance or artifact properties. The workflow can generate an attestation for a binary, container image, or supported artifact. A verifier checks the attestation and can constrain the expected repository or other identity attributes. This turns provenance into evidence that a deployment policy can evaluate. It still does not prove that the source code is correct, the dependencies are safe, or the build was free of malicious changes. Those questions require source review, dependency controls, and protected release procedures.

### Workflow permissions and subject

Attestation generation requires the workflow to obtain an identity token and to write the attestation. Grant only the permissions needed by the job, commonly `id-token: write` and `attestations: write` for the relevant workflow. These permissions are not a reason to grant broad repository write access. Set permissions at the smallest practical scope and use a separate job or workflow where that makes the boundary clearer.

The attestation must describe the artifact that will actually be distributed. A common error is attesting one file and later rebuilding or repackaging a different file for release. Build once, identify the resulting artifact path, create the attestation for that subject, and publish those same bytes. If a package manager or release process transforms the file, attest the final distributable or document and verify the relationship between the source artifact and package.

Build provenance includes identity and build context. Verification should check more than the signature’s mathematical validity. Constrain the repository, workflow, and event or source revision expected by the deployment. A valid attestation from an unrelated public repository is still unrelated to the bank’s approved release. The verifier’s policy should state which identities are acceptable and fail closed when required evidence is absent.

### Verification and decision-making

The GitHub CLI provides `gh attestation verify` to verify an artifact against attestations. A command can name the artifact and expected repository. The command’s successful result must be interpreted using the verification options and output for the installed CLI version. Incorporate verification into a protected deployment job, before credentials or production access are made available. A manual check performed after deployment does not prevent untrusted bytes from reaching the environment.

An attestation is one link in a chain of evidence. A sound release path protects the source branch, reviews workflow changes, limits who can approve an environment, pins external actions, and restricts deployment credentials. The provenance statement can then help the recipient confirm that the candidate came from the expected automated process. If the workflow identity unexpectedly changes, treat that as a release policy violation even when the binary hash is known.

An attestation is useful only when the release process creates it for the intended subject and a deployment process verifies it. Identify the exact binary or image produced by the build and pass that subject to the attestation step. Grant the job only the permissions needed to publish provenance, including the identity token permission where required. Keep build and deployment jobs distinct when that separation helps constrain access. During verification, check that the attested subject is the artifact being deployed, that the signer identity matches the expected repository and workflow, and that the provenance policy accepts the source revision. A valid signature alone does not establish that the source was trustworthy or that the artifact passed all required checks. Set the deployment gate to fail closed when verification cannot retrieve or validate the statement. Document how operators investigate a missing attestation, a subject mismatch, or an unexpected signer without manually substituting a different artifact.

## How it works in practice

A team builds the binary in a release workflow, grants the attestation job only required permissions, and uploads the file as a workflow artifact or release asset. The relevant step can be structured like this, with the action version set to a reviewed full commit SHA:

```yaml
permissions:
  contents: read
  id-token: write
  attestations: write

steps:
  - name: Build release binary
    run: go build -o dist/agent ./cmd/agent
  - name: Attest build provenance
    uses: actions/attest-build-provenance@<reviewed-full-commit-sha>
    with:
      subject-path: dist/agent
```

The angle-bracket value is explanatory. Replace it with a reviewed full commit SHA that satisfies repository policy. The build job should not expose long-lived signing keys. The attestation action uses the workflow’s supported identity mechanism, and the workflow permissions must permit its operation. Keep build and attestation logs with the release record.

A deployment gate retrieves the exact candidate file, then verifies it against the expected repository:

```sh
gh attestation verify dist/agent -R acme/platform-agent
```

The example assumes the organization and repository are `acme/platform-agent`; adjust it to the real source. The gate must stop when verification fails or when required identity fields do not match. Avoid writing a custom parser that treats any nonempty verifier output as success. Use the CLI exit status and documented verification constraints, and record the artifact digest, source revision, workflow run, and verification result in the deployment record.

For a failed check, preserve the artifact and verifier output for investigation. Determine whether the file was changed, the attestation is missing, the identity constraint is wrong, or the artifact was downloaded from a different run. Do not waive the gate solely because a checksum matches. If a legitimate release was built by a new workflow, update the deployment identity policy through code review and rerun verification against that artifact.

| Evidence | Primary question answered | Limitation |
|---|---|---|
| Cryptographic digest | Are these bytes unchanged from the digest source? | Does not establish who built them |
| Artifact attestation | What signed provenance or claims accompany the artifact? | Does not prove source quality or benign behavior |
| Protected deployment approval | Who authorized a deployment to proceed? | Does not independently verify artifact origin |
| Source review and dependency checks | Was the build input reviewed and assessed? | Cannot guarantee absence of every defect |

### Worked diagnostic: verify the exact bytes that will be deployed

A checksum and an attestation answer different questions. The digest can show whether the candidate bytes match a trusted digest, while the attestation provides signed provenance claims about the artifact and build context. Neither alone proves that the source is correct or safe. In the bank scenario, identify the exact file produced by the release workflow and verify that the deployment gate checks that same subject and the expected repository identity.

If verification reports a subject mismatch, stop before deployment and determine whether the candidate was transformed, repackaged, or downloaded from another run. Do not waive the gate because a checksum matches. Record the artifact digest, source revision, workflow run, and verifier result so the release can be traced. If a legitimate workflow identity changed, update the accepted identity through reviewed policy and verify the actual candidate again.

:::predict Evidence: the bank downloads dist/agent from a release run, but gh attestation verify reports that the attested subject is a different file from another run. The downloaded file's checksum matches a digest in the release notes. Should deployment proceed?
No. The digest match does not establish that the artifact came from the expected build, and the attestation subject does not match the candidate. Keep the deployment gate closed, identify the exact artifact and run, and verify an attestation for the bytes and repository identity that will actually be deployed.
:::

:::warning Common pitfalls
- **Treating a checksum as proof of origin.** Validate provenance identity in addition to byte integrity.
- **Attesting a pre-package file but deploying a later rebuild.** Attest the actual distributable or verify each transformation.
- **Granting broad token permissions to make attestation work.** Scope token permissions to the needs of the attestation job.
- **Accepting any valid signature.** Constrain verification to the expected repository and build identity.
- **Checking provenance after deployment.** Place verification in the deployment gate before production credentials are exposed.
- **Assuming provenance guarantees safe code.** Continue source review, dependency assessment, and workflow protection.
:::

:::exam-lens Exam focus
- Distinguish artifact integrity checks from signed build provenance.
- Identify the permissions needed by an attestation workflow and keep them scoped.
- Select a verification gate that checks the expected repository identity.
- Explain why the exact artifact being deployed must be the attested subject.
:::

## Summary

- A checksum detects byte changes relative to a trusted digest but does not identify a builder.
- Attestations associate artifacts with signed provenance claims.
- Verification should constrain the expected source and workflow identity.
- Generate and verify evidence for the exact artifact that will be deployed.
- Provenance complements source, dependency, and workflow security controls.
