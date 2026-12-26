---
id: vcfadm-l-4.2a
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.2]
title: "Explain VCF Fleet scope and management components"
summary: "Distinguish clusters, domains, instances, fleets, and private clouds when planning administration."
scenario: "An infrastructure team operates two VCF instances in separate regions. Leadership wants shared identity, lifecycle, license, and configuration oversight while preserving workload-domain ownership. The administrator must identify the fleet boundary and the components that operate across it."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["a vcf fleet can be comprised of one or more vcf instances", "a single instance of vcf operations and a single instance of vcf automation", "each workload domain is built with its own vcenter server"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An infrastructure team operates two VCF instances in separate regions. Leadership wants shared identity, lifecycle, license, and configuration oversight while preserving workload-domain ownership. The administrator must identify the fleet boundary and the components that operate across it.

VCF administration uses several nested scopes. ESX hosts form clusters managed by vCenter. Workload domains group virtual infrastructure under their own vCenter. A VCF instance contains a management domain and can contain multiple workload domains. A VCF Fleet groups one or more VCF instances under fleet-level management. A VCF Private Cloud is a broader consumption and management grouping that can contain multiple fleets. Identify the scope before applying a change or assigning ownership.
:::

## What you need to know

### Map the inventory hierarchy

Each workload domain has its own vCenter Server. A VCF instance has a single management domain for core management components and can add VI workload domains for different workload types. A fleet can include one or more VCF instances and can span a single region or two regions. The VCF planning article describes a fleet as having one instance of VCF Operations and one instance of VCF Automation serving across the managed instances and domains.

This hierarchy matters when an operator reviews an object. A cluster setting can be local to one vCenter. A domain operation can affect multiple clusters associated with that vCenter. A fleet identity or license change may reach several VCF instances. A private-cloud grouping may include more than one fleet. The UI location and target selector are part of the change validation, not just navigation.

| Scope | Contains | Administration question |
|---|---|---|
| Cluster | ESX hosts and their shared compute capacity | Which hosts and workload placement are affected? |
| Workload domain | Clusters under a dedicated vCenter | Which domain lifecycle and owners are involved? |
| VCF instance | Management domain and one or more workload domains | Which VCF environment is the target? |
| VCF Fleet | One or more VCF instances under shared fleet management | Which fleet-level policies and services apply? |
| VCF Private Cloud | One or more VCF Fleets | Which broader consumer or organization grouping is in scope? |

### Separate fleet services from instance resources

Fleet-level management consolidates tasks that apply across the fleet, such as centralized identity, passwords, certificates, configuration management, tags, lifecycle, and licensing. A workload domain still has its own compute, network, storage, and vCenter resources. The fleet console does not erase the instance and domain boundaries. Use it for cross-fleet functions while confirming whether a particular setting is fleet-wide or scoped to one instance or component.

One VCF Operations and one VCF Automation instance in the fleet model serve administration and consumption across the managed instances, according to the cited planning guide. Plan these shared components for availability and access from every managed location. Network reachability, identity source integration, certificates, and backup must work across the fleet. If a region is isolated, determine which central features remain available and what local operations are required during a connection interruption.

### Use the target selector and scope as change controls

Before a fleet operation, verify the selected fleet and the affected VCF instances. Before an instance operation, confirm the management domain or workload domain. For a vCenter or cluster operation, validate the actual inventory object and its parent. Record expected impact and affected owners. A correct action applied to the wrong instance can create cross-region outage or configuration drift.

Use a written mapping of region, fleet, VCF instance, workload domain, vCenter, cluster, and owner. Keep it current when the fleet expands. The mapping should identify the central VCF Operations and Automation endpoints, local management networks, domain administrators, and escalation contacts. This is especially important when region labels, instance names, and workload-domain names are similar.

### Plan for fleet growth and boundaries

When adding another VCF instance, decide whether it belongs to an existing fleet or a separate one. Consider identity trust, network connectivity, software lifecycle coordination, licensing, data residency, and administration. A shared fleet reduces duplicated central management but creates dependencies on the central components and connectivity. Separate fleets provide stronger administrative separation but require separate management services and operating procedures.

For a two-region fleet, record the central service location and the network path from each instance. Measure expected management latency against the supported design and verify that DNS, NTP, and certificate endpoints resolve from both locations. Assign a named owner for cross-region connectivity and a backup operator who can reach the console during a regional outage. Document which changes may be performed locally when the fleet connection is unavailable and which must wait for central management to recover. This turns the architecture diagram into an operating decision.

Keep the inventory map versioned with the change records. When an instance is renamed, migrated, or removed, update the mapping before the next fleet-wide task. Include the instance identifier and vCenter FQDN so operators do not rely on display names alone. For a quarterly access review, compare the map with effective role assignments and remove groups that no longer have an owner or a target domain.

Do not assume the largest grouping is the correct one. A security boundary may require a separate fleet even when teams share a region. A multi-region platform may use one fleet when centralized management and connectivity meet the design requirements. Document the reasons and operational behavior during central service outages.

## How it works in practice

Two VCF instances run in two regions and leadership wants a single fleet-level view. Workload teams must retain their current vCenter ownership.

1. Inventory each region's VCF instance, management domain, workload domains, vCenters, and cluster owners.
2. Confirm the fleet architecture supports one shared VCF Operations and one VCF Automation instance for the intended scope.
3. Validate network reachability, identity trust, DNS, NTP, certificates, and backup paths between central services and both regions.
4. Define which teams can perform fleet-wide tasks and which remain limited to an instance or workload domain.
5. Add the second VCF instance to the intended fleet using the supported workflow, and verify registration and inventory.
6. Test that an authorized operator can view both instances and that a domain administrator still sees only the delegated scope.
7. Record the fleet map and outage procedure for loss of connectivity to the central management components.

If the second instance appears in inventory but fleet-wide services are incomplete, check onboarding status, identity integration, certificates, and component health. Avoid making local domain changes to compensate for an incomplete fleet registration.

:::predict An operator is about to apply a configuration change and sees two similarly named objects, one under each VCF instance. What should they verify before selecting the target?
Verify the instance, parent hierarchy, and intended workload domain in the target selector against the change record. Similar names do not establish shared scope. A fleet view can show multiple instances, but the action must be grounded in the selected instance and resource boundary.
:::

:::warning Common pitfalls
- Treating a fleet and a VCF instance as interchangeable names for the same scope.
- Assuming fleet-wide administration removes workload-domain vCenter boundaries.
- Applying a fleet-level change without checking the selected fleet and target instances.
- Adding a remote instance before validating central connectivity and identity trust.
- Duplicating fleet components in a way that conflicts with the documented architecture.
- Using similar instance or domain names without a region and owner mapping.
:::

:::exam-lens Exam focus
- Explain the relationship between clusters, workload domains, VCF instances, fleets, and private clouds.
- Identify which components and administrative functions operate at fleet level.
- Distinguish shared management services from instance and workload-domain resources.
- Validate target scope before applying fleet or instance changes.
:::

## Summary

- A VCF Fleet groups one or more VCF instances for shared administration.
- Each workload domain has its own vCenter, and each instance has a management domain.
- The cited fleet model has one VCF Operations and one VCF Automation instance.
- Shared fleet services depend on connectivity and identity across managed locations.
- Use a region-to-cluster scope map before operating on similar instances or domains.
