---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: en
title: Secure Front Door origins with Private Link
summary: Use Front Door Premium Private Link for supported origins, complete approval,
  verify TLS and health, and prevent direct-origin bypass.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft
    Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
The security team approves Front Door for a customer portal only if the web app has no public ingress path. The current App Service hostname accepts direct requests, which would let a caller bypass Front Door policy. The team has selected Front Door Premium and asks you to connect the origin using Private Link, then prove that the private connection is approved and the public hostname cannot be used to circumvent the edge.
:::

## What you need to know

### Private origin changes the trust boundary

A public Front Door endpoint and a private origin serve different sides of the connection. Clients still reach Front Door through its public edge. Front Door Premium establishes a private connection to a supported origin through Azure Private Link. The origin does not need to accept arbitrary public application traffic for the Front Door path to work. This can reduce the exposed attack surface and keep origin traffic on the Microsoft backbone, but it does not replace application authentication or authorization.

The origin integration is a provider and consumer workflow. Front Door requests a Private Link connection for the origin. The target resource receives a private endpoint connection request that must reach an approved state. Until approval and provisioning complete, the route can report origin errors even when the profile and route configuration appear correct. Approval is an explicit security decision. The service owner should verify the requesting profile and resource before accepting an unexpected request.

Private Link support depends on origin type and region availability. The origin group configuration identifies the private link location and target resource details required by the supported integration. Do not copy a configuration from an unrelated resource type. Confirm the current Front Door documentation for the exact App Service, Storage, or other supported target and its regional constraints. A private endpoint connected to a service in a different context is not automatically equivalent to Front Door's managed origin connection.

### Configure the origin deliberately

A Front Door origin has a backend hostname and an origin host header. The hostname identifies where Front Door establishes the connection. The host header tells the application which site or tenant should handle the request. TLS subject name validation checks that the origin certificate matches the expected host. These values often match, but custom application routing can require a different host header. Record both values in the change plan and test with the application owner.

When enabling Private Link for an origin, select the supported target and region, save the configuration, and wait for the corresponding connection request on the target. An administrator with the required resource permissions reviews and approves it. Front Door then provisions the managed private path. Treat the sequence as asynchronous. A saved origin configuration is not proof of an approved connection, and an approved connection is not proof that the application responds correctly.

Origin health probes must reach the backend through the configured origin path. A probe that uses a host header or path the app rejects can mark the origin unhealthy. Conversely, a generic response from a default page may give a false positive. Make a readiness path that returns a deliberate success status only when the instance can serve the intended workload. Where the application has regional dependencies, avoid making one regional dependency failure mark every origin unhealthy unless that is the intended failover signal.

### Protect against bypass

Private Link protects the Front Door to origin path, but public network access settings on the origin remain part of the design. For an App Service origin, configure its access restrictions or supported network controls so that callers cannot use the public app hostname as an alternate route. Validate this with a request from a network that is not Front Door. The expected result should match policy, usually a denied direct connection. Do not test by disabling all origin access before Front Door's managed connection is approved, because that can create a false outage during setup.

Keep DNS roles clear. Public DNS for the customer hostname points to Front Door. The App Service hostname may still resolve publicly even when its application access is restricted. Name resolution is not an access grant. Security validation must test both resolution and a connection attempt. For a private origin, validate Front Door health and application behavior through the customer hostname, then test direct origin access from an external client.

Use a staged rollout. Create the Front Door profile and origin in a nonproduction environment, initiate and approve the connection, verify origin health, and test the public route. Then enforce origin restrictions and repeat both positive and negative tests. During production cutover, watch connection approval, health status, TLS state, and application logs. Keep a rollback plan that restores the prior route or origin policy without leaving a broad public origin open indefinitely.

### Compare origin protection choices

| Requirement | Choice | What it establishes |
| --- | --- | --- |
| Origin can stay public but should accept only Front Door traffic | Supported origin restriction controls | Filters direct requests using the documented Front Door approach |
| Origin should have a private network connection from Front Door | Premium Private Link origin | Uses an approved private connection for supported origin types |
| Backend TLS must validate the service identity | HTTPS origin protocol and certificate validation | Protects and authenticates the origin leg |
| Application has multiple regions | Origin group with probes and priority or weight | Controls health eligibility and distribution or failover |
| App must reject direct requests | Origin network access controls plus negative test | Prevents a public hostname from bypassing the intended entry |

## How it works in practice

A change ticket covers `app-prod` in West Europe. The app serves `portal.contoso.example` through Front Door. The Front Door profile is Premium because the security requirement specifies private origin access. The engineer creates an origin group and configures the App Service origin using the documented Private Link target and a supported private link region. The engineer enables HTTPS to the backend and records the origin host header used by the app.

The profile owner saves the origin. The App Service owner checks the pending private endpoint connection in the target resource and confirms that the request corresponds to the approved Front Door profile and environment. The owner approves it. The network engineer waits for the connection and origin provisioning state to settle, then checks the origin group's health. If health fails, the engineer compares the configured probe protocol, path, host header, and response with a direct application readiness test. They do not loosen access restrictions as the first troubleshooting step.

Next, the engineer configures the customer route and associates the validated custom domain. The public DNS record directs customer traffic to Front Door. HTTPS is required from the client to Front Door and from Front Door to the origin. The engineer tests the normal path and an intentional direct-origin attempt from a controlled external network. The direct request must be denied, while the Front Door request returns the expected page and records the forwarded request in app logs.

A small request matrix helps avoid ambiguous sign-off:

```text
Test 1: https://portal.contoso.example/ through Front Door -> expected 200
Test 2: App Service public hostname from external client -> expected denied
Test 3: Front Door origin health probe -> expected healthy
Test 4: HTTP request to customer hostname -> expected HTTPS redirect
```

The test report includes timestamp, source network, hostname, status, and Front Door health state. A status code alone is not enough if a branded error page hides an origin failure. Compare the response headers and app logs. If test 1 fails and test 3 is unhealthy, investigate origin connectivity, approval, probe settings, and TLS. If test 3 is healthy but test 1 returns the wrong site, investigate host header and route domain association. If test 2 succeeds unexpectedly, the origin restriction is incomplete even if the primary customer path works.

On an outage, inspect whether the connection is still approved and provisioned before recreating resources. Recreating an origin can generate a different pending connection and leave stale approvals. Keep the approved origin identity in the change record and use the service's connection state as evidence. Avoid deleting a functioning connection during incident response unless the response plan requires it.

:::predict A Front Door Private Link connection is approved and the origin probe is healthy, but an external test to the App Service public hostname still returns the application page. Is the origin protected as intended?
No. The healthy Front Door path does not prove direct origin access is blocked. Review the App Service access restrictions or supported network controls, then repeat a positive request through the customer hostname and a negative request from an external network. Preserve both results with source, time, host, and origin health state. Keep application authentication in place because a private origin path is not a user authorization control.
:::

:::warning Common pitfalls
- Assuming a saved Front Door origin configuration is already connected. Wait for the target connection approval and provisioning state.
- Treating Private Link as an application firewall. Keep app identity and authorization controls in place.
- Leaving a public origin path open after the private route is working. Test direct access from outside the Front Door path.
- Confusing the origin hostname, certificate name, and HTTP host header. Validate TLS and app routing separately.
- Choosing a health path that the app does not serve through the actual host header. Test the probe request as configured.
- Using a region or origin type without checking current support. Confirm the documented integration before the change window.
:::

:::exam-lens Exam focus
- Recognize Front Door Premium as the tier relevant to supported Private Link origin scenarios.
- Trace the asynchronous request, approval, and provisioning sequence for a private origin.
- Separate origin hostname, host header, probe behavior, and TLS certificate validation.
- Secure the origin against direct bypass while preserving the Front Door path.
- Diagnose unhealthy origins by checking connection approval, health probes, route association, and backend TLS.
:::

## Summary

- Front Door Private Link provides a private path from the edge to a supported origin.
- The target resource must approve the connection before the route can rely on it.
- Private connectivity does not replace application authentication or origin access restrictions.
- Validate the origin hostname, host header, probe, and TLS settings independently.
- Test the expected Front Door route and an unauthorized direct-origin request.
