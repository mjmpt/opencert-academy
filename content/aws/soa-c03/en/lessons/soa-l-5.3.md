---
id: soa-l-5.3
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.3]
lang: en
title: "Troubleshooting VPC connectivity with Reachability Analyzer and a layered check"
summary: "A fixed order for finding a blocked path in a VPC: route tables, security groups, network ACLs, and gateways, with Reachability Analyzer to name the blocking component."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-08
    expect: ["Reachability Analyzer", "blocking component"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control traffic to subnets using network ACLs"
    checked: 2026-12-08
    expect: ["network ACL", "stateless"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups"
    checked: 2026-12-08
    expect: ["security group", "stateful"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new reporting service in a private subnet cannot reach a database in another subnet of the same VPC on port 5432. The application logs show connection timeouts, not refused connections. Two engineers have already changed security groups, and the problem remains. The incident channel is busy, and the release manager wants a root cause before the next deployment window at 18:00. You must find the blocking component, fix it with the smallest change, and show the evidence in the ticket.

This lesson covers the troubleshooting skill in Domain 5.3. The exam often describes a symptom, such as a timeout, a missing route, or a connection that works in one direction only, and asks which component to check. A timeout usually means a silent drop, such as a missing route, a security group rule, or a network ACL rule. A refused connection usually means the packet arrived and the service said no. Reading the symptom narrows the search before you change anything.
:::

## What you need to know

### Symptoms and what they point to

A connection timeout means the client sent packets and did not receive an answer. Typical causes are a missing route, a security group that does not allow the source, or a network ACL that denies the traffic in one direction. A connection refused error means the packet reached the destination and the destination port had no listener or rejected the connection. A connection that works from one side only often points to a stateless network ACL with a missing rule for the return traffic. A security group is stateful, so it allows the return traffic of an allowed connection without a separate rule.

These patterns are general networking, and they match the design of the components. The security group is stateful. The network ACL is stateless and evaluates rules in number order. The route table decides whether a packet has a next hop at all.

### Reachability Analyzer

Reachability Analyzer analyzes the network configuration between a source and a destination in your VPCs. The documentation says that when the destination is reachable, the analyzer produces hop-by-hop details of the virtual network path. When the destination is not reachable, it identifies the blocking component. The documentation gives examples of blocking causes in a security group, a network ACL, a route table, or a load balancer.

Reachability Analyzer analyzes the configuration of the path. Use it to find the configuration that blocks a path, then confirm with a real connection test. Its result is a snapshot of the configuration at the time of the analysis, so run it again after each change.

### The layered order

Work from the source outward. First, check the route table of the source subnet for a route to the destination. Second, check the security group on the source and the security group on the destination. Third, check the network ACLs on both subnets, including the outbound rules for return traffic. Fourth, check gateways, peering or transit routes, and NAT routes if the path crosses a boundary. This order matches the order in which the packet is evaluated, and it prevents repeated edits to the wrong component.

### Comparison of the checks

| Check | What it tells you | Typical miss |
|---|---|---|
| Route table | Whether a next hop exists for the destination | A route to a NAT gateway instead of a peering connection |
| Security group | Whether the source is allowed on the port | A rule that names the wrong source security group |
| Network ACL | Whether inbound and outbound rules allow both directions | A missing outbound rule for ephemeral return ports |
| Reachability Analyzer | The first component that blocks the path | Analysis run before the last change |

## How it works in practice

Start with the analyzer, because it produces a result without a change to production. Create a network insights path that names the source instance, the destination instance, the protocol and the port. The IDs below are placeholders.

```bash
aws ec2 create-network-insights-path \
  --source eni-0reporting0example \
  --destination eni-0database0example \
  --protocol tcp \
  --destination-port 5432 \
  --tag-specifications 'ResourceType=network-insights-path,Tags=[{Key=ticket,Value=INC-2231}]'
```

Start the analysis for the path. The command returns an analysis ID that you check in the next step.

```bash
aws ec2 start-network-insights-analysis \
  --network-insights-path-id nip-0example
```

When the analysis finishes, read the result. The command below shows the status and the explanation for the first blocking component.

```bash
aws ec2 describe-network-insights-analyses \
  --network-insights-analysis-ids nia-0example \
  --query 'NetworkInsightsAnalyses[].{Status:Status,Reachable:NetworkPathFound,Explanations:Explanations[0]}'
```

Suppose the output names a network ACL on the database subnet, with no outbound rule for the ephemeral return ports. Check the rules on that network ACL, and do not change the security groups, because they were correct. The fix is to add an outbound rule for the ephemeral ports that the reporting service uses for the return traffic.

```bash
aws ec2 create-network-acl-entry \
  --network-acl-id acl-0db0example \
  --egress \
  --rule-number 120 \
  --protocol tcp \
  --port-range From=1024,To=65535 \
  --cidr-block 10.30.1.0/24 \
  --rule-action allow
```

Use the ephemeral range that your client operating system uses, and keep the CIDR block to the reporting subnet only.

After the change, run the analysis again and test the connection from the reporting instance with a short client test. Record the analysis ID, the change, and the result in the ticket. If the analysis still shows a blocker, move to the next component in the layered order, not to a random edit.

```oca-lab
{
  "id": "soa-53-path-analysis-branch",
  "type": "branch",
  "title": "Locate the blocked VPC path",
  "prompt": "Use the path analysis and change record to select a safe diagnostic sequence.",
  "start": "analysis",
  "nodes": {
    "analysis": {
      "prompt": "Reachability Analyzer reports a path from the test instance to the database ENI and identifies the destination subnet network ACL as the blocking component. The security group allows the test port. What should you do next?",
      "choices": [
        {
          "label": "Broaden the database security group to all ports and rerun the analysis.",
          "verdict": "avoid",
          "outcome": "The change targets a component that the evidence does not identify.",
          "explain": "The security group already permits the test port, and the analyzer names the ACL. Broadening the group weakens access without addressing the reported blocker."
        },
        {
          "label": "Inspect the identified ACL entries for the source, destination port, and return traffic before proposing a narrowly scoped correction.",
          "verdict": "best",
          "outcome": "The next review focuses on the component named by the analysis.",
          "explain": "The analyzer result and security group evidence narrow the current path issue to the destination subnet ACL. Reviewing both directions matters because network ACLs are stateless and return traffic needs its own permitted rules.",
          "next": "recheck"
        }
      ]
    },
    "recheck": {
      "prompt": "A reviewed ACL correction is approved and applied. What evidence closes the connectivity ticket?",
      "choices": [
        {
          "label": "Close the ticket because the ACL update succeeded, without repeating a path or workload check.",
          "verdict": "avoid",
          "outcome": "The change was applied but its effect remains unverified.",
          "explain": "A successful configuration update does not establish that the intended path is now reachable. Repeating the same analysis and a controlled workload check supplies the missing result."
        },
        {
          "label": "Rerun Reachability Analyzer for the same source and destination, then perform the approved application-level check and record both results.",
          "verdict": "best",
          "outcome": "The network path and service behavior are independently confirmed.",
          "explain": "A new analysis verifies the configured path after the change. The application check confirms that the intended service responds, while the ticket preserves the test endpoints, port, time, and resulting path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Changing security groups first on a timeout.** A network ACL can drop traffic the security group allows. Check the network ACL before you assume the security group is at fault.
- **Forgetting the return traffic in a network ACL.** The network ACL is stateless, so the response needs an outbound rule for ephemeral ports.
- **Treating a timeout and a refused connection as the same.** A refused connection reached the destination. A timeout usually did not.
- **Reading a single analysis as permanent.** The result reflects the configuration at the time of analysis. Run it again after each change.
- **Trusting a route table name.** Check the route for the destination in the table associated with the subnet.
- **Skipping the connection test.** Reachability Analyzer shows the configuration path. A real connection test confirms the service works.
:::

:::predict Reachability Analyzer names the destination subnet network ACL as the blocker. The security group allows the destination port. What should be checked before editing?
Inspect the ACL rules for the source and destination port in both directions, including the return path. Network ACLs are stateless, so a permitted inbound request does not by itself permit its response.
:::

:::exam-lens Exam focus
- Read the symptom: a timeout points to a dropped path, a refusal points to the destination service or port.
- Use the layered order: route table, security groups, network ACLs, then gateways and routes across boundaries.
- Use Reachability Analyzer to find the first blocking component in the configuration without sending traffic.
- Explain why a network ACL needs a return rule and a security group does not.
- Verify each fix with a new analysis and a real connection test.
:::

## Summary

- A timeout usually means the packets were dropped. A refusal usually means the destination answered no.
- Work through the route table, the security groups, the network ACLs, and the gateways in that order.
- Reachability Analyzer produces the hop-by-hop path when the destination is reachable, and it names the blocking component when it is not.
- The network ACL is stateless. The security group is stateful.
- Run the analysis again after each change and record the result in the ticket.
