---
id: ace-l-3.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: en
title: "Managed instance groups, templates and autoscaling"
summary: "Run stateless VM fleets with instance templates and managed instance groups, set autoscaling and autohealing, and roll out updates."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instance-templates
    title: "Instance templates (Google Cloud)"
    checked: 2026-11-23
    expect: ["instance template"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Google Cloud)"
    checked: 2026-11-23
    expect: ["managed instance group"]
  - url: https://cloud.google.com/compute/docs/autoscaler
    title: "Autoscaling groups of instances (Google Cloud)"
    checked: 2026-11-23
    expect: ["autoscal"]
  - url: https://cloud.google.com/compute/docs/instance-groups/rolling-out-updates-to-managed-instance-groups
    title: "Rolling out updates to MIGs (Google Cloud)"
    checked: 2026-11-23
    expect: ["rolling"]
  - url: https://docs.cloud.google.com/compute/docs/instance-groups/regional-migs
    title: "About regional managed instance groups"
    checked: 2026-12-23
    expect: ["remaining zones"]
  - url: https://docs.cloud.google.com/compute/docs/instance-groups/about-repair
    title: "About repairing Compute Engine VMs"
    checked: 2026-12-23
    expect: ["original zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
The shop's web VMs were created by hand. During the last campaign two of them ran out of CPU while others idled, one crashed and stayed down for an hour, and a patch took the site down because all VMs restarted together. You replace them with a managed instance group that scales by load, replaces unhealthy VMs and updates a few at a time.
:::

## Instance templates, MIGs and autoscaling

### Instance templates

An **instance template** is an immutable definition of a VM: machine type, boot image, disks, network, labels, service account, metadata and startup script. You do not edit a template. To change a fleet, you create a new template and point the group at it. Templates are global resources unless you restrict them to a region.

### Managed instance groups (MIGs)

A **managed instance group** creates and maintains identical VMs from a template. A MIG gives you:

- **Autoscaling** that changes the number of VMs by load.
- **Autohealing** that recreates VMs failing an application health check.
- **Regional (multi-zone) distribution** so a zone loss leaves capacity in the other zones.
- **Rolling updates** that replace VMs gradually, with control over how many are added or unavailable at a time.
- **Load balancer integration** as a backend.

An **unmanaged instance group** is just a bag of VMs you add yourself, with none of these features. Use MIGs for stateless fleets. A **stateful MIG** keeps chosen disks, IPs or metadata per VM across recreation, which suits some databases and legacy apps.

### Autoscaling signals

| Signal | Use |
|---|---|
| CPU utilization target | General compute, simplest |
| Load balancing serving capacity | Scale with request volume |
| Cloud Monitoring metric (per instance or per group) | Queue depth, custom load |
| Schedules | Known daily or weekly peaks |

The autoscaler uses a **target** (for example 60 percent CPU), a **minimum** and **maximum** number of instances, and a **cool-down period** that tells it how long a new VM needs to initialize before its metrics count. Scale-in can be slowed with a **scale-in control** to avoid thrashing. Choose a distribution shape that spreads the VMs across zones. Set the minimum so that the surviving zones can carry the required load after one zone fails.

### Autohealing

An **autohealing health check** is separate from the load balancer health check, and it should check the application (for example `/healthz`), not just that the port opens. An **initial delay** gives new VMs time to boot before checks count, and should exceed the real boot and start-up time. If it is too short, a slow starter is killed in a loop.

### Rolling updates

A **rolling update** moves a MIG to a new template. You choose:

| Setting | Meaning |
|---|---|
| `maxSurge` | Extra VMs allowed above target during the update |
| `maxUnavailable` | VMs that may be down at the same time |
| Update type | `proactive` (replaces now) or `opportunistic` (applies as VMs are recreated) |
| Minimal action | `replace` or `restart` |

A **canary update** uses two templates with a target size for the new one, so only a portion of VMs get the new version first.

## Scale and self-heal VM fleets

Create the template, with a startup script that installs the app and no external IP:

```bash
gcloud compute instance-templates create web-tpl-v1 \
  --machine-type=e2-standard-2 \
  --image-family=debian-12 --image-project=debian-cloud \
  --subnet=app-eu4 --region=europe-west4 --no-address \
  --service-account=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com --scopes=cloud-platform \
  --tags=web --labels=env=prod,team=ecommerce \
  --metadata-from-file=startup-script=install-web.sh
```

Create a regional MIG across three zones with autohealing, then add autoscaling:

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz \
  --check-interval=10s --unhealthy-threshold=3

gcloud compute instance-groups managed create web-mig --region=europe-west4 \
  --template=web-tpl-v1 --size=3 \
  --health-check=web-hc --initial-delay=180

gcloud compute instance-groups managed set-autoscaling web-mig --region=europe-west4 \
  --min-num-replicas=3 --max-num-replicas=20 \
  --target-cpu-utilization=0.6 --cool-down-period=120
```

Roll out a new template to 25 percent first (canary), then to all VMs:

```bash
gcloud compute instance-templates create web-tpl-v2 --source-instance-template=web-tpl-v1 \
  --metadata-from-file=startup-script=install-web-v2.sh   # or recreate with new flags

gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v1 \
  --canary-version=template=web-tpl-v2,target-size=25% \
  --max-surge=3 --max-unavailable=0

# After checking error rates and latency:
gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v2 --max-surge=3 --max-unavailable=0
```

Roll back by starting an update with the previous template. Watch progress:

```bash
gcloud compute instance-groups managed list-instances web-mig --region=europe-west4
gcloud compute instance-groups managed describe web-mig --region=europe-west4 --format="value(status.versionTarget)"
```

In Terraform use `google_compute_instance_template` with `lifecycle { create_before_destroy = true }` and `google_compute_region_instance_group_manager` with `version` and `auto_healing_policies` blocks.

### Tracing the campaign failure

The crash that stayed down for an hour would now be detected by the autohealing check within a few probe cycles, and the VM recreated from the template. The uneven load disappears because the load balancer spreads requests and the autoscaler adds VMs at 60 percent CPU. The patch outage is avoided by `max-unavailable=0` with `max-surge=3`, which adds new VMs before removing old ones, so capacity never drops.

### Sizing the group from a requirement

Exam and real designs both start from numbers. Suppose one VM handles 200 requests per second at 60 percent CPU, the peak is 3,000 requests per second, and the business needs to survive the loss of one zone out of three. Peak needs 15 VMs. If a zone fails, the other two zones must still carry the peak, so each zone needs 8 VMs, 24 in total, or you accept degraded service. This is why the maximum in the autoscaler should allow for the zone-loss case, and why the minimum for a three-zone regional group is usually three, one per zone. A **distribution shape** setting controls whether the group spreads evenly or keeps VMs in as few zones as capacity allows.

Also decide the **update policy** and the **instance redistribution** behavior. When a zone recovers, a regional MIG can redistribute VMs to rebalance, which briefly deletes and recreates some. For stateful applications turn redistribution off. Finally, pair the MIG with a **named port** so that a load balancer backend service knows which port to use, and tag the VMs for firewall rules that allow health check ranges.

## Operational gotchas to watch for

- **Editing a VM by hand in a MIG.** Changes are lost when the VM is recreated. Change the template instead.
- **Short initial delay on autohealing.** The group kills VMs that are still booting.
- **Health check firewall rule missing.** Probes fail and healthy VMs are recreated forever.
- **Autoscaling a stateful service.** Scale-in deletes VMs and their local state.
- **Setting max-unavailable high.** A rolling update then removes too much capacity.
- **A zonal MIG for production.** A zone outage takes everything. Use a regional MIG.

:::warning Instance templates are immutable once created
To change a machine type, image, startup script, or service account on a **Managed Instance Group (MIG)**, create a **new instance template** and perform a **rolling update** on the MIG rather than trying to edit an existing template in place.
:::

:::predict A stateless web tier sits inside a **regional MIG** spanning three zones in `europe-west1`. One zone suffers an outage. How does the MIG react?
Healthy instances in the other zones continue serving. During the outage, a regional MIG without autoscaling does not add or redistribute instances. Repair normally recreates a failed VM in its original zone. If you have enabled repair in alternate zones, check capacity and quota there. Measure whether the surviving zones can carry the workload before counting on a replacement.
:::

Pair every MIG with an **application-level health check** (HTTP/HTTPS endpoint checking real service readiness, not just VM ping) so autohealing replaces wedged application processes cleanly. Remember to set **cooldown periods** matching actual application boot time so autoscaling does not spin up duplicate VMs prematurely during slow startups.

Rehearse a single MIG rolling replacement inside a staging environment whenever you update startup scripts so boot errors are caught by the health check before touching live customer capacity.

Review MIG autoscaling metric targets alongside application latency metrics to avoid scaling purely on CPU when memory or request queue depth drives bottlenecks.

:::exam-lens What the exam tests
- Explain templates, MIGs, autoscaling and autohealing and when to use each.
- Choose an autoscaling signal and the min and max values from a requirement.
- Select a rolling update strategy that keeps capacity or tests a canary.
- Identify why autohealing recreates healthy VMs.
- Choose regional MIGs for availability.
:::
