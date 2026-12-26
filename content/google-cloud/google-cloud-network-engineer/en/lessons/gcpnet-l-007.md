---
id: gcpnet-l-007
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.3
lang: en
title: Plan hybrid DNS, service ranges, and packet behavior
summary: Design hybrid name resolution and private service access alongside nonoverlapping routes, compatible MTUs,
  and explicit encryption controls.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/dns/docs/best-practices
  title: Best practices for Cloud DNS
  checked: '2026-12-13'
  expect:
  - We recommend using a hybrid approach with two authoritative DNS systems
  - How to set up forwarding between environments using private zones and DNS forwarding
- url: https://docs.cloud.google.com/vpc/docs/configure-private-services-access
  title: Configure private services access
  checked: '2026-12-13'
  expect:
  - Create an allocated range
  - The private connection uses VPC Network Peering
  - Check the service producer documentation to see if they have any requirements
- url: https://docs.cloud.google.com/network-connectivity/docs/vpn/concepts/mtu-considerations
  title: MTU considerations for Cloud VPN
  checked: '2026-12-13'
  expect:
  - Cloud VPN differentiates between the Cloud VPN gateway MTU and the Cloud VPN payload MTU
  - Cloud VPN uses MSS clamping
- url: https://docs.cloud.google.com/network-connectivity/docs/interconnect/support/faq
  title: Cloud Interconnect FAQ
  checked: '2026-12-13'
  expect:
  - If you need encryption at the IP layer, the recommended solution is to deploy HA VPN over Cloud Interconnect
  - MACsec for Cloud Interconnect
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A manufacturer connects its headquarters to a Google Cloud analytics VPC over redundant Interconnect attachments. Two acquired companies still host authoritative DNS on premises. Several projects also consume managed database services through private services access. A new application can resolve its cloud database name but cannot resolve a partner service, and large transfers stall over a VPN backup path. The design review must cover name resolution, allocated prefixes, MTU behavior, and what the organization means by encryption in transit.
:::

## What you need to know

### Design DNS authority and forwarding

Hybrid DNS is a routing design as well as a naming design. Google recommends a two-authority approach for many hybrid environments: Cloud DNS is authoritative for private Google Cloud zones, while existing DNS servers remain authoritative for on-premises names. Each side forwards only the namespaces it does not own. This avoids copying every record into both environments and makes it clear which team changes a record.

A Cloud DNS forwarding zone sends matching queries to forwarding targets. The target must be reachable from the VPC network authorized to use that zone. A target can be an on-premises DNS server reachable over Cloud VPN or Cloud Interconnect, or an internal server in the VPC, depending on target type and forwarding method. Route reachability alone is not enough: firewall rules must permit DNS over both UDP and TCP port 53, and the DNS server must accept queries from the source range used by Cloud DNS forwarding. Check the target behavior and logs from the server side when queries time out.

The reverse direction needs its own path. On-premises resolvers can conditionally forward a Google Cloud namespace to the VPC's inbound DNS forwarding addresses. Configure the private zone to authorize the correct VPC, then ensure the on-premises network can route to those addresses and firewall rules permit DNS. A forwarding zone and an inbound forwarding path are separate controls. Creating one does not automatically make resolution work in the other direction.

DNS peering is for querying records in a producer VPC's Cloud DNS namespace from a consumer VPC. It does not create IP connectivity between the VPCs. VPC Network Peering and DNS peering solve different problems and may both be needed. DNS peering also follows the producer's namespace and does not expose every private zone in every connected VPC. Document the consumer and producer roles, the namespaces, and the zone's authorized networks, especially with Shared VPC where zones are managed in the host project.

### Reserve ranges for private services access

Private services access establishes a private connection between a consumer VPC and a service producer network. The consumer reserves an allocated range for the producer, then creates the private connection. The connection uses VPC Network Peering, which is why the allocated range must not overlap subnet ranges already used by the consumer, connected VPCs, or future networks expected to exchange routes.

Do not treat the allocation as a normal subnet for VM placement. It is reserved for the service producer to create service-side subnets. Check the provider's sizing requirements. Google documentation gives a single `/24` as a minimum for Google services and recommends a `/16`; actual demand depends on services and growth. Track the allocation owner and expected consumers. A too-small allocation can later block service provisioning. Expanding it requires a contiguous larger range that includes the old allocation, or a separately allocated range attached to the existing connection.

Peering is not transitive. A private service reachable from the consumer VPC is not automatically reachable through that VPC to an on-premises network, another peered VPC, or every NCC spoke. To make service prefixes reachable from a data center, verify that the connection terminates in the same VPC as the private connection and that the relevant prefixes are advertised. Then test the return path. Avoid assuming that a working VM-to-service connection proves hybrid clients have reachability.

### Align MTU and encryption with the path

The smallest effective MTU on an end-to-end path determines the largest packet that can traverse without fragmentation or loss. Google Cloud VPC networks default to 1,460 bytes, while custom VPC MTUs can be larger. A path through VPN, routers, appliances, and another cloud may have a lower payload limit due to encapsulation. Cloud VPN distinguishes its gateway MTU from payload MTU. For a standard Cloud VPN gateway the documented gateway MTU is 1,460 bytes; HA VPN over Cloud Interconnect has a different gateway MTU. Payload MTU also depends on cipher, IP version, and NAT traversal.

TCP MSS clamping helps Cloud VPN TCP traffic fit its payload MTU. It does not solve every protocol's packet-size problem. For other IP traffic, path MTU discovery depends on ICMP Fragmentation Needed or ICMPv6 Packet Too Big messages reaching the sender. If firewall rules drop these messages, large packets can black-hole even while small pings and handshakes succeed. When only bulk transfers fail, test progressively larger packets with the do-not-fragment behavior appropriate to the operating system, check ICMP handling, and compare packet captures and tunnel metrics on both ends.

Encryption requirements must be explicit. Cloud VPN carries IPsec-encrypted traffic between networks. Cloud Interconnect provides private connectivity, but that alone does not mean all inter-domain traffic is encrypted. MACsec can encrypt the link between customer and Google edge routers where supported. For encryption at the IP layer over Interconnect, Google recommends HA VPN over Cloud Interconnect. MACsec's link scope does not encrypt traffic within Google's network, so regulated designs might require layered IPsec or application TLS as well. Choose according to the security boundary and compliance requirement, not merely the word “private” in the service name.

### Compare the design choices

| Requirement | Design control | What it does not provide by itself |
|---|---|---|
| Resolve cloud names on premises | Private Cloud DNS zone plus inbound forwarding and routes | Automatic reachability to the resolved address |
| Resolve data-center names in a VPC | Forwarding zone, reachable targets, DNS firewall rules | On-premises conditional forwarding back to Google Cloud |
| Reach a managed service privately | Allocated range and private services connection | Transitive routing to every connected network |
| Avoid stalls on large transfers | End-to-end MTU plan, MSS handling, ICMP path-MTU messages | A fix for every non-TCP protocol |
| Encrypt traffic | IPsec, supported MACsec scope, or application TLS | Encryption merely from using private interconnect |

## How it works in practice

The manufacturer keeps `corp.example` authoritative in its data centers and creates Cloud DNS private zones for `gcp.example`. On-premises resolvers conditionally forward `gcp.example` to inbound forwarding addresses in the connected VPC. Cloud DNS forwards `corp.example` queries to two on-premises resolvers across the private links. The network team validates routes and UDP/TCP 53 firewall rules in both directions. It tests positive answers and negative answers for names that should not be visible, from a VM and from a data-center client.

For managed databases, the team inventories all existing and planned VPC, subnet, peered, and NCC spoke ranges before allocating a producer range. It uses a provider-supported size with growth headroom and records the range in the central IPAM system. The service connection is attached to the same VPC that terminates the hybrid links. Network engineers verify producer-prefix advertisement, return routes, and non-transitivity before approving data-center clients. If another project needs access, they review its supported connection model instead of assuming VPC peering propagates the private connection.

The VPN backup path has an unexplained throughput drop. Engineers compare the VPC, instance NIC, peer gateway, tunnel payload, and downstream appliance MTUs. They confirm ICMP errors are allowed to the sending workload and test large UDP and TCP flows separately. The security team identifies that its policy requires IP-layer encryption across the provider edge, not just private transport. The selected backup design therefore uses HA VPN over Interconnect, with tunnel and attachment redundancy reviewed independently. Application TLS remains enabled for sensitive database sessions.

A change record includes the authoritative DNS owner, forwarding direction, VPC attachment, allocated service ranges, advertised prefixes, MTU values, encryption layer, and validation tests. This makes later multicloud expansion reviewable. When a new network is attached, IPAM overlap and DNS ownership are checked before route exchange is enabled.

```oca-lab
{
  "id": "dns-forwarding-evidence",
  "type": "branch",
  "title": "Trace the database name query",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "Cloud resolves the database name, but a client query times out. The forwarding target route exists and the DNS server log has no query.",
      "choices": [
        {
          "label": "Change the database IAM grant because the hostname is already present in DNS.",
          "verdict": "avoid",
          "outcome": "The DNS listener still receives no request.",
          "explain": "IAM cannot explain a DNS query absent from the DNS server log."
        },
        {
          "label": "Trace the forwarded DNS query to the target listener and check its return path.",
          "verdict": "best",
          "outcome": "The operator can identify where the DNS query stops.",
          "explain": "No server log entry means the query may not reach the listener. Validate forwarding and DNS transport before the database layer.",
          "next": "confirm"
        }
      ]
    },
    "confirm": {
      "prompt": "The server log now records the query and returns the expected address, but the database connection still times out. What is the next layer to validate?",
      "choices": [
        {
          "label": "Change the database IAM grant even though the remaining symptom is a network timeout.",
          "verdict": "avoid",
          "outcome": "The database path remains unverified after the permission change.",
          "explain": "An IAM change cannot repair a transport timeout after DNS has returned the expected address."
        },
        {
          "label": "Check database listener reachability and return routing from the cloud client after confirming the DNS response.",
          "verdict": "best",
          "outcome": "The team can test transport to the resolved database address.",
          "explain": "The query now reaches DNS and returns the address, so the remaining timeout belongs to the application path."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google."
}
```

:::warning Common pitfalls
- **Treating DNS peering as VPC connectivity.** It shares name resolution for a namespace, not packet routes.
- **Assuming private services access is transitive.** Verify attachment and route advertisement for every hybrid path.
- **Allocating a service range from unused space without an overlap check.** Include future subnets and connected networks in IPAM review.
- **Testing only short packets.** Larger packets can expose a path MTU problem that small probes miss.
- **Assuming Interconnect encrypts all traffic.** Select MACsec, HA VPN over Interconnect, or application TLS according to the required boundary.
- **Configuring forwarding in only one direction.** Test queries initiated from both cloud and on-premises clients.
:::

:::predict Cloud clients resolve the data center database name, but queries time out. The forwarding target is reachable by route and the server log shows no query. What should the next check cover?
Check the forwarding zone association and authorized VPC, the effective forwarding source and server allowlist, and firewall permission for both UDP and TCP port 53. Route reachability alone does not prove DNS queries reach the listener. Keep name resolution distinct from later database routing and authorization checks.
:::

:::exam-lens Exam focus
- Choose Cloud DNS forwarding, inbound forwarding, and peering based on the authoritative namespace and query direction.
- Reserve nonoverlapping producer ranges and account for private services access peering limitations.
- Diagnose path MTU problems using encapsulation, ICMP behavior, and payload size.
- Distinguish private connectivity from link-level, IP-layer, and application-layer encryption.
:::

## Summary

- Hybrid name resolution requires explicit authority, forwarding direction, routes, firewall rules, and authorized networks.
- Private services access consumes a reserved range and uses nontransitive VPC Network Peering.
- MTU and encapsulation choices can impair large flows even when basic connectivity succeeds.
- Cloud VPN encrypts with IPsec; Interconnect encryption requires an explicit control matched to the security boundary.
