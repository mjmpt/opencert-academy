---
id: vvfadm-l-4.1
exam: vmware-vvf-admin
exam_version: "2V0-16.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vvf-admin-4.1]
title: "Deploy and configure a VMware vSphere Foundation environment"
summary: Plan deployment pathways, hardware readiness, vCenter setup, cluster creation, and baseline configuration for VVF 9.0.
scenario: An infrastructure team is deploying a greenfield four-host VVF 9.0 cluster at a new branch office with external iSCSI storage and dual top-of-rack switches. The lead must verify compatibility prerequisites, execute deployment steps in order, and document handover validation.
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["clusters configured using external storage using nfs, vmfs on fc, iscsi", "vcf 9 provides several deployment pathways"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/12/18/upgrading-vmware-cloud-foundation-5-2-to-9-0-the-top-10-questions-answered/
    title: "Upgrading VMware Cloud Foundation 5.2 to 9.0: The Top 10 Questions Answered"
    checked: 2026-12-18
    expect: ["hardware requirements for the vsan express storage architecture (esa) are significantly different", "check hardware and firmware compatibility with 9.0"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/23/vsphere-in-vcf-9-0-whats-new/
    title: "What's New with vSphere in VMware Cloud Foundation 9.0?"
    checked: 2026-12-18
    expect: ["the minimum supported esx version that vcenter 9.0 can manage is esx 8.0", "clusters and hosts must use image-based lifecycle management", "vcenter version must be higher or equal to the target esx version"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A regional logistics company is opening a new distribution hub and approves a four-host VMware vSphere Foundation (VVF) 9.0 deployment. The site uses dual top-of-rack Ethernet switches, redundant power feeds, and an existing external iSCSI storage array. No legacy vCenter exists at the site, and the deployment team has a two-day maintenance window before application engineers arrive to build warehouse management servers.

Successful deployment depends on disciplined preparation rather than clicking through wizards quickly. Before booting the first installer, the team must validate hardware compatibility, choose the right deployment pathway for external storage, confirm DNS and NTP readiness, and establish standardized image-based cluster baselines.
:::

## What you need to know

### Pre-deployment readiness and compatibility

Most failed greenfield deployments trace back to skipped prerequisites rather than installer bugs. Before starting installation, administrators validate four essential areas:

- **Hardware and firmware compatibility:** Check hardware and firmware compatibility with 9.0 on the Broadcom Compatibility Guide, especially server models, storage controllers, NIC drivers, and BIOS/BMC firmware. If vSAN ESA is planned for future sites, remember that hardware requirements for the vSAN Express Storage Architecture (ESA) are significantly different from older architectures.
- **DNS and NTP:** Forward and reverse DNS records must resolve reliably for every ESX host, vCenter Server appliance, and operations component. Accurate NTP synchronization across every component prevents certificate validation failures, SSO authentication errors, and inaccurate log correlation.
- **Network planning:** Assign contiguous IP subnets, VLAN IDs, gateways, and MTU values for management, vMotion, storage (iSCSI, NFS, or vSAN), and VM workloads. Verify upstream physical switch trunks match the planned design before cabling hosts.
- **Storage layout:** Decide whether the cluster uses vSAN or external storage such as NFS, VMFS on FC, or iSCSI. Confirm LUN masking, initiator names, or NFS export permissions are staged with the storage team.

### Choosing a deployment pathway

Version 9.0 supports multiple deployment pathways depending on whether you are building a greenfield environment, adding external storage clusters, or upgrading an existing fleet. Understanding those options prevents forcing a complex architecture into a simple branch site or picking an unsupported upgrade jump.

| Deployment scenario | Recommended approach | Key requirement | Primary validation check |
|---|---|---|---|
| Greenfield site with external storage | Deploy vCenter 9.0 and configure cluster with NFS, VMFS on FC, or iSCSI | Verified LUN masking or NFS export access and multipathing | Concurrent datastore mount across all hosts |
| Greenfield hyperconverged NVMe site | Deploy cluster with vSAN ESA image-based baseline | NVMe-only hardware certified for vSAN ESA | vSAN health check green and fault domains verified |
| Existing vSphere 8.x environment | Upgrade vCenter first, then transition clusters to ESX 9.0 image-based management | Minimum ESX 8.0 compatibility under vCenter 9.0 | vCenter version >= target ESX version |
| Existing vSphere 7.x environment | Upgrade hosts to supported baseline before adopting vCenter 9.0 | Direct management of ESX 7.x is unsupported in vCenter 9.0 | Confirm host version reaches at least ESX 8.0 |

### Deploying vCenter, clusters, and vDS

Once prerequisites pass, the deployment follows a predictable bottom-up sequence. First, install ESX on each physical host, configure management network IP addressing, VLAN tagging, DNS, and NTP on the DCUI, and verify SSH/console access for emergency recovery.

Next, deploy vCenter Server 9.0 onto the first host or an existing management cluster. Complete SSO configuration, licensing assignment, and identity provider integration. Create the datacenter and cluster objects using image-based lifecycle management from day one, selecting the target ESX base image and vendor add-on. Enable vSphere DRS and vSphere HA with appropriate admission control settings, then migrate host uplinks and VMkernel adapters onto a vSphere Distributed Switch (vDS) so all four hosts share identical networking definitions.

### Initial security and operations handover

A deployment is incomplete until security baselines and observability are wired in. Before handing the cluster to application teams, configure role-based access control (RBAC) mapped to corporate identity groups rather than sharing the default administrator password. Connect the cluster to centralized operations monitoring, configure vCenter file-based backups to an external target (SFTP, HTTPS, or NFS), and run a full cluster health audit capturing firmware, datastore latency, and vMotion test results.

## How it works in practice

The logistics deployment team executes its two-day branch office build using this checklist:

1. Validate server models, NICs, HBAs, and firmware versions against the 9.0 compatibility guide before rack power-on.
2. Verify forward and reverse DNS entries plus reachable NTP servers from the management VLAN.
3. Install ESX on all four hosts, configure management networking, and confirm hosts can ping each other and the default gateway.
4. Deploy vCenter Server 9.0, confirm time sync, and configure external scheduled backups for the vCenter configuration immediately after initial setup.
5. Create the branch cluster in vCenter with image-based lifecycle management enabled, selecting the approved ESX 9.0 image and vendor add-on.
6. Attach all four hosts to a shared vSphere Distributed Switch (vDS) with redundant uplinks, dedicated vMotion VMkernel adapters, and redundant iSCSI VMkernel adapters configured with software iSCSI binding and multipathing.
7. Mount the external iSCSI VMFS datastores, verify every host sees all paths as active/optimized, and enable vSphere DRS and HA with appropriate failover capacity.
8. Test live vMotion of a validation VM across all four hosts, verify centralized operations dashboards ingest host metrics, and attach the verification screenshot to the deployment ticket.

### Separate deployment symptoms from assumptions

The branch ticket contains several independent readiness signals. Four hosts, external iSCSI, dual switches, and a two-day window describe the intended design. They do not prove that the hosts, storage paths, DNS, time service, or firmware are ready. Keep the change record organized by evidence and stage so a failed check does not trigger a broad redesign without cause.

Start with the exact server and adapter inventory. Compare model identifiers, NICs, HBAs, controller firmware, and system firmware with the compatibility information for the planned release. A server family name alone is not enough to establish that every adapter and firmware combination is supported. Preserve the observed identifiers in the deployment record. If one HBA differs from the others, treat that as a specific compatibility question. Do not assume the whole cluster needs a different storage architecture until the compatibility evidence says so.

The planned external iSCSI array also needs a path review. Confirm the storage team has presented the intended LUNs to the host initiators and that the network design includes the required storage connectivity. After configuration, inspect visibility and path state from each host. A datastore visible from three hosts and absent from the fourth suggests a host-specific presentation, adapter, or network difference. It does not establish that the array is unavailable to the entire site. Compare the fourth host against a working peer before changing shared storage configuration.

DNS and NTP are deployment dependencies, not administrative polish. Validate forward and reverse resolution for planned host and vCenter names from the management network. Confirm time synchronization before relying on certificate, identity, or log evidence. If a name resolves in one direction only, correct the record or resolver path and retest. Reinstalling an appliance would not fix a missing reverse record. If clocks disagree, check the configured time sources and reachability before interpreting authentication errors as bad credentials.

The design must also distinguish external storage from vSAN ESA. This branch is explicitly planned for external iSCSI. That means storage-controller and network compatibility still matter, but the distinct NVMe-only hardware requirements identified for vSAN ESA do not become a reason to reject the iSCSI design. If stakeholders later request ESA, treat that as a design change and repeat the hardware review for that architecture. Do not silently substitute storage models during the maintenance window.

Deployment order reduces uncertainty. Prepare and configure host management connectivity, deploy the vCenter appliance at a version that can manage the target ESX baseline, and create the cluster with image-based lifecycle management. Select the approved base image and vendor add-on as a controlled baseline. Add hosts and apply the shared vDS design only after management reachability is stable. This sequence gives the team a known management point and a consistent cluster definition before workload validation.

A vDS can reduce configuration drift, but it does not prove that the physical network is correct. Validate uplink mapping, VLAN presentation, MTU expectations, and the intended VMkernel roles against the switch configuration. For iSCSI, check that the host adapters and paths match the approved design. For vMotion, confirm the relevant VMkernel connectivity and test movement with a low-risk validation VM. A successful ping to a gateway is useful evidence of basic reachability, not proof that storage multipathing or vMotion works end to end.

The handover ticket should distinguish configuration evidence from operational evidence. Configuration evidence includes the approved image, host membership, storage presentation, network assignments, RBAC groups, and backup target. Operational evidence includes successful datastore access from each host, healthy path state, a completed vMotion test, and monitoring data arriving centrally. A screenshot can support the record, but it should identify what was tested and when. A green installer completion screen alone does not demonstrate that the cluster can support the application team's workloads.

Consider competing explanations when a validation VM cannot move between hosts. A VMkernel network mismatch, incompatible host configuration, or cluster admission condition can each affect the result. Inspect the task details and compare the source and destination host configuration before changing the switch or relaxing cluster controls. If the VM moves successfully between three hosts but consistently fails on one, prioritize differences on that host. If every pair fails, inspect shared configuration such as the vDS and cluster settings. Change one identified cause at a time and repeat the same test so the result remains attributable.

Backups and access belong in the same handover, though they do not replace platform validation. Configure scheduled vCenter file-based backups to the approved external destination and verify that the schedule and destination are recorded. Map role assignments to corporate identity groups and avoid shared default credentials. Monitoring should show host and cluster state before application owners receive access. The operational owner needs a named route for backup failures, capacity alerts, and host hardware warnings.

For this branch, the defensible resolution is to keep the specified external iSCSI pathway, prove compatibility and prerequisite readiness, establish the common image and network configuration, and test shared storage and vMotion across all four hosts. If one host fails a check, isolate that host's evidence and compare it with a passing peer. Escalate only the unresolved finding to the responsible hardware, network, or storage owner. This preserves the two-day window for work supported by evidence and leaves application engineers a documented baseline.

```oca-lab
{
  "id": "vvfadm-4-1-branch-readiness",
  "type": "branch",
  "title": "Triage the branch deployment evidence",
  "prompt": "Follow the ticket evidence to choose a scoped administrative response at each stage.",
  "start": "storage-check",
  "nodes": {
    "storage-check": {
      "prompt": "The iSCSI datastore mounts from three branch hosts. The fourth host has the same approved cluster image, but its initiator is absent from the array presentation record. What should the deployment lead do next?",
      "choices": [
        {
          "label": "Replace the shared iSCSI design with vSAN ESA because one host cannot see the datastore.",
          "verdict": "avoid",
          "outcome": "A design change is proposed without matching evidence",
          "explain": "The approved ticket specifies external iSCSI, and the evidence identifies one missing initiator presentation. ESA has different hardware requirements and would require a separate design review, so it is not a scoped fix for this symptom."
        },
        {
          "label": "Ask the storage owner to verify and correct the fourth host's initiator presentation, then retest that host's datastore visibility and path state.",
          "next": "vmotion-check",
          "verdict": "best",
          "outcome": "The host-specific storage gap is tested at its source",
          "explain": "Three successful mounts and one missing initiator record point to a host-specific presentation gap. Correcting that record and repeating the per-host check gives direct evidence without changing the working hosts."
        }
      ]
    },
    "vmotion-check": {
      "prompt": "After storage is visible on all four hosts, a validation VM moves between hosts one through three but fails only when host four is the destination. The task detail reports a vMotion VMkernel connectivity failure. What is the next check?",
      "choices": [
        {
          "label": "Raise the cluster admission limit so DRS can place the validation VM on host four.",
          "verdict": "avoid",
          "outcome": "The reported network path remains unexamined",
          "explain": "The task names VMkernel connectivity, and the failure follows the destination host. Admission capacity does not validate that host's vMotion interface or physical uplink path."
        },
        {
          "label": "Compare host four's vMotion VMkernel assignment, VLAN and uplink path with a passing host, correct the evidenced mismatch, and repeat the same move test.",
          "verdict": "best",
          "outcome": "The failing path is isolated and retested",
          "explain": "The three passing destinations provide a useful baseline. Comparing the failed host's vMotion interface and uplink configuration follows the task evidence, and repeating the same move confirms whether the correction worked."
        }
      ]
    }
  },
  "trademark": "Illustrative VMware vSphere Foundation deployment exercise. VMware and vSphere are trademarks of Broadcom Inc. OpenCert Academy is not affiliated with or endorsed by Broadcom."
}
```

:::warning Common pitfalls
- Starting ESX and vCenter deployment before forward/reverse DNS records and NTP servers are verified.
- Skipping hardware and firmware compatibility checks with 9.0, leading to missing NIC drivers or unsupported storage controllers mid-window.
- Attempting to manage ESX 7.x hosts directly with vCenter 9.0 instead of planning a supported upgrade path through ESX 8.0 or later.
- Leaving hosts on independent standard switches (vSS) after cluster build, causing silent VLAN and MTU drift across nodes.
- Forgetting to configure scheduled vCenter backups immediately after deployment, leaving the control plane unprotected on day one.
- Skipping a live vMotion and failover test before handing the cluster to production application owners.
:::

:::predict The branch vCenter appliance resolves forward and reverse DNS correctly, but its clock is several minutes behind the configured NTP source and SSO login fails with a time-related validation error. What should the administrator verify before repeating the login?
Verify that the appliance can reach the configured NTP source and that synchronization has completed, then confirm the appliance and relevant hosts report aligned time before retrying SSO. The error and measured clock offset support a time synchronization issue. Changing user credentials or reinstalling vCenter would not address the evidence. Record the corrected time status and the successful retry in the deployment ticket.
:::

:::exam-lens Exam focus
- Recall supported external storage options in VVF/VCF 9.0 deployment pathways (NFS, VMFS on FC, iSCSI).
- Emphasize checking hardware and firmware compatibility with 9.0, especially the distinct hardware requirements of vSAN ESA.
- Know the required upgrade and deployment order: DNS/NTP first, vCenter before ESX hosts, and image-based lifecycle management enabled on clusters.
- Understand day-one hardening and handover essentials: RBAC, external vCenter backups, vDS consistency, and vMotion validation.
:::

## Summary

A clean VVF 9.0 deployment depends on thorough pre-flight checks rather than installer speed. Confirming hardware and firmware compatibility, DNS/NTP accuracy, storage pathways (external VMFS/NFS/iSCSI or NVMe-only vSAN ESA), and network design prevents mid-window failures. Deploying vCenter 9.0 first, standardizing clusters on image-based lifecycle management and vDS networking, configuring RBAC and backups, and verifying vMotion readiness deliver a stable foundation for Day 2 operations.
