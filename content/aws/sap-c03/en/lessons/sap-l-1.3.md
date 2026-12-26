---
id: sap-l-1.3
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.3]
lang: en
title: "Hybrid cloud integration: connectivity, identity and consistent operations"
summary: "VPN is quick and internet based, Direct Connect is private and predictable. A transit gateway hub scales many VPCs and sites with segmented route tables. Hybrid links carry traffic, they do not grant trust by themselves. People federate through Identity Center, workloads use roles. Every workload needs a defined behaviour when the link fails."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is Direct Connect (AWS)"
    checked: 2026-12-10
    expect: ["direct connect"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/what-is-vpn.html
    title: "AWS Site-to-Site VPN (AWS)"
    checked: 2026-12-10
    expect: ["site-to-site vpn"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts (AWS)"
    checked: 2026-12-10
    expect: ["outposts"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
    title: "How AWS Transit Gateway works (Amazon VPC)"
    checked: 2026-12-10
    expect: ["transit gateway"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center (AWS)"
    checked: 2026-12-10
    expect: ["iam identity center"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
    title: "AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)"
    checked: 2026-12-10
    expect: ["aws certified solutions architect", "sap-c03"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturing group keeps factory control systems on premises because they need local operation during internet outages. Finance systems already run in AWS, and the company wants plant applications to use cloud analytics without moving control traffic, to share one sign in experience, and to apply the same logging and patching discipline on both sides. You need a hybrid design with deliberate choices for connectivity, identity and operations.
:::

## What you need to know

### Connectivity choices for hybrid links

AWS Site-to-Site VPN connects an on premises router to a virtual private gateway or a transit gateway over the public internet using IPsec. It can be established quickly and suits branch sites and backup paths, with throughput and latency bounded by the internet connection. AWS Direct Connect provides a private physical connection from a facility or a colocation provider into AWS, which offers more predictable performance and bandwidth options at the cost of provisioning time and port charges. Direct Connect traffic does not use the public internet, and a Direct Connect gateway can extend one connection to multiple VPCs in multiple Regions. Many designs use Direct Connect for the steady primary path and VPN for backup or for sites that cannot justify a physical circuit.

Routing decides how the hybrid network behaves as it grows. A single VPC with a virtual private gateway is enough for one site. A transit gateway adds a hub that attaches many VPCs, VPN connections and Direct Connect gateways, with route tables that segment production, development and shared services. BGP between the on premises router and AWS propagates reachable prefixes and supports failover. Prefix design must be planned before hybrid links are built, because overlapping CIDR ranges on premises and in AWS block peering and transit designs until everything is renumbered. The exam treats connectivity, routing and CIDR planning as one design decision, not three independent purchases.

### Identity that works on both sides

People need one coherent identity story. IAM Identity Center can connect to an external identity provider so staff sign in to AWS with the same credentials and MFA they use elsewhere, and permission sets map job roles to AWS accounts. Workload identity is different: an on premises application that calls AWS should use IAM roles with temporary credentials obtained through a controlled path, not a long lived access key copied to a factory server. Where Active Directory remains authoritative on premises, directory integration options such as AWS Managed AD or identity federation keep group membership meaningful in AWS without duplicating every account by hand.

Trust boundaries need explicit design. A hybrid link is a network path, not a trust grant. Security groups, network ACLs and route tables should permit only the flows the design intends, for example plant historians replicating to S3 and operators reaching a jump host, while denying general east west movement between factory systems and cloud workloads. Private connectivity through VPC endpoints keeps service traffic off the internet path, and DNS resolution for hybrid names needs Route 53 Resolver rules so private hosted zones resolve consistently from both sides. Identity, network segmentation and DNS are the three controls the exam expects in a hybrid answer, alongside the link itself.

### Consistent operations across the boundary

Hybrid operations fail when the cloud side is observable and the on premises side is a blind spot, or the reverse. CloudTrail, Config and CloudWatch cover AWS accounts, while the on premises estate needs equivalent log shipping, time synchronisation and patch reporting into the same operational view where possible. Systems Manager can manage hybrid instances through a hybrid activation, applying patch policies, inventory collection and Automation runbooks with the same definitions used in AWS. Configuration management and infrastructure as code should describe both sides where tooling allows, so a site rebuild follows the same reviewed templates instead of tribal knowledge.

Placement decisions follow latency, resilience and data gravity. Control loops that must run during a WAN outage stay on premises, possibly on AWS Outposts racks that run AWS services locally under AWS management. Analytics, burst compute and backup storage move to the cloud where elasticity helps. Data that changes frequently and is read locally stays local with replication to the cloud for durability. The design records for each workload why it sits where it sits, what happens when the link fails, and how it is monitored in both states. A hybrid architecture without a link failure behaviour is only a diagram, not a design.

## How it works in practice

Start from the transit gateway hub and attach the factory site with Direct Connect as primary and VPN as backup. The command block creates the gateway and a site to site VPN connection head.

```bash
aws ec2 create-transit-gateway --description "hybrid-hub" --region us-east-1
aws ec2 create-vpn-connection \
  --type ipsec.1 \
  --customer-gateway-id cgw-0123456789abcdef0 \
  --vpn-gateway-id vgw-0123456789abcdef0 \
  --options StaticRoutesOnly=false
```

Step 1: allocate non overlapping CIDR ranges for on premises networks and every AWS VPC, and record them before any peering or transit attachment. Overlapping ranges are the most expensive hybrid mistake to fix later.

Step 2: order Direct Connect for the main plant through a colocation provider or a Direct Connect location, and build the Site-to-Site VPN as an always available backup with BGP so routes fail over without manual changes. Attach both to the transit gateway in the network account and propagate the on premises prefixes into the right route tables only.

Step 3: connect IAM Identity Center to the corporate identity provider and map permission sets per account. Factory jump hosts and operators sign in through the same provider with MFA. Workloads that must call AWS from on premises use roles and short lived credentials through the approved path.

Step 4: ship logs and inventory from both sides into the central account. Configure Route 53 Resolver forwarding for on premises domains, test name resolution from a plant server and from a cloud instance, and rehearse a link failure by withdrawing the primary path in a maintenance window.

### Comparison

| Choice | Best fit | Limit to remember |
| --- | --- | --- |
| Site-to-Site VPN | Fast to establish, branch sites, backup path | Performance bounded by internet path |
| Direct Connect | Steady high volume, predictable performance | Provisioning time and physical port cost |
| Transit gateway hub | Many VPCs and sites with segmented routing | Route table design becomes the network policy |
| Outposts or local operation | Workloads must run during WAN outages | Capacity and service subset planning |
| Identity Center federation | One sign in for people across accounts | Permission sets still need least privilege design |

### Worked review: prove the hybrid boundary before moving workloads

The factory requirement is local continuity during a WAN outage, so do not design as if every plant function can depend on AWS connectivity. First inventory plant and VPC CIDR ranges, including reserved future ranges, and confirm they do not overlap. Then decide which traffic may cross the boundary: analytics exports and approved application requests can use the hybrid path, while control traffic remains local. A primary Direct Connect path can serve steady traffic when its provisioning and cost fit; a Site-to-Site VPN can provide a separate backup route, with routing behavior rehearsed rather than assumed. Validate name resolution in both directions for the domains the applications actually use. Federation should give people a central sign-in path with job-scoped permission sets, while local services that must continue offline retain a documented local operating procedure. Finally, send network, identity, inventory, and application logs to the agreed central operational view and rehearse a link loss. Evidence should show the plant control service stays available locally, cloud analytics resumes when the link returns, and operators can identify the interruption without broadening access as a workaround.

:::predict Two plant CIDR ranges overlap a planned VPC range, and the factory control system must keep operating when the WAN is unavailable; what must the architecture review resolve first?
Resolve the address overlap before creating peering or transit routes, and keep the outage-critical control workload local. Define a non-overlapping plan, then test the approved analytics path over the primary link and its backup, plus verify that local operation continues during an actual rehearsal of link loss.
:::

:::warning Common pitfalls
- Building hybrid links before fixing CIDR overlaps, then discovering that peering and transit attachments refuse the ranges.
- Treating the private link as a trust boundary and allowing broad factory to cloud traffic by default.
- Copying long lived access keys to on premises servers instead of using roles with temporary credentials.
- Monitoring only the AWS side, so the first sign of a site problem is a cloud alarm with no local context.
- Placing latency sensitive control workloads in the cloud with no behaviour defined for a WAN outage.
:::

:::exam-lens Exam focus
- Choose VPN for speed and backup, Direct Connect for steady predictable bandwidth, transit gateway for scale.
- Plan non overlapping CIDR ranges before connecting anything.
- Federate human identity through Identity Center and give workloads roles with temporary credentials.
- Segment hybrid traffic deliberately and resolve hybrid DNS consistently.
- Operate both sides with shared logging, patching and a rehearsed link failure behaviour.
:::

## Summary

- VPN is quick and internet based, Direct Connect is private and predictable.
- A transit gateway hub scales many VPCs and sites with segmented route tables.
- Hybrid links carry traffic, they do not grant trust by themselves.
- People federate through Identity Center, workloads use roles.
- Every workload needs a defined behaviour when the link fails.
