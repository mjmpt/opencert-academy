---
id: vcfarch-l-3.11
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.11]
title: "Design a consumption strategy for VMware Cloud Foundation (VCF)"
summary: "Architect self-service cloud consumption in VCF using Organizations, Content Hub, content libraries, guardrails, and post-deployment automation."
scenario: "A retail technology company wants application teams to deploy standardized VMs and services in minutes without waiting on manual IT tickets."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
    title: "Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["content hub", "content libraries"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
    title: "VMware Cloud Foundation Automation: All Apps Organization Configurations"
    checked: 2026-12-18
    expect: ["org admin", "networking plumbing is in place"]
  - url: https://blogs.vmware.com/cloud-foundation/2024/10/28/vmware-cloud-foundation-automation-to-provide-iaas-via-a-self-service-catalog/
    title: "VMware Cloud Foundation: Automation to Provide IaaS via a Self-Service Catalog"
    checked: 2026-12-18
    expect: ["posts deployment", "extensibility via workflows and scripts"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A retail technology company supports 25 product engineering teams working on e-commerce storefronts, inventory APIs, and analytics pipelines. Today, requesting a single test environment requires a service ticket and takes four business days because platform engineers manually clone templates, assign IP addresses, update firewall rules, and register monitoring agents.

Leadership asks the VCF architect to design a unified self-service consumption strategy. Developers need fast, repeatable access to Infrastructure as a Service (IaaS) and approved application blueprints. Finance wants cost visibility and quotas per business unit. Security requires guardrails so teams cannot provision oversized clusters, attach workloads to unauthorized networks, or bypass tagging standards.
:::

## What you need to know

A consumption strategy defines how end users, developers, and business units request, use, govern, and retire resources on VMware Cloud Foundation. While infrastructure design focuses on clusters, storage, and networking, consumption design focuses on experience, speed, standardization, and guardrails.

### Organizations, personas, and delegated control

VCF Automation separates infrastructure operators from cloud consumers through clear personas and Organization boundaries:

- **Platform (Provider) Administrator:** Prepares underlying compute zones, storage policies, external networks, and regions. Before handing an All Apps Organization over for tenant use, the platform admin verifies that core networking plumbing is in place so consumers never touch fabric configuration.
- **Org Admin:** Governs one tenant Organization. The Org Admin manages tenant users, assigns projects, allocates quotas, curates catalog availability, and monitors tenant consumption without receiving raw vCenter or NSX management credentials.
- **Project Member / Developer:** Requests approved catalog items, deploys environments through a web portal or Infrastructure as Code (IaC) APIs, and manages lifecycle actions on owned deployments within project limits.

### Self-service catalog and Content Hub

Standardizing what teams can deploy prevents configuration sprawl. VCF 9.0 introduces a unified consumption model built around Content Hub and content libraries. Content libraries hold vetted virtual machine templates, OVF images, ISOs, and Helm charts or scripts synchronized across clusters and sites. Content Hub aggregates catalog items from multiple sources so consumers browse a single curated storefront rather than hunting across separate tools.

Catalog designers package opinionated T-shirt sizes (for example, Small, Medium, Large) with pre-approved OS images, backup tags, encryption policies, and placement constraints. Developers pick a service, supply minimal inputs such as environment name and cost center, and receive a compliant deployment within minutes.

### Comparison of consumption models

| Consumption model | Primary user | Governance mechanism | Operational trade-off |
| --- | --- | --- | --- |
| Manual ticket provisioning | Ops engineers on behalf of users | Human ticket approval | Slow lead times and inconsistent builds |
| Self-service UI catalog | Developers, QA, app owners | Curated Content Hub items, quotas, approvals | Fast onboarding with moderate catalog maintenance |
| API and IaC consumption | DevOps and platform engineering | Git review, policy-as-code, API RBAC | Highest repeatability; requires developer skills |
| Hybrid UI plus API | Mixed enterprise teams | Shared Organizations, policies, and content libraries | Covers broad personas; needs consistent guardrails |

### Post-deployment extensibility and Day 2 automation

Provisioning a virtual machine is rarely the finish line. Real enterprise services need IPAM registration, DNS records, CMDB entries, backup policy attachment, vulnerability scanner onboarding, and notification tickets. VCF Automation supports extensibility via workflows and scripts during pre-deployment and post-deployment phases. Automating these steps ensures every resource enters production compliant from minute one, eliminating manual handoff queues after posts deployment completes.

### Guardrails, quotas, and chargeback

Fast self-service without guardrails leads to runaway resource consumption. Build three layers of control:

1. **Placement and policy guardrails:** Restrict where workloads deploy using storage policies, capability tags, and network profiles. Prevent dev workloads from landing on expensive Tier 1 all-flash clusters.
2. **Resource quotas and leases:** Cap CPU, memory, and storage per project. Apply lease expiration policies to sandbox and QA environments so forgotten test VMs automatically power off or archive after approval reminders.
3. **Showback and chargeback:** Tag every deployment with business unit, application ID, and cost center. Feed usage metrics into reporting dashboards so teams see the real cost of idle capacity.

## How it works in practice

Design a VCF consumption strategy by working from consumer demand back to platform automation:

1. **Interview consumer personas and catalog demand.** Identify who actually consumes infrastructure: web developers, database engineers, QA automation pipelines, or data scientists. Document their top five recurring requests, required turnaround times, and preferred interface (web UI, CLI, or Terraform/IaC APIs).
2. **Establish Organization structure and ownership.** Map business units or security boundaries to VCF Automation Organizations. Confirm the provider team completes all required networking plumbing before delegating operational administration to each Org Admin. Document shared naming standards, tagging schemas, and escalation paths.
3. **Standardize golden images and Content Hub items.** Curate versioned VM templates and container images inside centralized content libraries. Remove hardcoded credentials, enable logging agents, and align OS patching baselines before publishing items into Content Hub. Keep the initial catalog small and high-value, typically five to eight standardized offerings.
4. **Embed Day 2 extensibility workflows.** Map every manual ticket step that happens after a VM boots: DNS, IPAM, Active Directory join, backup registration, monitoring enrollment, and CMDB updates. Implement those steps through extensibility via workflows and scripts so post-deployment tasks finish consistently without human intervention.
5. **Define quotas, approvals, and lease rules.** Allow immediate auto-approval for small, short-lived development environments within project quota. Require manager approval or cost-center verification for large production footprints or multi-node database tiers.
6. **Pilot with one friendly engineering team and iterate.** Launch the catalog with a single product squad, collect feedback on form clarity and deployment speed, measure ticket reduction, and refine input validation before onboarding the remaining 24 teams.

At the retail technology company, the architect replaces four-day manual tickets with a self-service storefront offering pre-approved web, API, and database templates. Automated post-deployment scripts register each VM in DNS, backup, and monitoring before emailing the developer a ready-to-use endpoint.

:::predict A retail platform team reports that 18 catalog requests per week need the same three approvals, its developers only need VM and database templates, and its security team requires project-level quotas; which consumption design best fits this evidence, and why is unrestricted administrator access a weaker explanation for the delay?
The evidence points to a governed self-service catalog scoped to the developers' project, with approved VM and database templates, project quotas, and delegated approval rules. The repeated approvals are a workflow bottleneck, not proof that developers need platform administrator rights. A broad administrator role would exceed the stated request, weaken separation of duties, and leave the repetitive service path unstandardized. Keep exceptional infrastructure changes on the administrator route while measuring whether catalog requests complete without repeated manual intervention.
:::

```oca-lab
{
  "id": "vcfarch-311-consumption-review",
  "type": "branch",
  "title": "Resolve the catalog approval queue",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A retail platform team has 18 repeated catalog requests per week for VM and database templates. Developers need project-level quotas. What should the architect recommend first?",
      "choices": [
        {
          "label": "Publish approved VM and database templates to a project-scoped catalog with quotas",
          "next": "guardrails",
          "outcome": "The team gets a repeatable consumption path for the two requested services.",
          "verdict": "best",
          "explain": "The request pattern and stated quota boundary support delegated, governed self-service. This addresses repeat work while retaining platform control."
        },
        {
          "label": "Grant every developer platform administrator access to bypass approvals",
          "outcome": "The queue may shrink, but users gain authority beyond the VM and database request.",
          "verdict": "avoid",
          "explain": "Nothing in the ticket shows a need to change platform-wide infrastructure. Broad access ignores the explicit project boundary and weakens separation of duties."
        }
      ]
    },
    "guardrails": {
      "prompt": "The security team confirms project-level quotas are mandatory and says exceptions must remain reviewable. Which operating rule completes the design?",
      "choices": [
        {
          "label": "Keep quotas enforced, route exceptions through an auditable approval, and review request outcomes",
          "outcome": "Normal requests stay self-service while exceptional capacity changes remain accountable.",
          "verdict": "best",
          "explain": "This preserves the security team's explicit requirement and gives operations data to refine catalog templates and approval steps."
        },
        {
          "label": "Allow catalog owners to silently raise quotas when a deployment fails",
          "outcome": "Capacity decisions become invisible and can exceed the agreed project boundary.",
          "verdict": "avoid",
          "explain": "A failed deployment is evidence to investigate capacity or template sizing. It is not approval to bypass the mandatory quota control."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Publishing too many custom catalog items.** Mirroring every legacy ticket option creates a confusing catalog that breaks during upgrades. Standardize on a small set of reusable blueprints with controlled inputs.
- **Skipping prerequisite networking preparation.** Delegating an Organization to an Org Admin before networking plumbing is in place stalls tenant onboarding and pulls platform engineers back into ad-hoc troubleshooting.
- **Allowing unmanaged template sprawl.** Letting teams upload ad-hoc ISOs and cloned VMs bypasses security patching and licensing controls. Enforce golden images through managed content libraries and Content Hub.
- **Forgetting post-deployment integration.** Delivering a bare OS VM faster only shifts the delay to backup, firewall, and DNS teams. Use extensibility via workflows and scripts to automate Day 2 onboarding end to end.
- **Omitting lease policies for non-production workloads.** Without automatic expiration and reclaim reminders, developer sandboxes accumulate indefinitely and exhaust cluster capacity.
- **Exposing raw infrastructure tools for routine consumption.** Giving every developer direct vCenter access eliminates consistent tagging, quotas, and audit trails.
:::

:::exam-lens Exam focus
For exam `2V0-13.25` objective `vmware-vcf-arch-3.11`, expect scenario questions that evaluate how well a consumption design satisfies business agility and governance requirements:

- Distinguish **Provider/Platform Admin**, **Org Admin**, and **end-user/developer** responsibilities inside VCF Automation Organizations.
- Recognize the role of **Content Hub** and **content libraries** in centralizing, versioning, and delivering consistent catalog items across VCF environments.
- Remember that **networking plumbing must be in place** before delegating day-to-day tenant operations to an Org Admin.
- Identify **extensibility via workflows and scripts** as the mechanism for automating **post-deployment** tasks such as DNS, IPAM, CMDB, backup, and monitoring registration.
- Pair **self-service speed** with **guardrails**: quotas, capability tags, lease policies, approval workflows, and showback/chargeback tagging.

Read exam scenarios closely for conflicting priorities such as "deploy in minutes" versus "maintain strict cost and security control." The right answer always uses automated guardrails rather than returning to manual ticket gates.
:::

## Summary

A VMware Cloud Foundation consumption strategy balances developer agility with enterprise governance. Organize tenants into VCF Automation Organizations with clear separation between platform admins (who prepare networking plumbing) and Org Admins (who manage tenant projects and quotas). Publish vetted templates through content libraries and Content Hub, automate Day 2 integration with extensibility via workflows and scripts for post-deployment tasks, and enforce quotas, leases, and tagging so self-service stays predictable, secure, and cost-aware.
