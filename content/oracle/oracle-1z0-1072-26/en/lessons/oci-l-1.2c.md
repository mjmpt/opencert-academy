---
id: oci-l-1.2c
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-1.2]
lang: en
title: "Operating instances with OS Management Hub, Cloud Agent plugins, and maintenance events"
summary: "Manage Oracle Cloud Agent plugins, patch fleets with OS Management Hub, and handle live migration and reboot migration during OCI infrastructure maintenance events."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/manage-plugins.htm
    title: "Oracle Cloud Agent (Oracle)"
    checked: 2026-12-30
    expect: ["Oracle Cloud Agent"]
  - url: https://docs.oracle.com/iaas/Content/os-management/home.htm
    title: "OS Management (Oracle)"
    checked: 2026-12-30
    expect: ["OS Management"]
  - url: https://docs.oracle.com/iaas/Content/Compute/References/infrastructure-maintenance.htm
    title: "Instance Maintenance (Oracle)"
    checked: 2026-12-30
    expect: ["Instance Maintenance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Patch backlog and an upcoming host maintenance notice
A platform operations team receives two alerts on the same Tuesday. Security auditors flagged 40 Oracle Linux instances that missed last month's kernel updates because manual `dnf` runs were skipped, and OCI posted an infrastructure maintenance notice for a physical host running two DenseIO database VMs due in 14 days. The team needs automated OS patching and a controlled way to relocate the database VMs during an approved Sunday window.
:::

## Oracle Cloud Agent and plugin management

**Oracle Cloud Agent** is a lightweight software daemon pre-installed on OCI platform images (Oracle Linux, Ubuntu, Windows Server) that manages host-level plugins without requiring inbound SSH access. Through the **Oracle Cloud Agent** tab on an instance details page (or via the OCI CLI and API), administrators enable, disable, and check the status of individual plugins.

Common Oracle Cloud Agent plugins include:

- **Compute Instance Monitoring**: Collects OS-level metrics such as CPU, memory, and disk utilization and sends them to the OCI Monitoring service.
- **OS Management Hub Agent**: Registers OCI Compute instances with **OS Management Hub** to run scheduled patching, software source management, and package queries.
- **Bastion**: Allows the OCI Bastion service to establish temporary, IAM-authorized SSH or port-forwarding sessions to instances in private subnets.
- **Vulnerability Scanning**: Runs host-based CVE and configuration checks for the OCI Vulnerability Scanning service.
- **Custom Logs Monitoring**: Streams host log files into OCI Logging.

Each plugin reports one of four operational states: **`RUNNING`**, **`STOPPED`**, **`NOT_SUPPORTED`**, or **`INVALID`**. If a plugin reports `NOT_SUPPORTED`, check whether the guest OS version or image supports that plugin. If a required plugin such as `OS Management Hub Agent` is `STOPPED`, verify that the plugin is enabled in the instance's `agent_config` and that the instance's subnet or service gateway allows outbound connectivity to OCI service endpoints.

When troubleshooting Oracle Cloud Agent on an Oracle Linux host, administrators can inspect the local daemon directly via `systemctl status oracle-cloud-agent` and review plugin logs under `/var/log/oracle-cloud-agent/`. Keep in mind that disabling a plugin in the instance's `agent_config` prevents OCI services from reaching that capability even if the daemon is running locally, while enabling the **Bastion** plugin lets engineers remove jump hosts completely and rely on IAM policies plus ephemeral SSH session keys.

## OS Management Hub (formerly OS Management)

The legacy OCI **OS Management** service reached end of life in April 2025 and was succeeded by **OS Management Hub**. Both the exam guide and older documentation reference OS Management concepts, while current OCI deployments use **OS Management Hub** as the centralized patch and package lifecycle service.

OS Management Hub lets administrators manage software updates across three environments from one console:

1. **OCI Compute instances**: Managed through the **OS Management Hub Agent** plugin inside Oracle Cloud Agent (requires Oracle Cloud Agent version 1.40 or later). On Oracle Linux, the plugin uses `sudo` permissions to apply updates; on Windows instances, it uses the `OCAOSMH` virtual service account.
2. **On-premises and third-party cloud hosts**: Managed through the **Management Agent Cloud Service (MACS)** with the OS Management Hub plugin enabled, rather than Oracle Cloud Agent.
3. **Private-subnet fleets**: Use an OS Management Hub **Management Station** acting as a local software repository mirror and proxy so private instances do not need direct public internet access to download RPMs or patches.

With OS Management Hub, you group instances into **managed instance groups**, attach approved **software sources** (base OS channels, security errata, or custom repositories), and schedule recurring update jobs with maintenance windows. Using **lifecycle stages** (such as `dev`, `test`, and `prod`), you promote tested package versions sequentially across environments instead of patching production immediately when upstream packages publish.

Beyond routine RPM or Windows updates, OS Management Hub lets security teams audit installed package inventories across compartments and verify CVE patch compliance without running ad-hoc SSH loops. When an autonomous or scheduled profile attaches to a compartment, newly launched instances automatically register into their assigned lifecycle stage and receive approved updates on the next maintenance window.

:::warning Missing IAM dynamic group or service access
Installing or enabling the OS Management Hub plugin on an instance is not enough on its own. Instances must also belong to an IAM **dynamic group** granted permission to communicate with OS Management Hub, and private instances need network reachability to OCI service endpoints or a Management Station.
:::

## Infrastructure maintenance: live migration vs reboot migration

Even though cloud instances feel purely virtual, every VM and bare metal instance runs on physical servers that periodically require firmware updates, power repairs, or hardware replacement. OCI communicates upcoming physical host maintenance through Console notifications, instance attributes, OCI Events, and the **`oci_compute_infrastructure_health`** metric namespace (`instance_status` and `maintenance_status`).

Depending on the instance shape and hardware event, OCI handles maintenance in one of two primary ways:

| Maintenance method | Workload impact | Supported shapes | Customer control |
|---|---|---|---|
| **Live migration** | Minimal to no disruption; VM keeps running | Supported standard VM shapes | Automated transparently by OCI |
| **Reboot migration** | Brief downtime while instance stops and restarts on healthy host | Bare metal, DenseIO (local NVMe), GPU, or VMs where live migration is not possible | Usually 14 to 16-day notice; customer can trigger early with `REBOOTMIGRATE` |

During **live migration**, OCI copies the running VM's memory and state across the internal network to a healthy physical host with minimal to no workload interruption. If live migration is unavailable (for example, on shapes with locally attached NVMe disks such as DenseIO, GPU shapes, or bare metal instances, or during certain hardware failures), OCI schedules a **reboot migration**.

For planned reboot migrations, OCI typically provides a **14 to 16-day advance notice** showing the scheduled maintenance due date. Instead of waiting for the automated cutoff time during business hours, administrators use **Customer-Managed VM Maintenance** to trigger the reboot migration proactively during an approved change window.

:::predict Predict before checking: an instance using `VM.DenseIO.E4.Flex` with local NVMe storage receives a 15-day infrastructure maintenance notice. Can OCI live migrate the instance without rebooting, and how should the admin avoid daytime downtime?
No. Local NVMe (DenseIO) shapes cannot undergo standard live migration and require a **reboot migration**. To avoid daytime downtime, the administrator should trigger a proactive **`REBOOTMIGRATE`** action (via Console or CLI) during an approved off-hours maintenance window before the scheduled due date.
:::

## Checking agent plugins and triggering proactive migration with CLI

The commands below inspect an instance's Oracle Cloud Agent plugin configuration and proactively initiate a reboot migration during an approved maintenance window:

```bash
# Inspect Oracle Cloud Agent plugin status on an instance
oci compute instance get \
  --instance-id ocid1.instance.oc1.phx.exampledb01 \
  --query 'data."agent-config"'

# Proactively trigger a reboot migration during an approved change window
oci compute instance action \
  --instance-id ocid1.instance.oc1.phx.exampledb01 \
  --action REBOOTMIGRATE
```

Wait until `lifecycle-state` returns to `RUNNING` and verify application health checks before closing the maintenance window. If a scheduled maintenance action fails to move a bare metal instance cleanly, consult the `oci_compute_infrastructure_health` metrics and instance maintenance history to confirm whether OCI replaced or rebuilt the underlying host.

To automate team awareness before a reboot migration deadline arrives, create an **OCI Events** rule matching Compute infrastructure maintenance events and route it to **OCI Notifications** (email, Slack, or PagerDuty webhook). For redundant tiers distributed across multiple fault domains or availability domains, sequence proactive `REBOOTMIGRATE` actions one node at a time after draining active load balancer connections so the remaining healthy nodes continue serving production traffic with zero customer-facing downtime.

:::exam-lens Operational continuity checks for oci-1.2
Expect questions on `1Z0-1072-26` to connect three operational tools: enabling **Oracle Cloud Agent** plugins without SSH, using **OS Management Hub** (with Management Stations for private subnets or MACS for non-OCI servers), and choosing proactive **`REBOOTMIGRATE`** when an instance shape with local NVMe or dedicated hardware cannot use automated **live migration**.
:::
