---
id: kca-l-012
exam: kca
objective_ids:
- kca-3.1
lang: en
title: Evaluate policies with the Kyverno CLI
summary: Apply policies to local resource manifests and choose deliberately when to evaluate a cluster.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/subprojects/kyverno-cli/
  title: Kyverno CLI (Kyverno)
  checked: '2026-12-13'
  expect:
  - designed to validate and test policy behavior to resources prior to adding them to a cluster
  - kyverno apply /path/to/policy.yaml --resource /path/to/resources.yaml
- url: https://kyverno.io/docs/guides/applying-policies/
  title: Applying Policies (Kyverno)
  checked: '2026-12-13'
  expect:
  - checks for policy compliance of resource manifests before they are committed to version control
  - Kyverno runs as a dynamic admission controller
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

:::brief Scenario
A software delivery team is preparing a Deployment manifest for a payments service. A policy requires an approved image registry and a resource request, but the test cluster is shared with another team. The release engineer needs to evaluate the candidate YAML without changing cluster state, then decide when a cluster-backed check is justified.
:::

## What you need to know

### The CLI evaluates policy behavior before deployment

The Kyverno CLI is designed to validate and test policy behavior against resources before adding them to a cluster. Teams can put it in a continuous integration pipeline to check manifests before they are committed or applied. The CLI is a purpose-built binary from the Kyverno codebase. It is distinct from the Kyverno container image that runs as a Pod inside a target cluster.

This distinction helps separate two execution settings. Local evaluation reads policy and resource files supplied to the command. Cluster evaluation uses the current Kubernetes context when the `--cluster` option is specified. The first is useful for repeatable pre-merge checks because it can run against files in the pipeline checkout. The second can be necessary when evaluation depends on cluster resources or context. It also requires careful selection of the context and suitable authorization.

### `apply` is an evaluation command

The `kyverno apply` command evaluates supported policies against resource manifests. The CLI documentation includes Kyverno policies and supported Kubernetes admission policy types. A local command names the policy and the resource file. The result tells you how those inputs evaluate together. Depending on policy behavior, the CLI can also show mutations or generate policy reports for supported types.

Local application does not mean creating the resource in Kubernetes. It evaluates a file. This is a valuable boundary for defensive administration: a pipeline can check proposed workload definitions without sending them to an API server. A policy result is only as representative as the inputs and context provided. If a policy depends on cluster data, external registry access, or context resources, determine whether the local run has those inputs or whether another validation path is required.

The CLI also supports a `--cluster` mode. In that mode, the command evaluates policies against resources in the current Kubernetes context. The current context therefore becomes a critical input. A safe operator checks the configured context and namespace assumptions before executing a cluster-backed command. Do not infer the destination from the terminal prompt or the repository branch name. A kubeconfig can contain multiple contexts, and a wrong selection may query an unintended environment.

### Results support triage, not blind approval

CLI output reports evaluation outcomes such as pass, fail, warn, error, and skip in documented examples. A failure means a policy did not accept the resource under the supplied evaluation. A warning can represent an audit-style result depending on policy settings. An error can mean evaluation was not completed as expected, for example because a needed input or resource could not be loaded. A skip indicates that a rule did not run for that resource. Read the detailed result and identify the policy, rule, resource, and reason before deciding what to change.

A green output does not certify the full deployment. It establishes a result for the specified policy set and resource set, under the CLI's evaluation context. It does not prove that the API server will accept unrelated fields, that runtime behavior is healthy, or that cluster admission configuration is correct. Keep policy evaluation in its proper place among schema checks, unit tests, deployment review, and post-deployment monitoring.

| Evaluation path | Inputs | Common use | Operational caution |
|---|---|---|---|
| Local `kyverno apply` | Policy files and resource manifests | Pre-commit or CI checks | Ensure required context and external data are represented |
| Cluster `kyverno apply --cluster` | Policy inputs plus current cluster context | Check against cluster resources | Confirm context and access before execution |
| `kyverno test` | Test folder and expected results in `kyverno-test.yaml` | Regression tests for policies | A test suite checks only its defined cases |
| Admission controller | API server request and installed policies | Enforce policy during resource admission | Validate controller and webhook health separately |

### Keep policy checks reproducible

A stable pipeline pins or otherwise controls the CLI version, stores policy and resource fixtures with the change, and records the command and result. If a policy changes, run the same fixtures against the updated rule and inspect differences. A focused policy test can make an expected pass or failure explicit. For example, a test suite might include one allowed image and one disallowed registry image. This guards against a change that accidentally weakens the requirement.

The `kyverno test` command reads test cases from a local folder or remote Git repository and compares expected results declared in a test manifest with actual results. That is complementary to `apply`: `apply` evaluates the supplied resources, while `test` runs the defined cases and checks the expected outcome. Neither automatically proves coverage of every workload shape. Add cases for meaningful boundaries and maintain the fixtures when policy intent changes.

## How it works in practice

Suppose a repository contains `policies/approved-image.yaml` and `manifests/payments.yaml`. The pipeline can run the CLI against those files before deployment:

```sh
kyverno apply policies/approved-image.yaml \
  --resource manifests/payments.yaml
```

The command evaluates the policy against the manifest and prints a result. If the result fails, inspect the detailed output, identify the matching rule, and compare the reported field with the policy requirement. Correct the manifest or policy only through the normal review process. Do not weaken the rule merely to make the pipeline green. Add a fixture for the rejected case if the policy is intended to keep rejecting that input.

For a policy test suite, keep `kyverno-test.yaml` and its fixtures in a dedicated directory and invoke:

```sh
kyverno test ./tests/approved-image
```

The test manifest describes expected results. A regression run can reveal whether a policy edit changed the outcome of an allowed or rejected workload. Review failures as changes in behavior, not as noise to suppress. If no test cases are found, the CLI has a `--require-tests` option that can make absence of tests an error in a pipeline.

When a check must use the cluster, first inspect the selected context through the team's standard kubeconfig process. Then use an explicit context if required by the runbook:

```sh
kyverno apply policies/approved-image.yaml \
  --cluster \
  --context staging-west
```

The cluster mode evaluates against the current context, and an explicit context removes ambiguity for this command. It is still important to verify that the named context refers to the intended cluster and that the caller has the appropriate permissions. Treat cluster evaluation as a read-oriented validation step unless the exact command and policy behavior are understood. For ordinary manifest gating, prefer local inputs so a CI run does not depend on mutable cluster state.

A useful pipeline record includes the CLI version, repository revision, policy paths, resource paths, evaluation mode, context name when applicable, and result. Avoid recording kubeconfig contents or credentials. On a failure, keep the failing fixture and diagnostic with the code review so another operator can reproduce it.

:::predict A pull request runs local policy evaluation and reports one denied Deployment. Evidence: the input file contains the new object, the local policy directory is pinned to the reviewed commit, and the CI job has no cluster credentials. A reviewer says the cluster webhook must be down. Which conclusion does the evidence support?

The evidence supports a local policy evaluation result, not a webhook outage. The command evaluated files in the repository without cluster credentials, so it cannot establish live webhook health. First inspect the denied resource and matching rule, then confirm the expected scope and local CLI version. If live admission is in question, use a separately authorized cluster health check and inspect the deployed policy and webhook status through the normal operations process. Keep the local finding actionable by linking the exact resource and rule. Do not add credentials to the pull request job simply to turn a local check into a cluster check.
:::

:::warning Common pitfalls
- **Assuming local `apply` creates or updates resources.** It evaluates supplied inputs; deployment remains a separate operation.
- **Running `--cluster` without checking the context.** Confirm the destination before a context-dependent evaluation.
- **Treating a pass as complete release approval.** It covers the evaluated policies and resources, not the whole runtime system.
- **Ignoring errors and skips.** A policy may not have been evaluated successfully for every intended resource.
- **Testing only positive cases.** Include representative rejected inputs so policy regressions are visible.
- **Using a moving CLI version in CI.** Control the binary version so a result can be reproduced and compared.
:::

:::exam-lens Exam focus
- Select `kyverno apply` for policy evaluation against local resource files.
- Recognize `--cluster` as evaluation against resources in the current Kubernetes context.
- Explain how CLI checks fit into CI and GitOps workflows before cluster deployment.
- Distinguish applying a policy for evaluation from creating a workload in Kubernetes.
- Interpret results in light of the supplied policies, resources, and context.
:::

## Summary

- The Kyverno CLI checks policy behavior against resource inputs before deployment.
- Local `apply` evaluates files without requiring that the workload be admitted to a cluster.
- `--cluster` uses the selected Kubernetes context, which must be verified.
- `kyverno test` compares declared expectations with actual results from test cases.
- A CLI pass is evidence about the evaluated inputs, not a guarantee of application health.
