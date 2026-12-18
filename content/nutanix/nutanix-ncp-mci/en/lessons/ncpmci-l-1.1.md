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

## Scenario

A regional manufacturing company has racked four new server nodes in its secondary datacenter. A deployment ticket asks you to image the nodes, form an AOS and AHV cluster, apply core infrastructure services, and license the cluster so application migrations can start on Monday. Network engineers have supplied the VLAN IDs, DNS servers, NTP servers, and management subnet, but one rack port has not yet been verified. Rushing into cluster creation without checking prerequisites risks failed imaging, skewed clocks, or an unusable resiliency configuration.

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

## Common pitfalls

- **Starting Foundation with unverified switch ports.** A single misconfigured VLAN or disabled uplink can stall cluster creation and force time-consuming re-imaging.
- **Skipping NTP configuration after imaging.** Clock skew causes misleading logs, failed Prism Central registration, and authentication interruptions.
- **Expecting RF3 on a three-node or four-node cluster.** RF3 requires at least five nodes so the platform can maintain three separate copies of data.
- **Forgetting to document cluster-level licensing.** Treating NCI editions as identical across clusters creates unexpected feature gaps during migration cutover.
- **Skipping post-deployment NCC checks.** Placing production workloads on an unvalidated cluster hides hardware or network faults until an outage occurs.

## Exam focus

- Know when to use Foundation versus Foundation Central for initial cluster deployment.
- Verify required inputs for cluster creation: host IPs, CVM IPs, IPMI IPs, cluster VIP, DNS, NTP, and VLAN tags.
- Distinguish RF2 (minimum 3 nodes) from RF3 (minimum 5 nodes) and explain how resiliency affects usable capacity.
- Remember that NCI editions are assigned at the cluster level and use term licensing.
- Validate cluster health and data resiliency before onboarding workloads.

## Summary

- Foundation and Foundation Central automate imaging and initial cluster formation for NCI deployments.
- Accurate DNS, NTP, IP addressing, and consistent switch port configuration are mandatory prerequisites.
- RF2 protects against one failure with at least three nodes; RF3 protects against two concurrent failures with at least five nodes.
- NCI editions are determined at the cluster level and rely on term licenses that require active tracking.
- Always run NCC health checks and verify data resiliency status before approving a cluster for production use.
