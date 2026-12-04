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

## Scenario

A retail chain runs its checkout system on AWS. Last month a database problem at 3 a.m. had to wait until morning, because the company only had Basic Support and nobody at AWS could be reached for a technical case. Stores lost four hours of card payments. The CTO now wants round-the-clock technical help for production, a named contact at AWS for architecture reviews before the holiday season, a way to see AWS-side incidents that affect the company's resources, and a list of where engineers should look before they open a case. The cloud manager gets the ticket.

## What you need to know

### AWS Support plans (current lineup)

| Plan | Main features |
|---|---|
| **Basic** | Included for every account. Account and billing help, service quota increases, documentation, whitepapers, AWS re:Post, core Trusted Advisor checks, AWS Health Dashboard |
| **AWS Business Support+** | 24x7 technical support with AI-powered help that knows your environment and access to AWS engineers. Full Trusted Advisor checks |
| **AWS Enterprise Support** | Everything above plus a designated **technical account manager (TAM)**, faster response for business-critical cases, and AWS Security Incident Response included |
| **AWS Unified Operations** | The highest tier, for mission-critical operations with the closest engagement |

AWS has announced that the older **Developer**, **Business** and **Enterprise On-Ramp** plans end on January 1, 2027. Older study material that lists those plans is out of date for new customers.

### Picking a plan

| Need | Lowest plan that fits |
|---|---|
| Billing questions and quota increases only | Basic |
| 24x7 technical cases for production | Business Support+ |
| A designated TAM and proactive reviews | Enterprise Support |
| Mission-critical operations with the closest engagement | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** inspects your AWS environment and makes recommendations when there are opportunities to save money, improve system availability and performance, or help close security gaps. Categories include cost optimization, performance, security, fault tolerance, service limits (quotas) and operational excellence. Basic includes a core set of checks; Business Support+ and higher get all checks and can use them through the AWS Support API.

### AWS Health

**AWS Health** gives ongoing visibility into the state of your resources and the AWS services you use. The **AWS Health Dashboard** shows events that affect your account, such as an outage in one AZ, scheduled maintenance or a required action, and general service status. The **AWS Health API** lets you automate responses, for example sending events to Amazon EventBridge and on to a chat channel.

### Finding answers before opening a case

| Resource | What it offers |
|---|---|
| **AWS documentation** and **whitepapers** | Official reference for every service, and architecture guidance |
| **AWS Prescriptive Guidance** | Tested strategies, guides and patterns for migrations and architectures |
| **AWS Knowledge Center** | Answers to the most frequent support questions |
| **AWS re:Post** | Community questions and answers, with AWS experts taking part |
| **AWS blogs** and **AWS Skill Builder** | News, examples and training |

### Partners and Marketplace

- The **AWS Partner Network (APN)** includes **system integrators**, consulting partners that design, migrate and run workloads, and **independent software vendors (ISVs)** that sell software that runs on or integrates with AWS. Partners get training, certification and other benefits.
- **AWS Marketplace** is a curated digital catalog of third-party software, data and services that you can find, buy, deploy and manage on AWS. Charges appear on your AWS bill, and it offers tools for cost management, governance and entitlement.
- **AWS Professional Services** and **AWS solutions architects** are AWS's own experts for larger engagements and design guidance.

### Reporting abuse

If AWS resources are used for abuse, such as spam, port scanning, denial of service or illegal content, you report it to the **AWS Trust and Safety team**, whether the resources are yours or another customer's.

## How it works in practice

The cloud manager writes the support decision.

```text
Requirement                              Answer
24x7 technical help for checkout         AWS Business Support+ (minimum)
Named contact for architecture reviews   AWS Enterprise Support (TAM)
AWS-side incidents for our resources     AWS Health Dashboard, events to EventBridge
Health checks on cost, security, limits  Trusted Advisor, full checks with paid plan
Decision: Enterprise Support on the production account
```

### Opening a case at 3 a.m.

With the new plan, the on-call engineer opens the **Support Center**, chooses technical support, the service (Amazon RDS) and the severity that matches production impact. The case can also be opened from the CLI:

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

The AWS Support API used by this command requires a paid support plan.

### Routing AWS Health events

The team creates an EventBridge rule that matches AWS Health events for RDS and EC2 and sends them to an SNS topic for the on-call channel. When AWS schedules maintenance on a database host, the team sees it days ahead instead of during the incident.

### The engineers' first stop list

Before opening a case, engineers check the AWS Health Dashboard for an AWS-side event, then the Knowledge Center and AWS documentation for the error message, then re:Post. The holiday architecture review is booked with the TAM, who also arranges a review of Trusted Advisor findings.

## Common pitfalls

- **Expecting technical cases on Basic.** Basic covers account and billing help; technical support needs a paid plan.
- **Expecting a TAM on Business Support+.** A designated TAM comes with Enterprise Support and above.
- **Using old plan names.** Developer, Business and Enterprise On-Ramp are ending; learn the current lineup.
- **Confusing Trusted Advisor with AWS Health.** Trusted Advisor checks your configuration; AWS Health reports AWS events that affect you.
- **Reporting abuse through a support case only.** Abuse reports go to the AWS Trust and Safety team.

## Exam focus

- Compare the current AWS Support plans and pick the lowest one that meets a need.
- Know what Trusted Advisor checks and which plans get the full set.
- Recognize the AWS Health Dashboard and AWS Health API for events that affect your resources.
- Identify documentation, Prescriptive Guidance, Knowledge Center and re:Post as self-help resources.
- Explain the roles of the APN, system integrators, ISVs, AWS Marketplace and the Trust and Safety team.

## Summary

- Current plans: Basic, Business Support+, Enterprise Support and Unified Operations.
- Business Support+ adds 24x7 technical help; Enterprise Support adds a designated TAM.
- Trusted Advisor recommends changes for cost, performance, security, fault tolerance and limits.
- AWS Health shows AWS events that affect your account and can feed automation.
- Partners, Marketplace, documentation, re:Post and the Trust and Safety team round out the resources.
