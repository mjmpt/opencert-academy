---
id: kca-l-006
exam: kca
objective_ids:
- kca-2.1
lang: en
title: Install and configure Kyverno with Helm
summary: Plan a version-aware Helm installation and verify Kyverno components and namespace choices.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/installation/installation/
  title: Installation (Kyverno)
  checked: '2026-12-13'
  expect:
  - Helm and YAML manifest
  - Kyverno must always be installed in a dedicated Namespace
  - Chart and Kyverno application versions are different
- url: https://kyverno.io/docs/installation/scaling/
  title: Scaling Kyverno (Kyverno)
  checked: '2026-12-13'
  expect:
  - Horizontal scaling refers to increasing the number of replicas
  - sizing a Kyverno installation based solely upon Node or Pod count is often not appropriate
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
A regional retailer is adding policy admission checks to its Kubernetes production cluster. The operations ticket requests Helm installation, but the draft command uses the application version as the chart version and places Kyverno in the shared system namespace. The change reviewer must correct the release selection, choose a dedicated namespace, and plan controller settings that match the cluster's availability needs.
:::

:::predict KCA case: A Helm change reports success, but Kyverno policy requests fail intermittently in the target cluster. Evidence: the release is in namespace kyverno, the chart version is pinned, two admission replicas are configured, and the Service currently has only one ready endpoint while one pod is restarting. What should the administrator inspect before increasing replica counts?
Inspect pod readiness, restart reason, events, and controller logs, then verify how the Service endpoints change as the failing pod recovers. Two configured replicas do not establish that two endpoints are ready. The current evidence points to a health or scheduling issue that more replicas may not solve. Compare chart values with the pinned release and review resource pressure before modifying sizing. Confirm webhook reachability in the change environment before enabling additional enforcing policies.
:::

## What you need to know

### Helm chart and application release

Kyverno supports installation through Helm and YAML manifests. The Helm chart is the recommended and flexible method for production because it exposes configuration options and includes the Kubernetes resources required for the installation. Helm manages a release of chart resources. The Kyverno application version is a distinct version embedded in that chart. A chart version and application version can have different numbering, so never assume that the same version string selects both.

Before a change, identify the Kubernetes version, the Kyverno release you intend to run, and the matching chart release. Consult Kyverno's release and compatibility documentation, then select a chart whose `appVersion` matches the intended Kyverno version. Pin the chart version in the install or upgrade command. This makes the change reviewable and repeatable. For a prerelease, explicitly select its published chart version and check the `appVersion`; relying on a generic development selector may select a different prerelease than expected.

Kyverno must run in its own dedicated namespace. Do not place it beside unrelated applications or in a system namespace such as `kube-system`. This boundary makes ownership and resource review clearer. It also affects webhook namespace selectors and recovery choices, so inspect version-specific values before changing exclusions. An exclusion can make recovery easier in some failure scenarios, but it means requests for excluded resources are not sent to Kyverno for policy evaluation. Treat this as a deliberate security and operability decision.

### Installation components

A standard installation includes separate deployments and supporting Kubernetes objects. The admission controller is required. It handles webhook callbacks from the API server for policy processing, including validation and mutation. Other controllers support background processing, reports, and cleanup. Which components are enabled depends on the chosen chart configuration and features in use. Review the chart values for the exact release instead of carrying forward assumptions from another version.

Kyverno also needs services for webhook requests and metrics, service accounts, configuration, secrets, RBAC roles and bindings, webhook configurations, and custom resource definitions. The RBAC permissions should align with each controller's responsibilities. A successful Helm command is not enough to prove the installation is ready. Verify the release status, deployments, pods, webhook availability, and the expected CRDs. Confirm that cluster requests can reach the admission service before enabling policies that enforce changes.

### Availability and sizing

The controllers run as separate deployments, so high availability is configured per controller. Multiple replicas for the admission controller support availability for admission processing. Other controllers may need different replica settings based on their work. Replica count alone does not guarantee more throughput or better performance in every case. Kyverno's workload depends on which policies match which resources and how much processing those policies require. A wildcard policy can cause many operations across resource types to be evaluated, while no matching policy means those requests are not sent to Kyverno.

For production, choose a high availability configuration that matches the platform's recovery requirements, then test it in that environment. Set resource requests and limits based on observed behavior. The scaling guide recommends testing in the target environment and cautions that pod count alone is not a reliable sizing basis. Record the assumptions behind the values so future operators can revise them from metrics and workload changes.

| Installation choice | Suitable use | Important control |
|---|---|---|
| Helm chart | Production and configurable deployments | Pin a chart release and check its application version |
| Tagged YAML manifest | Direct manifest based installation | Use a tagged release manifest, not an unreviewed branch |
| Main branch testing manifest | Short-lived experiments | Do not use for production |

## How it works in practice

The change owner adds the Kyverno repository and refreshes the local Helm repository metadata. The owner selects the chart version only after checking the matching Kyverno application version and Kubernetes compatibility. The official installation example uses this command pattern:

```sh
helm repo add kyverno https://kyverno.github.io/kyverno/
helm repo update
helm install kyverno kyverno/kyverno \
  --version 3.10.0 \
  --namespace kyverno \
  --create-namespace
```

The version shown is an example from the current installation documentation, not a timeless recommendation. That page pairs chart version `3.10.0` with Kyverno `v1.20.0`. In another change window, select the intended supported release and verify the corresponding chart metadata before running the command. Do not paste the example version without checking compatibility.

For a highly available example, the installation documentation configures controller replicas with chart values:

```sh
helm install kyverno kyverno/kyverno \
  --version 3.10.0 \
  --namespace kyverno \
  --create-namespace \
  --set admissionController.replicas=3 \
  --set backgroundController.replicas=2 \
  --set cleanupController.replicas=2 \
  --set reportsController.replicas=2
```

These are illustrative settings. The team should review the release-specific chart README and decide which optional controllers it needs. In a production repository, store reviewed values in a version-controlled file instead of accumulating opaque command-line overrides. This gives reviewers a compact diff and helps GitOps tools apply the same settings consistently.

Before installation, the owner checks the target context and namespace. Afterward, use Helm and Kubernetes inspection commands to confirm the installed release and components:

```sh
helm status kyverno --namespace kyverno
kubectl get deployments,pods,services -n kyverno
kubectl get crds | grep kyverno
```

The final command is a human inspection aid, not a readiness test by itself. Check deployment readiness and logs, confirm webhook service endpoints, and exercise an approved nonproduction policy test. If the admission controller is unavailable, an enforcing webhook can affect cluster operations. Plan how the team will recover before enabling broad policies.

If the organization chooses a YAML manifest rather than Helm, obtain it from a tagged Kyverno release. The installation guide states that only YAML manifests from a tagged release are supported. The manifest method can be appropriate for a constrained workflow, but Helm remains the recommended production method because of its configuration flexibility. An experimental manifest from the development branch is for testing only.

```oca-lab
{
  "id": "kca-006-branch",
  "type": "branch",
  "title": "Diagnose Helm readiness before changing Kyverno capacity",
  "start": "endpoint-check",
  "nodes": {
    "endpoint-check": {
      "prompt": "The Helm release is pinned in namespace kyverno and configures two admission replicas. One pod restarts and the Service exposes one ready endpoint. What should be examined first?",
      "choices": [
        {
          "label": "Read the restarting pod events and logs, then check readiness and endpoint changes.",
          "outcome": "The active failure evidence is investigated.",
          "verdict": "best",
          "explain": "Configured replicas do not equal ready endpoints. Establish why a pod is unhealthy before sizing.",
          "next": "release-check"
        },
        {
          "label": "Immediately double all controller replica counts and rerun Helm.",
          "outcome": "Capacity changes may obscure the health issue.",
          "verdict": "avoid",
          "explain": "The evidence identifies a restarting pod, not a demonstrated shortage of replicas."
        }
      ]
    },
    "release-check": {
      "prompt": "Events show the restarting pod is failing its readiness probe after a release-specific values change. The chart version is pinned. What is the safest next action?",
      "choices": [
        {
          "label": "Compare the changed values with the pinned chart documentation, correct the readiness cause in staging, and verify two ready endpoints.",
          "outcome": "The release-specific health issue is addressed and checked.",
          "verdict": "best",
          "explain": "Use the chart documentation for that exact version and confirm service readiness before relying on admission."
        },
        {
          "label": "Disable the Kyverno webhook so requests always proceed while leaving the unhealthy release unchanged.",
          "outcome": "Policy evaluation is bypassed without resolving the fault.",
          "verdict": "avoid",
          "explain": "Changing webhook behavior can weaken controls and does not repair controller readiness."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Confusing chart and application versions.** Check the chart metadata and confirm that its `appVersion` is the intended Kyverno release.
- **Installing into a shared namespace.** Create and use a dedicated `kyverno` namespace.
- **Applying example values without reviewing defaults.** Inspect the chart README for the exact pinned release.
- **Assuming more replicas always improve throughput.** Measure policy workload and controller behavior in the target environment.
- **Using a development branch manifest in production.** Select a tagged, supported release artifact.
- **Declaring success after Helm returns.** Verify controller readiness, services, CRDs, and webhook operation.
:::

:::exam-lens Exam focus
- Explain why Helm is the recommended production installation method.
- Identify the dedicated namespace requirement and version matching step.
- Distinguish the required admission controller from optional supporting controllers.
- Select replica settings as a controller-level availability decision.
- Recognize that chart defaults and compatibility are release-specific.
:::

## Summary

- Kyverno uses a Helm chart version that can differ from its application version.
- Production installations belong in a dedicated namespace and should use a reviewed chart release.
- The admission controller is required; other controllers provide distinct capabilities.
- Availability settings are per controller and should reflect workload and recovery needs.
- Verify the release, deployments, services, CRDs, and webhook behavior after installation.
