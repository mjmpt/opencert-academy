---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: en
title: "Edge and hybrid networking: CloudFront, Global Accelerator, load balancer choice, VPN and Direct Connect"
summary: "Choose edge services, load balancers and hybrid connectivity to reduce latency and scale network access."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-11-23
    expect: ["edge location"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-11-23
    expect: ["accelerator"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN?"
    checked: 2026-11-23
    expect: ["site-to-site vpn"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect?"
    checked: 2026-11-23
    expect: ["direct connect"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/what-is-privatelink.html
    title: "What is AWS PrivateLink?"
    checked: 2026-11-23
    expect: ["privatelink"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A multiplayer game studio hosts servers in Frankfurt and Virginia. Players in Asia see 250 ms latency and sporadic packet loss over the public internet. The studio's marketing site is static and dynamic content mixed, served from a single Region. The studio's office also needs a stable, fast, private connection to its AWS VPCs for build artifacts of several terabytes a day. You must pick the right edge, load balancing and hybrid connectivity options.

## What you need to know

### Amazon CloudFront

CloudFront is a content delivery network with hundreds of edge locations. It caches HTTP and HTTPS content and also accelerates dynamic requests by terminating the viewer connection nearby and using the AWS network to the origin. Use it for websites, APIs, video streaming, software downloads and S3 static content. Features: cache policies and origin request policies, TTLs, invalidations, signed URLs and cookies, field-level encryption, origin groups for failover, WebSocket support, Lambda@Edge and CloudFront Functions, WAF and Shield integration, and origin access control for S3. It is a good answer for HTTP latency and for reducing load on origins.

### AWS Global Accelerator

Global Accelerator provides two static **anycast** IP addresses that front your application. Traffic enters the AWS global network at the closest edge location and travels over the backbone to the healthy endpoint: ALB, NLB, EC2 instances or Elastic IPs in one or more Regions. It supports TCP and UDP, so it fits games, VoIP and IoT. Health checks and **traffic dials** shift traffic between Regions in seconds, without DNS caching delays. It improves performance and fast failover for non-HTTP and for HTTP needing static IPs.

| Need | CloudFront | Global Accelerator |
|---|---|---|
| Cache static and dynamic HTTP content | Yes | No caching |
| Protocols | HTTP, HTTPS, WebSocket | TCP, UDP |
| Static anycast IPs | No (DNS names) | Yes, two |
| Fast Regional failover without DNS TTL | Origin groups | Yes, built in |
| Typical use | Websites, media, APIs | Games, VoIP, non-HTTP, static IP allow lists |

### Choosing the load balancer

For the marketing site's backend an ALB with path-based routing is right. For the game servers' UDP and TCP traffic with static IPs, use an NLB, optionally behind Global Accelerator. Gateway Load Balancer fits inspection appliances. Place load balancers in public subnets for internet-facing and in private subnets for internal. Enable multiple AZs, cross-zone balancing where suitable and TLS offload with ACM certificates. Use weighted target groups for blue/green and canary releases.

### Site-to-Site VPN

AWS Site-to-Site VPN creates IPsec tunnels over the internet between your network and a virtual private gateway or transit gateway. Each connection has two tunnels in different AZs for redundancy. It is quick to set up and low in cost. Throughput is limited per tunnel (a standard tunnel up to about 1.25 Gbps), and the quality depends on the internet. With a transit gateway, **equal cost multipath (ECMP)** can aggregate several tunnels for more bandwidth. Routing uses BGP (dynamic) or static routes. **Accelerated VPN** sends the tunnel through Global Accelerator edge locations for better performance. **AWS Client VPN** is a managed VPN for individual users.

### AWS Direct Connect

Direct Connect provides a dedicated private network connection from your site (or a partner location) to AWS, with consistent latency and bandwidth: dedicated connections at 1, 10 or 100 Gbps (and higher where offered), and hosted connections from partners at lower speeds. It uses virtual interfaces:

- **Private VIF**: to a VPC through a virtual private gateway or Direct Connect gateway.
- **Transit VIF**: to transit gateways through a Direct Connect gateway.
- **Public VIF**: to AWS public services such as S3 with public IPs.

A **Direct Connect gateway** connects to VPCs in multiple Regions. Direct Connect is **not encrypted by default**. For encryption, run a VPN over it, or use MACsec on supported dedicated connections. For resilience, AWS recommends redundant connections at separate locations, and a VPN as a backup. Lead time for a new connection can be weeks.

| Option | Setup time | Bandwidth | Consistency | Encryption |
|---|---|---|---|---|
| Site-to-Site VPN | Minutes to hours | Up to about 1.25 Gbps per tunnel | Variable (internet) | IPsec |
| Direct Connect | Weeks | 1 to 100 Gbps per connection | Consistent | Optional (MACsec or VPN) |
| VPN over Direct Connect | Weeks | Per tunnel limits | Consistent | IPsec |

### AWS PrivateLink and endpoints

PrivateLink gives private access to AWS services, your own services and SaaS from a VPC through interface endpoints, with traffic staying off the internet and no route table changes beyond the endpoint. Combine an NLB (or GWLB) as the service front-end in the provider VPC.

## How it works in practice

For the game studio:

1. Create a Global Accelerator with two listeners (UDP 7777 and TCP 443), endpoint groups in Frankfurt and Virginia pointing at NLBs, and a traffic dial of 100 percent each. Players use the two static IPs.
2. Put CloudFront in front of the marketing site with an S3 origin for static assets and an ALB origin for the dynamic pages. Add a WAF web ACL.
3. For the office, order a 10 Gbps Direct Connect dedicated connection at a nearby location, with a transit VIF to a Direct Connect gateway associated with the transit gateway.
4. Create a Site-to-Site VPN to the same transit gateway as the backup path with BGP, and use a higher local preference on the Direct Connect path.
5. Monitor `ConnectionState` and tunnel state in CloudWatch.

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

Estimate the transfer: 5 TB a day is 40 x 10^12 bits, over 86,400 seconds, about 460 Mbps sustained. A single 1 Gbps Direct Connect link is enough on average but leaves little headroom, so use 10 Gbps.

## Common pitfalls

- **Using CloudFront for UDP game traffic.** It handles HTTP and HTTPS. Use Global Accelerator and NLB.
- **Assuming Direct Connect is encrypted.** Add MACsec or a VPN if required.
- **A single Direct Connect link.** Build redundancy at separate locations, with a VPN backup.
- **Relying on DNS failover for fast cutovers.** Resolvers cache. Global Accelerator shifts without waiting.
- **Using a VPN for multi-gigabit steady throughput.** Use Direct Connect, or ECMP across several tunnels at best.
- **Forgetting BGP route preference.** Both paths advertise the same prefixes, so traffic may take the wrong one.

## Exam focus

- Choose CloudFront versus Global Accelerator by protocol, caching and static IP needs.
- Select the right load balancer for layer 7 routing, layer 4 and static IPs.
- Choose between VPN, Direct Connect and the two together for speed, cost, setup time and encryption.
- Use PrivateLink for private service access.
- Design for scale as users and bandwidth grow.

## Summary

- CloudFront caches and accelerates HTTP content from edge locations.
- Global Accelerator gives static anycast IPs and fast failover for TCP and UDP.
- ALB for layer 7, NLB for layer 4 and static IPs, GWLB for appliances.
- Site-to-Site VPN is quick and encrypted. Direct Connect is private and consistent but not encrypted by default.
- Combine Direct Connect with a VPN for backup or encryption.
- PrivateLink exposes services privately without network-wide connectivity.
