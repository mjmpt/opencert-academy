---
id: vcfadm-l-4.4d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.4]
title: "Administer organizations and project networks"
summary: "Configure delegated organization administration and expose network options at the right project scope."
scenario: "An organization administrator must onboard an application team without exposing a production network to unrelated projects."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
    title: "VMware Cloud Foundation Automation: All Apps Organization Configurations"
    checked: 2026-12-18
    expect: ["org admin", "networking plumbing is in place", "organization"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
    title: "Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["organization portal", "projects, namespaces, policies, and users"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A platform provider has handed a new Organization to an internal application group. The organization administrator must create a project for a regulated payment service and another for development. Both teams need self-service, but only the payment project may attach to a production network. The provider has already prepared the region and its network services. The organization administrator must configure delegated access without changing provider infrastructure or relying on project names as a security boundary.
:::

## What you need to know

### Organization administrator responsibilities

The provider administrator prepares shared infrastructure and assigns an organization its region and available capacity. The organization administrator works inside that delegated scope. Typical tasks include organizing projects, assigning users, managing organization content, and defining policies and network choices that the provider has made available. This role enables local administration while keeping ownership of shared infrastructure with the provider.

A clean handoff identifies the organization administrator, allocated region, quota, network services, support route, and any restrictions. The organization administrator should verify the actual permissions of the assigned account before onboarding application users. A role name alone is not evidence that access is scoped as intended. Test with a separate user account and confirm which organizations, projects, resources, and configuration areas are visible.

Projects represent work areas inside an organization. They can separate teams or applications and provide a place to assign project users and govern consumption. They should reflect an operational owner. For example, a payment project can have a named service owner and change process, while a development project can have a separate set of users and lifecycle expectations. A project does not create its own region or automatically isolate network traffic.

### Network choices and scope

Network connectivity is layered. The provider must supply and operate the underlying network service. The organization administrator can expose only the network options allowed within the delegated configuration. Project policy and entitlements then determine which consumers may use each choice. Routing, IP assignment, DNS, and firewall behavior must all be checked in the actual deployment path. A label such as `production` does not enforce any of these controls by itself.

When a project should use a production network, make that choice explicit and limited. Keep it unavailable to development users unless a documented need requires access. If the Automation experience offers a network selection to a consumer, test whether the user is authorized and whether the workload can reach only intended services. Network visibility, network attachment, and permitted traffic are separate checks.

| Control | What it governs | Validation question |
|---|---|---|
| Organization membership | Tenant visibility and delegated administration | Can this administrator see only the assigned organization? |
| Project membership | Team access to project resources | Can a development user see payment resources? |
| Network entitlement | Which network options can be selected | Does the user see only approved networks? |
| Routing and services | Workload reachability | Can the deployed workload reach intended endpoints? |
| Firewall policy | Permitted traffic | Are required flows allowed and unwanted flows denied? |

### Policy and operational ownership

Policies can constrain request behavior, but the administrator must understand their scope and precedence. A project-specific rule may narrow what a project can request. Organization-wide rules can apply more broadly. Before enabling production access, document the intended outcome and test a positive and negative case. One request should successfully attach to an approved network. Another should be denied or lack the prohibited option. Record the user, project, network selection, and result.

Organization administration does not eliminate provider dependencies. If the region lacks a required network service, the organization administrator should request provider action instead of changing shared infrastructure. Define who handles failed IP assignment, routing outages, DNS problems, and policy questions. Clear ownership shortens incident response and prevents an application team from receiving excessive privileges as a workaround.

## How it works in practice

A newly onboarded organization has a payment application and a development team. The provider has supplied a production network and a sandbox network. The organization administrator prepares the tenant in a controlled sequence:

1. Sign in with the delegated organization administrator account. Confirm the organization identity, region allocation, and quota shown in the organization portal.
2. Review the provider handoff. Record the production and sandbox network identifiers, their intended uses, and the provider support contact.
3. Create two projects with explicit ownership: `payments-prod` for the payment service and `app-dev` for development. Use names that aid operators, but do not treat names as access control.
4. Add the payment service owner and operations staff to `payments-prod`. Add developers to `app-dev`. Avoid adding all organization users to both projects by convenience.
5. Configure the production network as an eligible choice only for the payment project, subject to the available project and policy controls. Configure the sandbox network for the development project.
6. Review organization and project policy. Check that the rules do not accidentally allow development consumers to select the production network.
7. Use a test account from each team to inspect the catalog and submit a representative request. Verify the selected project, network attachment, IP configuration, DNS, and reachability.
8. Confirm the negative case. A development user must not be able to request or attach the production network. If the option remains visible, inspect membership, network entitlements, and policy scope.
9. Record the outcome and the provider escalation path in the service runbook. Have the application owner validate service health before production release.

For example, after a development VM starts, the team checks its network adapter and assigned address, resolves the expected internal service name, and attempts only the documented sandbox dependencies. A separate payment test confirms its route to the payment service dependency. If the development VM can resolve or connect to a restricted production endpoint, the team treats that as an entitlement or firewall defect and pauses onboarding. It does not merely rename the network or hide the catalog description.

Write both expected and excluded networks in the project acceptance record. Test with the project member’s role. An organization administrator may see additional options, so a screenshot from that account can misrepresent the experience of the requester.

:::predict A new project can see the sandbox network but not production. Its ticket requests sandbox access only. Should the administrator expose production to make the options consistent?
No. The existing project view matches the stated need. Preserve the boundary and verify the sandbox deployment path.
:::

:::warning Common pitfalls
- Treating an organization administrator as a provider administrator. Keep delegated tasks within the organization's scope.
- Using project names as isolation. Verify membership, policies, and network entitlements.
- Assuming a visible network is correctly routed. Test address assignment, DNS, and reachability from a deployed workload.
- Giving every user access to every project. Assign membership according to application responsibility.
- Solving a missing provider service by granting broad privileges. Raise a provider request and preserve role boundaries.
- Testing only a successful deployment. Also test that prohibited users cannot select or reach restricted networks.
:::

:::exam-lens Exam focus
- Describe the organization administrator's delegated responsibilities.
- Distinguish organization membership, project membership, network entitlement, routing, and firewall policy.
- Select network choices based on project requirements and provider availability.
- Validate both allowed and denied consumer actions before onboarding.
:::

## Summary

- Provider administrators prepare shared infrastructure. Organization administrators configure their delegated tenant scope.
- Projects organize application ownership but do not independently create network isolation.
- Network visibility, attachment, routing, and permitted traffic require separate validation.
- Test using representative users and workloads, including a denied access case.
- Document provider dependencies and escalation ownership.
