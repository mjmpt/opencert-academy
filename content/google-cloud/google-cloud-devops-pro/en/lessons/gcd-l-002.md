---
id: gcd-l-002
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.1
lang: en
title: Shared VPC for centrally managed network foundations
summary: Place network ownership in host projects while allowing application teams to create eligible resources
  in service projects using approved shared subnets.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/vpc/docs/shared-vpc
  title: Shared VPC
  checked: '2026-12-13'
  expect:
  - Shared VPC allows an organization to connect resources from multiple projects to a common Virtual Private Cloud
    (VPC) network
- url: https://docs.cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
  title: About resource hierarchy
  checked: '2026-12-13'
  expect:
  - The hierarchy consists of the organization (root) at the top, followed by folders (optional) for grouping, and
    then projects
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
A logistics company runs separate production projects for its order API, data pipeline, and warehouse dashboard. Each team created a VPC, so security rules and subnet ranges now differ. The network group wants central control of routes and firewalls while application teams retain control of their compute resources.
:::

## What you need to know

### Host and service projects divide duties

Shared VPC connects eligible resources in multiple projects to a common VPC network using internal IP addresses. The project that contains the network is the host project. Projects attached to that host are service projects. A Shared VPC administrator enables the host and attaches service projects. A project cannot act as both host and service project at once, and a service project attaches to one host project.

The host project owns network objects such as the VPC network, subnets, routes, and firewall rules. A service project owns its application resources. A service project administrator can create eligible resources that use a subnet shared from the host, subject to the required IAM permissions. This separates network-impacting decisions from workload operations. Teams can manage instances without receiving permission to change shared routes or firewall rules.

Host and service projects must belong to the same organization, subject to a temporary migration exception described in the documentation. This design does not connect arbitrary projects across unrelated organizations. It is usually appropriate when one organization needs consistent network administration and distinct project ownership for teams or cost centers.

### Share only what teams should consume

An administrator can share all host project subnets or select individual subnets. Sharing all subnets includes future subnets, which can simplify broad internal platforms but may expose a new range to every attached service project. Individually shared subnets require explicit updates as teams receive new network access. Choose based on the organization’s change control and isolation needs.

Subnet access and project permissions are separate concerns. A user who can administer a service project does not automatically receive every network permission in the host project. Network administrators can grant service project principals access to specific shared subnets. Keep the network team’s ability to change network configuration separate from the application team’s ability to create resources on that network.

Shared VPC does not automatically migrate existing resources onto shared subnets. Attaching a project to a host establishes participation, but existing VMs may need to be recreated or migrated through a supported service process to use a shared subnet. A new VM can be configured to use an available shared subnet when the resource type and permissions allow it. Plan migrations around IP address changes, dependencies, and service-specific replacement behavior.

### Keep billing and ownership clear

Resources remain defined in their service project, even though they use a network in the host project. Billing for resources and outbound traffic is attributed according to the project where those resources are defined. A central network project therefore does not mean all workload charges move to the host project. This can preserve cost center reporting while centralizing network control.

The network design remains a VPC design. Shared VPC does not, by itself, create a firewall policy, route between every network, or grant access to subnets. Review firewall rules, routes, IP ranges, subnet regions, and service-specific eligibility. A VM using a regional subnet must be placed in a zone in the subnet’s region. Check the subnet and selected zone before deployment.

| Choice | Host project | Service project |
|---|---|---|
| Primary owner | Network platform team | Application or workload team |
| Typical resources | VPC, subnet, routes, firewall rules | VMs and eligible workload resources |
| Main access concern | Limit who can change shared connectivity | Allow approved subnet use without network administration |
| Cost center role | Central network resource ownership | Workload resource billing attribution |

## How it works in practice

First map projects to a single organization and select a host project with an owner group, billing arrangement, and operational lifecycle. Use a dedicated network project when the network team needs a distinct change boundary. Avoid placing unrelated production and test networks together if they need separate administrators or policy controls.

In the Google Cloud console, an administrator with the necessary permissions opens **VPC network**, selects **Shared VPC**, and enables the intended project as a host. The administrator then attaches service projects. The exact menu labels can change, so use the current Shared VPC setup guide for the console sequence and required roles. Verify each attachment in the host project before allowing workloads to deploy.

A useful deployment record identifies the host project, service project, subnet name, region, and intended workload. For example, an order API service project might consume `prod-apps/us-central1-apps`, while the analytics project receives a separate approved subnet. Grant subnet-level usage permissions only to the workload principals that need them. Keep route and firewall administration with the network group.

Before enabling an application team, test a representative resource in a nonproduction service project. Confirm that the resource deploys into the selected shared subnet, receives the expected internal address, and can reach only required destinations. Verify that the application team cannot edit host project routes or firewall rules. A successful instance creation alone does not prove that the security boundary is correct.

For a service project already running workloads, build a migration plan instead of assuming attachment changes network placement. Identify resources that cannot change networks in place, allocate replacement capacity, prepare health checks and rollback, then migrate a low-risk instance first. Preserve logs and deployment records so a failed connectivity test can be traced to the correct project and subnet.

Organization policies can further constrain eligible host projects or subnets. These constraints affect new attachments or new resources in documented ways, and some do not affect existing attachments or resources. Read the specific constraint’s behavior before using it as a migration control. Test the policy with the deployment identity that production pipelines use, because a human administrator may have different permissions.

:::warning Common pitfalls
- **Expecting project attachment to move existing VMs.** Attachment enables participation; existing resources may need recreation or a supported migration.
- **Granting service administrators network administrator permissions.** This defeats the separation of duties. Grant subnet use at the required scope.
- **Sharing every subnet by default.** Future subnets may become available more broadly. Share all only when that is the intended boundary.
- **Assuming the host project pays for every workload.** Workload resources are attributed to their service projects under the documented billing model.
- **Ignoring subnet region.** Choose a zone compatible with the subnet’s region and validate this in deployment configuration.
:::

:::exam-lens Exam focus
- Identify the host project as the owner of the shared network and service projects as workload containers.
- Select Shared VPC when teams need separate project administration with centrally managed networking.
- Distinguish permission to use a subnet from permission to administer its network.
- Plan explicit migration for existing resources rather than assuming attachment changes them.
:::

### Case review: Shared VPC ownership

A product team reports that a new service project cannot create a VM on subnet `apps-prod`. The host project owner confirms the subnet exists and the service project is attached. Two explanations remain: the VM request names a subnet in the wrong region, or the deploying identity lacks the required host-project network permissions. Read the failed operation details and compare the requested region and subnet URI with the subnet inventory. If they match, inspect the service account and its network-use permissions on the host project. A third possibility is an organization policy or quota restriction, which should be tested from the returned error rather than inferred from the project attachment. Attachment provides access to shared network resources under the configured model; it does not grant every workload identity permission to use every subnet. Keep billing and service ownership in their respective projects, and avoid moving the subnet simply to make the error disappear.

:::predict The VM request names the correct regional subnet and the error identifies a permission denial for the deployment service account. What should the administrator check next?
Review the required host-project network permissions for that service account and grant only the needed access.
:::

```oca-lab
{
  "id": "gcd-devops-002-shared-vpc-branch",
  "type": "branch",
  "title": "Resolve the shared subnet deployment failure",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "The service project is attached to the host project. The failed VM operation names subnet apps-prod-us in the requested region and reports a permission denial for the deployment service account. What do you inspect?",
      "choices": [
        {"label": "Check the service account's required network-use permissions on the host project and subnet.", "next": "verify", "verdict": "best", "outcome": "The evidence points to authorization at the shared network boundary.", "explain": "The operation reports permission denial and names the correct regional subnet. Confirm the exact principal and grant only the required host-project access."},
        {"label": "Move the subnet to the service project and retry with a project owner account.", "verdict": "avoid", "outcome": "Ownership and least privilege would be changed without diagnosing the denial.", "explain": "The subnet exists in the intended host project and the error identifies a principal. Moving it and using an owner account would obscure the permission gap."}
      ]
    },
    "verify": {
      "prompt": "A narrow network-use permission is added for the deployment identity. What evidence confirms the fix?",
      "choices": [
        {"label": "Repeat the deployment with the same identity and subnet, then confirm the VM operation succeeds.", "verdict": "best", "outcome": "The original failing path is tested directly.", "explain": "Keeping identity, region, and subnet constant isolates the permission change and produces useful audit evidence."},
        {"label": "Treat successful project attachment as proof and close the ticket without another operation.", "verdict": "avoid", "outcome": "The effective permission has not been validated.", "explain": "Attachment establishes the shared VPC relationship but does not prove this service account can use the subnet."}
      ]
    }
  }
}
```

## Summary

- Shared VPC makes selected host project networking available to attached service projects.
- Network and workload duties can remain with different teams.
- Project attachment does not automatically move existing resources to shared subnets.
- Share all or selected subnets based on the intended access boundary.
- Confirm organization membership, region, IAM, resource eligibility, and billing attribution.
