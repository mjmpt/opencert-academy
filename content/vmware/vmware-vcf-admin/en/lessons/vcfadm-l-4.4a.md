---
id: vcfadm-l-4.4a
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.4]
title: "Choose a VCF Automation delivery model"
summary: "Map provider, organization, and consumer responsibilities to the VCF Automation service model."
scenario: "An infrastructure team is replacing email-based VM requests with governed self-service across two business units."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
    title: "Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["the org admin can track", "content hub is used to manage content", "policy as code"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
    title: "VMware Cloud Foundation Automation: All Apps Organization Configurations"
    checked: 2026-12-18
    expect: ["region quota has been allocated", "networking plumbing is in place", "org admin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An infrastructure team is replacing email-based virtual machine requests with governed self-service for two business units. Each unit needs a separate catalog, different network access, and a clear monthly resource boundary. The platform team owns the physical estate, but it does not want to approve every ordinary deployment. The change ticket asks the administrator to choose an automation model and identify who will configure each layer.

A successful design must let consumers act quickly while keeping provider controls intact. The team must understand the provider portal, organizations, regions, projects, and the consumer catalog as related boundaries. It must also decide what automation means in this environment. A portal can expose a manual process more conveniently, but a useful private cloud connects requests to resource allocation, policy, lifecycle actions, and operational visibility.
:::

## What you need to know

### Provider and consumer responsibilities

VCF Automation supports a provider model and a consumer model. Provider administrators prepare the platform. They connect infrastructure, establish regions, allocate capacity, and define the network and identity foundations that organizations will use. Organization administrators then configure their organization's projects, users, content, and policies within the scope allocated by the provider. Project users consume approved services through self-service.

This delegation is important. The provider should retain control of the shared infrastructure and the amount of capacity offered. Organization administrators should be able to shape how their teams consume the allocated capacity without gaining unrestricted control of the provider estate. A well-designed handoff specifies the organization, region, quota, network choices, and support owner. It does not merely create a login and leave the organization administrator to discover missing dependencies.

### Service hierarchy and isolation

A region represents a provider-defined pool and service boundary that can be offered to organizations. An organization is a tenant boundary for users, projects, policies, and resource visibility. Projects organize work within an organization and can apply more specific ownership and access rules. Consumers request resources through the catalog or supported interfaces within those boundaries.

These constructs answer different questions. Regions answer where capacity and services come from. Organizations answer which tenant owns a set of consumption resources. Projects answer how an organization divides work. Roles answer which operations a user may perform. A quota sets a resource ceiling, while a policy can constrain placement, sizing, approvals, or lifecycle behavior. Administrators should not use one construct as a substitute for another. Creating two projects does not by itself create two provider regions or establish a hard tenant boundary.

### Automation components

VCF Automation presents services through provider and organization experiences. The provider configures infrastructure and service availability. The organization administrator prepares projects, policies, networks, and content. The catalog is the consumer-facing entry point for approved offerings. Content Hub helps administrators manage reusable items such as images, libraries, blueprints, and workflows. Policy as Code allows supported governance rules to be represented and managed as YAML, so policy intent can be reviewed and reproduced.

Automation may also connect catalog requests to day-two actions and external systems. Event subscriptions can react to lifecycle events and invoke an action or workflow. Orchestrator workflows handle defined sequences of tasks. An integration can call an external system when a request needs a record, approval, or post-deployment registration. Such components extend the service, but they do not replace identity controls, network design, or operational ownership.

| Model element | Primary question answered | Typical owner |
|---|---|---|
| Region | Which provider capacity and services are offered? | Provider administrator |
| Organization | Which tenant owns users and consumption? | Provider and organization administrators |
| Project | Which team or application groups resources? | Organization administrator |
| Policy | Under what conditions may a request proceed? | Organization or provider role, by scope |
| Catalog item | What can a consumer request? | Content owner and organization administrator |

### Choose the right operating model

A centralized model keeps most catalog and policy work with the provider team. It can suit a small environment with a single service desk, but it risks making provider staff a bottleneck. A delegated model allows organization administrators to manage their own projects and approved content. This improves local autonomy, but requires clear role assignment and a reviewed handoff. A federated operating model may coordinate multiple regions or organizations, but teams must still define where each request is placed and who handles incidents that cross those boundaries.

The right model follows the organization's operating responsibilities. If the business unit can support its own users and policies, delegation may be appropriate. If the provider must control each network and image, central ownership may be safer. In either case, consumers should see a concise catalog with understandable sizes, placement expectations, and lifecycle behavior. Avoid publishing a raw collection of infrastructure objects and expecting users to infer which ones are safe.

## How it works in practice

The provider team receives a request to onboard Finance and Engineering. Finance needs a tightly controlled application project. Engineering needs a sandbox project. The team records the decisions before configuring the portal:

1. Confirm which VCF Automation region will supply each organization's capacity. Check the provider's available resource and network inventory.
2. Define separate organizations when the groups require separate tenant administration and resource visibility. Do not rely on project names alone to provide that separation.
3. Allocate a region quota for each organization based on an approved capacity plan. Record which provider administrator can change the allocation.
4. Assign an organization administrator for each tenant. Give each person only the roles needed to configure its projects, users, and policies.
5. Create projects that reflect application or team ownership. Add project users and confirm that their visibility is limited to the intended scope.
6. Configure organization networks and publish only the supported network options. Validate routing and policy before consumers receive access.
7. Add approved VM images and catalog items. State the expected size, owner, and lifecycle behavior in the item description.
8. Create policies for the required governance controls. For example, a project may require an approval for a high-cost size or restrict deployment to an approved network. Test both a permitted request and a denied request with a non-production project.
9. Have a consumer submit a representative request. Verify the resulting resource appears in the intended project, uses the intended network, and is visible to the correct organization administrator.
10. Document the provider escalation route and the organization's support responsibilities before opening the catalog to production users.

This process turns an informal handoff into a checkable service contract. The provider owns platform capacity and shared foundations. The organization administrator owns tenant configuration within that allocation. The consumer receives a request path that already reflects the organization's operational rules.

Trace the request from the signed-in user through project membership to the published catalog item. Record the last point at which the two projects behave alike. A difference in visibility before submission calls for a different investigation from a provisioning failure after approval.

:::predict A project user cannot see an approved VM item that another project can see. The provider confirms the region is ready. Should provider-wide permissions be expanded?
No. Check the organization publication, project assignment, and user scope for the affected project before changing provider access.
:::

:::warning Common pitfalls
- Treating a region as a project. A region provides provider capacity and service scope. A project organizes consumption inside an organization.
- Giving an organization administrator provider-level access to simplify setup. Assign the narrowest role that can complete the delegated task.
- Publishing images before validating their network and lifecycle assumptions. Test a representative deployment first.
- Assuming a quota is an approval policy. A quota limits consumption. An approval policy governs whether a request may proceed.
- Creating a catalog with infrastructure terminology only. Describe the consumer outcome, expected ownership, and lifecycle.
- Handing off an organization without an escalation path. Record which team owns shared infrastructure failures and which team supports tenant configuration.
:::

:::exam-lens Exam focus
- Distinguish provider, organization, project, policy, and catalog responsibilities.
- Select a delegation model that matches the organization's support and governance boundaries.
- Explain how regions and quotas relate to tenant consumption.
- Trace a consumer request from catalog selection through policy and resource placement.
:::

## Summary

- Provider administrators prepare shared capacity and service foundations.
- Organization administrators manage delegated tenant configuration within provider boundaries.
- Regions, organizations, and projects represent different scopes.
- Catalogs, Content Hub, policies, and extensibility connect self-service to governed operations.
- Validate access, placement, network behavior, policy outcomes, and support ownership before production onboarding.
