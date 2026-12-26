---
id: pcd-l-3.1c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.1]
lang: en
title: "Expose and secure an API served by Cloud Run"
summary: "Choose public or authenticated invocation, define API controls, and keep endpoint exposure consistent with the client trust boundary."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/authenticating/overview
    title: "Cloud Run authentication overview"
    checked: 2026-12-19
    expect: ["Cloud Run Invoker role", "authentication"]
  - url: https://cloud.google.com/api-gateway/docs/about-api-gateway
    title: "About API Gateway"
    checked: 2026-12-19
    expect: ["well-defined REST API", "traffic management, authorization, and monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A transit agency deploys a Cloud Run service for schedule data. Its mobile app needs public access to selected routes, while an internal fare reconciliation client must use authenticated calls. The service currently allows unauthenticated invocation for every path. The API owner needs to define a stable interface and decide where authentication, quotas, and request monitoring belong.
:::

## What you need to know

### Choose the service exposure based on the caller

Cloud Run services can require authentication or allow unauthenticated invocation. For private service-to-service calls, the caller authenticates and needs the Cloud Run Invoker role. The runtime service account is a different identity that the service uses to call other Google Cloud APIs. Do not confuse permission to invoke the endpoint with permission for the service to access its data.

An intentionally public API may allow unauthenticated requests at the Cloud Run layer, but public exposure does not mean every operation should be anonymous. The application may still authenticate users, authorize resources, validate input, and apply quotas. A public endpoint should have abuse controls, request size limits, and observability appropriate to its threat model.

### Put API management controls at the right boundary

API Gateway can expose a defined REST API and provide supported traffic management, authorization, and monitoring capabilities. It is useful when an application needs a managed API front door and an OpenAPI contract. Apigee is a broader API management platform for API products and lifecycle requirements. Cloud Run provides the application runtime, not a complete API product management layer.

Decide where to validate authentication. A gateway can validate supported credentials and route requests, while the backend still enforces application-level authorization. Rate limits and quotas protect capacity and allocate usage, but they are not substitutes for authentication. A valid identity may still exceed its allowed request rate or be unauthorized for a particular customer record.

Define the API schema, methods, errors, and versioning policy. Keep backward compatibility when adding fields or new behavior. Breaking changes should use a planned version transition. Do not expose internal database models directly because schema changes can become public contract changes.

### Secure service-to-service paths

For an internal caller, use authenticated identity and least privilege. Configure the caller to obtain an identity token for the target audience and grant invocation to the caller's service account. Avoid static bearer tokens embedded in application configuration. If requests pass through a gateway or load balancer, determine which identity the backend receives and how original request context is protected.

Use TLS for network communication and keep secrets out of URL query strings. Validate content type, request size, and allowed fields. Return errors that help clients correct requests without disclosing internal stack traces, secret names, or infrastructure details. Log request IDs and status information while excluding credentials and sensitive payloads.

| Caller type | Invocation approach | Additional control |
|---|---|---|
| Public mobile client | Public endpoint or gateway with user auth | Quotas, abuse detection, input validation |
| Internal Cloud Run service | Authenticated service account token | Cloud Run Invoker permission |
| Partner API client | Gateway or service authentication supported by design | Credential lifecycle and per-client rate policy |
| Administrative operation | Private access and strong identity controls | Audit log and narrow operator role |

## How it works in practice

The agency defines an OpenAPI contract for the mobile routes and publishes it through API Gateway. The backend Cloud Run service has no unauthenticated invocation. The gateway backend identity is granted invocation permission. The application still checks user entitlements for routes that expose restricted data. A separate internal reconciliation service calls Cloud Run using its own service account identity.

```sh
gcloud run services add-iam-policy-binding schedule-api \
  --region=us-central1 \
  --member="serviceAccount:gateway-invoker@PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/run.invoker"
```

The example shows the intended IAM binding shape. Confirm the current command and principal used by the selected gateway integration. The runtime service account receives separate read access to schedule data. The team verifies that an unauthenticated direct request to the backend is rejected and that the gateway's documented public and authenticated routes behave as intended.

The API review checks request schema validation, rate policies, versioning, logs, and error responses. Load tests exercise normal and burst traffic. The team configures alerts for error rate and latency, with labels identifying route and client where safe. It avoids logging authorization headers or full user data.

For browser-based applications, an identity token issued to a backend service is not the same as a user session token. If the API must enforce per-user permissions, validate the user's authentication at the appropriate layer and pass only verified identity claims to the application. Do not trust a client-supplied user ID as proof of identity. For machine callers, use workload identities with service-level permissions instead of a shared user credential.

Versioning decisions affect clients with long release cycles. A breaking route or response change may require parallel versions or a compatibility period. Track which clients use each version before removing it. An API gateway can help route versions, but the backend must maintain correct behavior and authorization. Document deprecation dates and telemetry needed to show that old clients have stopped calling the retired interface.

When a gateway is used, monitor both gateway and backend behavior. A gateway can reject a request before it reaches Cloud Run, while the backend can return an application error after successful routing. Separate metrics by response source and route so the operator does not scale a healthy backend to fix an authentication policy error. Test the direct backend path and public gateway path according to the intended exposure rules.

### Resolve the competing evidence

A mobile client reaches a Cloud Run URL directly although API Gateway is intended as the public entry point. The backend may allow unauthenticated invocation, or the client may use a cached endpoint. Inspect gateway routes and backend invoker policy separately, then test both paths with intended identities. Gateway authentication and quotas do not automatically constrain direct backend access. Distinguish caller authentication at the gateway from the gateway identity that invokes the service. Document the expected response to direct requests. Before restricting access, confirm the gateway service identity so legitimate traffic is not interrupted.

The test matrix should include the expected gateway route, a direct backend request, and an authorized service invocation. Capture status codes and identity context without recording credentials. This shows which layer enforced the decision.

:::warning Common pitfalls
- **Making a private service public to avoid token configuration.** Grant the intended caller Invoker access.
- **Assuming the runtime identity invokes the service.** Caller and runtime identities have separate roles.
- **Treating a quota as authentication.** Authenticate callers and authorize each operation.
- **Exposing database schemas as API contracts.** Define a stable external request and response model.
- **Logging authorization headers.** Record request IDs and status without credentials.
- **Trusting a gateway to replace backend authorization.** Enforce resource-level permissions in the application.
:::

:::predict Gateway authentication works, but an unauthenticated direct backend request succeeds. Is gateway policy enough?
No. Verify backend invoker policy and gateway identity independently, then test both routes.
:::

:::exam-lens Exam focus
- Configure authenticated Cloud Run service invocation with Cloud Run Invoker.
- Distinguish caller identity and runtime service account.
- Select API Gateway for supported REST front-door behavior.
- Apply authentication, authorization, quotas, and observability as separate controls.
- Design a stable API contract and avoid exposing internal implementation details.
:::

## Summary

- Choose public or authenticated invocation from the caller trust boundary.
- Cloud Run Invoker controls who can call a private service.
- The runtime identity separately accesses downstream resources.
- API Gateway can manage supported API front-door concerns.
- Quotas, authentication, and application authorization solve different risks.
