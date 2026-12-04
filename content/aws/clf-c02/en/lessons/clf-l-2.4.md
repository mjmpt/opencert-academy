---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: en
title: "Security services: Shield, WAF, GuardDuty, Inspector, Security Hub and where to find help"
summary: "Which AWS service blocks attacks, which one detects threats, which one finds vulnerabilities or sensitive data, how network controls fit, and where security advice and products live."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online ticket seller has a bad week. On Tuesday a traffic flood hits the site during a big concert sale. On Wednesday its logs show API calls from an IP range known for attacks, using an access key that should only be used from the office. On Thursday a scan reports an outdated library with a known vulnerability on two EC2 instances. On Friday the CISO asks the ops lead for a plan: which AWS service handles each problem, how the team sees all findings in one place, and where to get help next time.

## What you need to know

### Protect, detect, find, respond

AWS security services fall into a few groups. Learning the group first makes the right answer easier to spot.

| Group | Question | Services |
|---|---|---|
| **Protect** | How do we block attacks before they reach the app? | AWS Shield, AWS WAF, AWS Firewall Manager, security groups, network ACLs |
| **Detect** | Is something suspicious happening now? | Amazon GuardDuty |
| **Find weaknesses** | What in our environment is vulnerable or exposed? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Aggregate** | Where do we see everything together? | AWS Security Hub |
| **Investigate** | What caused this finding? | Amazon Detective |

### AWS Shield

**AWS Shield** protects against distributed denial of service (DDoS) attacks. **Shield Standard** is automatic and included at no extra cost for all AWS customers. It defends against the most common network and transport layer attacks on services such as Amazon CloudFront and Amazon Route 53. **Shield Advanced** is a paid service that adds more detection and mitigation, visibility into attacks, access to the AWS Shield Response Team and cost protection against scaling charges caused by an attack.

### AWS WAF

**AWS WAF** is a web application firewall. You write rules, or use managed rule groups, that inspect HTTP and HTTPS requests and allow, block or count them. Rules can stop common attacks such as SQL injection and cross-site scripting, limit request rates, block bad bots or filter by country. WAF runs on resources such as Amazon CloudFront distributions, Application Load Balancers and Amazon API Gateway APIs. Shield stops floods; WAF filters requests by content.

### Amazon GuardDuty

**Amazon GuardDuty** is a threat detection service. It analyzes data sources such as AWS CloudTrail events, VPC Flow Logs and DNS logs, and uses threat intelligence and machine learning to raise findings. Examples are API calls from a known malicious IP address, an instance talking to a cryptocurrency mining pool, or credentials used from an unusual location. You turn it on per Region with no agents to install for the core data sources.

### Amazon Inspector

**Amazon Inspector** is an automated vulnerability management service. It scans Amazon EC2 instances, container images in Amazon ECR and AWS Lambda functions for known software vulnerabilities and unintended network exposure, and scores each finding. It rescans when new vulnerabilities are published.

### Amazon Macie and Amazon Detective

- **Amazon Macie** discovers sensitive data, such as personal information, in Amazon S3 and reports buckets that are public or unencrypted.
- **Amazon Detective** helps investigate the root cause of a finding by building a graph of related activity.

### AWS Security Hub

**AWS Security Hub** gives a view of your security posture across accounts. It collects findings from GuardDuty, Inspector, Macie and partner tools in one place and runs automated checks against security standards and best practices. It is where the ops lead sees all four days of the bad week together.

### Network-level controls

- **Security groups** are stateful firewalls on instances and network interfaces, with allow rules only.
- **Network ACLs** are stateless rules on subnets, with allow and deny rules.
- **AWS Firewall Manager** applies WAF rules, Shield Advanced protections and security group policies across many accounts in an organization.

### Where to find security help

- **AWS Trusted Advisor** inspects your environment and recommends changes to save money, improve availability and performance, or help close security gaps, such as open ports or a root user without MFA. All checks need Business Support+ or higher; Basic gets a core set.
- **AWS Marketplace** lists third-party security products, such as firewalls and endpoint protection, that you can buy and deploy on AWS.
- **AWS documentation**, the **AWS Knowledge Center**, the **AWS Security Center** and the **AWS Security Blog** give official guidance and examples.

## How it works in practice

The ops lead writes the plan as one table of problems and controls, then the setup steps.

```text
Problem                        Service             Action
Tuesday: traffic flood          Shield Standard     already on, automatic
                                Shield Advanced     evaluate for sale days
                                AWS WAF             rate-based rule on CloudFront
Wednesday: calls from bad IPs   GuardDuty           enable in all Regions in use
                                IAM                 rotate the key, move to a role
Thursday: vulnerable library    Inspector           enable EC2 and ECR scanning
                                Systems Manager     patch in next change window
Friday: one view                Security Hub        enable, add GuardDuty and Inspector
```

### Turning on detection

From the CLI the team enables GuardDuty in the main Region:

```text
aws guardduty create-detector --enable --region eu-west-1
```

Findings appear in the GuardDuty console with a severity, the affected resource and a recommended action. Security Hub then shows them with the Inspector findings.

### A rate rule in AWS WAF

The team adds a rate-based rule to the web ACL on the CloudFront distribution: block any single IP address that sends more than a set number of requests in a five-minute window. Legitimate fans are spread over many addresses, so they pass, while a single noisy source is blocked.

### Responding to the GuardDuty finding

The access key in the finding is deactivated at once, and CloudTrail is checked for every call made with it. The script that used the key moves to an IAM role, so no long-term key is left to steal.

## Common pitfalls

- **Choosing WAF for a volumetric DDoS.** Shield handles DDoS; WAF filters requests by content and rate. They work together.
- **Confusing GuardDuty with Inspector.** GuardDuty detects active threats from logs. Inspector finds software vulnerabilities and exposure.
- **Thinking Shield Standard costs extra.** It is automatic and included for all customers. Shield Advanced is the paid tier.
- **Using Macie for vulnerabilities.** Macie finds sensitive data in S3; Inspector finds vulnerabilities.
- **Turning on a service in one Region only.** GuardDuty and Security Hub are Regional; enable them where you run workloads.

## Exam focus

- Match a threat to the right service: DDoS to Shield, request filtering to WAF, threat detection to GuardDuty, vulnerabilities to Inspector.
- Know the difference between Shield Standard and Shield Advanced.
- Recognize Security Hub as the central view of findings and posture checks.
- Identify where to find security information: Trusted Advisor, Knowledge Center, Security Center, documentation, Marketplace.
- Place security groups and network ACLs as network-level controls.

## Summary

- Shield protects against DDoS; Standard is free and automatic, Advanced adds response help and cost protection.
- WAF filters web requests with rules on CloudFront, load balancers and API Gateway.
- GuardDuty detects threats from logs; Inspector finds vulnerabilities; Macie finds sensitive data.
- Security Hub collects findings and checks posture against standards.
- Trusted Advisor, AWS documentation and Marketplace are the main places for security help and products.
