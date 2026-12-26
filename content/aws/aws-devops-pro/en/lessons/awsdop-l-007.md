---
id: awsdop-l-007
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-3
lang: en
title: Create and govern release artifacts
summary: Build once, record provenance, control access, and retain deployable outputs for recovery.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'DOP-C02 Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Build and manage artifacts
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
  title: Retaining multiple versions of objects with S3 Versioning
  checked: '2026-12-13'
  expect:
  - preserve, retrieve, and restore every version
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/tutorials-simple-s3.html
  title: 'Tutorial: Create a simple pipeline (S3 bucket)'
  checked: '2026-12-13'
  expect:
  - an S3 artifact bucket provided by the customer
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
A regional health analytics company publishes a signed command-line collector used by its EC2 fleet. A recent pipeline rebuild produced a different package from the one approved in review, and an operator could not determine which copy reached production. The release team needs a traceable artifact path, bounded access, and a retention policy that supports rollback without treating an object store as a build system.
:::

## What you need to know

### An artifact is a release input

A build artifact is an output intended for a later stage or system. It may be a compiled binary, a deployment bundle, a container image, a Lambda package, or a machine image. Source code is not automatically a deployable artifact: a later build can use a changed compiler, dependency, base image, or generated file. Build once for a release candidate, identify the output immutably, and promote that same output through test and production stages. Rebuilding separately in production weakens the link between review, test evidence, and deployed bits.

The DOP-C02 task statement calls out artifact use cases, secure management, generation methods, and lifecycle considerations. Its examples include CodeArtifact, S3, ECR, CodeBuild, Lambda, and EC2 Image Builder. These are examples rather than interchangeable stores. CodeArtifact is suited to package formats and package repositories. ECR stores container images. S3 can hold generic build bundles and pipeline artifacts. Image Builder automates creation and maintenance of machine images. Choose based on artifact type, consumer, access model, and retention needs.

### Identity, integrity, and access

Give build and deployment roles only the repository actions they need. A build role may write a new artifact; a deployment role may read the selected artifact; an ordinary runtime role usually should not publish release packages. Separate accounts or repositories when trust boundaries require it. Encrypt data at rest and in transit using the organization's approved controls. Keep signing keys and credentials outside the artifact itself. A checksum can detect accidental change when compared with a trusted recorded value, but a checksum stored beside an attacker-replaceable file does not establish trusted provenance.

Use a release manifest to bind a human-readable release to immutable identifiers: source commit, build run, artifact digest or object version, dependency lock information, and test results. Treat the manifest as controlled release metadata. Avoid relying on mutable names such as `latest` for a promotion decision. Tags can help operators find images, but a tag may move. Pin deployment input to a digest or version identifier and retain the evidence that maps it to the approved source revision.

### S3 versioning and lifecycle

S3 Versioning preserves multiple variants of an object in one bucket. When versioning is enabled, an overwrite creates a new version and a delete generally creates a delete marker. Versioning is disabled by default. It is a recovery feature, not a complete backup, approval, or immutability policy. A principal with sufficient permissions can change bucket configuration or remove versions. Each stored version is a complete object, so retention has storage consequences. Use lifecycle rules to manage noncurrent versions deliberately, and confirm those rules match rollback and audit requirements before applying them.

CodePipeline uses a customer-provided artifact bucket distinct from an S3 source bucket in its tutorial. The artifact bucket should be owned by an account the pipeline trusts. Pipeline source resources normally need to be in the pipeline Region, while cross-Region actions have their own Region requirements. Do not mix source retention with pipeline artifact retention without documenting which system owns each object. Restrict bucket policy and role permissions, block unintended public access, and review cross-account access explicitly.

### Lifecycle decisions

A useful lifecycle distinguishes candidate, approved, deployed, and expired artifacts. Define how long each is retained, whether legal or audit rules require longer retention, who can delete versions, and how emergency rollback selects a known-good release. Expiring old versions too early can erase the rollback path; retaining everything forever increases cost and may preserve vulnerable software longer than intended. Keep provenance metadata accessible for as long as the corresponding artifact is retained. Validate lifecycle configuration against a test prefix or nonproduction repository before applying it to release data.

| Need | Suitable pattern | Review point |
|---|---|---|
| Language or package dependencies | CodeArtifact repository | Upstream policy and package provenance |
| Container image distribution | ECR repository, deploy by digest | Image scan and tag mutability policy |
| Generic bundle or pipeline handoff | Private S3 bucket with versioning | Bucket ownership, lifecycle, IAM |
| Standardized EC2 image | EC2 Image Builder pipeline | Base image, components, distribution accounts |
| Function deployment package | Versioned build output and published Lambda version | Alias target and artifact identity |

## How it works in practice

The analytics team builds a zip bundle in CodeBuild and transfers it to a private, versioning-enabled S3 release bucket. The pipeline records the S3 object version and a SHA-256 digest in its release manifest. Production deployment consumes that exact version, rather than downloading a mutable `current.zip` key. The bucket policy allows the build role to write under the candidate prefix and the deployment role to read approved releases. A release approval changes metadata in the controlled release process; it does not grant the runtime fleet write access.

A reviewer checks that the package corresponds to the reviewed commit, that tests completed against the same package, and that no later build substituted a new artifact. The deployment role's trust policy is limited to the expected pipeline identity. The team tests restoration by selecting a retained version in a nonproduction environment. It also checks that noncurrent-version lifecycle expiration exceeds the rollback window and audit requirement. Versioning alone does not stop a privileged deletion, so the security owner separately reviews who can alter lifecycle, bucket policy, and object versions.

For a container variant, the build publishes an image to ECR and records the image digest. The release manifest retains the source revision, build identity, scan outcome, and digest. A deployment references the digest. The team may add a readable tag for navigation, but a tag is not the deployment identity. If the image must be distributed across accounts, repository policies and destination permissions must allow the intended pull path without making the repository public.

A practical release record might contain fields like these:

```text
release: collector-2026.12.13.2
source_commit: 8f12c9a...
build_run: codebuild/project:run-id
artifact: s3://private-release-bucket/approved/collector.zip
object_version: 3HL4k...
sha256: 98d4... (full digest stored by release system)
test_evidence: pipeline execution 71...
```

The values above are illustrative. Do not copy fake identifiers into a real change. Ensure the object version and digest are taken from the completed build, then verify the consumer can read that exact object. If a copy operation changes metadata or encryption settings, validate the resulting object separately. A failed transfer should stop promotion rather than fall back silently to a similarly named prior package.

When a release is withdrawn, stop new deployments, identify fleets running its immutable identifier, and select a known-good retained artifact. Preserve the incident record and avoid deleting the suspect output until investigation and retention rules permit it. If the package contains a security defect, blocking its future use and preserving evidence are separate tasks. Updating a mutable tag alone may not affect already-running workloads or deployments pinned to a digest.

:::predict Evidence: A deployment ticket names a release tag, but the artifact store has a newer object version under that same key. Which record should the approver use to identify the tested package?
Use the recorded immutable artifact identity and build provenance, including the object version or digest where available. Confirm that the retained package is the one validated by the pipeline.
:::

```oca-lab
{
  "id": "awsdop-007-branch",
  "type": "branch",
  "title": "Choose the next release control",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A release record names an artifact key, but the bucket has multiple object versions. What should the approver verify?",
      "choices": [
        {
          "label": "Use the latest object version without checking build evidence.",
          "verdict": "avoid",
          "outcome": "The selected package may not be the tested output.",
          "explain": "Newest does not establish provenance."
        },
        {
          "label": "Match the recorded object version or digest to the tested build.",
          "verdict": "best",
          "outcome": "The approved artifact is identified precisely.",
          "explain": "A key alone can refer to changing content.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The tested artifact is identified, but its retention expires before the rollback window ends. What should the owner change?",
      "choices": [
        {
          "label": "Adjust retention and verify the artifact remains available through the rollback period.",
          "verdict": "best",
          "outcome": "Recovery can use the tested package when needed.",
          "explain": "Retention must cover operational support needs."
        },
        {
          "label": "Keep the expiry and plan to rebuild the old revision later.",
          "verdict": "avoid",
          "outcome": "The rebuilt output may not be the same artifact.",
          "explain": "Preserve the exact tested output when rollback depends on it."
        }
      ]
    }
  }
}
```

### A release artifact record

A build produces a deployment bundle from commit `c41a772`. The pipeline stores the bundle in its artifact bucket and records its build identifier and object version with the test result. Staging and production actions consume that same object. The artifact bucket has versioning enabled, and access is limited to the pipeline and authorized deployment roles. Before cleanup, the owner checks the retention window against the rollback policy and confirms the release object remains available. If an operator needs to restore a prior release, the record identifies the exact object version rather than asking them to infer it from a mutable filename. This chain makes the artifact usable as deployment input and evidence of what was tested. Separate environment configuration can vary, but the package identity remains stable across promotion.

:::warning Common pitfalls
- **Rebuilding for production.** Promote the tested output and preserve its build identity.
- **Treating a checksum as a signature.** Protect the expected digest and establish who produced it.
- **Assuming versioning makes data immutable.** Review deletion permissions and retention controls.
- **Using `latest` as release evidence.** Deploy an immutable version or digest.
- **Giving runtime identities repository write access.** Separate publisher and consumer roles.
- **Expiring noncurrent versions before the rollback window ends.** Test lifecycle rules against recovery requirements.
:::

:::exam-lens Exam focus
- Match artifact type to a repository or build service suited to its consumers.
- Explain how pipeline artifacts differ from source inputs and why bucket ownership matters.
- Select identity permissions that separate artifact publication from consumption.
- Recognize that versioning aids recovery but does not itself enforce trusted provenance or permanent retention.
- Connect lifecycle policy to rollback, audit, and storage requirements.
:::

## Summary

- Build once and promote the same output through each environment.
- Record immutable artifact identity and provenance with the approval evidence.
- Use CodeArtifact, S3, ECR, or Image Builder according to artifact type and workflow.
- Restrict publishers and consumers with separate least-privilege identities.
- S3 Versioning preserves object variants, while lifecycle and permissions control retention.
- Test rollback using the exact retained version or image digest.
