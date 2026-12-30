---
id: oci-l-2.2e
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.2]
lang: en
title: "Load Balancers, Network Load Balancers, and Web Application Acceleration"
summary: "Select between OCI Flexible Load Balancer (L7) and Flexible Network Load Balancer (L4), tune backend health checks, and accelerate HTTP delivery with WAA caching and compression."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Balance/Concepts/balanceoverview.htm
    title: "Overview of Load Balancer (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Overview of Load Balancer"]
  - url: https://docs.oracle.com/iaas/Content/NetworkLoadBalancer/overview.htm
    title: "Overview of Flexible Network Load Balancer (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Overview of Flexible Network Load Balancer"]
  - url: https://docs.oracle.com/en-us/iaas/Content/web-app-acceleration/overview.htm
    title: "Overview of Web Application Acceleration (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Overview of Web Application Acceleration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief High-Frequency Telemetry Ingestion vs Accelerated Web Portal
A connected-vehicle platform exposes two public endpoints in `us-ashburn-1`: an HTTP/HTTPS driver portal that serves static dashboard assets alongside dynamic API calls, and a raw UDP/TCP vehicle telemetry listener whose backend IDS/logging daemons require the original client source IP address in packet headers without proxy header parsing. The team must choose the right OCI load balancer for each workload, verify health checks, and reduce origin CPU load on the driver portal.
:::

## Flexible Load Balancer (L7) vs Flexible Network Load Balancer (L4)

OCI offers two distinct managed load balancing services. Selecting the wrong tier either breaks protocol/source-IP requirements or forfeits Layer 7 routing and TLS offloading.

| Capability | Flexible Load Balancer | Flexible Network Load Balancer (NLB) |
|---|---|---|
| OSI Layer | Layer 7 (HTTP, HTTPS, HTTP/2, gRPC, WebSockets) and Layer 4 TCP | Layer 4 pass-through (**TCP, UDP, and ICMP**) |
| Bandwidth scaling | Flexible shape (set minimum and maximum Mbps, e.g., 10 Mbps to 8,000 Mbps) | Automatic elastic scaling with ultra-low latency |
| Client source IP visibility | Terminates TCP and inserts `X-Forwarded-For` HTTP header (optional Proxy Protocol) | **Preserves original client source IP** directly in packet headers |
| TLS/SSL handling | Supports SSL termination, end-to-end SSL, and SSL tunneling | Pass-through only (backends handle TLS termination) |
| L7 routing & persistence | Hostname routing, URL path routing, cookie session persistence, header rules | L4 5-tuple hash persistence (no HTTP path or cookie inspection) |
| Web Application Acceleration (WAA) | Supported (attach WAA policy to HTTP/HTTPS LB) | Not supported |

Use the **Flexible Load Balancer** whenever your application needs HTTPS termination, HTTP/2, path-based or hostname-based routing, cookie-based session affinity, or Web Application Acceleration. Use the **Flexible Network Load Balancer (NLB)** when workloads use **UDP or ICMP**, demand ultra-low pass-through latency, require **client source IP preservation** at the IP packet layer, or act as targets for **VTAP** packet mirroring and inline firewall appliances.

### SSL/TLS modes on Flexible Load Balancer

When configuring HTTPS listeners on a Layer 7 Flexible Load Balancer, choose one of three TLS modes based on certificate ownership and compliance requirements:

- **SSL Termination (Edge SSL)**: the Load Balancer holds the TLS certificate, decrypts incoming HTTPS traffic, applies HTTP header/path routing or WAA caching, and forwards plain HTTP (or re-encrypted traffic on internal networks) to backends.
- **End-to-End SSL**: the Load Balancer decrypts incoming HTTPS using the public certificate on the listener, inspects Layer 7 headers, and opens a fresh TLS session using a backend certificate configured on the backend set.
- **SSL Tunneling**: the Load Balancer forwards encrypted TLS bytes directly at TCP level to backends without decrypting them (backends handle certificates directly, and L7 HTTP features such as path routing and WAA cannot run).

### Public vs private visibility and high availability

Both Load Balancer types can be provisioned as **public** (assigned a public IP in a public subnet, routing to backends in private subnets across ADs) or **private** (assigned only a private IP inside a private subnet for internal microservices). When deployed into a **regional subnet** in a multi-AD region, OCI automatically provisions primary and standby load balancer nodes in separate Availability Domains for high availability. In a single-AD region, OCI deploys primary and standby nodes across separate Fault Domains.

## Backend sets, listeners, and health check tuning

Every load balancer separates traffic handling into three linked configuration layers:

1. **Listeners**: listen on a specific port and protocol (for example, HTTPS port 443) and attach SSL certificates, cipher suites, and routing policies.
2. **Backend Sets**: logical groups of backend servers paired with a load balancing algorithm (Weighted Round Robin, Least Connections, or IP Hash for L7; 5-tuple, 3-tuple, or 2-tuple hash for NLB) and a **Health Check Policy**.
3. **Backends**: individual Compute instances (by private IP and port) registered inside a backend set.

Health checks determine whether traffic enters a backend:

- **Protocol options**: HTTP, HTTPS, or TCP (plus UDP on NLB where supported).
- **HTTP health check criteria**: configure `URL Path` (such as `/healthz`), expected `Status Code` (`200`), optional `Response Body Regex`, `Interval` (ms), `Timeout` (ms), and `Retries`.
- **Timeout rule**: always keep health check `Timeout` strictly shorter than `Interval` so overlapping probes do not exhaust backend worker threads.
- **Security rules**: ensure backend NSGs/Security Lists allow traffic from the **load balancer subnet CIDR** (or LB NSG) on both the application port and the health check port. Notice a classic NLB distinction: because an NLB preserves client source IPs, backend NSGs on an NLB backend must allow the **client source CIDR** (such as `0.0.0.0/0` for public traffic) for data traffic, plus the NLB health checker CIDR/subnet for health checks.

:::warning Backend NSGs blocking NLB traffic due to source IP preservation
On an L7 Flexible Load Balancer, backends see connections originating from the Load Balancer's private IP, so allowing the Load Balancer NSG is sufficient. On an NLB with source IP preservation enabled, backends see the **original client IP**, so allowing only the NLB subnet causes client packets to drop at the backend NSG.
:::

:::predict An admin deploys a public Flexible Load Balancer in a regional public subnet and puts web Compute instances in a regional private subnet. Do the web instances need public IPs for the Load Balancer to serve internet clients?
No. Only the public Load Balancer needs a public IP address in the public subnet. The Load Balancer terminates client connections and forwards requests over private IPs to backend instances in the private subnet.
:::

## Accelerating HTTP delivery with Web Application Acceleration (WAA)

**OCI Web Application Acceleration (WAA)** attaches directly to an existing Layer 7 **Flexible Load Balancer** to reduce origin server load and improve response latency through two core features configured in a **WAA Policy**:

1. **HTTP Response Caching**: caches eligible responses directly at the load balancer tier. By default, WAA caches HTTP `200` responses to `GET` and `HEAD` requests up to a default maximum cache object limit (100 MB default total cache capacity, evicting least-accessed entries when full). WAA automatically respects origin headers and does **not** cache responses containing `Set-Cookie`, `Cache-Control: private`, or `Cache-Control: no-cache` (unless configured per caching rule).
2. **HTTP Compression**: applies gzip compression to eligible HTTP response MIME types before transmitting them to clients, lowering egress bandwidth and page load times without changing backend application code.

You create a reusable **WAA Policy** defining caching and compression rules, and then bind it to one or more Load Balancers by creating a **Web Application Acceleration** resource. Note that WAA operates strictly on HTTP/HTTPS listeners of Layer 7 Load Balancers and does not apply to Network Load Balancers or non-HTTP TCP/UDP traffic.

## Provisioning Load Balancers and WAA via OCI CLI

Automate L7 Load Balancer creation with flexible bandwidth shapes, L4 NLB provisioning, and WAA policy creation using `oci lb`, `oci nlb`, and `oci waa`.

```bash
# 1. Create a public L7 Flexible Load Balancer (10 Mbps min to 100 Mbps max)
oci lb load-balancer create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name driver-portal-lb \
  --shape-name flexible \
  --shape-details '{"minimumBandwidthInMbps":10,"maximumBandwidthInMbps":100}' \
  --subnet-ids '["ocid1.subnet.oc1.iad.examplepubsubnet"]' \
  --is-private false

# 2. Create a public L4 Flexible Network Load Balancer
oci nlb network-load-balancer create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name vehicle-telemetry-nlb \
  --subnet-id ocid1.subnet.oc1.iad.examplepubsubnet \
  --is-private false \
  --is-preserve-source-destination false

# 3. Create a WAA Policy enabling caching and gzip compression
oci waa web-app-acceleration-policy create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name portal-waa-policy \
  --response-caching-policy '{"isResponseCachingEnabled":true}' \
  --response-compression-policy '{"gzipCompression":{"isEnabled":true}}'
```

After creating the WAA policy, bind it to the Flexible Load Balancer with `oci waa web-app-acceleration create --load-balancer-id <lb-ocid> --web-app-acceleration-policy-id <policy-ocid>`.

:::exam-lens What 1Z0-1072-26 tests on load balancing and WAA
Choose **Flexible Load Balancer** for L7 HTTP/HTTPS routing, SSL termination, cookie persistence, and **Web Application Acceleration** (caching + gzip compression). Choose **Flexible Network Load Balancer** for L4 TCP/UDP/ICMP, ultra-low latency, and **client source IP preservation**. Remember that NLB backend NSGs must permit the original client CIDRs when source IP preservation is active, and public Load Balancers front backends safely inside private subnets.
:::
