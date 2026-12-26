---
id: aip-l-2.3
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.3]
lang: en
title: "Enterprise integration with API Gateway, EventBridge, and VPC endpoints"
summary: "Designing private, event-driven enterprise GenAI architectures with Amazon API Gateway, Amazon EventBridge job state events, and AWS PrivateLink interface VPC endpoints."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
    title: "What is Amazon API Gateway?"
    checked: 2026-12-06
    expect: ["stateless client-server communication", "Amazon Cognito user pools"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
    title: "Monitor Amazon Bedrock job state changes using Amazon EventBridge"
    checked: 2026-12-06
    expect: ["GetModelCustomizationJob", "GetModelInvocationJob"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/usingVPC.html
    title: "Protect your data using Amazon VPC and AWS PrivateLink"
    checked: 2026-12-06
    expect: ["VPC Flow Logs", "default DNS settings"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
    title: "Use interface VPC endpoints (AWS PrivateLink) to create a private connection between your VPC and Amazon Bedrock"
    checked: 2026-12-06
    expect: ["Enable Private DNS Name", "bedrock-agent-runtime"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise healthcare group is integrating generative AI features into internal clinician portals and overnight document pipelines. Security architects require that inference and knowledge-base calls stay completely off the public internet, web clients authenticate through existing Amazon Cognito user pools with AWS WAF inspection, and back-office batch workflows trigger downstream notifications automatically when Bedrock jobs complete. You must design the integration layer using Amazon API Gateway, Amazon EventBridge, and AWS PrivateLink interface VPC endpoints.
:::

## What you need to know

### Amazon API Gateway as the application front door

Amazon API Gateway acts as a managed front door for applications accessing backend services running on AWS Lambda, Amazon EC2, or web backends, handling hundreds of thousands of concurrent calls across traffic management, authorization, monitoring, and version control. Together with AWS Lambda proxy integrations, API Gateway forms the application-facing tier of AWS serverless infrastructure.

Choose the API type to match client interaction patterns:

- **REST and HTTP APIs.** Built on HTTP for **stateless client-server communication** using standard HTTP methods (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`).
- **WebSocket APIs.** Implement stateful, full-duplex communication that routes incoming messages based on message content, fitting interactive streaming or persistent chat connections.

For enterprise governance and security, API Gateway integrates natively with IAM policies, Lambda authorizer functions, **Amazon Cognito user pools**, **AWS WAF** (for web exploit protection), **AWS X-Ray** (for latency tracing), **AWS CloudTrail** (for API usage and change auditing), **Amazon CloudWatch** (for access/execution logging and alarms), custom domain names, canary release deployments, and AWS CloudFormation templates.

### Event-driven workflows with Amazon EventBridge

Long-running Bedrock operations should not rely on tight polling loops. Calling `GetModelCustomizationJob` or `GetModelInvocationJob` repeatedly wastes compute and risks API rate-limit errors. Instead, Amazon Bedrock emits job state-change events to **Amazon EventBridge** in near real time on a best-effort basis, and receiving AWS service events in EventBridge carries no charge.

Currently documented Bedrock events delivered to EventBridge cover two job categories:

- **Model customization jobs** (matching status visible in the console or `GetModelCustomizationJob`).
- **Batch inference jobs** (matching status visible in the console or `GetModelInvocationJob`).

By defining EventBridge rules that match state-change patterns, downstream workflows can send completion alerts, launch post-processing Lambda functions, or route failure notifications without polling APIs.

### Protecting data with Amazon VPC and AWS PrivateLink

Isolating workloads inside an Amazon VPC prevents data exposure over the public internet and lets security teams audit network traffic entering and leaving job containers using **VPC Flow Logs**. Amazon Bedrock supports VPC protection for model customization jobs, batch inference jobs, and Amazon Bedrock Knowledge Bases (connecting to Amazon OpenSearch Serverless through an interface endpoint). When configuring a VPC for Bedrock jobs, retain the **default DNS settings** on your endpoint route table so standard Amazon S3 URLs resolve correctly.

To connect VPC-hosted applications (such as private Lambda functions or EC2 services without public IP addresses) to Bedrock without an internet gateway, NAT device, VPN, or AWS Direct Connect, create **interface VPC endpoints** powered by **AWS PrivateLink**. PrivateLink provisions requester-managed endpoint network interfaces across multiple Availability Zones inside your chosen subnets. Beyond isolation, keeping traffic inside the AWS network via VPC interface endpoints avoids NAT gateway and internet gateway data egress charges.

### Bedrock interface endpoint service names, DNS, and policies

Amazon Bedrock provides separate PrivateLink service names per API surface (available across multiple Availability Zones), plus FIPS variants in `us-east-1`, `us-east-2`, `us-west-2`, `ca-central-1`, `us-gov-east-1`, and `us-gov-west-1`:

- `com.amazonaws.{region}.bedrock` (Control Plane)
- `com.amazonaws.{region}.bedrock-runtime` (Runtime inference)
- `com.amazonaws.{region}.bedrock-mantle` (Mantle endpoint APIs)
- `com.amazonaws.{region}.bedrock-agent` (Agents build-time APIs)
- `com.amazonaws.{region}.bedrock-agent-runtime` (Agents and Knowledge Bases runtime via **`bedrock-agent-runtime`**)
- `com.amazonaws.{region}.bedrock-fips` and `com.amazonaws.{region}.bedrock-runtime-fips` (FIPS compliance)

DNS configuration determines whether existing application code needs changes:

- **Private DNS enabled.** Selecting **Enable Private DNS Name** on the VPC endpoint routes standard Regional DNS names (such as `bedrock-runtime.{region}.amazonaws.com` and `bedrock-mantle.{region}.api.aws`) automatically through the private interface endpoint with zero code changes.
- **Private DNS disabled.** Your CLI or SDK calls must explicitly override the destination using `--endpoint-url` in the AWS CLI or `endpoint_url` in `boto3`, pointing to `https://{vpce-id}.bedrock-runtime.{region}.vpce.amazonaws.com`.

Finally, attach a custom **VPC endpoint policy** (a resource-based IAM policy on the interface endpoint) to replace the permissive default policy. Endpoint policies restrict which principals (AWS accounts, IAM users, and IAM roles), actions (such as `bedrock:InvokeModel`, `bedrock:InvokeModelWithResponseStream`, or `bedrock-mantle:CreateInference`), and resources may traverse that endpoint.

## How it works in practice

To enforce least privilege on the private `bedrock-runtime` interface endpoint, attach a custom VPC endpoint policy that allows only inference actions rather than the default full-access policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Principal": "*",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "*"
    }
  ]
}
```

When Private DNS is disabled in a segmented VPC, an AWS Lambda function inside private subnets explicitly targets the interface endpoint using `endpoint_url`:

```python
import boto3

MODEL_ID = "MODEL_ID"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize discharge instructions."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

In the clinician and batch architecture, the pieces connect cleanly:

1. **Ingress and auth:** Clinician portals call an Amazon API Gateway REST or WebSocket API protected by AWS WAF, Amazon Cognito user pools, CloudWatch logging, and X-Ray tracing.
2. **Private compute-to-Bedrock path:** Lambda proxy integrations inside private VPC subnets invoke `bedrock-runtime` and `bedrock-agent-runtime` over AWS PrivateLink interface endpoints, avoiding public internet traversal and NAT egress fees.
3. **Async job orchestration:** Overnight batch inference and model customization jobs emit state changes to Amazon EventBridge, triggering downstream notifications without polling `GetModelInvocationJob` or `GetModelCustomizationJob`.

### Enterprise integration components compared

| Component | Primary role | Security and observability | Operational benefit |
|---|---|---|---|
| API Gateway (REST/HTTP) | Stateless front door for web and Lambda proxies | Cognito, IAM, Lambda authorizers, WAF, CloudTrail, X-Ray | Traffic management, throttling, canary rollouts |
| API Gateway (WebSocket) | Stateful full-duplex client messaging | IAM, Lambda authorizers, CloudWatch execution logs | Content-based routing for real-time interaction |
| Amazon EventBridge | Near real-time job state event routing | IAM resource rules; zero cost for AWS events | Eliminates polling loops and rate-limit spikes |
| PrivateLink VPC Endpoint | Private VPC-to-Bedrock network path | Endpoint IAM policy, VPC Flow Logs, optional FIPS | No internet/NAT gateway required; cuts data egress cost |

:::predict The service team needs a public HTTPS entry point for a ticket assistant, while its model calls must stay on private AWS connectivity. Which components should handle the two boundaries?
Put API Gateway at the application front door and use a Bedrock interface VPC endpoint with PrivateLink for private model API traffic. Configure endpoint DNS and policies to match the intended access, then use an event-driven workflow only for work that should continue outside the request path. This preserves a clear distinction between client ingress and private service access.
:::
```oca-lab
{
  "id": "aip23-private-integration-v1",
  "type": "branch",
  "title": "Route a private model request",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A browser-based ticket assistant needs an HTTPS application entry point before the request reaches backend services. Which component should own that front door?",
      "choices": [
        {
          "label": "Place API Gateway at the application entry point.",
          "verdict": "best",
          "outcome": "The client request has a managed HTTPS front door.",
          "explain": "API Gateway serves the application-facing API boundary.",
          "next": "second"
        },
        {
          "label": "Expose the model endpoint directly as the browser application API.",
          "verdict": "avoid",
          "outcome": "The design skips the intended application front door.",
          "explain": "The lesson assigns the application ingress role to API Gateway."
        }
      ]
    },
    "second": {
      "prompt": "Backend model calls must use private connectivity from the VPC. Which network path should the team configure?",
      "choices": [
        {
          "label": "Send backend calls over the public internet and rely only on application authentication.",
          "verdict": "avoid",
          "outcome": "The model traffic does not use the requested private path.",
          "explain": "Application authentication does not create private network connectivity."
        },
        {
          "label": "Use a Bedrock interface VPC endpoint through AWS PrivateLink and configure its DNS and policy.",
          "verdict": "best",
          "outcome": "Backend model traffic follows the private endpoint path.",
          "explain": "The interface endpoint provides private service access, with DNS and endpoint policy controlling its use."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Creating only `bedrock-runtime` when workloads also call Agents or Knowledge Bases.** Agent and Knowledge Base runtime calls require `com.amazonaws.{region}.bedrock-agent-runtime` (and build-time calls require `bedrock-agent`), while `bedrock-mantle` requires its own `bedrock-mantle` interface endpoint.
- **Leaving Private DNS disabled without updating `endpoint_url`.** Without **Enable Private DNS Name**, standard SDK calls still try to resolve public Regional endpoints and fail in isolated subnets.
- **Using the wrong IAM action in a `bedrock-mantle` VPC endpoint policy.** Mantle endpoints require `bedrock-mantle:CreateInference` rather than `bedrock:InvokeModel`.
- **Overriding default VPC route-table DNS settings.** Changing default DNS settings breaks resolution of standard Amazon S3 URLs during Bedrock VPC jobs.
- **Polling `GetModelInvocationJob` or `GetModelCustomizationJob` in tight loops.** Polling risks throttling and wastes Lambda duration when EventBridge delivers state changes automatically.
:::

:::exam-lens Exam focus
- Know API Gateway front-door features (REST/HTTP stateless vs WebSocket stateful, Cognito/IAM/Lambda authorizers, WAF, X-Ray, CloudTrail, canary deployments, Lambda proxy integration).
- Know that EventBridge receives near real-time best-effort state changes for Bedrock model customization and batch inference jobs at no cost for AWS events.
- Know the five Bedrock PrivateLink endpoint service suffixes (`bedrock`, `bedrock-runtime`, `bedrock-mantle`, `bedrock-agent`, `bedrock-agent-runtime`), FIPS variants, `Enable Private DNS Name` vs `endpoint_url`, VPC Flow Logs, and custom endpoint policies.
- Know that routing Bedrock traffic over PrivateLink interface endpoints eliminates NAT gateway and internet gateway egress costs.
:::

## Summary

- Amazon API Gateway provides a scalable front door with Cognito/IAM/Lambda authorization, WAF protection, canary deployments, and X-Ray tracing for GenAI apps.
- Amazon EventBridge eliminates `GetModelCustomizationJob` and `GetModelInvocationJob` polling by triggering workflows on near real-time Bedrock job state changes.
- AWS PrivateLink interface endpoints keep Control Plane, Runtime, Mantle, and Agent traffic off the public internet across multiple Availability Zones.
- Enabling Private DNS routes standard Bedrock hostnames transparently, while custom VPC endpoint policies enforce which principals and actions can traverse the private endpoint.
