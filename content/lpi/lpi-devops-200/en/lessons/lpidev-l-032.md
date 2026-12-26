---
id: lpidev-l-032
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.3
lang: en
title: Controlling Helm chart inputs and dependencies
summary: Inspect chart structure, values precedence, and dependency versions before installing a release.
origin: ai-draft
sources:
- url: https://helm.sh/docs/topics/charts/
  title: Charts (Helm)
  checked: '2026-12-13'
  expect:
  - Helm uses a packaging format called charts
  - values.yaml
- url: https://helm.sh/docs/helm/helm_upgrade/
  title: helm upgrade (Helm)
  checked: '2026-12-13'
  expect:
  - To override values in a chart
  - priority will be given to the last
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
A university platform team standardizes deployments for several departments. A chart repository update unexpectedly changes the monitoring sidecar version in staging, while production has a separate override file. The administrator needs to understand chart contents, control the inputs, and make the installed release reproducible.
:::

## What you need to know

### Chart structure

A chart is a package of files describing related Kubernetes resources. Its required `Chart.yaml` identifies chart metadata, including its name and chart version. `values.yaml` supplies defaults, while `templates/` contains templates that combine with values to produce Kubernetes manifests. Optional `values.schema.json` can constrain the structure of values. The `charts/` directory can contain dependency charts, and `crds/` holds custom resource definitions supplied by the chart.

Chart version and application version are different concepts. The chart version tracks changes to the package and its templates. Application version metadata describes the software the chart deploys. A chart can change without changing the application binary, for example when a default resource limit or probe is corrected. Conversely, an application update may need a chart template change to expose a new setting. During review, inspect both versions and the actual image reference rendered into the workload.

### Values and precedence

Chart defaults are only the starting point. Operators can pass one or more values files and command-line settings. With multiple values files, later files take precedence where keys overlap. Command-line `--set` values override corresponding file values, and repeated command-line settings resolve using the final occurrence. This enables environment-specific configuration, but hidden overrides can make a deployment differ from the chart's checked-in defaults.

Use a committed environment values file for durable settings that should be reviewed. Use `--set` for narrow, operational overrides where the deployment record captures the exact command. `--set-string` is useful when a value must remain a string rather than being parsed as a number or boolean. `--set-file` can source a larger value from a file. Avoid passing secrets through values committed to source control. Prefer the platform's secret management pattern and restrict access to release configuration because rendered resources can contain sensitive data.

Inspect inputs with `helm show values` before selecting overrides. Render a chart locally with `helm template` to review generated manifests without installing a release. These checks do not prove the live cluster accepts every object, but they catch many configuration mistakes before a change window. Use the same chart version and values files in render and deployment commands.

### Dependencies and provenance

A chart can declare dependencies in `Chart.yaml`; dependencies may also be packaged in the chart's `charts/` directory. Dependency versions matter because a parent chart can inherit behavior and resources from child charts. A dependency update can alter service accounts, permissions, images, or resource names even if the top-level chart looks unchanged. Review the dependency list and package contents as part of change control.

A chart repository is a distribution location, not a guarantee of suitability. Confirm the repository URL, chart name, package version, and maintainer process according to local policy. Helm's search commands help locate charts, but search results are discovery data. They do not replace review of source, release notes, integrity information, and rendered resources. Restrict production deployment to approved repositories and record immutable or pinned versions in automation.

### Comparison

| Input | Best role | Review consideration |
|---|---|---|
| Chart `values.yaml` | Safe defaults for chart users | Defaults affect every release using that chart version |
| Environment values file | Durable environment-specific settings | Later files can override earlier keys |
| `--set` | Small, explicit one-off override | Record the command and protect sensitive output |
| Dependency chart | Reusable package included by a parent | A changed dependency can add or alter resources |

## How it works in practice

The platform team reviews a web service chart before staging. It first checks metadata and defaults from the exact version, then renders with the intended environment file. A local chart directory is shown here, but the same discipline applies to a repository reference with an explicit version.

```sh
helm show chart ./charts/campus-web
helm show values ./charts/campus-web
helm dependency list ./charts/campus-web
helm template campus-web ./charts/campus-web \
  --namespace campus \
  --values values/common.yaml \
  --values values/staging.yaml
```

The team sees staging's replica count override the common value because its file is later. It also checks the rendered image, service account, probes, and resource requests. Reviewers compare those fields with policy and the application release record. If staging needs a different image tag, that value should be explicit and traceable rather than depending on a moving default.

For installation, use a named release, namespace, chart version, and ordered values files. For an existing release, use upgrade with the same explicit artifact identity.

```sh
helm upgrade --install campus-web ./charts/campus-web \
  --namespace campus \
  --create-namespace \
  --version 2.4.1 \
  --values values/common.yaml \
  --values values/staging.yaml \
  --wait --timeout 5m
```

For a chart repository, add the approved repository and refresh its index before searching. A version pin prevents a later repository update from changing what the command resolves. The team records the repository URL, chart version, values revision, and resulting release revision in the change ticket. It then verifies pods and a test request in the deployed namespace.

If a dependency needs an update, change its declared version deliberately and rebuild the packaged chart through the release process. Review the new dependency artifact and rendered output before deployment. Avoid running dependency updates during an emergency from an unreviewed workstation, because the resulting package may differ from the one already approved in source control.

### Diagnostic follow-up

The staging render uses the intended chart version, but the sidecar image differs from the value reviewed in the change. Inspect the ordered values files and command-line overrides, then compare the rendered manifest with the approved artifact. Later values inputs can replace earlier ones, and an unrecognized key can be ignored without changing the resource. Check the chart's supported values and schema where available; do not assume that a syntactically valid file changed the intended template. Record chart version, dependency identity, values revisions, and rendered output. If production uses an additional override, render that exact combination before promotion instead of assuming staging and production resolve the same configuration.

:::predict The rendered staging sidecar image differs from the reviewed value even though the chart version is pinned. What should be traced before deployment?
Inspect all values files in order, command-line overrides, supported chart keys, and dependency versions, then compare the rendered image with the approved artifact. Render the exact production inputs too; a pinned chart does not pin environment overrides.
:::

:::warning Common pitfalls
- **Confusing chart version with application version.** Check both metadata fields and the rendered image.
- **Assuming defaults are the effective configuration.** Account for every values file and command-line override.
- **Using an unpinned repository reference.** Set an explicit version for repeatable deployments.
- **Skipping dependency review.** Inspect dependency versions and their rendered resources.
- **Treating `helm template` as a live test.** Follow rendering with cluster and application health checks after deployment.
:::

:::exam-lens Exam focus
- Identify the roles of `Chart.yaml`, `values.yaml`, templates, and dependencies.
- Determine which override wins when multiple values files or flags set the same key.
- Explain why chart and application versions describe different things.
- Choose inspection and rendering steps before installing a release.
:::

## Summary

- A Helm chart packages metadata, defaults, templates, and optional dependencies.
- Effective values depend on ordered files and command-line overrides.
- Dependency changes can affect deployed resources and require review.
- Pin chart versions and record the full set of inputs used for a release.
- Local rendering improves review, while cluster checks establish runtime behavior.

A useful review also checks how a chart handles missing and unknown values. A typo such as `replicaCount` versus `replicas` may not fail rendering if the template simply ignores the unused key. Schema validation can reject unsupported shapes, but teams should still compare the values file with the chart documentation and rendered result. When a value is security-sensitive, verify that it does not appear in command output, release notes, or a generated manifest exposed to users. Treat rendered manifests as controlled operational artifacts.

For shared charts, document which settings are stable interfaces and which are implementation details. Consumers should avoid depending on an internal template name or resource label unless the chart promises that contract. A chart maintainer can then change internal templates while preserving supported values. This boundary reduces accidental coupling between departmental configuration and chart internals.
