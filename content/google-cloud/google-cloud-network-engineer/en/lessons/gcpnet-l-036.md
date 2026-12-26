---
id: gcpnet-l-036
exam: google-cloud-network-engineer
objective_ids:
- gcp-nw-5.3
lang: en
title: Prioritize configuration and traffic findings
summary: Use Network Analyzer, Firewall Insights, and Flow Analyzer to turn network findings into scoped, reviewed
  remediation.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-intelligence-center/docs/network-analyzer/overview
  title: Network Analyzer overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Network Analyzer automatically monitors your Virtual Private Cloud (VPC) network configurations
  - It identifies network failures, provides root cause information, and suggests possible resolutions
- url: https://cloud.google.com/network-intelligence-center/docs/firewall-insights/concepts/overview
  title: Firewall Insights overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Firewall Insights helps you understand and optimize your firewall rules
  - insights, recommendations, and metrics about how your firewall rules are being used
- url: https://cloud.google.com/network-intelligence-center/docs/flow-analyzer/overview
  title: Flow Analyzer overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Flow Analyzer lets you quickly and efficiently understand your Virtual Private Cloud (VPC) traffic flows
  - without the need to write complex SQL queries for analyzing VPC Flow Logs
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
---

:::brief Scenario
A retail platform has a customer-facing service with a broad ingress rule that was added during a launch. Months later, a new subnet cannot reach a managed service, and the security team asks whether the rule can be narrowed. The network engineer needs to identify the likely path issue, understand how rules are used, and distinguish an automated recommendation from a validated change request.
:::

## What you need to know

### Network Analyzer finds configuration conditions

Network Analyzer continuously monitors VPC network configurations and detects misconfigurations and suboptimal configurations. It can provide information about topology, firewall rules, routes, configuration dependencies, and connectivity to services and applications. For a finding, it can identify a failure or condition, provide root cause information, and suggest possible resolutions.

Treat a finding as a lead for investigation. It is generated from the configuration and supported analysis, and it may not represent every application-specific constraint. Confirm the affected project, resource, time, and dependency. An automated resolution suggestion does not know whether a legacy client depends on a route or firewall exception. Check the owning service team and change record before modifying shared network policy.

A useful triage sequence is to open the finding, inspect the implicated resource and dependency, then compare the state with the intended design. Reproduce the user path with Connectivity Tests when the issue concerns reachability. If the analysis identifies a route or firewall dependency, validate the effective route and applicable policy. Record whether the configuration is truly wrong, intentionally exceptional, or no longer required.

### Firewall Insights describes rule usage

Firewall Insights helps administrators understand and optimize firewall rules through insights, recommendations, and metrics about how rules are used. Usage information can reveal rules with no observed hits in a period, rules that may be shadowed or redundant, and opportunities to reduce overly broad policy. The insight is a prompt for validation, not approval to delete or narrow a rule.

Before acting on a low-use rule, check the measurement period, logging and visibility requirements, and whether the rule serves seasonal, disaster recovery, or rarely used administrative traffic. A quiet period may not include month-end processing or a failover exercise. Confirm the rule's source and target scope and whether higher-level firewall policies also govern the workload. Preserve an export or change record so a rollback can restore the prior behavior.

Firewall Insights does not replace firewall policy review. A rule can be unused because a route or upstream control currently blocks traffic, not because the workload no longer needs it. Conversely, hit counts do not prove that the rule is least privilege. Ask the application owner to identify required flows, then implement a tested narrower rule in a controlled change.

### Flow Analyzer summarizes observed traffic

Flow Analyzer makes VPC traffic flow analysis accessible without requiring an operator to write complex SQL queries against VPC Flow Logs. It supports focused traffic analysis and can help answer which sources and destinations communicated over a selected time range. It is useful for traffic inventory, dependency discovery, and investigating whether observed traffic changed after a deployment.

Flow analysis inherits the evidence limits of its logging source. VPC Flow Logs are sampled and aggregated, so results depend on coverage, sampling configuration, retention, and query scope. A missing flow does not always prove that no packet was sent. Confirm that logging is enabled for the relevant resource and that the time window includes the event. For packet details such as flags or application payload, Flow Analyzer is not a packet capture; use an approved packet-level tool when needed.

The tools complement each other. Network Analyzer identifies configuration conditions and possible causes. Firewall Insights helps assess rule usage. Flow Analyzer explores observed traffic. They do not all answer the same question, and none should be treated as an automatic policy engine.

| Tool | Evidence emphasis | Good next step |
|---|---|---|
| Network Analyzer | Configuration and dependency analysis | Validate the implicated route, rule, or service path |
| Firewall Insights | Firewall rule usage and related insights | Confirm business need and evaluate a scoped policy change |
| Flow Analyzer | Observed VPC traffic patterns from flow records | Check logging coverage and compare the incident time range |
| Connectivity Tests | Expected forwarding behavior for a defined path | Reproduce the exact source, destination, protocol, and port |

## How it works in practice

For the retail service, begin with the affected subnet and the destination service. In Network Analyzer, review findings for the relevant project and identify any route, firewall, or service connectivity condition associated with those resources. Open the implicated resource and compare it with the approved network diagram. If the analyzer reports a possible missing route, inspect the effective route for the destination and verify its next hop. If a firewall rule is implicated, determine which policy and target apply to the source workload.

Run a Connectivity Test for the actual source and destination tuple. This lets you compare the expected forwarding path with the reported problem. Keep the protocol and port aligned with the application request. If the result shows a configuration block, capture it in the ticket before proposing a correction. If the test suggests a viable path, inspect flow records and application health rather than assuming the tool has proven the service works.

Next, use Flow Analyzer to examine traffic between the relevant source range and destination during a time window that includes a controlled test. Compare the affected subnet with a known-working subnet. Record the filters and time range. If no traffic appears, verify flow logging coverage, sampling, and aggregation before concluding that a route prevented transmission. If traffic appears only in one direction, investigate return routing and policy.

Review Firewall Insights for the broad ingress rule. Inspect its usage evidence and the time period. Ask the application owner and service operator whether the rule supports a scheduled task, backup, failover, or maintenance workflow. Map observed flows to named services and approved requirements. Then prepare a narrower rule in a test environment or a staged change, validate expected connections, and arrange a rollback. A recommendation alone is not sufficient justification to remove a production rule.

After the change, repeat the Connectivity Test and controlled application request. Review Flow Analyzer for expected traffic and confirm no unrelated service was affected. Record the final rule, owner approval, rollback point, observation period, and validation result. This creates a link between an analytical insight and an accountable operational decision.

:::warning Common pitfalls
- **Applying an analyzer suggestion without review.** Confirm resource ownership, service requirements, and change approval.
- **Deleting a rule because it had few hits.** Check the measurement window, rare workflows, failover needs, and logging coverage.
- **Treating a flow query as packet capture.** Use packet-level inspection for packet contents or exact exchange behavior.
- **Reading an absent flow as proof of no traffic.** Verify sampling, aggregation, retention, and the selected resource scope.
- **Assuming the reported configuration is the only issue.** Test the exact path and validate the application service independently.
- **Changing shared policy without rollback evidence.** Save the current configuration and define a rollback condition before deployment.
:::

:::predict A Flow Analyzer view shows no records for a failed connection, Network Analyzer reports a route condition, and the subnet’s Flow Logs sampling was reduced during the incident. Should the team conclude that the route condition caused the outage?
Not yet. The route finding is a hypothesis, while missing sampled flow records are inconclusive because logging coverage was reduced. Reproduce the exact source, destination, protocol and port with Connectivity Tests, inspect the effective route and firewall decision, and verify whether the destination service was listening. Restore suitable logging coverage for future diagnosis. Treat the route as causal only if the modeled and observed path evidence aligns with the incident.
:::

:::exam-lens Exam focus
- Select Network Analyzer for ongoing configuration and dependency findings.
- Use Firewall Insights to review rule usage while validating business need before edits.
- Use Flow Analyzer to explore VPC Flow Logs without writing complex SQL.
- Account for logging coverage and sampling when interpreting missing or low-volume evidence.
:::

## Summary

- Network Analyzer identifies configuration conditions and possible resolutions for investigation.
- Firewall Insights provides information about how firewall rules are being used.
- Flow Analyzer helps explore observed VPC flows from VPC Flow Logs.
- Recommendations and traffic records have limits and do not replace owner review.
- Validate a scoped change with repeatable tests and an application-level check.
