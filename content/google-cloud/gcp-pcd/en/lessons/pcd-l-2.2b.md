---
id: pcd-l-2.2b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.2]
lang: en
title: "Validate provenance before promoting a container image"
summary: "Use build provenance to connect an artifact with its source and builder, then make the deployment gate verify that evidence."
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/securing-builds/generate-validate-build-provenance
    title: "Generate and validate build provenance"
    checked: 2026-12-19
    expect: ["Build provenance is a collection of verifiable data", "images field"]
  - url: https://cloud.google.com/artifact-analysis/docs/container-scanning-overview
    title: "Container scanning overview"
    checked: 2026-12-19
    expect: ["vulnerability scanning", "Artifact Registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A medical scheduling team receives a container image from a build pipeline and wants to deploy it to Cloud Run. The image tag matches the release ticket, but the security reviewer cannot determine which source revision produced it or whether the approved builder created it. The team adds provenance validation and checks vulnerability results before allowing the digest into production.
:::

## What you need to know

### Provenance records how an artifact was built

Build provenance is verifiable information about a build and its output. It can include the image digest, source location, build arguments, builder, and build duration. This evidence helps a deployment policy determine whether the artifact came from an approved source and build process. Provenance is useful only when the build service actually generated it and the verifier checks the expected fields.

Cloud Build can generate provenance for supported build paths. For container images stored in Artifact Registry, the build configuration should publish images through the supported `images` field. An explicit `docker push` step can prevent Cloud Build from generating provenance for that image path. Verify the current product requirements for the build type and artifact location before relying on provenance.

The expected source repository, commit, builder identity, and build configuration should be part of the release policy. A provenance record that exists but is not checked does not stop an unapproved artifact. Validate the digest being deployed, not only a mutable tag or a ticket label. If the image digest changes, its provenance must be reviewed again.

### Provenance and vulnerability scanning answer different questions

Provenance asks how the artifact was produced and from which inputs. Vulnerability scanning identifies known issues in image packages or layers. Neither proves that application behavior is correct. Tests, code review, dependency review, and runtime controls remain needed.

Artifact Analysis integrates with Artifact Registry to surface vulnerability information for supported artifacts. A scan result may be incomplete if the image has packages the scanner cannot identify or if vulnerability data is not yet available. Define how the organization treats critical findings, accepted exceptions, and remediation deadlines. Record the scan timestamp and artifact digest.

Cloud Build provenance can be validated through supported tooling or policy controls. Binary Authorization can enforce deployment policies for supported platforms by requiring attestations or other trusted evidence. Keep the exam concept clear: provenance supplies build evidence; a policy engine decides whether that evidence is sufficient for deployment.

### The deployer should consume immutable evidence

The build publishes an immutable image digest and stores build evidence with the artifact. The deployment system retrieves that digest, checks provenance and vulnerability policy, then deploys only if requirements pass. The evidence should identify the exact image bytes. A new build from the same commit is a new artifact and should have its own evidence.

An exception process should be explicit. If a high-severity issue must be accepted temporarily, record the affected digest, reason, approver, expiration, and compensating controls. Do not silently skip validation because the pipeline is under deadline. A policy exception that has no owner or expiry becomes a permanent bypass.

| Evidence | Question answered | Not established by itself |
|---|---|---|
| Build provenance | Which source and builder produced this digest? | That the program is bug-free |
| Vulnerability scan | Are known package issues present? | That runtime behavior is safe |
| Test result | Did selected behavior pass expected tests? | That the artifact came from a trusted source |
| Code review | Was the change inspected by an authorized reviewer? | That the deployed digest matches the reviewed code |
| Deployment attestation | Did the artifact satisfy a release policy? | That every future runtime condition is safe |

## How it works in practice

The build configuration runs tests and publishes the image through Cloud Build's supported image output. The release process records the digest and queries its build provenance. A policy check compares the provenance's source repository, revision, and builder to approved values. Artifact Analysis vulnerability information is evaluated against the team's severity threshold.

```sh
gcloud artifacts docker images describe \
  us-central1-docker.pkg.dev/PROJECT_ID/app-images/orders@sha256:DIGEST \
  --show-provenance
```

The command illustrates provenance inspection for a container image. Use the current Cloud SDK syntax and the exact digest from the build result. The pipeline should parse the supported output format and fail closed if required provenance is absent or does not match policy. A human-readable terminal check is useful for investigation but should not be the only production gate.

The deployment job evaluates the evidence and records its decision. If it passes, the job deploys the same digest to staging. After application checks and approval, production receives that digest. If scanning finds an unacceptable issue, the pipeline blocks promotion and links to the affected package and remediation owner. The team can rebuild after updating the dependency, then validate the new digest and provenance.

The release review includes policy exceptions and evidence retention. The reviewer confirms that the image, source revision, builder, scan result, and deployment event refer to the same artifact. During incident response, these records help determine whether the issue came from source, a dependency, the build process, or runtime configuration.

Policy should define what happens when provenance is present but does not meet the approved builder or source requirement. The deployment gate should return a clear reason and preserve the failed evidence for investigation. This makes it possible to distinguish a missing attestation from a source mismatch or a scanner finding. Operators should not repair a failure by manually tagging the image as trusted.

The team should validate provenance with a clean test artifact before connecting policy to production. It can build a known commit, inspect the generated metadata, and intentionally test a disallowed source. This confirms both the allow and deny paths. Keep verifier configuration and builder permissions under code review because a policy update can change which artifacts reach production.

:::warning Common pitfalls
- **Assuming an image tag proves its source.** Verify provenance against the digest.
- **Using an explicit push path that omits provenance generation.** Follow the supported build output configuration.
- **Treating a scan as proof of application correctness.** Combine scanning with tests and code review.
- **Checking evidence for one digest and deploying another.** Bind the gate to the immutable artifact reference.
- **Ignoring scanner coverage or freshness.** Review scan status and evidence timestamp.
- **Allowing exceptions without owners or expiry.** Record approval, scope, and expiration.
:::

:::exam-lens Exam focus
- Define build provenance and explain how it ties source and builder to an artifact.
- Identify the build path required to generate Cloud Build provenance for images.
- Distinguish provenance, vulnerability scanning, and functional testing.
- Validate immutable digests before deployment.
- Explain how a deployment policy uses trusted evidence.
:::

### Evidence review

Evidence checks should be tied to the exact deployment artifact. A provenance record for a nearby build or the same source commit is not sufficient if the digest differs. Compare the recorded image digest, source repository and revision, builder identity, and policy requirements. Then evaluate vulnerability information separately, including whether scanning has completed and whether the relevant packages are detectable. A clean scan does not establish source trust, and valid provenance does not establish that the application is free of defects. Treat missing evidence as a distinct state from evidence that fails a policy comparison. The first calls for checking build configuration and supported provenance generation. The second calls for investigating the mismatched field. Preserve the failed decision and evidence for audit. Exceptions should specify the digest, approver, reason, and expiry so the gate cannot silently become an allow rule.

:::predict The deployed digest has a valid provenance record for the approved repository and builder, but the record names a different commit from the release ticket. Can the team accept it because the repository and builder match?
No. The revision is a required link in the chain. Hold promotion, compare the ticket revision with build metadata, and identify whether the wrong artifact was selected or the ticket is stale. Repository and builder agreement do not prove the intended source was built.
:::

## Summary

- Provenance records verifiable facts about an artifact's source and build.
- Publish images through a supported Cloud Build path to generate provenance.
- Scan results and provenance answer different security questions.
- Validate the same immutable digest that will be deployed.
- Exceptions need clear scope, approval, and an expiration date.
