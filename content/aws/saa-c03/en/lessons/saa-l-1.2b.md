---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: en
title: "Protecting applications at the edge: WAF, Shield, CloudFront, Cognito and API security"
summary: "Defend public applications against DDoS and web attacks and control user access with AWS WAF, AWS Shield, CloudFront, Amazon Cognito and API Gateway authorizers."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF"
    checked: 2026-11-23
    expect: ["web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield"
    checked: 2026-11-23
    expect: ["shield advanced", "ddos"]
  - url: https://docs.aws.amazon.com/cognito/latest/developerguide/what-is-amazon-cognito.html
    title: "What is Amazon Cognito?"
    checked: 2026-11-23
    expect: ["user pool", "identity pool"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-restricting-access-to-s3.html
    title: "Restrict access to an Amazon S3 origin"
    checked: 2026-11-23
    expect: ["origin access"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online ticket seller opens sales for a popular concert. During the last on-sale, bots hammered the login page, a SQL injection attempt hit the search endpoint and a volumetric attack briefly slowed the site. The mobile app also stores user passwords in its own database, which the security team wants to stop doing. You are asked to protect the application edge and to move user sign-in to a managed service.

## What you need to know

### Threat vectors outside AWS

The exam guide names threats such as DDoS and SQL injection. They map to layers of the OSI model, and AWS offers a service for each layer.

| Threat | Layer | Typical defense |
|---|---|---|
| SYN flood, UDP reflection, volumetric DDoS | 3 and 4 | AWS Shield, CloudFront, Route 53, Global Accelerator |
| HTTP flood, bot traffic | 7 | AWS WAF rate-based rules, Bot Control, CloudFront |
| SQL injection, cross-site scripting | 7 | AWS WAF managed rule groups |
| Credential stuffing, account takeover | 7 | WAF account takeover prevention, Cognito, MFA |
| Exposed origin | Network | Restrict the origin to CloudFront, security groups, private subnets |

### AWS Shield

**Shield Standard** is enabled automatically for all AWS customers at no extra charge and protects against common network and transport layer (layers 3 and 4) attacks. **Shield Advanced** is a paid subscription that adds protection for specific resources (CloudFront distributions, Route 53 hosted zones, Global Accelerator accelerators, Elastic Load Balancers, Elastic IP addresses), detection and mitigation of larger attacks, access to the Shield Response Team, cost protection for scaling charges caused by attacks and near real-time attack visibility. On the exam, Shield Standard is the default answer for "basic protection included", and Shield Advanced is the answer when the question mentions the response team, cost protection or advanced attack diagnostics.

### AWS WAF

AWS WAF is a web application firewall that inspects HTTP and HTTPS requests. You attach a **web ACL** to a supported resource: CloudFront distribution, Application Load Balancer, API Gateway REST API, AppSync API, Cognito user pool or App Runner service. A web ACL holds rules and rule groups, each with an action: Allow, Block, Count or CAPTCHA/Challenge. Rule types:

- **Managed rule groups** from AWS (core rule set, SQL database, known bad inputs, IP reputation) or from marketplace sellers. They are the quick way to cover SQL injection and cross-site scripting.
- **Rate-based rules** count requests from an IP (or other aggregation key) in a time window and block when the limit is passed. They stop simple HTTP floods and brute force.
- **Custom rules** match on IP sets, geography, headers, body, query strings and regular expressions.

WAF is regional for ALB, API Gateway and others, and global when it protects CloudFront. Start new rules in Count mode, watch the logs, then switch to Block.

### CloudFront as a security layer

Serving traffic through Amazon CloudFront hides the origin and absorbs volumetric attacks at the edge. Use HTTPS between viewers and CloudFront, and between CloudFront and the origin. For an S3 origin, use **origin access control (OAC)** so that the bucket accepts requests only from the distribution and the bucket itself stays private. For a custom origin such as an ALB, add a secret header that the origin checks, or restrict the ALB security group to the CloudFront managed prefix list. Signed URLs and signed cookies restrict access to paid or private content. Geographic restrictions block or allow countries.

### Amazon Cognito

Cognito manages sign-in for your application's customers. It has two parts:

- **User pools** are user directories. They handle sign-up, sign-in, password policies, MFA, account recovery, social and SAML or OIDC federation, and they issue JSON Web Tokens (ID, access and refresh tokens).
- **Identity pools** exchange a token from a user pool, a social provider or another identity provider for temporary AWS credentials, so a mobile app can call S3 or DynamoDB directly with scoped permissions. Identity pools also support unauthenticated guests with restricted roles.

An API Gateway REST API can use a **Cognito authorizer** that validates user pool tokens with no code. A **Lambda authorizer** runs custom logic for tokens from other systems. IAM authorization (SigV4) fits service-to-service calls. API keys and usage plans are for metering and throttling, and are not an authentication mechanism.

### Other protections for applications

Use **AWS Firewall Manager** to deploy WAF, Shield Advanced and security group policies across accounts in an organization. **AWS Network Firewall** adds stateful inspection and domain filtering inside a VPC. **ACM** supplies the TLS certificates. **Amazon Route 53** is resilient to DNS-layer attacks and supports alias records for protected endpoints.

## How it works in practice

Steps to harden the ticketing site:

1. Put a CloudFront distribution in front of the ALB. Point DNS (an alias record) at the distribution.
2. Make the ALB reachable only from CloudFront: allow the CloudFront managed prefix list in its security group and add a custom header check.
3. Create a global web ACL attached to the distribution with the AWS managed core rule set, the SQL database rule group and the IP reputation list.
4. Add a rate-based rule limiting each IP to 500 requests in five minutes on the `/login` path. Use Count first and review the sample requests.
5. Enable WAF logging to Amazon Data Firehose or S3 and review blocked requests.
6. Move sign-in to a Cognito user pool with MFA enabled. Add a Cognito authorizer to the API Gateway routes.
7. Subscribe critical resources to Shield Advanced if the business needs the response team and cost protection.

A fragment of a rate-based rule in WAFv2 JSON:

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## Common pitfalls

- **Expecting a security group to stop SQL injection.** Security groups work at layers 3 and 4. Use WAF for application payloads.
- **Leaving the origin public.** If attackers find the ALB or bucket address, they bypass CloudFront and WAF. Lock the origin down.
- **Blocking before testing.** A new rule in Block mode can cut legitimate users. Run it in Count first.
- **Mixing up user pools and identity pools.** User pools authenticate. Identity pools authorize with AWS credentials.
- **Treating API keys as security.** They identify clients for throttling. Use authorizers for access control.
- **Skipping the web ACL region rule.** A web ACL for CloudFront is created in the global scope, an ACL for an ALB in the same Region as the ALB.

## Exam focus

- Match the threat (DDoS, injection, bots) with Shield, WAF, CloudFront or rate limiting.
- Distinguish Shield Standard from Shield Advanced.
- Choose Cognito user pools for sign-in and identity pools for temporary AWS credentials.
- Pick the right API authorization method for users, custom tokens and services.
- Protect origins with OAC or prefix lists so the edge cannot be bypassed.

## Summary

- Shield Standard is automatic. Shield Advanced adds response team, cost protection and richer detection.
- WAF filters layer 7 with managed rules, rate-based rules and custom rules on a web ACL.
- CloudFront absorbs traffic and hides origins, and OAC keeps S3 private.
- Cognito user pools handle customer sign-in. Identity pools give temporary AWS credentials.
- API Gateway offers Cognito, Lambda and IAM authorizers.
- Firewall Manager applies protections across the organization.
