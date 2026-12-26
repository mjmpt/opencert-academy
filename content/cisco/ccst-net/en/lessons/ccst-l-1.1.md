---
id: ccst-l-1.1
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-1.1]
lang: en
title: "Models, frames, packets, and addressing"
summary: "Explain the TCP/IP and OSI models and how frames, packets, segments, addressing, and ports carry data between endpoints."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9293.txt
    title: "Transmission Control Protocol (RFC 9293)"
    checked: 2026-12-09
    expect: ["Transmission Control Protocol", "three-way handshake"]
  - url: https://www.rfc-editor.org/rfc/rfc768.txt
    title: "User Datagram Protocol (RFC 768)"
    checked: 2026-12-09
    expect: ["User Datagram Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826.txt
    title: "Ethernet Address Resolution Protocol (RFC 826)"
    checked: 2026-12-09
    expect: ["Address Resolution Protocol", "Ethernet address"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A help desk ticket says a laptop can open a shared folder on a server in the same office but cannot reach a vendor portal on the internet. The first line in the ticket notes a valid IP address on the laptop. A new technician is tempted to reinstall the browser. Instead, the senior technician asks for the laptop address, the subnet mask, the default gateway, and a ping result to the gateway. Those four facts point to a layered problem. Sending data requires a chain of decisions: which application speaks first, which transport protocol carries the bytes, which network address finds the remote host, and which local frame delivers each hop. Cisco entry level work starts with naming each layer correctly so the fault is placed in the right layer instead of guessed at.
:::

## What you need to know

### Two models that describe the same job

The OSI model divides communication into seven layers named Application, Presentation, Session, Transport, Network, Data Link, and Physical. The TCP/IP model used in practice has four layers named Application, Transport, Internet, and Network Access. Exam items often swap the names, so anchor the mapping: OSI Application, Presentation, and Session together sit inside the TCP/IP Application layer. OSI Transport maps to TCP/IP Transport. OSI Network maps to TCP/IP Internet. OSI Data Link and Physical together map to TCP/IP Network Access. The models are teaching aids. Real protocols do not always fill every OSI box, and a single real protocol can span more than one layer in practice.

Memory aids help under time pressure, but function matters more than mnemonics. The upper OSI layers prepare data for users and applications. The transport layer moves conversations between processes. The network layer moves packets between networks. The lower layers move frames across one local link and turn bits into signals on media. When a question mentions a MAC address, think Data Link. When it mentions an IP address and routing, think Network. When it mentions ports and reliable delivery, think Transport. When it mentions HTTP, DNS, or DHCP services, think Application. That reflex resolves most layer identification items.

Frames, packets, segments, and data are names for the same bytes at different stages. An application creates data. TCP chops data into segments and adds transport headers. IP places each segment into a packet with source and destination IP addresses. Ethernet places each packet into a frame with source and destination MAC addresses for the next hop on the local network. The word segment belongs with TCP, packet belongs with IP, frame belongs with Ethernet and other link technologies, and bit belongs with the physical signal. UDP uses the word datagram at transport level, although exam options often accept packet as a general term.

### Addressing at each layer

Every layer that forwards traffic needs an address suited to its scope. A MAC address is a hardware address burned into a network interface, normally written as six pairs of hexadecimal digits such as 00:1A:2B:3C:4D:5E. Switches learn MAC addresses to forward frames inside a LAN. A MAC address is local to the link. It changes hop by hop as a packet crosses routers, because each router creates a new frame for the next link. An IP address is logical and hierarchical. Routers use the destination IP address to choose the next network, and the destination IP address usually stays the same from source to final host.

A port number identifies a process or service on a host, for example port 443 for HTTPS or port 53 for DNS. Port numbers range from 0 to 65535. Well known ports sit below 1024. An IP address plus a port is often called a socket endpoint. A full conversation is identified by the pair of endpoints and the transport protocol. That distinction explains why two browser tabs can talk to the same web server address at the same time: the server IP address is shared, while source ports differ. Questions about simultaneous connections usually test source ports.

Addressing also explains encapsulation overhead. Each layer adds a header, and some add a trailer. Ethernet adds a trailer for frame checking. TCP retransmits lost segments. IP fragmentation can split a large packet into smaller packets when a link cannot carry the original size. Overhead is the price of reliability, routing, and local delivery. On a small office LAN the overhead is rarely the reported fault. On a constrained WAN link it can matter for throughput calculations and for maximum transmission unit problems.

### Encapsulation in one trip across a router

Follow one web request from laptop to router to server. The browser builds an HTTP request. TCP segments the request and adds source and destination ports plus sequence information. IP adds source and destination addresses. The laptop compares the destination IP address with its own subnet. Because the server is remote, the laptop sends the frame to the default gateway MAC address, which it learns through ARP. The router reads the IP packet, decrements the time to live value, chooses the next hop, and builds a new Ethernet frame toward that hop. Layers above IP stay intact while the link layer is rebuilt at each router.

This trip explains a common diagnostic rule. If a device can reach its gateway but not the internet, the local link and frame delivery work, so the fault sits at network layer routing, firewall policy, NAT, or a provider path. If a device cannot reach its gateway, the fault usually sits at cable, Wi-Fi association, switch port, VLAN, or address assignment before routing even begins. Layer language turns a vague failure into a short list. Exam scenarios reward that disciplined placement.

Devices also map to layers. A hub repeats bits and understands no addresses. A switch forwards frames using MAC addresses at Data Link. A router forwards packets using IP addresses at Network layer. A layer 3 switch routes packets and switches frames. A firewall filtering by port operates mainly at Transport and above, while a device filtering by IP address operates at Network. Naming the device layer prevents answers that use MAC tables to route between subnets or IP routing to forward frames inside one broadcast domain.

## How it works in practice

You are at a desk with a Windows laptop that must reach a file server at 192.168.10.25 from a laptop at 192.168.10.40 with mask 255.255.255.0. You check the address with ipconfig, then confirm local delivery with ping and the ARP cache.

```
Windows work session
ipconfig
ping 192.168.10.25
arp -a

Linux work session
ip address show
ping -c 4 192.168.10.25
ip neighbor show
```

The ipconfig output shows the IPv4 address, subnet mask, and default gateway. A successful ping to a same subnet server proves IP delivery and frame delivery on the local link. The ARP cache shows the MAC address paired with the server IP address, which proves Data Link resolution worked. ip neighbor show is the Linux counterpart for the same cache. If ping fails on the same subnet, check cable or Wi-Fi link state, switch port status, VLAN membership, and whether the address and mask belong to the same subnet before blaming the server application.

| Layer | Typical protocol or item | Address used | Device example |
| --- | --- | --- | --- |
| Application | HTTP, DNS, DHCP | Service name and port | Web server process |
| Transport | TCP, UDP | Port number | Operating system stack |
| Network | IPv4, IPv6, ICMP | IP address | Router |
| Data Link | Ethernet, Wi-Fi | MAC address | Switch |
| Physical | Copper, fiber, radio | Signal on media | Cable or access point |

### Worked ticket review: follow the destination decision in order

The laptop can open a shared folder on a local server, so its network interface is not simply disconnected. That observation does not prove that the internet path works, because a local destination and a vendor portal may use different destination addresses and different next hops. Record the laptop's address and mask, then determine whether the vendor portal name resolves to an address. Check the default gateway and confirm the laptop can reach it. If the gateway is reachable but the remote address is not, ask whether the route beyond the local network is available and whether the failure occurs by IP address as well as by name. Keep the tests tied to the layer they measure: an application retry cannot repair an incorrect mask, and a successful gateway ping cannot prove that the remote application is healthy. A clear ticket records the source address, destination, test, result, and time. That evidence narrows the next owner without changing configuration prematurely. The technician can then distinguish a local addressing problem, a routed-path problem, and an application-specific failure instead of reinstalling a browser based on one symptom.

:::predict The laptop opens the office share but not the vendor portal; it has a valid IP, while the ticket lacks its mask, gateway, and gateway test. What should the technician collect next?
Record the full address configuration, verify the default gateway is reachable, and compare name resolution with a remote-IP test. These results separate local addressing and next-hop faults from DNS or application failure; the working share alone does not establish internet reachability.
:::

:::warning Common pitfalls
- Calling a frame a packet at the link layer, or a segment at the network layer, which loses the exam point.
- Assuming the destination MAC address stays unchanged across a router. It is rebuilt for each hop.
- Confusing port numbers with IP addresses when a question describes two tabs using one server.
- Treating the OSI model as a physically separate box per layer in a real operating system.
- Blaming the application layer when ping to the own gateway already fails.
:::

:::exam-lens Exam focus
- State the TCP/IP layers and map each OSI layer to its TCP/IP counterpart.
- Name the unit at each layer: data, segment or datagram, packet, frame, bit.
- Match MAC addresses to Data Link, IP addresses to Network, and ports to Transport.
- Explain why the source IP stays constant across routers while MAC addresses change per hop.
- Use gateway reachability to separate link problems from routing problems.
:::

## Summary

- TCP/IP has four layers: Application, Transport, Internet, and Network Access.
- TCP data becomes segments, IP carries packets, and Ethernet carries frames.
- A switch forwards by MAC address, a router forwards by IP address, and a port number identifies a service on a host.
- A remote packet is framed to the gateway MAC address on the first link.
- Each router rebuilds the frame while keeping the IP packet destination intact.
