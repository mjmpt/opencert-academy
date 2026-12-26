---
id: soa-l-5.3b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.3]
lang: en
title: "Reading networking logs: VPC flow logs, load balancer access logs, WAF logs and CloudFront logs"
summary: "Choose the right network log for a question, enable it with the documented destinations, and read the records to find where traffic went or was blocked."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
    title: "Logging IP traffic using VPC Flow Logs"
    checked: 2026-12-08
    expect: ["flow log", "Amazon S3"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-access-logs.html
    title: "Access logs for your Application Load Balancer"
    checked: 2026-12-08
    expect: ["access logs", "5 minutes"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/logging.html
    title: "Logging AWS WAF protection pack (web ACL) traffic"
    checked: 2026-12-08
    expect: ["web ACL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/AccessLogs.html
    title: "Access logs (standard logs)"
    checked: 2026-12-08
    expect: ["standard logs", "every"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
Customers report that some requests to the public website time out. The load balancer shows no 5xx errors, the web servers are healthy, and the CloudFront distribution shows normal cache hit rates. A web application firewall (WAF) rule was changed the day before. Your manager asks for the cause within two hours and wants evidence that is not a guess. You must choose which logs to read, enable any log that is missing, and show which layer drops or changes the requests.

This lesson covers the log sources named in the Domain 5.3 task. Each log answers a different question. VPC flow logs show IP traffic at the network interface, subnet or VPC level. Load balancer access logs show each request that reached the load balancer. WAF logs show the rules that matched each web request. CloudFront standard logs show each viewer request to the distribution. The skill for the exam is choosing the log that answers the question, and knowing where the log goes.
:::

## What you need to know

### VPC flow logs

VPC Flow Logs capture information about the IP traffic going to and from network interfaces in a VPC. You can create a flow log for a network interface, a subnet, or a VPC. The flow log publishes its records to Amazon CloudWatch Logs, to Amazon S3, or to Amazon Data Firehose. The configured delivery path and its permissions decide whether the records are delivered. If records do not appear, check the destination and the permissions before you assume the traffic did not occur.

Flow logs record network metadata, not packet contents. They answer questions such as which address talked to which port, and how much traffic moved. They do not show the HTTP path or the response code. For an HTTP question, use the load balancer, WAF or CloudFront logs.

### Application Load Balancer access logs

Access logs for an Application Load Balancer capture the details of each request the load balancer receives. You enable them for the load balancer and name an S3 bucket. The documentation says that Elastic Load Balancing publishes a log file for each load balancer node every 5 minutes. Log delivery is eventually consistent, and the load balancer can deliver more than one file for the same period when traffic is high. Read the logs with that delay in mind. A request that happened five minutes ago may not appear yet.

The access log records the status code of the response the load balancer generated, and it logs requests that never reached a target. It is the right log when the question is which request returned an error code at the load balancer.

### AWS WAF logs

WAF logging records the web requests that a protection pack (web ACL) inspects, and it records the rules that each request matched. The logging page says you can send web ACL logs to an Amazon CloudWatch Logs log group, an Amazon S3 bucket, or an Amazon Data Firehose delivery stream. Use WAF logs when a blocked request is suspected. The log shows the details of the request and the rules that the request matched, which tells you whether a rule change caused the blocked responses.

### CloudFront standard logs

CloudFront standard logs, also called access logs, contain detailed information about each user request that CloudFront receives. The documentation says these logs record every viewer request. Use them to check which requests reached the distribution in a given window. They do not replace the load balancer logs, because a request that hits the cache never reaches the origin.

### Choosing the log

| Question | Log | Destination options | Lag |
|---|---|---|---|
| Which IP addresses talked to which port in the VPC | VPC flow logs | CloudWatch Logs, S3, Data Firehose | Depends on destination |
| Which request returned a 5xx code | ALB access logs | S3 bucket | Every 5 minutes |
| Which WAF rule blocked a request | WAF logs | CloudWatch Logs, S3, Data Firehose | Near real time |
| Which viewer requests reached the distribution | CloudFront standard logs | Log destination configured for the distribution | Not stated here |

## How it works in practice

Start with the load balancer. Enable access logs to an S3 bucket that has the required bucket policy. The attribute names below are the access log settings for an Application Load Balancer. The ARN and bucket name are placeholders.

```bash
aws elbv2 modify-load-balancer-attributes \
  --load-balancer-arn arn:aws:elasticloadbalancing:us-east-1:111122223333:loadbalancer/app/shop/0example \
  --attributes Key=access_logs.s3.enabled,Value=true Key=access_logs.s3.bucket,Value=shop-alb-logs
```

After the logs arrive, filter the access logs for the 5xx responses in the window of the complaints. The access logs are space-separated text with a fixed field order, so a short script or a query tool is simpler than reading the files by hand.

Next, check the WAF rule that changed. Enable WAF logging to a CloudWatch Logs log group, and read the log entries for blocked requests in the same window. If the timeouts match a rule that blocks a valid request pattern, the rule is the cause. The rule action is then the fix, not the load balancer.

For the network layer, create a flow log for the subnet that holds the web servers, and send it to CloudWatch Logs. The command below uses placeholder IDs and a role that allows the flow log service to write to the log group.

```bash
aws ec2 create-flow-logs \
  --resource-type Subnet \
  --resource-ids subnet-0web0example \
  --traffic-type ALL \
  --log-destination-type cloud-watch-logs \
  --log-group-name /vpc/web-subnet-flow \
  --deliver-logs-permission-arn arn:aws:iam::111122223333:role/flow-logs-delivery
```

Read the flow log records for the source addresses of the failed requests. If the records show traffic that arrives but never leaves, the problem sits between the subnet and the load balancer, which is the layer to check next.

Finally, use CloudFront standard logs to confirm what viewers received. If the viewer logs show requests that never reached the origin during the outage, the cause may be in the cache settings or the origin, and the origin logs decide which. Record which log answered which question in the ticket, so the next engineer can repeat the analysis.

:::warning Common pitfalls
- **Expecting HTTP details from flow logs.** Flow logs record network metadata. Use the load balancer, WAF or CloudFront logs for HTTP detail.
- **Reading the load balancer logs for the last minute.** Log files arrive every 5 minutes, and delivery is eventually consistent.
- **Enabling flow logs and expecting records at once.** Check the destination and the delivery permissions when records do not appear.
- **Assuming the origin served every request.** A cached response does not reach the origin, so origin logs can miss those requests.
- **Logging everything to the most expensive destination without a reason.** Choose the destination that fits the question and the retention need.
- **Forgetting that the WAF log shows the matched rules.** The matched rule tells you which change to review.
:::

:::predict CloudFront logs show viewer requests, WAF logs show a terminating block for the same request IDs, and ALB logs contain no matching requests. Which layer explains the missing ALB entries?
The WAF decision explains them: the requests were blocked before reaching the load balancer. Compare the matched rule and change history for those request IDs before considering an ALB change.
:::

:::exam-lens Exam focus
- Match each question to its log: flow logs for IP traffic, load balancer access logs for requests and responses, WAF logs for matched rules, CloudFront standard logs for viewer requests.
- Know the documented destinations for each log: CloudWatch Logs, S3, or Data Firehose for flow logs and WAF logs, and an S3 bucket for load balancer access logs.
- Account for the 5-minute publishing interval of load balancer access logs when you plan a search.
- Recognize that a cached response does not reach the origin, so origin logs can be incomplete.
- Enable the missing log first, then read the evidence, then change the configuration.
:::

## Summary

- VPC flow logs capture IP traffic metadata for interfaces, subnets or VPCs, and publish to CloudWatch Logs, S3 or Data Firehose.
- Application Load Balancer access logs go to an S3 bucket, and each node publishes a file every 5 minutes.
- WAF logs show the web ACL rules that matched each request, and they can go to CloudWatch Logs, S3 or Data Firehose.
- CloudFront standard logs record each viewer request to the distribution.
- Pick the log that answers the question, then change the configuration based on the evidence.
