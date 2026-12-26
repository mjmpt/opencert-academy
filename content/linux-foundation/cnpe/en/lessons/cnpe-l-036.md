---
id: cnpe-l-036
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-5.3
lang: en
title: Produce traceable SBOM and compliance evidence
summary: Connect a built artifact to its component inventory, policy evaluation, and retained release report.
origin: ai-draft
sources:
- url: https://oss.anchore.com/docs/guides/sbom/
  title: SBOM Generation
  checked: '2026-12-13'
  expect:
  - SBOM Generation
  - SBOM Generation
- url: https://spdx.dev/use/specifications/
  title: Specifications (SPDX)
  checked: '2026-12-13'
  expect:
  - The SPDX specification is an international open standard
  - SPDX Document Version
- url: https://kyverno.io/docs/guides/reports/
  title: Policy Reports (Kyverno)
  checked: '2026-12-13'
  expect:
  - Reports represent the current state of resources in the cluster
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
A financial services platform is preparing a quarterly control review for a Kubernetes service. The auditor asks which software components were present in the image deployed on a named date, whether required image policies passed, and where the evidence was retained. The team has a vulnerability dashboard and a current Kyverno policy report, but neither item is tied clearly to the exact image digest and release revision.
:::

## What you need to know

### What an SBOM records

A software bill of materials is a structured inventory of components associated with an artifact. It helps identify dependencies affected by vulnerabilities or licensing issues. An SBOM is not a vulnerability assessment, proof of safety, or record of what is running. A scanner analyzes the inventory against its own vulnerability or license data. Deployment records establish which artifact was deployed.

Artifact identity is central to traceability. A mutable tag such as `stable` can point to different image contents over time. Record the immutable image digest, build revision, build time, and SBOM digest. Use a standard format that receiving tools can parse. SPDX and CycloneDX are common machine-readable formats; SPDX is an international open standard. Record the producer and tool version because catalogers can discover different components.

Syft is an SBOM generation tool documented by Anchore. Its documentation describes scanning container images, filesystems, and archives, and exporting formats such as SPDX, CycloneDX, and Syft JSON. It inventories what it can detect from the selected input. It cannot prove that every runtime component, externally downloaded asset, or dynamically loaded module was discovered. The build process should therefore record the exact input and generation command, and teams should define how they handle incomplete or ambiguous package metadata.

### Reports answer different questions

A vulnerability report records scanner findings at a point in time. A policy report records policy results. Build provenance links source and build steps to an artifact, while an SBOM inventories components. These records complement one another but are not interchangeable. A clean scan means the selected scanner and data found no matching issues under its recorded settings.

Kyverno policy reports are Kubernetes custom resources generated and managed by Kyverno. They record policy results for resources in the cluster. The documentation states that they represent current resource state, not a historical audit log, and that a report is removed when its resource is deleted. This means a policy report is useful for current posture and triage, but it should not be the sole evidence of a past deployment decision. Export time-bounded reports or preserve release evidence in a durable system when a retention obligation applies.

Policy modes also affect evidence interpretation. A Kyverno validating policy using `Audit` can allow a noncompliant resource while recording a result. A policy using `Deny` blocks the noncompliant admission request. Reports describe resources that exist, so a denied request may need to be investigated through events and metrics rather than by expecting a report for a resource that was never created. Clearly label whether a report reflects a blocking control, an audit-only evaluation, or a background scan.

### Build evidence chain

A useful evidence chain connects source revision, build identity, image digest, SBOM, scan output, policy result, deployment, and retention location. Each record should use identifiers that join reliably. An image digest is stronger than a tag for identifying image bytes. A pipeline run ID identifies the execution, while a commit identifies source. A report timestamp and tool version establish the context in which a result was produced. Signatures or attestations can help protect the association between an artifact and its evidence, but verification still depends on trusted identities and policy.

SBOMs can expose internal package names or architecture details, so restrict their audience. Scanner outputs may include paths, versions, or exception notes. Apply access controls, retention, and integrity protection to evidence. If vulnerability data changes, a later scan may differ for the same image. Retain the release-time result and later reassessments with their timestamps.

### Comparison

| Artifact | Primary question answered | Time scope |
|---|---|---|
| SBOM | Which components were detected in this artifact? | Build or scan time, tied to an input digest |
| Vulnerability report | Which known issues matched the inventory and data set? | Scan time and scanner data version |
| Kyverno policy report | Which policy results apply to the current resource? | Current cluster state and reporting cycle |
| Kubernetes audit event | Who made an API request and when? | Historical request event, if configured and retained |
| Build provenance | Which process and inputs produced this artifact? | One pipeline execution |

## How it works in practice

Use a pipeline that makes the image immutable before creating evidence. The following illustrates the ordering for a locally available image. The exact registry authentication and build commands depend on the CI system:

```sh
IMAGE='registry.example.net/payments/api:build-842'
syft scan "$IMAGE" -o cyclonedx-json=api.cdx.json
syft scan "$IMAGE" -o spdx-json=api.spdx.json
sha256sum api.cdx.json api.spdx.json
```

The image reference should resolve to a digest, and the pipeline should record that digest with the commit and run identifier. Verify the emitted format and preserve the tool version and command. Generating two formats may help different consumers, but it does not make the inventory more complete. If an image cannot be retrieved by the scanner, fail or explicitly record the limitation rather than publishing an empty report as a successful inventory.

Next, run vulnerability and license analysis against the SBOM or artifact as separate pipeline stages. Preserve scanner name, version, database timestamp, policy configuration, findings, and any approved exception with an owner and expiry. A waiver must point to a specific finding and artifact digest. Do not silently convert an unresolved finding into a clean status. Make the release gate's decision rule visible, for example which severity or license conditions block publication and which require review.

After deployment, query policy reports and tie the result back to the same image digest. For Kyverno, an operator can inspect reports with commands such as:

```sh
kubectl get policyreport -A
kubectl get clusterpolicyreport
kubectl get policyreport -n payments -o wide
```

The report can provide a current evaluation summary. Export it with a timestamp and cluster identity into the evidence repository if the control needs historical retention. Also retain policy revision, result details, and the resource UID or other stable identity. Because reports describe current resources and can be removed with them, capture evidence before deletion or replacement. For blocked admission attempts, review the associated Kubernetes Events and platform telemetry as the policy documentation directs.

For a quarterly package, create a manifest that joins identifiers without duplicating sensitive records. Include the source commit, pipeline run, image digest, SBOM file hashes and formats, scanner versions and data timestamps, policy revision, deployment time, cluster, policy report export time, and immutable storage location. Have the control owner verify one sample from source to running workload. If the deployed digest differs from the pipeline artifact, stop and investigate the promotion path before certifying the package.

### Evidence review procedure

A second operator should use the release manifest to identify the artifact, inventory, checks, and storage location. Verify the SBOM parses, its subject digest matches the deployed image, and its hash matches the retained copy. Confirm the scan report names that digest and records scanner data context. Confirm the policy report identifies the workload and observation time.

If a report is absent, check whether evaluation did not occur, the resource was deleted, export failed, or policy did not match. These causes need different remediation. Do not substitute an unrelated current result. State the evidence scope, time range, and known gaps so a reviewer can distinguish missing evidence from a passing control.

### Diagnostic follow-up

A release review includes an SBOM generated from the repository's main branch, but the deployed image digest came from a later release commit. The report may help source review, yet it does not establish components in the running artifact. Trace the release record to exact source revision, build, image digest, and SBOM subject. Confirm the report describes the artifact selected for deployment and records its generation time and tool. If the digest differs, retrieve or generate inventory for the shipped digest and retain both records with clear labels. Do not silently substitute the newer source SBOM in the compliance packet. Explain which artifact each report describes and note unavailable provenance evidence.

:::predict The compliance packet has an SBOM for main, while production runs a later release image digest. What should be verified before treating that SBOM as release evidence?
Trace release revision and build to the deployed image digest, then verify the SBOM subject matches that artifact. Retrieve or generate inventory for the shipped digest and label source and artifact reports distinctly.
:::

:::warning Common pitfalls
- **Treating an SBOM as a security verdict.** Run vulnerability, license, and policy checks as separate controls.
- **Associating evidence with a mutable image tag only.** Record the artifact digest and verify it against the deployed workload.
- **Assuming a policy report is permanent history.** Export it when needed because it represents current state and may be removed with the resource.
- **Calling an empty scan clean.** Verify that the scanner processed the intended artifact and produced a parseable inventory.
- **Ignoring changing scanner data.** Retain scan time and database context so later results can be compared honestly.
- **Keeping only screenshots.** Preserve machine-readable reports, hashes, identifiers, and retrieval instructions.
:::

:::exam-lens Exam focus
- Distinguish component inventory, vulnerability findings, policy results, and API audit events.
- Trace an SBOM and report to the exact artifact and release that produced them.
- Explain why current policy results do not replace historical audit evidence.
- Identify retention, integrity, access, and reproducibility controls for compliance artifacts.
:::

## Summary

- Generate an SBOM from the exact artifact and record its digest, format, tool, and build context.
- Treat SBOMs, scans, policy reports, provenance, and audit events as separate evidence types.
- Kyverno policy reports describe current resource state and should be exported when historical retention is needed.
- Preserve scanner context, policy revisions, exception ownership, hashes, and durable retrieval details.
- Validate that every record in a compliance package refers to the same deployed artifact.
