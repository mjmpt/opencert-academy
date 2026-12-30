---
id: oci-l-1.2b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-1.2]
lang: en
title: "Managing compute images, Marketplace offerings, and BYOI migrations"
summary: "Select platform, Marketplace, and custom images, configure Bring Your Own Image (BYOI) import and export via Object Storage, and choose paravirtualized vs emulated launch modes."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/References/images.htm
    title: "Platform Images (Oracle)"
    checked: 2026-12-30
    expect: ["Platform Images"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/managingcustomimages.htm
    title: "Managing Custom Images (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Custom Images"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/imageimportexport.htm
    title: "Importing and Exporting Custom Images (Oracle)"
    checked: 2026-12-30
    expect: ["Importing and Exporting Custom Images"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Standardizing golden images and migrating legacy VMs
A retail operations team manages two distinct OS workflows. For greenfield web tiers, engineers want patched Oracle Linux images with pre-installed monitoring agents ready for instance pools. At the same time, an accounting team must lift-and-shift a legacy Linux appliance exported from an on-premises VMware hypervisor as a VMDK file without reinstalling the application stack from scratch.
:::

## Platform images, Marketplace, and custom images

OCI provides three built-in ways to source an operating system boot disk before you even consider external imports:

- **Platform images**: Maintained and published by Oracle, including Oracle Linux, Ubuntu, CentOS-compatible Linux builds, Windows Server, and specialized Oracle Linux Cloud Developer or GPU images. Oracle updates platform images regularly with security patches and current Oracle Cloud Agent versions.
- **Oracle Cloud Marketplace images**: Third-party partner appliances (firewalls, load balancers, analytics tools) and Oracle enterprise applications packaged as ready-to-launch images or Terraform stacks. Marketplace listings run either as **Bring Your Own License (BYOL)**, where you apply an existing vendor license, or **paid** listings billed through OCI.
- **Custom images**: Created by capturing the boot disk of an existing OCI instance. Custom images serve as golden templates for instance configurations and instance pools, cutting boot-time provisioning delays caused by long cloud-init package installs.

| Image source | Who maintains base OS | Primary use case | Key operational rule |
|---|---|---|---|
| **Platform image** | Oracle | Standard OS starting point | Regularly refreshed; use latest version for new builds |
| **Marketplace image** | Oracle or ISV partner | Pre-packaged appliances and software | Check BYOL vs paid license terms and compatible shapes |
| **Custom image** | Your operations team | Golden images for pools and repeatable builds | Captures boot volume only, not attached block volumes |
| **BYOI (Imported image)** | Your operations team | Migrating on-premises or other-cloud VMs | Staged via Object Storage in QCOW2, VMDK, or OCI format |

## Capturing and sharing custom images

When you create a custom image from a running OCI instance, OCI briefly stops or pauses disk writes to capture a consistent snapshot of the **boot volume only**. Any secondary block volumes attached to the instance are **not** included in the custom image. If an application stores configuration or binaries on a secondary data volume, either consolidate them onto the boot volume before capture or back up and attach the data volumes separately via Block Volume backups or clones.

Custom images reside in a specific **region** and **compartment**. To reuse a custom image in another region or another OCI tenancy, export the custom image to an **OCI Object Storage** bucket, copy or access the object in the destination region/tenancy, and import it back into Compute as a custom image. Exporting and importing via Object Storage uses the `.oci` format when moving between OCI environments so OCI metadata and launch capabilities travel alongside the disk image.

When choosing a base image for production workloads, evaluate image licensing and OS lifecycle boundaries carefully:

- **Platform image refresh cadence**: Oracle publishes updated platform images periodically with current security patches and agent releases. Rather than baking updates manually onto year-old custom images, rebuild golden custom images regularly from the latest platform image via an automated pipeline (such as Packer).
- **Custom image capabilities**: Every custom image stores shape compatibility and launch capabilities (BIOS vs UEFI firmware, paravirtualized vs emulated NIC and storage attachment types, consistent device naming, and in-transit encryption support). Editing image capabilities lets you restrict or expand which shapes can launch from that custom image.
- **Marketplace stack vs image**: Some Oracle Cloud Marketplace offerings deploy as standalone custom-like VM images, while others deploy as **Resource Manager (Terraform)** stacks that provision VCNs, load balancers, and compute nodes together. Verify whether a Marketplace listing requires accepting partner terms in the target tenancy before automating deployments.

:::warning Multi-volume apps and custom images
Never assume a custom image preserves an entire multi-disk server. Database files or application uploads stored on `/mnt/data` on an attached block volume will be absent when you launch an instance from the custom image. Plan Block Volume backups or automation scripts for secondary disks.
:::

## Bring Your Own Image (BYOI) and launch modes

**Bring Your Own Image (BYOI)** lets you import virtual machine disk images exported from VMware, KVM, Hyper-V, or another cloud provider into OCI. You upload the disk file to an OCI Object Storage bucket and then run an import job specifying the compartment, Object Storage namespace, bucket, object name, and source image type (`QCOW2`, `VMDK`, or `OCI`).

Choosing the correct **launch mode** during import determines compatibility and I/O performance:

- **Paravirtualized mode**: Uses paravirtualized drivers (`virtio` storage and network drivers) built into modern Linux kernels (kernel 3.4 and later) and Windows VirtIO drivers. Paravirtualized mode delivers much higher disk throughput and network performance than emulated hardware and is **required** for AMD shapes, Arm shapes, and Windows imported images.
- **Emulated mode**: Emulates legacy physical devices (BIOS boot, emulated IDE/SATA storage, and emulated Intel e1000 NICs). Emulated mode lets older operating systems without `virtio` drivers boot in OCI as a lift-and-shift first step, at the cost of lower I/O throughput and narrower shape compatibility.
- **Native mode**: Used internally for platform images optimized directly for OCI hardware.

If you import a legacy Linux VM in **emulated mode** just to get it running in OCI, you do not have to leave it on emulated drivers permanently. After booting the instance, install the required KVM/paravirtualized drivers inside the guest OS, capture a new custom image from that instance, edit the new custom image's **capabilities** to select **Paravirtualized** launch mode, and launch replacement instances using the faster paravirtualized configuration.

:::predict Predict before checking: an administrator exports an on-premises RHEL 6 virtual machine as a VMDK without VirtIO drivers, uploads it to Object Storage, and imports it into OCI using Paravirtualized launch mode. What happens when the instance tries to boot?
The instance fails to boot or cannot detect its root disk and network interface because the legacy kernel lacks the paravirtualized `virtio` drivers. The administrator should import it in **Emulated** mode first (on a compatible shape), install the paravirtualized drivers, capture a custom image, and then switch capabilities to Paravirtualized mode.
:::

## IAM permissions and CLI import/export commands

Because image import and export transfer gigabytes of disk data through Object Storage, OCI requires specific **IAM policies** in addition to standard Compute image permissions:

- **Exporting an image**: The Compute service (or user) needs read access to the custom image and write/manage access on the destination Object Storage bucket.
- **Importing an image**: The user or service needs read access to the source Object Storage object (`read objects`) and permission to create custom images (`manage instance-images`) in the target compartment.

Use the OCI CLI commands below to export an existing custom image to Object Storage or import a VMDK or QCOW2 image uploaded by your migration team:

```bash
# Export a custom image to Object Storage in OCI format for cross-region transfer
oci compute image export to-object \
  --image-id ocid1.image.oc1.phx.examplecustomimage \
  --namespace mytenancyns \
  --bucket-name image-transfers \
  --name app-golden-v2.oci \
  --export-format OCI

# Import an uploaded VMDK image from Object Storage in Emulated mode
oci compute image import from-object \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --namespace mytenancyns \
  --bucket-name byoi-staging \
  --name legacy-accounting.vmdk \
  --display-name "legacy-accounting-emulated" \
  --source-image-type VMDK \
  --launch-mode EMULATED
```

You can also import and export via an Object Storage **Pre-Authenticated Request (PAR)** URL (`import from-object-uri` and `export to-object-uri`), which avoids granting direct cross-tenancy bucket IAM policies when transferring an image between separate tenancies.

## Choosing the right image workflow on the exam

For `oci-1.2` questions involving images, match the requirement to the simplest supported path:

- Use **platform images** plus cloud-init for standard OS builds.
- Use **custom images** when boot-time software installation is too slow for autoscaling pools, remembering that custom images capture only the **boot volume**.
- Use **Marketplace** for pre-built vendor appliances (checking BYOL vs paid models).
- Use **BYOI** via Object Storage (`QCOW2`, `VMDK`, `OCI`) when migrating external VMs, selecting **Paravirtualized** mode whenever guest OS `virtio` drivers are present and **Emulated** mode only for legacy OSes until drivers are added.
