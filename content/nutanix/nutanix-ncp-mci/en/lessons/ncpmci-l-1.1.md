---
id: ncpmci-l-1.1
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-1.1]
lang: en
title: "Deploy and configure clusters"
summary: "Plan and execute Nutanix cluster deployment with Foundation, configure core cluster settings, validate licensing, and verify cluster health before onboarding workloads."
scenario: "A hardware refresh ticket directs your team to bring a new four-node Nutanix cluster online in a regional datacenter. You must confirm IP addressing, NTP, DNS, redundancy factor, and edition licensing before handing the cluster to the platform operations team."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["nutanix aos: scale-out storage technology", "foundation and foundation central for initial deployment", "nci editions are determined at the cluster level"]
  - url: https://www.nutanix.com/library/datasheets/nci-edge
    title: "Nutanix Cloud Infrastructure Edge"
    checked: 2026-12-18
    expect: ["tunable redundancy factor with choice of rf2 or rf3", "built-in data replication and recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional manufacturing company has racked four new server nodes in its secondary datacenter. A deployment ticket asks you to image the nodes, form an AOS and AHV cluster, apply core infrastructure services, and license the cluster so application migrations can start on Monday. Network engineers have supplied the VLAN IDs, DNS servers, NTP servers, and management subnet, but one rack port has not yet been verified. Rushing into cluster creation without checking prerequisites risks failed imaging, skewed clocks, or an unusable resiliency configuration.
:::

## What you need to know

### Deployment tooling and cluster formation

Nutanix provides Foundation and Foundation Central to handle initial deployment of Nutanix Cloud Infrastructure clusters. Foundation discovers unconfigured nodes on the network, installs the hypervisor and AOS software, and builds the initial cluster using the addressing plan you provide. Foundation Central extends that workflow for remote or repeated deployments across multiple sites from Prism Central.

Before running deployment, collect every required network and hardware input in a single change record. Each node requires IP addresses for the hypervisor host, the Controller VM (CVM), and the out-of-band management interface such as IPMI. You also need a cluster virtual IP address (VIP), a data services IP address if external clients will consume block or file services, a cluster name, and the VLAN tag for management traffic. Verify that the switch ports are configured consistently for every node in the block. If nodes sit on different VLANs or have mismatched MTU settings during discovery, cluster formation can stall or fail silently during CVM communication checks.

### Core cluster services and time synchronization

After cluster formation completes, confirm DNS, NTP, and SMTP or alerting settings immediately. Distributed storage and hypervisor services rely on accurate time synchronization across all nodes and CVMs. Clock drift can trigger authentication errors, certificate validation failures, and misleading timestamp sequences in event logs during an incident. Configure at least two reliable NTP sources and verify that firewall rules permit outbound NTP traffic before you close the deployment ticket.

DNS resolution is equally important for Prism Central registration, Life Cycle Manager downloads, Pulse or Insights connectivity, and replication targets. Configure internal forward lookup records for the cluster VIP, every CVM, and every AHV host before testing remote integrations. Keeping naming consistent across the datacenter prevents confusion during emergency maintenance when operators connect directly to hosts or CVMs during a change window.

### Redundancy factor and resiliency planning

Nutanix AOS uses a tunable redundancy factor to determine how many simultaneous node or disk failures the cluster can tolerate without losing data. Redundancy Factor 2 (RF2) maintains two copies of metadata and data across distinct nodes and requires a minimum of three nodes. Redundancy Factor 3 (RF3) maintains three copies of data and requires a minimum of five nodes.

Choose the redundancy factor intentionally during design rather than assuming a default fits every workload. RF3 improves fault tolerance against concurrent failures, yet it consumes additional raw storage capacity compared to RF2. A four-node cluster cannot be configured for RF3 because there are not enough fault domains to keep three separate replicas healthy during a node outage. Confirm the physical node count, rack placement, and storage growth forecast before enabling RF3 or changing container-level replication settings.

### Cluster licensing and edition selection

Nutanix determines NCI editions at the cluster level. When you activate licenses after deployment, confirm which edition and term license capacity were purchased for the target cluster. Check whether add-ons such as disaster recovery, Flow security, or unified storage require separate activation or Prism Central licensing. Mixing incompatible edition assumptions between the deployment team and the application team leads to blocked features during cutover.

Record the cluster serial numbers, license expiration dates, and support portal account assignment inside your operations CMDB. Because NCI delivers term licenses, administrators must track renewal dates to maintain continued access to software updates and vendor support. Validate that the cluster license summary in Prism matches the procurement entitlement before handing the cluster to production operations.

### Node expansion and post-deployment validation

When a cluster grows later, node expansion follows the same discipline as initial deployment. Verify hardware compatibility, AOS and hypervisor version alignment, switch port VLANs, and CVM memory allocation before adding nodes. New nodes should match the networking and storage standards of the existing cluster so live migrations, rebuilds, and storage balancing behave predictably.

After deployment or expansion, run Nutanix Cluster Check (NCC) to validate the environment before placing production VMs on it. Treat warnings as items to resolve or document in the ticket rather than noise to ignore. Confirm that every host reports healthy status, all CVM services are up, data resiliency status reports OK, and the cluster VIP responds as expected from the management workstation.

| Deployment decision | Key requirement | Operational impact |
|---|---|---|
| Initial imaging | Foundation or Foundation Central with verified IP plan | Automates hypervisor, AOS, and cluster formation consistently |
| Redundancy Factor 2 | Minimum of 3 nodes | Protects against 1 node or disk failure with higher usable ratio |
| Redundancy Factor 3 | Minimum of 5 nodes | Protects against 2 concurrent failures with lower usable ratio |
| Core services (DNS and NTP) | Reachable internal servers on every node and CVM | Prevents certificate errors, auth failures, and skewed logs |
| Cluster licensing | Edition assigned at the cluster level | Controls available platform features and support entitlement |
| Cluster validation | NCC health check and resiliency status check | Catches cabling, firmware, or configuration defects early |

## How it works in practice

Use the following sequence during a standard four-node cluster deployment ticket:

1. Review the change record and verify all IP allocations, VLAN tags, gateway addresses, DNS servers, NTP servers, and IPMI credentials for each node.
2. Confirm that rack switch ports are online, negotiated at the expected speed, and configured identically for management and VM traffic.
3. Run Foundation (or approve the workflow in Foundation Central) to image the four nodes with the target AOS and AHV versions, and assign the cluster name and VIP.
4. Once the cluster forms, sign in to Prism Element using the cluster VIP and complete initial setup: DNS servers, NTP servers, name server search order, and alert email or proxy settings.
5. Apply the assigned NCI cluster license through the licensing workflow and confirm the edition and capacity match procurement records.
6. Confirm the cluster redundancy factor is set to RF2 (appropriate for a four-node cluster) and verify that the Data Resiliency Status widget shows OK.
7. Run NCC health checks and review every FAIL or WARN result. Resolve cabling, DNS, or time-sync issues before closing the deployment ticket.

Document the completed cluster summary, installed software versions, VIP, and health check timestamp in the ticket. That baseline helps future teams troubleshoot drift after maintenance windows.

### Resolve evidence before handoff

Treat the deployment ticket as a chain of claims that need separate evidence. Foundation completing its workflow establishes that the nodes were discovered and the selected software and addressing inputs were accepted. It does not establish that every physical switch path is equivalent, that DNS answers match the intended records, or that cluster health is ready for production. Record the status and timestamp of each check so another administrator can distinguish a deployment defect from a later network change.

For the four-node site, compare the host, CVM, IPMI, and cluster VIP allocations against the approved address plan. Check for duplicate assignments and confirm that the relevant records resolve from the management network. If Prism Central registration is planned, test name resolution and time synchronization from the cluster before diagnosing registration as a software problem. A resolver timeout, a stale address, and clock drift can produce different symptoms, so capture the exact failing name, source, and time rather than reporting only “registration failed.”

The rack port discrepancy should remain an explicit blocker until verified. A port that is physically up can still have the wrong VLAN membership or allowed-VLAN list. Conversely, an apparent VLAN mismatch in an inventory sheet may be stale documentation while switch state is correct. Compare both the live switch configuration and the cluster's observed reachability, then update the record. Avoid broad changes to all rack ports when the evidence isolates one port.

Redundancy planning is another place where superficially plausible alternatives can mislead. Four nodes support the stated RF2 plan, while the lesson's RF3 requirement calls for at least five nodes. Requesting RF3 cannot repair a transport problem, and reducing resiliency is not an appropriate response to a failed health check. Confirm the selected factor against node count and the approved workload requirement, then rely on the platform's resiliency status and health results rather than raw capacity alone.

A complete handoff includes software versions, cluster and VIP names, service addresses, licensing confirmation, rack-port evidence, NTP and DNS checks, redundancy setting, and the final NCC outcome. If a warning remains, state its owner and impact. The receiving operations team should be able to tell which facts were verified and which still require action without repeating the imaging process.

:::predict Four-node deployment evidence: Foundation discovers all four nodes and assigns the planned host and CVM addresses, but Prism reports data resiliency as unavailable after cluster formation. The rack worksheet shows three ports on the management VLAN and one port on an unverified port profile. What should the administrator verify first, and what finding would resolve the leading explanation?
The strongest first check is the fourth rack port's VLAN and link configuration, then compare it with the other three ports and confirm CVM reachability on the intended management network. The unverified port is concrete evidence for inconsistent node connectivity, which can prevent a healthy cluster view even after imaging succeeds. Do not change the redundancy factor to hide the status. If the fourth port is mis-tagged or down, correct it under the approved network change, recheck node and CVM communication, then rerun the documented health validation. If all four ports match and CVMs communicate, investigate the Prism health details and NCC findings for a separate service or storage issue. A green imaging completion message proves deployment steps finished, not that resiliency is healthy.
:::

```oca-lab
{
  "id": "ncpmci-11-deploy-evidence-branch",
  "type": "branch",
  "title": "Triage the four-node deployment handoff",
  "start": "port",
  "nodes": {
    "port": {
      "prompt": "Foundation completed on four nodes, but Prism shows resiliency unavailable. Three rack ports are confirmed on the management VLAN; the fourth is unverified. What is the next check?",
      "choices": [
        {"label": "Compare the fourth live switch port's VLAN and link state with the other three, then verify CVM reachability", "verdict": "best", "outcome": "The check tests the one documented asymmetry before changing cluster settings.", "explain": "The unverified fourth port is the only known difference. Confirming its live profile and CVM path distinguishes a real connectivity fault from stale worksheet data.", "next": "health"},
        {"label": "Change the cluster to RF1 so the resiliency widget can clear", "verdict": "avoid", "outcome": "The change weakens protection and does not establish why resiliency is unavailable.", "explain": "A lower factor would mask the symptom without addressing the known port uncertainty. Keep the approved RF2 design while gathering network and health evidence."}
      ]
    },
    "health": {
      "prompt": "The switch confirms the fourth port was missing the management VLAN. After correction, CVMs are reachable, but Prism still reports one health warning. What closes the handoff responsibly?",
      "choices": [
        {"label": "Record the warning, review its NCC detail and owner, and hand off only with impact and next action documented", "verdict": "best", "outcome": "The remaining warning is visible and assigned rather than hidden by a broad reconfiguration.", "explain": "Restored CVM reachability resolves the leading network cause, but a separate warning still needs its own evidence-based disposition and clear operational owner."},
        {"label": "Restart all four nodes because network changes always require a full restart", "verdict": "avoid", "outcome": "A cluster-wide restart adds risk without evidence that it addresses the remaining warning.", "explain": "The documented recovery was a port profile correction and CVM reachability returned. Use the warning's actual NCC detail to choose any further maintenance."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Starting Foundation with unverified switch ports.** A single misconfigured VLAN or disabled uplink can stall cluster creation and force time-consuming re-imaging.
- **Skipping NTP configuration after imaging.** Clock skew causes misleading logs, failed Prism Central registration, and authentication interruptions.
- **Expecting RF3 on a three-node or four-node cluster.** RF3 requires at least five nodes so the platform can maintain three separate copies of data.
- **Forgetting to document cluster-level licensing.** Treating NCI editions as identical across clusters creates unexpected feature gaps during migration cutover.
- **Skipping post-deployment NCC checks.** Placing production workloads on an unvalidated cluster hides hardware or network faults until an outage occurs.
:::

:::exam-lens Exam focus
- Know when to use Foundation versus Foundation Central for initial cluster deployment.
- Verify required inputs for cluster creation: host IPs, CVM IPs, IPMI IPs, cluster VIP, DNS, NTP, and VLAN tags.
- Distinguish RF2 (minimum 3 nodes) from RF3 (minimum 5 nodes) and explain how resiliency affects usable capacity.
- Remember that NCI editions are assigned at the cluster level and use term licensing.
- Validate cluster health and data resiliency before onboarding workloads.
:::

## Summary

- Foundation and Foundation Central automate imaging and initial cluster formation for NCI deployments.
- Accurate DNS, NTP, IP addressing, and consistent switch port configuration are mandatory prerequisites.
- RF2 protects against one failure with at least three nodes; RF3 protects against two concurrent failures with at least five nodes.
- NCI editions are determined at the cluster level and rely on term licenses that require active tracking.
- Always run NCC health checks and verify data resiliency status before approving a cluster for production use.
