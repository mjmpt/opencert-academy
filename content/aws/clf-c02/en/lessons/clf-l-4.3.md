---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: en
title: "AWS Support and technical resources: choose the right escalation path"
summary: "Match current AWS Support tiers to technical escalation needs, distinguish Trusted Advisor from AWS Health, and find the right documentation, partner, marketplace, or abuse channel."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Checkout outage at 03:00
A regional retailer’s checkout API is unavailable during a holiday sale. The on-call engineer needs technical assistance, an account-specific AWS maintenance notice, and evidence about a possible configuration risk. The operations manager also asks whether the company’s Support plan can provide a named account contact for architecture review. The team must route each request to the right service and tier instead of opening one vague ticket for every concern.
:::

## Choose a Support plan from the requirement

| Current plan | Use it when the ticket requires | Service boundary to remember |
|---|---|---|
| **Basic Support** | Account or billing help, service quota increases, documentation, forums, and basic service health visibility. | It does not provide technical support cases with Cloud Support Engineers. Basic includes a selected subset of Trusted Advisor checks. |
| **AWS Business Support+** | 24x7 access to Cloud Support Engineers by phone, web, and chat, plus more than 500 Trusted Advisor checks and the AWS Support API. | Current AWS guidance lists less than 30 minutes for human engagement on business-critical system-down cases. Check the current plan page for eligibility and exact case category. |
| **AWS Enterprise Support** | A designated Technical Account Manager (TAM), strategic reviews, and up to 15-minute response for production-critical cases. | The named TAM and deeper proactive engagement are the distinguishing escalation capabilities. |
| **AWS Unified Operations** | Deeper operational partnership for critical workloads, with a designated TAM and Domain Specialist Engineer, architecture guidance, event management, and runbooks. | It is the highest engagement tier, not just another name for a standard support case. |

Support entitlements and plan names have changed. As checked on **December 24, 2026**, AWS lists Basic, AWS Business Support+, AWS Enterprise Support, and AWS Unified Operations as the current plan lineup. Existing customers on Developer Support and classic Business Support can continue their plans or choose to upgrade before January 1, 2027. Enterprise On-Ramp customers are being moved to Enterprise Support during contract renewal or in periodic batches through 2026, with advance email notice. AWS lists a GovCloud (US) exception where the legacy Developer, Business, and Enterprise On-Ramp plans remain available. Do not present a legacy name as a newly selectable plan in an ordinary commercial Region.

The published plan pages describe response targets by case severity and plan. They are targets for initial human engagement, not a promise that an incident will be fully resolved in that time. A manager who needs a designated TAM should select Enterprise Support or higher; moving from Basic to Business Support+ provides technical cases but does not by itself assign a TAM. For a live migration cutover or major launch, confirm any event-planning requirement separately. A support plan does not automatically make a change safe, nor does it replace a tested rollback.

## Route the incident to a precise source of evidence

During the checkout outage, first distinguish application symptoms from AWS-side events. An engineer can inspect the AWS Health Dashboard for account-specific scheduled changes and affected resources. AWS Health events can also be routed with Amazon EventBridge, allowing the operations team to notify its incident channel when matching events arrive. The dashboard and EventBridge event delivery are available to all AWS customers. Access to the AWS Health API depends on the plan and the current regional availability of the plan. A public service-health event is not proof that the retailer’s own resources are affected; check the event scope and affected resources before changing traffic.

AWS Trusted Advisor answers another question: “Does our AWS configuration have an issue or optimization opportunity?” Its recommendations can cover cost optimization, performance, security, fault tolerance, service limits, and operational excellence. Basic Support has all Service Limits checks and selected Security and Fault Tolerance checks, with manual refresh requirements for some checks. Business Support+, Enterprise Support, and Unified Operations provide all Trusted Advisor checks and API access. Trusted Advisor is a recommendation service; it does not automatically implement every remediation and is not the event feed for an AWS outage.

The incident team can use a simple evidence sequence. Record the affected account, Region, resource identifiers, first observed time, error message, and recent change window. Check AWS Health for matching account-specific events. Check service dashboards for independent public events. Then inspect trusted operational telemetry and a Trusted Advisor finding if the issue could stem from configuration. If an AWS Health notice names a maintenance action on a resource, record the recommended date and owner. If a Trusted Advisor finding recommends a network or security change, validate the recommendation in the relevant service and change process before applying it. Do not treat either finding as an instruction to perform an unreviewed production change.

## Find help that matches the work

AWS Prescriptive Guidance provides migration, modernization, and operational patterns. AWS Knowledge Center contains answers to common errors and service questions. AWS re:Post is the AWS community question-and-answer site, where AWS staff and community members can contribute. Documentation and best-practice papers are available even when a team does not have a paid technical support plan. The order is practical: search the exact service documentation and error text; review a relevant Knowledge Center article; consult Prescriptive Guidance when the need is a broader pattern; then use re:Post for community discussion. For a production issue that requires an AWS engineer, use a plan that permits technical support cases.

For outside assistance, the AWS Partner Network includes consulting or managed-service partners and software vendors. A Systems Integrator can help with discovery, migration, or managed operations; an Independent Software Vendor supplies a product that may run on or integrate with AWS. AWS Marketplace is a catalog where customers can discover, buy, and deploy third-party software, data, and services. A marketplace product can appear on the AWS bill, but the vendor’s own support terms can still apply. AWS Professional Services are AWS’s own specialist consulting engagements, not a third-party marketplace listing.

Report suspected abuse originating from AWS resources to the AWS Trust and Safety team using its abuse reporting channel. Examples include unsolicited email, port scanning, malicious content, or denial-of-service activity. A billing question or ordinary service outage belongs in a different channel. Preserve the observed source address, time range, destination, and relevant logs when reporting abuse, and avoid interacting with the suspected actor. A normal support case should not be used as a substitute for a Trust and Safety report.

For a CLI-based escalation process, retrieve the current service and category codes first. The following read requires a Support API entitlement. Verify the affected service and select applicable category and severity codes before filing a case.

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## Apply the escalation path to the checkout case

Suppose the retailer confirms that its own RDS endpoint is unreachable while the application task health checks fail. The on-call engineer records the database identifier, Region, start time, application error, last known successful request, and recent deployment. If the AWS Health Dashboard lists an affected RDS resource or scheduled change, the engineer links that event in the incident record. If no matching event appears, that absence does not prove that the application configuration is correct; continue the normal health and network checks. The team can open a technical case only when the subscribed plan includes technical cases. The case summary should state the business impact and observed evidence, not just “database down.”

If the team asks for 24x7 engineer access, Business Support+ is the relevant current plan capability. If the requirement includes a designated technical account contact for annual architecture reviews, Enterprise Support is the lower tier that clearly matches the stated need. Unified Operations may be considered where a critical workload needs a deeper ongoing operational relationship, specialized engineers, event management, and prepared runbooks. The buyer should compare the published cost and scope with the required engagement instead of choosing a tier from its name alone. No support plan removes the need to retain incident ownership, test recovery, and follow the organization’s change controls.

:::predict A manager asks for two controls: an alert when AWS schedules a change affecting an RDS resource, and a recurring scan for unencrypted storage or other configuration recommendations. Which services fit, and what plan fact matters if the team wants to open a technical case?
Use AWS Health, optionally integrated with Amazon EventBridge, for AWS-side events affecting the account or resources. Use AWS Trusted Advisor for configuration recommendations. Basic Support does not provide technical cases with Cloud Support Engineers; a current paid technical-support plan such as AWS Business Support+ does. A designated TAM is an Enterprise Support capability.
:::

:::warning Do not confuse an event, a finding, and an engineer response
AWS Health reports AWS events and affected-resource information. Trusted Advisor analyzes configuration against checks and recommendations. A Support case gives a permitted customer a channel to AWS technical staff. These roles differ. Confirm that an event actually names the account or resource, validate a finding with current configuration evidence, and set case severity from documented impact rather than choosing an “urgent” label to bypass the process.
:::

:::exam-lens CLF-C02 objective clf-4.3: identify technical resources and Support options
Basic handles account and billing assistance and quota increases. Business Support+ offers 24x7 technical cases and all Trusted Advisor checks. Enterprise Support adds a designated TAM and faster production-critical case response. Unified Operations adds deeper operational guidance. Trusted Advisor reviews configuration, while AWS Health reports service and account events. AWS Prescriptive Guidance, Knowledge Center, and re:Post serve different self-help purposes. AWS Marketplace is for third-party products and AWS Trust and Safety receives abuse reports.
:::
