---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: en
title: "Secure VPC design: subnets, security groups, network ACLs, NAT and endpoints"
summary: "Design a three-tier VPC and verify approved communication paths separately from network paths that should remain blocked."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A reporting application moves into private subnets
A retailer is replacing a single server with a public Application Load Balancer, private application targets and an isolated PostgreSQL tier. The change ticket permits customers to reach only the load balancer. Application targets must reach the database and S3. An operator must prove that the approved workflow functions and that direct access to private application and database resources remains restricted.
:::

## Define the expected network paths before writing rules

Create separate subnets for the load balancer, application and database tiers across the AZs needed for the availability objective. A public subnet has a route to an internet gateway for internet traffic. Internet access also depends on addressing and the network rules. Place only resources that require that public path there. Application targets can use private IP addresses behind the ALB. A database subnet can use an isolated route table when it needs internal VPC connectivity and no general internet path.

| Source | Destination | What the design permits |
|---|---|---|
| Customer clients | Public ALB listener | The HTTPS application entry point |
| ALB | Application targets | The expected application and health check traffic |
| Application targets | PostgreSQL endpoint | The database listener from the approved app tier |
| Application targets | S3 | Required object operations over the intended endpoint and using a scoped role |
| Reporting operator | Administrative interface | An approved access method using short-lived, audited permissions |

Use security groups to describe expected traffic between tiers. A database security group can allow the required PostgreSQL listener from the security group assigned to the application. This removes the need to update the database rule every time instances in private subnets change. Check the service protocol and port in the ticket before adding the rule. Also review outbound rules on the source. When traffic is permitted, security-group connection tracking allows corresponding response traffic. For a subnet network ACL, return traffic still needs rules in the appropriate direction because the ACL is stateless.

## Keep the subnet and resource enforcement roles distinct

A network ACL evaluates ordered rules at the subnet boundary. Use smaller rule numbers for cases that must be evaluated earlier, and check the first matching rule in both directions. The response to a client connection uses ports different from the service's listening port. If you use custom ACLs, account for the response path expected by the clients. A security group combines applicable allow rules for the resource and tracks matching traffic. The design can use both, with a broadly consistent subnet policy and precise resource permissions between groups.

Suppose the application can open a database connection from one AZ but not from another. Compare the source security groups, subnet ACLs and route associations in both AZs. Check who owns the database endpoint and which subnet holds the current writer. If the denial is from a documented database allowlist, update only the expected application group or subnet policy. Broadening all inbound rules can make the request work while exposing unrelated services. Preserve a clear record of the specific path that needed a correction.

## Choose a private service path or controlled egress

A gateway endpoint can route traffic from a VPC to supported services such as S3 and DynamoDB without requiring a NAT gateway for that traffic. Associate it with the relevant subnet route tables and confirm the worker uses the applicable Region and service endpoint. The workload still needs IAM and resource permissions. Use an interface endpoint when that is the supported private access method for a different service. Confirm the endpoint's network interfaces, DNS behavior, allowed callers and any applicable endpoint policy. A connected network is not proof of permission to read an object.

For outbound IPv4 connections to the internet, evaluate a zonal NAT gateway design or an eligible Regional NAT gateway. Ensure surviving AZs retain an approved egress path during failure. A private instance can then initiate traffic to an approved external service without requiring a public inbound address on the instance. For a workload that requires outbound-only IPv6 access, review the egress-only internet gateway routing for its IPv6 subnet and network rules. A database without an internet dependency can remain isolated. Give each application tier the specific egress it needs and verify dependent services rather than adding a broad default route automatically.

## Inspect an approved Reachability Analyzer result

The [AWS CLI Reachability Analyzer example](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples) distinguishes a successfully completed analysis from a path that is reachable. Its example result uses `ENI_SG_RULES_MISMATCH` when the selected security group rules do not allow the specified port. The following read-only adaptation queries an analysis for one sandbox path, such as a test application interface to a training database interface. Replace the illustrative analysis ID. Use the Region where the analysis ran.

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

This illustrative projection shows that the analysis finished and its modeled path was blocked. It does not show the state of the database listener or the outcome of an authenticated SQL query.

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

Follow up by inspecting the affected security group and comparing it with the ticket. Reachability Analyzer models the configured path. Perform a separate application verification from the approved test target after the policy change. A successful connection needs both a network path and a working, authorized service. Record which source and destination were analyzed, the chosen protocol and the result of a normal application connection. Use a second approved negative test to confirm the public subnet cannot open a direct database session. Test both while preserving the expected failure boundary.

:::exam-lens Distinguish routing, traffic filtering and application access
Route tables choose a next hop. Security groups and network ACLs control traffic in different scopes and handle return traffic differently. Endpoint paths and IAM policies address separate decisions about how to reach a service and what a principal may do when it gets there.
:::

## Test the return path during the rehearsal

Record a source, destination, protocol and destination port for each positive test. Include the client response path in the review of stateless subnet controls. A healthy forward flow with a dropped response looks like an unreachable service at the client. A private endpoint and a running application can both exist while a subnet control still prevents the expected request from succeeding.

Test the connection from the selected application instance after the configuration analysis. Verify that TLS negotiation succeeds with the intended service hostname and that the application receives the expected response from a permitted training request. If the application sees an authorization error, check the identity and endpoint policies. If it receives a timeout, review DNS resolution and the network path recorded for that source. Keep a test of the blocked edge-to-database route in the change record.

For deployment, change one tier at a time and keep the previous reviewed rules available. Check requests and load balancer target health after each change. A configuration that works in one AZ can still fail when an application request is handled in another AZ with a different subnet association.
