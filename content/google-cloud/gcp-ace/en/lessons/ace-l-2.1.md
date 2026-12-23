---
id: ace-l-2.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: en
title: "Compute Engine: machine types, disks, images and spot VMs"
summary: "Plan and create Compute Engine VMs: choose a machine family, boot disk, network settings, service account and provisioning model."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances/create-start-instance
    title: "Create and start a Compute Engine instance (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute instances create"]
  - url: https://cloud.google.com/compute/docs/machine-resource
    title: "Compute Engine machine families and types (Google Cloud)"
    checked: 2026-11-23
    expect: ["machine"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Google Cloud)"
    checked: 2026-11-23
    expect: ["spot"]
  - url: https://cloud.google.com/compute/docs/disks
    title: "Compute Engine disks (Google Cloud)"
    checked: 2026-11-23
    expect: ["persistent disk", "hyperdisk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A finance team needs a Windows-free Linux VM for a nightly reconciliation batch that takes about three hours, can be restarted if interrupted, and reads a 300 GB data set. A second team needs a small always-on VM for an internal web tool that must keep its private IP. You are asked to choose machine types, disks and provisioning options for each and to create them from the command line.
:::

## Compute Engine primitives and VM options

### Compute Engine in one paragraph

**Compute Engine** provides virtual machines on Google's infrastructure. A VM is created in a **zone** (for example `europe-west4-a`) inside a **region**. It has a machine type that sets vCPU and memory, one boot disk, optional extra disks, one or more network interfaces in a VPC subnet, and an attached service account. You pay while the VM is running (stopped VMs do not pay for compute, but disks and reserved addresses still cost).

### Machine families and types

Machine types are grouped by purpose:

| Family | Typical use | Notes |
|---|---|---|
| General purpose (E2, N2, N4, C3 and others) | Web servers, small databases, dev and test | E2 is cost-optimized; N-series balance price and performance |
| Compute-optimized (C2, H3) | High-performance computing, game servers | High per-core performance |
| Memory-optimized (M-series) | Large in-memory databases | Very high memory-to-vCPU ratios |
| Storage-optimized (Z3) | Large local SSD workloads | Fast local storage |
| Accelerator-optimized (A- and G-series) | GPU workloads and training | GPUs attached |

Within a family you pick a **predefined** type such as `e2-standard-4`, or a **custom machine type** that sets vCPU and memory separately when no predefined size fits. Machine types are changeable: stop the VM, change the type, start it again. You cannot change the family arbitrarily on every VM, so check the compatibility note when you plan.

### Boot disks and other disks

A VM boots from a **boot disk** created from an **image**. Public images exist for Debian, Ubuntu, Rocky, Windows Server and others, grouped by **image family** (for example `debian-12`), which always points at the newest image in that family. Custom images capture your own configuration.

Disk types are chosen by performance and cost: **Persistent Disk** types (balanced, SSD, standard) and **Hyperdisk** types (for higher and tunable performance). **Local SSD** is physically attached, very fast, and its data is lost when the VM stops or is deleted, so never use it as the only copy. Regional persistent disks replicate synchronously across two zones in a region and support failover.

### Provisioning models: standard and spot

A **standard** VM runs until you stop it. A **Spot VM** uses spare capacity at a large discount, but Compute Engine can **preempt** (stop or delete) it at any time with short warning. There is no maximum runtime. Use Spot for fault-tolerant batch work, such as the nightly reconciliation if it can checkpoint or restart. Never use it for a single instance of a service that must stay up.

You can also choose a **termination action** for Spot VMs (stop or delete) so that a preempted VM can be restarted later, and you can set a **maintenance policy** for standard VMs: live migrate or terminate.

### Networking and identity at creation

At creation you choose the network and subnet, whether the VM gets an **external IP**, and the **service account** it uses to call Google APIs. Prefer a user-managed service account with only the roles the workload needs rather than the default Compute Engine service account, which historically carries a broad Editor role. For VMs without an external IP, access outbound goes through Cloud NAT (lesson 2.3b) and admin access through IAP TCP forwarding.

## Provision a tuned Compute Engine VM

Create the always-on web tool VM with a reserved internal IP and no external address:

```bash
gcloud compute addresses create web-tool-ip --region=europe-west4 \
  --subnet=app-subnet --addresses=10.20.0.10

gcloud compute instances create web-tool \
  --zone=europe-west4-a \
  --machine-type=e2-medium \
  --subnet=app-subnet \
  --private-network-ip=10.20.0.10 \
  --no-address \
  --image-family=debian-12 --image-project=debian-cloud \
  --boot-disk-size=20GB --boot-disk-type=pd-balanced \
  --service-account=web-tool-sa@ecom-web-dev-4822.iam.gserviceaccount.com \
  --scopes=cloud-platform \
  --labels=team=finance,env=dev
```

Create the batch VM as a Spot VM with a larger SSD data disk that survives deletion of the VM:

```bash
gcloud compute disks create recon-data --size=300GB --type=pd-ssd --zone=europe-west4-a

gcloud compute instances create recon-batch \
  --zone=europe-west4-a \
  --machine-type=n2-standard-8 \
  --provisioning-model=SPOT \
  --instance-termination-action=STOP \
  --disk=name=recon-data,mode=rw,auto-delete=no \
  --image-family=debian-12 --image-project=debian-cloud
```

`auto-delete=no` keeps the disk if the VM is deleted, which matters when preemption deletes the VM. For a startup script that mounts and processes data on every start, pass `--metadata-from-file=startup-script=run-batch.sh`.

The same two VMs in Terraform:

```hcl
resource "google_compute_instance" "recon" {
  name         = "recon-batch"
  machine_type = "n2-standard-8"
  zone         = "europe-west4-a"
  scheduling {
    provisioning_model          = "SPOT"
    preemptible                 = true
    automatic_restart           = false
    instance_termination_action = "STOP"
  }
  boot_disk {
    initialize_params { image = "debian-cloud/debian-12" }
  }
  network_interface { subnetwork = "app-subnet" }
}
```

### Choosing quickly

| Situation | Choice |
|---|---|
| Steady web tool, small | E2 or N2 standard VM, balanced disk |
| Interruptible batch | Spot VM, restart-friendly design |
| Needs odd CPU to memory ratio | Custom machine type |
| Must survive a zone loss | Regional persistent disk or a managed instance group across zones |
| Needs very fast scratch space | Local SSD, with a copy elsewhere |

## Operational gotchas to watch for

- **Putting a single critical service on a Spot VM.** It can be preempted with no maximum runtime. Use standard VMs, or a group, for services.
- **Leaving the default service account with broad scopes.** Create a dedicated account and use the `cloud-platform` scope with IAM roles doing the real limiting.
- **Storing the only copy of data on Local SSD.** It does not survive a stop. Treat it as scratch space.
- **Choosing a zone and forgetting capacity.** A zone can lack a machine type. Test in another zone or reserve capacity.
- **Forgetting that stopped VMs still cost for disks and static addresses.** Delete what you do not need.
- **Using `latest` thinking with images.** An image family moves forward. Pin a specific image name where you need repeatable builds.

:::warning Spot VMs can be preempted with short notice
Spot VMs offer deep discounts compared with standard on-demand VMs, making them ideal for stateless batch jobs, CI runners, and fault-tolerant worker pools. Never run a single-node database or stateful singleton service on a Spot VM because Google Cloud can terminate it whenever capacity is needed elsewhere.
:::

:::predict A team needs 8 vCPUs and 64 GB of RAM in a single Compute Engine VM for an in-memory analytics cache, yet none of the standard `e2-standard` sizes match that exact ratio. What option avoids paying for unused cores?
Use a **custom machine type** (for example, E2 or N2 custom) to allocate exact vCPU and memory ratios matching the workload, reducing waste without forcing application changes.
:::

Always verify three operational defaults before launching production VMs: attach an explicit **customer-managed or dedicated least-privilege service account** (not the default Compute Engine service account), disable external IPs when **Cloud NAT** and **IAP** handle outbound and SSH access, and apply structured resource **labels** for FinOps tracking. When troubleshooting slow disk performance, compare persistent disk types (`pd-standard`, `pd-balanced`, `pd-ssd`, Hyperdisk) against both capacity and IOPS ceilings.

Keep a documented golden image pipeline so every Compute Engine VM starts with approved OS hardening patches, the Ops Agent pre-installed, and consistent logging defaults before joining production instance groups.

Always compare committed-use discounts (CUDs) against on-demand billing once workload CPU and memory baselines stabilize across consecutive quarters.

:::exam-lens What the exam tests
- Match a workload to a machine family and decide between predefined and custom machine types.
- Choose between standard and Spot provisioning from the workload's tolerance for interruption.
- Pick disk types by performance and durability need, and recognize that Local SSD is ephemeral.
- Create a VM with the right network, labels and a dedicated service account from the CLI.
- Know that a VM needs no external IP when it uses private access and Cloud NAT.
:::
