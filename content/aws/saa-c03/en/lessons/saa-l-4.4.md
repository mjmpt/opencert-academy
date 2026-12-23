---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: en
title: "Cost-optimized networks: NAT gateways, VPC endpoints, data transfer and CloudFront"
summary: "Trace billed data paths, select endpoint and egress designs, and verify savings without losing the availability the service requires."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/vpc/pricing/
    title: "Amazon VPC pricing"
    checked: 2026-12-23
    expect: ["regional nat gateway pricing", "data processing"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["no additional charge", "dynamodb"]
  - url: https://aws.amazon.com/privatelink/pricing/
    title: "AWS PrivateLink pricing"
    checked: 2026-12-23
    expect: ["interface endpoint pricing", "data processing"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html
    title: "AWS CLI reference: describe-vpc-endpoints"
    checked: 2026-12-23
    expect: ["vpcendpointtype", "routetableids"]
  - url: https://aws.amazon.com/cloudfront/pricing/
    title: "Amazon CloudFront pricing"
    checked: 2026-12-23
    expect: ["pay-as-you-go", "flat-rate"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing costs with AWS Cost Explorer"
    checked: 2026-12-23
    expect: ["cost explorer", "usage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Internal data movement appears on the network bill
A publisher runs render workers in three AZs. Workers read most of their video inputs from S3 in the same Region, and send results to a third-party service. The network report shows NAT processing and cross-AZ data transfer. The change ticket asks the team to remove unnecessary transit, keep egress working during an AZ outage and verify that the changes reduce the actual billed usage.
:::

## Trace bytes before changing the topology

Identify the traffic source, destination and next hop. The same bytes can produce a processing charge at a network service and a transfer charge across a boundary. For example, an S3 upload from a private worker that uses a NAT gateway can incur NAT processing even when the ordinary same-Region transfer has no charge. Routing the upload across AZs to a zonal NAT can add a separate charge. Tag the resources and break down Cost Explorer data by service, Region, usage type and time. Compare the billing picture with traffic observations and copy-job bytes, because an increase in input file sizes or a batch replay can resemble a topology regression.

| Traffic | Option to evaluate | Cost or availability point |
|---|---|---|
| EC2 worker to a supported S3 or DynamoDB endpoint in the Region | VPC gateway endpoint | Routes the eligible service traffic without NAT processing, with no additional gateway endpoint charge |
| Private access to another supported AWS service | Interface VPC endpoint | Check endpoint hours per AZ, processed bytes and data transfer |
| IPv4 egress to a partner's public service | Suitable NAT gateway or existing authorized egress | Verify NAT hours, processing, transfer and redundancy |
| Distribution of public, reusable assets | CloudFront with a suitable cache policy | Compare request and transfer usage, cache behavior and the applicable plan |
| Bulk traffic between on-premises and AWS | Direct Connect, VPN or another suitable transfer option | Compare connection costs, transfer volumes, redundant capacity and the delivery deadline |

A route to an S3 gateway endpoint applies to the route tables associated with it. The AWS-managed prefix list route can handle service traffic for the supported Region. Requests to other destinations can continue to use their existing route. Check the endpoint's permission policy and bucket permissions for the action the render worker needs. A gateway endpoint is suitable for the supported VPC source. Evaluate a different endpoint type if the requirement involves access from an on-premises network or another connection where gateway endpoints do not support the access path.

Interface endpoints can avoid a NAT traversal for supported API traffic and can meet a private-access requirement independently of cost. The [AWS PrivateLink pricing guide](https://aws.amazon.com/privatelink/pricing/) describes endpoint-hours per AZ and data processing. Deploying separate endpoints for many services across many VPCs can cost more than anticipated. Compare the number of endpoints and their AZ placements, bytes processed and any extra transfer charges with the baseline. Include dependency reachability and policy behavior rather than choosing an endpoint solely from its nominal data charge.

## Inspect the endpoint the render workers actually use

The [AWS CLI endpoint example](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples) provides `describe-vpc-endpoints` to view endpoints in a VPC. This read-only form selects the existing sandbox endpoint by ID and projects its service, type, state and associated route tables. Substitute the endpoint ID and owning Region.

```bash
aws ec2 describe-vpc-endpoints --region eu-west-1 \
  --vpc-endpoint-ids vpce-0123456789abcdef0 \
  --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' \
  --output json
```

This simulated projection shows the regional S3 gateway endpoint associated with two route tables. Compare those IDs with the table actually used by every worker subnet, including any association to the VPC main route table.

```json
{
  "Endpoint": "vpce-0123456789abcdef0",
  "Service": "com.amazonaws.eu-west-1.s3",
  "Type": "Gateway",
  "State": "available",
  "RouteTables": ["rtb-0123456789abcdef0", "rtb-0fedcba9876543210"]
}
```

Endpoint availability does not prove that the correct bucket access works, or that every application uses the expected AWS Region and route. Run a read of a known object from a worker in every supported AZ. Confirm route table association, expected authorization and record the successful retrieval. Compare NAT processing bytes with the old design over an equivalent render workload. Look for unexplained residual NAT usage from other services or transfer destinations before reporting savings.

## Keep the AZ recovery requirement in the cost model

A zonal NAT gateway can be placed in each AZ with private subnet routes to the local gateway. This avoids dependence on a single other AZ for egress and can avoid cross-AZ traffic to the NAT. A Regional NAT gateway can have one gateway ID and expand to workload AZs in automatic mode. AWS charges its hourly rate for each AZ where the Regional NAT gateway is configured, plus data processing and applicable transfer fees. One ID does not imply one hourly charge across three supported AZs.

Suppose the studio estimates an S3 gateway endpoint can redirect 8,000 GB of current NAT processing per month. Model the avoided NAT processing for those bytes and the remaining cross-AZ or internet path separately. If the partner service still requires NAT, NAT gateway-hours remain part of the design. Compare against a model that keeps the AZs independently usable, then test one worker in every AZ from both the S3 and partner paths. A savings estimate built around cutting egress to a single gateway can break the recovery goal.

A CloudFront distribution can reduce the number of public video preview requests reaching the origin. Analyze request volume, bytes served, cache hits, origin load and the chosen CloudFront pricing plan. Assign explicit owners for transfer between Regions and for private traffic crossing AZs. Determine whether each transfer supports a resilience, latency or data movement requirement before consolidating it. Measure the latest topology against both the original delivery deadline and the new cost report.

:::exam-lens Identify the billed hop and the required fault boundary
Use gateway endpoints for eligible S3 and DynamoDB traffic from the VPC. Compare interface endpoint charges with NAT and private connectivity requirements. A Regional NAT gateway simplifies the routing configuration and counts hours by supported AZ. Verify the full traffic path and availability before claiming overall savings.
:::

## Review the bill after the routing change

Before deployment, select two comparable hours of the render process. Record jobs completed, bytes retrieved from S3, NAT bytes and bytes sent to external APIs. Change the route for one worker subnet and repeat the same workload. Validate that the role can still read the approved assets and write the expected outputs. More completed jobs can raise total transfer charges even when route cost per job improves.

Check private endpoint access from a second AZ. During a failure drill, run the same read and write checks with a worker in the alternate subnet. If one fails, examine route table attachment and endpoint policy before shifting the remaining workloads. Review hourly charges and traffic after the change, then calculate the expected monthly amount with observed demand. If the invoice still shows NAT processing, identify flows to external APIs or package repositories that still follow the default route and account for those separately.
