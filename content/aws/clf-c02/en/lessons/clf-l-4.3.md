---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: en
title: "Technical resources and AWS Support plans"
summary: "The current AWS Support plans, Trusted Advisor and AWS Health, partners and AWS Marketplace, where to find documentation and community answers, and how to report abuse."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["basic aws business support+ aws enterprise support aws unified operations", "developer support will be discontinued january 1, 2027"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["save money, improve system availability and performance, or help close security gaps"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-11-24
    expect: ["AWS Health Dashboard"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-11-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-11-24
    expect: ["aws trust and safety team", "aws prescriptive guidance, aws knowledge center, aws re:post"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 03:00 Checkout Outage & Support Upgrade
A retail chain running its store checkout database on AWS Basic Support lost four hours of card payments at 03:00 because Basic includes zero technical support cases. Ahead of the holiday peak, the CTO needs 24x7 technical escalation, a designated **Technical Account Manager (TAM)** for pre-holiday architecture reviews, automated alerts when AWS-side events hit their Regions, and a clear self-help escalation checklist for engineers.
:::

## Current AWS Support Plans (lowest plan that meets each need)

Note that legacy **Developer**, **Business**, and **Enterprise On-Ramp** plans are scheduled for discontinuation on **January 1, 2027**. Learn the current four-tier lineup cleanly:

| AWS Support Plan | Key entitlements | Lowest plan for this requirement |
|---|---|---|
| **Basic** (Included free) | Account & billing support, service quota increases, AWS Docs/Whitepapers, AWS re:Post, **core** Trusted Advisor checks, **AWS Health Dashboard** | Account/billing questions and quota increases only (NO technical support cases) |
| **AWS Business Support+** | **24x7 technical support** (AI-powered environment-aware help + AWS engineers), **full Trusted Advisor checks**, **AWS Support API** access | 24x7 production technical cases and full Trusted Advisor checks |
| **AWS Enterprise Support** | Everything above + designated **Technical Account Manager (TAM)**, faster response for business-critical outages, proactive architecture reviews, and **AWS Security Incident Response** included | Designated **TAM** and proactive holiday architecture reviews |
| **AWS Unified Operations** | Highest tier with deepest operational engagement | Mission-critical enterprise operations |

## Trusted Advisor, AWS Health, Self-Help Resources, Partners, and Abuse Reporting

| Resource / Service | Exact purpose | Exam differentiator |
|---|---|---|
| **AWS Trusted Advisor** | Inspects **your AWS configuration** across **Cost Optimization, Performance, Security, Fault Tolerance, Service Limits (Quotas), and Operational Excellence** | Recommends how YOU can save money or close security gaps (core checks on Basic; full checks on Business Support+ and higher) |
| **AWS Health** | Reports **AWS-side events** affecting your specific account/Regions (outages, scheduled maintenance, required actions) via **AWS Health Dashboard** and **AWS Health API** (integrates with EventBridge) | Answers *"Is AWS experiencing an outage or maintenance impacting my resources?"* |
| **AWS Prescriptive Guidance** | Proven strategies, guides, and architectural patterns for migrations and modernization | Step-by-step tested patterns |
| **AWS Knowledge Center** | Curated answers to the most frequent technical support questions | First stop for specific error messages |
| **AWS re:Post** | Official community Q&A forum with AWS experts participating | Community troubleshooting |
| **AWS Partner Network (APN)** | **System Integrators (SI)** (consulting/migration/managed ops) and **Independent Software Vendors (ISVs)** (software products running on AWS) | External consulting & software ecosystem |
| **AWS Marketplace** | Curated digital catalog to discover, buy, and deploy **third-party software, data, and services** billed directly on your AWS invoice | Third-party firewalls, appliances, SaaS billed via AWS |
| **AWS Professional Services** | AWS's own specialist consulting teams for large enterprise transformations | Direct AWS consulting engagements |
| **AWS Trust and Safety team** | Dedicated team for reporting **abuse** (spam, port scanning, DDoS, illegal content) originating from AWS resources | Always route abuse reports here, never via routine billing tickets |

```bash
# Programmatically open an urgent technical case via AWS Support API (requires paid Support plan)
aws support create-case \
  --subject "RDS checkout DB unreachable" \
  --service-code amazon-rds \
  --severity-code urgent \
  --category-code connectivity \
  --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

:::predict Predict before checking: an engineer wants (1) an alert sent to Slack whenever AWS schedules hardware maintenance on one of their RDS hosts, and (2) an automated check flagging unencrypted S3 buckets and idle EC2 instances. Which two distinct AWS services answer these two needs?
**1. AWS Health** (via the **AWS Health API** routed through Amazon EventBridge) alerts on AWS-side maintenance and service events affecting your resources. **2. AWS Trusted Advisor** inspects your own resource configuration for security, cost, fault tolerance, performance, and service-limit recommendations.
:::

:::warning Common Support and Resources exam traps
- **Expecting 24x7 technical cases on Basic Support**: Basic handles account/billing inquiries and quota increases only; technical cases require **Business Support+** or higher.
- **Expecting a designated TAM on Business Support+**: a designated **Technical Account Manager (TAM)** starts at **AWS Enterprise Support**.
- **Confusing Trusted Advisor with AWS Health**: **Trusted Advisor** audits *your configuration*; **AWS Health** notifies you about *AWS service events and maintenance*.
- **Reporting malicious port scanning from an AWS IP to standard Billing Support**: abuse reports always go to the **AWS Trust and Safety team**.
:::

:::exam-lens CLF-C02 Domain 4 (clf-4.3) checkpoints
- Know the current Support lineup (**Basic**, **AWS Business Support+**, **AWS Enterprise Support**, **AWS Unified Operations**) and the exact breakpoints (24x7 tech + full Trusted Advisor -> **Business Support+**; designated **TAM** -> **Enterprise Support**).
- Separate **AWS Trusted Advisor** (best-practice recommendations across cost, security, performance, fault tolerance, quotas) from **AWS Health** (AWS-side outages and scheduled maintenance).
- Know **AWS Marketplace** (3rd-party software billed on AWS invoice), **APN** (System Integrators vs ISVs), **Prescriptive Guidance / Knowledge Center / re:Post**, and **AWS Trust and Safety team** (abuse reporting).
:::
