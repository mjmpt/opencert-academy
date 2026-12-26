---
id: ncpus-l-1.1
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-1.1]
lang: en
title: "Identify the steps to deploy Nutanix Files"
summary: "Plan prerequisites, choose dedicated or hyperconverged deployment mode, size File Server VMs, and validate SMB and NFS access after deploying Nutanix Files."
scenario: "A healthcare IT team needs to retire an aging Windows file server cluster and move clinical department shares onto Nutanix Unified Storage. A deployment ticket asks you to confirm network prerequisites, licensing mode, and post-deployment validation steps before the weekend change window."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/files
    title: "Nutanix Files Storage"
    checked: 2026-12-18
    expect: ["supporting smb and nfs on top of nutanix aos", "virtual file server controllers are deployed across nodes", "deploy in minutes"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["nutanix unified storage has two licenses: starter and pro", "nus is priced per tib of usable capacity", "maximum of one user/app vm per node in the cluster"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional healthcare system operates four aging file servers hosting home directories, departmental shares, and imaging drop folders. Storage failures during peak shift changes have generated repeat incident tickets. The infrastructure lead opens a change request to deploy Nutanix Files on a Nutanix cluster running AOS. Before you start the wizard in Prism, you must confirm whether the cluster runs in dedicated NUS mode or NCI mode, verify licensing and network inputs, select the right File Server VM layout, and document how you will test SMB and NFS access before cutover.
:::

## What you need to know

### How Nutanix Files runs on AOS

Nutanix Files is a software-defined, scale-out file storage solution built directly on top of Nutanix AOS. It supports SMB and NFS protocols for Windows, Linux, and mixed client environments. Rather than installing a separate hardware filer or relying on a single guest operating system VM, Files deploys virtual file server controllers, called File Server VMs (FSVMs), across nodes in the cluster.

Each FSVM is self-contained and follows a share-nothing design that eliminates single points of failure. Underlying storage capacity, data resiliency, compression, and erasure coding are provided by AOS. When an FSVM or host node experiences maintenance or failure, peer FSVMs continue serving client traffic and maintain availability for active shares.

### Deployment modes and licensing decisions

Before launching a deployment, confirm the cluster licensing model. Nutanix Unified Storage (NUS) can run in two modes:

- **NCI mode:** The cluster is licensed for both NCI and NUS. User and application VMs can share the cluster alongside system VMs such as CVMs and FSVMs.
- **Dedicated mode:** The cluster is licensed for NUS only. It allows a maximum of one user or application VM per node in the cluster, while system VMs like CVMs and FSVMs do not count against that limit. If the site needs more user or application VMs on the same hardware, the cluster must use NCI mode.

NUS offers two license tiers: **STARTER** and **PRO**. STARTER targets lower-cost capacity workloads on hybrid clusters such as backup, archive, and video surveillance, and provides Files and Objects capabilities. PRO supports all-flash, hybrid, and multicloud deployments with high random IO and low latency requirements, and includes Files, Objects, and Volumes. NUS is priced per TiB of usable capacity available to clients and applications. Any capacity tiered from Files to a secondary Objects cluster or public cloud must be licensed at the primary source cluster; if the secondary target is also a Nutanix cluster, that tiered capacity does not require a second license on the target.

### Network separation and prerequisites

Every Nutanix Files deployment relies on clean network separation and predictable DNS and directory services. Before the change window begins, collect and verify the following inputs:

1. **Client network:** A routable subnet and VLAN used by SMB and NFS clients to access shares. Ensure there are enough static IP addresses for every FSVM plus a virtual IP address if required by the configuration.
2. **Storage network:** An internal network carrying traffic between FSVMs and the underlying AOS storage layer (CVMs). Keep this isolated from untrusted client traffic to protect stability and throughput.
3. **DNS records:** Forward and reverse lookup records for the file server name and FSVM interfaces, plus reachable DNS server IP addresses.
4. **NTP synchronization:** Consistent time across CVMs, FSVMs, Active Directory domain controllers, and clients. Time skew breaks Kerberos authentication for SMB shares.
5. **Directory services:** Active Directory domain name and service account credentials if you plan to join the file server to AD for SMB authentication, or LDAP/NIS details for NFS environments.
6. **Cluster health and capacity:** Verify the target AOS cluster has sufficient raw and usable capacity for the planned shares, plus headroom for resiliency overhead and future growth.

### File Server VM sizing and protocol choices

A Files deployment starts with a minimum set of FSVMs spread across cluster nodes so that no single node holds the entire workload. You select vCPU, memory, and FSVM count based on expected concurrent connections, throughput, and workload mix (for example, heavy metadata VDI profiles versus large sequential archive writes).

You can choose **SMB** for Windows clients, home directories, and Active Directory ACLs, **NFS** for Linux applications, DevOps pipelines, and hypervisor datastores, or multiprotocol access when both Windows and Linux teams must work on the same data. Confirm protocol requirements during design rather than after migration starts.

| Planning item | Dedicated NUS mode | NCI hyperconverged mode | Operational impact |
|---|---|---|---|
| Cluster licensing | NUS license only | NCI plus NUS licenses | Determines allowed VM density on cluster nodes |
| User/app VM limit | Maximum 1 user/app VM per node | Standard NCI VM density | System VMs (CVM, FSVM) do not count toward the limit |
| License tier options | STARTER or PRO | STARTER or PRO | STARTER is hybrid-only; PRO covers all-flash and Volumes |
| Typical workload fit | Large file/object consolidation | Mixed VMs plus shared file services | Prevents unexpected licensing compliance gaps |
| Capacity metering | Per TiB usable at primary | Per TiB usable at primary | Tiered data is licensed at the source cluster |

### Files deployment components and post-deploy state

Once Prism finishes deploying the file server, inspect three things immediately:

- **FSVM placement and power state:** Confirm every FSVM is running on a separate host node where possible and shows healthy CPU, memory, and network status.
- **Directory join and Kerberos health:** Verify that the file server computer object exists in the expected Active Directory organizational unit and that DNS resolves the file server FQDN to all expected client interfaces.
- **Initial share creation:** Create a pilot SMB or NFS share, assign least-privilege test permissions, mount it from a representative client, and write, read, and delete a test file.

## How it works in practice

During the approved weekend change window, you deploy the new file server for the clinical department pilot using the following sequence:

1. **Validate prerequisites:** Confirm Prism cluster health is green, check available usable TiB against the approved NUS license, verify NTP sync with the domain controllers, and confirm IP reservations for both client and storage networks.
2. **Download or verify the Files software bundle:** Ensure the target Files release and File Server VM software image are compatible with the installed AOS version.
3. **Launch the Create File Server wizard in Prism:** Enter the file server name (FQDN), DNS domain, initial storage capacity guideline, and the selected protocol configuration.
4. **Configure FSVM sizing and count:** Specify the number of FSVMs, vCPU per FSVM, and memory per FSVM according to the approved sizing estimate. Confirm anti-affinity distribution across hosts.
5. **Attach networks and assign IP addresses:** Select the client VLAN and internal storage VLAN, enter subnet masks, gateways, DNS servers, and NTP servers, and supply the static IP pool for the FSVMs.
6. **Join directory services:** Select SMB, NFS, or multiprotocol. Provide Active Directory domain credentials with permission to create the computer object in the target OU.
7. **Monitor deployment tasks and validate:** Watch the Prism task list until deployment completes. Confirm all FSVMs are online, resolve the FQDN from a client subnet, create a test share, and verify read/write access and permission inheritance.
8. **Record baseline and hand off:** Document FSVM IP addresses, firmware and software versions, and initial health status in the change ticket before scheduling user data migration.

If any step fails, pause before rerunning the wizard. Check DNS resolution, VLAN tagging on the upstream switch ports, firewall rules between the client network and domain controllers, and IP conflicts on the assigned subnet.

### Distinguish the causes of the file delay

Intermittent delays opening files can follow capacity pressure or overload on the old file server. DNS timeouts during the same interval offer another explanation. Permission complaints may reflect a separate ACL issue. Compare the client reports with timestamps in the server and DNS logs. Test name resolution from a representative client and check server use and storage latency during the reported interval. Verify access to the affected share under the affected user’s permissions.

An administrator’s workstation cannot represent the clinical staff by itself. A privileged account may conceal a permission problem, and a device on another VLAN may follow a different DNS path. Record the client, user, share, protocol and time of each test. If DNS is slow while the share responds, correct or escalate the DNS issue before cutover. If only one user lacks access, compare group membership and ACL inheritance. If many clients are slow despite prompt name resolution, examine server and storage load.

Record the Files version, target cluster, deployment mode, verified license evidence, service addresses, DNS names, VLANs, protocol scope, identity dependencies and resource assumptions. Include the account type and source subnet with the health and client test results. Assign each outstanding warning to an owner. Keep credentials in the approved secret store. If the problem recurs, capture the share, client, time and operation before changing one factor at a time.

:::predict Which evidence should the change owner gather before choosing the Files deployment mode? The cluster inventory shows four AOS nodes, a separate NUS license record marked Starter, two available VLANs, and an unresolved DNS timeout affecting one FSVM test record.
The license record and intended capacity model need confirmation against the current deployment plan, while the DNS failure is a concrete readiness issue to resolve. Node count alone does not establish a correct mode or prove the proposed network is usable. Treat the timeout as a blocker for name-based client validation, not as evidence that Files itself is defective. Obtain the approved license entitlement, usable capacity estimate, client protocol requirements, and validated network design before committing the wizard inputs.
:::

:::warning Common pitfalls
- **Deploying in dedicated NUS mode when multiple app VMs are required.** Dedicated mode allows only one user or application VM per node. Check VM consolidation plans before committing to dedicated licensing.
- **Ignoring NTP drift before joining Active Directory.** Even modest clock skew causes Kerberos authentication failures when FSVMs try to join the domain or serve SMB clients.
- **Forgetting reverse DNS or firewall ports.** Incomplete DNS records and blocked Kerberos, LDAP, or SMB ports frequently interrupt deployment or cause intermittent client reconnects.
- **Under-sizing FSVM memory and CPU for metadata-heavy shares.** VDI profiles and small-file engineering shares stress FSVM metadata handling even when total TB used looks modest.
- **Double-counting or omitting tiered capacity during licensing review.** Remember that capacity tiered to cloud or a secondary Objects cluster must be licensed at the primary source cluster.
:::

:::exam-lens Exam focus
- Recall the two NUS deployment modes (dedicated NUS vs NCI) and the one user/app VM per node limit in dedicated mode.
- Distinguish STARTER (hybrid, Files and Objects) from PRO (all-flash or hybrid, Files, Objects, and Volumes).
- List the required deployment inputs: client network, storage network, DNS, NTP, FSVM sizing, and directory service credentials.
- Describe how FSVMs run on top of AOS in a share-nothing architecture to eliminate single points of failure.
- Explain the validation steps after deployment: FSVM health, directory join, DNS resolution, and pilot share access testing.
:::

## Summary

Deploying Nutanix Files starts with verifying licensing, deployment mode, cluster health, and network prerequisites before launching the Prism wizard. FSVMs run across cluster nodes on top of AOS to provide highly available SMB and NFS shares with a share-nothing design. By validating client and storage VLANs, DNS, NTP, Active Directory permissions, and FSVM sizing upfront, you prevent failed wizards and kerberos issues during the change window. After deployment completes, confirm FSVM placement, directory registration, and end-to-end client read and write access on a pilot share before migrating production data.
