---
id: gcpnet-l-037
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-6.1
lang: en
title: Protecting public applications with Cloud Armor
summary: Use Cloud Armor policies, WAF rules, and rate controls to filter unwanted requests while preserving legitimate
  application traffic.
origin: ai-draft
sources:
- url: https://cloud.google.com/armor/docs/security-policy-overview
  title: Security policy overview (Google Cloud Armor)
  checked: '2026-12-13'
  expect:
  - Layer 7 filtering
  - allow, deny, rate-limit, or redirect requests
- url: https://cloud.google.com/armor/docs/waf-rules
  title: Preconfigured WAF rules overview (Google Cloud Armor)
  checked: '2026-12-13'
  expect:
  - compiled from open source industry standards
  - can be tuned
- url: https://cloud.google.com/armor/docs/rate-limiting-overview
  title: Rate limiting overview (Google Cloud Armor)
  checked: '2026-12-13'
  expect:
  - Throttle
  - Rate-based ban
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
A regional ticketing company sees credential stuffing against its public booking API. Requests arrive through a global external Application Load Balancer, and the backend is shared by the web and mobile clients. The security lead wants common web attack signatures blocked near the edge, while a short traffic spike is investigated without disrupting legitimate customers. You need to choose policy controls, stage them safely, and understand where those controls apply.
:::

## What you need to know

### Policy placement and request flow

Cloud Armor security policies contain ordered rules evaluated against requests to a protected resource. They can filter attributes from network addresses through HTTP request details. For an application behind a supported load balancer, the policy can act before a request reaches the backend. This matters when an attack consumes backend capacity: dropping matching traffic at the edge reduces work sent toward the service and keeps unwanted requests out of the VPC path.

A policy object alone does not protect an application. The backend service must have the intended policy attached. During inventory, list backend services and verify their attachments. A second backend, a canary service, or a separately managed serverless NEG can be exposed if it is omitted. Treat attachment as part of the change, not as an assumed side effect of creating the policy. IAM duties can be separated: policy administrators manage rules, while a network administrator can attach a policy to a backend service.

Rules are evaluated according to configured priority. Build a deliberate order: narrow exceptions first, targeted protections next, and a final default behavior consistent with the service’s access model. A broad allow above a protective rule can make the latter unreachable. Conversely, an overly broad deny can block health checks, partner traffic, or customers behind shared carrier addresses. Review the expression, priority, action, and target together. A rule is not meaningful when it exists in a policy that is not attached to the live backend.

### WAF signatures and tuning

Preconfigured WAF rules package groups of attack signatures, including categories such as SQL injection and cross-site scripting. They are useful when the application team cannot maintain a custom expression for every signature. The rule evaluates request data against known patterns. It does not repair vulnerable application code, validate authorization decisions, or guarantee that every malicious request is recognized.

Start new or changed WAF protections in preview where feasible. Inspect request logs for matches, identify which application routes and parameters triggered them, and have service owners test representative transactions. A legitimate search field can resemble an attack pattern. Tuning can exclude a specific request field or signature where the documented controls allow it. Keep the exception as narrow as possible, record why it exists, and retest after application changes. A global disable discards protection for every route to solve a problem that may affect one input.

Cloud Armor also supports threat intelligence and bot-related controls. Use the supported feature that matches the actual signal and policy tier. A geolocation match, an IP reputation signal, a bot classification, and a WAF signature are different evidence. Do not treat a country restriction as an application-layer exploit detector. Do not describe a rate limit as a complete bot solution. Layer controls so each rule has a clear purpose and owner.

### Rate limits and DDoS controls

Rate-based rules can throttle requests or apply a temporary ban after a client exceeds a threshold. A throttle is appropriate when excessive traffic should be constrained while some requests continue. A ban is appropriate when the policy calls for temporarily blocking a client after a defined burst. Choose the key carefully. An IP key can combine many legitimate users behind a corporate proxy or carrier NAT. A header or cookie key may distinguish users, but only when the application supplies a trustworthy and stable value. Missing or invalid key values can fall back to broader aggregation behavior, so test those cases.

The configured threshold applies per associated backend. If the same policy protects two backend services, the threshold is not necessarily a single shared quota across both. Calibrate using observed request rates and normal peak periods. Preview rules and examine logs before enforcement when the service can tolerate a tuning phase. Include client retry behavior in the plan: a 429 response can cause a poorly designed client to retry more aggressively.

Cloud Armor provides application policy controls and advanced network DDoS capabilities for specified external resources. It is not a substitute for application capacity planning, identity controls, or firewall rules inside the VPC. Confirm that the protected resource type is supported and that traffic actually traverses the load balancer protected by the policy. Direct paths to a backend can bypass the intended edge inspection.

### Evidence and operational ownership

Do not infer that a policy blocks every request merely because its status is active. Verify association, rule priority, preview versus enforcement action, and whether the client request matches the expression. Check health checks and legitimate edge cases as well. If a request reaches the backend, determine whether the policy matched, whether the rule action was enforced, or whether the request used another path. This sequence narrows the diagnosis without weakening unrelated protections.

## How it works in practice

A change ticket asks for SQL injection protection on `/search` and a temporary response to credential stuffing. First map the URL map and backend service. Verify that both production backends are in scope. Review the current policy and identify earlier rules that could allow the request before the WAF evaluation.

Create or update a backend security policy using the Cloud Armor policy workflow. For an initial rollout, add the suitable preconfigured WAF expression in preview. Keep the match limited to the intended service if policy architecture permits. Send representative normal search requests and inspect request logs. Confirm that known benign search terms are not unexpectedly matched, then switch the rule to enforcement after the application owner accepts the results.

For the burst, choose a rate key that represents a client fairly. If all users share a NAT address, per-IP throttling may affect a whole office. If the application has a validated session cookie, a cookie key may offer better separation. Set an operationally justified threshold based on baseline traffic, and test the behavior on each associated backend. Define how support staff can identify a rate action and when a temporary exception is allowed.

Before rollout, compare the policy and backend attachment against the intended target list. After rollout, verify logs for both matched and ordinary requests, test the customer application workflow, and monitor backend request volume. If a false positive appears, preview or narrow the offending match rather than disabling the complete policy. If traffic still reaches an unprotected backend, correct the attachment or close the alternate path.

## Comparison

| Control | Best fit | Main caution |
|---|---|---|
| WAF signature rule | Detecting request patterns associated with common web attacks | A signature can match valid application input and needs tuning |
| IP-based throttle | Constraining a noisy source with a distinct public address | Shared NAT addresses can group many users |
| Cookie or header rate key | Separating clients when the application supplies a trustworthy value | Missing or spoofable values can undermine the intended grouping |
| Network firewall rule | Controlling permitted network flows to workloads | It does not replace HTTP-aware edge inspection |

```oca-lab
{
  "id": "gcpnet-l-037-armor-tuning-branch",
  "title": "Tune edge protection from request evidence",
  "start": "waf",
  "nodes": {
    "waf": {
      "prompt": "A preview WAF rule matches a valid quoted search phrase. The request succeeds and reaches the attached backend. What is the safest next action?",
      "choices": [
        {
          "label": "Disable the entire Cloud Armor policy so the search request cannot match again.",
          "verdict": "avoid",
          "outcome": "Unrelated edge protections are removed",
          "explain": "One benign match does not justify removing all controls. Keep the rule observable and narrow the exception after application-owner validation."
        },
        {
          "label": "Keep preview enabled, test representative searches, and scope any approved exception to the confirmed benign field or signature.",
          "verdict": "best",
          "next": "rate",
          "outcome": "Protection remains observable while the false positive is isolated",
          "explain": "The successful request and correct attachment make a broad policy outage unlikely. Narrow testing preserves other WAF coverage and gives the owner evidence for enforcement."
        }
      ]
    },
    "rate": {
      "prompt": "The policy’s rate rule groups an entire office behind one NAT IP, and ordinary users receive throttling during peak hours. Which adjustment best fits the evidence?",
      "choices": [
        {
          "label": "Lower the threshold and ban the shared address for longer so the noisy clients stop.",
          "verdict": "avoid",
          "outcome": "The change increases impact on legitimate users",
          "explain": "The NAT address represents many users, and the observed problem is over-grouping. A stricter IP ban would amplify the false positive."
        },
        {
          "label": "Review a trustworthy application cookie or header key and recalibrate per-backend thresholds against normal peak traffic.",
          "verdict": "best",
          "outcome": "Client grouping and backend scope are tested separately",
          "explain": "A shared IP combines many users. A validated key can separate clients, while per-backend testing prevents a threshold assumption from causing another outage."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Creating a policy without attaching it.** Verify every production backend service and alternate path.
- **Enforcing a new WAF rule immediately.** Preview, inspect matches, and test valid application requests first.
- **Using a broad allow at a higher priority.** Check rule ordering so intended protections can execute.
- **Treating a shared IP as one person.** Consider proxies, NAT, and user identity before setting a per-IP threshold.
- **Assuming the threshold is global across backends.** Validate its per-backend effect for the policy’s associations.
- **Disabling all WAF checks for one false positive.** Narrow the exception and document its owner and reason.
:::

:::predict A Cloud Armor WAF rule in preview matches a search request containing a legitimate quoted phrase. The request succeeds, and logs show the expected backend association. The same policy has a per-IP rate rule, while many employees share one office NAT address. What should the service owner change first?
Keep the WAF rule in preview and investigate a narrow exception for the specific benign field or signature after testing representative search inputs. Do not disable the full policy. Separately evaluate the rate key because the shared NAT address groups many employees; use a trustworthy application key if supported and test missing values. The successful request and correct association rule out an absent policy attachment as the immediate explanation.
:::

:::exam-lens Exam focus
- Identify the supported edge policy that filters requests before they reach a backend.
- Distinguish WAF signatures, rate-based controls, threat intelligence, and network firewalling.
- Select a rate key that matches the client identity and account for shared addresses.
- Verify policy attachment and priority, not only the existence of rules.
- Use preview and request logs to tune a defensive change safely.
:::

## Summary

- Cloud Armor evaluates ordered rules for requests to protected resources.
- A policy must be associated with the relevant backend service to provide protection.
- Preconfigured WAF rules offer signature groups that may need application-specific tuning.
- Throttling and rate-based bans solve different traffic-control needs.
- Rate-limit keys and thresholds must reflect real client behavior and backend scope.
- Preview, logs, owner review, and narrow exceptions reduce avoidable customer impact.
