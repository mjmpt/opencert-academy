---
id: vcfadm-l-2.3d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.3]
title: "Set vSAN storage policies for resilience"
summary: "Translate application failure requirements into a policy and verify its compliance and capacity impact."
scenario: "A finance team hosts a reporting database on vSAN. The service owner asks that the database survive a host failure, while the infrastructure team is planning capacity for a second site. The administrator must decide which protection belongs in the VM storage policy and which needs an application or site-level design."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
    title: "Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation"
    checked: 2026-12-18
    expect: ["vSAN ensures data reliability and availability", "vSAN can tolerate failures of discrete storage devices", "fault domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/06/12/modernize-with-virtualized-storage/
    title: "Modernize with Virtualized Storage"
    checked: 2026-12-18
    expect: ["vSAN uses these policies to define the storage characteristics", "tolerance of a single failure", "policies are not static"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A finance team hosts a reporting database on vSAN. The service owner requires recovery after a host failure. The infrastructure group is also considering a second site for disaster recovery. The administrator must decide which protection belongs in the VM storage policy and which requires an application or site-level design.

The service owner uses the phrase “high availability,” but that does not specify the failure to tolerate. vSAN policies can define data resilience for VM objects. Application clustering, vSphere HA, and site-level design solve different parts of recovery. The policy must follow a documented failure objective instead of a generic label.
:::

## What you need to know

### Policies describe desired storage behavior

vSAN storage policies define characteristics that apply to VMs and their virtual disks. A policy can specify data resilience and other storage settings. The policy is not fixed permanently. When requirements change, an administrator can revise the policy and apply the updated service level to the affected objects.

Treat the policy as a service contract. It describes what protection and storage behavior the platform should provide for the object. The administrator should record which workload uses it, who approved it, and how the team will verify compliance. A policy name such as “Gold” is not enough unless its rules and owner are documented.

### Match resilience to the failure scope

vSAN can provide resilience against failures of storage devices, network interfaces, switches, hosts, and fault domains. The service owner should specify the failure scope. A host failure is different from a full site outage. Protection at one scope does not automatically cover another.

The policy settings and supported placement depend on the cluster architecture and topology. For example, a stretched cluster uses site-level resilience to protect data across sites. The design may also use a separate local level of resilience to handle smaller failures within a site. Do not select site-level protection for a single-site cluster or assume ordinary host protection covers a site event.

### Distinguish infrastructure and application availability

Infrastructure-level protection keeps VM data available when the configured infrastructure failure occurs. vSphere HA can restart a VM after a host failure, while vSAN policy rules define how the VM's data remains available. Application-level high availability uses application mechanisms such as database replication and application failover. These mechanisms protect service state at a different layer.

The team should decide whether the application needs a single protected VM, multiple application instances, or a stretched infrastructure design. An application can be highly available while its VM storage is not protected as expected. Conversely, resilient VM storage does not make an application process healthy or guarantee that clients can reach it.

### Compare mirroring and erasure coding

vSAN policies can define data placement and resilience. Mirroring maintains copies of data. Erasure coding stores data with parity and can improve capacity efficiency when the cluster supports the selected policy. The appropriate option depends on architecture, cluster topology, failure objective, and supported hardware. ESA and OSA have different design characteristics, so verify policy support for the architecture in use.

Capacity planning must account for the policy overhead. A policy that maintains more resilience consumes more of the cluster's usable capacity. When a policy changes, vSAN may need to move or rebuild components to satisfy the new desired state. The administrator should check current capacity and resynchronization activity before applying policy changes to production VMs.

| Requirement | Policy decision | What to validate |
|---|---|---|
| Protect VM data against a host failure | Select a supported host-level resilience rule | Cluster topology, policy compliance, and available capacity |
| Protect data against a site event | Use a supported stretched-cluster site resilience design | Site configuration, inter-site connectivity, witness role, and workload requirements |
| Maintain application service through an application fault | Use application-level replication or failover as designed | Application health, replica state, and client failover behavior |
| Change resilience after deployment | Modify the policy and apply it to the correct objects | Compliance, free capacity, and resynchronization impact |

The table separates failure scopes. The actual policy values depend on cluster type and current VMware guidance.

### Review policy compliance and capacity

After applying a policy, check whether each VM or disk complies. A noncompliant object may lack the required components, available capacity, or topology to satisfy the rule. Do not tell the owner that protection is active until compliance is confirmed.

Changing a policy can trigger resynchronization and consume temporary capacity. Before a large change, check cluster free space, resync activity, and the number of affected objects. Schedule the change so it does not conflict with maintenance or another storage operation. If capacity is insufficient, expand or reduce the scope before applying the new policy.

## How it works in practice

The reporting database must recover from a host failure. The team has a single-site cluster and a separate, future project for a second site:

1. Ask the database owner to define the service recovery objective and distinguish host failure from site disaster.
2. Confirm the current cluster type and whether its vSAN architecture supports the planned policy rules.
3. Select a host-level storage policy that meets the documented objective and estimate its capacity overhead.
4. Confirm whether vSphere HA is configured for VM restart and that the application recovery procedure is documented.
5. Apply the policy to the database VM and its relevant virtual disks.
6. Check policy compliance and verify that the vSAN health view reports no unresolved storage fault.
7. Review free capacity and resynchronization activity before and after the change.
8. Track the future second-site requirement separately. Revisit the design when the organization chooses a supported stretched-cluster topology.

This plan does not claim that a host-level policy protects a whole site. It documents what the current cluster covers and what still requires a separate design.

:::predict The reporting database must tolerate a host failure, and a second site is only under consideration. Does a host-level vSAN policy satisfy the site recovery requirement?
No. Select a policy that matches the host failure objective and verify its compliance and capacity impact. Treat second-site recovery as a separate site and application recovery design until that requirement is defined and tested.
:::

:::warning Common pitfalls
- Treating “high availability” as a complete requirement. Identify the specific device, host, application, or site failure.
- Assuming VM storage resilience also restarts the application. Review vSphere HA and application recovery separately.
- Using a site-level design without the required cluster topology. Confirm the supported stretched-cluster design.
- Choosing mirroring or erasure coding without checking architecture support and capacity impact. Validate policy availability and overhead.
- Applying a policy without checking object compliance. Verify the VM and disk state after the change.
- Changing many policies during a maintenance event without checking resync activity. Plan capacity and schedule first.
:::

:::exam-lens Exam focus
- Map a workload's failure objective to a storage policy and cluster topology.
- Distinguish device, host, site, and application-level availability.
- Choose among supported data placement and resilience options for the architecture.
- Verify compliance and capacity before and after a policy change.
:::

## Summary

- vSAN policies express desired storage behavior for VM objects.
- Resilience settings must match the failure scope and cluster topology.
- Application availability and infrastructure data resilience are separate controls.
- Policy changes can require capacity and data resynchronization.
- Confirm object compliance before claiming that protection is active.
