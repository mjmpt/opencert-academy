---
exam: google-cloud-devops-pro
id: gcd-l-021
title: Secure Cloud Build Pipelines and Deployment Evidence
lang: en
level: Professional
objective_ids:
- gcd-2.4
summary: Secure Cloud Build pipelines with narrow identities, image analysis, provenance, attestations, and deploy-time
  enforcement.
audience: Cloud engineers and SREs preparing for the Professional Cloud DevOps Engineer exam.
goal: Secure Cloud Build pipelines with narrow identities, image analysis, provenance, attestations, and deploy-time
  enforcement.
topics:
- gcd-2.4
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/build/docs/shared-responsibility
  title: Cloud Build shared responsibility
  checked: '2026-12-13'
  expect:
  - you, the customer, are responsible for security in how Cloud Build is used
  - principle of least privilege
- url: https://docs.cloud.google.com/artifact-analysis/docs/container-scanning-overview
  title: Artifact Analysis container scanning overview
  checked: '2026-12-13'
  expect:
  - Artifact Analysis supports vulnerability and malicious package scanning
  - image vulnerabilities and image metadata
- url: https://docs.cloud.google.com/binary-authorization/docs/overview
  title: Binary Authorization overview
  checked: '2026-12-13'
  expect:
  - deploy-time enforcer
  - attestation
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
A regional retailer runs a checkout API on Cloud Run. A release candidate passed unit tests, but the security team found that the build identity can modify production IAM and the release process deploys a mutable image tag. The platform group needs a pipeline that limits build authority, evaluates image findings, and makes production verify evidence for the exact artifact that passed review.
:::

## What you need to know

### Treat the pipeline as a production identity
A build is an automated principal. Anyone who can change a build definition, trigger, source connection, or substitution can influence what that principal executes. Grant the build service account only the permissions needed for its stages. Separate build, release, and runtime identities when their responsibilities differ. A build account that can write images should not automatically be able to change a production service or grant IAM roles.

Cloud Build can run with a user-managed service account. Google warns that the default Cloud Build service account might have unnecessarily broad access. A user-managed account makes the permission set explicit, but the caller and Cloud Build service agent also need the documented ability to use that account. Build configuration is therefore part of the trust boundary. Protect changes to triggers and build files with review, and do not expose secrets to untrusted pull-request builds.

Least privilege applies to each environment. A development build can publish to a development repository. A promotion identity can read a reviewed digest and deploy to a staging target. Production deployment should be granted only to the release mechanism and approved operators. Keep permissions at the narrowest practical project or resource scope. Avoid broad project roles merely to make a failing step pass. Diagnose the missing permission and grant the smallest role or custom permission set that satisfies it.

### Scan results are evidence, not a complete guarantee
Artifact Analysis can scan container images stored in Artifact Registry. Automatic scanning runs when images are pushed and continues updating vulnerability information. The scan can identify supported operating-system and language packages. It does not prove that the application is safe, that every dependency is detected, or that a vulnerability is exploitable in your workload. Configure a policy that defines which findings block promotion, who can approve an exception, and how the exception expires.

Scanning attaches information to an image identity. A tag such as `release-candidate` can be moved to another image, so approval should follow the digest. A useful pipeline sequence is: build, test, push, wait for required analysis, evaluate policy, attest the digest, then deploy that digest. If analysis is still pending, fail closed or hold promotion rather than treating missing data as a clean result. Record the scanner outcome with build provenance and the source revision.

### Provenance and attestations answer different questions
Build provenance records verifiable information about how an artifact was produced. It can include artifact digests, input sources, build arguments, and duration. Provenance helps an operator compare the deployed artifact with its source and build process. It is not automatically equivalent to a security approval.

An attestation is signed evidence about a specific image digest. It can assert that a required action, such as a scan or test, occurred. Binary Authorization checks required attestations at deployment time through configured attestors and policy rules. This shifts enforcement to the deployment boundary: a manually invoked deploy command cannot bypass the policy merely by using a familiar tag. The policy must be configured for the target platform and project, and the signer must be protected. If an attacker can both alter the build and sign arbitrary images, the attestation provides little independent assurance.

Separate identities and controls for producing and verifying evidence. A tightly scoped signer creates an attestation only after policy evaluation succeeds. Deployment policy requires it for the target environment. A changed digest needs new evidence.

### Use staged controls
A practical control set combines source review, dependency and image checks, provenance, IAM boundaries, and deployment enforcement. Vulnerability scanning detects known package issues. Provenance supports traceability. Attestation records a decision. Binary Authorization enforces a rule at deployment. None replaces the others. Roll out enforcement first in a nonproduction project or an appropriate dry-run mode, observe legitimate exceptions, and then require attestations for production. Document emergency access and audit it.

| Control | Main question answered | Limitation to remember |
|---|---|---|
| Artifact Analysis scan | Which supported known vulnerabilities were found? | A scan does not certify application behavior or absence of all risk. |
| Build provenance | Which source and build details produced this digest? | Provenance alone does not state that policy passed. |
| Attestation | Was a required process affirmed for this digest? | Trust depends on the signer and the evidence process. |
| Binary Authorization | Does this image meet deployment policy now? | It enforces configured policy; it does not repair an image. |
| IAM separation | Which principal can build, sign, or deploy? | A broad or compromised identity can undermine other controls. |

## How it works in practice
The retailer creates a dedicated build account with only logging and Artifact Registry write access to the nonproduction repository. A separate deploy account can deploy to the staging service and production service, but only the release controller can impersonate it. Security administrators own the attestor key and policy. The build trigger is restricted to protected branches, and modifications to its configuration require review.

The pipeline publishes an immutable digest and waits for its scan data. Its policy check rejects a digest with disallowed findings and emits a review record containing the digest, source commit, scan timestamp, and exception ticket if one exists. After checks succeed, the trusted signing step creates an attestation for that digest. Binary Authorization requires the attestation for production. The release controller deploys by digest, not by a tag that could later move.

An operator investigating a rejected release first confirms that the image digest in the finding matches the candidate. They inspect package name, severity, fixed version information, and whether the package is present in the final image. If a fix exists, the team rebuilds from corrected source and repeats the whole process. If there is a documented exception, the authorized reviewer records scope, reason, expiration, and compensating control; they do not manually label the image clean. Any rebuilt digest needs fresh scan evidence and a new attestation.

A minimal Cloud Build configuration can select the user-managed account explicitly. Replace the illustrative project and account values with resources provisioned for the environment:

```yaml
steps:
- name: 'gcr.io/cloud-builders/docker'
  args: ['build', '-t', 'us-central1-docker.pkg.dev/PROJECT/apps/checkout:$COMMIT_SHA', '.']
serviceAccount: 'projects/PROJECT/serviceAccounts/checkout-build@PROJECT.iam.gserviceaccount.com'
```

This fragment only identifies the build identity and image label. It does not implement scanning, signing, or deployment policy. The pipeline must separately use the documented product integrations and grant required roles. In particular, do not put a private key in the build file or source repository. Protect trigger configuration and use Secret Manager or an appropriate managed signing integration for secret material.

Test both deployment paths: an authorized digest deploys, and an image without required evidence is denied. Audit policy changes, signer access, and deployment decisions.

:::warning Common pitfalls
- **Trusting a mutable tag.** Resolve and approve the digest, then deploy that same digest.
- **Treating a completed scan as a pass.** Evaluate results against a written policy; pending or unavailable results are not clean results.
- **Giving the build identity production administration.** Separate build and deploy authority and grant only needed permissions.
- **Assuming provenance is an approval.** Add a policy decision and a trusted attestation when deployment must require approval evidence.
- **Letting the signer share unrestricted build authority.** Protect signing and restrict who can request signatures.
- **Skipping negative tests.** Verify that missing or invalid attestations block the production deployment path.
:::

:::exam-lens Exam focus
- Choose a dedicated user-managed build identity when default permissions are too broad.
- Distinguish vulnerability findings, provenance, attestations, and deployment enforcement.
- Explain why image digests bind scan and approval evidence to an immutable artifact.
- Select least-privilege IAM boundaries across build, signing, and deployment stages.
- Evaluate what a scan can and cannot establish about an artifact.
:::

:::predict A checkout release has digest sha256:7ac9 in the scan record, but the production revision resolves the mutable tag to sha256:91bd. The build log shows source revision 4f2c and successful tests. Is the production image covered by the scan and test evidence?
No. The digest mismatch means the deployed bytes differ from the reviewed artifact, regardless of the shared tag. Hold or roll back deployment, resolve the immutable digest, and require provenance plus the required attestation for that digest. The competing explanation is that the tag merely moved after a safe promotion; that still breaks the evidence chain. A successful build log describes the earlier digest, not the current one.
:::

## Summary

- Treat build definitions, triggers, and service accounts as security-sensitive production components.
- Use Artifact Analysis findings as inputs to a defined promotion policy.
- Use provenance for build traceability and attestations for signed process evidence.
- Require Binary Authorization policy at deployment when only verified images may run.
- Keep signing and deployment authority separate from ordinary build permissions.
- Test denied as well as approved deployment paths before enforcing a production control.
