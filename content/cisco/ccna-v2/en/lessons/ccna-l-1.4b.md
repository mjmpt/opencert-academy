---
id: ccna-l-1.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.4]
lang: en
title: "IPv6 address assignment: SLAAC, modified EUI-64, DHCPv6 and troubleshooting"
summary: "How hosts get IPv6 addresses by SLAAC or DHCPv6, how modified EUI-64 builds an interface identifier from a MAC address, and how to diagnose a host that has no usable address."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture"
    checked: 2026-11-23
    expect: ["Modified EUI-64"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-23
    expect: ["Stateless Address Autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-23
    expect: ["Dynamic Host Configuration Protocol for IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-11-23
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After enabling IPv6 on the user VLAN, Windows laptops get a global address and a default gateway at once, but a Linux server shows only a link-local address. The security team asks which method hands out addresses, why the laptop address changes over time, and whether the router can be made to assign addresses with DHCPv6 instead. You need to explain the mechanisms and read the router output.

## What you need to know

### Three ways a host gets a global address

| Method | Who decides the address | Router role |
|---|---|---|
| **Static** | Administrator | None |
| **SLAAC** (stateless address autoconfiguration, RFC 4862) | The host, from a prefix in a Router Advertisement | Sends RAs with the prefix |
| **DHCPv6** (RFC 8415) | A DHCPv6 server (stateful), or only extra options (stateless) | Sends RAs with flags, may relay |

### SLAAC in four steps

1. The host builds a link-local address and checks that it is unique (duplicate address detection).
2. It sends a Router Solicitation to FF02::2, or waits for the periodic Router Advertisement.
3. The router replies with a Router Advertisement (RA) carrying the **prefix** (a /64) and the flags.
4. The host appends an **interface identifier** (64 bits) to the prefix, checks the result for duplicates, and sets the router's link-local address as its default gateway.

The interface identifier comes from one of two sources:

- **Modified EUI-64**, derived from the MAC address.
- A **random** identifier (privacy addresses), which most current operating systems prefer for outgoing connections. This is why a laptop address changes over time.

### Modified EUI-64 step by step

The MAC address is 48 bits. EUI-64 stretches it to 64 bits:

1. Split the MAC in the middle: first three bytes, last three bytes.
2. Insert `FF FE` between them.
3. Flip the seventh bit of the first byte (the universal/local bit).

Example: MAC `00:1A:2B:3C:4D:5E`.

```
MAC:               00 1A 2B   3C 4D 5E
Insert FFFE:       00 1A 2B FF FE 3C 4D 5E
First byte 00 = 0000 0000, flip bit 7 (0000 0010) = 02
Interface ID:      02 1A 2B FF FE 3C 4D 5E  ->  021A:2BFF:FE3C:4D5E
```

With prefix 2001:db8:acad:10::/64 the address is `2001:db8:acad:10:21a:2bff:fe3c:4d5e`. Leading zero in the group `021a` is dropped to `21a`.

Another example: first byte `A4` is 1010 0100. Flipping bit 7 gives 1010 0110 = `A6`.

A router can build its interface address with EUI-64 using the keyword:

```
R1(config-if)# ipv6 address 2001:db8:acad:10::/64 eui-64
```

### RA flags and DHCPv6

The RA tells hosts how to proceed with two flags:

| Flag | Name | Meaning |
|---|---|---|
| **M** | Managed address configuration | Get the address from DHCPv6 (stateful) |
| **O** | Other configuration | Get the address by SLAAC, but get DNS and domain from DHCPv6 (stateless) |
| A (in prefix option) | Autonomous | The prefix can be used for SLAAC |

Common designs:

- **SLAAC only**: A=1, M=0, O=0. DNS is learned by a different method (an RA option or a manual setting).
- **Stateless DHCPv6**: SLAAC for the address, DHCPv6 for DNS (O flag).
- **Stateful DHCPv6**: M flag. The server leases addresses and tracks them.

DHCPv6 clients use link-local source addresses and send to the multicast address FF02::1:2, so a relay is needed when the server is on another subnet.

## How it works in practice

Make the router advertise the prefix with stateless DHCPv6 for DNS:

```
R1(config)# ipv6 dhcp pool USERS-V6
R1(config-dhcpv6)# dns-server 2001:db8:acad:30::53
R1(config-dhcpv6)# domain-name corp.example
R1(config-dhcpv6)# exit
R1(config)# interface Vlan10
R1(config-if)# ipv6 address 2001:db8:acad:10::1/64
R1(config-if)# ipv6 nd other-config-flag
R1(config-if)# ipv6 dhcp server USERS-V6
```

For stateful addressing, replace the flag with `ipv6 nd managed-config-flag` and add an `address prefix` line in the pool. For a server on another subnet, point the interface at it with `ipv6 dhcp relay destination 2001:db8:acad:30::67`.

Verify the Router Advertisement settings and see what a client built:

```
R1# show ipv6 interface Vlan10
  Hosts use stateless autoconfig for addresses.
  Hosts use DHCP to obtain other configuration.
  ND router advertisements are sent every 200 seconds
R1# show ipv6 neighbors
IPv6 Address                  Age Link-layer Addr State Interface
FE80::21A:2BFF:FE3C:4D5E       0  001a.2b3c.4d5e  REACH Vl10
2001:DB8:ACAD:10:21A:2BFF:FE3C:4D5E 1 001a.2b3c.4d5e REACH Vl10
```

The neighbor table shows the same MAC with a link-local and an EUI-64 global address, which confirms SLAAC with modified EUI-64.

### Duplicate address detection

Before using any unicast address, a host sends a Neighbor Solicitation for that address. If another node answers, the address is a duplicate and the host does not use it. Routers do the same for the addresses you configure. In IOS XE a duplicate shows in the log and in `show ipv6 interface` as a "DUPLICATE" state. A copied static address on two hosts is the usual cause.

### Why the Linux server had only a link-local address

Troubleshoot from the host:

1. Does the host accept RAs? Some server images disable `accept_ra`, so SLAAC never starts.
2. Does the router send RAs? `show ipv6 interface` must show RAs sent, and `ipv6 unicast-routing` must be on.
3. Is the prefix /64? SLAAC does not work with other lengths.
4. Is the autonomous (A) flag set on the prefix? It is on by default for prefixes taken from an interface address.
5. Did duplicate address detection fail? The host logs it and leaves the address unused.

In this case the server's network configuration had RA acceptance turned off. Re-enabling it, or configuring a static address with its gateway, fixes it.

## Common pitfalls

- **Using a /48 or /80 on a LAN with SLAAC.** Hosts need a /64.
- **Forgetting that the default gateway is a link-local address.** Routes and hosts show `FE80::` next hops.
- **Flipping the wrong bit in EUI-64.** It is the seventh bit of the first byte, which turns 00 into 02.
- **Expecting DHCPv6 to supply a default gateway.** The gateway always comes from the RA.
- **Mixing M and O flags.** M=1 means addresses from DHCPv6. O=1 alone means address by SLAAC, options by DHCPv6.
- **Assuming privacy addresses are a fault.** A changing host address is expected on modern laptops.

## Exam focus

- Compute a modified EUI-64 interface identifier from a MAC address.
- Choose between SLAAC, stateless DHCPv6 and stateful DHCPv6 from a requirement, and name the RA flag involved.
- Explain how a host finds its default gateway and why the gateway is link-local.
- Diagnose a host with no global address by checking RA, prefix length and flags.

## Summary

- SLAAC builds the address from the RA prefix plus a 64-bit identifier.
- Modified EUI-64 inserts FFFE in the MAC and flips the seventh bit.
- RA flags M and O choose between SLAAC, stateless DHCPv6 and stateful DHCPv6.
- The default gateway comes from the RA and is the router's link-local address.
- SLAAC needs a /64 and a router with `ipv6 unicast-routing`.
