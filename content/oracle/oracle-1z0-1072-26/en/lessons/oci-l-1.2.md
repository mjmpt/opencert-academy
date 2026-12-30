---
id: oci-l-1.2
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-1.2]
lang: en
title: "Scaling compute fleets with instance configurations, pools, and autoscaling"
summary: "Build immutable instance configurations, manage homogeneous instance pools across fault domains, and configure metric-based or schedule-based autoscaling policies."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/creatinginstanceconfig.htm
    title: "Creating an Instance Configuration (Oracle)"
    checked: 2026-12-30
    expect: ["Creating an Instance Configuration"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/creatinginstancepool.htm
    title: "Creating Instance Pools (Oracle)"
    checked: 2026-12-30
    expect: ["Creating Instance Pools"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/autoscalinginstancepools.htm
    title: "Autoscaling (Oracle)"
    checked: 2026-12-30
    expect: ["Autoscaling"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/reserve-capacity.htm
    title: "Capacity Reservations (Oracle)"
    checked: 2026-12-30
    expect: ["Capacity Reservations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Weekday morning login surge and batch window
An insurance portal serves steady daytime traffic from 08:00 to 18:00 UTC, drops near zero overnight, and receives sudden quote bursts during regional storm alerts. At the same time, an internal report generator runs every weekday morning on predictable schedules. Managing individual VMs manually leaves overnight capacity idle while still risking slow responses during sudden daytime spikes.
:::

## Instance configurations and instance pools

Horizontal scaling in OCI Compute rests on two building blocks: **instance configurations** and **instance pools**.

An **instance configuration** is a reusable blueprint for compute instances. It defines the shape, image, compartment, VNIC settings, metadata (`ssh_authorized_keys`, `user_data`), block volume attachments, and optional capacity reservation association. You can create an instance configuration from scratch or capture it directly from an existing golden instance. Instance configurations are immutable templates: to change the image or shape for future instances, you create a new instance configuration and update the pool to point to it.

An **instance pool** uses an instance configuration to provision and manage a group of identical instances as a single logical unit. When creating an instance pool, you define:

- **Placement configurations**: Which availability domains and fault domains receive instances, along with the target subnet and primary VNIC settings for each placement. OCI distributes pool members evenly across the selected availability domains and fault domains. Spanning multiple availability domains within a multi-AD region (or multiple fault domains within a single-AD region) protects the fleet against localized hardware or power events.
- **Target pool size**: The number of running instances maintained by the pool. If a member fails or is terminated manually, the pool provisions a replacement instance from its linked instance configuration to restore the target size.
- **Load balancer attachment**: One or more OCI Load Balancer (or Network Load Balancer) backend sets. As the pool adds or removes instances, OCI automatically registers healthy instances in the backend set and removes terminated instances.
- **Pool lifecycle actions**: Operations such as `Start`, `Stop`, `Softstop`, `Reset`, or `Softreset` applied across all instances in the pool together, or detaching an individual instance from the pool for isolated forensic investigation without terminating it.

## Comparing instance pool scaling and capacity options

Architectural design questions frequently test when horizontal scaling via instance pools outperforms vertical shape changes, and when a capacity reservation is still necessary alongside autoscaling.

Horizontal **metric-based autoscaling** fits stateless web tiers, microservices, and worker queues that sit behind a load balancer and run across multiple nodes without downtime during scale-in or scale-out. **Schedule-based autoscaling** fits workloads with known calendar rhythms: scaling a pool out 15 minutes before morning logins begin, or running `Stop` and `Start` lifecycle state actions to shut down development pools overnight without losing installed boot disk files.

By contrast, **vertical resizing** (changing OCPUs or memory on a flexible shape) fits monolithic applications or single-node databases that cannot run clustered. Vertical resizing always requires stopping and restarting the instance, causing a brief outage. Finally, a **capacity reservation** does not scale instances on its own; instead, you attach it to an instance configuration so that when an instance pool scales out in a specific availability domain, OCI allocates instances from your pre-reserved hardware rather than competing for shared regional capacity.

:::warning Changing the instance configuration on an active pool
Updating an instance pool to reference a new instance configuration does **not** automatically rebuild or replace existing running instances in the pool. New configuration settings apply only to instances launched afterward during scale-out or manual replacement. To roll out a new image across existing nodes, update the pool's instance configuration and then replace instances in controlled batches (or deploy a new pool behind the load balancer).
:::

## Metric-based vs schedule-based autoscaling

An **autoscaling configuration** attaches to an instance pool and adjusts capacity automatically using one or more scaling policies. OCI supports two distinct autoscaling policy types:

1. **Metric-based autoscaling**: Adds or removes instances when a monitored Compute metric crosses a threshold you define. Supported metrics are **CPU utilization** and **memory utilization**.
   - **Cooldown period**: The minimum wait time (in seconds) between consecutive scaling actions, giving newly launched instances time to boot and start serving load before another scale-out triggers. The minimum cooldown period in OCI is **300 seconds**.
   - **Initial, minimum, and maximum instance counts**: Bounds that protect the service from scaling down below baseline availability or scaling out beyond budget and quota limits.
   - **Scale-out and scale-in rules**: Threshold conditions (such as CPU > 75 percent) paired with the number of instances to add or subtract.
2. **Schedule-based autoscaling**: Executes scaling actions at fixed calendar times defined by **Quartz cron expressions** evaluated in **UTC**.
   - **Pool size scaling**: Adjusts the target number of instances before known traffic peaks (for example, scaling up 15 minutes before 08:00 UTC business hours).
   - **Lifecycle state actions**: Changes the lifecycle state of all instances in the pool on schedule (`Start`, `Stop`, `Reboot`, or `Force stop`), ideal for stopping non-production or daytime-only pools overnight without losing instance state.

| Scaling mechanism | Trigger source | Best-fit workload | Key configuration detail |
|---|---|---|---|
| **Metric-based autoscaling** | CPU or memory utilization | Unpredictable traffic bursts | Minimum 300-second cooldown between events |
| **Schedule-based autoscaling** | Quartz cron expression (UTC) | Predictable business hours or batch windows | Can resize pool or start/stop all instances |
| **Vertical resizing (shape edit)** | Manual or scripted stop/edit/start | Monolithic apps that cannot scale out horizontally | Requires instance stop/restart downtime |
| **Capacity reservation** | Pre-allocated AD capacity | Failover or guaranteed scale-out headroom | Reserves hardware in one AD; does not autoscale alone |

Notice how **autoscaling** and **capacity reservations** complement each other. Autoscaling triggers when to add instances, while a capacity reservation referenced in the instance configuration guarantees that physical capacity exists in the availability domain when the scale-out event fires.

:::predict Predict before checking: a team wants an instance pool of four web servers to drop to zero running cost overnight while keeping their attached boot volumes intact, then come back online at 07:45 UTC Monday through Friday. Which autoscaling feature handles this without terminating and recreating instances?
Use **schedule-based autoscaling** with **lifecycle state actions** (`Stop` at night and `Start` at 07:45 UTC using Quartz cron expressions). Terminating and recreating instances discards ephemeral state, whereas scheduled lifecycle actions stop and restart the existing pool instances.
:::

## Creating pools and autoscaling policies via CLI

The workflow below links an instance configuration to an instance pool and attaches a metric-based autoscaling configuration.

```bash
# 1. Create an instance pool across one availability domain and three fault domains
oci compute-management instance-pool create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --instance-configuration-id ocid1.instanceconfiguration.oc1.phx.exampleconfig \
  --size 2 \
  --placement-configurations '[{"availabilityDomain":"Uocm:PHX-AD-1","primarySubnetId":"ocid1.subnet.oc1.phx.examplesubnet","faultDomains":["FAULT-DOMAIN-1","FAULT-DOMAIN-2","FAULT-DOMAIN-3"]}]'

# 2. Attach a metric-based autoscaling configuration (minimum 300-second cooldown)
oci autoscaling configuration create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name "portal-cpu-autoscale" \
  --cool-down-in-seconds 300 \
  --is-enabled true \
  --resource '{"id":"ocid1.instancepool.oc1.phx.examplepool","type":"instancePool"}' \
  --policies file://autoscale-policy.json
```

When writing `autoscale-policy.json`, verify that the metric threshold for scale-in sits comfortably below the scale-out threshold (for example, scale out when CPU > 75 percent and scale in when CPU < 30 percent) to prevent rapid scale-out and scale-in oscillation once the 300-second cooldown expires.

## Decision lab: choosing the right scaling strategy

Walk through the decision scenario below to choose between metric-based autoscaling, schedule-based autoscaling, vertical resizing, and capacity reservations for three real operational constraints.

```oca-lab
{
  "id": "oci-l-1-2-scaling-decision",
  "type": "branch",
  "title": "Select the right OCI Compute scaling pattern",
  "prompt": "Evaluate the workload architecture, downtime tolerance, and capacity risk to pick the best OCI Compute scaling approach.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "A stateless web API runs behind an OCI Load Balancer. Traffic spikes unpredictably by 3x during weather alerts, and the team needs scale-out headroom to succeed immediately in AD-1.",
      "choices": [
        {
          "label": "Use an instance pool with metric-based autoscaling (300-second cooldown) backed by a capacity reservation in AD-1",
          "next": "step2",
          "verdict": "best",
          "outcome": "Elastic horizontal scaling with guaranteed AD capacity",
          "explain": "Metric-based autoscaling responds to sudden CPU/memory spikes, while referencing a capacity reservation in the instance configuration ensures AD-1 has hardware available during scale-out."
        },
        {
          "label": "Use schedule-based autoscaling with fixed UTC cron rules only",
          "verdict": "avoid",
          "outcome": "Misses unscheduled weather-alert spikes",
          "explain": "Schedule-based scaling handles predictable calendar windows, not unpredictable event-driven bursts."
        },
        {
          "label": "Vertically resize the single API instance to a larger E5.Flex shape during each alert",
          "verdict": "avoid",
          "outcome": "Causes downtime on a single node",
          "explain": "Vertical resizing requires stopping and restarting the instance, interrupting active requests."
        }
      ]
    },
    "step2": {
      "prompt": "Next, a legacy single-node licensing server cannot run in an active-active cluster and runs out of RAM during quarterly closing. A 10-minute Sunday maintenance window is approved.",
      "choices": [
        {
          "label": "Stop the instance during the maintenance window, increase memory on its flexible shape, and start it",
          "next": "step3",
          "verdict": "best",
          "outcome": "Clean vertical scaling within approved downtime",
          "explain": "Flexible shapes allow changing memory and OCPUs independently via stop, edit, and start without rebuilding the VM."
        },
        {
          "label": "Place the legacy licensing server in an instance pool with metric-based autoscaling",
          "verdict": "avoid",
          "outcome": "Breaks single-node licensing constraint",
          "explain": "Instance pools scale horizontally by adding duplicate instances, which does not fit a workload that cannot run clustered."
        }
      ]
    },
    "step3": {
      "prompt": "Finally, an internal developer sandbox pool is unused from 20:00 to 07:00 UTC on weekdays and all weekend. Developers want their installed packages preserved when work resumes.",
      "choices": [
        {
          "label": "Configure schedule-based autoscaling with Stop and Start lifecycle actions in UTC",
          "verdict": "best",
          "outcome": "Predictable overnight savings without rebuilding nodes",
          "explain": "Schedule-based lifecycle actions stop the pool instances at 20:00 UTC and start them at 07:00 UTC while keeping boot volumes intact."
        },
        {
          "label": "Enable metric-based autoscaling with minimum size set to 0",
          "verdict": "ok",
          "outcome": "Terminates instances instead of stopping them",
          "explain": "Metric-based scale-in terminates instances and removes local state unless packages are baked into a custom image or cloud-init."
        }
      ]
    }
  }
}
```

:::exam-lens Scaling traps to watch on the exam
Remember four distinctions for `oci-1.2`: **300 seconds** is the minimum cooldown for metric-based autoscaling, **Quartz cron in UTC** drives schedule-based autoscaling, **schedule-based lifecycle actions** stop/start pools without terminating instances, and changing an **instance configuration** does not alter already-running pool members.
:::
