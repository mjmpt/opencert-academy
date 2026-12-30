---
id: ocif-l-2.2b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-2.2]
lang: en
title: "Connectivity, load balancing, security lists, NSGs, and DNS"
summary: "Compare Site-to-Site VPN and FastConnect, OCI Load Balancer and Network Load Balancer, Security Lists and Network Security Groups, and OCI DNS."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Balance/Concepts/balanceoverview.htm
    title: "Overview of Load Balancer (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Load Balancer"]
  - url: https://docs.oracle.com/iaas/Content/NetworkLoadBalancer/home.htm
    title: "Network Load Balancer (Oracle)"
    checked: 2026-12-30
    expect: ["Network Load Balancer"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/securitylists.htm
    title: "Security Lists (Oracle)"
    checked: 2026-12-30
    expect: ["Security Lists"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/networksecuritygroups.htm
    title: "Network Security Groups (Oracle)"
    checked: 2026-12-30
    expect: ["Network Security Groups"]
  - url: https://docs.oracle.com/iaas/Content/DNS/Concepts/dnszonemanagement.htm
    title: "Overview of DNS (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of DNS"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Hybrid network cutover plan
A logistics company is connecting its main datacenter to an OCI VCN and placing a high-volume REST API behind OCI load balancing. Network engineers must pick between a quick encrypted internet tunnel and dedicated private fiber, decide whether Layer 4 or Layer 7 load balancing fits SSL termination, and isolate database ports from web servers residing in the same regional subnet.
:::

## Hybrid connectivity: Site-to-Site VPN versus FastConnect

When connecting an on-premises datacenter to a VCN through a **Dynamic Routing Gateway (DRG)**, OCI offers two connectivity options:

1. **OCI Site-to-Site VPN**: Establishes an encrypted **IPsec VPN tunnel** between your on-premises Customer-Premises Equipment (CPE) and the OCI DRG over the **public internet**. Site-to-Site VPN is free of Oracle hourly port charges, deploys in minutes, and works well for moderate traffic, dev/test environments, or as a backup link. Because traffic crosses the public internet, bandwidth and latency vary with internet conditions.
2. **OCI FastConnect**: Provides a **dedicated, private physical network connection** between your on-premises network (directly, through a colocation exchange, or via a telecom carrier partner) and OCI. FastConnect bypasses the public internet, offering predictable low latency and high dedicated bandwidth options (such as 1 Gbps, 10 Gbps, or 100 Gbps ports).

| Hybrid connectivity feature | OCI Site-to-Site VPN | OCI FastConnect |
|---|---|---|---|
| **Underlying transport** | Public internet (encrypted IPsec) | Dedicated private fiber or partner circuit |
| **Bandwidth and latency** | Variable (subject to internet paths) | Consistent, high bandwidth, predictable low latency |
| **Encryption by default** | Yes (IPsec) | Private Layer 2/3 link (optional MACsec or IPsec over FastConnect) |
| **Setup speed and cost** | Fast setup; no Oracle port fee | Carrier/cross-connect provisioning; fixed port-hour pricing |
| **Common role** | Quick migration, small traffic, backup failover | Production ERP, bulk data transfer, strict SLA links |

## Load Balancer versus Network Load Balancer

OCI provides two managed load balancing services to distribute traffic across healthy backend instances inside your VCN and perform automated health checks:

- **OCI Load Balancer (Layer 7 / HTTP, HTTPS, and TCP)**: Operates as a reverse proxy at the application layer (Layer 7) and TCP layer. Supports **SSL/TLS termination**, path-based and host-based HTTP routing, cookie-based session persistence, and flexible bandwidth shapes (for example, 10 Mbps minimum up to 8,000 Mbps maximum). Ideal for web applications and REST APIs needing HTTPS offloading or URI routing.
- **OCI Network Load Balancer (Layer 4 / TCP, UDP, and ICMP)**: A pass-through load balancer operating at Layer 4 with ultra-low latency and high throughput. It **preserves the original client source IP address** when forwarding packets to backends, handles UDP/TCP/ICMP traffic, scales transparently without fixed bandwidth caps, and incurs **no hourly or data processing charges** from OCI. Ideal for latency-sensitive gaming, VoIP, DNS, MQTT, or backend appliances that terminate TLS themselves and need the real client IP.

:::exam-lens Choosing the right OCI load balancer
Look for three triggers on `ocif-2.2`:
- Needs **HTTPS/TLS termination** or **URL path routing** (`/api` vs `/static`) -> **OCI Load Balancer**.
- Needs **UDP traffic**, **pass-through source IP preservation**, or ultra-low Layer 4 latency -> **OCI Network Load Balancer**.
- Also note **placement**: both services can be **public** (assigned a public IP in a public subnet) or **private** (internal IP in a private subnet for east-west tier traffic).
:::

## VCN firewalls: Security Lists versus Network Security Groups (NSGs)

Once traffic enters a VCN, OCI evaluates virtual firewall rules at the VNIC level using **Security Lists** and **Network Security Groups (NSGs)**. Both filter ingress and egress traffic and support **stateful** (default, automatically allowing return traffic) and **stateless** rules, yet they differ sharply in **how they attach**:

- **Security List**: Attached to a **subnet**. Every VNIC inside that subnet inherits all rules in the attached Security Lists. This makes Security Lists simple for subnet-wide baselines (such as allowing common monitoring ports across an entire tier), though it prevents separating two servers inside the same subnet that need different firewall ports.
- **Network Security Group (NSG)**: Attached directly to **individual VNICs** (of Compute instances, Load Balancers, DB systems, or mount targets). An NSG also lets you specify **another NSG as the source or destination** in a rule rather than hardcoding CIDR blocks.

Because you can group a Load Balancer VNIC in `web-lb-nsg` and application VMs in `app-tier-nsg` inside the **same regional subnet**, Oracle recommends **Network Security Groups** for modern architectures:

| Firewall feature | Security List | Network Security Group (NSG) |
|---|---|---|
| **Attachment target** | Subnet (applies to every VNIC in the subnet) | Individual VNICs |
| **Source/destination reference** | CIDR block or Service CIDR | CIDR block, Service CIDR, or another **NSG** |
| **Granular per-host isolation inside one subnet** | No (all subnet VNICs share rules) | Yes (VNICs join distinct NSGs) |
| **Combined evaluation** | Union (if both Security List and NSG attach to a VNIC, traffic allowed by either is permitted) | Union with Security Lists |

:::warning Watch the union rule when combining Security Lists and NSGs
When a subnet uses a Security List AND a VM inside that subnet also belongs to an NSG, OCI applies the **union** of both rule sets (an explicit allow in *either* the Security List *or* the NSG permits the packet). To enforce strict zero-trust isolation with NSGs, remove broad allow rules from the subnet's Default Security List rather than leaving `0.0.0.0/0` SSH or wide internal rules behind.
:::

## OCI DNS and Traffic Management

**OCI Domain Name System (DNS)** delivers two complementary capabilities:

1. **Public DNS**: Global Anycast authoritative DNS hosting public zones (`example.com`) with fast propagation, DNSSEC support, and integration with **Traffic Management Steering Policies** (failover, geolocation, load balancing, and ASN steering across regions or clouds). When a primary region's Load Balancer health check fails, a Failover Steering Policy updates DNS responses automatically to point clients toward the healthy standby region.
2. **Private DNS (VCN DNS)**: Resolves internal hostnames inside a VCN and across peered VCNs or hybrid FastConnect/VPN links using private DNS zones, listeners, and forwarders without exposing internal host records to the public internet.

## Putting the logistics cutover design together

Applying these components to the logistics company's migration plan yields a clean, layered VCN architecture:

- **Hybrid link**: Provision **OCI FastConnect** over a colocation partner for deterministic ERP traffic, and pair it with an **OCI Site-to-Site VPN** over the internet as a low-cost backup path through the same **DRG**.
- **Public ingress**: Place a public **OCI Load Balancer** in a public subnet to terminate TLS for the REST API and route `/v1/orders` and `/v1/tracking` paths to backend app nodes.
- **Granular host isolation**: Keep backend application VMs and database endpoints in a private regional subnet, attach dedicated **Network Security Groups** (`api-nsg`, `db-nsg`) to each VNIC instead of opening subnet-wide Security List ports, and resolve internal database names via **OCI Private DNS**.

:::predict Two Compute VMs sit in the same private regional subnet (`10.10.2.0/24`). `VM-App` should accept TCP 8080 only from the Load Balancer, while `VM-Admin` should accept SSH only from the OCI Bastion service. How do you enforce different firewall rules on two VMs in the same subnet?
Attach **Network Security Groups (NSGs)** directly to each VNIC rather than relying on the subnet's Security List. Place `VM-App` in `app-nsg` (allowing TCP 8080 from `lb-nsg`) and `VM-Admin` in `admin-nsg` (allowing TCP 22 from Bastion), while keeping the subnet's Security List minimal.
:::

Combining FastConnect or Site-to-Site VPN for private hybrid transit, the right Layer 4 or Layer 7 load balancer, VNIC-scoped NSGs, and public/private DNS completes a secure OCI network design.
