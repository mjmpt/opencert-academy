---
id: vcfadm-l-4.4b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.4]
title: "Plan regions and tenant allocation"
summary: "Use provider regions, organization quotas, and projects to model service capacity and tenant ownership."
scenario: "A provider must onboard two tenants with different capacity and network needs."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
    title: "VMware Cloud Foundation Automation: All Apps Organization Configurations"
    checked: 2026-12-18
    expect: ["region quota has been allocated", "networking plumbing is in place", "org admin"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
    title: "Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["the org admin can track", "organization portal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A service provider is onboarding Finance and Engineering into a shared VCF Automation environment. Finance requires predictable capacity for a payment service and strict visibility boundaries. Engineering needs a sandbox that can grow and shrink during development. Both groups must use approved network services, but the platform team wants a common operating model. The provider administrator must decide how regions and tenant allocations represent the service before creating projects.
:::

## What you need to know

### Region as a provider boundary

A region groups provider capacity and services that can be offered for consumption. It is not simply a label attached to an application. The provider uses the region model to present a defined supply of infrastructure and network options to organizations. When an organization is onboarded, the provider allocates the intended region and a quota. This gives the tenant a bounded share of resources while leaving shared infrastructure administration with the provider.

A region decision should reflect operational reality. If two sites have different capacity, network reachability, maintenance windows, or service availability, exposing them as though they were identical can confuse consumers and complicate placement. The provider should document what the region offers, which teams support it, and any restrictions consumers need to understand. Names such as `east-prod` are useful only when the name corresponds to a real service distinction.

### Tenant and project scope

An organization provides a tenant administration and visibility boundary. Organization administrators manage the delegated configuration and can track their organization's projects, users, policies, and resource use through the organization experience. Projects divide that organization's work into application or team scopes. They do not replace the region or organization boundary.

A quota is a capacity allocation or ceiling. It helps prevent one organization from consuming resources beyond its intended share. It does not by itself decide whether a particular request is allowed, whether an approval is required, or which network the workload may use. Policies and project configuration address those decisions. Administrators should model these separately so that a capacity issue is not confused with an authorization issue.

| Construct | Scope | Example decision |
|---|---|---|
| Region | Provider supply | Which capacity and services are offered? |
| Organization | Tenant | Which administrators and users own consumption? |
| Project | Team or application | Which users manage related resources? |
| Quota | Resource capacity | How much may the tenant consume? |
| Policy | Request conditions | Which sizes, networks, or approvals apply? |

### Allocation and governance

Allocation starts with an inventory of available capacity and a service promise. The provider should account for current use, operational reserve, and expected growth before assigning quotas. The organization administrator should know whether the quota represents a hard limit or a planning value in the configured service. Never infer behavior from a dashboard label alone. Verify the product configuration and test a request near the boundary in a safe project.

Tenant isolation also depends on identity and network configuration. Assign organization administrators deliberately, scope project membership, and expose only approved network options. A quota does not isolate traffic. A project does not create routing. The provider and tenant administrators must coordinate on these layers and define who handles a failed request caused by exhausted capacity versus a missing network entitlement.

## How it works in practice

For onboarding, the provider has one region with two clusters and a defined network portfolio. Finance receives a conservative allocation for production. Engineering receives a smaller starting allocation for its sandbox, subject to periodic review.

1. Inventory available compute, memory, storage, and network services. Record existing commitments and operational reserve.
2. Define what the region offers and which provider team owns shared service incidents.
3. Create or select each tenant organization based on required administration and visibility boundaries.
4. Assign an organization administrator and confirm the account can see only the delegated organization.
5. Allocate a quota based on approved demand. Record the review date and escalation owner for changes.
6. Create projects for the payment application and engineering sandbox. Give users membership only in the project they support.
7. Configure the relevant network options and request policies. Keep production network access unavailable to the sandbox unless there is a documented requirement.
8. Test a normal request, a request that exceeds the planned quota, and an attempt to select an unapproved network. Confirm the system's actual behavior and user-facing message.
9. Review organization-level utilization with each tenant administrator. Adjust allocations through the provider process rather than by giving tenants shared-infrastructure privileges.

This setup gives the provider a consistent supply boundary and gives each organization a clear share. Different project policies can express workload needs without inventing separate provider regions for every application.

### Worked allocation review

Suppose an operations review finds 180 units of memory capacity available for tenant allocation after existing commitments and the provider reserve are accounted for. Finance has an approved forecast of 70 units, while Engineering has approval for 35 units. These figures are planning inputs for this example, not product defaults. The provider records the allocation and reserve explicitly:

```text
allocatable_after_reserve = 180
finance_allocation = 70
engineering_allocation = 35
unallocated_for_growth = 75
```

The provider does not turn the remaining 75 units into an untracked promise. It records that capacity as unallocated growth and reviews it at the next planning cycle. Finance and Engineering each receive an organization quota based on the approved allocation. Within Finance, a production project and a test project can receive different policy treatment. The test project should not inherit the production network entitlement simply because both projects belong to Finance.

The administrator then tests the boundary in a non-production project. A request that fits the approved size and network should proceed. A request for an unavailable size should produce the expected policy or capacity response. A user from Engineering should not see or select Finance's production network. The team records the outcome, the user identity, and the request details in the change ticket. If the behavior does not match the design, the team corrects the quota, policy, or entitlement before onboarding consumers. It does not solve the mismatch by granting provider administrator privileges to tenant users.

Keep allocation and consumption in separate columns. Available quota describes how much the tenant may consume. The list of selectable networks reflects which resources the provider and organization have made available to this project. Check the intended tenant boundary before copying another project’s settings.

:::predict Tenant North has remaining quota, but its project cannot select the required network. Tenant South can select it. Should North receive more quota?
No. The evidence identifies network availability or project exposure as the immediate gap. Confirm provider readiness and North’s project configuration before adjusting allocation.
:::

:::warning Common pitfalls
- Creating a region for every project. Regions describe provider supply, while projects organize tenant work.
- Treating quota as a security control. It manages capacity and does not replace identity, network, or policy controls.
- Allocating all available capacity. Keep operational reserve and account for existing commitments.
- Assuming tenant administrators can modify provider allocations. Define a provider change path.
- Publishing a region without documenting its services and support owner. Consumers need to know what they can request and where incidents go.
- Relying on project names for isolation. Verify membership, policies, and network entitlements.
:::

:::exam-lens Exam focus
- Explain the different scope of region, organization, and project.
- Relate quotas to capacity allocation, not authorization.
- Identify provider and tenant responsibilities during onboarding.
- Validate that network and identity controls match the intended tenant boundary.
:::

## Summary

- A region describes provider capacity and services offered to tenants.
- Organizations establish tenant administration and visibility.
- Projects organize work within an organization.
- Quotas govern capacity. Policies and entitlements govern request conditions.
- Test real access and boundary behavior before onboarding consumers.
