---
id: kca-l-011
exam: kca
objective_ids:
- kca-2.6
lang: en
title: Plan and control Kyverno upgrades
summary: Evaluate release compatibility, supporting resources, and rollback needs before changing Kyverno.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/installation/upgrading/
  title: Upgrading Kyverno (Kyverno)
  checked: '2026-12-13'
  expect:
  - an upgrade cannot be done by bumping the tag of any image
  - Always read the complete release notes
- url: https://kyverno.io/docs/installation/installation/
  title: Installation (Kyverno)
  checked: '2026-12-13'
  expect:
  - Helm is the recommended and most flexible method
  - Chart and Kyverno application versions are different
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

## Scenario

A regional healthcare provider runs Kyverno admission policies for workloads in three Kubernetes clusters. A maintenance ticket proposes a new Kyverno release, but the team has not checked policy API changes or the Helm chart version. You must turn the ticket into a controlled upgrade plan that preserves enforcement and gives the on-call engineer a clear stop condition.

## What you need to know

### Treat the release as a system change

Kyverno is a collection of cooperating components, not a single container image. Its installation includes controllers, webhooks, service accounts, RBAC, and custom resource definitions (CRDs). A release can change more than the image that performs policy evaluation. The upgrade documentation explicitly warns that supporting resources, including CRDs, can change. Therefore, changing an image tag alone does not constitute a complete upgrade.

Start with the exact source and target versions. Read the release notes for each intervening minor release when the proposed change skips a minor version. A note may describe changed policy APIs, chart structure, or migration requirements. The version selector in current Kyverno documentation matters because the instructions depend on the release being left and the release being installed. Do not copy a command from a different version's guide without confirming its applicability.

### Chart version and application version differ

When Helm manages the installation, the chart version and Kyverno application version are separate values. The installation guide says to select a chart whose `appVersion` matches the Kyverno release intended. A chart release can package templates and defaults that are not identical to the Kyverno application version string. Record both versions in the change plan. Pinning the chart version makes the change reviewable and repeatable; using an unqualified latest chart makes the deployed result depend on repository state at execution time.

The Helm chart is the recommended production installation method in the current installation guide. This recommendation is relevant because Helm manages a set of related Kubernetes resources and exposes configuration values. It does not remove the need to inspect changed defaults or migration instructions. If the existing deployment uses YAML manifests, follow the upgrade guidance for that method. Current Kyverno guidance says direct upgrades from previous versions using the YAML manifest approach are not supported. The documented YAML procedure is to remove Kyverno using the corresponding release manifest, then follow installation instructions. That procedure requires planning for policy availability and recovery, not an improvised image replacement.

### CRDs and policy APIs need an explicit plan

CRDs define custom Kubernetes resource types used by Kyverno policies and related objects. Their lifecycle matters during upgrade and rollback. Deleting a CRD deletes its stored custom resources, so a change that removes or recreates CRDs can affect policy data. The upgrade guide also describes version-specific policy API changes. For example, the current guidance for Kyverno v1.20 says deprecated policy types remain readable but are no longer executed. That is a material enforcement change even if the resources still appear in the API.

Inventory actual policy kinds and API versions before approving the target. Compare them with the migration notes for the exact target release. If deprecated types exist, migrate them to the supported policy types before upgrading. In the documented v1.20 Helm flow, the chart blocks an upgrade when deprecated policy resources are found. There is an acknowledgement setting for operators who have reviewed and accepted that those resources will no longer be enforced. The acknowledgement does not migrate or delete resources and does not preserve enforcement. Treat it as an explicit acceptance of changed behavior, not as a repair command.

### Availability and rollback are operational properties

An upgrade can affect admission decisions while webhooks or controllers are changing. The installation documentation describes the admission controller as required. Other controllers handle distinct work, such as background processing, reports, and cleanup. An upgrade plan should identify which responsibilities matter to the cluster and how the team will observe them after rollout.

A rollback is not simply reinstalling an older image. Stored resource versions, CRD schemas, chart values, and policy behavior can constrain whether downgrade is safe. Export relevant policy resources and capture the deployed chart values before a risky change. Keep a tested recovery route and define the conditions that stop rollout. Use a staging cluster with representative policies when practical. A successful Helm command proves that Helm completed its operation, not that every intended admission decision still works.

| Upgrade concern | What to compare | Evidence to retain |
|---|---|---|
| Kyverno release | Current and target application versions | Release notes for intervening versions |
| Helm deployment | Chart version and chart `appVersion` | Reviewed values and rendered change |
| Policy APIs | Stored kinds, API versions, and migration state | Inventory and migration results |
| YAML deployment | Supported uninstall and reinstall procedure | Release manifest and recovery notes |
| Enforcement | Admission, background, reports, and cleanup behavior | Representative policy checks and health observations |

## How it works in practice

Assume the staging cluster runs Kyverno 1.18 from a Helm chart, and the change ticket proposes 1.20. The numbers here describe a planning example. Verify the currently supported chart and version requirements from the release documentation before using commands in a real environment.

First, record the current context and release metadata through the approved cluster access process. Inspect policy resources and API versions, including cluster-scoped resources. Export the policy manifests and relevant custom resources to the controlled change record. Do not include credentials or unrestricted secret material in that record. Next, read the release notes for 1.19 and 1.20, not only the target release notes. The documentation identifies a behavior change in 1.20 for deprecated policy types, so determine whether any such objects exist.

If the inventory is clean or migration is complete, select a chart version whose `appVersion` matches the intended Kyverno application version. Review the chart values against the currently installed values. Compare rendered resources, especially CRDs, webhook configurations, RBAC, and controller deployments. Schedule the change and establish observable checkpoints: controller readiness, webhook operation, expected policy evaluation, and policy report behavior where used.

A controlled Helm command uses a selected chart version and the reviewed values file. In a real environment, fill the version and values path from the approved release plan:

```sh
helm upgrade kyverno kyverno/kyverno \\
  --namespace kyverno \\
  --version <reviewed-chart-version> \\
  --values kyverno-values.yaml
```

Do not add an acknowledgement flag just to make a blocked change proceed. If the chart reports deprecated resources, stop and resolve the migration or document the accepted loss of enforcement through the appropriate approval. After the operation, verify the deployed chart and application versions, controller rollout, and policy outcomes. Exercise representative allowed and denied resources in staging or another controlled validation path. If outcomes differ from the approved baseline, stop further cluster rollout and use the documented recovery procedure.

## Common pitfalls

- **Changing only an image tag.** Supporting resources and CRDs may change. Follow the release-specific upgrade method.
- **Reading only the target release notes.** Skipped minor releases can include required migration steps. Review each intervening release.
- **Treating chart and application versions as the same number.** Confirm the chart's `appVersion` matches the intended application version.
- **Assuming a retained policy resource is still enforced.** A resource can remain readable while its deprecated type is no longer executed.
- **Using an acknowledgement as a migration.** The acknowledgement records acceptance of behavior; it does not migrate or delete existing resources.
- **Assuming a successful upgrade command proves policy health.** Validate actual admission and controller behavior against representative cases.

## Exam focus

- Identify why an upgrade plan covers CRDs and supporting resources as well as images.
- Use release notes for every skipped minor version to find migration requirements.
- Distinguish Helm chart version from Kyverno application version.
- Recognize that deprecated policy APIs may remain stored but stop executing after a release change.
- Choose an upgrade method that matches whether Kyverno is managed by Helm or YAML manifests.

## Summary

- Kyverno releases can change CRDs and other supporting resources, so image replacement alone is insufficient.
- Read intervening release notes and confirm the exact source and target versions.
- Match the Helm chart's `appVersion` to the intended Kyverno application version.
- Inventory policy APIs and complete required migrations before a behavior-changing upgrade.
- A retained resource is not proof of active enforcement. Verify policy outcomes after rollout.
