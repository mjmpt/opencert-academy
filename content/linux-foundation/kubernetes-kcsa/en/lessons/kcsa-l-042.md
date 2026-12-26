---
id: kcsa-l-042
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-6.3
lang: en
title: Demonstrate supply-chain compliance with verifiable evidence
summary: Demonstrate supply-chain compliance with verifiable evidence.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/Pubs/sp/800/218/Final
  title: NIST SP 800-218 SSDF
  checked: '2026-12-13'
  expect:
  - common vocabulary for secure software development
  - software acquisition
- url: https://slsa.dev/spec/v1.2/
  title: SLSA specification v1.2
  checked: '2026-12-13'
  expect:
  - incrementally improving supply chain security
  - increasing security guarantees
- url: https://spdx.dev/use/specifications/
  title: SPDX specifications
  checked: '2026-12-13'
  expect:
  - international open standard
  - SPDX Document Version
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
A financial services platform team receives an audit request for the images running in its Kubernetes production cluster. The auditor asks which source revision produced a critical image, what dependencies it contains, who controlled the build, and whether the deployed digest matches the approved release. The team has a vulnerability scan and a registry tag, but those records do not establish the full chain from source to running workload.
:::

## What you need to know

### Compliance needs evidence tied to an artifact

Supply-chain compliance means demonstrating that required processes and properties were applied to software and its delivery path. Requirements may come from internal policy, contracts, a regulatory program, or a customer assurance request. They differ by organization. Do not assume that one framework, label, scan result, or software bill of materials (SBOM) automatically satisfies every compliance obligation. First translate the applicable requirement into evidence that can be collected and checked.

A software supply chain includes source code, contributors, dependencies, build definitions, build services, artifacts, registries, deployment configuration, and the systems that consume the software. In Kubernetes, an image is only one part of the deployment. Manifests, Helm charts, operators, admission policies, and cluster configuration can also change runtime behavior. A control that verifies an image does not automatically validate the deployment manifest or cluster admission settings.

An SBOM is an inventory of software components associated with a product or build. It can support dependency analysis, vulnerability response, and licensing review. Its usefulness depends on scope, accuracy, freshness, and linkage to the exact artifact. An SBOM for a source branch is not necessarily the SBOM for the image deployed last week. Store or distribute it with an unambiguous artifact identifier, commonly a cryptographic digest, and retain the generator and version information needed to interpret it. SPDX is an international open standard for expressing software bill-of-materials information. A standard format helps tools and organizations exchange the inventory, but format conformance alone does not establish that the inventory is complete or that the artifact is trustworthy.

### Provenance records how an artifact was produced

Provenance is an attestation about the origin and build process of an artifact. It can identify the output, the builder, and the instructions or inputs involved. SLSA is a specification for describing and incrementally improving supply-chain security. Its Build track levels describe increasing guarantees about provenance and the build process. A level is a set of requirements, not a general quality score for all security properties. The consumer must verify the attestation and determine that the issuer and builder meet the organization’s trust policy.

A checksum can establish that two byte sequences match, provided the expected digest came from a trusted source. It does not explain who built the artifact or whether the build inputs were approved. A digital signature can establish that a key signed data, but the verifier still needs to trust the key and validate what was signed. Provenance connects an artifact to a build context. These controls answer different questions and are stronger together than in isolation.

The consumer should bind evidence to an immutable artifact identity. Tags such as `stable` or `latest` can move. A digest identifies image content, while a tag is a human-friendly reference. Admission policy can require approved registries, signatures, or other attestations, depending on the installed policy system. Kubernetes itself does not automatically validate every organization’s supply-chain policy. The team must configure and maintain the relevant admission mechanism and ensure that its failure behavior matches operational needs.

### Secure development frameworks and control mapping

NIST’s Secure Software Development Framework (SSDF), published as SP 800-218, gives software producers a common vocabulary for secure development practices that can be integrated into different lifecycle models. A buyer can use that vocabulary to ask a supplier how development risks are managed. It is not a Kubernetes-specific configuration standard and does not by itself certify a product. For an audit, map each applicable SSDF practice or organization requirement to a control owner, evidence source, retention period, and review procedure.

A compliance evidence set may include protected source branches, code review records, dependency update history, build identity, build logs, test results, SBOM, provenance, image digest, signature verification, deployment approval, and cluster audit records. Collect only evidence needed for a defined control. Keep sensitive data out of broadly accessible reports. Establish retention and access rules, and ensure the evidence cannot be silently replaced by the same identity whose actions it is meant to verify. Independent storage or tamper-evident logging can strengthen this separation.

### Evidence comparison

| Evidence | What it can support | What it does not prove by itself |
|---|---|---|
| SBOM tied to image digest | Component inventory for a particular artifact | That the build was authorized or the inventory is complete |
| Build provenance | Claimed source, builder, process, and artifact relationship | That the consumer trusts the builder or accepts its process |
| Signature and verified identity | Integrity and signer identity under a trust policy | That the signed software is safe or policy-compliant |
| Vulnerability scan | Findings known to a scanner at a point in time | Absence of vulnerabilities or an approved build path |
| Deployment record and runtime digest | Which image reference was approved or observed | That upstream source and build controls were adequate |
| Audit log | Recorded actions available for later review | Complete visibility if logging was disabled or bypassed |

## How it works in practice

The team defines the audit question as a chain of verifiable relationships: approved source revision, controlled build, produced image digest, associated SBOM and provenance, approved deployment, and image digest observed in the cluster. It identifies the compliance controls that apply, who owns each control, where evidence is produced, and how long it must be retained. The process avoids treating a convenient registry tag as the identity of the release.

For a Kubernetes Deployment, inspect the declared image and use the runtime and registry records to confirm the immutable digest. The following excerpt is illustrative. The digest value is a placeholder, not a real image:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: scheduling-api
  namespace: production
spec:
  template:
    spec:
      containers:
      - name: api
        image: registry.example.invalid/scheduling/api@sha256:0123456789abcdef
```

The release pipeline creates an SBOM for the produced artifact and stores it with the digest. It generates provenance through the controlled build service. The release verifier checks the attestation’s signature or authenticated origin, confirms that the artifact digest matches, checks the source revision and builder against policy, and records the result. A separate policy checks vulnerability findings against the organization’s current thresholds. A scan result does not substitute for provenance because it describes detected issues, not how the image was produced.

Before deployment, the approval record refers to the same digest. The cluster’s admission control enforces the organization’s image policy. After deployment, the operations team records the workload specification and observed image identity. This closes a common audit gap where a pipeline proves what it built but not what the cluster actually runs. If an operator changes the workload outside the release process, audit events and drift monitoring should reveal the difference for investigation.

An auditor may request a trace for one running Pod. The operator starts with its namespace and workload owner, resolves the declared image reference, checks the node-reported image identity as supported by the runtime, and compares it with the release record. The release record points to the exact SBOM and provenance. The team verifies that the evidence is authentic and retained, then maps it to the relevant policy control. It does not send raw secrets, signing keys, or unrelated customer data as evidence.

If a check fails, the team does not relabel the artifact to make the record pass. It quarantines or blocks deployment according to policy, investigates the mismatch, and records the exception process if an authorized emergency path is used. Emergency approval still needs an accountable approver, scope, reason, and follow-up. The control owner updates the evidence map when the build service, registry, admission policy, or retention process changes. Compliance is an operational cycle of requirements, controls, evidence, and review.

### Compare the SBOM with the deployment

A supplier handoff includes a source revision, build provenance, an SBOM, and a deployment record. The source revision and build output match, but the deployed digest differs from the digest in the build evidence. The supplier says the SBOM lists all packages and should satisfy the audit. An SBOM supports component inventory; it does not connect the deployed artifact to the controlled build. Hold acceptance, identify the deployed digest from the runtime record, and request authentic provenance and inventory for that exact artifact. Map the evidence to the applicable development and release controls, with an owner and retention location. Do not infer a compliant build from the inventory alone.

:::predict Why does the SBOM fail to close the audit gap in this handoff?
The SBOM describes components but the deployed digest does not match the artifact tied to the build evidence. It cannot establish that the running artifact came from that build. Obtain evidence tied to the exact deployed digest and verify its origin.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-l-042-compliance-evidence-branch",
  "type": "branch",
  "title": "Close the deployed artifact evidence gap",
  "prompt": "Match each evidence item to the exact artifact identity.",
  "start": "digest",
  "nodes": {
    "digest": {
      "prompt": "Deployed digest differs from provenance; the SBOM names the build artifact. What can the auditor conclude?",
      "choices": [
        {
          "label": "The SBOM alone does not establish that the deployed artifact came from the recorded build.",
          "next": "request",
          "verdict": "best",
          "outcome": "Inventory stays within scope",
          "explain": "An SBOM describes components. The digest mismatch leaves the artifact relationship unverified."
        },
        {
          "label": "The SBOM proves the deployed artifact is compliant because its package list is complete.",
          "verdict": "avoid",
          "outcome": "Inventory is mistaken for provenance",
          "explain": "Inventory does not tie a different deployed digest to the controlled build or approval."
        }
      ]
    },
    "request": {
      "prompt": "What evidence should the team seek before accepting the release?",
      "choices": [
        {
          "label": "A statement that the digests are equivalent, without build records.",
          "verdict": "avoid",
          "outcome": "The discrepancy is asserted away",
          "explain": "An unsupported statement does not establish artifact identity or origin."
        },
        {
          "label": "Authentic provenance and inventory tied to the deployed digest, plus approval for that same identity.",
          "verdict": "best",
          "outcome": "Evidence matches the running artifact",
          "explain": "Matching the digest across origin, inventory, and approval addresses the chain gap."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes software supply-chain exercise. Kubernetes is a registered trademark of The Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating an SBOM as proof of a secure build.** Use it as component inventory and pair it with authenticated build and deployment evidence.
- **Relying on a mutable tag for traceability.** Bind release records and approvals to an immutable digest.
- **Assuming a signature means the image is safe.** Verify the signer under policy, then assess provenance, content, and applicable security checks.
- **Claiming a framework label equals compliance.** Map each applicable requirement to a control, evidence, owner, and retention rule.
- **Scanning source while deploying an unrelated image.** Verify that scan, SBOM, provenance, approval, and runtime identity refer to the same artifact.
- **Ignoring manifests and admission changes.** Evidence should cover relevant deployment configuration and cluster enforcement as well as images.
:::

:::exam-lens Exam focus
- Explain why supply-chain compliance requires traceable evidence across source, build, artifact, and deployment.
- Distinguish SBOM inventory, provenance, signatures, vulnerability results, and runtime identity.
- Describe how SLSA provenance can increase confidence in artifact origin and build process.
- Recognize SSDF as a secure development practice framework and map requirements to evidence.
- Identify why immutable digests and admission controls matter to Kubernetes workload assurance.
:::

## Summary

- Compliance claims should be tied to defined requirements and verifiable evidence.
- SBOMs describe components; provenance describes artifact production context.
- Signatures, scans, build records, deployment approvals, and runtime observations answer separate questions.
- Bind evidence to the exact artifact digest and verify the identities that produced it.
- Kubernetes enforcement depends on configured admission and operational controls, not on an image label alone.
