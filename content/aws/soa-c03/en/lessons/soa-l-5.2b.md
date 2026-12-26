---
id: soa-l-5.2b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.2]
lang: en
title: "Configuring Route 53 Resolver endpoints, forwarding rules and public DNS query logging"
summary: "Resolve names between on-premises networks and VPCs with Resolver inbound and outbound endpoints and forwarding rules, and log public DNS queries to CloudWatch Logs."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resolver.html
    title: "Resolving DNS queries between VPCs and your network"
    checked: 2026-12-08
    expect: ["Inbound Resolver endpoints", "Outbound Resolver endpoints"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/query-logs.html
    title: "Public DNS query logging"
    checked: 2026-12-08
    expect: ["Public DNS query logging", "CloudWatch Logs"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resolver-dns-firewall-overview.html
    title: "How Resolver DNS Firewall works"
    checked: 2026-12-08
    expect: ["DNS Firewall", "associate"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A company connects its data center to a VPC with a VPN. Developers in the cloud cannot resolve the hostnames of the on-premises ERP system, and the on-premises servers cannot resolve the names of the private database in the VPC. The network team also needs to know which names the cloud workloads query, because a security review asked for DNS evidence for the last thirty days. Your change window is next Tuesday. You must set up name resolution in both directions and turn on query logging for the public zone that the review named.

This lesson covers the DNS part of hybrid networking that the exam places under Domain 5.2. Route 53 Resolver answers DNS queries for VPCs. Inbound endpoints let on-premises clients query the VPC resolver. Outbound endpoints and forwarding rules let the VPC send queries for chosen domains to on-premises DNS servers. Query logging records the queries that Route 53 answers for a public hosted zone.
:::

## What you need to know

### Route 53 Resolver and the VPC resolver

Every VPC has a built-in resolver that answers DNS queries for resources inside the VPC and for public names. Route 53 Resolver is the service behind that resolver. You do not need to run DNS servers in the VPC to resolve private hosted zones that are associated with the VPC. For names outside the VPC, you need resolver endpoints and rules when the authoritative DNS server is on-premises.

The resolver handles two directions. A query from on-premises to a name in AWS is an inbound query. A query from AWS to an on-premises name is an outbound query. Each direction needs its own endpoint type.

### Inbound and outbound endpoints

The Resolver documentation defines the two endpoint types. Inbound Resolver endpoints allow DNS queries to your VPC from your on-premises network or from another VPC. The on-premises DNS server forwards its queries for AWS names to the inbound endpoint IP addresses. Outbound Resolver endpoints allow DNS queries from your VPC to your on-premises network or another VPC. The endpoint sends the queries out to the target DNS servers.

Each endpoint is placed in subnets, and it has IP addresses in those subnets. The example in this lesson uses two subnets in different Availability Zones. Each endpoint uses a security group, and that group must allow DNS traffic on port 53 in the direction you use. Check the Resolver documentation for the exact requirements.

### Forwarding rules

A Resolver rule for forwarding tells the outbound endpoint which domain to send to which target IP addresses. The documentation says resolver rules let you create one forwarding rule for each domain name, and specify the domain for which you want to forward DNS queries. The rule is associated with the VPC, so every resource in that VPC follows the rule. A rule for `corp.example.com` sends queries for that domain to the on-premises DNS servers. Queries for other names follow the normal VPC resolution.

A common failure is a missing rule. The on-premises name then resolves to the public DNS answer, or to no answer at all. The test is to query the name from an instance in the VPC, then check the rule and the association.

### Public DNS query logging

Route 53 query logging records the DNS queries that Route 53 responds to for a hosted zone. The public DNS query logging page says that, after you configure query logging, Route 53 sends the logs to CloudWatch Logs. You read the logs with CloudWatch Logs tools, and you can change the retention period and export logs to Amazon S3. The page also says that query logs contain only the queries that DNS resolvers send to Route 53, so they do not show every query a workload makes.

The logs show the query name, the query type, and the response code, such as NoError or ServFail. They are evidence for the review. They do not show the client's full path through a cache.

### Resolver DNS Firewall

Resolver DNS Firewall is a separate control that filters outbound DNS queries from a VPC by domain name. You group domain lists and rules into rule groups and associate the rule group with the VPC. The DNS Firewall page describes the association step. A DNS Firewall rule group does nothing until it is associated with a VPC.

### Comparison

| Need | Feature | Direction | Where it runs |
|---|---|---|---|
| On-premises clients resolve AWS private names | Inbound endpoint | On-premises to VPC | Subnets in the VPC |
| VPC resources resolve on-premises names | Outbound endpoint with forwarding rule | VPC to on-premises | Subnets in the VPC |
| Evidence of public queries | Public DNS query logging | Route 53 responses | CloudWatch Logs |
| Filter outbound DNS by domain | Resolver DNS Firewall | VPC to internet | Rule group on the VPC |

## How it works in practice

Create an inbound endpoint and an outbound endpoint in two subnets in different Availability Zones. The commands below use placeholder subnet and security group IDs. The creator request ID must be unique for each request.

```bash
aws route53resolver create-resolver-endpoint \
  --creator-request-id inbound-2026-12-10 \
  --security-group-ids sg-0dns0example \
  --direction INBOUND \
  --ip-addresses SubnetId=subnet-0a0example,Ip=10.10.1.10 SubnetId=subnet-0b0example,Ip=10.10.2.10

aws route53resolver create-resolver-endpoint \
  --creator-request-id outbound-2026-12-10 \
  --security-group-ids sg-0dns0example \
  --direction OUTBOUND \
  --ip-addresses SubnetId=subnet-0a0example SubnetId=subnet-0b0example
```

The outbound endpoint does not need fixed IP addresses in the command above, so Route 53 Resolver assigns them. Record the endpoint IDs from the output, because the forwarding rule uses the outbound endpoint.

Next, create a forwarding rule for the on-premises domain. The target IP address is the on-premises DNS server.

```bash
aws route53resolver create-resolver-rule \
  --creator-request-id rule-corp-2026-12-10 \
  --rule-type FORWARD \
  --domain-name corp.example.com \
  --target-ips Ip=192.168.50.2,Port=53 \
  --resolver-endpoint-id rslvr-out-0example \
  --name corp-example-forward

aws route53resolver associate-resolver-rule \
  --resolver-rule-id rslvr-rr-0example \
  --vpc-id vpc-0app0example
```

The rule takes effect for the VPC after the association. Test from an instance in that VPC with `dig` against the on-premises name, and confirm that the answer comes from the on-premises server.

Finally, turn on public query logging for the zone named in the review. Create a CloudWatch Logs log group for the logs, then create the query logging configuration with the hosted zone ID and the log group ARN. Check the exact Region requirement in the query logging page before you apply it in production.

```bash
aws route53 create-query-logging-config \
  --hosted-zone-id Z0EXAMPLE123456 \
  --cloud-watch-logs-log-group-arn arn:aws:logs:us-east-1:111122223333:log-group:/aws/route53/shop.example.com
```

Keep the output of the forwarding test and the list of endpoint IDs in the change record. Do not paste the on-premises IP addresses into a public document.

```oca-lab
{
  "id": "soa-52b-resolver-path-branch",
  "type": "branch",
  "title": "Follow the DNS query path",
  "prompt": "Choose the next administrative check from the resolver evidence.",
  "start": "vpc-query",
  "nodes": {
    "vpc-query": {
      "prompt": "A VPC workload resolves public names, but lookup of files.corp.example fails. The VPC has an outbound Resolver endpoint and a rule for corp.example. What should you verify first?",
      "choices": [
        {
          "label": "Replace the VPC resolver with a new inbound endpoint because private names require inbound forwarding.",
          "verdict": "avoid",
          "outcome": "The proposed endpoint direction does not fit the query source and destination.",
          "explain": "The query originates from a VPC workload and must go to on-premises DNS. An outbound endpoint and a matching forwarding rule serve that direction; an inbound endpoint receives queries sent into the VPC from external networks."
        },
        {
          "label": "Confirm that the forwarding rule is associated with this VPC and that its target IPs are the approved on-premises DNS servers.",
          "verdict": "best",
          "outcome": "The check tests whether this VPC sends the matching suffix to the intended resolvers.",
          "explain": "Public resolution demonstrates that the VPC resolver is available. The failure is specific to the corporate suffix, so rule association and target addresses are the relevant administrative evidence.",
          "next": "return-path"
        }
      ]
    },
    "return-path": {
      "prompt": "The rule is associated and names the correct DNS servers, but query logs show no response before timeout. What evidence should be checked next?",
      "choices": [
        {
          "label": "Check the endpoint security group, network reachability, and on-premises DNS response path for the configured target addresses.",
          "verdict": "best",
          "outcome": "The investigation now covers delivery and return of the forwarded query.",
          "explain": "A correct rule establishes the intended forwarding decision but does not prove that packets reach the target or that replies can return. Compare endpoint configuration and both sides of the network path with the timeout window."
        },
        {
          "label": "Add a second identical forwarding rule and assume duplicate rules will repair the missing response.",
          "verdict": "avoid",
          "outcome": "Rule duplication does not explain the absent reply.",
          "explain": "The existing matching rule is associated and targets the expected servers. The remaining evidence concerns transport or server response, so another equivalent rule adds ambiguity without testing the failed leg."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using an inbound endpoint for VPC-to-on-premises queries.** Inbound is for queries that arrive at the VPC. Outbound with a forwarding rule is for queries that leave.
- **Creating the forwarding rule and forgetting the association.** A rule that is not associated with the VPC has no effect on that VPC.
- **Blocking port 53 in the endpoint security group.** Allow port 53 in the direction of the queries you need.
- **Expecting query logs to show every DNS query.** Public query logging records the queries that resolvers send to Route 53 for the zone.
- **Creating a DNS Firewall rule group without associating it.** The rule group filters nothing until it is associated with the VPC.
- **Testing from outside the VPC.** A forwarding rule applies to queries from resources in the associated VPC, so test from inside it.
:::

:::predict A VPC workload resolves public names, but corp.example queries time out. The forwarding rule is associated with the VPC and lists the correct on-premises DNS IPs. What should you investigate next?
Check the outbound endpoint security group, network path to the target addresses, and whether the on-premises DNS servers return replies. The rule selects the destination but does not prove that the query and response can traverse the path.
:::

:::exam-lens Exam focus
- Choose inbound endpoints for on-premises clients that query AWS names, and outbound endpoints with forwarding rules for VPC clients that query on-premises names.
- Explain why a forwarding rule must be associated with the VPC.
- Know that public DNS query logging sends logs to CloudWatch Logs and that the logs show queries that resolvers send to Route 53.
- Distinguish Resolver DNS Firewall (filters by domain name) from query logging (records queries).
- Troubleshoot a name that does not resolve by checking the direction, the forwarding rule, its association and the endpoint security group.
:::

## Summary

- Route 53 Resolver answers DNS queries for VPCs. Inbound endpoints receive queries from on-premises. Outbound endpoints send queries from the VPC.
- A forwarding rule sends one domain to chosen target DNS servers, and it must be associated with the VPC.
- Endpoints need subnets in the VPC and a security group that allows DNS on port 53.
- Public DNS query logging sends query logs to CloudWatch Logs, where you can read them and set retention.
- Resolver DNS Firewall filters DNS queries by domain name after you associate its rule group with the VPC.
