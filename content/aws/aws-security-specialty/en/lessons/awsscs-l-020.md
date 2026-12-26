---
id: awsscs-l-020
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: en
title: Find compute vulnerabilities and manage patch compliance
summary: Combine image and runtime findings with controlled patch deployment and meaningful
  compliance evidence.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Scan compute resources for known vulnerabilities
  - Deploy patches across compute resources to maintain secure and compliant environments
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-scanning.html
  title: Scan images for software vulnerabilities in Amazon ECR
  checked: '2026-12-13'
  expect:
  - Amazon ECR integrates with Amazon Inspector to provide automated, continuous scanning
    of your repositories
  - 'Basic scanning provides the following:'
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - automates the process of patching managed nodes
  - patch compliance data represents a point-in-time snapshot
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
A media company finds a critical library flaw in an image used by several services. The same account has older EC2 instances with missing operating system updates. The response team needs to identify exposure, patch safely, and show which systems remain at risk.
:::

## What you need to know

### Differentiate artifact findings from runtime findings

A vulnerability process must cover what is about to be deployed and what is already running. Container registry scanning identifies vulnerable components in stored images. Amazon ECR basic scanning covers operating system vulnerabilities. Enhanced scanning integrates with Amazon Inspector and covers operating system and programming language package vulnerabilities. Enhanced scanning can scan on push or continuously, so new vulnerability intelligence can update findings after an image was published.

A registry finding does not prove that a running workload is exploitable. It does establish that an artifact contains a known vulnerable package and should be assessed before promotion. Conversely, an image that passed a scan last month can become relevant when a new vulnerability is disclosed. Continuous scanning helps identify that changed context. Archived images cannot be scanned until restored, so an organization should understand how image lifecycle policies affect evidence.

Amazon Inspector can discover vulnerabilities across supported compute resources, including EC2 instances, container images, and Lambda functions. The assessment scope depends on service enablement, resource coverage, and the supported discovery method. GuardDuty runtime monitoring addresses suspicious runtime behavior. These signals answer different questions: a vulnerability scanner reports known weaknesses; runtime detection identifies activity that may indicate compromise. Neither replaces the other.

Prioritize findings using exploitability, exposure, business criticality, and compensating controls. A severe library issue in an internet-facing service may need faster treatment than the same package in an isolated build environment. Preserve the finding identifier, affected artifact or resource, owner, decision, and remediation evidence. A severity label alone is not a complete response plan.

### Define what patch compliance means

Systems Manager Patch Manager applies updates to managed nodes according to a patch baseline or an install override list. A baseline defines which patches are approved, potentially by classification, severity, explicit inclusion or rejection, and approval delay. Compliance therefore reflects the organization's chosen policy. A node compliant with a baseline has the patches approved by that baseline, but this does not establish that the node is secure in every respect.

A scan reports missing patches without installing them. A scan and install operation applies missing patches that meet the baseline rules. This difference is useful for change control. Teams can scan first, review the impact and maintenance window, then install through an approved operation. For a critical emergency, an organization may choose a narrower accelerated process, but it should record scope, testing, and rollback considerations.

Patch Manager does not test patches before making them available. It also does not perform major operating system version upgrades. A major version migration needs a separate plan, validation, and deployment approach. Patch automation should not be mistaken for application compatibility testing.

Patch compliance reports are snapshots from the latest successful operation. Check the capture time before presenting a dashboard as current. A green result from an old scan may omit instances launched later or systems that stopped reporting. Coverage and freshness are part of the evidence.

### Close the loop from finding to verified fix

A vulnerability workflow should connect the scanner to the system owner and the deployment pipeline. For a container, rebuild from a corrected base or dependency, scan the new artifact, and deploy its digest. For EC2, test the patch in a representative environment, then apply it through a controlled schedule. Afterward, confirm that the resource reports the expected version and that the scanner no longer reports the affected component.

Not every fix is a package update. A configuration weakness may require changing launch settings, role permissions, network exposure, or application behavior. Capture accepted risk with an owner, expiration or review date, and compensating control. Do not mark a finding resolved because a ticket was closed.

## How it works in practice

The media company uses ECR enhanced scanning for its production repositories and Inspector coverage for deployed workloads. A finding references a library version in the current production digest. The service owner rebuilds the image with an approved version, runs tests, reviews scan results, and deploys gradually. The release record maps the digest to the deployment so investigators can find affected tasks if another issue appears.

For the EC2 fleet, first verify Systems Manager managed-node coverage. Group nodes by application, environment, and maintenance window. Use a baseline that reflects the organization's approved classifications and delay. Run a scan operation, review missing updates, and install to a canary group. Monitor service health before extending deployment to the remaining fleet.

A useful operational record includes the baseline version, operation time, target set, failed nodes, reboot behavior, and post-change validation. If one node is unreachable, do not treat the successful majority as full compliance. Restore management connectivity or document an exception with an owner and follow-up date.

### Compare detection and remediation controls

| Control | Detects or changes | Operational use |
| --- | --- | --- |
| ECR basic scanning | OS package CVEs in images | Scan on push or manual checks |
| ECR enhanced scanning | OS and language package vulnerabilities | Continuous findings or scan on push |
| Amazon Inspector | Findings across supported compute resources | Prioritize and track vulnerable deployed resources |
| GuardDuty runtime monitoring | Suspicious runtime activity | Investigate behavior that may indicate compromise |
| Patch Manager scan | Missing patches under a baseline | Assess exposure without installing updates |
| Patch Manager scan and install | Installs approved missing patches | Remediate managed nodes under change controls |

### Troubleshoot stale or absent results

If findings are missing, check service enablement, supported resource coverage, repository scan configuration, and whether the artifact is archived. For patch status, check whether the node is managed, whether the operation completed successfully, and when its compliance snapshot was captured. A missing result may mean missing coverage rather than absence of vulnerabilities.

:::predict The current production image digest has a critical library finding, and several EC2 nodes show patch compliance from an older operation. What evidence is needed before reporting remediation?
Map the finding to the deployed digest and affected services, rebuild and test an approved image, then confirm deployment of its new digest and refreshed scan results. For EC2, check managed node coverage and the timestamp of each compliance snapshot, run a current scan against the approved baseline, and deploy patches through a canary and controlled maintenance process. Verify the actual package version and post change service health. Do not describe the fleet as clear while nodes are missing, unreachable, or represented only by stale compliance data.
:::

:::warning Common pitfalls
- Treating a successful image scan as permanent approval ignores newly disclosed vulnerabilities. Use an approach that refreshes findings after publication.
- Equating patch compliance with overall security overlooks identity, configuration, and exposure. Keep those controls in separate review lanes.
- Installing every available update immediately can break workloads. Use baselines, canaries, and health validation.
- Expecting Patch Manager to perform a major OS upgrade confuses patching with migration. Plan upgrades as a separate change.
- Closing an exception without checking the actual resource leaves exposure unresolved. Confirm the fixed version or retain a documented risk decision.
:::

:::exam-lens Exam focus
- Choose a scan type that covers the package classes and timing required.
- Distinguish known vulnerability findings from suspicious runtime behavior.
- Use patch baselines to define compliance and understand their limits.
- Select scan-only or scan-and-install based on the change requirement.
- Check management coverage and finding freshness before concluding that a fleet is clear.
:::

## Summary

- Scan artifacts before deployment and reassess them as vulnerability data changes.
- Use runtime detection to investigate behavior, not as a substitute for vulnerability scanning.
- Patch compliance is defined by the approved baseline and latest successful operation.
- Patch automation does not test changes or perform major operating system upgrades.
- Verify remediation on the actual deployed resource and preserve evidence.
