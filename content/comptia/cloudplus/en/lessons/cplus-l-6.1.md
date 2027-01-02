---
id: cplus-l-6.1
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-6.1]
lang: en
title: "Deployment failures: quotas, throttling, sizing and deprecations"
summary: "Separates the failure signatures a deployment leaves behind, from account quotas and API throttling to sizing, permissions and deprecated components, and shows which check comes first."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html
    title: "Throttling for APIs in API Gateway (AWS)"
    checked: 2027-01-02
    expect:
      - "429 too many requests error responses"
      - "token bucket algorithm"
  - url: https://learn.microsoft.com/en-us/azure/quotas/quotas-overview
    title: "Azure quotas overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "non-adjustable quotas"
      - "there's no cost associated with requesting a quota increase"
  - url: https://docs.aws.amazon.com/general/latest/gr/aws_service_limits.html
    title: "AWS service quotas (AWS)"
    checked: 2027-01-02
    expect:
      - "request-service-quota-increase"
      - "increases are not granted immediately"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Marlowe Assurance Frankfurt window

Marlowe Assurance opened a change window to add a second claims-processing cluster in the Frankfurt region. The template applied cleanly, but the sixth virtual machine failed with a quota error. An engineer raised a support request and moved on to the API gateway, where the nightly batch had started receiving 429 responses. By the end of the window the team had two failures, one support ticket with no answer yet, and a director asking whether the provider was out of capacity. The answer depends on which limit was hit and whether the team had checked the account before the window opened.

:::

## Reading the failure before editing the template

A failed deployment leaves a signature, and the signature decides the fix. Three families cover most cases. Admission failures stop a resource from being created: a quota, a permission, or a policy. Runtime failures happen after a resource exists: throttling, undersizing, or a health check that never passes. Definition failures happen before or during creation because the template names a component, image, or API version that the provider no longer supports.

Copy the exact error code and message, the region, the account or subscription, and the time. Then ask whether the failure happened before any resource was created, during creation, or after the resource started. That single question rules out whole classes of cause and prevents the team from changing a template that was never the problem.

## Quotas are counted per account and per region

Azure describes a quota as the assigned number of resources for a subscription, with each quota tracking one countable item such as virtual machines, storage accounts, or API calls. Each subscription has a default value, and a quota is either adjustable or non-adjustable. Adjustable quotas can be raised through the portal or the quota API; non-adjustable quotas have a hard limit and may require redesigning the deployment or asking the provider about alternatives. Requesting an increase has no cost, because charges follow resource usage.

AWS makes the same distinction under a different name. Each account has default quotas, formerly called limits, and each quota is region-specific unless the documentation says otherwise. Some quotas can be raised and some cannot. A new or lightly used account may actually have a value below the published default. An approved increase is not immediate, so a deployment window planned for today cannot rely on a request submitted this morning.

| Failure signal | What it measures | Can it be raised | First check |
|---|---|---|---|
| Azure quota error | Count of one resource type in a subscription and region | Adjustable quotas yes; hard limits require another plan | Quotas page or quota API |
| AWS quota error | Count of one resource type in an account and region | Some quotas yes, some no | Service Quotas console or CLI |
| API 429 response | Request rate over a short interval | Account-level rate may be raised on request | Stage, method, and client throttle settings |
| Health check timeout | CPU, memory, disk, or application response | No, it is a sizing choice | Metrics for the instance and its dependencies |

The arithmetic is usually simple and worth doing before a ticket is opened. A subscription with a 40 vCPU regional quota cannot host six servers at 8 vCPU each:

```text
needed_vcpu = instances x vcpu_per_instance
            = 6 x 8
            = 48 vCPU
shortfall = 48-40
          = 8 vCPU
```

Two correct options follow from that number. Request 8 more vCPU, which may take time, or change the plan to five servers at 8 vCPU, which fits the 40 vCPU quota exactly. Resizing to a different VM family does not help if the total vCPU count stays at 48. Moving one server to another availability zone in the same region does not help either, because the regional quota is shared.

## Throttling is a rate limit, not an empty region

Amazon API Gateway uses a token bucket model. Each accepted request consumes a token. Tokens are replenished at the configured rate, while the burst setting is the bucket's maximum capacity. The bucket can absorb a short spike when it has tokens available. A request that arrives without a token can receive HTTP 429. This points to request rate or burst pressure, not automatically to a regional capacity outage or an account resource quota.

The 600-request example needs an explicit starting state. Assume a bucket with capacity 200 is full immediately before the burst, and tokens are added at 50 per second. The first 200 requests can consume the stored tokens. The remaining 400 requests cannot all pass immediately. If the client waits for replenishment and does not send competing traffic, the refill time for those requests is 400 / 50 = 8 seconds. The bucket is empty just after the initial burst is admitted. Eight seconds is therefore the refill time for the excess demand, not a promise that every real request will finish in eight seconds. Requests from other clients, service-side best-effort behavior, latency, and additional throttle layers can change the observed result.

```text
bucket_capacity = 200 requests
initial_tokens = 200 requests
burst_requests = 600 requests
immediate_requests = min(initial_tokens, burst_requests) = 200
excess_requests = 600 - 200 = 400
ideal_refill_time = 400 / 50 requests_per_second = 8 seconds
```

A retry loop that resends all 400 failures at once can create another spike while the bucket is still refilling. Use bounded retries with delay and jitter, and honor a server-provided retry delay when the service supplies one. A practical sequence might wait 1 second, then 2, then 4, while enforcing a maximum delay and an overall deadline. The numbers are an example policy, not an AWS setting. Also cap concurrent workers and avoid retrying non-retryable errors. Check whether a client, method, stage, account, or regional throttle is the narrowest active limit before changing configuration.

The limits can stack. API Gateway documents usage-plan limits, stage or method settings, account-level limits per Region, and regional limits set by AWS. A setting at one layer does not erase another layer. An account-level increase may be requested, but it does not let the account exceed an AWS regional limit. Do not equate every HTTP 429 with a quota request. First compare timestamps, request counts, configured rates, burst capacity, and client identity. Then adjust the smallest relevant control or pace the caller.

```oca-lab
{
  "id": "cplus-l-6-1-throttle-quota",
  "type": "branch",
  "title": "Separate throttling from a regional quota",
  "prompt": "Follow the evidence from the first HTTP response to the failed resource request. Select the corrective action that matches each observed limit.",
  "trademark": "Illustrative browser simulation based on CompTIA Cloud+ CV0-004 objective 6.1 and public vendor documentation. CompTIA and Cloud+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA.",
  "start": "throttle",
  "nodes": {
    "throttle": {
      "prompt": "A client sends 600 API requests at once. The token bucket was full with capacity 200 and refills at 50 requests per second. It receives 429 responses and immediately resends every failed request. What should the operator do first?",
      "choices": [
        {
          "label": "Move the API to another availability zone because 429 proves the current zone has run out of compute capacity.",
          "verdict": "avoid",
          "outcome": "The request pattern remains unchanged and may continue receiving 429 responses.",
          "explain": "A 429 is evidence of request throttling, not proof of an availability-zone capacity outage."
        },
        {
          "label": "Add bounded retries with delay and jitter, cap concurrent requests, and check the active throttle layer before changing limits.",
          "next": "quota",
          "verdict": "best",
          "outcome": "The client stops creating repeated bursts while the operator checks the configured rate and burst layers.",
          "explain": "The burst can consume 200 stored tokens. The remaining 400 need replenishment at 50 per second in the idealized case. An immediate retry does not refill the bucket."
        }
      ]
    },
    "quota": {
      "prompt": "A regional quota is 40 vCPU. Five existing servers use 8 vCPU each. A sixth 8-vCPU server fails with a quota error. The deployment window is today and an increase may take days. What is the sound response?",
      "choices": [
        {
          "label": "Record that existing use is 40 vCPU, request an 8-vCPU increase for a later window, and revise or postpone today's deployment until approved capacity is available.",
          "verdict": "best",
          "outcome": "The plan accounts for existing consumption and does not assume the request is immediately effective.",
          "explain": "Five times 8 is 40. Adding the sixth server requires 48 total, which is 8 above the quota. Provider quota increases are not immediate."
        },
        {
          "label": "Move the sixth server to another availability zone in the same region and retry without checking the regional quota.",
          "verdict": "avoid",
          "outcome": "The request still exceeds the regional vCPU allowance.",
          "explain": "The quota in this scenario is regional and existing consumption already uses the full 40-vCPU allowance."
        }
      ]
    }
  }
}
```

## Sizing, oversubscription and permissions fail differently

Permission failures are rejected before the resource exists. The caller's identity may lack an action on the target scope, or the deployment pipeline may use a role that cannot pass a role to a service. The message usually names the action and the principal. Adding capacity or raising a quota will not change the result; the identity or policy must change.

Sizing failures appear later. An undersized instance may boot, join the load balancer, and then fail its health check under normal load. Oversubscription produces the same shape from the other side: too many workloads share a host, cluster, or storage target, so latency rises and requests time out at peak. Neither problem produces a quota error at creation time. Use CPU, memory, disk, and queue metrics from the busy period to choose a larger size or move work apart.

:::warning One error code, one change

A team that treats every failed deployment as a capacity problem will raise quotas, resize instances, and open support tickets without changing the outcome. Before the next attempt, write the error code and the resource state in the ticket. If the resource was never created, look at quota, policy, and permissions. If it was created and then failed, look at size, health, and dependency timeouts. If the template failed to resolve a component, look at versions and deprecations.

:::

## Deprecated components fail at the definition layer

Outdated component definitions fail in a different place. A template may reference an image that has been retired, a runtime version that reached end of support, an API version the provider has removed, or a module that pins an old provider. The failure often appears during validation or at the first create call, before any workload runs. The same pipeline may have succeeded a month earlier because the provider changed what it accepts, not because the team changed the template.

Read the deprecation notice, update the definition to a supported version, and test the change in a non-production subscription. Pinning a version protects a pipeline from surprise changes, but the pin also becomes a deadline: someone must own the upgrade before the pinned version disappears.

:::predict A pipeline that succeeded last month fails today at the image lookup step, before any instance is created. Is this a capacity problem?

No. A capacity or quota problem appears when a resource is created and the count is checked. A failure at lookup means the name or version no longer resolves, which is the signature of a deprecated or removed component definition. Check the provider's retirement notice and the version pinned in the template before opening a quota request.

:::

## Full outages, partial outages and regional availability

Provider failures need their own check because no template change will fix them. A full outage affects a service broadly. A partial outage affects one feature, one availability zone, or one API in a region. Regional service availability means a service exists in some regions and not others, or a feature has not reached the region yet. Confirm the scope against the provider status page, then test a second region or a different path where one exists.

Keep the three questions separate in the incident notes: what failed, where it failed, and whether the provider reports the same failure. A regional outage is not fixed by a quota increase, and a single-account misconfiguration is not fixed by waiting for a status page to turn green. The boundary between the two is the scope of the evidence.

:::exam-lens Quota, throttle, size or definition

Objective 6.1 tests whether you can classify a deployment failure from its evidence. Read the error and the moment of failure. A count that exceeds an account or region limit is a quota, and an adjustable quota needs a request while a hard limit needs a redesign. A rate over time with 429 responses is throttling, so pace the client or request a higher applicable limit when the provider allows it. A resource that exists but times out is sizing or oversubscription. A template that cannot resolve a version or image is a deprecated definition. The common wrong turn is requesting a quota increase for a throttling error or resizing an instance for a permission error.

:::
