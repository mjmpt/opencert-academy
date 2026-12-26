---
id: cks-l-035
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-5.4
lang: en
title: Static analysis in the workload delivery path
summary: Scan Kubernetes manifests and images before release, triage findings, and preserve evidence of
  the reviewed artifact.
origin: ai-draft
sources:
- url: https://trivy.dev/docs/latest/guide/scanner/misconfiguration/
  title: Trivy misconfiguration scanning
  checked: '2026-12-13'
  expect:
  - Misconfiguration scanning
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Pod Security Standards define three different policies
  - Restricted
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
A regional retailer is preparing a payment service release after an audit found privileged containers and an image tagged `latest` in two deployment repositories. The security engineer needs repeatable checks on both the Kubernetes manifests and the image contents, with findings attached to the exact release candidate. The team must correct real risks without treating every scanner warning as an automatic production blocker.
:::

## What you need to know

### Static analysis answers a bounded question

Static analysis inspects an artifact without running the workload. For Kubernetes delivery, the inputs commonly include raw YAML, rendered Helm output, container build files, dependency manifests, and image layers. The result is a set of findings based on scanner rules and data available at scan time. It does not prove that the application is safe, that runtime behavior is benign, or that a cluster's live configuration matches the repository.

Treat each finding as evidence for a decision. A policy check may identify a container that requests privileged mode. A vulnerability scanner may identify a vulnerable package in an image layer. A secret detector may flag a credential-like string. These categories require different remediation. Changing a Pod security context does not update a vulnerable library, and rotating a leaked token does not resolve an exposed host namespace.

The boundary matters when communicating results. A clean scan means the selected scanners did not report a finding under their current rules and databases. It does not establish that every file was discovered or every risk is covered. Record the scanner version, enabled scanner types, input revision, image digest, and policy configuration so another operator can reproduce the review.

### Scan source and built artifacts

Manifest scanning is useful before a cluster receives a change. It can catch risky fields in source YAML or rendered templates. Image scanning examines what will actually run, including packages and image configuration. Scan both: a secure manifest can refer to an image with vulnerable packages, while a clean image can still be deployed with host networking or excessive privileges.

Trivy's `config` command scans infrastructure-as-code files and enables misconfiguration checks for that target. For other target commands, such as `fs`, `image`, or `repo`, misconfiguration scanning must be selected explicitly. The same command family can run vulnerability or secret checks, but the selected scanner set should be visible in the pipeline configuration. Do not assume a generic image scan also evaluated Kubernetes policy.

Templates add another boundary. A Helm chart may generate different manifests depending on values. Scan the rendered output for the exact release values, and retain those rendered files as a build artifact. If a tool does not evaluate a templating feature or overlay, scan its fully rendered output instead. A source scan cannot assess values that are introduced later by a deployment controller.

### Interpret policy findings in context

Kubernetes Pod Security Standards define Privileged, Baseline, and Restricted profiles. Baseline blocks known privilege escalation settings while allowing common workloads. Restricted adds stronger requirements for workload hardening. The right profile depends on the namespace's workload needs and the cluster's enforcement plan. A scanner can report a field that violates an intended profile, but the application owner still needs to determine whether the workload can run with a safer configuration.

Static checks can also be noisy. A rule may not understand a custom admission policy, a compensating control, or an exceptional infrastructure component. Do not suppress a finding merely to make a dashboard green. Confirm the reported file and field, identify the control the rule represents, and record a scoped exception with an owner and review date if a justified exception remains necessary.

| Check type | Typical input | Useful result | What it does not establish |
|---|---|---|---|
| Manifest misconfiguration | Kubernetes YAML or rendered chart | Risky Pod or resource settings | Runtime process behavior |
| Image vulnerability | Image digest or filesystem | Known vulnerable packages | Exploitability in the deployed context |
| Secret detection | Repository, filesystem, or image | Credential-like material in scanned content | Whether a flagged value is active |
| Runtime detection | Live host or workload events | Behavior matching configured rules | That unobserved behavior is safe |

## How it works in practice

The retailer's pipeline stores a versioned chart and values file. During the build, it renders the chart, runs manifest checks against that output, scans the immutable image reference, and uploads reports beside the release metadata. The operator first verifies that the rendered directory corresponds to the candidate commit and not a developer's local values.

For a directory containing raw or rendered Kubernetes configuration, a basic check is:

```sh
trivy config ./rendered/payment
```

The team also scans the exact image digest. Image scanning and the `config` scan answer separate questions, so both results are retained. The pipeline should pin the scanner version or otherwise record it in the job log. A tag can move between build and deployment; a digest identifies the image bytes that were assessed.

An example triage record might read:

```text
Finding: container requests privileged mode
Input: rendered/payment/deployment.yaml, container api
Control: namespace requires Restricted profile
Decision: remove privileged setting and retest startup
Evidence: commit 8f12c4d, image sha256:7a...e91, scanner job 1842
```

The engineer checks whether the application really needs the privilege. If a startup script only needs to bind an unprivileged port, the manifest can often avoid the setting. If a node-level agent genuinely needs host access, it belongs in a separately reviewed operational namespace with narrowly managed permissions, rather than receiving a broad exception for the application namespace.

After remediation, the team reruns the same checks against the new rendered output and image digest. It compares reports to confirm the original finding is gone and scans for unrelated regressions. It also checks that the pipeline did not silently disable misconfiguration scanning. For a `trivy fs` invocation, for example, the scanner list must include `misconfig` if that category is expected. The report artifact should identify its selected scanners.

The release review then considers severity, exploitability, exposure, and compensating controls. A high-severity package in an unreachable test utility may require a different response from a remotely reachable vulnerable server library. The scanner supplies evidence, but risk acceptance belongs to the designated owner. Any accepted exception should name the affected image digest, rationale, mitigation, owner, and expiration or review date.

Treat scanner output as a review queue tied to an immutable candidate. A manifest can be scanned before admission and then mutated by a chart renderer or deployment controller, so scan the rendered object that will be applied. Likewise, scan the final image digest rather than a builder stage or a tag that may move. For each finding, preserve the tool version, rules or database revision, target digest, severity, affected path, and disposition. A false positive needs a reproducible explanation such as an unreachable file or a corrected package inventory; a waiver without evidence is not remediation. A policy failure can also come from a deliberate exception that was never documented. Confirm the workload's actual requirement with its owner, remove unnecessary privilege where possible, and record a time-bounded exception only when an operational need remains. These steps make a later scan comparable with the release decision.

:::predict A manifest scan finds privileged: true without a documented host requirement; an image scan flags a critical package that inspection suggests is absent from the final digest. Which issue requires correction and how should the package result be handled?

Correct the unjustified privileged setting before release. Recheck the package finding against the exact final digest and close it as absent only when reproducible artifact inspection supports that result.
:::

:::warning Common pitfalls
- **Scanning only source templates.** Render with the release values and scan the output that will be applied.
- **Assuming every scan checks every category.** Confirm the command and explicitly select scanners where required.
- **Treating a clean report as proof of safety.** State exactly which inputs and checks the report covers.
- **Scanning a mutable tag and deploying a later image.** Scan and release the same digest.
- **Ignoring scanner data age.** Record the scan time and update databases according to the pipeline's policy.
- **Suppressing findings globally.** Use narrow exceptions with an owner and scheduled review.
:::

:::exam-lens Exam focus
- Distinguish manifest misconfiguration checks from image vulnerability and secret checks.
- Choose the correct scan target for raw, rendered, and built artifacts.
- Explain why scanner selection and input identity belong in release evidence.
- Relate Kubernetes security settings to the intended Pod Security profile.
:::

## Summary

- Static checks inspect selected artifacts against rules and vulnerability data.
- Scan rendered manifests and the exact image digest that will be deployed.
- Different scanner categories identify different classes of risk.
- A clean report describes coverage and does not prove runtime safety.
- Triage findings with owners, evidence, and scoped exceptions.
