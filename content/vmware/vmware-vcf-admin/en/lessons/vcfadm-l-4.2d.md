---
id: vcfadm-l-4.2d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.2]
title: "Plan fleet lifecycle updates"
summary: "Use VCF Operations lifecycle workflows to plan component order, maintenance windows, and post-update checks."
scenario: "A security advisory requires a patch across two VCF instances and several workload domains. The maintenance window is six hours, and an application owner requires the database cluster to remain available. The administrator must build and review an update plan before execution."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["unifying day 2 tasks under a single vcf operations ui", "orchestrating upgrades", "automated upgrades across multiple clusters"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/whats-new-in-vmware-cloud-foundation-9-0/
    title: What's New in VMware Cloud Foundation 9.0
    checked: 2026-12-18
    expect: ["fleet-wide health", "upgrades to patching", "configuration drift"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A security advisory requires a patch across two VCF instances and several workload domains. The maintenance window is six hours, and an application owner requires the database cluster to remain available. The administrator must build and review an update plan before execution.

VCF 9 consolidates Day 2 lifecycle tasks in VCF Operations and supports version management and orchestrated upgrades. Central orchestration helps coordinate a fleet, but it does not remove the need to understand dependencies, scope, and application requirements. An update plan should identify target versions, component order, prechecks, cluster groups, duration, and verification criteria before the maintenance window begins.
:::

## What you need to know

### Lifecycle management provides a coordinated workflow

The VCF 9 Operations article describes unified Day 2 lifecycle tasks in one VCF Operations UI, version control, upgrade orchestration, fewer host reboots, and automated upgrades across multiple clusters. Use the supported VCF Operations lifecycle workflow for the installed version. Do not patch individual components manually when the supported orchestration manages their dependencies.

The update plan is a dependency graph, not merely a list of binaries. Management services and workload domains may require a particular order. The workflow reports steps and prerequisites. Review the plan before execution to understand which component changes first, what tasks are automated, and where an operator must approve or validate. A plan that passes prechecks can still be unsuitable if it conflicts with the application maintenance window or capacity constraints.

### Define scope and target versions

Identify whether the advisory applies to the VCF fleet, an instance, a workload domain, or a particular component. Compare current and target versions against the supported upgrade path. Include management domain components, NSX, vCenter, ESX, storage and other managed appliances where relevant. Do not assume every domain is at the same baseline or can be updated in one wave.

Use the lifecycle inventory and compliance view to find drift. Record each instance and domain's current version and desired target. Confirm the software depot or update source is available and that packages are synchronized. Verify license and component prerequisites. A fleet-level plan can contain many targets, but each target must be valid for its source version and hardware design.

### Protect workloads and maintenance objectives

Maintenance planning should account for application availability, vSphere HA and DRS behavior, workload placement, storage health, network redundancy, and resource headroom. The example database cluster needs service continuity. Decide whether workloads are protected by cluster redundancy, application replication, backup, or a coordinated application shutdown. Confirm owners and failover tests before the infrastructure change.

Estimate the window using the workflow plan, component count, host reboots, and required validation time. Schedule noncritical clusters separately from critical databases when a single wave could consume the entire window. If the workflow supports automated upgrades across clusters, use concurrency only when resource capacity and application dependencies allow it. Parallelism can shorten execution but may increase contention and reduce recovery options.

### Validate prerequisites, backups, and stop conditions

Before execution, confirm component health, host compatibility, cluster capacity, datastore free space, network reachability, DNS/NTP, certificates, and backup status. Resolve active alarms and failed lifecycle tasks. Check that management component backups are current and that the recovery procedure is known. Ensure the update source and required packages are available before starting.

Set explicit stop conditions. Examples include an unexpected failed precheck, a component not returning healthy, an application health check failing, insufficient free capacity, or an update step exceeding the approved window. Record who can approve continuation and who can invoke rollback or recovery. A controlled stop is preferable to continuing a sequence when a dependency is in an unknown state.

| Plan element | Example value for the change | Verification |
|---|---|---|
| Scope | Two VCF instances, management domains and selected workload domains | Target inventory agrees with advisory and owner list |
| Target | Vendor-supported patched baseline | Lifecycle plan lists valid source-to-target steps |
| Sequence | Management dependencies before selected workload domains | Workflow order reviewed and approved |
| Availability | Database service remains available | Application owner confirms redundancy and health checks |
| Window | Six hours including post-update validation | Estimated steps and reboot time fit with reserve |
| Stop condition | Database health or component health check fails | Named approver and recovery contact available |

### Verify the result and maintain lifecycle records

After the workflow completes, verify component versions, lifecycle compliance, health, and inventory. Test the services that matter to the workload owners, including database read/write checks, network paths, and application endpoints. Confirm that no component remains in a pending or failed state. Record actual duration, deviations, and follow-up tasks.

If an upgrade fails, identify the exact component and workflow step. Collect logs and health state before retrying. Determine whether the failure is a prerequisite issue, an external service failure, or a component upgrade failure. Follow the supported remediation for that step. Do not restart the entire fleet workflow or manually alter component versions without a documented recovery path.

## How it works in practice

The update applies to a management domain and three workload domains. One domain hosts the database application. VCF Operations estimates a five-hour workflow, leaving one hour in the approved window.

1. Confirm current and target versions for each instance and domain, and verify supported upgrade paths.
2. Review workflow dependencies and host reboot steps. Separate the database domain into a later wave if the plan cannot preserve service availability.
3. Check health, capacity, storage, network, update package availability, certificates, and recent backups.
4. Ask the database owner to confirm failover behavior and define a service health test before the window.
5. Set stop conditions and assign one change lead, one application verifier, and an infrastructure recovery contact.
6. Execute the reviewed VCF Operations plan and monitor each step. Stop if a component remains unhealthy or the approved time reserve is exhausted.
7. Verify versions and health, test database service and dependent application paths, and record the actual outcome.

If a host reboot takes longer than expected, recalculate remaining time before beginning another cluster. Do not treat the original estimate as authority to exceed the approved window. A staged plan and explicit reserve protect recovery time.

:::predict The lifecycle plan lists a target version, but one component reports an unmet prerequisite and the maintenance window is short. What is the correct next decision?
Treat the prerequisite and the approved maintenance objective as stop conditions. Verify the supported workflow, component order, backup and recovery readiness, and whether the window can accommodate the plan. A target version alone is not evidence that the update is ready.
:::

:::warning Common pitfalls
- Treating lifecycle orchestration as proof that all application impact has been assessed.
- Applying a target version without verifying the source-to-target path for every instance.
- Starting with active alarms, failed tasks, stale backups, or insufficient capacity.
- Updating critical and noncritical domains in the same wave without workload-owner review.
- Using maximum parallelism without checking capacity, dependencies, and recovery options.
- Continuing after a component or application health check fails.
- Retrying or manually changing component versions without preserving workflow logs and recovery guidance.
:::

:::exam-lens Exam focus
- Explain unified fleet lifecycle management in VCF Operations.
- Scope targets and verify supported component upgrade paths.
- Prepare prerequisites, backups, capacity, maintenance order, and stop conditions.
- Validate component compliance and application health after the workflow.
:::

## Summary

- VCF Operations coordinates Day 2 updates and upgrades across the VCF environment.
- Review component order, source and target versions, and workload maintenance needs.
- Confirm health, capacity, backups, connectivity, and update packages before execution.
- Use explicit stop conditions and reserve time for recovery and post-update tests.
- Record version, health, application validation, and any deviations after completion.
