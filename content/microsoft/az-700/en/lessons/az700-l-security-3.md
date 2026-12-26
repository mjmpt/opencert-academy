---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: en
title: Design and configure Azure WAF policies
summary: Place WAF policies at the correct HTTP enforcement point, tune managed and
  custom rules, and move from detection to prevention with log evidence.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft
    Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft
    Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
A retail company runs a public storefront through Azure Front Door and a regional ordering application behind Application Gateway. A security review requires managed protections for common web attacks, but the application team has custom query parameters that may trigger false positives. The team must choose the right WAF placement, tune policy behavior safely, and bind policies to the intended listener or endpoint.
:::

## What you need to know

### What a WAF evaluates

A web application firewall inspects HTTP requests for patterns associated with application-layer attacks. Azure WAF policies contain the operating mode, managed rule sets, custom rules, and exclusions. Managed rules provide vendor-maintained detection logic for common threats. Custom rules express application-specific conditions such as source IP restrictions or request attributes. Exclusions prevent selected request components from being inspected by particular managed rules when a confirmed false positive affects legitimate traffic.

An exclusion is a narrow exception, not a way to turn off protection globally. Identify the exact rule, match variable, and selector that produces a false positive. Confirm the application genuinely needs the excluded input. Keep the exception scoped to the smallest applicable policy and record why it exists. Broad exclusions can hide malicious content in fields that still need inspection.

### Front Door and Application Gateway placement

Azure Front Door is a global edge service suited to internet-facing applications that need global HTTP entry and edge delivery. Its WAF policy is associated with Front Door resources such as a domain or route endpoint according to the policy scope. Application Gateway is a regional application delivery service, and its WAF protects traffic passing through that gateway. Its WAF policy can be associated at gateway, listener, or path-based rule scope. The scope determines which requests inherit the policy.

Choose the WAF location that matches the actual request path. If users enter through Front Door and then reach an Application Gateway origin, both services may be part of the path, but each policy protects traffic at its own enforcement point. Do not treat a WAF policy as an independent network filter that protects a backend which users can reach through another unprotected route. Restrict alternate paths where the architecture requires inspection.

### Detection and prevention modes

Detection mode evaluates requests and logs matches without blocking them. Use it during initial tuning or when investigating a suspected false positive. It is not active protection. Prevention mode takes the configured action for matched requests, which commonly includes blocking and logging. Plan a controlled transition: observe real traffic, review logs, adjust only justified exclusions or rule settings, and then enable prevention with monitoring and a rollback plan.

Do not infer that a policy is protecting traffic merely because it exists. The policy must be enabled, associated with the right resource scope, and on the traffic path. Confirm diagnostic settings and review the correct WAF log destination. A policy in detection mode can report attack-like matches while allowing the request to reach the application. This behavior is useful during tuning but does not meet a requirement to block those requests.

### Managed rule sets and custom rules

The available managed rule sets and versions depend on the WAF product and tier. Check the current product documentation before selecting a rule set. A newer ruleset can improve coverage but may change matches and increase false positives. Stage rule-set changes in detection mode, examine logs, and test representative application behavior before moving to prevention.

Managed rules and custom rules serve different purposes. Managed rules detect known attack patterns across request components. Custom rules encode local policy, such as allowing a known partner range or blocking a disallowed method. Their evaluation order and action are important. A custom allow can affect whether later inspection applies, depending on the product and rule semantics. Consult the specific Front Door or Application Gateway rule documentation rather than assuming that a rule with the same label behaves identically in both products.

### Compare policy decisions

| Need | Front Door WAF | Application Gateway WAF |
| --- | --- | --- |
| Protect a global HTTP entry point | Associate policy with the Front Door scope that receives the domain or route | Not the global edge enforcement point |
| Protect a regional gateway listener | May inspect earlier at the edge, but does not replace gateway scope | Associate policy with gateway, listener, or path scope as required |
| Observe possible false positives | Detection mode logs matches and allows requests | Detection mode logs matches and allows requests |
| Block matched requests | Prevention mode applies configured actions | Prevention mode applies configured actions |
| Exempt a confirmed request field | Configure a narrow exclusion in the policy | Configure a narrow exclusion in the policy |

## How it works in practice

The storefront team begins with a Front Door WAF policy in detection mode. The ordering API behind Application Gateway has its own policy because the regional listener is also a direct entry point for approved partner traffic. Security identifies a query argument named `searchText` that triggers a managed rule for a documented legacy query format.

Use the portal to create the policy for the correct product, select an appropriate managed rule set supported by the deployed tier, and start in detection mode. Associate the Front Door policy with the intended Front Door domain or route. For Application Gateway, select the gateway, listener, or path rule that actually handles the request. Avoid applying a listener-level policy to an unrelated host when its requirements differ.

A safe tuning cycle looks like this:

1. Send normal storefront and API traffic through the WAF enforcement point. Verify the origin cannot be reached through an unintended public path.
2. Enable diagnostic logs and record the time, request path, matched rule, action, and policy scope for each reported event.
3. Reproduce the legitimate request in a test environment and confirm which precise request component triggered the match.
4. Add a narrow exclusion for the exact variable and selector only if the application requires it. Do not exempt the entire query string to silence one match.
5. Retest both the legitimate request and representative attack-like requests. A test that confirms only the business request can miss a broadened bypass.
6. Switch to prevention mode after owners accept the log evidence and exclusions. Monitor blocked requests and retain a rollback procedure.

An Application Gateway policy can be created through the portal or ARM/Bicep resources. A simplified resource declaration shows the association concept; production values such as rule set type and version must match current supported values for the deployed gateway.

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

This policy resource still needs a managed rule configuration and an association to the intended Application Gateway scope. Review the API version and schema in current Microsoft documentation before deployment. An incomplete policy declaration is not a production-ready WAF configuration.

When a request is blocked after switching to prevention, correlate the client request with the WAF log and matched rule. If the event is legitimate, identify the narrowest safe tuning change. If it is malicious, preserve the block and use the log as incident evidence. Check the application response separately because a 403 can also originate from application authorization or another proxy.

### Worked WAF tuning review

Keep request evidence precise: product, listener or route, source, timestamp, request path, matched rule, action, and the component named in the log. Front Door and Application Gateway may both inspect a request, so identify which enforcement point generated the event. A successful response at the edge does not establish that a regional gateway accepted the same request, and one policy's exclusion does not carry over to another policy.

Detection mode can help an owner observe matches while tuning, but it does not block them. Prevention mode can block a legitimate request when a managed rule interprets an application-specific field as suspicious. Reproduce the request in a test environment, determine whether the application needs the field, and scope any exception to the smallest selector and policy. Then test a normal business request and a representative attack-like request. Review the result with application and security owners before promoting the policy change. If the evidence does not establish a false positive, preserve protection and investigate the application behavior instead.
:::predict An Application Gateway WAF policy in prevention mode blocks a partner webhook, while Front Door requests to the storefront still succeed. The WAF log names a managed rule and a specific request field. What should the operator verify before changing the policy?
Confirm the request entered through the expected Application Gateway listener, inspect the matched rule and field, and reproduce the legitimate webhook in a controlled environment. If the application requires that field, consider only a narrow exclusion for the confirmed variable and selector, then retest legitimate and attack-like requests. Keep Front Door evidence separate because the policies protect different enforcement points. Do not disable the managed rule set globally to restore one request.
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "Tune one WAF false positive without weakening the policy",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "In detection mode, the Application Gateway WAF log shows a managed rule match on `searchText` for a valid partner webhook. What should the policy owner do before enabling prevention?",
      "choices": [
        {
          "label": "Reproduce the valid request, confirm the required field, and test a narrow exclusion plus attack-like requests.",
          "verdict": "best",
          "outcome": "The owner can tune the confirmed application conflict while checking that malicious patterns remain detectable.",
          "explain": "Exclusions should target the smallest confirmed variable and selector. Validate both business traffic and representative attack-like input before changing enforcement.",
          "next": "second"
        },
        {
          "label": "Disable the managed rule set because one valid request matched it.",
          "verdict": "avoid",
          "outcome": "The change removes broader protections without establishing that all matching traffic is safe.",
          "explain": "A single false positive does not justify disabling unrelated managed detection. Reproduce the request and identify the exact rule and variable first."
        }
      ]
    },
    "second": {
      "prompt": "The exclusion is tested. What must be checked before declaring that the WAF protects the storefront and partner route?",
      "choices": [
        {
          "label": "Rely on the policy resource name and one successful storefront response as proof of both routes.",
          "verdict": "avoid",
          "outcome": "The partner route may remain unprotected even while the storefront request succeeds.",
          "explain": "A policy’s existence does not prove association or enforcement for every path. Validate each product scope and the corresponding request evidence."
        },
        {
          "label": "Verify policy association at the actual Front Door and Application Gateway scopes, then confirm no unintended direct path bypasses inspection.",
          "verdict": "best",
          "outcome": "The review checks that each request path reaches the policy intended for its enforcement point.",
          "explain": "A WAF policy protects only traffic that reaches its associated scope. Check the actual route and listener and test any alternate origin path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Leaving a production policy in detection mode.** Detection reports matches but allows them. Move to prevention when tuning is complete and the requirement is active blocking.
- **Creating a policy without associating it.** Verify the policy scope on the actual Front Door endpoint or Application Gateway listener and route.
- **Assuming the edge policy protects direct origin access.** Review alternate public routes and close paths that bypass the intended enforcement point.
- **Adding a broad exclusion for one false positive.** Exempt only the exact request component and rule that have been validated.
- **Copying a rule-set choice across products without checking support.** Confirm the tier, product, and current rule-set version.
- **Treating a blocked request as proof that the WAF caused it.** Correlate timestamps, policy, rule, and diagnostic logs before changing configuration.
:::

:::exam-lens Exam focus
- Select Front Door or Application Gateway WAF placement from the traffic architecture.
- Distinguish detection mode from prevention mode and state the effect on requests.
- Configure a policy with managed rules, custom rules, and narrowly scoped exclusions.
- Choose an appropriate policy association scope for domains, gateways, listeners, or paths.
- Diagnose a false positive using WAF logs before tuning the policy.
:::

## Summary

- WAF policies hold mode, rules, and exclusions.
- Detection mode observes and logs. Prevention mode enforces configured actions.
- Front Door and Application Gateway protect different points in an HTTP path.
- Policy association scope determines which requests receive protection.
- Tune false positives with evidence and narrow exclusions.
- Confirm direct origin paths do not bypass the intended WAF.
