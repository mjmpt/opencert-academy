---
id: pca-l-2.3b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.3]
lang: en
title: "Configuring container, serverless and VMware compute"
summary: "How to configure GKE clusters (Autopilot, private, regional, Workload Identity), Cloud Run services and jobs (scaling, concurrency, networking), and Google Cloud VMware Engine, including networking for each."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview
    title: "GKE Autopilot overview"
    checked: 2026-11-24
    expect: ["autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/vmware-engine/docs/overview
    title: "Google Cloud VMware Engine overview"
    checked: 2026-11-24
    expect: ["vmware engine"]
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation"
    checked: 2026-11-24
    expect: ["workload identity federation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Enterprise migrates legacy vSphere estate and containerized apps
An airline's digital team runs 60 microservices. Some need Kubernetes features, some are simple HTTP APIs, and a set of crew-scheduling systems still run on VMware and cannot be modified for two years. Security requires that no workload uses service account keys, that clusters have no public endpoints, and that internal services are reachable only from the airline's networks. The architect must configure GKE, Cloud Run and VMware Engine to meet these rules.
:::

## Configure GKE Autopilot/Standard, Cloud Run, and Google Cloud VMware Engine

### GKE cluster configuration

- **Mode**: Autopilot for most clusters (Google manages nodes, applies security hardening, bills per pod); Standard when node-level control is needed.
- **Availability**: **regional clusters** replicate the control plane and spread nodes across zones.
- **Private clusters**: nodes without external IPs; the control plane endpoint private or restricted with authorized networks. Access through Cloud VPN, Interconnect, IAP or a bastion pattern.
- **Networking**: VPC-native with secondary ranges for pods and services; **Gateway API** or Ingress to create Cloud Load Balancers; network policies (Dataplane V2) to restrict pod-to-pod traffic.
- **Identity**: **Workload Identity Federation for GKE** maps Kubernetes service accounts to IAM principals, so pods call Google APIs without keys.
- **Release channels** (Rapid, Regular, Stable) and maintenance windows control upgrades.
- **Security features**: Shielded GKE nodes, Binary Authorization for trusted images, GKE security posture dashboards.

### Cloud Run configuration

- **Scaling**: minimum and maximum instances; **concurrency** (requests per instance, default up to 80 and configurable) decides how many instances run for a load.
- **CPU allocation**: CPU only during requests (cheaper) or always allocated (for background work).
- **Ingress settings**: all, internal, or internal and Cloud Load Balancing, to keep services private.
- **Egress**: **Direct VPC egress** or Serverless VPC Access connectors to reach private resources; route all egress through the VPC for fixed outbound IPs via Cloud NAT.
- **Identity**: each service runs as a dedicated service account; **IAM invoker** controls who can call it.
- **Revisions and traffic splitting** for gradual rollouts.
- **Jobs** for run-to-completion tasks with parallel tasks and retries.

### Google Cloud VMware Engine

VMware Engine gives a **private cloud** with vSphere, vSAN and NSX on dedicated bare-metal nodes in a Google Cloud region. You manage VMs with vCenter as on-premises. Networking connects the private cloud to your VPC (VPC peering through the VMware Engine network) and to on-premises (Interconnect or VPN), so VMware VMs reach Google services such as Cloud Storage and BigQuery privately. Size node counts for capacity and availability (clusters need a minimum number of nodes).

### Choosing per service

| Service need | Configuration |
|---|---|
| Kubernetes features, many services | GKE Autopilot regional private cluster |
| Simple HTTP API, scale to zero | Cloud Run service with ingress internal-and-load-balancer |
| Background queue consumer | Cloud Run with CPU always allocated, or Cloud Run worker pools where available, or GKE |
| Scheduled batch | Cloud Run jobs |
| Unmodifiable VMware systems | VMware Engine private cloud |

### Cost and scaling settings that matter

The defaults are rarely the cheapest or fastest choice. For Cloud Run, the main levers are concurrency (higher means fewer instances for the same load, if the code handles it), minimum instances (removes cold starts but bills when idle), CPU allocation (request-only billing is cheaper for request-driven services) and memory size. For GKE Autopilot, pod resource requests decide the bill, so set requests from measured usage and use the Vertical Pod Autoscaler recommendations. For VMware Engine, node count is the cost driver; consolidate VMs and right-size them inside vSphere before adding nodes. Review these settings monthly with cost reports per service.

## Match container autonomy and legacy hypervisor needs

The airline's configuration:

1. **GKE**: one Autopilot regional private cluster per environment in `europe-west1`, control plane reachable only from the corporate network through Interconnect (authorized networks), Workload Identity Federation for GKE for all pods, Binary Authorization requiring images signed by the CI pipeline.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: booking-api
  namespace: booking
  annotations:
    iam.gke.io/gcp-service-account: booking-api@airline-prod.iam.gserviceaccount.com
```

The IAM binding gives the Kubernetes service account the Workload Identity User role on that IAM service account, so the pod gets short-lived credentials with no key file.

2. **Cloud Run** for 25 simple APIs: ingress set to internal and Cloud Load Balancing, invoker restricted to the internal load balancer's service account and specific callers, Direct VPC egress to reach Cloud SQL private IP, concurrency 40 for CPU-heavy endpoints.

```bash
gcloud run deploy fare-quote --image=europe-docker.pkg.dev/airline/apps/fare-quote:3.1.0 \
  --region=europe-west1 --ingress=internal-and-cloud-load-balancing \
  --service-account=fare-quote@airline-prod.iam.gserviceaccount.com \
  --no-allow-unauthenticated --concurrency=40 --min-instances=2 \
  --network=vpc-prod --subnet=snet-run-ew1 --vpc-egress=private-ranges-only
```

3. **VMware Engine** private cloud with four nodes for crew scheduling, connected to the Shared VPC and to the data center over Interconnect; VMs back up to Cloud Storage through the VMware backup tool.

An organization policy blocks creation of service account keys (`iam.disableServiceAccountKeyCreation`), which the design satisfies because every workload uses federated identity.

### Upgrades and maintenance

Plan how each platform changes under you. GKE release channels upgrade the control plane and, in Autopilot, the nodes automatically; set maintenance windows and exclusions around peak periods, and test workloads on the next version in a staging cluster. Cloud Run is managed for you, but your container images still need regular rebuilds for base image patches. VMware Engine upgrades are coordinated by Google; follow the notifications and test critical VMs after each maintenance event.

Define clear cluster multi-tenancy rules (namespaces, Workload Identity, network policies, resource quotas) before onboarding multiple application teams onto shared GKE clusters.

:::predict Which option lets an organization move existing vSphere VMs to Google Cloud with minimal refactoring?
Google Cloud VMware Engine (GCVE) provides native vSphere, vSAN, and NSX environments managed on Google Cloud hardware.
:::

:::warning Avoid over-sizing GKE node pools when Autopilot or Cloud Run suffices
- **Public GKE control planes.** They expand the attack surface. Use private endpoints or authorized networks.
- **Service account keys in pods.** Keys leak. Use Workload Identity Federation for GKE.
- **Cloud Run services open to all.** Default ingress and unauthenticated access expose internal APIs. Restrict ingress and require IAM.
- **Concurrency left at defaults for CPU-heavy work.** Latency rises. Tune concurrency per service.
- **VMware Engine without network planning.** Overlapping ranges with on-premises break routing. Plan addresses first.
- **Standard clusters by habit.** Autopilot reduces operations and applies security defaults.

- **Ignoring quotas for new platforms.** Projects have limits on Cloud Run instances, GKE nodes and IPs. Check and raise quotas before launch.
:::

:::exam-lens Select container, serverless, or VMware runtimes by operational model
- Configure GKE: Autopilot or Standard, regional, private, VPC-native, Workload Identity Federation, Binary Authorization, release channels.
- Configure Cloud Run: scaling, concurrency, CPU allocation, ingress, VPC egress, IAM invoker, revisions and jobs.
- Configure VMware Engine private clouds and their connectivity.
- Choose the right platform per workload and meet keyless identity requirements.

Key takeaways:

- GKE Autopilot regional private clusters with federated identity are a strong default.
- Cloud Run settings control scale, cost, privacy and access.
- VMware Engine hosts unmodifiable VMware workloads close to Google services.
- Keyless identity (Workload Identity Federation) and restricted ingress are security baselines.
- Plan upgrades and image rebuilds for every platform.
:::
