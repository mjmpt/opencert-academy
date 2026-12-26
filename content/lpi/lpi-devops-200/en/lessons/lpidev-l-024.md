---
id: lpidev-l-024
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-702.3
lang: en
title: Reduce image risk and interpret scanner findings
summary: Apply layered controls to image inputs and runtime permissions, then act on vulnerability scan evidence.
origin: ai-draft
sources:
- url: https://docs.docker.com/build/building/best-practices/
  title: Building best practices (Docker Docs)
  checked: '2026-12-13'
  expect:
  - Choose the right base image
  - ensure it's built from a trusted source and keep it small
- url: https://docs.docker.com/build/building/secrets/
  title: Build secrets (Docker Docs)
  checked: '2026-12-13'
  expect:
  - secret mounts
  - SSH mounts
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
A logistics company’s container registry scan reports a critical vulnerability in an old system library used by its order worker. The team has 18 tagged copies of the image, and one developer suggests suppressing the alert because the container runs as non-root. You need to identify the affected artifact, decide whether to update or mitigate it, and preserve evidence that the corrected image was rebuilt and checked.
:::

## What you need to know

### What scanners report

Image scanners inspect known operating-system packages and application dependencies, then compare their identities and versions with vulnerability information. A finding commonly includes a component, detected version, vulnerability identifier, severity, and a suggested fixed version when one is known. The exact fields and scoring depend on the scanner. Package metadata can be incomplete, and compiled or vendored dependencies may be difficult to identify. Therefore, a scan is evidence about detected components, not a proof that the image is secure or insecure in every respect.

A scanner's view can change as its vulnerability database is updated even when the image digest stays constant. Keep the report timestamp, scanner or database version when available, and digest together. When a new finding appears, first confirm that the finding refers to the image actually deployed. A repository tag can be moved, so matching only the tag may associate the report with the wrong artifact.

Prioritization should consider the severity rating, exploitability, exposure, available fix, and business impact. A high score alone does not establish that a vulnerable code path is reachable in the service. Conversely, a component with no known exploit in the current workload can still require an upgrade under policy. Document the risk decision and owner rather than hiding findings with a broad suppression.

### Image construction controls

Trust begins with inputs. Select base images from maintainers and registries your organization accepts. Review update practices and use a process that brings supported security fixes into the image. Pinning a digest can make a build input repeatable, but it can also keep an old base in use unless an update process changes the pin. Pinning and patching work together: the pinned identity gives a known input, while scheduled review and automation update it deliberately.

Use a multi-stage build when build tools are not required at runtime. Limit the final filesystem to runtime assets and avoid copying local files that are not needed. Keep secrets outside image layers. If the build requires a private dependency credential, a temporary secret mount is preferable to persisting the value in an `ARG` or `ENV`. Inspect build output and logs for accidental disclosure.

Least privilege also applies at runtime. A container process that does not need administrative access should not run as root. Restrict Linux capabilities, filesystem writes, host mounts, and access to the container engine socket according to the workload. These controls can reduce impact, but they do not repair a vulnerable package. Likewise, a patched image does not make an unnecessarily privileged runtime safe.

### Response and lifecycle

For a confirmed finding, map the affected component to its package source and identify a fixed version or supported base image. Rebuild from the intended source revision, rerun tests, scan the new digest, and update the deployment reference. Remove or restrict obsolete tags according to retention policy so operators do not accidentally redeploy them. Preserve the old digest and report if incident or audit policy requires an evidence trail.

An exception should be narrow and time-bound. It should name the affected digest, explain why the issue is not immediately remediated, state compensating controls, and identify an owner and review date. A permanent exception on a mutable tag cannot reliably describe which content was accepted. Retest the image when the component, base image, workload exposure, or scanner evidence changes.

## How it works in practice

The order worker runs from `registry.example.net/logistics/worker:5.7.0`. A finding names `libexample` in the deployed digest. The operator first resolves the running workload's image reference and obtains the digest used by the node. They compare that value with registry scan records. If the digest is affected, they inspect the base and dependency manifests to determine where the component entered the build.

A corrective pipeline then rebuilds from updated inputs and performs the same tests and scan stages:

```sh
docker build --pull -t registry.example.net/logistics/worker:5.7.1 .
docker run --rm registry.example.net/logistics/worker:5.7.1 --self-check
docker push registry.example.net/logistics/worker:5.7.1
```

The `--pull` option attempts to refresh base image inputs referenced by the Dockerfile. If a digest is pinned, the Dockerfile must be updated to a reviewed digest before that pin changes. The self-check shown is application-specific; it is not a standard Docker command. In CI, a scanner should inspect the candidate artifact after build. The release system records the digest and scan result, then deployment updates the workload to that digest.

The team can inspect image configuration to confirm that the expected non-root user is set when the base or Dockerfile configures one:

```sh
docker image inspect registry.example.net/logistics/worker:5.7.1
```

This output does not prove that the application has no privilege escalation path, that mounted host resources are safe, or that the image has no vulnerable packages. Runtime policy must be checked in the deployment configuration. For example, a Kubernetes security context is separate from the image itself. The image's configured user is a useful default, while the platform policy can enforce additional restrictions.

A finding workflow can be represented as a decision table:

| Observation | Response | Evidence to retain |
|---|---|---|
| Finding affects deployed digest and fix exists | Update dependency or base, rebuild, retest, rescan | Old and new digest, test and scan records |
| Finding is in an unused image tag | Confirm no workload references it, then retire it per policy | Reference check and deletion record |
| No fix is available | Assess exposure, apply mitigations, assign review date | Risk owner, rationale, controls, due date |
| Finding does not match deployed digest | Correct the inventory or scan association | Runtime digest and corrected report |

Do not solve a finding by merely changing the tag, suppressing the scanner, or deleting a package database that the scanner uses. Removing metadata can hide evidence while leaving vulnerable code intact. The correct remediation changes the underlying component or reduces an accepted risk through documented controls. If the package is not directly used, verify that conclusion with maintainers and tests rather than assuming that unused means harmless.

### Worked diagnostic: connect the finding to a deployed digest

The scanner reports a critical package in an image, and a service owner argues that a non-root process makes the finding harmless. First confirm that the report's digest is the digest used by the running workload. If it is, inspect the component and the available fix, then rebuild from corrected inputs and repeat tests and scanning. The non-root runtime setting reduces some impact but does not patch the package. If the finding is not in the deployed digest, correct the inventory-to-report association rather than suppressing a real finding on another artifact. Keep the scanner database or report time, image digest, source revision, and remediation owner together. If no supported fix exists, assess exposure and document a time-bound exception with compensating controls and a review date.

```oca-lab
{
  "id": "lpidev-l-024-image-finding",
  "type": "branch",
  "title": "Respond to an image vulnerability finding",
  "prompt": "Match the report to the artifact, then choose a controlled remediation.",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "A critical finding names a package in tag `worker:5.7.0`; the deployed workload references a digest and the registry has several tag copies. What should be confirmed first?",
      "choices": [
        {
          "label": "Assume the tag in the report is the running content and suppress it because the container runs non-root.",
          "verdict": "avoid",
          "outcome": "Do not dismiss a finding by tag or runtime user",
          "explain": "The report tag may point to different content, and non-root execution does not update a package. Match the report to the running digest first."
        },
        {
          "label": "Match the report to the runtime digest and release record before deciding whether the deployed artifact is affected.",
          "next": "fix",
          "verdict": "best",
          "outcome": "Tie the report to the workload's exact digest",
          "explain": "Compare the finding's artifact identity with the digest used by the workload and the release record before deciding that production is affected."
        }
      ]
    },
    "fix": {
      "prompt": "The digest is affected and a supported fix is available. What should be retained after remediation?",
      "choices": [
        {
          "label": "Update the package or base input through review, rebuild, retest, rescan, and record the new digest with its source revision and results.",
          "verdict": "best",
          "outcome": "Rebuild and rescan the corrected package content",
          "explain": "A new tag alone leaves the component unchanged. Record the rebuilt digest with its reviewed source revision, tests, and scan result."
        },
        {
          "label": "Delete the scanner metadata and keep deploying the same digest under a new tag.",
          "verdict": "avoid",
          "outcome": "Keep the vulnerable digest and report intact for review",
          "explain": "Deleting scanner metadata hides evidence rather than fixing the package. Preserve the report and remediate the underlying input or document an owned exception."
        }
      ]
    }
  },
  "trademark": "Illustrative, simulated container image remediation exercise."
}
```

:::predict The deployed digest matches the scanner report for a critical library, and the container runs as non-root. Is that enough to accept the image without remediation?
No. Non-root execution is a runtime control, not a package update. Identify the package source and available fix, rebuild from reviewed inputs, retest and rescan the new digest. If no fix exists, document a narrow, owned exception with mitigations and a review date.
:::

:::warning Common pitfalls
- **Equating a non-root process with a patched image.** Privilege limits reduce impact but do not update vulnerable components.
- **Comparing findings by tag only.** Resolve the digest used by the workload and match reports to that digest.
- **Assuming a clean scan proves security.** Scanners only report what their databases and detectors can identify.
- **Pinning a base forever.** Keep pins under scheduled review and update them through a tested change process.
- **Suppressing findings without an owner or deadline.** Record a narrow exception, controls, and review date.
- **Deleting scanner metadata instead of fixing code.** Upgrade or replace the affected component and rescan the rebuilt image.
:::

:::exam-lens Exam focus
- Explain the purpose and limits of image vulnerability scanners.
- Identify how base selection, minimal runtime contents, and secret handling reduce image risk.
- Distinguish build controls from runtime controls such as user and capability restrictions.
- Choose evidence tied to an image digest for a remediation decision.
- Describe a controlled response when no immediate fix exists.
:::

## Summary

- Scanner findings are useful evidence but depend on detection and vulnerability data.
- Match each report to the deployed digest, not only a mutable tag.
- Rebuild from corrected inputs and repeat tests and scans after remediation.
- Non-root execution and minimal images reduce exposure but do not replace patching.
- Time-bound exceptions need an owner, rationale, compensating controls, and review date.
