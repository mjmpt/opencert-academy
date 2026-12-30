---
id: ocif-l-2.1b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-2.1]
lang: en
title: "Compute images, autoscaling, containers, and OCI Functions"
summary: "Understand OCI platform and custom images, instance configurations and autoscaling, OCI Kubernetes Engine (OKE), Container Instances, and serverless OCI Functions."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Compute/References/images.htm
    title: "Platform Images (Oracle)"
    checked: 2026-12-30
    expect: ["Platform Images"]
  - url: https://docs.oracle.com/iaas/Content/Compute/Tasks/autoscalinginstancepools.htm
    title: "Autoscaling (Oracle)"
    checked: 2026-12-30
    expect: ["Autoscaling"]
  - url: https://docs.oracle.com/iaas/Content/ContEng/Concepts/contengoverview.htm
    title: "Overview of Kubernetes Engine (OKE) (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Kubernetes Engine"]
  - url: https://docs.oracle.com/iaas/Content/Functions/Concepts/functionsoverview.htm
    title: "Overview of Functions (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Modernization planning session
A retail software team currently maintains twelve manually configured Linux VMs behind a Load Balancer. Provisioning a patched node during holiday traffic takes 45 minutes of manual setup, and an image-resizing microservice runs 24/7 on an idle VM even though uploads arrive only a few times per hour. Moving to OCI images, autoscaling pools, containers, and serverless functions matches each workload to the right level of operational overhead.
:::

## Platform, Marketplace, and Custom Images

Every OCI Compute instance boots from an **image**, which serves as the operating system template and pre-installed software baseline written to the instance's Boot Volume. OCI organizes images into three primary categories:

1. **Oracle Platform Images**: Oracle-maintained, pre-built OS templates including Oracle Linux, Ubuntu, Rocky Linux, CentOS, and Microsoft Windows Server. Oracle provides specialized variants such as Oracle Linux Cloud Developer and GPU-enabled images with pre-installed drivers.
2. **Oracle Cloud Marketplace Images**: Partner-published and Oracle-published solution images (such as firewalls, security appliances, enterprise databases, or analytics stacks) ready for rapid launch.
3. **Custom Images**: Snapshots captured from an existing configured OCI instance (preserving hardened OS settings, runtime packages, and agents) or imported from an external on-premises virtual machine (VMDK or QCOW2) to speed up repeatable deployments and migrations.

Keep in mind that capturing a custom image from a running instance takes the instance briefly offline (or pauses writes) during image creation, and custom images live inside a single region unless you export and import them via Object Storage to another region.

## Instance Configurations, Instance Pools, and Autoscaling

Manually clicking through the Console to launch identical web servers introduces configuration drift. OCI standardizes repeatable fleet management through three linked resources:

- **Instance Configuration**: A reusable blueprint specifying the shape, image, subnet, NSGs, SSH keys, and cloud-init metadata for a compute node.
- **Instance Pool**: A managed group of identical compute instances created from one Instance Configuration and distributed automatically across multiple Availability Domains and Fault Domains for high availability.
- **Autoscaling Configuration**: Attaches scaling rules to an Instance Pool so OCI automatically adds or removes instances as demand changes.

OCI supports two autoscaling modes for Instance Pools:

1. **Metric-based autoscaling**: Evaluates monitoring metrics (such as CPU utilization or memory utilization) against upper and lower thresholds with cooldown periods. For example, scale out by 2 instances when average CPU exceeds 75 percent, and scale in when CPU drops below 25 percent.
2. **Schedule-based autoscaling**: Adjusts minimum/maximum/initial pool size on a predictable cron-like schedule, such as scaling up before 08:00 Monday business hours and scaling back down at 19:00.

:::exam-lens Scaling up versus scaling out in OCI
On 1Z0-1085-26 questions, distinguish **vertical scaling** from **horizontal autoscaling**:
- **Vertical scaling (resizing)**: Changing OCPUs and memory on a **single flexible VM** (requires stopping and restarting the VM).
- **Horizontal autoscaling**: Using an **Instance Pool + Autoscaling Configuration** to add or remove identical VMs automatically with zero downtime to healthy peers behind a Load Balancer.
:::

## Containerized workloads: OKE and Container Instances

When teams package applications as OCI/Docker containers rather than full VM images, OCI offers two distinct container compute services depending on whether you want Kubernetes orchestration or serverless container execution:

1. **OCI Kubernetes Engine (OKE)**: A fully managed, CNCF-conformant **Kubernetes** service. Oracle manages the Kubernetes control plane (API server, etcd, scheduler) across multiple Fault Domains or ADs, while your worker nodes run as managed OCI Compute VMs, bare metal nodes, or **Virtual Nodes** (serverless Kubernetes pods where Oracle manages the underlying node infrastructure too). Choose OKE when you need Kubernetes scheduling, Helm charts, Ingress controllers, multi-container microservices, or portable Kubernetes manifests.
2. **OCI Container Instances**: A **serverless container compute service** that runs one or more containers directly without provisioning worker VMs or managing a Kubernetes cluster. You pick the CPU/memory shape and container image from OCI Container Registry (OCIR), and OCI provisions an isolated micro-VM sandbox for your container group. You pay only for the CPU and memory allocated to the running container instance.

Both services pull container images cleanly from **OCI Container Registry (OCIR)**, Oracle's managed, Docker-compatible private container registry.

## Serverless execution with OCI Functions

**OCI Functions** is a fully managed, multi-tenant, **Functions-as-a-Service (FaaS)** platform built on the open-source **Fn Project**. You write small event-driven functions in Python, Java, Go, Node.js, Ruby, or C#, package them as container images, and push them to OCIR.

Because OCI Functions packages code as Docker-compatible container images, developers can test functions locally using the open-source `fn` CLI before deploying them to an OCI Function Application. An **Application** in OCI Functions groups related functions together and binds them to a target VCN and subnet (typically a private subnet with a Service Gateway or NAT Gateway so functions can call Autonomous Database, Object Storage, or external webhooks). Inside that Application, individual functions inherit VCN access and authenticate to other OCI resources cleanly using **Resource Principals** without storing API keys in environment variables.

Key characteristics of OCI Functions for the exam:

- **Event-driven and ephemeral**: Functions trigger in response to HTTP requests via OCI API Gateway, Object Storage uploads (via OCI Events), Streaming messages, or scheduled timers.
- **No servers to patch or provision**: Oracle allocates compute automatically when invoked and scales concurrently to meet request bursts.
- **Pay-per-execution billing**: You pay only for the execution time and memory consumed while the function runs, dropping compute charges to zero when idle.
- **Execution model**: Each function runs inside a container with a bounded execution timeout (up to 5 minutes), making it ideal for lightweight APIs, webhook handlers, log enrichment, and thumbnail generation rather than long-running batch jobs.

| Compute abstraction | Operational management | Scaling unit | Billing model | Ideal workload |
|---|---|---|---|---|
| **Compute VM + Instance Pool** | You patch OS and runtime | Whole VM instances | Per second while running | Traditional apps, stateful services, legacy lift-and-shift |
| **OCI Kubernetes Engine (OKE)** | Oracle manages control plane; you manage pods (and optionally worker nodes) | Pods and worker nodes | Managed control plane options + worker compute | Complex microservices, portable K8s workloads |
| **OCI Container Instances** | Serverless containers (no K8s or VM patching) | Container group | Allocated CPU/memory while container runs | Isolated APIs, scheduled tasks, batch containers without K8s |
| **OCI Functions** | Fully serverless (code/image only) | Individual function invocations | Execution duration + memory + invocations | Event-driven glue, lightweight APIs, file triggers |

:::predict A developer needs to run a single containerized Python batch job for 20 minutes every night without creating or maintaining a Kubernetes cluster or managing a Linux OS. Which OCI compute option fits best?
**OCI Container Instances** fits best. It runs containers directly without Kubernetes cluster overhead or OS patching, and unlike OCI Functions (which target short event-driven invocations up to 5 minutes), Container Instances easily accommodate a 20-minute standalone container run.
:::

:::warning Watch container and serverless boundaries
- **Do not pick OCI Functions for long-running monoliths or multi-hour batch jobs**: Functions target short, stateless, event-driven invocations. Use Container Instances or Compute Instance Pools for long-lived jobs.
- **Remember where OKE control planes live**: Oracle manages the OKE Kubernetes control plane, while standard managed worker nodes run inside your tenancy's VCN and remain visible as Compute instances unless you select Virtual Nodes.
- **Verify regional scope for Custom Images**: A Custom Image captured in `us-ashburn-1` does not appear automatically in `eu-frankfurt-1`; export it to Object Storage and import it into the destination region if needed.
:::

Returning to the retail team's modernization session: capturing a hardened **Custom Image** into an **Instance Configuration** and **Instance Pool** automates web-tier autoscaling, while moving the sporadic image resizer to **OCI Functions** eliminates idle 24/7 VM costs entirely.
