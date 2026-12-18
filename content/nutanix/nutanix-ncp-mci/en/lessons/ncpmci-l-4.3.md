---
id: ncpmci-l-4.3
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-4.3]
lang: en
title: "Perform cluster maintenance tasks"
summary: "Plan and execute non-disruptive full-stack upgrades using Life Cycle Manager (LCM), pre-checks, host maintenance mode, node shutdown/restart procedures, and hardware replacement."
scenario: "A quarterly patching ticket directs your team to upgrade AOS, AHV, and node firmware across a production five-node cluster without interrupting running VMs, and then evacuate one node for a planned memory replacement."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automated dependency management", "automates pre-upgrade health checks", "preserve availability during the upgrade process"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-life-cycle-manager
    title: "Nutanix Life Cycle Manager Datasheet"
    checked: 2026-12-18
    expect: ["full-stack updates", "upgrade pre-checks", "health, capacity, and version compatibility"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During the quarterly change window, your team must apply security updates to AOS, update AHV, bring BIOS and NIC firmware into compliance, and replace a failing DIMM on Node 3. Production applications must stay online throughout the window. Skipping pre-checks, ignoring version dependencies, or powering down a host without evacuating its VMs and CVM cleanly can turn routine maintenance into a preventable outage.

## What you need to know

### Life Cycle Manager (LCM) and full-stack updates

Nutanix **Life Cycle Manager (LCM)** automates inventory discovery, dependency checking, pre-upgrade health validation, and orchestrated rolling updates across both software (AOS, AHV, Prism Central, NCC, Foundation) and supported hardware firmware (BIOS, BMC/IPMI, disk firmware, NIC firmware).

LCM provides two key safety advantages:

- **Automated Dependency Management:** Ensures components upgrade in a supported compatibility order rather than letting operators accidentally push incompatible firmware or hypervisor builds.
- **Automated Pre-Upgrade Health Checks:** Validates cluster health, data resiliency, free capacity, and version compatibility before touching any production node.

For internet-connected environments, LCM can pull update metadata and bundles directly. For air-gapped or restricted **dark sites**, download the required LCM dark-site bundle onto an internal web server and point LCM to that local repository.

### Non-disruptive rolling upgrades

During a rolling software or firmware upgrade, LCM upgrades one node at a time: it places the target host into maintenance mode, live-migrates its running VMs onto surviving hosts, stops/upgrades the local CVM or host firmware, reboots if required, waits for the node and storage services to return to healthy status and rebuild/resync, and only then moves to the next node.

Never interrupt an active LCM upgrade mid-flight unless directed by Nutanix Support. Confirm every cluster has sufficient compute and memory headroom (N+1) so surviving nodes can safely host migrated VMs during each node's reboot cycle.

### Host and CVM maintenance mode

When performing manual hardware maintenance (such as replacing memory, NICs, or a boot drive) on a single node, always follow the graceful node evacuation sequence:

1. Verify cluster **Data Resiliency Status** is **OK** so no second node is already degraded.
2. Put the target AHV host into **maintenance mode** through Prism (or supported CLI workflow), allowing VMs to live-migrate to healthy peers cleanly.
3. Confirm no critical VMs remain pinned to that host by rigid VM-Host affinity rules.
4. Confirm the CVM is placed into maintenance/graceful shutdown state using the documented Nutanix procedure so storage services drain cleanly before powering off the physical chassis.

Only one node at a time should be taken offline for planned maintenance on an RF2 cluster. Taking two nodes down simultaneously in an RF2 cluster risks data unavailability.

### Hardware replacement and post-maintenance return

When replacing a failed disk or server component, verify the replacement part matches vendor compatibility specifications and document serial numbers inside the ticket. After powering the repaired node back on, verify that:

- The CVM starts automatically and joins the AOS cluster cleanly.
- The AHV host exits maintenance mode and reports connected/healthy status.
- Data Resiliency Status returns to **OK** (wait for any background resync/rebuild to finish before starting work on another node).
- Live migrations and anti-affinity rules rebalance critical workloads properly.

### Maintenance windows and rollback readiness

Schedule upgrades during approved maintenance windows even when they are designed to be non-disruptive. Confirm recent backups exist, Prism Central backup is current, and NCC reports no critical FAIL items *before* clicking Update. Keep vendor support contact details and change-window approvers readily accessible until post-upgrade verification finishes.

| Maintenance task | Tool / workflow | Critical safety gate |
|---|---|---|
| Full-stack software/firmware upgrade | Life Cycle Manager (LCM) | Run LCM Inventory + Pre-Checks; verify N+1 capacity |
| Dark-site patching | Local LCM web repository | Stage verified compatibility bundle before window |
| Planned hardware service | Host + CVM maintenance mode | Confirm Data Resiliency Status is OK; one node at a time |
| Rigid affinity VM evacuation | Review VM-Host affinity rules | Temporarily adjust or approve downtime for pinned VMs |
| Post-maintenance verification | Resiliency check + NCC | Wait for cluster health OK before proceeding to next node |

## How it works in practice

Execute the quarterly upgrade and Node 3 DIMM replacement in this safe order:

1. Verify that recent backups (including Prism Central backup) are complete and record current AOS, AHV, and firmware versions in the change ticket.
2. In Prism, open **Life Cycle Manager (LCM)** and run **Inventory** to detect installed versions and available compliant updates.
3. Select the approved target updates (AOS, AHV, and supported firmware), noting any automatic dependencies added by LCM.
4. Run **LCM Pre-Checks** (plus NCC health checks) and resolve every reported FAIL condition before scheduling the rolling update.
5. Start the LCM **Update** workflow and monitor progress node by node. Confirm each node returns to healthy status and Data Resiliency Status shows OK before the next node enters maintenance.
6. After LCM completes cleanly, prepare Node 3 for DIMM replacement: confirm Data Resiliency Status is OK, evacuate VMs using host maintenance mode, gracefully shut down the CVM and host, and replace the DIMM.
7. Power Node 3 back on, verify CVM services rejoin AOS, exit host maintenance mode, wait for Data Resiliency Status to show OK, and run a final NCC check before closing the maintenance ticket.

## Common pitfalls

- **Starting an upgrade without running LCM Pre-Checks or NCC.** Existing warnings or degraded disks can halt a rolling upgrade mid-cluster.
- **Powering off an RF2 host while another node is degraded or offline.** Removing two nodes concurrently on RF2 compromises availability and data access.
- **Forgetting to check VM-Host affinity rules before maintenance mode.** Pinned VMs can block automated host evacuation.
- **Shutting down a physical host without gracefully stopping its CVM.** Abruptly pulling power forces unnecessary storage recovery work and risk.
- **Moving to the next node before Data Resiliency returns to OK.** Always let the previous node fully rejoin and resync before servicing the next node.

## Exam focus

- Know how Life Cycle Manager (LCM) automates inventory, dependency ordering, pre-upgrade health checks, and full-stack rolling updates.
- Understand dark-site LCM repository workflows for air-gapped environments.
- Follow the safe node maintenance sequence: verify Data Resiliency OK, evacuate VMs via maintenance mode, shut down CVM/host gracefully, repair, rejoin, and confirm resiliency OK.
- Remember why only one node should be serviced at a time on an RF2 cluster.

## Summary

- Life Cycle Manager (LCM) automates full-stack software and firmware updates with built-in dependency and pre-upgrade checks.
- Always confirm N+1 compute headroom, healthy backups, and passing pre-checks before starting rolling upgrades.
- Place hosts into maintenance mode and shut down CVMs gracefully before manual hardware replacements.
- Never proceed to a second node until the serviced node rejoins cleanly and Data Resiliency Status reports OK.
- Finish every maintenance window with a final NCC health check and updated version documentation.
