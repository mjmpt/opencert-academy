---
id: awsscs-l-029
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: en
title: Enforce TLS at public service boundaries
summary: Select and validate TLS controls at Amazon S3 and Application Load Balancer
  boundaries.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - HTTP transmits data in plain text
  - aws:SecureTransport
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
  title: Security policies for your Application Load Balancer
  checked: '2026-12-13'
  expect:
  - An HTTPS listener requires a security policy
  - An HTTPS listener requires a security policy.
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
A healthcare analytics team receives partner uploads into Amazon S3 and serves an administrative portal through an Application Load Balancer (ALB). An audit finds that one integration still sends HTTP requests and that the ALB has inconsistent TLS policies between environments. The team must reject unencrypted S3 requests and use a deliberate listener policy while retaining a measured path for older clients.
:::

## What you need to know

### TLS protects a connection, not every route automatically

Transport Layer Security (TLS) encrypts traffic between two endpoints and helps protect it from eavesdropping and modification in transit. Amazon S3 accepts HTTP and HTTPS. HTTP is plaintext, so sending a sensitive object over HTTP exposes its contents to network observers. HTTPS uses TLS. AWS documents support for TLS 1.2 and TLS 1.3 across S3 API endpoints, with the noted exception that TLS 1.3 is not supported on Multi-Region Access Points. Client and endpoint negotiate a mutually supported protocol and cipher. A secure endpoint does not force every client to use it: an application may still choose an HTTP URL unless a resource policy blocks that request.

A useful control model has three checks. First, choose a TLS-capable endpoint. Second, require the transport properties that match the organization’s policy. Third, observe actual connections and remediate incompatible clients. A secure URL in source code is helpful but does not prove that every caller uses it. Policy enforcement protects the resource even when a client is misconfigured.

### Bucket policy conditions

S3 supports the global condition key `aws:SecureTransport`, which evaluates whether the request used HTTPS. A bucket policy can explicitly deny requests when that value is false. This checks transport security without constraining the specific TLS version. If policy requires a minimum protocol, the S3 condition key `s3:TlsVersion` can make a numeric comparison. These controls answer different questions: SecureTransport asks whether TLS is used; TlsVersion asks which version was negotiated.

Explicit deny is operationally useful because it overrides an otherwise matching allow. Apply the statement to both the bucket ARN and its object ARN pattern so bucket-level and object-level operations are covered as intended. Validate policy scope and test expected clients in a nonproduction bucket. An accidental policy that denies all requests can disrupt ingestion and retrieval, so maintain a recovery path through authorized administration.

### Listener policy and client compatibility

An ALB HTTPS listener requires a security policy. A policy defines supported protocols and ciphers for the client-to-load-balancer TLS negotiation. The client and listener negotiate from their supported sets. The console and infrastructure deployment methods may select different defaults if you omit the policy, so explicitly review the policy in configuration rather than assuming every environment received the same default. AWS does not support custom security policies for Application Load Balancers; choose a supported managed policy.

A restrictive policy may meet a compliance requirement but reject legacy clients. Use ALB connection logs or access logs to identify negotiated protocol details, then inventory clients before tightening. The decision should consider the required minimum protocol, client compatibility, and organizational standard. Keep frontend and backend legs distinct in the design. Selecting a listener policy controls frontend negotiation; backend connections follow AWS-documented behavior based on the selected listener policy, and cannot be independently chosen in the same way.

| Control | What it checks | Operational use |
|---|---|---|
| `aws:SecureTransport` | HTTPS versus non-HTTPS request | Deny plaintext S3 requests |
| `s3:TlsVersion` | Negotiated TLS version | Enforce a minimum protocol version |
| ALB security policy | Protocols and ciphers for listener negotiation | Standardize inbound HTTPS compatibility |
| Connection or access logs | Protocol actually negotiated | Find clients before a policy change |

## How it works in practice

For the upload bucket, place an explicit deny in the bucket policy. Preserve the existing least-privilege allows and add the deny as a separate statement. For example, the policy logic is:

```json
{
  "Effect": "Deny",
  "Principal": "*",
  "Action": "s3:*",
  "Resource": ["arn:aws:s3:::partner-ingest", "arn:aws:s3:::partner-ingest/*"],
  "Condition": {"Bool": {"aws:SecureTransport": "false"}}
}
```

This statement blocks HTTP regardless of a broader allow. In a controlled test, send an HTTPS request using the application’s normal role and confirm it succeeds. Then test an HTTP request with the same identity and confirm it is denied. Avoid placing real credentials in command history or ticket output. If a minimum version is needed, use the documented `s3:TlsVersion` condition key and verify the chosen threshold against every supported client before production rollout.

For the portal, define the ALB HTTPS listener and set an approved security policy explicitly in the deployment template. Inspect supported policy protocols with the ELB API when evaluating candidates:

```sh
aws elbv2 describe-ssl-policies \
  --names ELBSecurityPolicy-TLS13-1-2-Res-2021-06
```

The command returns policy protocol and cipher information. Compare that output with the compliance baseline and the application’s client inventory. Enable the appropriate logs before a staged change. Start with a test listener or low-risk environment, verify successful connections from supported clients, and inspect failed handshake reports. A failure may arise from the client’s protocol support, trust configuration, or network path, so correlate the time and source before attributing it to the policy.

During the change window, deploy the policy consistently to each environment, verify listener configuration after deployment, and make a real TLS request from an approved client. Confirm that the certificate hostname and trust chain also validate; TLS encryption without correct identity validation does not establish that the client reached the intended service. Monitor application errors and handshake results. Keep the prior configuration available for rollback, subject to security approval.

:::predict Evidence check: The S3 policy rejects HTTP, while ALB logs show clients negotiating different protocols in two environments. What should the team verify before standardizing listeners?
Keep the S3 HTTPS denial and separately inventory the ALB clients’ negotiated protocols using available connection evidence. Select an approved managed listener security policy that meets the minimum requirement, test supported clients in stages, and verify the configured policy and successful TLS identity validation in each environment.
:::

```oca-lab
{
  "id": "awsscs-029-tls-rollout",
  "type": "branch",
  "title": "Review a TLS policy rollout",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "S3 rejects plaintext requests, but ALB clients negotiate different protocols across environments. What should the team do before rollout?",
      "choices": [
        {
          "label": "Use connection evidence to inventory clients, then select and stage an approved listener policy.",
          "verdict": "best",
          "outcome": "The team can check compatibility and apply a consistent policy with evidence.",
          "explain": "A staged change identifies clients that may fail under the chosen protocol policy.",
          "next": "second"
        },
        {
          "label": "Use the successful negotiation from one environment to approve every client.",
          "verdict": "avoid",
          "outcome": "Other approved clients may fail at rollout.",
          "explain": "Clients in the two environments negotiate different protocols. Validate each required client against the proposed listener policy."
        }
      ]
    },
    "second": {
      "prompt": "One approved client fails after the listener change. What should the operator verify first?",
      "choices": [
        {
          "label": "Revert every listener permanently before examining the failed connection.",
          "verdict": "avoid",
          "outcome": "The compatibility issue remains unexplained.",
          "explain": "An emergency rollback may restore service, but a permanent decision requires evidence about the failing client and policy."
        },
        {
          "label": "Check its negotiated protocol support, certificate validation, and the listener policy actually deployed.",
          "verdict": "best",
          "outcome": "The operator can isolate compatibility or configuration evidence before deciding remediation.",
          "explain": "A handshake failure can have multiple causes, so verify the client and deployed listener settings."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming HTTPS is forced because the endpoint supports it.** Add a policy denial for plaintext requests.
- **Confusing transport enforcement with protocol minimums.** Use `aws:SecureTransport` for HTTPS-only and `s3:TlsVersion` for a version threshold.
- **Relying on an implicit ALB default.** Set and review the listener policy explicitly across deployment methods.
- **Changing policy before identifying clients.** Use connection evidence and a staged rollout to discover compatibility gaps.
- **Treating frontend and backend as one TLS negotiation.** Review each leg and the documented ALB backend behavior.
:::

:::exam-lens Exam focus
- Choose between HTTPS-only enforcement and a minimum TLS version condition.
- Identify the role of an ALB security policy in protocol and cipher negotiation.
- Use connection evidence to manage compatibility before tightening a policy.
- Distinguish client-to-load-balancer protection from service-to-service controls.
:::

## Summary

- S3 supports HTTP and HTTPS, so resource policy can enforce encryption in transit.
- `aws:SecureTransport` checks HTTPS use; `s3:TlsVersion` checks a negotiated version.
- ALB HTTPS listeners require a security policy that determines supported protocols and ciphers.
- Logs reveal client behavior and support a staged policy migration.
- Validate identity, scope, compatibility, and rollback before a production change.

A useful review record includes the chosen policy name, the reason it meets the baseline, the client groups tested, and the evidence reviewed after deployment. Record exceptions with an owner and an expiration or reassessment date. This prevents a temporary compatibility allowance from becoming an undocumented permanent downgrade. When a client cannot support the required policy, isolate the exception and plan remediation rather than weakening every listener. Revisit the inventory when applications or partner integrations change.
