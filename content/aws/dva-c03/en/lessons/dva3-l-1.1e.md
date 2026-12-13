---
id: dva3-l-1.1e
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.1]
lang: en
title: "Building APIs with Amazon API Gateway"
summary: REST versus HTTP APIs, Lambda proxy integration, request validation, mapping and status code overrides, throttling, usage plans and CORS.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs (Amazon API Gateway)"
    checked: 2026-12-13
    expect: ["http api", "rest api"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-proxy-integrations.html
    title: "Lambda proxy integrations in API Gateway"
    checked: 2026-12-13
    expect: ["statuscode", "body"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-method-request-validation.html
    title: "Request validation for REST APIs in API Gateway"
    checked: 2026-12-13
    expect: ["validat"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html
    title: "Usage plans and API keys for REST APIs"
    checked: 2026-12-13
    expect: ["usage plan"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/how-to-cors.html
    title: "CORS for REST APIs in API Gateway"
    checked: 2026-12-13
    expect: ["cors"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A mobile app team needs a public API for products and orders. Version one returns whatever the backend returns, and the first week brought three problems: malformed JSON bodies crashed the Lambda function, one partner flooded the API with requests and slowed everyone, and the web front end could not call the API from the browser because of a CORS error. You own the API layer and must fix all three without rewriting the backend.

## What you need to know

### What API Gateway does

Amazon API Gateway is a managed front door for APIs. It receives HTTPS requests, authenticates and throttles them, validates and transforms them, and forwards them to a backend: a Lambda function, an HTTP endpoint, another AWS service, or a VPC resource through a private integration. It scales for you and you do not manage servers.

API Gateway offers several API types:

| Type | Notes |
|---|---|
| **REST API** | Full feature set: request validation, request and response mapping templates, API keys and usage plans, resource policies, caching, canary release, AWS WAF, private APIs |
| **HTTP API** | Simpler and cheaper, lower latency, built-in JWT authorizers and CORS, fewer features |
| **WebSocket API** | Two-way communication for chat and live dashboards |

The exam leans on REST APIs because of their depth, but you must know that an HTTP API is the right pick when you only need a fast proxy to Lambda or HTTP with JWT authorization and do not need usage plans, caching or request validation.

### Resources, methods and integrations

A REST API is a tree of **resources** (`/orders`, `/orders/{id}`) with **methods** (`GET`, `POST`). Each method has a **method request** (what the client sends), an **integration request** (what is sent to the backend), an **integration response** and a **method response** (what the client gets back).

Integration types:

- **Lambda proxy (`AWS_PROXY`)**: the whole request is passed to the function as an event (headers, path, query string, body). The function must return a JSON object with `statusCode`, `headers` and `body` (a string). This is the simplest and most common. Because the function builds the full response, API Gateway does little transformation.
- **Lambda custom (non-proxy)**: you define mapping templates that shape the request and response with the Velocity Template Language (VTL).
- **HTTP proxy and HTTP custom**: for existing web backends.
- **AWS service integration**: call an AWS API directly, for example put an item in DynamoDB or send an SQS message, without a Lambda function in between.
- **Mock**: API Gateway answers itself, useful for early front-end work and testing.

### Request validation

A REST API can check requests **before** invoking the backend. You define a **model** (a JSON Schema) for the body and mark required query strings or headers. A request validator rejects bad requests with `400 Bad Request` and your Lambda is never invoked, so you save cost and avoid malformed input. Enable it per method with "validate body" and "validate query string parameters and headers".

### Transformations and status codes

With non-proxy integrations, **mapping templates** can change the shape of a request or response: rename fields, add values from the context, or flatten JSON. **Gateway responses** customize the error replies API Gateway produces itself (for example `403` for a missing key, `429` for throttling, `504` for integration timeout). In the integration response you can map backend results or errors to specific HTTP status codes, which is how you override a status code (turn a backend `200` that carries an error into `404`, for instance). With Lambda proxy, the function sets the status code directly in its returned object.

### Throttling, API keys and usage plans

API Gateway throttles at several levels: account level per Region (the quotas page lists 10,000 requests per second plus a burst capacity from the token bucket algorithm), per stage or per method settings, and per client with usage plans. A **usage plan** defines throttle (rate and burst) and quota (requests per day, week or month) and ties them to **API keys**. API keys identify and meter a client. They are **not** a security mechanism for authentication. Use IAM, Cognito or a Lambda authorizer for that (see the security lessons). Clients that exceed limits receive `429 Too Many Requests`.

### CORS

Browsers block a web page from calling an API on a different origin unless the API says it is allowed. This is **CORS (cross-origin resource sharing)**. For a call with a custom header or JSON content type the browser first sends an `OPTIONS` **preflight** request. The API must answer it with `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods` and `Access-Control-Allow-Headers`. In API Gateway you enable CORS on the resource, which adds an `OPTIONS` method (mock integration) for REST APIs. With a Lambda proxy integration the **actual** response (`GET`, `POST`) must also include the `Access-Control-Allow-Origin` header, because the proxy does not add it. HTTP APIs have a CORS setting that handles it.

**Forgetting to redeploy.** Changes to a REST API take effect only when you create a **deployment** to a stage.

## How it works in practice

A Lambda proxy handler that returns correct status codes and CORS headers:

```python
import json

def handler(event, context):
    try:
        body = json.loads(event.get("body") or "{}")
        order_id = save_order(body)           # your business code
        status, payload = 201, {"orderId": order_id}
    except KeyError as e:
        status, payload = 400, {"error": f"missing field {e}"}
    return {
        "statusCode": status,
        "headers": {
            "Content-Type": "application/json",
            "Access-Control-Allow-Origin": "https://shop.example.com",
        },
        "body": json.dumps(payload),     # body must be a string
    }
```

A returned object without `statusCode`, or with `body` as a dict instead of a string, makes API Gateway answer `502 Bad Gateway` ("malformed Lambda proxy response"). That is a classic exam symptom.

Define the body model and turn on validation (OpenAPI extension excerpt, which SAM and CloudFormation accept):

```yaml
x-amazon-apigateway-request-validators:
  all:
    validateRequestBody: true
    validateRequestParameters: true
x-amazon-apigateway-request-validator: all
components:
  schemas:
    NewOrder:
      type: object
      required: [sku, quantity]
      properties:
        sku:      {type: string}
        quantity: {type: integer, minimum: 1}
```

Throttle the flooding partner with a usage plan using the AWS CLI v2:

```bash
aws apigateway create-usage-plan --name partner-a \
  --throttle burstLimit=50,rateLimit=20 \
  --quota limit=100000,period=MONTH \
  --api-stages apiId=a1b2c3d4e5,stage=prod

aws apigateway create-api-key --name partner-a-key --enabled
aws apigateway create-usage-plan-key --usage-plan-id "$PLAN_ID" \
  --key-id "$KEY_ID" --key-type API_KEY
```

The method must have "API key required" turned on, and the client sends the key in the `x-api-key` header. After these changes: malformed bodies stop at the gateway with `400`, the partner gets `429` when over its plan, and the browser's preflight succeeds.

When the backend is just a table write, an **AWS service integration** can remove the Lambda function: the integration request maps the JSON body to a DynamoDB `PutItem` call and API Gateway assumes a role that allows `dynamodb:PutItem`. Fewer parts means less latency and cost, at the price of VTL templates that are harder to test.

## Common pitfalls

- **Returning the wrong proxy shape.** Missing `statusCode` or a non-string `body` causes `502`. Return `json.dumps(...)`.
- **CORS only on `OPTIONS`.** The browser still blocks the real response if your function does not send `Access-Control-Allow-Origin`.
- **Using API keys as authentication.** Anyone can copy a key. Combine with IAM, Cognito, or a Lambda authorizer.
- **Validating inside Lambda only.** You pay for each bad call. Validate at the gateway.
- **Ignoring the gateway timeout.** The integration has a maximum time. Long jobs should answer `202 Accepted` and finish asynchronously (queue, Step Functions).
- **Choosing a REST API when an HTTP API is enough** or the reverse: you cannot add usage plans or request validation to an HTTP API.

## Exam focus

- Choose REST, HTTP or WebSocket API from the required features.
- Know the Lambda proxy response format and the `502` symptom of a bad one.
- Use request validation with models to reject bad input at the gateway, and mapping templates or integration responses to transform data and override status codes.
- Apply usage plans, API keys and throttling to protect a backend, and know that keys are not authentication.
- Fix CORS errors with the right headers on both the preflight and the real response.

## Summary

- API Gateway fronts backends with authentication, throttling, validation and transformation.
- REST APIs have the most features, HTTP APIs are cheaper and simpler.
- Lambda proxy passes the raw request and expects `statusCode`, `headers` and a string `body`.
- Models and validators return `400` before the backend runs.
- Usage plans meter and throttle clients through API keys, which do not authenticate.
- CORS needs correct headers on the preflight and on the actual response.
