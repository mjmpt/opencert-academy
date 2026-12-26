---
id: sap-l-3.2b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-3.2]
lang: en
title: "Network cost architecture patterns: centralised egress, inspection and endpoint placement"
summary: "Blanket centralisation charges every flow for inspection few need. Gateway endpoints are the cheap correct path for S3 and DynamoDB. Interface endpoints cost hourly per zone plus processing. Flow classification is the core network cost architecture skill. Cost attribution proves whether the design rules survived contact with usage."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
    title: "How AWS Transit Gateway works (Amazon VPC)"
    checked: 2026-12-10
    expect: ["transit gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
    title: "NAT gateways (Amazon VPC)"
    checked: 2026-12-10
    expect: ["nat gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
    title: "VPC endpoints and PrivateLink concepts (Amazon VPC)"
    checked: 2026-12-10
    expect: ["vpc endpoints", "privatelink"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts (Amazon VPC)"
    checked: 2026-12-10
    expect: ["privatelink"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS)"
    checked: 2026-12-10
    expect: ["aws waf", "firewall manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A regulated group forces every VPC egress through a firewall in a central account. Latency and NAT processing cost climb, development teams complain that approved package downloads traverse three zones, and a later review finds S3 traffic was hairpinning through the inspection path as well. You need a network cost design that keeps mandatory inspection where policy requires it and stops paying transit tolls on traffic that should stay local or on AWS service paths.
:::

## What you need to know

### Centralised egress trade offs

Centralised inspection with a transit gateway hub and firewall or NAT in a shared services VPC gives one policy point, consistent logging and simpler audit. The costs are transit gateway data processing, NAT hourly and processing charges concentrated in zones that serve many spokes, cross zone transfer when spoke traffic hairpins to a distant inspection zone, and latency from added hops and appliance processing. Appliance mode on transit gateway attachments keeps return traffic through the same stateful appliance, which correctness requires and latency pays for. These costs scale with volume, so a central design that is cheap for control plane traffic can become the largest network line item for data plane traffic.

The design question is which flows truly require central inspection. Internet egress from production workloads, administrative paths and untrusted downloads usually do. AWS service traffic through endpoints does not need internet inspection. Intra VPC tier traffic does not need to leave for a firewall. Replication between known AWS destinations over the backbone follows its own policy. Segmenting flows by destination before routing them is the cost architecture skill, and it converts a blanket central path into targeted inspection with local paths preserved for everything else.

Inspection architecture also interacts with failure domains in ways cost reviews miss. A central firewall cluster sized for normal egress can become the bottleneck during a zone evacuation when surviving zones hairpin additional traffic through it, converting a zone event into an inspection capacity event. Sizing inspection paths for survivor load belongs in the same headroom analysis as compute capacity. Route table design errors are the quieter risk, where a more specific route sends endpoint traffic through the hub despite the intended endpoint path, and the bill reveals the mistake weeks later. Continuous verification through flow logs tagged by route outcome, plus cost alarms per VPC on transit and NAT processing, catches path regressions while they are still configuration defects rather than audit findings. DNS adds a third layer, because resolver rules that send AWS service names through on premises DNS can both leak queries and bypass endpoint paths. The mature network cost design therefore verifies paths empirically, alarms on path meters per VPC, and reviews inspection capacity under survivor scenarios, treating the data plane as a governed system rather than a static diagram.

### Endpoint placement as cost and policy design

Interface VPC endpoints charge per hour per endpoint per zone plus per GB data processing, so placing them in every zone of every VPC by default adds a fixed toll across the estate. Gateway endpoints for S3 and DynamoDB avoid that pattern with route table entries and are the correct default for those two services. PrivateLink endpoint services for internal applications follow provider consumer economics where the provider funds endpoint network interfaces. Endpoint policies can restrict which principals and resources a given endpoint may reach, which is a policy benefit that sometimes justifies interface endpoint cost for sensitive services such as KMS, STS and S3 control paths.

Placement follows traffic locality. An interface endpoint in a single zone serves instances in that zone privately, while clients in other zones reach it across zones or through their own endpoints depending on DNS and routing design. Duplicating endpoints per zone buys locality and zone failure tolerance at hourly cost. Centralising endpoints in a shared services VPC reached through a transit gateway reduces endpoint count and concentrates processing charges, with latency and transitive routing implications. The exam expects candidates to compare endpoint tolls against NAT processing and internet egress for the actual flows, rather than placing endpoints everywhere or nowhere on principle.

### Inspection design that respects traffic classes

A mature pattern classifies traffic into classes with different paths. AWS service traffic uses gateway or interface endpoints inside the VPC and never touches NAT or firewall inspection. Internet egress from production uses zonal NAT with central inspection only where the flow class demands it, or firewall endpoints in each zone where scale justifies them. East west traffic between tiers stays inside the VPC security groups. Administrative traffic goes through inspected jump paths. Hybrid traffic uses Direct Connect or VPN attachments to the transit gateway with route tables that segment each class.

Cloud WAN and Gateway Load Balancer based inspection insert appliances into defined paths, which helps when third party inspection features are mandatory. Route53 Resolver DNS firewall rules can block known malicious domains before connection attempts, reducing egress attempts cheaply. Cost observability verifies the design: NAT processed GB by subnet, transit gateway processing, endpoint processing and inter AZ volumes are each tagged or attributable so regressions are visible per VPC. The professional answer balances a mandatory inspection requirement against flow classification, and proves with cost data that only the flows policy cares about pay the transit toll.

## How it works in practice

Classify flows, keep AWS service traffic on endpoints, and inspect only the egress classes policy requires. The command block creates an interface endpoint for a sensitive service with a restrictive policy shape.

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Interface --service-name com.amazonaws.us-east-1.kms --subnet-ids subnet-111aaa,subnet-222bbb --security-group-ids sg-0123456789abcdef0 --region us-east-1
```

Step 1: classify flows by destination class: AWS services, internet egress, intra VPC tiers, hybrid sites, administrative paths. For each class record the required inspection, allowed path and meter that will be charged.

Step 2: move AWS service traffic onto gateway endpoints for S3 and DynamoDB everywhere, and interface endpoints only for services whose policy or privacy requires them, placed per zone where latency demands.

Step 3: keep zonal NAT for internet egress, route production egress through the inspection path the regulator requires, and remove S3 and DynamoDB traffic from that path completely. Confirm with flow logs that private subnet S3 calls no longer hit the NAT or firewall.

Step 4: instrument NAT processed GB, transit processing and endpoint processing per VPC with cost tags, alarm on growth, and review the central path quarterly as traffic classes change with new services.

### Comparison

| Traffic class | Recommended path | Cost reason |
| --- | --- | --- |
| S3 and DynamoDB from private subnets | Gateway VPC endpoint | No endpoint hourly toll and no NAT processing |
| Sensitive AWS service control paths | Interface endpoint with policy | Privacy and policy justify hourly plus processing |
| Production internet egress | Zonal NAT, inspected where required | Pays processing only on egress class |
| East west tier traffic | Inside VPC security groups | No transit or inspection toll |
| Hybrid replication over leased line | Direct Connect attachment | Transfer treatment differs from internet egress |

:::predict A central inspection VPC handles most outbound traffic, but the bill shows high NAT processing and repeated S3 access from private workloads. What should the network team assess first?
Separate required internet egress from service traffic, quantify each flow and its path, and assess gateway endpoints for S3 where appropriate. Keep inspection for flows that need it, then compare the revised data path and measured processing volume before changing shared routing.
:::

:::warning Common pitfalls
- Forcing all traffic including AWS service calls through central inspection.
- Placing interface endpoints in every zone of every VPC without a flow need.
- Saving NAT hourly cost with one shared gateway and paying more in cross zone transfer.
- Inspecting S3 traffic through firewalls that add latency and processing cost.
- Centralising egress with no per VPC cost attribution to prove which flow pays.
:::

:::exam-lens Exam focus
- Classify flows before choosing paths and inspection.
- Keep AWS service traffic on endpoints and off NAT paths.
- Pay interface endpoint tolls only where privacy or policy requires.
- Inspect mandated egress classes and leave local classes alone.
- Attribute NAT, transit and endpoint processing per VPC for review.
:::

## Summary

- Blanket centralisation charges every flow for inspection few need.
- Gateway endpoints are the cheap correct path for S3 and DynamoDB.
- Interface endpoints cost hourly per zone plus processing.
- Flow classification is the core network cost architecture skill.
- Cost attribution proves whether the design rules survived contact with usage.
