---
id: ccna-l-1.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.3]
lang: en
title: "IPv4 addressing: classes, public and private ranges, special addresses and address assignment faults"
summary: "How IPv4 addresses and masks work, which ranges are private or special, and how to spot a wrong address, mask or gateway from a host or router."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets"
    checked: 2026-11-23
    expect: ["10.0.0.0"]
  - url: https://www.rfc-editor.org/rfc/rfc3927
    title: "RFC 3927, Dynamic Configuration of IPv4 Link-Local Addresses"
    checked: 2026-11-23
    expect: ["Link-Local"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR)"
    checked: 2026-11-23
    expect: ["Classless Inter-domain Routing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new laptop on the second floor can reach the printer on its own subnet but nothing else. It shows the address 169.254.37.12. A second laptop has a valid address but cannot reach the file server. The server and the laptop look like they are in the same network, but one mask is wrong. You need to explain both failures and fix them without guessing.

## What you need to know

### The address and the mask

An IPv4 address is 32 bits, written as four decimal octets. The **subnet mask** says which bits identify the network and which identify the host. A mask of 255.255.255.0 is written /24: the first 24 bits are the network. Two hosts talk directly only when their network portions match. Otherwise the host sends the packet to its **default gateway**.

Every IPv4 subnet reserves two addresses:

- The **network address**, with all host bits 0. It names the subnet.
- The **broadcast address**, with all host bits 1. It reaches every host in the subnet.

Usable hosts per subnet are 2 to the power h, minus 2, where h is the number of host bits. A /24 has 254, a /26 has 62, a /30 has 2.

### Classful history and CIDR

Early IPv4 used classes by the first bits: Class A (1 to 126, /8), Class B (128 to 191, /16), Class C (192 to 223, /24), Class D (224 to 239, multicast) and Class E (240 to 255, reserved). Classes are history for routing. Since RFC 4632, **classless inter-domain routing (CIDR)** lets any prefix length be used, and routers move the prefix length along with the address. The exam still expects you to recognize classes and default masks, because routing tables and older tools mention them.

### Public and private addresses

Public addresses are unique on the Internet and assigned by regional registries. RFC 1918 reserves three **private** blocks that are not routed on the Internet:

| Block | Range | Prefix |
|---|---|---|
| Class A size | 10.0.0.0 to 10.255.255.255 | 10.0.0.0/8 |
| Class B size | 172.16.0.0 to 172.31.255.255 | 172.16.0.0/12 |
| Class C size | 192.168.0.0 to 192.168.255.255 | 192.168.0.0/16 |

Hosts with private addresses reach the Internet through NAT (see the NAT lessons). Trouble starts when two sites that join over a VPN both use 192.168.1.0/24. Plan address space so branch sites never overlap.

### Special addresses

| Address or range | Meaning |
|---|---|
| 127.0.0.0/8 | Loopback, this host. `ping 127.0.0.1` tests the local TCP/IP stack |
| 169.254.0.0/16 | Link-local (RFC 3927). A host assigns itself one when DHCP fails (APIPA) |
| 0.0.0.0 | "This host" at startup. In a route, 0.0.0.0/0 is the default route |
| 255.255.255.255 | Limited broadcast, never routed |
| 224.0.0.0/4 | Multicast |
| 192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24 | Documentation ranges |

An address starting 169.254 tells you at once that the host did not get an answer from DHCP. The cause is on the path to the DHCP server (VLAN, trunk, relay, scope exhausted), not in the host's IP stack.

### What a host needs to work

A host needs four items: address, mask, default gateway and DNS server. Each missing or wrong item gives a typical symptom.

| Fault | Symptom |
|---|---|
| Wrong mask | Some local hosts unreachable, or remote hosts seen as local |
| Wrong or missing gateway | Local subnet works, nothing outside works |
| Wrong DNS | Pings by IP work, names fail |
| Duplicate address | Intermittent connectivity, ARP conflict messages |
| 169.254.x.x | No DHCP answer |

## How it works in practice

On the first laptop:

```
C:\> ipconfig
   Autoconfiguration IPv4 Address. . : 169.254.37.12
   Subnet Mask . . . . . . . . . . . : 255.255.0.0
   Default Gateway . . . . . . . . . :
```

No DHCP reply arrived. On the switch, check the access port VLAN:

```
SW3# show interfaces GigabitEthernet1/0/14 switchport | include Access Mode VLAN
Access Mode VLAN: 20 (VLAN0020)
SW3# show vlan brief | include ^20
20   USERS-2F      active    Gi1/0/14, Gi1/0/15
```

VLAN 20 exists and the port is in it. The next place to look is the uplink trunk allowed list and the DHCP relay on the SVI, which the DHCP lessons cover. Here the trunk allows VLANs 10 and 30 only. Adding VLAN 20 fixes the laptop.

The second laptop. It has 10.20.8.77 with mask 255.255.255.0 and the server is 10.20.9.15 with a /23 mask. The laptop thinks 10.20.9.15 is on another network and sends the packet to the gateway, which may or may not route it back. Confirm with the arithmetic:

```
Laptop: 10.20.8.77/24   network 10.20.8.0     range 10.20.8.1 to 10.20.8.254
Server: 10.20.9.15/23   network 10.20.8.0     range 10.20.8.1 to 10.20.9.254
```

The server believes the laptop is local and replies by ARP directly. The laptop sent through the gateway. Traffic is asymmetric and may be dropped by a firewall. Set both to the same prefix length, the one the network design uses.

Quick checks you can run from any host:

```
ping 127.0.0.1          local stack
ping <own address>      local interface
ping <gateway>          local subnet and gateway
ping <remote address>   routing beyond the gateway
ping <name>             DNS
```

### Reading the address plan on a router

On a router or Layer 3 switch, `show ip interface brief` lists every interface with its address and status. Two interfaces on one device cannot hold overlapping subnets. IOS XE rejects the second one with the message "% 10.1.1.0 overlaps with Vlan10". When you see that message, you have a planning error, not a device fault.

```
R1# show ip interface brief
Interface              IP-Address      OK? Method Status                Protocol
GigabitEthernet0/0/0   203.0.113.2     YES manual up                    up
Vlan10                 10.20.8.1       YES manual up                    up
Vlan20                 10.20.9.1       YES manual up                    up
```

Compare the host's gateway with the router interface in the same subnet. A host in 10.20.8.0/24 must use 10.20.8.1, not 10.20.9.1. Many "no Internet" tickets are a gateway typed from the neighbor VLAN.

## Common pitfalls

- **Counting the network and broadcast address as hosts.** A /30 has two usable addresses, not four.
- **Assigning the gateway address to a host.** The duplicate causes intermittent outages.
- **Treating 172.32.0.0 as private.** Only 172.16.0.0 to 172.31.255.255 is private.
- **Fixing a 169.254 address on the host.** The host did exactly what it should. Look at VLAN, trunk and relay.
- **Mixing mask lengths on the same VLAN.** Hosts disagree on what is local.
- **Overlapping private ranges across sites.** A VPN between two 192.168.1.0/24 sites cannot route.

## Exam focus

- Tell public from private and special addresses at a glance.
- Identify the network, broadcast and usable range of an address and mask.
- Match a host symptom (169.254, no gateway, wrong mask) to a cause and a fix.
- Use ping in a sensible order to isolate the faulty layer.

## Summary

- The mask splits network from host bits. Two hosts are on the same subnet only if the network bits match.
- Each subnet loses two addresses: network and broadcast.
- RFC 1918 gives 10/8, 172.16/12 and 192.168/16 for private use.
- 169.254.x.x means DHCP did not answer. 127.0.0.0/8 is loopback.
- A working host needs address, mask, gateway and DNS, and each missing item has its own symptom.
