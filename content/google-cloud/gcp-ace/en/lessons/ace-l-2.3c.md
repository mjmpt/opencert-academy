---
id: ace-l-2.3c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: en
title: "Load balancing, DNS and hybrid connectivity"
summary: "Choose a load balancer type, create health-checked backends, publish names with Cloud DNS and connect on-premises with VPN or Interconnect."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["interconnect"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
The shop's web tier runs in a managed instance group in two regions. Customers worldwide use `shop.retail.example`, and the company wants the nearest healthy region to answer, TLS terminated at the edge, and an internal service reachable only from within the VPC. Meanwhile the data center has to connect to the VPC with encrypted links now and a dedicated link later.
:::

## Load balancers, Cloud DNS and hybrid links

### Cloud Load Balancing

Google's load balancers are managed services, not VMs you run. You choose by **traffic type** (HTTP(S), TCP/SSL, UDP), **scope** (external or internal), and **scope of deployment** (global or regional). The product naming is by role, for example **global external Application Load Balancer**, **regional internal Application Load Balancer**, **external passthrough Network Load Balancer** and **internal passthrough Network Load Balancer**.

| Need | Typical choice |
|---|---|
| Public website, HTTP(S), multiple regions, one anycast IP | Global external Application Load Balancer |
| HTTP(S) between internal services in one region | Regional internal Application Load Balancer |
| TCP or UDP, preserve client IP, high performance | Passthrough Network Load Balancer (external or internal) |
| TCP proxy with TLS offload for non-HTTP | Proxy Network Load Balancer |

Parts of an Application Load Balancer: a **forwarding rule** with an IP address, a **target HTTPS proxy** with an SSL certificate, a **URL map** for host and path routing, **backend services** with health checks, and **backends** such as managed instance groups, serverless NEGs (Cloud Run) or Cloud Storage buckets. Global load balancers can enable **Cloud CDN** and **Cloud Armor** security policies for caching and WAF protection.

### Health checks

A **health check** tests backends on a port and path at an interval. After a number of failures a backend is marked unhealthy and receives no new traffic, and when it recovers it rejoins. Probes originate from the Google ranges `130.211.0.0/22` and `35.191.0.0/16`, so firewall rules must allow them.

### Cloud DNS

**Cloud DNS** hosts authoritative DNS zones on Google's network. A **public zone** answers the internet. A **private zone** answers only for the VPC networks you select, which suits names for internal services. Record sets map names to addresses, and the SLA and anycast serving are managed. **DNS forwarding and peering** let VPCs resolve on-premises names and share zones.

### Hybrid connectivity

| Option | What it is | Use |
|---|---|---|
| HA VPN | IPsec tunnels over the internet, 99.99 percent SLA when configured with two tunnels | Quick, encrypted, moderate bandwidth |
| Dedicated Interconnect | Direct physical connection at a colocation facility | High bandwidth, low latency, you manage the cross-connect |
| Partner Interconnect | Connection through a service provider | When you cannot reach a Google facility |
| Cross-Cloud Interconnect | Link to another cloud provider | Multicloud |

All use **Cloud Router**, which exchanges routes with the on-premises router over **BGP**, so routes update automatically. Dedicated and Partner Interconnect are not encrypted by default; MACsec or HA VPN over Interconnect adds encryption.

**VPC Network Peering** connects two VPCs privately. Peering is not transitive, and ranges must not overlap. **Shared VPC** shares one network from a host project to service projects (lesson 3.3).

## Route external and on-premises traffic

Create a global external Application Load Balancer in front of an existing managed instance group `web-mig` in `europe-west4`:

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz

gcloud compute backend-services create web-be --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --protocol=HTTP --health-checks=web-hc
gcloud compute backend-services add-backend web-be --global \
  --instance-group=web-mig --instance-group-region=europe-west4

gcloud compute url-maps create web-map --default-service=web-be
gcloud compute ssl-certificates create web-cert --domains=shop.retail.example --global
gcloud compute target-https-proxies create web-proxy --url-map=web-map --ssl-certificates=web-cert
gcloud compute addresses create web-ip --global
gcloud compute forwarding-rules create web-fr --global \
  --load-balancing-scheme=EXTERNAL_MANAGED --network-tier=PREMIUM \
  --address=web-ip --target-https-proxy=web-proxy --ports=443
```

Point the name at the address with Cloud DNS:

```bash
gcloud dns managed-zones create retail-zone --dns-name=retail.example. --description="public zone"
gcloud dns record-sets create shop.retail.example. --zone=retail-zone --type=A --ttl=300 \
  --rrdatas=$(gcloud compute addresses describe web-ip --global --format="value(address)")
```

Create an HA VPN to the data center with two tunnels and a Cloud Router for BGP:

```bash
gcloud compute vpn-gateways create ha-gw --network=retail-vpc --region=europe-west4
gcloud compute routers create vpn-router --network=retail-vpc --region=europe-west4 --asn=64514
gcloud compute external-vpn-gateways create onprem-gw --interfaces=0=203.0.113.10,1=203.0.113.11
gcloud compute vpn-tunnels create tun0 --region=europe-west4 --vpn-gateway=ha-gw --interface=0 \
  --peer-external-gateway=onprem-gw --peer-external-gateway-interface=0 \
  --shared-secret="$SECRET" --router=vpn-router --ike-version=2
```

A second tunnel on interface 1 completes the pair, and BGP sessions on the router exchange routes. Use Secret Manager for the shared secret.

### Decision guide for hybrid links

| Situation | Choice |
|---|---|
| Need encrypted connectivity this week | HA VPN |
| Sustained multi-gigabit traffic, low latency | Dedicated Interconnect |
| No colocation presence near Google | Partner Interconnect |
| Two VPCs in Google Cloud | VPC peering or Shared VPC |

### Premium and Standard network tiers

Traffic between users and Google can travel on Google's backbone for most of its path (Premium Tier) or leave Google's network near the origin region and cross the public internet (Standard Tier). Premium is the default and is required for global load balancing with a single anycast address. Standard Tier is cheaper and suits regional services where latency to distant users matters less. The tier is chosen on the IP address or forwarding rule, and an exam question that mentions "lowest cost for a regional internal tool" may be pointing at Standard Tier, while "lowest latency worldwide" points at Premium.

### Securing the front door

Attach a **Cloud Armor** security policy to the backend service to filter by IP range, country or a preconfigured WAF rule set, and to rate-limit abusive clients. Use **Google-managed certificates** so that renewal needs no action, and set an HTTP-to-HTTPS redirect with a second forwarding rule or a URL map redirect. For private services, an **internal Application Load Balancer** uses a proxy-only subnet in the region, which must be created before the balancer works. A common mistake is to create the internal balancer, see no healthy backends and forget the health check firewall rule or the proxy-only subnet.

### Name resolution inside and outside

Private DNS zones in Cloud DNS attach to VPC networks, so `db.internal.retail.example` resolves only inside. To resolve on-premises names from Google Cloud, create a **forwarding zone** that sends queries for `corp.example` to the on-premises DNS servers over the VPN or Interconnect. To let on-premises hosts resolve Google Cloud private names, create an **inbound server policy** that gives an internal address to query. Also keep TTLs low before a migration or cutover, for example 60 seconds a day ahead, so that clients pick up a change quickly.

## Operational gotchas to watch for

- **Forgetting health check firewall rules.** The load balancer reports no healthy backends.
- **Choosing an HTTP(S) balancer for non-HTTP traffic.** Use a Network Load Balancer for TCP or UDP.
- **Expecting VPC peering to be transitive.** Peer each pair or use a hub design.
- **A single VPN tunnel.** The 99.99 percent SLA needs the HA configuration with redundancy on both sides.
- **Assuming Interconnect traffic is encrypted.** Add MACsec or an overlay VPN.
- **Waiting on a managed certificate.** Google-managed certificates provision after DNS points to the load balancer.

:::warning Match load balancer scope and protocol to client location
Choose an **external Application Load Balancer** for global HTTP/HTTPS routing with URL maps and Cloud Armor WAF, a **regional internal Application Load Balancer** for private VPC HTTP workloads, and a **passthrough Network Load Balancer** when clients must preserve source IP or use non-HTTP TCP/UDP protocols.
:::

:::predict An on-premises data center requires encrypted private connectivity to a Google Cloud VPC over the public internet within two hours for a pilot test. Which hybrid option ships fastest?
**Cloud VPN** (HA VPN) deploys in minutes over the public internet using IPsec tunnels. Reserve **Cloud Interconnect** (Dedicated or Partner) for high-bandwidth, low-latency, consistent private circuits that take longer to provision.
:::

Always verify **Cloud DNS** private zones are attached strictly to authorized VPC networks and confirm **health check** firewall rules permit Google Cloud probe ranges (`35.191.0.0/16` and `130.211.0.0/22`) so healthy backends are never marked `UNHEALTHY` unnecessarily.

:::exam-lens What the exam tests
- Select a load balancer from protocol, scope and client IP needs.
- Describe the building blocks of an HTTP(S) load balancer and its health checks.
- Choose public or private Cloud DNS zones.
- Pick between HA VPN, Dedicated and Partner Interconnect.
- Know that peering is not transitive and ranges cannot overlap.
:::
