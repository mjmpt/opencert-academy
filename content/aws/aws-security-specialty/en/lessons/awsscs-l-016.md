---
id: awsscs-l-016
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: en
title: Place edge controls at the request boundary
summary: Choose and associate AWS WAF protections at a public application edge, then
  validate their effect without disrupting legitimate traffic.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - fine-grained control over all of the HTTP(S) web requests
  - test and tune them in a staging or testing environment
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: '2026-12-13'
  expect:
  - worldwide network of data centers called edge locations
  - specify origin servers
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
A regional retailer serves its storefront through Amazon CloudFront, with an Application Load Balancer as the origin. During a promotion, credential stuffing and injection probes rise sharply, while customer support reports that some normal checkout requests are already failing. The security engineer must put request controls at the public edge, preserve the origin path, and prove that new rules will not block legitimate buyers.
:::

## What you need to know

### Define the boundary

Amazon CloudFront accepts viewer requests at edge locations and obtains content from a configured origin when it does not have a usable cached copy. A protection pack, also called a web access control list or web ACL, applies AWS WAF rules to HTTP or HTTPS requests for supported resources. CloudFront distributions are supported resources. The web ACL can evaluate request attributes such as source IP, country, strings, regular expressions, and request component size. A rule expresses both a match condition and an action. This separates detection logic from the decision to allow, block, count, or use a challenge action.

The edge is useful because a request can be evaluated before it reaches the application origin. That does not make the origin private by itself. If the load balancer remains directly reachable, a client can bypass CloudFront and its WAF association. Restrict direct origin access using an appropriate architecture control, and verify that health checks and approved administrative paths still work. Do not rely on obscurity of the distribution hostname.

### Choose the resource scope

When creating a web ACL, select the resource type and scope that match the deployment. CloudFront-scoped resources are managed through the global CloudFront context, while Regional resources such as an Application Load Balancer use the resource's Region. A scope mismatch can make an ACL unavailable for association even when its rules look correct. A web ACL is then associated with the protected resource. Reusable rule groups let a team maintain shared logic, while ACL-level rules can implement application-specific exceptions.

The default action matters. If no rule terminates evaluation, the default action determines the result. A permissive default with targeted blocking rules is common for an existing public site, but it requires carefully selected match criteria. A restrictive default can reduce exposure but may deny essential paths or clients if allow rules are incomplete. Model the entire request path, including static assets, APIs, callbacks, and monitoring probes, before changing the default.

### Tune before enforcement

AWS recommends testing changes in staging or a test environment, then running production rules in count mode before enabling blocking. Count mode reveals matches while allowing the request to continue. Compare matches with application logs and known business flows. A managed rule group can identify common patterns, but its match may be a false positive for a valid application request. Scope-down statements, exclusions, or a more specific rule may be appropriate after investigation. Avoid turning off an entire protection group to fix one narrow false positive.

WAF configuration updates are not necessarily visible everywhere at the same instant. AWS documents propagation taking from seconds to minutes, during which different locations can temporarily apply different versions. A change plan must therefore include observation after deployment, and incident responders should not assume an immediate rollback has reached every edge location. Record the change time, rule version, observed request identifiers, and affected paths.

### Distinguish edge protections

AWS WAF is a request-inspection and filtering control for HTTP(S) traffic. CloudFront is a content delivery network and application entry point. AWS Shield provides protection against distributed denial of service attacks. These services can complement each other, but they answer different questions. A WAF rule that blocks a malicious URI does not replace capacity planning or DDoS response. A CDN cache can reduce origin load for cacheable content but does not make dynamic application logic immune to abuse.

| Control | Primary job | Operational question |
|---|---|---|
| CloudFront | Route and serve content through edge locations | Which origin and cache behavior serve this request? |
| AWS WAF web ACL | Match HTTP(S) request attributes and take configured actions | Which requests should be counted, challenged, allowed, or blocked? |
| AWS Shield | DDoS protection for supported AWS resources | How is volumetric or protocol-level attack impact mitigated? |
| Origin access restriction | Limit direct access to the application origin | Can clients bypass the intended edge path? |

## How it works in practice

The engineer starts with a staging distribution that mirrors the production behaviors. They identify the CloudFront distribution, confirm its origin and alternate domain names, and create a CloudFront-scope web ACL. They add a managed rule group and a narrow rate-based rule for a sensitive login path. During initial evaluation, the actions are set to count. The team sends representative requests through the staging hostname, including checkout, login, API, and static content paths.

Next, the engineer compares WAF sampled requests and logs with application access logs. They see a rule match on a checkout JSON field used by the application. Instead of disabling the whole group, they document the field and adjust the inspection scope or add a carefully bounded exception. The exception must not cover the login endpoint or unrelated paths. The team repeats staging validation and reviews the resulting match set.

For production, they associate the tested ACL with the distribution, initially keep new detections in count mode, and observe a representative business cycle. If counts correspond only to known malicious traffic, the team changes the targeted actions to block in a scheduled window. They monitor error rates, customer reports, WAF metrics, and origin logs. The change ticket records the old and new action, the tested paths, the rollback procedure, and the time needed for propagation.

An infrastructure-as-code review should make the scope and association explicit. The following is an illustrative fragment, not a complete deployable ACL. The resource uses CloudFront scope and references a previously defined ACL ARN.

```hcl
resource "aws_wafv2_web_acl_association" "storefront" {
  resource_arn = aws_cloudfront_distribution.storefront.arn
  web_acl_arn  = aws_wafv2_web_acl.edge.arn
}
```

Provider and resource syntax can change, so validate the exact resource schema against the AWS provider version in use. The security review should also inspect the web ACL's rules, default action, scope, logging configuration, and origin restrictions. Association alone does not demonstrate that a rule is effective or safe.

:::predict Checkout requests are already failing during the promotion, and the proposed WAF rule matches both probes and some normal requests. Should the team switch the rule directly to blocking?
No. Keep the candidate rule in a count or otherwise non blocking evaluation state while reviewing sampled requests and logs for legitimate checkout matches. Confirm the ACL scope and association, identify the exact matching condition, and test representative customer requests. Narrow or exclude the condition only when the evidence supports the change, then deploy through the change process and monitor both blocked requests and service health. The origin remains a separate boundary, so verify its restriction independently from edge rule tuning.
:::

:::warning Common pitfalls
- **Associating the wrong scope.** Check whether the protected service requires CloudFront or Regional scope before creating the ACL.
- **Blocking on first observation.** Use staging and production count mode to find false positives before enforcement.
- **Assuming the origin is protected by association.** Test whether the load balancer accepts direct public requests and restrict bypass paths.
- **Using a broad exception for one false positive.** Bound exclusions to the specific rule, path, or request component that was investigated.
- **Expecting instant global propagation.** Monitor during the documented propagation interval and verify behavior from relevant locations.
- **Treating WAF as complete DDoS protection.** Match the control to the threat, and include Shield and origin capacity considerations where appropriate.
:::

:::exam-lens Exam focus
- Select a web ACL when controls must inspect and act on HTTP(S) request attributes.
- Match CloudFront and Regional ACL scope to the protected resource.
- Use count mode and representative testing to reduce false-positive risk.
- Distinguish CloudFront delivery, WAF request filtering, and Shield DDoS protection.
- Verify that an exposed origin cannot bypass the intended edge controls.
:::

## Summary

- CloudFront routes viewer requests through edge locations and retrieves content from configured origins.
- AWS WAF web ACLs apply request-matching rules to supported resources, including CloudFront.
- Test new rules in staging and count mode before enabling production blocking.
- Scope, default action, association, and origin reachability all affect the security outcome.
- Propagation can take seconds to minutes, so observe changes after deployment.
