---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: en
title: "Protecting applications at the edge: AWS WAF, Shield, CloudFront and API authorization"
summary: "Choose an edge control, verify a staged AWS WAF rollout and keep application authorization tied to the caller's permissions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A checkout protection change blocks legitimate customers
A ticketing company adds an AWS WAF rule group before its next sale. A staging test flags a legitimate checkout request. The public CloudFront entry point should continue to route valid requests, and private order details must remain accessible only to the correct signed-in customer. The change ticket needs evidence for the filter, the origin path and customer authorization separately.
:::

## Decide which control handles which request

| Requirement | Service or control | Verification |
|---|---|---|
| Inspect and apply policy to HTTP requests | AWS WAF protection pack, also called a web ACL | Rules observed, scope, priority, action and intended associated resource |
| Mitigate classes of distributed denial-of-service events | AWS Shield | Coverage of the protected endpoint and any selected Advanced protection scope |
| Cache reusable content and route origin requests | CloudFront | Behavior, origin access restriction and client response |
| Authenticate users and issue application tokens | Amazon Cognito user pool or another compatible identity provider | Sign-in, issuer, audience and the intended token scope |
| Enforce the caller's permission for the specific order | API Gateway authorizer and application authorization | Positive and negative tests of the protected operation |

AWS WAF evaluates the web requests sent to an associated supported resource. A protection pack can contain AWS Managed Rules, custom rules and rate-based rules. Rule priority and action affect the result. If the team has both a CloudFront distribution and a separate Regional endpoint, confirm which resource is associated with its intended protection pack. Test the actual request path. CloudFront origin access restriction and the WAF rules at the edge address different controls. Configure the origin so it accepts the intended connection path and verify it as part of the rollout. For an ALB origin, use an AWS-documented origin restriction appropriate to the architecture instead of assuming clients will always use the CloudFront address.

AWS Shield Standard provides automatic baseline protections for supported AWS services. AWS Shield Advanced addresses additional DDoS protection requirements for covered resources when appropriately configured. Check the service's conditions and the actual protected assets before relying on any particular protection or response capability. A distributed volumetric event and a misconfigured API authorization rule require different evidence and owners.

## Introduce filtering in stages

Start with ordinary valid staging traffic representing checkout, sign-in, a catalog search and expected partner requests. Review the [AWS WAF testing guidance](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html) and inspect the new rules in count mode before enforcing them. Include the production rollout review AWS recommends once staging behavior is understood. Count mode shows matches without that rule's blocking action. Another terminating rule can still decide the request. Review matches, status codes, latency and the change's precise effect before enabling a blocking action.

Rate-based rules aggregate requests using configured criteria, evaluation window, request limit and action. Decide what the aggregation represents for the site. For example, many real customers can share a corporate internet address, so an address-only threshold that looks acceptable in an individual browser test can surprise an enterprise customer. Count typical purchase-window requests from approved samples and review whether they cross the proposed threshold. Choose the combination of protections that meets the deployment requirements and record the reason.

Keep a controlled rollback to the last approved ruleset and verify which existing rules should still apply after a rollback. A test where only the expected status code is checked can miss a redirect or a failure returned by the origin. Record whether the response came from the edge control, API authorizer or business service. Compare the customer-facing result and its matching observability signals.

## Inspect the staged configuration with the documented AWS CLI

The [AWS CLI get-web-acl reference](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html) uses the name, ID, scope and Region to locate a WAF protection pack. For a CloudFront-scoped pack, use `CLOUDFRONT` and `us-east-1` for the CLI call. For a Regional attachment, use its Region and `REGIONAL`. This read-only version assumes you have an existing training pack. Substitute the sample name and ID.

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

Record whether the intended rule uses a count or an enforcement action. When inspecting a managed rule group, check both the group override and any individual rule action overrides in the full configuration. The projection above shows the group-level setting. Confirm which distribution or Regional resource uses the inspected pack. If the pack is correct but the target association points to another one, the intended stage of the rollout is not active on the tested route. Use matching timestamps from WAF metrics and the protected service to compare changes.

## Authorize the customer separately from request filtering

For an API Gateway HTTP API, a JWT authorizer can check an identity provider's issuer, audience and relevant token claims. Configure required authorization scopes on the protected route when appropriate. For the order details API, a correctly authenticated customer still only has permission to retrieve their own order. The application must enforce that resource-specific ownership decision. Test a valid customer retrieving their synthetic order, a signed-in test customer requesting an order it does not own and a request without the required authentication. Store test outcomes without recording tokens or sensitive order data.

Keep the checkout, catalog and protected account behaviors explicit. Cache public versioned assets where appropriate and configure private responses to avoid sharing customer-specific data. Test that the expected authorization state reaches the application when cache behavior and origin request options are involved. A positive test is a real synthetic purchase and account view under the updated controls. A negative test confirms that an out-of-scope test identity cannot see the data. Perform both in the controlled release exercise before enabling blocking rules and after the next configuration adjustment.

:::exam-lens Choose the control that makes the requested decision
WAF filters web requests, Shield addresses DDoS protection, and CloudFront serves the edge and origin path. A token authorizer checks access to the API route, while the application still decides which records the authenticated customer may access.
:::

## Choose a promotion threshold and a rollback trigger

Before introducing a new WAF rule, capture allowed requests per route, response status and the number of WAF matches. Keep the same regional or CloudFront scope for observation and enforcement. Review matches during one busy interval and one quiet interval. Include a browser checkout request and a service-to-service request that uses an approved client. A false positive on the order confirmation path can count as a serious business incident even when the overall request error rate stays flat.

Give the change owner a short checklist. Confirm the rule name and priority, review sampled requests with sensitive-data handling in place, record the release time and identify who can restore the reviewed count behavior. After promotion, compare the WAF count with edge responses and application logs. If a valid request begins failing, first identify the layer that rejected it. Adjust the narrow rule scope after a reproduction in a training environment, then repeat the allowed request tests before promoting again.
