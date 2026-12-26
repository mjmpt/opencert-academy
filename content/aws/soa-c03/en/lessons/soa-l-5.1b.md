---
id: soa-l-5.1b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.1]
lang: en
title: "Private connectivity with VPC endpoints, AWS PrivateLink and VPC peering"
summary: "Gateway and interface endpoints, PrivateLink for services, and VPC peering routes, so that traffic stays on the AWS network and does not cross the internet."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints.html
    title: "Access AWS services through AWS PrivateLink and VPC endpoints"
    checked: 2026-12-08
    expect: ["Gateway endpoints do not use AWS PrivateLink", "PrivateLink"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-08
    expect: ["PrivateLink", "endpoint"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/what-is-vpc-peering.html
    title: "What is VPC peering?"
    checked: 2026-12-08
    expect: ["VPC peering connection", "private IPv4"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
An application in a private subnet reads objects from an S3 bucket and writes messages to an SQS queue. Every call goes through the NAT gateway, and the monthly data processing charge is higher than the compute bill. A second problem appears after a company merger: the billing service in another VPC must call the orders API, and the security team refuses to open the internet path between the two VPCs. Your change window is a Thursday night. You must keep the traffic private, reduce the NAT traffic, and connect the two VPCs with the smallest possible path.

This lesson covers the private connectivity options in Domain 5.1. VPC endpoints give private access to AWS services and to services that other accounts publish. VPC peering connects two VPCs directly. The exam often offers all three options in one question, and the right answer depends on the destination: an AWS service, a service you or a partner publishes, or another VPC.
:::

## What you need to know

### Gateway and interface endpoints

A VPC endpoint lets resources in a VPC reach a supported service without an internet gateway, NAT device, or VPN connection. There are two main types. A gateway endpoint is a route target. It supports Amazon S3 and DynamoDB. You add a route to the route table, and the traffic to that service goes through the endpoint. The documentation states that gateway endpoints do not use AWS PrivateLink, which is a distinction the exam tests.

An interface endpoint creates elastic network interfaces in your subnets with private IP addresses. Traffic to the service uses those addresses. Interface endpoints use AWS PrivateLink. They work for many AWS services and for services that other accounts offer. A Gateway Load Balancer endpoint is a third type, used to send traffic through a fleet of virtual appliances.

For an S3 workload in a private subnet, a gateway endpoint keeps S3 traffic off the NAT gateway, which can reduce the NAT data processing volume. The team still needs an endpoint policy and a bucket policy that name the endpoint or the VPC, if the policy must restrict access.

### PrivateLink for services

AWS PrivateLink connects a consumer VPC to an endpoint service that a provider publishes. The consumer creates an interface endpoint, and the provider's service sits behind a load balancer on the provider side. The provider owns the service, and the consumer owns the endpoint. The consumer reaches the service through the endpoint's private IP addresses in its own subnets. The concepts page describes this consumer and provider model.

### VPC peering

A VPC peering connection is a networking connection between two VPCs. It lets you route traffic between them with private IPv4 or IPv6 addresses. The peering documentation describes the connection as a way to route traffic between two VPCs. You must still add routes in each VPC's route table that point to the peering connection, and you must allow the traffic in the security groups and network ACLs.

Peering does not replace the route table. A connection that exists but has no route does not carry traffic. Check the route, the security group, and the network ACL in both VPCs.

### Choosing the option

| Destination | Option | Routing change | Notes |
|---|---|---|---|
| S3 or DynamoDB | Gateway endpoint | Route to the endpoint in the route table | No NAT for that traffic |
| Other AWS services | Interface endpoint | Private DNS and endpoint security group | Uses PrivateLink |
| A service another account publishes | Interface endpoint to an endpoint service | Private DNS and endpoint security group | Consumer and provider model |
| Another VPC you control | VPC peering | Route to the peering connection in both VPCs | Direct connection between two VPCs |

## How it works in practice

Create a gateway endpoint for S3 in the application VPC, and associate it with the private route table. Replace the IDs with your own values.

```bash
aws ec2 create-vpc-endpoint \
  --vpc-id vpc-0app0example \
  --vpc-endpoint-type Gateway \
  --service-name com.amazonaws.us-east-1.s3 \
  --route-table-ids rtb-0app0example
```

The command adds a prefix list route for S3 to the route table. Check the route table after creation, and confirm that the S3 traffic now uses the endpoint. The default route to the NAT gateway stays in place for other internet traffic.

Next, connect the billing VPC and the orders VPC with peering. Plan the CIDR ranges first, because overlapping ranges make the routes ambiguous. Request the connection from the billing VPC, then accept it from the orders VPC.

```bash
aws ec2 create-vpc-peering-connection \
  --vpc-id vpc-0billing0example \
  --peer-vpc-id vpc-0orders0example

aws ec2 accept-vpc-peering-connection \
  --vpc-peering-connection-id pcx-0example
```

Add a route in each VPC's route table that sends the other VPC's CIDR to the peering connection. Run the command once for each route table.

```bash
aws ec2 create-route \
  --route-table-id rtb-0billing0example \
  --destination-cidr-block 10.20.0.0/16 \
  --vpc-peering-connection-id pcx-0example
```

Then add the mirror route in the orders VPC for the billing CIDR, and open the orders API port in the orders security group from the billing security group or the billing CIDR.

Finally, test each path. From the application instance, call the S3 bucket and confirm the traffic does not use the NAT gateway. From the billing instance, call the orders API over its private address. Keep the output of each test in the change record.

:::warning Common pitfalls
- **Treating a gateway endpoint like an interface endpoint.** A gateway endpoint is a route target for S3 and DynamoDB. It does not use PrivateLink and does not have private IP addresses in your subnet.
- **Expecting peering to work with overlapping CIDR ranges.** Overlapping ranges make the routes ambiguous, so plan the ranges before you connect the VPCs.
- **Creating the peering connection and forgetting the routes.** A connection with no route carries no traffic.
- **Opening the security group to the whole internet to fix a peering test.** Open the source VPC CIDR or the security group that the traffic comes from.
- **Ignoring the endpoint policy.** An endpoint policy can limit which buckets or actions the endpoint allows. Check it when the requirement names specific resources.
- **Using peering to share a service with many VPCs.** PrivateLink is designed for service access. Peering is a network connection, and it does not give a single published service to many consumers.
:::

:::predict A private S3 request resolves to a public address and the endpoint policy allows the bucket. The route table has no gateway endpoint prefix-list route. What should you verify?
Verify that the workload uses the expected VPC DNS behavior and that the S3 gateway endpoint is associated with this subnet's route table. The missing route association explains why the request does not use the gateway endpoint; an allowed endpoint policy alone does not steer traffic.
:::

:::exam-lens Exam focus
- Choose a gateway endpoint for S3 and DynamoDB from a private subnet, and know that it does not use PrivateLink.
- Choose an interface endpoint or PrivateLink when the destination is an AWS service or a service another account publishes.
- Choose VPC peering to connect two VPCs directly, and remember that routes in both route tables are required.
- Recognize that overlapping CIDR ranges prevent peering.
- Explain how a private path reduces traffic through a NAT gateway.
:::

## Summary

- Gateway endpoints support S3 and DynamoDB, use a route table entry, and do not use AWS PrivateLink.
- Interface endpoints use PrivateLink and private IP addresses in your subnets. They reach AWS services and services other accounts publish.
- PrivateLink follows a consumer and provider model.
- VPC peering connects two VPCs with private addresses. Routes in both VPCs are required.
- Test each private path and keep the evidence in the change record.
