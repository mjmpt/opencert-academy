---
id: vcfadm-l-2.2c
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.2]
title: "Manage VM provisioning and lifecycle in VCF"
summary: "Choose a VM provisioning path and keep ownership, configuration, and retirement under control."
scenario: "An application team asks for test VMs more often than the platform team can build them. Existing templates have inconsistent patches and no retirement owner. The team must improve delivery while keeping images approved and VM lifecycle visible."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/08/21/modern-vm-provisioning-on-vmware-cloud-foundation-9-0/
    title: "Modern VM Provisioning on VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["templates have a tendency of proliferating", "there is no life-cycle management included with the template method", "self-service ui"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
    title: "VMware Cloud Foundation 9.0: Purpose-Built for App Modernization"
    checked: 2026-12-18
    expect: ["vm service in vcf 9.0 provides a kubernetes-native method", "content libraries", "full lifecycle operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An application team requests test VMs several times a week. The platform team uses manually maintained templates, and each deployment requires a ticket. Some templates have older patches. The inventory also contains VMs left behind by completed projects, with no named retirement owner. The platform lead must improve delivery without losing control of approved images, access, and cleanup.

VM lifecycle covers more than creation. It includes selecting a source image, deploying and configuring the VM, assigning an owner, making approved changes, monitoring it, and retiring it when no longer needed. The chosen provisioning path should make these responsibilities visible.
:::

## What you need to know

### Understand template-based provisioning

A traditional vSphere workflow uses a VM template as the source for new VMs. An administrator prepares a VM, configures its operating system and software, converts it to a template, and maintains a customization specification. Users or operators then deploy a VM from the template.

Templates can be useful when the organization needs a controlled base image and its provisioning volume is manageable. They become difficult to govern when many copies accumulate for different teams and use cases. Each image needs patching, testing, and clear ownership. A template also does not automatically define who can update or delete each deployed VM.

### Add lifecycle ownership to the request

Every VM should have an owner, purpose, environment, support path, and review or expiration date. These fields help operators distinguish a current system from an abandoned one. They also help determine who approves changes and what happens when the project ends.

Before a VM is provisioned, the service owner should specify allowed compute sizes, network choices, storage, and base image. The guest configuration may require additional steps such as OS customization or software setup. Use the organization's approved procedures and keep credentials out of templates and manifests.

### Select a provisioning method

VMware's VCF 9 material describes image-based automation with infrastructure as code, VCF Automation self-service, and guest customization with `cloud-init` for Linux or Sysprep for Windows. These pieces address different parts of provisioning. A standardized image supplies the approved base. Automation exposes the request process. Guest customization applies settings for the specific VM.

VCF 9 also offers VM Service through vSphere Supervisor. Its VM resources can be described through Kubernetes YAML, and templates are stored in Content Libraries. This method fits teams that already operate through Kubernetes interfaces and need VM workloads beside container services. It is not automatically the right path for every existing vSphere VM.

| Method | Source and request path | Lifecycle consideration |
|---|---|---|
| vSphere template | A curated template deployed through vCenter | Maintain template versions and separately define ownership and retirement |
| Image-based automation | Approved OS image plus infrastructure as code | Version the image and request code. Assign service and VM owners |
| VCF Automation service | Self-service UI or API | Define permitted choices, policy, approvals, and expiration behavior |
| VM Service | Kubernetes VirtualMachine resource and Content Library template | Manage the VM through the Supervisor and the team's Kubernetes workflow |

Do not treat these methods as interchangeable. Pick according to user skills, approved platform architecture, and how the team will manage changes after deployment.

### Manage the VM after deployment

Once deployed, a VM needs routine operational control. Operators should know its power state, host and cluster placement, network and datastore, assigned owner, and current purpose. A requested power-on or power-off should follow the workload's support process. For example, stopping a database VM may require coordination with its application owner.

Changes to CPU, memory, disk, network, guest settings, or software should be tracked. Use the supported management interface for the task and check any workload dependencies before changing it. A VM can be powered on yet still be unusable if its guest configuration, application service, network path, or storage is wrong.

### Retire systems deliberately

When a project ends, the owner should confirm whether the VM can be removed or whether its data must be retained. Follow the organization's backup, retention, and change procedures before deletion. Remove related DNS records, access grants, monitoring, and automation references when the system is retired. Update the inventory so the capacity returns to the available pool.

An expiration date is a review point, not permission to delete production data blindly. Notify the owner and follow the approved process. If the owner cannot be identified, escalate through the service process and preserve the system until the responsible team makes a decision.

## How it works in practice

The platform team creates a governed test VM service:

1. Define the approved operating system images and update owners.
2. Limit the request to supported compute sizes, networks, and storage policies.
3. Choose vSphere templates, image-based automation, VCF Automation, or VM Service based on the team's supported workflow.
4. Assign an application owner and technical support group to each request.
5. Apply guest customization using the documented process for that operating system.
6. Record the VM purpose, request ID, environment, and review or expiration date.
7. Test access, application health, and monitoring after provisioning.
8. Review expired systems with their owners and retire them through the approved backup and change process.

This process shortens repeated work while keeping the base image and lifecycle responsibilities explicit. If a VM needs an exception, send it through a review instead of silently expanding the standard service.

For example, the portal team requests a two-week test VM for a release candidate. The request names the application owner, test purpose, approved Linux image, network, storage policy, and review date. The platform operator checks that the image has a current owner, that the requested network is available in the selected cluster, and that the storage policy matches the test data. After provisioning, the operator verifies guest access and monitoring with the requester. The ticket records the VM identifier and expiration date. At the review date, the owner either extends the request with a reason or confirms that the VM and its test data can be removed under the retention process. This example makes the deployment and retirement steps auditable without implying that one provisioning interface replaces the organization's change controls.

:::predict Test VM templates have inconsistent patches and no retirement owner. Should the team increase provisioning volume before fixing those gaps?
No. Establish an approved and maintained template baseline, attach an owner and retirement date to each request, and define post-deployment patch and retirement steps before increasing volume.
:::

```oca-lab
{
  "id": "vcfadm-22c-vm-lifecycle",
  "type": "branch",
  "title": "Control VM provisioning lifecycle",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The test VM templates have inconsistent patch levels and the request has no retirement owner. What is the first control to establish?",
      "choices": [
        {
          "label": "Clone the newest template immediately and let each team choose its own retirement date later.",
          "verdict": "avoid",
          "outcome": "Template quality and lifecycle remain unowned",
          "explain": "The newest template is not necessarily approved or consistent, and deferred ownership leaves abandoned VMs likely."
        },
        {
          "label": "Publish a maintained approved template baseline and require an owner and retirement date on each request.",
          "next": "evidence",
          "verdict": "best",
          "outcome": "Provisioning starts from a governed baseline",
          "explain": "The known template drift and missing retirement ownership are direct lifecycle gaps. Resolve them before scaling delivery."
        }
      ]
    },
    "evidence": {
      "prompt": "The approved template is published and a request names its service owner and retirement date. What evidence closes the provisioning record?",
      "choices": [
        {
          "label": "Close the request when the VM first powers on, without noting its template or owner.",
          "verdict": "avoid",
          "outcome": "A powered-on VM is mistaken for a completed lifecycle",
          "explain": "Power state does not establish configuration provenance, operational ownership, or a retirement path."
        },
        {
          "label": "Record deployed template version, assigned owner, patch plan, and a verified retirement task or date.",
          "verdict": "best",
          "outcome": "The VM has a traceable lifecycle",
          "explain": "Those fields connect the deployed instance to its approved baseline and make maintenance and retirement actionable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Creating a new template for every small difference. Use a standard image and documented customization where appropriate.
- Treating deployment as the end of lifecycle management. Assign owners and define change, review, and retirement steps.
- Putting credentials in a template or customization data. Use the approved secret handling method.
- Assuming an expired test VM can be deleted without review. Confirm ownership and retention requirements.
- Choosing VM Service because it is available without checking team workflow and platform design.
- Measuring only how quickly a VM appears. Verify the guest, application, access, and monitoring too.
:::

:::exam-lens Exam focus
- Choose between template, automation, and VM Service based on the environment and operating model.
- Identify which parts of provisioning are handled by the image, automation workflow, and guest customization.
- Track VM ownership, configuration, and operational status after deployment.
- Select a safe retirement action based on purpose, owner, and data retention requirements.
:::

## Summary

- VM lifecycle includes provisioning, configuration, operations, ownership, and retirement.
- Templates need active maintenance and do not define the lifecycle of deployed VMs by themselves.
- VCF 9 supports image automation, self-service with VCF Automation, and VM Service through Supervisor.
- Choose the management path that fits the supported platform and user workflow.
- Assign owners and review VMs before retirement.
