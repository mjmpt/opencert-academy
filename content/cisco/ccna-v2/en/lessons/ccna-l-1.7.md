---
id: ccna-l-1.7
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.7]
lang: en
title: "DHCPv4 on IOS: DORA, server pools, relay agents and troubleshooting"
summary: "How a client gets an IPv4 address, how to configure an IOS DHCP server and relay, and how to find why a client did not get a lease."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
  - url: https://www.rfc-editor.org/rfc/rfc2132
    title: "RFC 2132, DHCP Options and BOOTP Vendor Extensions"
    checked: 2026-11-23
    expect: ["DHCP Options"]
  - url: https://www.rfc-editor.org/rfc/rfc3046
    title: "RFC 3046, DHCP Relay Agent Information Option"
    checked: 2026-11-23
    expect: ["Relay Agent Information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new VLAN 40 for warehouse scanners goes live and the scanners show 169.254 addresses. The DHCP server sits in the data center on a different subnet. The switch has an SVI for VLAN 40 but nobody configured a relay. Another time, a small branch router acts as the DHCP server and runs out of addresses because a printer was given a static address inside the pool.

## What you need to know

### The DORA exchange

DHCP (RFC 2131) uses UDP port 67 for servers and relays and port 68 for clients. A client with no address goes through four steps:

| Step | Message | Direction | Notes |
|---|---|---|---|
| **D**iscover | DHCPDISCOVER | Client to broadcast | Looks for any server |
| **O**ffer | DHCPOFFER | Server to client | Proposed address, mask, lease, options |
| **R**equest | DHCPREQUEST | Client to broadcast | Accepts one offer, which also tells other servers |
| **A**cknowledge | DHCPACK | Server to client | Confirms the lease |

Because Discover is a broadcast, it does not cross a router. If the server is on another subnet, a **relay agent** on the router interface converts the broadcast to a unicast aimed at the server. The relay puts its own interface address into the **giaddr** field, so the server knows which pool to use.

### Options and lease

The server sends configuration as options, such as default gateway (option 3), DNS servers (6), domain name (15), lease time (51), and others for special devices (for example option 150 for IP phone provisioning and option 43 for access points to find a controller). The lease is renewed at half the lease time (T1) and rebinding starts at 87.5 percent (T2). On IOS the default lease is one day.

### Configuring the IOS server

A router or Layer 3 switch can be a DHCP server:

- `ip dhcp excluded-address` removes addresses from the pool, such as the gateway, servers and printers with static addresses.
- `ip dhcp pool NAME` defines the network, default router, DNS and lease.

### Configuring the relay

`ip helper-address <server>` on the client-facing interface forwards DHCP broadcasts as unicast. By default the command also forwards several other UDP broadcasts (such as TFTP, DNS, NetBIOS and TACACS). If you only need DHCP, consider limiting the forwarded protocols with `no ip forward-protocol udp <port>` globally. The relay option 82 (RFC 3046) lets the relay add information about the port or circuit, which some servers use for policy.

### DHCP client on a router

An IOS interface can be a client: `ip address dhcp`. This is common on a branch router that gets its WAN address from a provider.

## How it works in practice

Warehouse VLAN 40, with the DHCP server 10.10.10.5 in the data center:

```
SW-CORE(config)# interface Vlan40
SW-CORE(config-if)# ip address 10.40.0.1 255.255.255.0
SW-CORE(config-if)# ip helper-address 10.10.10.5
SW-CORE(config-if)# no shutdown
```

The DHCP server needs a scope for 10.40.0.0/24 with router 10.40.0.1. The server picks that scope because of the giaddr value 10.40.0.1 in the relayed Discover.

For the branch router that serves its own users:

```
BR1(config)# ip dhcp excluded-address 192.168.40.1 192.168.40.20
BR1(config)# ip dhcp pool USERS
BR1(dhcp-config)# network 192.168.40.0 255.255.255.0
BR1(dhcp-config)# default-router 192.168.40.1
BR1(dhcp-config)# dns-server 10.10.10.53 10.10.10.54
BR1(dhcp-config)# domain-name corp.example
BR1(dhcp-config)# lease 3
```

`lease 3` is three days. Now verify:

```
BR1# show ip dhcp binding
IP address      Client-ID/Hardware address   Lease expiration        Type
192.168.40.21   0100.1a2b.3c4d.5e            Dec 02 2026 08:14 AM    Automatic
192.168.40.22   0100.5056.a100.01            Dec 02 2026 09:02 AM    Automatic

BR1# show ip dhcp pool USERS
Pool USERS :
 Utilization mark (high/low)    : 100 / 0
 Subnet size (first/next)       : 0 / 0
 Total addresses                : 254
 Leased addresses               : 2
 Excluded addresses             : 20
 Pending event                  : none
 1 subnet is currently in the pool :
 Current index        IP address range                    Leased/Excluded/Total
 192.168.40.21        192.168.40.1 to 192.168.40.254    2     / 20     / 254

BR1# show ip dhcp conflict
```

The pool counts addresses leased, excluded and total. The conflict list shows addresses the server found in use by someone else, usually a static host inside the pool. The server tests addresses with ping before offering them, and records the conflict instead of offering it again.

### Reading a DHCP exchange on the wire

A packet capture of a healthy exchange shows four packets. The addresses help you confirm where the exchange fails.

```
1 0.0.0.0        255.255.255.255  DHCP Discover  Transaction ID 0x3a1f09c2
2 10.40.0.1      10.10.10.5       DHCP Discover  (relayed, giaddr 10.40.0.1)
3 10.10.10.5     10.40.0.1        DHCP Offer     your IP 10.40.0.37
4 10.40.0.1      10.40.0.37       DHCP Offer     (unicast to the client MAC)
```

If the capture on the server side shows only the relayed Discover and no Offer, the server has no pool for giaddr 10.40.0.1, or its scope is full. If the capture on the client VLAN shows Discover repeating and no relayed packet leaves the router, the relay is missing or the helper address has no route. If an Offer returns but the client never sends a Request, something on the access switch drops it, which points at DHCP snooping or a filter.

### Static addresses and manual bindings

For devices that must always get the same address, configure a host pool with `host` and `client-identifier` or `hardware-address` instead of a static address on the device. This keeps all addressing in one place and avoids conflicts:

```
BR1(config)# ip dhcp pool PRINTER-3F
BR1(dhcp-config)# host 192.168.40.15 255.255.255.0
BR1(dhcp-config)# hardware-address 0021.5a3c.7788 ieee802
BR1(dhcp-config)# default-router 192.168.40.1
```

### Troubleshooting order

1. Does the client reach the VLAN? `show vlan brief`, `show interfaces trunk`.
2. Is there a server or relay on that VLAN's gateway? `show running-config interface Vlan40`.
3. Does the server have a pool for that subnet? Does it have free addresses? `show ip dhcp pool`.
4. Does the traffic arrive? `debug ip dhcp server packet` on the server or `debug ip dhcp server events`. Debug only briefly, on a quiet system.
5. Is anything blocking UDP 67 and 68? Access lists or DHCP snooping on the path (see the Layer 2 security lessons).

DHCP snooping is a common hidden cause: when it is on and the uplink is not trusted, the switch drops the Offer, and every client fails.

## Common pitfalls

- **Missing `ip helper-address`.** The Discover never leaves the VLAN.
- **Helper on the wrong interface.** It goes on the client-facing SVI or interface, not on the uplink.
- **No exclusion for static hosts.** The server offers an address that a printer already uses, and users get conflicts.
- **Pool too small.** A /26 pool with long leases and many guests runs out. Shorten the lease or enlarge the subnet.
- **Two DHCP servers in one VLAN.** A rogue router at a desk hands out the wrong gateway. DHCP snooping stops this.
- **Forgetting the default router in the pool.** Clients get an address but cannot leave the subnet.

## Exam focus

- Put the four DHCP messages in order and say which are broadcast.
- Choose where to put `ip helper-address` and what giaddr does.
- Configure an IOS pool with excluded addresses, default router and DNS.
- Read `show ip dhcp binding` and `show ip dhcp pool` and explain a client with no address.

## Summary

- DORA: Discover, Offer, Request, Acknowledge. Clients use UDP 68 and servers UDP 67.
- A relay turns the client's broadcast into a unicast to a remote server and sets giaddr.
- An IOS pool needs a network, a default router and usually DNS. Exclude static addresses.
- Check VLAN, relay, pool, free addresses and any filtering in that order.
- DHCP snooping can silently block a valid server if the uplink is not trusted.
