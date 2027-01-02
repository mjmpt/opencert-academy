---
id: cplus-l-6.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-6.2]
lang: en
title: "DHCP, DNS, NTP, NAT, routes and VLANs: diagnosing connectivity"
summary: "Walks a connectivity fault from address and gateway outward through DHCP, DNS, NTP, NAT, routing, HTTP status codes and VLAN tags, and shows which symptom identifies each layer."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2027-01-02
    expect:
      - "client broadcasts a dhcpdiscover message"
      - "finite lease"
  - url: https://www.rfc-editor.org/rfc/rfc1034
    title: "RFC 1034, Domain Names: Concepts and Facilities (IETF)"
    checked: 2027-01-02
    expect:
      - "resolvers are programs"
      - "how long a rr can be cached"
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2027-01-02
    expect:
      - "synchronize computer clocks"
      - "primary servers are assigned stratum one"
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2027-01-02
    expect:
      - "network address port translation"
      - "transparent to end users"
  - url: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status
    title: "HTTP response status codes (MDN)"
    checked: 2027-01-02
    expect:
      - "429 too many requests"
      - "503 service unavailable"
      - "504 gateway timeout"
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2027-01-02
    expect:
      - "prefix"
      - "classless inter-domain routing"
  - url: https://www.rfc-editor.org/rfc/rfc1878
    title: "RFC 1878, Variable Length Subnet Table for IPv4 (IETF)"
    checked: 2027-01-02
    expect:
      - "variable length subnets from 1 to 32"
      - "number of available network and host addresses"
  - url: https://www.rfc-editor.org/rfc/rfc4762
    title: "RFC 4762, Virtual Private LAN Service (IETF)"
    checked: 2027-01-02
    expect:
      - "802.1q vlan identifier"
      - "ethernet vlan pw"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Bramblewood Robotics aisle seven

Bramblewood Robotics runs 300 handheld scanners in a distribution center that talks to a cloud order service. After a switch firmware upgrade on Friday night, scanners in aisle seven kept their old addresses while new ones received none. The site network team replaced a cable, then changed a DNS forwarder, then rebooted the gateway. Three hours into the incident the order service was still healthy and the scanners were still offline. The monitoring dashboard showed no application errors because the requests never left the building. The team needed a diagnostic order, not another guess.

:::

## Order the checks from the host outward

Connectivity troubleshooting works from the bottom up because each layer depends on the one below it. A host without a valid address cannot use DNS. A host with an address but no route cannot reach the resolver. A host with working name resolution and a skewed clock can fail authentication even though every packet arrives. Jumping to the application first produces changes that hide the real fault and make the next test harder to read.

Work outward in this order: link and switch port, IP address and scope, default gateway and route, name resolution, time, then the application protocol and status code. At each step, record one piece of evidence that would fail if the layer were healthy. A working ping to the gateway does not prove DNS is healthy, and a working DNS lookup does not prove the clock is correct.

## DHCP leases and scope exhaustion

RFC 2131 defines DHCP as a lease mechanism. A client broadcasts a DHCPDISCOVER message, a server offers parameters, the client sends a DHCPREQUEST, and the selected server commits the binding with a DHCPACK. During address verification, a server should send a DHCPNAK when the requested address is incorrect or belongs to the wrong network. A client sends DHCPDECLINE when it detects that an offered address is already in use. Lease expiry is a separate lifecycle event and does not by itself establish that the server must send a DHCPNAK. The lease is finite, so clients renew over time and addresses return to the pool after release or expiry.

Scope exhaustion is a count problem, not a protocol failure. Existing clients keep renewing their leases, so the fault often appears only when a new device joins or a device returns after a long absence. The new client sends its discover message and receives no offer because the pool has no free address. It may then fall back to a link-local address and lose connectivity. Check the pool size against the number of devices and the lease duration before restarting the server.

A /24 subnet shows the arithmetic quickly:

```text
addresses_in_prefix = 2^(32-prefix_length)
                    = 2^(32-24)
                    = 256
usable_host_addresses = 256-2
                      = 254
shortfall = 300-254
          = 46
```

The `/24` does not have 300 usable addresses. Splitting that same block into smaller subnets cannot create more address space. A `/23` contains 512 total IPv4 addresses, with 510 conventional usable host addresses because the network and broadcast addresses are reserved. It can hold 300 scanners only if the organization has an unallocated, correctly aligned `/23` block and the gateway, switch VLANs, routes, firewall rules, and DHCP scope are updated consistently. For example, `10.44.8.0/23` spans `10.44.8.0` through `10.44.9.255`. If only the existing `/24` is available, the team must obtain additional address space or redistribute devices into other already allocated, reachable networks. Merely dividing the current block does not solve the shortage. A `/23` also puts all 300 devices in one broadcast domain unless the design deliberately splits them and provisions enough address space for both subnets.

```oca-lab
{
  "id": "cplus-l-6-2-subnet-capacity",
  "type": "subnet",
  "title": "Size a scanner network without inventing addresses",
  "prompt": "The current /24 has only 254 conventional usable host addresses. A new, aligned /23 has been approved for the scanner VLAN. Calculate its boundaries and capacity before updating DHCP and routes.",
  "trademark": "Illustrative browser simulation based on CompTIA Cloud+ CV0-004 objective 6.2 and public networking standards. CompTIA and Cloud+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA.",
  "cidr": "10.44.8.0/23",
  "questions": [
    {
      "label": "Subnet mask in dotted decimal",
      "answer": "255.255.254.0",
      "explain": "A /23 has 23 network bits. The third octet contains seven network bits, so its mask value is 128+64+32+16+8+4+2 = 254."
    },
    {
      "label": "Network address",
      "answer": "10.44.8.0",
      "explain": "A /23 spans two values in the third octet. The aligned block begins at an even third octet, 8."
    },
    {
      "label": "Broadcast address",
      "answer": "10.44.9.255",
      "explain": "The block includes third-octet values 8 and 9. The final address is 10.44.9.255."
    },
    {
      "label": "Conventional usable host addresses",
      "answer": "510",
      "explain": "A /23 has 2^(32-23) = 512 total addresses. Subtract the network and broadcast addresses to get 510."
    }
  ]
}
```

## DNS failures look like application failures

RFC 1034 describes resolvers as the programs that interface user programs to name servers. A resolver may ask a server to pursue a query recursively, or it may follow referrals iteratively. Name servers hold authoritative data for their zones and cache records for a period set by the record's TTL. Both behaviors explain the common symptom where one client resolves a name correctly and another client resolves it to an old address.

When a name works by IP address but fails by hostname, inspect the resolver configuration on the failing client, the search domain, and the cached record's remaining TTL. Check whether the client reaches the resolver at all, then compare the answer with the authoritative server for the zone. A gateway that cannot resolve its backend hostname can return a 502 response even though the backend itself is healthy, which is why the HTTP code alone does not identify the failing layer.

## NTP drift breaks more than logs

RFC 5905 defines NTP to synchronize system clocks among distributed time servers and clients. The protocol builds a hierarchy of strata: primary servers are assigned stratum one, and each lower level takes a higher stratum number with accuracy that depends on the path and clock stability. A host that loses its time source keeps running on its own clock, and small errors accumulate into visible offsets.

Clock skew shows up in places that do not look like time problems. Token validation can reject a freshly issued credential as not yet valid or already expired. Certificate checks can fail on a host whose clock is outside the certificate's validity window. Log timestamps from two hosts no longer line up, so an incident timeline becomes misleading. Before changing an application timeout, confirm that the host can reach a time source and that its offset is small.

## NAT, routes and overlapping address space

RFC 3022 separates basic NAT, which maps one group of IP addresses to another, from network address port translation, which maps many addresses and their TCP or UDP ports into one address and its ports. Translation is transparent to end hosts in most cases. The return path must traverse the same NAT router, and the translation table must exist for both directions of the flow. A missing or asymmetric route produces the same result: the request leaves, the reply does not return, and the client times out.

Overlapping networks add a second failure mode. Two sites or two virtual networks can both use the same private address block, which is fine while they are isolated because private addresses are local to their domain. Once a VPN or peering link joins them, a route to the same prefix is ambiguous and traffic may go to the wrong side. Renumber one side or translate between them. Check both route tables and confirm that each side has a return route for the other side's range.

## HTTP codes split client, gateway and server

HTTP status codes narrow the fault quickly when the request reaches a server. MDN lists 401 as unauthenticated, meaning the client must authenticate, and 403 as forbidden, meaning the identity is known but lacks access rights. 404 means the resource is not found. 429 means the client sent too many requests in a period. On the server side, 500 is a generic internal error, 502 means a gateway received an invalid response, 503 means the server is not ready or is overloaded, and 504 means a gateway did not receive a response in time.

| Code | Meaning | First place to look |
|---|---|---|
| 401 | Client is not authenticated | Credentials, token, and login flow |
| 403 | Identity is known but not allowed | Authorization policy and role scope |
| 429 | Client sent too many requests | Client pacing and throttle settings |
| 502 | Gateway received an invalid upstream response | Upstream health, DNS, and port |
| 503 | Server is not ready or overloaded | Maintenance state and capacity |
| 504 | Gateway timed out waiting for upstream | Upstream latency and timeouts |

## VLAN tags and trunk paths

RFC 4762 describes tagged frames as frames carrying an 802.1Q VLAN identifier and untagged frames as frames without one. In a provider Layer 2 service, an Ethernet VLAN pseudowire can carry customer tags, strip a service delimiter at ingress, and reapply a tag at egress. The same tag logic applies on a local switch: an access port places traffic on one VLAN without a tag, while a trunk carries several VLANs with tags so the receiving switch knows which VLAN each frame belongs to.

A tag mismatch produces selective failure. One VLAN works and another does not, or ARP and broadcast traffic stops crossing the trunk while local traffic stays healthy. Check that both ends agree on the trunk mode, the allowed VLAN list, and the native or untagged VLAN. A port configured as access on one end and trunk on the other can pass one VLAN by accident and drop the rest, which makes the fault look intermittent.

:::exam-lens From address to status code

Objective 6.2 tests whether you can pick the layer from the symptom. Start with address and gateway: a new host with no address points at DHCP or scope exhaustion, and two networks with the same private range point at overlap. A name that resolves differently by client points at DNS, resolver cache, or TTL. A token rejected as not yet valid points at NTP. A 401 is missing authentication while a 403 is missing authorization, and a 502 or 504 places the fault between the gateway and the upstream. The common wrong turn is restarting DNS for a scope exhaustion or treating a 403 as a bad password.

:::
