---
id: vcfadm-l-2.1
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.1]
title: "Choose a private cloud model for a workload"
summary: Compare private cloud goals with the operational choices in VMware Cloud Foundation.
scenario: A regional healthcare provider wants teams to provision test systems without waiting for a hardware ticket. The security team still requires central identity, network controls, and an audit trail. The infrastructure lead must decide whether a private cloud model fits and what it changes for the operations team.
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["modern way to build and manage your private cloud", "private cloud", "centralized"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/whats-new-in-vmware-cloud-foundation-9-0/
    title: What's New in VMware Cloud Foundation 9.0
    checked: 2026-12-18
    expect: ["what's new in vmware cloud foundation 9.0", "private cloud", "automation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A regional healthcare provider needs test environments for a new patient scheduling service. App teams open tickets for each virtual machine, network, and storage request. The queue delays testing by several days. The infrastructure lead proposes a self-service catalog, but the security team needs the same approval controls and audit records it uses today.

The team should first define the service and its guardrails. Private cloud is a way to deliver shared infrastructure through controlled, on-demand services. It does not mean every request is automatically approved. VMware Cloud Foundation (VCF) provides an integrated platform that can support this operating model. The design still depends on the organization's workload, service requirements, and operating skills.
:::

## What you need to know

### Private cloud is an operating model

A private cloud gives a defined group of users access to pooled infrastructure through a service interface. The provider controls who can request each service, which resources are available, and what policies apply. The pool may serve one organization or a restricted group of organizations. The important feature is the service model, not the physical location alone.

A virtualized data center can still be managed entirely through tickets. It may have clusters, templates, and automation, but if each consumer request requires an administrator to assemble resources by hand, users do not receive a cloud-style service. A private cloud adds a repeatable service path. Users select an approved service, enter permitted values, and receive resources under defined policies.

### Match the model to the workload

Private cloud can suit workloads that need local control, predictable integration with existing systems, or policy enforcement tied to an organization's own operations. It can also support teams that want self-service while keeping infrastructure under a central platform group. These are decision factors, not a promise that private cloud is always cheaper or easier.

The lead should record workload needs before choosing a service. Include availability targets, data handling rules, network reachability, expected growth, recovery needs, and how long the environment will exist. A temporary test system may need a short retention period and a small quota. A production database may need a stricter approval path, stronger recovery objectives, and a dedicated storage policy.

### Separate the user experience from the control plane

Self-service changes how a request reaches infrastructure. It does not remove the platform team's responsibility for the underlying services. The platform team defines templates, quotas, identities, network choices, storage policies, and lifecycle rules. Consumers use only the options exposed to them.

VCF brings infrastructure and cloud management capabilities together. Its components cover compute, storage, networking, and management functions. VCF Automation can expose governed services to consumers. VCF Operations can help operators observe health and capacity. These functions support an operating model, but the organization still has to decide who owns each service and how requests are approved.

| Operating approach | User experience | Platform team responsibility | Suitable when |
|---|---|---|---|
| Ticket-driven virtualization | A user requests each resource through a ticket | An administrator handles each request | Requests are rare, highly unique, or need manual review |
| Governed private cloud | A user selects an approved service and allowed options | The team maintains templates, quotas, policies, and service health | Requests repeat and controls can be encoded in services |
| Public cloud service | A user consumes a provider's service under that provider's model | The organization governs identity, data, connectivity, and use | The workload can use an external provider and service model |

The table compares common operating patterns. A company can use more than one pattern. A private cloud may coexist with public cloud services, but that does not make the user experience or responsibility model identical.

### Define the service boundary

Before enabling self-service, decide what the service includes. A virtual machine service might include an operating system image, a compute size, a network choice, and a storage policy. The service owner must also decide whether users can change those settings after deployment. If the service omits backup, patching, or deletion rules, consumers may assume someone else owns them.

The healthcare provider could publish a test VM service with a restricted network, a standard image, and a time limit. The service may permit developers to choose from a short list of sizes. Production systems should use a separate request path if they need additional approvals or recovery controls. Keeping the services distinct reduces the chance that a test shortcut becomes an unreviewed production practice.

### Measure value with service outcomes

The value proposition should be tied to a problem the organization can observe. The team can measure request wait time, failed deployments, policy exceptions, resource utilization, and time required to retire unused systems. A shorter queue alone is not enough if teams create duplicate environments or leave them running indefinitely.

Before the change, establish a baseline. For example, record how long a standard test environment takes from approved request to usable state. After publishing a service, compare that interval and check whether audit evidence remains complete. Also review consumption by team and capacity headroom. These measurements help the platform owner decide whether to expand the catalog or revise its guardrails.

## How it works in practice

The healthcare provider has a change window to publish its first development service. The infrastructure lead uses this sequence:

1. List the workload requirements. The service is for non-production tests, has no patient data, and must be deleted after a defined period.
2. Select the permitted infrastructure choices. The team chooses a standard VM image, two compute sizes, one restricted network, and a storage policy that meets the test service's needs.
3. Assign ownership. The platform team owns the template and its lifecycle. The application team owns guest configuration and test data.
4. Define access and limits. Only the scheduling application team can request the service. A quota prevents one team from consuming all available cluster capacity.
5. Test the request as a consumer. The platform team verifies that the request creates the intended VM and that the user cannot select an unapproved network.
6. Record operational measures. The team captures request time, deployment failures, quota usage, and expiration behavior.
7. Review after release. The service owner checks whether the policy is too strict, too broad, or missing a required control.

The team should not publish a service until it can explain who supports it and how to retire it. A catalog entry without an owner creates a new queue in a different place.

:::predict The healthcare provider needs self-service test provisioning, central identity, network controls, and audit records. Which operating model fits the evidence, and what must remain centrally governed?
A private cloud operating model fits because it can offer self-service provisioning while retaining central platform governance. Keep identity, network boundaries, service standards, and audit ownership explicit; self-service does not mean unmanaged infrastructure.
:::

:::warning Common pitfalls
- Treating a virtualized environment as a private cloud by itself. Define the consumer service and the policies behind it.
- Assuming self-service means unrestricted access. Expose a short list of approved choices and enforce identity and quotas.
- Promising lower cost without measuring usage. Track utilization, idle systems, and the staff time spent fulfilling requests.
- Applying one service to test and production workloads. Split services when approval, recovery, or data rules differ.
- Forgetting lifecycle ownership. Decide who patches, backs up, scales, and deletes each class of resource.
- Counting faster provisioning as the only success measure. Check policy exceptions, reliability, capacity, and audit evidence too.
:::

:::exam-lens Exam focus
- Distinguish the private cloud service model from virtualization alone.
- Identify when self-service with central policy controls addresses a workload requirement.
- Relate VCF capabilities to service delivery without assuming that software alone defines the operating model.
- Choose measures that show whether the service improves operations while retaining governance.
:::

## Summary

- Private cloud combines pooled infrastructure with a controlled service model.
- Self-service can reduce repeated manual work while keeping platform policies in force.
- Workload requirements should drive service choices and approval boundaries.
- Service owners need clear lifecycle and support responsibilities.
- Measure wait time, reliability, exceptions, utilization, and resource retirement.
