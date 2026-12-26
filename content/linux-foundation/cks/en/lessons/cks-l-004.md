---
id: cks-l-004
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.2
lang: en
title: Remediate benchmark findings without losing configuration
summary: Trace a finding to its authoritative configuration, make a controlled change, and verify persistence after
  maintenance.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/setup-tools/kubeadm/implementation-details/
  title: kubeadm implementation details (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Kubeadm writes static Pod manifest files for control plane components
  - Most kubeadm commands support a --config flag
- url: https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-reconfigure/
  title: Reconfiguring a kubeadm cluster (Kubernetes)
  checked: '2026-12-13'
  expect:
  - main source of control plane configuration is the ClusterConfiguration object
  - Any changes to the KubeletConfiguration stored in /var/lib/kubelet/config.yaml will be overwritten on kubeadm
    upgrade
- url: https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/
  title: Upgrading kubeadm clusters (Kubernetes)
  checked: '2026-12-13'
  expect:
  - kubeadm-backup-manifests contains a backup of the static Pod manifest files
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
A university's platform team runs kubeadm control planes and receives a CIS finding about a control-plane argument. The engineer confirms the live static Pod manifest differs from the team's documented cluster configuration. A prior manual edit fixed the value, but a later maintenance operation restored the old setting. The change manager wants a durable source of truth, a safe rollout, and evidence that the value survives maintenance.
:::

## What you need to know

### Find the authoritative layer first

Kubernetes components can receive configuration from command-line flags, component configuration files, kubeadm configuration, service arguments, and distribution-specific management systems. A benchmark finding names a desired state, but it does not always identify the file your team should edit. Establish which component owns the setting and how the cluster is managed before changing anything.

In kubeadm clusters, control-plane components commonly run as static Pods. Kubeadm writes their manifests under `/etc/kubernetes/manifests`, where the kubelet watches for changes. These manifests are operational outputs, and directly editing one can take effect quickly. That does not make the edit durable. Kubeadm configuration and patch files may be the source used to regenerate those manifests during upgrades or other phases.

Kubelet settings have a similar persistence issue. Kubeadm stores cluster-wide `KubeletConfiguration` data in a ConfigMap and writes node-local configuration to `/var/lib/kubelet/config.yaml`. Kubernetes documentation warns that kubeadm upgrade can replace that local file with the ConfigMap contents. The reconfiguration guide describes ways to persist node-specific settings, including flags in `/var/lib/kubelet/kubeadm-flags.env` or updating the local file after upgrade. The correct method depends on the setting and operational model. Check the current guide for the cluster version before acting.

Managed Kubernetes services add another boundary. Provider APIs or settings pages may be the only supported configuration interface for control-plane values. A tenant should not attempt to mutate provider-owned hosts. Identify whether the benchmark check is provider-managed, customer-configurable, or shared. Use the provider's supported remediation and escalation path.

### Plan for control-plane availability

A control-plane static Pod is different from an ordinary Deployment. The kubelet directly manages it from a local manifest, so changing the file can restart the component. A syntax error, invalid flag, incorrect certificate path, or incompatible option may keep it from starting. A change to the API server can affect all API clients. A change to etcd can affect cluster data availability. Treat each remediation as a potentially service-impacting operation.

Before the change, confirm cluster health, redundancy, access to the affected node, recovery procedure, and current backups. Review the exact component version and its accepted flag or configuration field. Capture the existing configuration in the protected change record. Do not publish the file if it contains credentials or private keys. For a multi-control-plane cluster, follow the documented rollout order and health checks for the distribution.

A rollback plan must restore a known-good configuration and state how to confirm the component has recovered. For kubeadm upgrades, Kubernetes documents backups of static Pod manifests under a kubeadm backup directory. These are useful recovery artifacts, but they do not replace an independent backup policy or a tested recovery process. Verify that backups are present and readable before a planned high-impact change.

### Use a change record that connects evidence to state

A good remediation links the benchmark finding to the source file or provider setting, the change request, reviewer approval, execution record, and post-change assessment. Keep the finding identifier stable so a later report can show whether it was fixed, accepted with a compensating measure, or remains open. Record the component and node affected, because similarly named settings may differ by node role or version.

Avoid a broad batch of unrelated hardening changes. If an API server setting, kubelet configuration, and etcd access control are all changed together, a failure becomes harder to diagnose. Group changes by dependency and rollback path. After each controlled change, check component health and user-facing behavior before moving to the next item.

### Compare configuration paths

| Configuration path | Suitable use | Persistence concern |
|---|---|---|
| Direct static Pod manifest edit | Emergency or carefully controlled immediate repair | Kubeadm regeneration can replace the edit |
| kubeadm configuration and patch files | Durable kubeadm-managed control-plane customization | Patch files must remain available for future upgrade operations |
| Kubelet local configuration or flags | Node-specific kubelet behavior | Upgrade may restore cluster-wide configuration; follow the current guide |
| Provider configuration interface | Managed control-plane settings | Only supported provider controls can change provider-owned components |

## How it works in practice

The team confirms the affected cluster uses kubeadm, records its version and current health, and identifies the specific benchmark check. They inspect the current kubeadm configuration and the generated manifest, then compare the flagged argument with the component's supported documentation. They also check whether another automation system owns the file. If so, that system's source must be corrected as part of the change.

The change request includes a narrowly scoped patch, a maintenance window, a peer reviewer, expected component behavior, and rollback steps. The engineer protects the configuration because manifests or kubeconfigs can include sensitive paths or embedded authentication material. For a kubeadm-managed control-plane adjustment, the team updates its durable configuration and associated patch source, then applies the documented procedure for the cluster version.

```sh
# On a kubeadm control-plane node, inspect the generated component manifest.
sudo ls -l /etc/kubernetes/manifests
sudo sed -n '1,200p' /etc/kubernetes/manifests/kube-apiserver.yaml

# Inspect kubeadm's stored cluster configuration without changing it.
kubectl -n kube-system get configmap kubeadm-config -o yaml
```

These commands are read-only inspection examples. Restrict access to their output and redact sensitive values before attaching excerpts to a ticket. The actual change should use the cluster's established configuration management and the current kubeadm documentation. Do not paste an example flag into a manifest without confirming the flag is supported by that Kubernetes release.

During the window, the engineer applies one change and watches the component status, node conditions, and relevant control-plane logs. They verify that the API remains reachable from the approved administrative path and check dependent control-plane components. If health checks fail, they follow the rollback plan and stop further changes. Once stable, they rerun the specific benchmark check and inspect its evidence rather than relying only on a green summary.

The team then schedules a persistence check during its next maintenance rehearsal. It verifies that the durable kubeadm configuration still contains the approved value and that an upgrade rehearsal will preserve it. Since kubeadm may overwrite certain node-local settings, the team explicitly checks the local file and flags after the rehearsal. The final change record includes the post-change report, configuration revision, reviewer, and any remaining exceptions.

:::warning Common pitfalls
- **Editing a generated manifest as the final fix.** Update the durable configuration source and confirm how the distribution regenerates files.
- **Applying an unfamiliar flag.** Verify it against documentation for the deployed component version before rollout.
- **Changing several controls in one window.** Separate changes so failures can be diagnosed and rolled back cleanly.
- **Assuming a successful restart means the setting is correct.** Recheck runtime behavior and the benchmark evidence.
- **Forgetting upgrade behavior.** Test that maintenance will not overwrite the approved local setting.
- **Exposing configuration in tickets.** Store sensitive files securely and attach only necessary redacted evidence.
:::

:::exam-lens Exam focus
- Trace a failed component check to the configuration layer that actually controls it.
- Distinguish durable kubeadm inputs from generated static Pod manifests.
- Explain why component configuration changes can affect cluster availability.
- Verify both the immediate result and persistence after maintenance.
:::

## Case evidence and resolution

A remediation ticket should name the finding, the expected secure state, the configuration owner, the maintenance window, the verification method, and the rollback point. Before editing a kubeadm-managed configuration, save the current file securely and identify whether a manifest or configuration source will recreate it. A direct edit can appear successful while a controller, package update, or node replacement restores the prior state. Apply the smallest supported change, then inspect both the active process configuration and the durable source of truth. Repeat the benchmark check that produced the finding, but also run a service health check so the control-plane component remains available. If the result differs from the intended state, stop and compare the rendered configuration with the approved input. This evidence helps distinguish a failed edit from a stale scanner result and makes rollback deliberate rather than improvised.

:::predict A control-plane setting passes immediately after a file edit but returns to its former value after the next maintenance cycle. What should the administrator investigate?
Trace the setting to its persistent kubeadm or configuration-management source, update that authoritative input through change control, and verify the rendered state after reconciliation. A transient file edit does not establish durable remediation.
:::

```oca-lab
{
  "id": "cks-l-004-benchmark-remediation-branch",
  "type": "branch",
  "title": "Make a benchmark fix durable",
  "prompt": "Use the case evidence to choose a controlled administrative response.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "A kubeadm benchmark finding returns after maintenance. The original remediation edited a live configuration file.",
      "choices": [
        {
          "label": "Repeat the live edit and suppress the scanner result.",
          "verdict": "avoid",
          "outcome": "The next maintenance run can undo the edit.",
          "explain": "Suppressing the finding hides recurrence while the managed value stays unchanged."
        },
        {
          "label": "Trace the setting to the persistent approved configuration source and update it through change control.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The fix can survive reconciliation.",
          "explain": "Maintenance can regenerate the file. Find which managed input supplies that setting before approving an edit."
        }
      ]
    },
    "verify": {
      "prompt": "The durable source has changed. What evidence closes the change?",
      "choices": [
        {
          "label": "Close once the configuration management job reports success.",
          "verdict": "avoid",
          "outcome": "The effective setting is unknown.",
          "explain": "A job can complete against the wrong inventory or leave a stale generated file. Check the affected node."
        },
        {
          "label": "Verify rendered state after reconciliation, rerun the relevant benchmark check, and check control-plane health.",
          "verdict": "best",
          "outcome": "The change record covers compliance and availability.",
          "explain": "Compare the rendered value with the benchmark and verify that the control plane still responds after reconciliation."
        }
      ]
    }
  },
  "trademark": "Kubernetes is a registered trademark of The Linux Foundation in the United States and other countries. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

## Summary

- Determine who owns a setting before changing a failed benchmark item.
- Kubeadm-generated manifests and local kubelet settings can be replaced during maintenance.
- Use a reviewed, scoped change with explicit health checks and rollback steps.
- Rerun the relevant assessment and retain evidence of both runtime and durable state.
- Managed service controls must follow the provider's supported configuration path.
