---
exam: jncis-ent
lang: en
level: Specialist
summary: "Junos Enterprise Routing and Switching (JNCIS-ENT, JN0-352): Layer 2 switching and VLANs, spanning tree, Layer 2 security, protocol independent routing, OSPF, IS-IS, BGP, tunnels, and high availability on Junos OS 23.1."
audience: "For network engineers who already know Junos basics (JNCIA-Junos level) and now design, run, and troubleshoot enterprise routing and switching with Junos OS."
goal: "Explain and configure Layer 2 switching, VLANs, spanning tree and Layer 2 security, then route with protocol independent routing, OSPF, IS-IS and BGP, add GRE and IP tunnels, and keep services up with LAG, virtual chassis, VRRP, BFD and graceful restart mechanisms."
topics: ["Layer 2 Switching and VLANs", "Spanning Tree", "Layer 2 Security", "Protocol Independent Routing", "OSPF and IS-IS", "BGP, Tunnels and High Availability"]
origin: ai-draft
status: draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14355
    title: "JNCIS-ENT certification overview (HPE Juniper Networking)"
    checked: 2026-12-10
    expect: ["JNCIS-ENT"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/bridging-and-vlans.html
    title: "Bridging and VLANs (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Ethernet switching table"]
---
28 lessons cover all 20 JNCIS-ENT objectives (JN0-352, Junos 23.1). Broad objectives get a second lesson: bridging and VLAN behaviour, inter-VLAN routing, spanning tree variants, Layer 2 security features, protocol independent routing, OSPF areas and LSA types, BGP path selection, and control plane high availability each have their own lesson. Expect hands-on Junos scenarios: a replacement access switch, a root bridge that moved to a closet, rogue DHCP and ARP spoofing on a classroom VLAN, OSPF and IS-IS adjacencies that will not form, BGP neighbours selecting the wrong path, a GRE tunnel that passes pings but not traffic, and a Routing Engine switchover during a software upgrade. The practice exam mirrors the live format: 65 of the pool questions in 90 minutes. HPE Juniper offers this exam in English only.
