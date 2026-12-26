---
id: cnpe-l-040
exam: cnpe
objective_ids:
- cnpe-5.5
lang: en
title: Scan built artifacts and enforce compliance evidence
summary: Scan the image and deployment inputs that will ship, tune failure thresholds, and retain traceable security
  evidence.
origin: ai-draft
sources:
- url: https://trivy.dev/docs/latest/target/container_image/
  title: Container Image (Trivy)
  checked: '2026-12-13'
  expect:
  - Trivy scans the files inside container images for
  - Software Bill of Materials (SBOM)
- url: https://trivy.dev/docs/latest/configuration/others/
  title: "Exit Code"
  checked: '2026-12-13'
  expect:
  - "Exit Code"
  - "Exit Code"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A media company publishes a Kubernetes service several times each day. Its build job produces an image, but the team scans only the source repository and has no record of which packages were inside the released artifact. An audit also found that an old base image and an overly permissive deployment setting reached production. The platform engineer must place checks at artifact boundaries and make the result part of release evidence.
:::

## What you need to know

### Scan what will actually be deployed

Source scanning, dependency review, image scanning, and deployment configuration checks inspect different inputs. An image is the packaged runtime filesystem, including operating system packages, application libraries, copied files, and image metadata. A source tree may not reveal the final package set because build stages can install, remove, or copy files. Scan the immutable image produced by the build, then publish or promote that same image digest. If the pipeline rebuilds after scanning, the later artifact has not been checked by that scan.

An image scanner can identify known vulnerabilities in packages and may inspect misconfiguration, secrets, and license information. Scanner coverage depends on the image contents, supported package formats, databases, and enabled scanners. A clean report means the configured scanner found no reportable issue under its current data and policy. It does not mean the image has no vulnerabilities. Keep the scanner database current and treat unsupported or opaque packages as visibility gaps.

### Turn findings into a controlled gate

A scanner's output and its exit status are separate. Trivy returns exit code zero by default even if it detects security issues. A CI workflow must explicitly configure a nonzero code for findings that violate its threshold. Select the threshold with the platform security policy. A common pattern reports lower severities while stopping on critical findings. The precise severity terms and exception process belong in a versioned policy, not an undocumented shell command.

A gate should be testable. Verify that a known finding in a controlled fixture produces the intended result, and that no finding permits a successful scan. Also distinguish scanner failure from a completed scan with findings. A missing database, registry authentication failure, unsupported format, or network outage means the check may not have assessed the artifact. Do not equate that operational error with a clean result. Preserve the job as failed and use an approved recovery path.

### Include configuration and compliance evidence

A deployment manifest can introduce risk even when the image is clean. Examples include privileged containers, broad host access, missing resource boundaries, and a workload running under an unexpected service account. Configuration scanning evaluates declared deployment or infrastructure files against rules. It can run before cluster submission and explain which file and rule need attention. Runtime admission policies can enforce related controls at the cluster boundary, but they do not replace checks in delivery. A pipeline check gives teams feedback earlier and records the reviewed source revision.

Compliance evidence is more than a scanner screenshot. Retain the image digest, repository commit, scanner and database versions or update timestamp, policy version, report, pipeline run, and final disposition. A software bill of materials (SBOM) lists components associated with an artifact and can help reviewers relate findings to packages. An SBOM is inventory evidence. It does not itself certify the artifact or prove that listed components are safe. Bind the report and inventory to the immutable artifact identifier so later operators can tell which build they describe.

### Comparison

| Check target | Detects or documents | Best placement |
|---|---|---|
| Source repository | Source patterns, credentials, and declared dependency risks | Pull request and build |
| Built image | Packaged OS and application components, image files, metadata | After build and before registry promotion |
| Deployment manifests | Unsafe declared settings and policy violations | Pull request and before deployment |
| Running cluster | Actual workloads and runtime behavior | Continuously after admission |

These controls overlap in useful ways but do not produce interchangeable evidence. A manifest scan cannot inventory libraries baked into an image. An image scan cannot tell whether an ingress rule exposes an internal service. Use the scan target that matches the change and retain the other controls for their own questions.

## How it works in practice

A build creates an image tagged with the commit identifier, scans it, stores the report, and publishes it only after the required gate passes. During promotion, the release job uses the digest from the successful scan rather than rebuilding from the same tag. A local example demonstrates the scanner's target and an explicit threshold:

```sh
podman build -t registry.example.net/payments/api:commit-8f31c2a .
trivy image --scanners vuln,misconfig,secret registry.example.net/payments/api:commit-8f31c2a
trivy image --exit-code 1 --severity CRITICAL registry.example.net/payments/api:commit-8f31c2a
```

This simple sequence scans the named image twice to make the reporting and gating ideas visible. A real pipeline should avoid unnecessary duplicate work. It can configure one invocation to write a machine-readable report and return a nonzero status at the chosen threshold. Store that report as a build artifact with the commit and image digest. If the image is pushed to a staging registry before scanning, ensure it is not publicly promoted or deployed until the required status succeeds.

The platform team also scans its Kubernetes manifests. A finding identifies a path, line, policy rule, and observed value. The author changes the manifest and reruns the check. For a finding that cannot be fixed immediately, the owner records the affected service, threat context, compensating control, reviewer, and expiration date. The exception should be narrow to the exact rule and workload. A broad ignore file can conceal future regressions and makes the evidence difficult to trust.

When a scanner emits SARIF, publish the report to the repository's code scanning interface if that is part of the team's workflow. Use a unique category for independent analyses of the same commit. For an SBOM, attach it to the artifact record and keep its subject digest aligned with the image digest. Reviewers then have separate but linked evidence: scan findings, component inventory, and delivery status. A failed gate blocks promotion; an accepted exception is visible as a review decision rather than hidden in a successful scan summary.

At release time, compare the deployed image digest with the digest that passed checks. If the values differ, the release evidence does not establish that the deployed image was scanned. Monitor scheduled rescans as well because newly disclosed vulnerabilities can affect an image already in a registry. A scheduled rescan informs remediation; it does not retroactively alter the result recorded for the original build. The incident procedure should identify affected deployments and decide whether to rebuild, patch, or temporarily mitigate them.

### Release evidence checklist

For each artifact, collect the commit, immutable image reference, scan job result, scanner configuration, report, SBOM if required, exception record, and promotion event. Restrict write permissions on reports and registry promotion. Separate the identity that scans from the identity that deploys when the organization needs independent approvals. Make the release job depend on successful checks so the order is enforced by the pipeline graph rather than by a note in a runbook.

### Diagnostic follow-up

The pipeline shows a passing vulnerability scan, but the report names a build tag and the deployment record contains a digest promoted from another pipeline run. A mutable tag can point to different content over time, so the passing result may not describe the deployed image. Compare report subject, build provenance, promotion record, and deployed digest. If they do not match, scan the exact digest scheduled for release and attach that result to release evidence. Keep configuration compliance results separate from artifact findings, and record policy and scan time. Do not waive the mismatch because tag strings look similar. Hold the evidence claim until artifact identity is proven.

:::predict The scan passed for a build tag, but production references a different image digest. What must match before the scan can support the release decision?
Trace build and promotion records and verify the scan subject is the exact deployed digest. If not, scan the release digest and attach the result with policy and timestamp; keep configuration evidence separate.
:::

:::warning Common pitfalls
- **Scanning source but not the final image.** Scan the built artifact that will be promoted.
- **Assuming detections fail the job automatically.** Configure and test the scanner's exit behavior for the selected threshold.
- **Rebuilding after the scan.** Promote the same digest that produced the passing evidence.
- **Calling an SBOM a compliance certificate.** Treat it as component inventory and evaluate policy separately.
- **Ignoring scan errors as clean results.** Distinguish tool or database failures from a completed scan with no findings.
- **Keeping only an aggregate pass badge.** Retain the report, policy, tool context, revision, and artifact identifier.
:::

:::exam-lens Exam focus
- Match a scanner to source, dependencies, images, or deployment configuration.
- Place artifact scanning before publication or deployment.
- Configure a result threshold and verify that it blocks promotion as intended.
- Explain what an SBOM documents and what it does not prove.
- Connect the deployed digest to the artifact that passed the pipeline checks.
:::

## Summary

- Scan the final image and the deployment configuration because they expose different risks.
- Configure explicit scanner exit behavior for enforced policy thresholds.
- A scanner error is not equivalent to a clean result.
- An SBOM records component inventory but does not certify safety.
- Retain reports and bind them to the exact source revision and artifact digest.
