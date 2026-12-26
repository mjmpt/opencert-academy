---
id: sscp-l-7.5
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-7.5]
lang: en
title: "Secure virtual environments and container platforms"
summary: "Hypervisors must isolate tenants while hosts, images and networks need hardening. Virtual machine sprawl and snapshot exposure create hidden attack and data paths. Container security adds image provenance, runtime limits and orchestrator separation. Management planes for virtualisation are critical assets requiring strong authentication. Lifecycle controls cover image approval, patching, migration and verified deletion."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/125/b/final
    title: "NIST SP 800-125B, Secure Virtual Network Configuration for VM Protection (NIST)"
    checked: 2026-12-10
    expect: ["Secure Virtual Network Configuration for Virtual Machine (VM) Protection"]
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "NIST SP 800-190, Application Container Security Guide (NIST)"
    checked: 2026-12-10
    expect: ["Application Container Security Guide"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A design studio runs client projects in virtual machines on one host, keeps years of snapshots on a shared folder, and lets container builds pull public images without review. A client asks whether project data is isolated from other clients, and the studio lead cannot explain snapshot access or image origins. This lesson covers virtualisation security from hypervisor isolation to container supply chains, so shared infrastructure earns trust through controls rather than diagrams.
:::

## What you need to know

### Hypervisor and host hardening

Virtualisation separates workloads with a hypervisor controlling hardware access for guest machines. The host and hypervisor become trust roots: patch them promptly, restrict management interfaces to protected networks, authenticate administrators strongly, minimise host services, and encrypt host disks and backups containing many guests. Guest isolation depends on correct device emulation, resource limits and hypervisor fixes for escape vulnerabilities, so unsupported hypervisor versions are organisation level risks. Management clusters and backup servers handling every guest deserve zone isolation like domain controllers. Availability controls such as clustering and migration need authenticated channels that attackers cannot abuse to move workloads maliciously. Exam stems about one guest reaching host management or other tenants point to host hardening and management plane failures. Treat the virtualisation layer as critical infrastructure shared by every tenant it hosts.

### Virtual machine lifecycle and snapshots

Virtual machines multiply quietly. Templates should be approved golden images with baselines, patches and agents, cloned under naming and ownership records. Sprawl control discovers powered off machines holding stale data and credentials. Snapshots capture disk and sometimes memory states, making them sensitive copies that need encryption, access control, retention limits and deletion evidence. Cloning snapshots can clone secrets and stale trust, so production snapshot use needs care. VM networks need the same zone discipline as physical networks, with virtual switches and port groups mapped to trust levels and private segments isolated from management interfaces. Migration traffic carrying memory contents needs encrypted authenticated channels between hosts. Deletion must remove disks, snapshots, registrations and backups according to data duties. Exam answers should inventory guests, govern images and snapshots as data copies, and segment virtual networks by trust. Invisible machines are still assets with attack surface.

### Container image and runtime security

Containers package applications with operating system libraries inside images, run rapidly at scale, and share a host kernel. Image security starts with trusted registries, curated base images, vulnerability scanning, signed provenance where supported, and rebuild processes that replace known flaws rather than layering hope. Runtime security limits privileges, drops unnecessary capabilities, applies read only filesystems where feasible, restricts host mounts, and binds resource quotas. Secrets belong in dedicated stores injected at runtime, never baked into images copied through registries. Orchestrators add control planes for scheduling, service networking and policy, whose administrative access rivals hypervisor management in sensitivity. Network policies segment services beyond pod locality. Exam stems about public images pulled blindly or containers running as root point to provenance and privilege failures. Secure the supply chain entering the platform and the runtime authority granted after start.

### Operations, monitoring and deletion

Virtual platforms need operational monitoring matched to their layers. Hypervisor logs record administrative actions, migrations and guest creation. Guest telemetry remains the responsibility of workload owners, coordinated through platform enrolment standards. Resource abuse alerts catch cryptomining style guests and runaway containers. Backup jobs for guests and images need the same immutable protection as physical systems, tested by restores that include configuration state. Deletion workflows remove access tokens, registry images no longer approved, snapshots and orphaned volumes, with records retained for audit periods. Capacity planning prevents noisy neighbour failures from becoming security incidents where tenants starve shared hosts. Exam answers should unify lifecycle ownership across platform, guest and image teams. Shared infrastructure security fails at unowned layers between teams, exactly where snapshots and base images quietly age.

## How it works in practice

The studio now governs guests, snapshots and images explicitly. The extract below shows the platform rules adopted per layer.

```text
Virtual platform extract, design studio
Hypervisor layer:
  Hosts patched under change windows, management interfaces on admin network only
  Administrator sign in requires hardware backed factor, sessions logged centrally
Guest layer:
  Approved template images only for client projects, owner and data class recorded
  Production snapshots encrypted, access by named role, deletion after 14 days unless held
  Orphan powered off tests reviewed monthly, unowned guests removed by owner decision
Container layer:
  Base images pulled from internal curated registry after scan and approval
  Containers run without root by default, host mounts denied by policy
  Secrets injected from vault at runtime, never stored in images
Migration and backup channels use authenticated encryption between hosts and backup storage
```

Each layer gained an owner and a rule. Host management isolation protects every tenant at once, template and snapshot governance stops data copies multiplying invisibly, and registry curation plus runtime limits secure containers before and after start. The studio can now answer client isolation questions with records instead of architecture optimism. For the exam, separate hypervisor, guest, snapshot, image and orchestrator duties, then apply lifecycle control at each layer. Virtualisation changes where systems run. It multiplies the copies, paths and management planes that ownership must cover. Review meetings should walk one workload through every layer in order, from registry image or template to guest or container runtime to snapshot and backup handling. Gaps usually appear between teams rather than inside a single technology. Recording each layer owner in the workload record prevents the common finding where platform staff assume guest owners patch templates while guest owners assume the platform owns everything beneath their application. That single record answers client isolation questions faster than any diagram drawn from memory.

### Comparison

| Layer | Critical asset | Control that earns trust |
| --- | --- | --- |
| Hypervisor and host | Tenant isolation root | Patching, admin network isolation and strong authentication |
| Guest machines | Client workloads and data | Approved templates, inventory owners and zone networks |
| Snapshots and clones | Copies of disks, memory and secrets | Encryption, retention limits and deletion evidence |
| Container images | Application supply chain | Curated registry, scanning and provenance checks |
| Container runtime | Privileged execution on shared kernels | Least privilege, no root by default and mount restrictions |

Isolation claims need layer by layer evidence. Manage hosts, guests, snapshots, images and runtime authority as separate owned assets.

:::predict A container image passed review when it was built. The running deployment now uses a different image digest under the same tag. Which artifact should the release owner verify?
Compare the deployed digest with the approved artifact and its validation record. A reusable tag may identify different builds over time. Pause promotion until the specific running image has been accounted for, then verify the approved deployment configuration as a separate check.
:::

```oca-lab
{
  "id": "sscp-7.5-review",
  "type": "branch",
  "title": "Verify a deployment record",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The release record names digest A. The runtime reports digest B with the same tag. What is the next review step?",
      "choices": [
        {
          "label": "Carry the approval for A forward automatically.",
          "verdict": "avoid",
          "outcome": "Build B has no confirmed review.",
          "explain": "The recorded result applies to a different digest."
        },
        {
          "label": "Reconcile the deployed digest with the build and approval records.",
          "verdict": "best",
          "outcome": "The team can identify the actual build.",
          "explain": "A shared tag does not establish artifact identity.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The approved digest is restored, but the workload now has an unexpected host mount. What remains?",
      "choices": [
        {
          "label": "Close the review because the image now matches.",
          "verdict": "avoid",
          "outcome": "The additional access remains unexplained.",
          "explain": "Image identity cannot establish the complete runtime configuration."
        },
        {
          "label": "Review the runtime specification and correct the unapproved mount through change control.",
          "verdict": "best",
          "outcome": "The review covers runtime access as well as image identity.",
          "explain": "A mount can be supplied when a workload is launched."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Exposing hypervisor management to general user or guest networks.
- Keeping unowned powered off virtual machines and ancient snapshots indefinitely.
- Pulling public container images into production without scanning or approval.
- Running containers as root with broad host mounts by default.
- Baking secrets into images and cloning them through registries and snapshots.
:::

:::exam-lens Exam focus
- Harden and patch hypervisors with management planes isolated and strongly authenticated.
- Govern guest templates, ownership, networks and sprawl through inventory records.
- Protect snapshots and clones as encrypted data copies with retention and deletion.
- Curate container images through trusted registries, scanning and provenance.
- Limit container runtime privilege, mounts, secrets handling and resources.
:::

## Summary

- Hypervisors must isolate tenants while hosts, images and networks need hardening.
- Virtual machine sprawl and snapshot exposure create hidden attack and data paths.
- Container security adds image provenance, runtime limits and orchestrator separation.
- Management planes for virtualisation are critical assets requiring strong authentication.
- Lifecycle controls cover image approval, patching, migration and verified deletion.
