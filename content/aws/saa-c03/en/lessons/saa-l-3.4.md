---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: en
title: "Network architecture design: VPC layout, IP addressing, routing, peering and Transit Gateway"
summary: "Plan address space and trace traffic in both directions across a VPC peering connection or Transit Gateway."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A shared service works from one VPC and fails from another
A retailer adds VPCs for a new application and a test environment. Both must reach an existing internal billing service, while the two environments remain isolated from each other. When the test app moves to a new subnet, DNS still resolves the billing endpoint, but the client cannot complete its request. The change ticket asks for a scalable connection design and proof that return traffic reaches the application.
:::

## Reserve address space before creating attachments

Choose nonoverlapping CIDR blocks across the connected VPCs and the on-premises networks you intend to route to. Use Amazon VPC IP Address Manager or a centrally maintained plan to track allocation and growth. A subnet belongs to one AZ. Split each tier across distinct AZs when it must survive an AZ outage, and allow address space for scaling, load balancer interfaces, VPC endpoints and deployments that temporarily run two versions. Record the private subnets needed for each tier and make the expected route table explicit.

A public subnet has a route to an internet gateway for internet traffic. An instance also needs a suitable address and appropriate network controls to communicate with an external peer. A private subnet can reach allowed external IPv4 destinations using a NAT gateway if the route and egress design require it. A database subnet can use a separate route table restricted to its required networks. For standard AWS IPv4 subnet allocation, AWS reserves the first four addresses and the last address in each subnet. An IPv4 /26 contains 64 addresses, of which 59 can be assigned. The number of available interface addresses can govern a rollout even when enough instance quota is available.

For the retailer, choose `10.40.0.0/16` for the application VPC and `10.60.0.0/16` for billing. Reserve a distinct block for test. Carve out the application subnets in a way that leaves room for future tiers. Document which owner controls each address range and which sets can appear in the shared routing hub. An overlapping range may have been harmless when two VPCs were isolated. Once the teams connect them, a route cannot reliably identify which one owns the destination range. Plan a renumbering or service-level access before relying on any overlapping CIDRs for a hub attachment.

The exercise adapts the reserved address rule from the [AWS subnet sizing guide](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html). The private subnet and release plan are illustrative. No AWS resources are provisioned.

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "Check the address capacity of an AWS subnet",
  "prompt": "The release uses 10.40.10.0/26 as a standard AWS IPv4 subnet. Calculate how many addresses can be assigned and the usable interval.",
  "trademark": "Amazon VPC and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"Assignable IPv4 addresses","answer":"59","explain":"The /26 contains 64 addresses. AWS reserves the first four and the last one, leaving 59."},
    {"field":"first","label":"First assignable IPv4 address","answer":"10.40.10.4","explain":"The addresses ending in .0, .1, .2 and .3 are reserved in this subnet."},
    {"field":"last","label":"Last assignable IPv4 address","answer":"10.40.10.62","explain":"The subnet ends at 10.40.10.63. AWS reserves that final address, leaving .62 as the last assignable address."}
  ]
}
```

If an AZ's subnet currently has 44 interfaces using addresses, the remaining 15 available addresses must cover both the new fleet and any concurrent interface creation. A change that adds 18 interfaces before deleting the old ones needs three more addresses than the subnet can supply. Adjust the placement or staged rollout before the change window. Use actual subnet availability and deployment sequencing in the verification report.

## Choose a connection model that fits the topology

| Requirement | Design | What to verify |
|---|---|---|
| Two VPCs need direct private traffic | VPC peering | Accepted peering and reciprocal route table entries |
| Many VPCs need a regional routing hub | AWS Transit Gateway | Subnet routes to the hub and the correct route tables and attachments on the hub |
| Application teams need one shared service while retaining separate networks | Consider AWS PrivateLink | Endpoint and service configuration without routing between the application VPCs' entire CIDR ranges |
| A VPC must reach two peers | Two distinct peerings, or a routing design built for transit | Which paths actually exist, especially where a peer would be the intermediary |

VPC peering is a one-to-one connection. If the application VPC peers with the billing VPC and the billing VPC peers with the test VPC, that does not create a route from the application VPC to the test VPC through billing. With a hub, an attachment is associated with a Transit Gateway route table. The associated table determines forwarding for traffic arriving from that attachment. Propagation controls where that attachment's routes are advertised to Transit Gateway route tables. These controls can differ. Use separate tables when production and test share some services but must not have general routes to each other.

For a VPC attachment, select attachment subnets in the AZs that need Transit Gateway connectivity. Check the source VPC subnet routes, the Transit Gateway route table associated with the source attachment, and the receiving VPC subnet routes needed to return traffic. A matching destination route on the originating subnet is one step. If the destination uses a different Transit Gateway route table for return traffic, it must contain the reverse destination. Test from each expected subnet because a route on a VPC's main route table may not match the table associated with a specific subnet.

## Inspect the subnet's routes without modifying them

The [AWS CLI route table example](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples) uses `describe-route-tables` to view route metadata. This read-only adaptation selects one existing sandbox route table and projects routes and subnet associations. Replace the illustrative route table ID and Region.

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

For the simulation, assume that the application subnet's table includes a route to `10.60.0.0/16` via Transit Gateway and another route to `0.0.0.0/0` for general egress. A packet to `10.60.20.15` matches the specific /16. AWS normally selects the longest prefix match. An even more specific route for `10.60.20.0/24` would take precedence and could redirect that service traffic. Review the route entry's state and target. If a subnet has no explicit association, check the VPC main route table as well. A table attached to a different subnet can look correct while the test endpoint still uses another table.

If the source subnet can route to billing but the billing subnet has no return route for `10.40.0.0/16`, a one-way route listing can appear correct while the connection times out. Inspect the route table in the billing VPC and the Transit Gateway table associated with its attachment. Draw a path for both directions and identify the association used on entry to the hub. Add any security rule verification only after confirming the path that the client actually takes. Keep a second checklist for service reachability if the name resolves to several addresses.

Start the acceptance test from a client in each intended application subnet. Resolve the service name, compare the destination with the route, and verify an expected billing request. When only the test subnet fails, compare its actual route association and return route with the working application subnet. Then check the security group rules and subnet network ACLs for the intended application traffic. Record the source subnet, destination address, interface or attachment, and successful application response. Verify that only the approved communication paths are available before closing the change.

:::exam-lens Trace how routes are selected in both directions
Address plans determine which networks can be connected. Peering connects a pair of VPCs, while Transit Gateway can provide a routing hub with segmentation. Follow the specific source subnet association through each destination lookup and then back to the client. Check subnet capacity separately from the reachability of a network route.
:::
