---
id: sap-l-1.4c
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.4]
lang: en
title: "Connectivity at scale: Transit Gateway, PrivateLink and hub and spoke design"
summary: "['Transit Gateway is a hub router with segmented route tables.', 'Peering connects pairs only and never routes transitively.', 'PrivateLink gives private provider consumer access through endpoints.', 'Gateway endpoints serve S3 and DynamoDB through route tables.', 'Route table design decides who can reach whom in a hub network.']"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
    title: "How AWS Transit Gateway works (Amazon VPC)"
    checked: 2026-12-10
    expect: ["transit gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts (Amazon VPC)"
    checked: 2026-12-10
    expect: ["privatelink"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
    title: "VPC endpoints and PrivateLink concepts (Amazon VPC)"
    checked: 2026-12-10
    expect: ["vpc endpoints", "privatelink"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is Direct Connect (AWS)"
    checked: 2026-12-10
    expect: ["direct connect"]
  - url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
    title: "AWS Resource Access Manager (AWS)"
    checked: 2026-12-10
    expect: ["resource access manager", "ram"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A group grows to 40 VPCs across three accounts. Engineers add VPC peering connections by hand until nobody can draw the network, some pairs of VPCs cannot talk because peering is not transitive, and a shared reporting database must be reachable from every VPC without exposing it publicly. You need a hub design that scales, segments accounts, and offers private service access from many networks.

## What you need to know

### Transit Gateway as the regional hub router

AWS Transit Gateway is a regional virtual router that attaches VPCs, VPN connections, Direct Connect gateways and Connect attachments, and routes between them using transit gateway route tables. Each attachment associates with one route table, and routes can be propagated from VPC route tables or added statically. Multiple route tables create segmentation similar to virtual routing tables, so production attachments can be isolated from development attachments on the same hub. A single hub replaces the mesh of peering connections, each spoke needs one attachment, and route changes happen in one place. Attachments work across accounts when the gateway is shared through AWS Resource Access Manager, which is how a central network account serves workload accounts.

Transit Gateway is not free of design work. ECMP and MTU behaviour, appliance mode for symmetric inspection through stateful appliances, and route propagation scope must be designed rather than accepted from defaults. Routes propagate only where intended, and a default route table that connects everything to everything recreates flat networking with a hub label. Cross Region inter Region peering connects transit gateways in different Regions over the AWS backbone. The exam contrasts this hub model with peering: peering is a direct pair link with no transitive routing, while a transit gateway provides transitive hub routing with central route governance.

### VPC peering limits and when peering still fits

A VPC peering connection joins two VPCs so their instances can communicate over private addresses as if on one network. Each side manages its own routes, only one peering connection exists per pair, and there is no transitivity: VPC A peered to a hub VPC cannot reach a third VPC through that hub unless the third is separately peered. Edge routed paths such as internet gateways and NAT in a peered VPC are not supported through the peering link. Peering still fits a small number of stable pairs, such as two VPCs owned by one team with a direct traffic need and no hub governance requirement.

The failure mode in the scenario is governance at scale. Forty VPCs imply hundreds of possible pairs, route tables in every VPC must be maintained by hand, and non transitive surprises appear during incidents. That is the point at which a transit gateway earns its cost and its route table complexity. A correct exam answer names the deciding factors: number of VPCs, need for transitive routing, segmentation requirement, and who owns route changes. Choosing peering for a large estate because it is simpler per link ignores the quadratic growth of links and route edits.

### PrivateLink for private service access from many networks

PrivateLink exposes a service behind a VPC endpoint service backed by elastic network interfaces in provider subnets, and consumers create interface VPC endpoints in their own VPCs that target that service. Traffic stays on the AWS backbone between consumer and provider without internet traversal, public IPs or NAT paths. The same mechanism serves AWS services and third party services, including a shared accounting service or a load balancer based internal application that a SaaS provider fronts through PrivateLink. Endpoint policies and security groups on the endpoint interfaces control which principals and ports may connect.

PrivateLink solves provider consumer access, which is a different shape from hub routing. With PrivateLink, every consumer VPC creates its own endpoint, the provider does not route consumer networks, and DNS names resolve to endpoint addresses in the consumer VPC. This suits SaaS access, shared internal services offered to many VPCs, and regulated access where traffic must never traverse the internet. Gateway endpoints for Amazon S3 and DynamoDB are the simpler sibling mechanism: a route table entry sends service traffic through the gateway endpoint within the AWS network, with no endpoint network interfaces or hourly endpoint cost pattern of interface endpoints. Confusing gateway endpoints with interface endpoints, or either with transit routing, is a standard exam trap.

## How it works in practice

Attach spoke VPCs to a network account transit gateway with segmented route tables, and publish the shared database service through PrivateLink for consumer VPCs that must not route to the hub. The command block creates the transit gateway VPC attachment.

```bash
aws ec2 create-transit-gateway-vpc-attachment \
  --transit-gateway-id tgw-0123456789abcdef0 \
  --vpc-id vpc-0123456789abcdef0 \
  --subnet-ids subnet-111aaa,subnet-222bbb \
  --options ApplianceModeSupport=disable
```

Step 1: create the transit gateway in the network account and share it with workload accounts through Resource Access Manager. Decide the route table segmentation first: production, non production and shared services tables, with associations per attachment and propagation only where the design intends reachability.

Step 2: attach each spoke VPC in at least one subnet per zone it serves, set appliance mode deliberately where inspection requires symmetric routing, and add the spoke routes to the transit gateway in each VPC route table with the most specific prefixes first.

Step 3: replace the manual peering mesh. Keep a peering connection only for a documented direct pair need, and remove stale peering routes so old paths cannot bypass hub segmentation.

Step 4: publish the shared database service as an endpoint service. Create interface endpoints in consumer VPCs with endpoint policies limited to the consumer accounts, and verify from a consumer instance that the service resolves privately with no internet route involved.

### Comparison

| Mechanism | Topology | Choose it when |
| --- | --- | --- |
| VPC peering | Direct pair, no transitivity | Few stable VPC pairs with one direct need |
| Transit Gateway | Hub and spoke with route tables | Many VPCs need transitive segmented routing |
| PrivateLink interface endpoint | Provider service to many consumer VPCs | Private SaaS or shared service access without routing |
| Gateway endpoint for S3 and DynamoDB | Route table entry to two AWS services | S3 or DynamoDB traffic must stay off internet paths |
| Direct Connect or VPN attachment | On premises networks join the hub | Hybrid sites need hub routing like VPCs |

The table is the decision shortcut for this lesson. Read the scenario back against it and name the row that matches the constraint stated in the ticket, not the row that sounds most familiar.

## Common pitfalls

- Assuming peering is transitive and routing spoke to spoke traffic through a peered hub VPC.
- Putting every attachment in one default transit gateway route table, which connects everything to everything.
- Building interface endpoints where a gateway endpoint for S3 would satisfy the requirement with a route entry.
- Sharing a transit gateway without route segmentation between production and non production accounts.
- Forgetting one subnet per zone in a transit gateway attachment, which breaks zone local reachability.

## Exam focus

- Use Transit Gateway where many VPCs need transitive routing with central segmentation.
- Reserve peering for a small number of direct pairs and state its non transitive limit.
- Use PrivateLink to offer a service privately to many consumer VPCs without hub routing.
- Use gateway endpoints for S3 and DynamoDB service traffic inside VPC route tables.
- Design transit gateway route tables as the network policy, not as an afterthought.

## Summary

- Transit Gateway is a hub router with segmented route tables.
- Peering connects pairs only and never routes transitively.
- PrivateLink gives private provider consumer access through endpoints.
- Gateway endpoints serve S3 and DynamoDB through route tables.
- Route table design decides who can reach whom in a hub network.
