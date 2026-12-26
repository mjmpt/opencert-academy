---
id: awsscs-l-005
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: en
title: Select and correlate network and workload logs
summary: Match network and application log sources to an investigation, then centralize
  and query records without mistaking missing data for benign activity.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Determine and configure appropriate log sources based on network design, threats,
    and attacks
  - Use AWS services to normalize, parse, and correlate logs
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs? (AWS)
  checked: '2026-12-13'
  expect:
  - centralize the logs from all of your systems, applications, and AWS services
  - CloudWatch Logs also supports querying your logs with a powerful query language
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - modified, deleted, or unchanged
  - does not validate the integrity of the files
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A payment platform sees repeated login failures followed by successful connections from an unfamiliar network. CloudTrail shows a role change, but the incident team cannot tell which service endpoint was reached or whether the application accepted the requests. The logging owner must combine network, DNS, load balancer, and application records while documenting what each source can and cannot prove.
:::

## What you need to know

### Choose logs from the network path

Start with the question the investigation must answer. VPC Flow Logs record information about IP traffic to and from network interfaces in a VPC. They can help identify source and destination addresses, ports, protocol, packet and byte counts, and whether traffic was accepted or rejected. A flow record is not a packet capture. It does not show the HTTP path, request body, user identity, or the exact firewall rule decision in every context. Use it to narrow network conversations and correlate them with service-level records.

Transit Gateway Flow Logs help investigate traffic that traverses a transit gateway. Route 53 Resolver query logging provides DNS query information for configured VPCs. These are separate sources because the routing design determines where traffic and name resolution occur. If a workload uses centralized egress, inspect the flow source at the relevant network interfaces and gateway. If a client uses a custom resolver, Resolver query logs may not represent the queries made through that path. Map the real network architecture before selecting logs.

Application and edge services add different details. A load balancer access log can show request-level metadata such as target, path, status, and timing, according to its configuration. CloudFront logs help review viewer requests at the edge. API Gateway access or execution logging can support API troubleshooting, subject to configuration and permissions. Application logs should carry a request or trace identifier that can be joined to service logs. Avoid recording passwords, access tokens, or unnecessary personal data in application output.

### Centralize, retain, and analyze

CloudWatch Logs can collect logs from AWS services and applications into log groups and streams. It supports searches and CloudWatch Logs Insights queries, metric filters, retention controls, and data protection features. For multi-account operations, CloudWatch Logs centralization can replicate selected logs across accounts and Regions. A log group’s class affects available features, so choose it based on whether the group needs full feature support or primarily lower-cost infrequent access. Retention is a deliberate setting: logs otherwise remain indefinitely, so align it with investigation and compliance requirements.

S3 is appropriate for durable archives and can feed Athena or other data lake tools. CloudWatch Logs is useful for interactive operational search and alerting. OpenSearch can index and correlate records at query time or ingestion, while a data lake can retain large raw datasets. Choose based on query latency, schema needs, retention, access separation, and expected volume. Copying all data everywhere adds cost and creates more access paths to secure.

### Correlation requires trustworthy fields

Logs from different services use different field names, timestamps, account identifiers, and formats. Normalize only fields that have consistent meaning. Keep original records available so transformations can be checked. A correlation key such as a request ID is useful only if each hop propagates it and the value is not easily confused across requests. Timestamps require care: services may record event time, ingestion time, or delivery time. Preserve both when possible and account for time-zone and clock differences.

Missing records can indicate a source was not enabled, a filter excluded the event, permissions blocked delivery, or the event took another network path. It can also indicate ingestion delay. Before concluding that the activity did not occur, validate the source configuration, log delivery status, selector scope, retention, and query interval. CloudTrail integrity validation can help identify changes to delivered CloudTrail files, but it does not demonstrate that VPC Flow Logs or application logging had complete coverage.

| Source | Best evidence for | Important limitation |
|---|---|---|
| VPC Flow Logs | Network interface traffic metadata and accept or reject outcomes | Not packet contents or application identity |
| Route 53 Resolver query logs | DNS queries handled by configured Resolver paths | Not queries made through unrelated custom resolvers |
| Load balancer or edge access logs | Request metadata at the configured service boundary | Only fields enabled and retained by that service |
| Application logs | Business action and application-specific result | Depends on code quality and safe field selection |

## How it works in practice

For the payment incident, the team first sketches the path: client, CloudFront, Application Load Balancer, private service, and database. It records which account and Region own each component. The team confirms CloudFront and load balancer access logging, application request IDs, VPC Flow Logs on relevant interfaces, and Resolver query logging for the VPCs using Amazon-provided DNS. The team checks that delivery permissions and storage retention are active before relying on the data.

An analyst starts with the suspicious time range and source address. A CloudWatch Logs Insights query can narrow structured application events by request ID:

```text
fields @timestamp, requestId, principal, action, result, sourceIp
| filter sourceIp = "203.0.113.42"
| sort @timestamp asc
| limit 100
```

The field names above are an application schema example, not built-in fields for every log source. If logs are unstructured, the team must parse the message or emit structured JSON. The analyst then looks for the same request ID in access logs and compares it with flow records around the connection. A flow record can establish that a network conversation was accepted or rejected, but the access log is needed to associate an HTTP request with a path and status.

The team queries Resolver logs for the destination name during the same interval. A DNS answer helps explain how a hostname resolved, but it does not prove that the client connected to that address. The analyst checks the subsequent network connection and service access record. When records use different timestamp semantics, the team widens the correlation window and documents the uncertainty rather than forcing an exact timestamp match.

If the logs are archived to S3, the security data engineer defines a partition strategy with account, Region, service, and date where those fields are available. Athena can query the archive without moving the raw objects into a separate search index. The schema must account for variations in service log formats. For frequently queried fields, structured formats and partitions can reduce scanning, while a SIEM or OpenSearch pipeline may be justified when rapid cross-source correlation is a firm operational need.

The incident lead records the coverage statement alongside the findings: which accounts and Regions were included, which sources were active, how long the records were retained, whether any delivery errors were reported, and which events were outside the selected data-event or network scope. If the team finds a gap, it opens a controlled logging change, tests with a benign event, and verifies delivery. This is safer than treating absence in a query as evidence that the activity never happened.

For a recurring investigation, the team can use CloudWatch Logs metric filters for well-defined patterns and alarms for rates that require prompt attention. A filter is only as good as the event format and selection. High-cardinality values such as request IDs generally belong in query dimensions, not necessarily metric dimensions. A separate raw log retention path preserves context when a summarized metric triggers an alert. Alerting and evidence storage should be designed together, but they serve different response stages.

:::predict CloudTrail records a role change after unfamiliar login activity, but responders cannot confirm the endpoint or application acceptance; which evidence should be correlated?
Correlate CloudTrail identity and API activity with VPC Flow Logs for network flows, Route 53 Resolver query logs for DNS activity, load balancer access logs for handled requests, and application records for acceptance. Keep each source's limits explicit; no single log proves the entire chain.
:::

:::warning Common pitfalls
- **Expecting flow logs to reveal HTTP content.** Use service access and application records for request-level evidence.
- **Enabling only CloudTrail.** Add network and workload sources based on the actual architecture and threat question.
- **Joining records on approximate timestamps alone.** Prefer propagated identifiers and preserve timestamp context.
- **Assuming Resolver logs cover every DNS path.** Confirm which resolver handles each workload’s queries.
- **Copying every log to every analytics service.** Select the search and archive destinations that match operational needs.
- **Interpreting no query results as proof of no activity.** Verify configuration, delivery health, filters, retention, and time coverage.
:::

:::exam-lens Exam focus
- Select VPC, transit gateway, DNS, edge, and application logs based on the traffic path.
- Explain what flow metadata can show and what it cannot establish.
- Choose between CloudWatch Logs interactive analysis and S3-based archival analytics.
- Identify parsing, normalization, timestamps, and correlation identifiers as cross-source concerns.
- Validate logging configuration and delivery before interpreting an empty search result.
:::

## Summary

- Each log source answers a different part of an investigation.
- Network topology and resolver paths determine which network logs are relevant.
- CloudWatch Logs supports centralized operational search; S3 supports durable analytics patterns.
- Correlation depends on reliable identifiers, field meaning, and timestamp interpretation.
- Delivery and retention health must be part of the evidence review.
- An empty query is not proof of no activity until source coverage is established.
