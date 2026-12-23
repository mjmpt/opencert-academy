---
id: pca-l-2.1c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.1]
lang: en
title: "Load balancing and access to cloud-adjacent services"
summary: "How to configure Cloud Load Balancing for internet, internal and hybrid backends, serverless and GKE backends, Cloud CDN, and private access to Google APIs and partner services."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
  - url: https://cloud.google.com/vpc/docs/private-service-connect
    title: "Private Service Connect"
    checked: 2026-11-24
    expect: ["private service connect"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview"
    checked: 2026-11-24
    expect: ["gke"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-region API chooses between global external and internal LBs
A sports streaming company serves its website and APIs to viewers in 30 countries. The video player API runs on GKE in two regions, the account service on Cloud Run, a legacy subscription system still runs on-premises, and match statistics come from a partner's service. Viewers in South America complain about slow page loads, the on-premises system cannot be reached by the cloud front end without public exposure, and the security team wants one place to enforce WAF rules. The architect must configure load balancing and private access for all of these backends.
:::

## Configure external, internal, pass-through, and proxy load balancers

### The global external Application Load Balancer

The **global external Application Load Balancer** gives a single anycast IP address worldwide. Requests enter Google's network at the closest edge location, TLS can terminate there, and the load balancer routes to the closest healthy backend. It supports:

- **URL maps**: route by host and path (`/api/*` to GKE, `/account/*` to Cloud Run, static content to a bucket).
- **Backend services** for instance groups and network endpoint groups (NEGs), and **backend buckets** for Cloud Storage.
- **Cloud CDN** caching at the edge, with cache keys and TTLs per backend.
- **Google Cloud Armor** security policies for WAF, rate limiting and bot rules.
- Managed TLS certificates and Certificate Manager for many domains.

### Network endpoint groups

NEGs connect the load balancer to different backend types:

| NEG type | Backend |
|---|---|
| Zonal NEG | GKE pods (container-native load balancing) or VM endpoints |
| Serverless NEG | Cloud Run services and Cloud Run functions, App Engine |
| Hybrid connectivity NEG | IP and port endpoints on-premises or in another cloud, reached over Interconnect or VPN |
| Internet NEG | External backends on the internet |
| Private Service Connect NEG | A published service or Google API reached through PSC |

Container-native load balancing with zonal NEGs sends traffic directly to pods rather than to nodes, which improves latency and health checking.

### Internal and regional options

- **Internal Application Load Balancer** for HTTP between internal services, regional or cross-region.
- **Internal passthrough Network Load Balancer** for TCP and UDP inside a VPC, preserving client IPs.
- **Regional external Application Load Balancer** when traffic and termination must stay in one region, for example for data residency.

### Private access to Google and partner services

- **Private Google Access** for internal VMs to reach Google APIs.
- **Private Service Connect endpoints** for Google APIs (one internal IP for all supported APIs) and for **published services** of partners, such as the statistics provider, without peering networks.
- **Private services access** (a peering-based connection) for some Google-managed services such as Cloud SQL private IP, where PSC is not used.

### Performance features

Serving from the edge with Cloud CDN, enabling HTTP/2 and HTTP/3 (QUIC), and placing backends in regions close to users reduce latency. The load balancer's **latency-based routing** sends users to the nearest backend with capacity, and **outlier detection** stops sending traffic to failing endpoints.

### Designing the URL map

The URL map is where many design decisions become visible, so plan it like an API: group paths by backend and by caching behavior, keep one host per product or audience, and decide which paths need Cloud Armor rules that differ from the default. Use **path matchers** and **route rules** for advanced cases such as header-based routing to a canary backend, request and response header changes, redirects from HTTP to HTTPS, and traffic splitting by weight between two backend services during a migration. Keep the URL map in Terraform so every routing change is reviewed.

## Connect cloud-adjacent partner services via Private Service Connect

The architect's configuration:

1. **One global external Application Load Balancer** with the domain `watch.example.com` and a Google-managed certificate.
2. **URL map**:
   - `/api/player/*` to a backend service with zonal NEGs from GKE clusters in `us-east1` and `southamerica-east1`.
   - `/account/*` to a serverless NEG for the Cloud Run account service, deployed in both regions.
   - `/static/*` to a backend bucket with Cloud CDN.
   - `/subscriptions/*` to a hybrid connectivity NEG pointing at the on-premises subscription system over Interconnect.
3. **Cloud Armor** policy on all backend services with preconfigured WAF rules and per-IP rate limiting on `/account/login`.
4. **Partner statistics**: a PSC endpoint in the GKE VPC reaches the partner's published service privately.

Creating the serverless NEG and adding it to a backend service:

```bash
gcloud compute network-endpoint-groups create neg-account-sae1 \
  --region=southamerica-east1 --network-endpoint-type=serverless \
  --cloud-run-service=account-svc
gcloud compute backend-services create be-account --global \
  --load-balancing-scheme=EXTERNAL_MANAGED
gcloud compute backend-services add-backend be-account --global \
  --network-endpoint-group=neg-account-sae1 \
  --network-endpoint-group-region=southamerica-east1
```

Adding the `southamerica-east1` backends cut page load time for viewers in Brazil from 2.4 s to 0.9 s, because requests no longer crossed to North America.

### Health checks and failover

Every backend service needs a health check that reflects the application, such as an HTTP path that verifies the service and its critical dependency. The load balancer stops sending traffic to unhealthy endpoints and shifts users to the next closest healthy region. For hybrid NEGs, health checks travel over the Interconnect and must be allowed by on-premises firewalls.

Configure accurate HTTP(S) health checks mirroring real application readiness (not just TCP port open) so unhealthy instances drain automatically before affecting users.

:::predict When should you pick an internal Application Load Balancer over a global external Application Load Balancer?
Choose an internal Application Load Balancer when clients reside strictly inside your VPC or connected hybrid networks and traffic must stay private.
:::

:::warning Avoid terminating external TLS with outdated policies or self-managed certificates
- **One region for global users.** Latency suffers. Add backends near users behind the global load balancer.
- **Exposing on-premises systems with public IPs.** Use hybrid NEGs over private connectivity.
- **Instance group backends for GKE when container-native load balancing is available.** Extra hops and weaker health checks. Use NEGs.
- **Cloud CDN without a cache key plan.** Personalized responses can be cached for everyone. Configure cache modes and keys carefully.
- **Peering with partners to consume one service.** Use Private Service Connect.
- **Health checks blocked by firewalls.** Allow Google's health check ranges, including for hybrid backends.

- **No plan for certificates on many domains.** Expiring or missing certificates break sites. Use Google-managed certificates or Certificate Manager maps for all hostnames.
:::

:::exam-lens Match load balancer scope, layer, and SSL termination to workloads
- Configure the global external Application Load Balancer with URL maps, backend services, backend buckets and Cloud CDN.
- Choose NEG types for GKE, serverless, hybrid, internet and PSC backends.
- Choose internal or regional load balancers where traffic must stay private or regional.
- Use Private Google Access, PSC and private services access for cloud-adjacent services.

Key takeaways:

- One anycast IP, edge TLS and URL maps make the global Application Load Balancer the front door for web apps.
- NEGs connect GKE pods, serverless services, on-premises endpoints and published services.
- Cloud CDN and nearby backends reduce latency; Cloud Armor protects every backend.
- Internal and regional load balancers serve private and residency-bound traffic.
- PSC and private access keep traffic to Google and partner services off the internet.
:::
