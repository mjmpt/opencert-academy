---
id: soa-l-5.1c
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.1]
lang: en
title: "Auditing network protection services in one account: Network Firewall, AWS WAF, Shield and DNS Firewall"
summary: "Which protection service filters which layer, how to audit each one in a single account, and how to keep the audit proportionate to the traffic and the cost."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/network-firewall/latest/developerguide/what-is-aws-network-firewall.html
    title: "What is AWS Network Firewall?"
    checked: 2026-12-08
    expect: ["Network Firewall", "stateful"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/what-is-aws-waf.html
    title: "What are AWS WAF, AWS Shield Advanced, and AWS Firewall Manager?"
    checked: 2026-12-08
    expect: ["AWS WAF", "web ACL"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resolver-dns-firewall-overview.html
    title: "How Resolver DNS Firewall works"
    checked: 2026-12-08
    expect: ["DNS Firewall", "domain list"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
An external audit asks the cloud team to show, for one production account, which network protection services are in place, what each one covers, and what gaps remain. The account has a public application load balancer, a VPC with outbound internet access, and a set of DNS queries from workloads. The auditor does not ask for a multi-account design. The team has two weeks and a limited budget. You must produce a single-account inventory, find the uncovered paths, and recommend the smallest change that closes the gaps that matter.

This lesson covers the protection services named in the Domain 5.1 task. Each service works at a different layer: AWS WAF filters web requests, AWS Network Firewall inspects traffic that moves through the VPC, Route 53 Resolver DNS Firewall filters DNS queries, and AWS Shield provides protection against distributed denial of service (DDoS) attacks. The exam tests whether you know which layer a control protects and whether it fits the traffic in the question.
:::

## What you need to know

### AWS WAF: web requests at the application edge

AWS WAF protects web applications by inspecting web requests. You create a web access control list (web ACL) and attach it to a supported resource, such as an Application Load Balancer, an Amazon CloudFront distribution, or an API. The web ACL holds rules that allow, block, or count requests based on their properties. The documentation says you can count matching requests first, to test a new rule, before you block them. Use count mode when a new rule might block real users.

WAF logs record the requests and the rules they matched. You can send these logs to CloudWatch Logs, to an Amazon S3 bucket, or to an Amazon Data Firehose delivery stream. Logs are the audit evidence that a rule works.

### AWS Shield: DDoS protection

AWS Shield provides protection against DDoS attacks. The WAF documentation describes AWS Shield Advanced as additional protection for applications that need it, on top of the web ACL. For the audit, state which resources are covered by Shield Advanced, and which rely on the standard protections that come with the service. Do not claim Shield Advanced coverage for a resource that is not in its protection list.

### AWS Network Firewall: inspection inside the VPC

AWS Network Firewall is a stateful, managed network firewall and intrusion detection and prevention service for a VPC. It inspects traffic that passes through it. You route the traffic for an egress path through the firewall endpoint, and the firewall applies rule groups. Use it when the requirement is to inspect outbound or east-west traffic at the VPC level, not only web requests.

The firewall needs its own subnets and route table changes. Plan the routing before you deploy, because a wrong route can stop all outbound traffic.

### Route 53 Resolver DNS Firewall: DNS queries

Resolver DNS Firewall controls access to sites and blocks DNS-level threats for DNS queries that leave a VPC through the Route 53 VPC Resolver. You group domain lists and rules into rule groups, and you associate the rule group with a VPC. The documentation says DNS Firewall filters on the domain name. It does not inspect the content of the traffic that follows. For rules that use a domain list, you can allow certain query types through, and you can customize the response to a blocked query.

### Choosing the layer

| Risk | Control | Layer | Audit evidence |
|---|---|---|---|
| Malicious web requests to the application | AWS WAF web ACL | Application (HTTP) | Web ACL rules, WAF logs |
| Large DDoS against an internet-facing resource | AWS Shield Advanced | Network and application | Protected resource list |
| Unwanted outbound or east-west traffic in the VPC | AWS Network Firewall | Network (VPC inspection) | Firewall rule groups, flow logs |
| Workloads resolving malicious domains | Resolver DNS Firewall | DNS | Rule group, query logs |

## How it works in practice

Inventory the protection services in the account and Region. These commands list web ACLs, firewalls, and DNS Firewall rule groups. The WAF command needs the scope, and the regional scope applies to load balancers and API gateways in the Region.

```bash
aws wafv2 list-web-acls --scope REGIONAL
aws networkfirewall list-firewalls
aws route53resolver list-firewall-rule-groups
```

Next, check the web ACL for the load balancer. The command below gets the web ACL associated with a resource ARN. Replace the ARN with the load balancer in your account.

```bash
aws wafv2 get-web-acl-for-resource \
  --resource-arn arn:aws:elasticloadbalancing:us-east-1:111122223333:loadbalancer/app/shop/0example
```

If the command returns no web ACL, the load balancer has no WAF protection. That result goes in the gap list, with the owner and the risk.

Then check the DNS Firewall association. The rule group must be associated with the VPC, not only created. Use the Resolver command to list the associations and confirm the VPC ID appears.

```bash
aws route53resolver list-firewall-rule-group-associations
```

Finally, write the report. Each row has the resource, the protection service, the layer, the evidence command, and the decision. A gap is a row with no service, a service in count mode for longer than the test period, or a service with no logs. Recommend one change per gap, and avoid a long list of new tools. Keep the audit to one account, as the requirement asks, and note that a multi-account view is a separate project.

Cost matters in the recommendation. Name the traffic that each service inspects, and choose the smallest layer that covers the risk. A firewall in the path of heavy internet traffic costs more to run than a web ACL on a single load balancer. Check the pricing page for the current charges before the decision, because pricing changes and this lesson does not state prices.

```oca-lab
{
  "id": "soa-531-protection-audit-branch",
  "type": "branch",
  "title": "Trace the protection control",
  "prompt": "Use the incident evidence to identify the control plane that should be reviewed first.",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "The audit ticket contains a request URI, a WAF block action, and a matching managed rule. The Network Firewall flow record shows the connection reached the inspection subnet. What should the administrator inspect first?",
      "choices": [
        {"label": "Review the web ACL rule match and its change history for the recorded URI.", "verdict": "best", "outcome": "The evidence points to an application request decision.", "explain": "The WAF record names a web ACL rule and a request URI. That evidence directly identifies the application layer decision and gives the reviewer a specific rule and event to compare with the approved change." , "next": "scope"},
        {"label": "Change the Network Firewall route because any blocked request must have failed at the VPC inspection layer.", "verdict": "avoid", "outcome": "A network route change is unsupported by this request evidence.", "explain": "The recorded flow reached the inspection subnet, while the WAF event records an explicit block and rule match. Changing routing would not address the documented web ACL decision and could affect unrelated traffic."}
      ]
    },
    "scope": {
      "prompt": "The rule history shows a new URI condition, while other requests to the same host succeed. What is the proportionate next action?",
      "choices": [
        {"label": "Compare the condition with the approved application requirement, then test a narrow rule adjustment in the change process and review its matched requests.", "verdict": "best", "outcome": "The correction is tied to the changed condition and observable evidence.", "explain": "A narrow comparison preserves the intended protection while checking the specific new condition against a valid request. The change record and subsequent WAF matches show whether the adjustment resolves this case."},
        {"label": "Disable the web ACL for the entire site until the audit closes.", "verdict": "avoid", "outcome": "The response removes unrelated request protections.", "explain": "The evidence isolates one condition and shows other requests succeed. Disabling the whole web ACL expands the impact and discards controls that have not been implicated."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using WAF for traffic that is not HTTP.** A web ACL inspects web requests. Use Network Firewall for VPC traffic inspection.
- **Leaving a new WAF rule in count mode forever.** Count mode is a test. Decide whether to block after the test.
- **Assuming DNS Firewall inspects content.** It filters DNS queries by domain name.
- **Creating a rule group and forgetting the VPC association.** The rule group has no effect until it is associated with the VPC.
- **Claiming Shield Advanced coverage without checking the protected resource list.** Audit the list, not the intent.
- **Deploying Network Firewall without planning the routes.** Traffic can stop if the route table points to the firewall endpoint in the wrong place.
:::

:::predict A request is recorded by WAF with a terminating block rule, while the Network Firewall flow record shows the connection reached the inspection subnet. Which service should the administrator review first?
Review the WAF rule match and its recent change against the request URI. The records identify an application-layer decision; a network route change is not supported by this evidence.
:::

:::exam-lens Exam focus
- Match each service to its layer: WAF for web requests, Network Firewall for VPC traffic inspection, DNS Firewall for DNS queries, Shield for DDoS protection.
- Audit a single account with inventory commands and keep the evidence for each control.
- Use count mode to test a WAF rule before you block traffic.
- Know that a DNS Firewall rule group must be associated with a VPC to filter its queries.
- Choose the smallest control that covers the stated risk, with the cost of the inspected traffic in mind.
:::

## Summary

- AWS WAF protects web requests with web ACL rules, and its logs show which rules matched.
- AWS Shield Advanced adds DDoS protection to the resources in its protection list.
- AWS Network Firewall is a stateful managed firewall with intrusion detection and prevention for a VPC.
- Resolver DNS Firewall filters DNS queries by domain name, with rule groups associated to a VPC.
- An audit lists each control, its layer, its evidence and any gap, and recommends the smallest change that closes the gap.
