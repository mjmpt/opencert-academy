---
id: awsdop-l-009
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-3
lang: en
title: Protect container releases in Amazon ECR
summary: Preview lifecycle expiration, preserve immutable rollback tags, and prove cross-Region image availability.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/LifecyclePolicies.html
  title: Automate the cleanup of images by using lifecycle policies in Amazon ECR
  checked: '2026-12-13'
  expect:
  - use the lifecycle policy preview to confirm which images the lifecycle policy expires
  - action is captured as an event in AWS CloudTrail
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
  title: Preventing image tags from being overwritten in Amazon ECR
  checked: '2026-12-13'
  expect:
  - ImageTagAlreadyExistsException
  - prevent image tags from being overwritten
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/replication.html
  title: Private image replication in Amazon ECR
  checked: '2026-12-13'
  expect:
  - majority of images replicate in less than 30 minutes
  - Repository settings aren't replicated by default
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-info.html
  title: Viewing image details in Amazon ECR
  checked: '2026-12-13'
  expect:
  - replication status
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
The release team at a regional payments company has a change window for its transaction API. The service runs from a container image in Amazon ECR. The team pushes a candidate every weekday, uses a human-readable release tag in its deployment manifest, and replicates production images to a recovery Region. During an earlier incident, an engineer pushed a rebuilt image over the same release tag. The digest changed, so the rollback procedure no longer identified the image that had passed approval. Separately, a cleanup rule expired an older image that the recovery team still expected to use.

The operations manager asks for evidence before approving the next release: which images a cleanup policy would remove, whether approved tags can be replaced, and whether the known-good image is present in the recovery Region. The team needs to treat image retention as part of release safety. A repository existing in two Regions is not enough evidence, and a tag that looks stable is not necessarily immutable.
:::

## What you need to know

### Lifecycle rules need a preview

An Amazon ECR lifecycle policy contains rules that select images according to criteria such as tag status, tag pattern, image count, or age. A rule can expire or archive images. The policy is evaluated against images in one repository in one Region. ECR applies the resulting action within 24 hours, so policy activation should not be treated as an instantaneous cleanup command.

Use the lifecycle policy preview before applying or changing a rule. The preview shows which images match and the action the policy would take. Review the image digests, tags, and push times, then compare them with release records and rollback requirements. A rule that keeps the newest images by count may still remove an older image that is the only one approved for a critical version. The preview is evidence about the policy evaluation at that time, not a permanent reservation of the images. Review it again after changing rules or tagging practices.

Rule priority and image selection matter when policies contain multiple rules. Read the policy behavior and preview the complete policy rather than reasoning about one rule in isolation. Keep an auditable record of the policy revision and the preview results associated with a production change. ECR lifecycle actions are recorded in AWS CloudTrail, which can help reconstruct what happened after an expiration or archive event. CloudTrail evidence explains an action; it does not restore an expired image.

### Immutable release identity

An image digest identifies image content. A tag is a human-readable pointer to an image manifest. Mutable tags such as `latest`, `staging`, or `release-2026-12` can move when another push assigns the same tag. That may be useful for workflows that intentionally track a moving target, including some pull-through-cache uses, but it is a poor sole identifier for an approved rollback artifact.

With tag immutability enabled, ECR rejects a push that attempts to reuse an existing tag and returns `ImageTagAlreadyExistsException`. This protects a release tag from accidental or unauthorized replacement. Current ECR settings also support exclusion filters in selected mutability modes. That allows a repository to keep release-like names immutable while permitting carefully chosen moving tags, but the filters must be narrow, documented, and verified. Do not assume every tag is immutable just because the repository name or pipeline says “production.”

Record the digest when approval occurs and deploy by digest where the deployment platform supports it. Keep a versioned immutable tag for operator readability, but use the digest as the precise content identity. Restrict who can push and change repository configuration. Immutability prevents overwriting an existing tag; it does not prevent deleting the image, granting a principal broad push rights, or changing the deployment to a different digest.

### Rollback protection is a retention design

A rollback image must survive longer than the ordinary build cleanup window. Define a retention class for approved releases and ensure cleanup rules cannot expire all images needed for the agreed recovery period. Separate release repositories from high-churn development repositories when their retention needs differ. Alternatively, apply explicit tags and carefully designed policy rules that preserve a bounded set of approved releases. Validate the actual match list with preview rather than trusting tag naming conventions alone.

Retention should reflect operational needs: how long the team supports a release, how far back a rollback may go, and whether recovery exercises require older images. A digest written in a ticket is not useful if its image has been deleted. Likewise, a retained tag does not prove that the correct digest is present. The deployment record should connect source revision, build identity, image digest, immutable release tag, approval, and target environment.

### Replication is asynchronous and regional

Amazon ECR supports cross-Region and cross-account replication for private registries. Configure replication in the source registry before pushing the images that must be copied. Replication is not transitive: a push into one Region does not automatically cascade through a second Region's replication rule to a third. The majority of images replicate in less than 30 minutes, but some take longer. A successful source push therefore does not prove that the destination is ready for an immediate disaster recovery deployment.

Check destination evidence for the specific digest or tag, including the image's replication status where available. Confirm that the target repository exists, the expected manifest can be described, and the digest matches the source. Cross-account replication also depends on the destination registry's permission policy. Repository settings, such as lifecycle policies and tag mutability, are not replicated by default. Use repository creation templates where appropriate or configure and verify the destination separately. Replication of image content is not a complete copy of repository governance.

Deletion behavior deserves special attention. By default, replication does not replicate deletes. If delete replication is enabled for a rule, an image deletion or tag removal in the source can also affect the destination. If a rollback image is protected in the source but cleanup or an operator deletes it, understand whether the destination will retain or lose it under the configured behavior. A recovery Region needs its own retention and access checks.

| Control | What it proves | What it does not prove | Useful evidence |
|---|---|---|---|
| Lifecycle preview | Which images the current policy selects and the planned action | That an image will remain available indefinitely | Preview output, policy revision, image digest list |
| Immutable release tag | The tag cannot be overwritten under the configured mutability rules | That the image cannot be deleted or that the tag points to the expected digest | Repository mutability settings and digest record |
| Source digest record | The exact image content approved for deployment | That the image exists in another Region | Build record and source image description |
| Cross-Region replication status | Progress or outcome for a replicated image | That destination retention and permissions are suitable | Destination image details, matching digest, policy checks |

## How it works in practice

The payments team uses `us-east-1` as its build and primary deployment Region and `us-west-2` for recovery. The team first assigns a unique release tag, such as `payments-api-2026.12.13.2`, to the image and records its digest in the deployment approval. The repository is configured so release tags cannot be overwritten. A moving tag such as `candidate` may be permitted only if the repository's exclusion settings intentionally allow it; it is not used as the rollback reference.

Before enabling a revised cleanup policy, the release engineer starts a lifecycle preview. In the console, the engineer opens the repository, selects **Lifecycle policy**, and starts a preview. The engineer examines the result list for the release tag and digest, plus the oldest image still within the support window. If either is selected for expiration, the policy is adjusted and previewed again. The team stores the policy revision and resulting image/action list with the change evidence. This review catches an overly broad rule before it takes effect.

The team then checks the primary image and the recovery copy. Representative AWS CLI commands use the actual account ID, repository name, and digest recorded by the build:

```bash
aws ecr describe-images \
  --registry-id 111122223333 \
  --repository-name payments/api \
  --image-ids imageTag=payments-api-2026.12.13.2 \
  --region us-east-1

aws ecr describe-images \
  --registry-id 111122223333 \
  --repository-name payments/api \
  --image-ids imageDigest=sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef \
  --region us-west-2
```

The digest shown is illustrative of command structure; the release process substitutes the real digest from its build record. The reviewer compares the reported digest and image status in both Regions. The team does not set a fixed short wait and assume replication must have completed. Because replication is asynchronous, it polls the destination evidence according to its change procedure and escalates if the recovery deadline is approaching. A deployment to the recovery Region remains blocked until the expected digest is present and usable.

For a release change, the approval packet now contains four connected records: the source commit and build identifier, immutable release tag and digest, lifecycle preview showing the release is not selected for expiration, and destination evidence showing the matching digest. A separate repository settings check confirms the destination's access and retention controls because those settings do not automatically follow the replicated image. The on-call engineer rehearses pulling that digest in the recovery account before the release is declared recoverable.

If the next cleanup preview selects an older rollback image, the team evaluates whether the support and recovery window has ended. If it has not, the policy is revised or the image is moved into a deliberately retained release repository before the cleanup action. The team records the outcome rather than removing the rule's preview evidence. If an image must be deleted, the change owner also checks whether delete replication is enabled and assesses the impact on the recovery copy. That sequence prevents cleanup from silently defeating the rollback plan.

:::predict Evidence: A lifecycle preview selects the digest used by the currently supported rollback release, while a similarly named tag remains in the repository. Should the team apply the policy?
No. Treat the digest as the release identity, revise the retention rule, and preview again until the supported rollback artifact is preserved.
:::

```oca-lab
{
  "id": "awsdop-009-branch",
  "type": "branch",
  "title": "Choose the next release control",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A lifecycle preview marks a digest that supports an active rollback release. What should the reviewer do?",
      "choices": [
        {
          "label": "Apply the rule because the tag still appears in the repository.",
          "verdict": "avoid",
          "outcome": "The selected image may expire despite the familiar tag.",
          "explain": "Review the image identity and preview action. "
        },
        {
          "label": "Revise the rule and preview again until the supported digest is retained.",
          "verdict": "best",
          "outcome": "The cleanup plan preserves required recovery content.",
          "explain": "The preview exposes the exact impact before application.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The retained image exists in the primary Region, but the recovery copy is not visible yet. Is the recovery deployment ready?",
      "choices": [
        {
          "label": "Assume the successful source push proves the copy is ready.",
          "verdict": "avoid",
          "outcome": "The destination image has not been verified.",
          "explain": "A source result does not prove destination availability."
        },
        {
          "label": "Wait for and verify the matching destination digest and its repository controls.",
          "verdict": "best",
          "outcome": "The recovery path is based on confirmed destination evidence.",
          "explain": "Replication is asynchronous and settings need separate review."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Applying a policy without previewing it.** Run the lifecycle preview and inspect individual digests that support current and rollback releases.
- **Treating a familiar tag as permanent.** Verify tag mutability and record the digest; a mutable label can point to different content later.
- **Assuming immutability prevents deletion.** It blocks overwriting an existing tag under the active setting, but retention and permissions still control availability.
- **Using a source push as proof of disaster recovery.** Check the target Region for the same digest and wait for replication evidence before relying on it.
- **Expecting repository controls to replicate with the image.** Verify destination tag mutability, encryption, permissions, and lifecycle policy independently or through configured creation templates.
- **Ignoring delete replication.** Check the replication rule before cleanup or manual deletion, because enabled delete replication can remove the destination copy too.
:::

:::exam-lens Exam focus
- Choose lifecycle policy preview as the validation step before applying rules that could expire or archive required artifacts.
- Distinguish mutable convenience tags from immutable release tags, and use the image digest to identify exact content.
- Design retention around the rollback window so cleanup does not remove a still-supported release.
- Recognize that cross-Region replication is asynchronous and verify the destination image rather than inferring readiness from a successful push.
- Account for separate destination governance and the possible effect of replicated deletes on recovery artifacts.
:::

## Summary

- Amazon ECR lifecycle policies evaluate images according to rules and act within 24 hours, so preview the complete policy before applying it.
- Preserve approved rollback artifacts through explicit retention requirements and verify the preview against recorded digests.
- Tag immutability protects release labels from being overwritten, while a digest gives the precise identity of image content.
- Cross-Region replication takes time and does not by itself copy repository settings or guarantee destination retention.
- Build release evidence that connects source, image digest, immutable tag, lifecycle result, and matching recovery-Region image.
