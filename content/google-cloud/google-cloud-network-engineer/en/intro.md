---
exam: google-cloud-network-engineer
lang: en
level: Professional
summary: Design Google Cloud VPCs, address plans, and interconnection patterns for resilient networks.
audience: Network engineers preparing for the Professional Cloud Network Engineer exam.
goal: Design, implement, operate, and secure Google Cloud networks, including VPC architecture, managed services, hybrid connectivity, monitoring, troubleshooting, and egress controls.
topics:
- VPC architecture, subnet and IP address planning, Shared VPC, peering, routes, and policy-based routing
- GKE networking, managed load balancing, Cloud CDN, Cloud DNS, and Network Connectivity Center
- Cloud VPN, Cloud Router, Dedicated and Partner Interconnect, Cross-Cloud Interconnect, and multicloud routing
- Network logging, metrics, topology, connectivity tests, performance analysis, and troubleshooting
- VPC firewall and Cloud NGFW, Cloud Armor, Cloud NAT, Secure Web Proxy, packet inspection, and IDS design
origin: ai-draft
status: draft
sources:
- url: https://cloud.google.com/vpc/docs/overview
  title: VPC overview
  checked: '2026-12-13'
  expect:
  - VPC networks
  - subnets
- url: https://cloud.google.com/vpc/docs/subnets
  title: VPC subnets
  checked: '2026-12-13'
  expect:
  - subnet ranges
  - regional
---

A regional application is moving into Google Cloud while its database remains in a company data center. The network team must reserve nonoverlapping address space, decide which resources share a VPC, and validate packet size across the hybrid path.

The course covers all six domains in the registered Professional Cloud Network Engineer outline. It moves from VPC architecture and implementation, address planning, routes, and GKE connectivity to managed services such as load balancing, Cloud CDN, and Cloud DNS. It also covers hybrid and multicloud links, including VPN, Interconnect, and BGP; network monitoring and troubleshooting; and network security and egress controls such as Cloud NGFW, Cloud Armor, Cloud NAT, Secure Web Proxy, packet inspection, and IDS. Operational scenarios connect design choices with implementation, security, and diagnosis.
