---
id: cca-l-022
exam: cilium-cca
objective_ids:
- cilium-cca-installation-configuration-2
lang: en
title: Installing Cilium and validating the cluster
summary: Plan a Cilium installation with Helm, then verify agents, status, and connectivity before handing the cluster
  to workloads.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/installation/k8s-install-helm/
  title: Installation using Helm (Cilium)
  checked: '2026-12-13'
  expect:
  - Kubernetes must be configured to use CNI
  - Linux kernel >= 5.10
- url: https://docs.cilium.io/en/stable/operations/troubleshooting/
  title: Troubleshooting (Cilium)
  checked: '2026-12-13'
  expect:
  - An initial overview of Cilium can be retrieved by listing all pods
  - Cluster health
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A software team is bringing a new Kubernetes cluster into service for a customer portal. The infrastructure group created the control plane and nodes, but no network plugin has been installed. The release manager requires a repeatable installation, clear evidence that agents are healthy on every node, and a connectivity check before application teams receive access.
:::

## What you need to know

### Installation prerequisites and ownership

Cilium provides Kubernetes networking through the Container Network Interface. The cluster must be prepared to use a CNI plugin, and the Linux kernel must satisfy the requirements for the selected release. Confirm these conditions on every node pool, not just the first control-plane host. A mixed operating-system or kernel fleet can make an otherwise valid installation fail only on particular nodes. Check the current system requirements for the release you intend to deploy.

Choose the installation mechanism that fits the cluster's lifecycle. Cilium documents installation with Helm and also provides a Cilium CLI workflow. Helm offers explicit chart values and release tracking. The CLI provides a purpose-built command path for installation, status checks, and connectivity testing. Keep one mechanism as the owner of the release. A second manager can overwrite values or make the deployment difficult to diagnose.

Cilium's Helm chart can be installed from the traditional repository or from an OCI registry. The current guide recommends the OCI registry route and documents chart signature verification and digest pinning. For repeatability, select and record a specific chart version. The version supplied to Helm uses the chart version form without the container tag's leading `v`. Pinning prevents an unattended chart update from changing the deployment during a future install.

### Select the network model deliberately

The generic installation guide describes encapsulation, cluster-pool IPAM, and Kubernetes CRDs as the default configuration. IPAM determines how pod addresses are allocated. Datapath mode determines how node and pod traffic is forwarded. The appropriate combination depends on the cloud, routing fabric, and cluster configuration. A managed Kubernetes service may need settings that differ from generic instructions. Read the tab for the target platform and check how its node routes, pod CIDRs, and bootstrap behavior are configured.

A cluster should not be exposed to application workloads while the CNI is absent or only partly installed. Some platforms can hold new workloads until the network agent is ready. Others require a maintenance plan to avoid scheduling pods that cannot communicate. Understand the platform's behavior before adding Cilium, and preserve the ability to reach the control plane if the first rollout has a problem.

### Installation is not acceptance

A successful Helm command only shows that Helm submitted and tracked a release. It does not prove that every agent started or that nodes can communicate. Verify the Cilium pods across the cluster, inspect the Cilium status summary, and run the documented connectivity test for the chosen installation workflow. If a node fails, inspect that agent and its logs before repeating the entire install. Compare a healthy and unhealthy node to find common differences.

Connectivity tests are active probes. Run them in a permitted maintenance or staging environment and understand any test resources they create. A test passing demonstrates the tested paths under the test conditions. It does not prove every production application, policy, external route, or DNS dependency works. Add application-level checks appropriate to the release before accepting the cluster.

## How it works in practice

For a generic cluster, confirm the Kubernetes context and prerequisites, then install a pinned chart using the documented OCI path. The current stable guide may change, so use the version approved for the organization rather than copying an older version number blindly:

Set `CHART_VERSION` to the exact version from the approved release plan in this shell.

```sh
kubectl config current-context
helm install cilium oci://quay.io/cilium/charts/cilium \
  --version "${CHART_VERSION:?Set CHART_VERSION first}" \
  --namespace kube-system
```

This generic command uses chart defaults. It is not a suitable template for every managed platform. Select the corresponding platform instructions and values before installation. If the organization uses the traditional repository, add the documented chart repository and use the chart reference specified by that installation guide. Record the release name, chart version, source, values file, cluster context, operator, and maintenance ticket.

After Helm reports success, check Kubernetes and Cilium:

```sh
kubectl -n kube-system get pods -l k8s-app=cilium -o wide
cilium status
```

Look for an agent on each expected node, ready status, and restart counts that remain stable. Read the status output for component health and cluster reachability. If the command reports a problem, do not infer success from the Helm exit code. Use the actual Cilium pod name for deeper inspection:

```sh
kubectl -n kube-system exec cilium-abcde -- cilium-dbg status
kubectl -n kube-system logs --timestamps cilium-abcde
```

Run the connectivity test supported by the installed Cilium CLI release after the agent rollout is healthy. The CLI exposes the `cilium connectivity test` workflow. Consult its version-matched command help and documentation before running it, since tests can create temporary workloads and may take time. In a production cluster, obtain the normal change approval and confirm that test namespaces and resources are permitted. Save the result and cleanup status in the ticket.

If one agent is not ready, compare its node, pod events, and agent logs with a healthy peer. Check for the supported kernel, CNI setup, image availability, and selected platform values. Avoid repeatedly uninstalling and reinstalling while evidence is being collected. That can discard useful failure context and create additional disruption. Resolve the specific prerequisite or configuration issue, then allow the controller to converge and repeat status checks.

Acceptance should include a record of the intended network model, successful agent status, test outcome, and any remaining exceptions. For the portal, the release manager also asks the application owner to verify a DNS lookup and a request between permitted services. These checks complement the Cilium connectivity test because they exercise the actual workload's names, policies, and service dependencies.

### Installation and verification stages

| Stage | Evidence | Stop condition |
|---|---|---|
| Prerequisites | Kernel, CNI readiness, platform networking reviewed | Any node pool fails requirements |
| Install | Pinned chart and reviewed values recorded | Wrong context or unapproved values |
| Agent rollout | One ready Cilium agent per expected node | Missing, restarting, or unhealthy agent |
| Connectivity | Version-matched Cilium test completes | Test failure or uncleaned test resources |
| Acceptance | Application-specific path is verified | Required service path remains untested |

### Worked diagnostic: installation exit status is only one checkpoint

Helm reports that the approved chart release was submitted, but one expected Cilium agent is not ready while its peers are ready. The rollout is not accepted yet. Save the cluster context and release record, inspect the affected pod's events and agent logs, and compare its node's kernel and CNI prerequisites with a healthy node. Do not repeat installation as a substitute for diagnosis: that can change the evidence without resolving a node-specific prerequisite. After the issue is corrected through the release owner, verify an agent on every expected node, read Cilium status, and run the version-matched connectivity test in the approved environment. The test only supports the paths it exercises; keep the application owner's DNS and service request checks as a separate acceptance step.

```oca-lab
{
  "id": "cca-l-022-install-acceptance",
  "type": "branch",
  "title": "Decide whether an installation is ready",
  "prompt": "Use rollout evidence to choose the next safe acceptance step.",
  "start": "rollout",
  "nodes": {
    "rollout": {
      "prompt": "Helm reports success, but one expected Cilium agent is restarting while its peers are ready. What should happen next?",
      "choices": [
        {"label": "Repeat the install immediately so Helm can recreate all agents.", "verdict": "avoid", "outcome": "Discard useful failure context", "explain": "A repeated install is not a diagnosis and may obscure the node-specific evidence. Preserve the release and inspect the affected pod first."},
        {"label": "Keep the workload handoff paused, inspect the affected pod's events and logs, and compare its node prerequisites with a healthy peer.", "next": "acceptance", "verdict": "best", "outcome": "Diagnose the incomplete rollout", "explain": "The one-node discrepancy supports a scoped investigation before changing or repeating the release."}
      ]
    },
    "acceptance": {
      "prompt": "The issue is corrected through the release owner. Agents are ready on every expected node and Cilium status is healthy. What completes the acceptance evidence?",
      "choices": [
        {"label": "Run the approved, version-matched connectivity test, record its outcome and cleanup, then have the application owner verify the required DNS and service path.", "verdict": "best", "outcome": "Verify tested paths before handoff", "explain": "Agent health and status are separate from active connectivity and application acceptance. Keep the test's scope and temporary resources documented."},
        {"label": "Hand the cluster to application teams because the Helm command already returned success.", "verdict": "avoid", "outcome": "Skip active acceptance checks", "explain": "The install command and healthy agents do not prove the application's required path works. Complete the approved connectivity and application checks."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Cilium installation acceptance exercise."
}
```

:::predict Helm returns success, five expected Cilium agents are ready, and the sixth is still restarting. The release manager asks whether the cluster can be handed to workloads. What should the operator do before acceptance?
Do not accept it yet. Preserve the context and release details, inspect the affected pod's events and timestamped logs, and compare its node prerequisites with a healthy peer. After correcting the specific issue through the installation owner, verify agents and Cilium status again, then run the approved, version-matched connectivity test and application-level checks.
:::

:::warning Common pitfalls
- **Using an unpinned chart version.** Record the approved version so the installation can be reproduced.
- **Applying generic defaults to a managed platform.** Follow the platform-specific guide and validate its network assumptions.
- **Treating a successful Helm command as a healthy cluster.** Inspect every agent and Cilium status.
- **Skipping connectivity testing.** Run the appropriate supported test and record its outcome.
- **Running tests without checking their impact.** Confirm temporary resources and cleanup behavior first.
- **Mixing release managers.** Keep Helm or Cilium CLI as the documented owner of configuration.
:::

:::exam-lens Exam focus
- Identify the prerequisites for a Cilium installation.
- Recognize the generic documented datapath, IPAM, and datastore defaults.
- Describe a repeatable installation using a pinned chart release.
- Select pod status, Cilium status, and connectivity testing as separate verification steps.
- Troubleshoot an unhealthy agent at node scope before changing the full cluster.
:::

## Summary

- Check kernel and CNI prerequisites across all nodes before installing.
- Use the target platform's instructions to select datapath and IPAM values.
- Pin and record the chart version and installation owner.
- Verify agent pods and Cilium component status after installation.
- Run an authorized connectivity test and an application-specific acceptance check.
