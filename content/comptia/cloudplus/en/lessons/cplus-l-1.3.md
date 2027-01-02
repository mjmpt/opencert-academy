---
id: cplus-l-1.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.3]
lang: en
title: "VPCs, subnets and the path a packet takes through a cloud network"
summary: "Traces a packet from subnet to route table to gateway, compares peering with a transit hub, separates tunnels from private circuits, and picks a load balancer by the layer it reads."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC (AWS)"
    checked: 2027-01-02
    expect:
      - "logically isolated virtual network"
      - "a subnet is a range of ip addresses"
      - "subnet must reside in a single availability zone"
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-overview
    title: "What is Azure Virtual Network (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "virtual network peering"
      - "span all availability zones in a region"
      - "network security groups"
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/VPC_Route_Tables.html
    title: "Route tables for your VPC (AWS)"
    checked: 2027-01-02
    expect:
      - "a route table serves as the traffic controller"
      - "each route specifies a destination"
      - "the main route table"
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/what-is-transit-gateway.html
    title: "What is AWS Transit Gateway (AWS)"
    checked: 2027-01-02
    expect:
      - "network transit hub"
      - "supports an mtu of 8500 bytes"
      - "associated with exactly one route table"
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect (AWS)"
    checked: 2027-01-02
    expect:
      - "standard ethernet fiber-optic cable"
      - "802.1q vlan encapsulation"
      - "border gateway protocol (bgp)"
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, Border Gateway Protocol 4 (IETF)"
    checked: 2027-01-02
    expect:
      - "inter-autonomous system routing protocol"
      - "exchange network reachability information"
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing (AWS)"
    checked: 2027-01-02
    expect:
      - "routes traffic only to the healthy targets"
      - "distributes your incoming traffic across multiple targets"
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront (AWS)"
    checked: 2027-01-02
    expect:
      - "edge locations"
      - "aws backbone network"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Kestrel Ticketing collector unreachable

Kestrel Ticketing moved its checkout API into a private subnet in one Amazon VPC. After a route table edit the API could reach the payment provider but not the on-call reporting collector in a second VPC. An engineer added a peering connection between the two VPCs and traffic still stopped, because no route pointed at the new connection. The change window closed with the collector unreachable, and the team spent the next morning rebuilding its picture of the packet path from the console.

:::

## The virtual network is the isolation boundary

A virtual network is the piece of cloud networking that you define and the provider hosts. Amazon VPC is a logically isolated virtual network you create, and AWS describes it as resembling the network you would operate in your own datacenter, with one difference: the provider runs the scalable infrastructure underneath. Azure Virtual Network is the equivalent building block, and it lets Azure resources talk to each other, to the internet, and to on-premises networks.

Inside that boundary you choose address ranges, subnets, gateways, and routes. AWS creates a default VPC in each region so that accounts can launch instances immediately, and most teams add their own networks on top. The isolation boundary has a practical meaning for design. Two networks you intend to connect later should not use the same address ranges, because a router cannot send the same prefix to two different places. Overlapping ranges are a common reason a peering or a tunnel appears connected but carries no traffic.

## Subnets, route tables and the local route

A subnet is an address range inside the virtual network. On AWS, one subnet lives in one availability zone, so zone spread means several subnets. Azure subnets and virtual networks span all availability zones in a region, which is why an Azure subnet does not need to be repeated per zone.

Routes decide where traffic from a subnet or gateway goes. AWS describes a route table as the traffic controller for the VPC and creates a main route table when the VPC is created. Each route names a destination, a CIDR block or a prefix list, plus a target: an internet gateway, NAT gateway, peering connection, or VPN. Matching is by destination address, and the longest matching prefix wins, which is why a specific route beats a broad one.

```oca-lab
{
  "id": "cloudplus-l13-subnet-math",
  "type": "subnet",
  "title": "Divide a VPC range into equal subnets",
  "prompt": "A cloud network has 10.0.0.0/16. Divide it into /20 subnets. Calculate the subnet count and the total IPv4 addresses in each block. This arithmetic does not subtract provider-reserved addresses.",
  "trademark": "Generic IPv4 CIDR exercise based on AWS VPC documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "cidr": "10.0.0.0/16",
  "questions": [
    {
      "label": "Number of /20 blocks",
      "answer": "16",
      "explain": "The prefix grows by four bits, so 2^(20-16) equals 16 equal blocks."
    },
    {
      "label": "Total IPv4 addresses in each /20",
      "answer": "4096",
      "explain": "A /20 leaves 12 host bits. 2^12 equals 4,096 total addresses before provider-specific reservations."
    }
  ]
}
```

This lab calculates address-space geometry, not an allocation promise. AWS reserves addresses in each IPv4 subnet, and other providers have their own rules. A usable-host count must name the provider and subnet type. The route table also needs a destination and target for traffic to leave the local prefix; CIDR arithmetic alone does not create connectivity.

```text
Destination        Target
10.0.0.0/16        local
0.0.0.0/0          igw-0a1b2c3d4e5f6a7b
10.20.0.0/16       pcx-0b2c3d4e5f6a7b8c
192.168.0.0/16     vgw-0c3d4e5f6a7b8c9d
```

The first line is the route the platform adds for the network itself, so subnets reach each other. The second sends everything else to the internet gateway. The third sends one partner network through a peering connection, and the fourth sends the office range through a VPN gateway. Delete the third line and the partner network becomes unreachable even though the peering connection still exists.

Azure applies the same logic with different defaults. Azure sends traffic between subnets, peered networks, on-premises ranges, and the internet by default, and you override those defaults with route tables or with BGP routes learned from a VPN gateway or an ExpressRoute connection.

## Peering pairs compared with a transit hub

Peering joins two virtual networks so resources in each can reach the other. Azure peering works between networks in the same region or in different regions. AWS peering routes traffic between the resources in two VPCs. Each pair needs its own connection, so ten networks that must talk to each other need forty-five connections if you mesh them all.

A transit gateway replaces the mesh with a hub. AWS calls it a transit hub for joining virtual private clouds and on-premises networks, and it attaches to VPCs, VPN connections, a Direct Connect gateway, peering connections to other transit gateways, and network appliances. Two details matter. Every attachment belongs to one route table, and a route table can hold many attachments. A transit gateway supports an MTU of 8500 bytes for packets between VPC, Direct Connect, Transit Gateway Connect, and peering attachments. Traffic over VPN connections can have an MTU of 1500 bytes. A workload that sends larger IP packets through a VPN can encounter fragmentation or drops, depending on packet handling and path settings, even though the same packet size is within the transit gateway limit on supported non-VPN attachments.

| Option | Connects | Address plan | When it fits |
|---|---|---|---|
| VPC peering | Two networks per connection | Ranges must not overlap | A small number of networks, low latency, no hub |
| Transit gateway | Many VPCs, VPNs, dedicated circuits | Ranges must not overlap, hub routes them | Several networks or regions, central inspection |
| Site-to-site VPN | One network to one remote site over the internet | Any plan the tunnel advertises | Fast to set up, encrypted, internet dependent |
| Dedicated connection | One site to one provider region over private fiber | Any plan, exchanged by BGP | Steady high volume, predictable latency |

Route propagation differs by attachment type. A VPN connection propagates routes to the transit gateway and onward to the on-premises router through BGP. With a VPC attachment you add static routes that point at the hub, and a peering attachment needs its own static entry in the hub table.

## Tunnels, private circuits and the routing protocol between them

A site-to-site VPN builds an encrypted tunnel over the internet between the on-premises VPN device and a gateway in the virtual network. Azure also offers point-to-site VPN, which connects a single computer to the network and is useful for developers. VPN is quick to deploy and rides the public internet, so its quality follows the internet path.

A dedicated connection avoids that path. AWS Direct Connect runs a fiber-optic link from the customer network to a provider location, and the traffic bypasses internet service providers on the way. Azure ExpressRoute does the same job through a partner, and Microsoft states plainly that traffic does not go over the internet.

Both dedicated services use the same routing protocol. BGP, defined in RFC 4271 as an inter-autonomous system routing protocol, is how systems exchange network reachability information and the list of autonomous systems a prefix traverses. In practice, the cloud side advertises your VPC ranges to the on-premises router over BGP, and the router advertises the site ranges back. Direct Connect requires 802.1q VLAN encapsulation across the whole connection and a device that supports BGP with MD5 authentication, plus single-mode fiber at the right transceiver for the port speed. Azure propagates BGP routes from a VPN gateway or an ExpressRoute circuit into the virtual network, and you fall back to static routes where no dynamic protocol is running.

The design question is whether traffic must stay off the public internet, and whether the volume justifies a circuit with a lead time. A branch office fits a tunnel; a datacenter with a steady analytical load fits a private circuit.

## Choosing the load balancer layer and putting a CDN in front

A load balancer distributes incoming traffic across targets such as instances, containers, and addresses, in one or more availability zones. AWS states that Elastic Load Balancing watches target health and sends requests only to healthy ones, and that it scales its own capacity as incoming traffic changes.

The layer decides the choice. A layer 7 application load balancer reads HTTP and HTTPS and can route by host or path, terminate TLS, and rewrite requests. A layer 4 network load balancer forwards TCP and UDP connections without reading the payload, which is what keeps latency low and lets the backend see the client address. Azure's layer 7 entry point is Application Gateway. Choose layer 7 when the routing decision depends on the request, and layer 4 when it depends on the connection: source address preservation, arbitrary IP protocols, or very high connection rates. AWS offers application, network, and gateway load balancer types, and notes that classic load balancers are the previous generation.

A content delivery network sits in front of the origin. Amazon CloudFront serves content from a global set of points of presence that AWS calls edge locations, routing each request to the edge that gives the lowest latency and pulling from the origin when the edge has no copy. The origin server keeps the definitive version, and cache lifetime is set by headers on the object, so a long TTL is a change decision as much as a performance one.

## Firewalls, VLAN tags and software-defined control

Filtering happens at two levels. Azure network security groups hold rules that allow or deny traffic by source and destination address, port, and protocol, and they can be attached to subnets or to network interfaces. AWS splits the work between security groups attached to resources and network ACLs attached to subnets. A network virtual appliance is the other option: Azure describes a VM that carries out a network function, a firewall being the usual example. Whichever tool you use, the rule set is evaluated after the route, so an allowed route with a denied port still fails.

VLANs solve a different problem: they keep broadcast domains apart on shared links. The 802.1Q tag is the mechanism, and it is also a requirement on dedicated circuits, where every intermediate device must carry the tag. In a cloud network you meet them mainly on the hybrid path and in virtual switches you run yourself.

Software-defined networking is the reason a VPC exists at all: the control plane holds policy and the provider's fabric enforces it, so a route table or a security rule takes effect on hosts you never touch. That is also why you debug the control plane rather than the host, where a missing route, a wrong port, or an attachment in the wrong table is the usual cause of a network that "used to work".

:::exam-lens Follow the route, then the filter, then the peer

Objective 1.3 is about naming the component that decides each hop. The rule to apply: check the route table entry first, then the filter that governs the port, then the peering or hub attachment that carries the prefix. The common wrong turn is assuming that creating a peering connection or an attachment installs routes; both usually need an entry on each side. The other wrong turn is picking a load balancer by brand: a layer 4 passthrough balancer is the answer when the client source address must survive, and a layer 7 proxy is the answer when routing depends on the request.

:::
