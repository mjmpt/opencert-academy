---
id: pca-l-2.3
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.3]
lang: en
title: "Configuring compute systems: provisioning, Spot capacity and orchestration"
summary: "How to provision Compute Engine and GKE capacity: instance templates and managed instance groups, Spot versus standard VMs, reservations, OS images and patch management with VM Manager, and infrastructure orchestration with Terraform."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Google Cloud)"
    checked: 2026-11-24
    expect: ["managed instance group"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs"
    checked: 2026-11-24
    expect: ["spot vm"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud"
    checked: 2026-11-24
    expect: ["terraform"]
  - url: https://cloud.google.com/compute/docs/instances/committed-use-discounts-overview
    title: "Committed use discounts"
    checked: 2026-11-24
    expect: ["committed use"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A video game studio runs game servers on Compute Engine. Player numbers swing from 10,000 at night to 400,000 during evening peaks and new releases. Servers are built by hand from a "golden" VM that nobody has updated in a year, patching is done manually, and a release day last month failed because there were no VMs of the required type left in the zone. The architect must design compute provisioning that scales reliably, costs less, and keeps machines patched.

## What you need to know

### Instance templates and managed instance groups

An **instance template** defines machine type, image, disks, network, service account, metadata and labels. A **managed instance group (MIG)** creates identical VMs from a template and provides:

- **Autoscaling** on CPU, load balancer capacity, Cloud Monitoring metrics or schedules.
- **Autohealing** with a health check: unhealthy VMs are recreated.
- **Rolling updates** and canary updates to a new template, with surge and unavailable limits.
- **Regional MIGs** spreading VMs across zones, and target distribution shapes (even, balanced, any).
- **Stateful MIGs** when instances must keep disks or IPs across recreation.

### Images

Build **custom images** with the application preinstalled (with Packer or a CI pipeline) and group them in **image families**, so templates can use the latest image in a family. Faster boot means faster scaling. Store images in the region or multi-region you use.

### Spot versus standard capacity

| Capacity | Price | Interruption | Use |
|---|---|---|---|
| Standard (on-demand) | Full price | No preemption | Critical, stateful, latency-sensitive |
| Spot VMs | Large discount | Google can stop them at any time with short notice | Fault-tolerant batch, CI, rendering, stateless scale-out |
| Committed use discounts | Discount for 1 or 3 years | No preemption | Steady baseline |
| Reservations | Price as on-demand or with commitment | Guaranteed capacity in a zone | Known peaks and critical capacity |

Combine them: commitments for the baseline, standard for the reliable part of the peak, Spot for the flexible part, and reservations for events where capacity must be guaranteed.

### Patch and configuration management

**VM Manager** provides OS patch management (patch jobs and schedules with rollout controls), OS inventory and OS policies for configuration. Combined with rebuilding images regularly and rolling updates of MIGs, it keeps fleets patched. For GKE, node auto-upgrades and maintenance windows handle node patching.

### Infrastructure orchestration

**Terraform** (with the Google provider) declares projects, networks, templates, MIGs and clusters as code, reviewed in version control and applied by pipelines. **Infrastructure Manager** runs Terraform as a managed service on Google Cloud. Declarative definitions prevent drift between environments and make rebuilding possible.

### GKE compute configuration

In GKE Standard, node pools define machine types (including Spot node pools), autoscaling limits and upgrade settings. Autopilot sets compute per pod. Use **compute classes** or node selectors to place workloads on suitable machines, and **PodDisruptionBudgets** so upgrades and Spot interruptions do not take too many replicas at once.

### Right-sizing after launch

Provisioning is not a one-time choice. After a few weeks of real load, look at **machine type recommendations** (from the Recommender, based on actual CPU and memory use) and **idle VM recommendations**, then adjust templates and roll them out through the MIG. Combine this with the committed use discount review, so commitments track the right-sized baseline rather than the original guess.

## How it works in practice

The studio's design:

1. **Image pipeline**: Packer builds a game server image weekly with the latest OS patches and server build, published to the family `game-server`.
2. **Templates and MIGs**: two regional MIGs per region:
   - `gs-standard`: standard VMs, autoscaled on a custom metric (players per server), minimum 20.
   - `gs-spot`: Spot VMs for casual matches, which can tolerate interruption because players are moved to another server.
3. **Capacity**: committed use discounts for the nightly baseline; **future reservations** in two zones for release days so capacity exists when needed.
4. **Patching**: VM Manager patch job weekly for any long-lived VMs; MIGs roll to each new image with a 10 percent canary.
5. **Everything in Terraform**, applied by Cloud Build after review.

A Terraform fragment for the Spot template and group:

```hcl
resource "google_compute_instance_template" "gs_spot" {
  name_prefix  = "gs-spot-"
  machine_type = "c3-standard-8"
  disk { source_image = "projects/studio-images/global/images/family/game-server" }
  scheduling {
    provisioning_model          = "SPOT"
    preemptible                 = true
    automatic_restart           = false
    instance_termination_action = "DELETE"
  }
  network_interface { subnetwork = var.subnet }
  service_account { email = var.gs_sa, scopes = ["cloud-platform"] }
  lifecycle { create_before_destroy = true }
}

resource "google_compute_region_instance_group_manager" "gs_spot" {
  name               = "gs-spot-ew1"
  region             = "europe-west1"
  base_instance_name = "gs-spot"
  version { instance_template = google_compute_instance_template.gs_spot.id }
  update_policy {
    type            = "PROACTIVE"
    minimal_action  = "REPLACE"
    max_surge_fixed = 10
  }
}
```

On the next release day, reserved capacity is available, Spot instances absorb casual traffic at a fraction of the price, and the fleet runs an image less than a week old.

### Handling Spot preemption gracefully

Spot VMs receive a short preemption notice. Use a shutdown script or the termination notice in metadata to drain connections, save state and deregister from matchmaking, and design the service so that losing any one instance is routine. Monitor preemption rates per zone and machine type, and spread Spot capacity across several machine types and zones to reduce the chance of losing much capacity at once.

## Common pitfalls

- **Hand-built golden VMs.** They drift and go unpatched. Build images in a pipeline.
- **Spot capacity for stateful or critical workloads.** Interruptions cause outages. Use Spot only where interruption is handled.
- **No reservations for known peak events.** Capacity can run out in a zone. Reserve ahead.
- **Commitments sized for peak.** You pay for unused capacity. Commit to the baseline only.
- **Manual patching.** It falls behind. Use VM Manager and image rebuilds with rolling updates.
- **Infrastructure changed in the console.** It drifts from code. Make Terraform the source of truth.

- **One machine type for every Spot group.** A shortage in that type removes all capacity. Use several types.

## Exam focus

- Provision with instance templates, managed instance groups, autoscaling, autohealing and rolling updates.
- Choose standard, Spot, committed use and reservations for different parts of a workload.
- Manage patches with VM Manager and image pipelines.
- Orchestrate infrastructure with Terraform or Infrastructure Manager.
- Configure GKE node pools, Spot nodes and disruption budgets.

## Summary

- Templates and MIGs make fleets consistent, scalable and self-healing.
- Mix capacity types: commitments for baseline, standard for reliable peak, Spot for interruptible work, reservations for guaranteed events.
- Patch through image pipelines and VM Manager.
- Terraform keeps infrastructure declarative and reviewable.
- Design Spot workloads to handle preemption as normal.
