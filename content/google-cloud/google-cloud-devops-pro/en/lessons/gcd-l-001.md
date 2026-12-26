---
id: gcd-l-001
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.1
lang: en
title: Resource hierarchy for ownership and inherited governance
summary: Design a hierarchy that assigns projects to durable owners, places shared services centrally, and applies
  access and organization policies at the right boundary.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
  title: About resource hierarchy
  checked: '2026-12-13'
  expect:
  - The Google Cloud resource hierarchy lets you organize your cloud resources into a parent-child structure
- url: https://docs.cloud.google.com/iam/docs/resource-hierarchy-access-control
  title: Using resource hierarchy for access control
  checked: '2026-12-13'
  expect:
  - Resources inherit the allow policies of the parent resource
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional health analytics company has twelve production projects created by individual engineers. An audit finds that two projects have broad Editor grants and an inherited policy is difficult to trace. The platform team needs a hierarchy that keeps ownership with the company, separates regulated workloads, and makes access review predictable.
:::

## What you need to know

### The hierarchy is an ownership and policy tree

Google Cloud organizes resources under an organization, optional folders, and projects. Service resources such as virtual machines and buckets belong to a project. Except for the top resource, each resource has one parent. This tree is operationally important because organization policies and IAM allow policies can be set on parent nodes and inherited by descendants.

The organization resource represents the company and is the root for centrally managed folders and projects. The company retains project ownership when an employee leaves. Folders provide optional groupings inside an organization. They can represent legal entities, teams, environments, or a combination, but a folder should have a clear policy or administration purpose. Projects are the main containers for service resources, APIs, billing association, and many permissions.

Do not treat folders as network boundaries or separate organizations. A folder groups resources and provides policy attachment and delegation points. A project can be moved within the hierarchy by administrators, but moving it changes which parent policies apply. That can affect access and permitted configurations. Plan project moves as governance changes and inspect effective policy after the move.

### Make policy inheritance intentional

An IAM allow policy grants roles to principals. A resource's effective allow policy includes grants on the resource and inherited grants from ancestors. A folder-level grant can therefore reach every project below it. A convenient binding for a team can become excessive if unrelated workloads share the same folder.

Organization Policy uses constraints to restrict how services can be used. It is separate from IAM. IAM answers who can do an action. An organization policy constraint can restrict which actions or configurations are allowed even for an otherwise authorized principal. Both controls can apply at organization, folder, and project scopes. Use a parent policy for a rule that should apply broadly, then use documented inheritance and exceptions for specific workloads.

For data residency, the `gcp.resourceLocations` constraint can limit locations for supported resources when they are created. It is not a universal promise about where all customer data is stored or processed. Google documents service-specific behavior and exceptions. Existing resources are not automatically moved or deleted when the constraint is introduced. Some services may have child-resource behaviors that need special review. Treat the policy as a preventive guardrail, then verify the exact service and data requirements separately.

### Separate governance from workload ownership

A practical hierarchy often has folders for production, nonproduction, and shared infrastructure, with projects grouped below them by application or team. This creates a small number of useful policy boundaries. A regulated workload can receive a narrower location policy without forcing unrelated development projects into the same exception process.

A folder tree that mirrors every reporting line tends to become fragile. Teams reorganize, but production ownership and policy boundaries should remain understandable. Prefer stable boundaries based on environment, regulatory scope, or administration. Use project labels for filtering and cost reporting where labels are suitable. Labels do not replace hierarchy or policy enforcement.

| Mechanism | Main purpose | Example decision |
|---|---|---|
| Organization | Company-wide ownership and baseline controls | Restrict who may create projects |
| Folder | Delegate administration and scope policy | Separate regulated production from sandbox |
| Project | Contain services, APIs, billing association, and access | Give one application team project-level duties |
| Label | Add searchable metadata | Mark cost center or service owner |

## How it works in practice

A platform team can inventory the current tree before reorganizing it. In the console, open **IAM & Admin**, then **Manage resources**. Expand the organization and record each folder, project, owner group, and relevant policy. Check inherited IAM policies at each level, not only the policy displayed on an individual project.

For a project created under “No organization,” confirm its owner and dependencies before migrating it. A project that is outside the company organization will not inherit the company’s folder and organization policies. Moving it can also change the applicable access policy. Schedule a review with the service owner and identity team before performing the move.

Suppose the company creates `regulated-production` and `engineering-nonprod` folders. Put only workloads with the matching lifecycle and compliance needs below each folder. Assign group-based roles at the narrowest level that serves the team. Avoid granting broad roles to an entire organization merely to simplify onboarding. For a common data location requirement, configure and test the location constraint in a nonproduction folder first.

The following illustrative policy denies creation in an excluded geographic group. Confirm the chosen values against the supported services and the company’s actual residency requirement before applying it.

```yaml
name: organizations/123456789012/policies/gcp.resourceLocations
spec:
  rules:
  - values:
      deniedValues:
      - in:asia-locations
```

A successful policy write is not proof that every service stores or processes data only in allowed regions. Confirm the service’s residency documentation, inspect existing resources, and test deployment workflows that create dependent resources. Roll out to a pilot folder, monitor failed deployments, then expand only after owners have validated the results.

For IAM review, follow a principal from its direct project binding up through parent folders and organization. When a project owner reports unexpected access, inspect inherited allow policies and any applicable deny policy. Removing a local binding will not remove a grant inherited from a parent. The durable correction belongs at the scope where the overly broad grant was made, subject to the owner’s approval.

Keep a simple decision record with the policy owner, target folder, affected projects, test result, exception process, and review date. This reduces the chance that an emergency exception becomes a permanent undocumented rule. Make project creators use approved folders so new projects receive the intended baseline from the start.

:::warning Common pitfalls
- **Putting all projects in one folder.** This makes broad inheritance convenient but can combine workloads with different administrators or controls. Split at meaningful policy boundaries.
- **Assuming a project-level IAM view is complete.** Parent grants can provide access. Inspect inherited policies and the hierarchy.
- **Using IAM as a residency control.** IAM grants or denies principals access. Use the supported location constraint for creation restrictions and verify service-specific data handling separately.
- **Expecting a new constraint to repair old resources.** Existing resources remain. Inventory and remediate them with service owners.
- **Treating labels as guardrails.** Labels help identify resources but do not enforce policy inheritance.
:::

:::exam-lens Exam focus
- Choose organization, folder, or project scope based on the intended administrative boundary.
- Trace inherited access from parent nodes before changing a project binding.
- Distinguish IAM authorization from Organization Policy constraints.
- Recognize that location constraints govern supported resource creation behavior, not every data processing or storage commitment.
:::

### Case review: Hierarchy review

During a quarterly access review, a project-level IAM page shows no direct Editor binding for a contractor, yet the contractor can still edit resources. The project is under `analytics-prod`, which inherits a group grant from its parent folder. A second explanation is that the user has a direct role through another group, or that a service-specific permission is being mistaken for broad editing. Compare the effective policy and group membership before changing anything. The folder binding is the strongest lead because inheritance is expected in the resource tree, but confirm the principal and role at each ancestor. If the folder grant is broader than its stated purpose, narrow the grant at that parent or move the project only through an approved governance change. Removing a nonexistent project binding cannot fix inherited access. Record affected descendants and retest a representative user after the correction.

:::predict The project page has no direct Editor binding, but a user can edit resources. What evidence should determine whether the folder grant is responsible?
Inspect effective IAM and ancestor bindings for the principal and groups, then verify the exact granted role.
:::

## Summary

- The organization, folders, and projects form a parent-child governance tree.
- Parent IAM and organization policies can affect descendants.
- Folders should represent stable delegation or policy boundaries.
- The resource location constraint has service-specific scope and is not retroactive.
- Review effective policies and existing resources before changing hierarchy or policy.
