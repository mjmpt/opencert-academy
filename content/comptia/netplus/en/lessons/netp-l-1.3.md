---
id: netp-l-1.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: en
title: "Cloud concepts: models, services and virtual networking"
summary: "Deployment and service models, virtualized network functions and the virtual network building blocks of a cloud provider."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/cloud_computing
    title: "Cloud computing (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["cloud"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lift-and-shift migration exposes public subnet misconfigurations
A retailer wants to launch a seasonal web shop in six weeks. Buying servers, racking them and waiting for a circuit would take twelve. The architect proposes to host the shop in a public cloud, keep the customer database on-premises for now and connect both sides privately. The network technician must understand the vocabulary of that design: which model is it, who runs which layer, and what a virtual network looks like inside the provider.
:::

## Compare IaaS, PaaS, SaaS, and cloud deployment models

### The NIST definition

NIST describes cloud computing as a model for on-demand network access to a shared pool of configurable resources that can be provisioned with minimal management effort. The classic characteristics are on-demand self-service, broad network access, resource pooling, rapid elasticity and measured service.

### Deployment models

| Model | Who uses it | Network implication |
|---|---|---|
| Public | Many tenants share a provider's infrastructure | Reached over the Internet or private links |
| Private | One organization, on-premises or hosted | You own the network design |
| Hybrid | Private plus public, connected | Needs a secure link and consistent addressing |
| Community | Organizations with shared requirements | Shared governance |
| Multi-cloud | Several providers | Needs a connectivity and security plan per provider |

### Service models

| Model | You manage | Provider manages | Example |
|---|---|---|---|
| IaaS | OS, middleware, apps, network rules | Hardware, virtualization, data center | Virtual machines, virtual networks |
| PaaS | Application and data | Runtime, OS, hardware | Managed database, app platform |
| SaaS | Configuration and users | Everything else | Hosted email, CRM |
| DaaS | Desktop images and policy | Hosting of virtual desktops | Cloud-hosted desktops |

The **shared responsibility model** says the provider secures the cloud itself and the customer secures what they put in it. A customer firewall rule that exposes a database is the customer's fault.

### Characteristics the exam names

- **Elasticity** adds and removes resources automatically as demand changes. **Scalability** is the ability to grow, by scaling up (bigger machine) or out (more machines).
- **Multitenancy** lets several customers share the same infrastructure with logical isolation.
- **Resource pooling** and **metered usage** let the provider bill by consumption.

### Virtualized network functions

**Network Functions Virtualization (NFV)** runs functions such as routers, firewalls and load balancers as software on standard servers instead of dedicated appliances. **Software-defined networking (SDN)** separates the control plane (decisions) from the data plane (forwarding) and manages them through a central controller and APIs.

### Virtual network building blocks

Cloud providers use similar objects under different names:

| Concept | Meaning |
|---|---|
| Virtual private cloud / virtual network (VPC, VNet) | A private, isolated address space you define, such as `10.20.0.0/16` |
| Subnet | A slice of the VPC placed in an availability zone |
| Route table | Rules that send traffic to local, Internet, NAT or VPN targets |
| Internet gateway | Gives public subnets a path to and from the Internet |
| NAT gateway | Lets private instances start outbound connections without being reachable from outside |
| Security group | Stateful allow rules on a virtual NIC or instance |
| Network ACL | Stateless allow and deny rules on a subnet |
| Virtual NIC and elastic or public IP | Attach instances to subnets and give them public addresses |

Address planning uses RFC 1918 private space (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`). Overlap with the on-premises ranges makes hybrid routing impossible, so plan unique blocks first. Inside the data center, overlay technologies such as VXLAN (RFC 7348) carry Layer 2 segments across a Layer 3 network and allow many more segments than the 4094 VLANs of 802.1Q.

## Design VPC subnets, security groups, and routing tables

For the web shop the architect designs this:

```
On-premises 192.168.0.0/16                Cloud VPC 10.20.0.0/16
  DB server 192.168.5.20   <== VPN ==>     public subnet  10.20.1.0/24 (load balancer)
                                           private subnet 10.20.2.0/24 (web servers)
                                           NAT gateway for patches
```

1. Create the VPC `10.20.0.0/16`. It does not overlap with `192.168.0.0/16`.
2. Create a public subnet (route table has `0.0.0.0/0` to the internet gateway) and a private subnet (route `0.0.0.0/0` to the NAT gateway).
3. Place the load balancer in the public subnet and the web servers in the private one.
4. Add security group rules: the load balancer allows TCP 443 from anywhere, the web servers allow TCP 8080 only from the load balancer group, and the on-premises database allows TCP 5432 only from the web subnet through the VPN.
5. Verify from a web server:

```
$ ip -br addr
eth0   UP   10.20.2.15/24
$ ip route
default via 10.20.2.1 dev eth0
10.20.0.0/16 dev eth0 proto kernel scope link src 10.20.2.15
$ nc -zv 192.168.5.20 5432
Connection to 192.168.5.20 5432 port [tcp/postgresql] succeeded!
```

A public subnet differs from a private subnet only by its route to the Internet gateway, not by its name. If the web servers could not reach the database, you would check in order: VPN tunnel state, route table entry for `192.168.0.0/16`, security group, then the on-premises firewall.

### Cloud models compared in a scenario

| If the requirement is | Choose |
|---|---|
| Control of OS and network rules, lift-and-shift of servers | IaaS |
| Developers want a runtime without managing servers | PaaS |
| Users need email with no infrastructure work | SaaS |
| Data must stay on-premises but burst capacity is wanted | Hybrid |

Treat cloud virtual networks like production data centers: tag every subnet and route table with its owner, separate public ingress tiers from private database tiers, and restrict SSH/RDP to bastion hosts or private tunnels.

:::predict In a cloud VPC, what distinguishes a stateful security group from a stateless network ACL?
A security group tracks connection state and automatically allows return traffic, whereas a stateless NACL evaluates both inbound and outbound rules explicitly.
:::

:::warning Avoid assuming default cloud subnets block inbound management ports
- **Overlapping address spaces.** Two sites using `10.0.0.0/16` cannot be routed to each other without NAT.
- **Assuming the provider secures everything.** Misconfigured security groups and open storage are customer responsibilities.
- **Believing a private subnet is private by name.** Only the route table decides.
- **Mixing up stateful and stateless filters.** Security groups track connections; network ACLs do not and need return rules.
- **Using scale up when scale out is needed.** A bigger VM does not give high availability.
- **Ignoring egress cost and latency.** Data leaving the provider is usually billed, and distance adds delay.
:::

:::exam-lens Align cloud service models with shared security responsibility
- Identify the deployment model and the service model from a description.
- Know what NFV and SDN change compared with dedicated appliances.
- Name cloud network building blocks (VPC, subnet, gateway, security group, ACL) and what each does.
- Explain elasticity, scalability and multitenancy in your own words.
- Apply the shared responsibility idea to a misconfiguration.

Key takeaways:

- Public, private, hybrid and community describe where the cloud runs, IaaS, PaaS and SaaS describe how much you manage.
- The customer always remains responsible for configuring access to their own resources.
- NFV virtualizes appliances, and SDN separates control from forwarding.
- A VPC is an isolated address space with subnets, route tables, gateways and filters.
- Unique, non-overlapping address planning is the first step in any hybrid design.
:::
