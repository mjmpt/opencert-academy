---
id: awsscs-l-021
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: en
title: Secure workload administration and application guardrails
summary: Remove routine inbound administration and apply layered protections to runtime
  and generative AI workloads.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Configure secure administrative access to compute resources
  - Implement protections and guardrails for generative AI applications
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager.html
  title: AWS Systems Manager Session Manager
  checked: '2026-12-13'
  expect:
  - Session Manager provides secure node management without the need to open inbound
    ports, maintain bastion hosts, or manage SSH keys.
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-security.html
  title: Security in AWS Lambda
  checked: '2026-12-13'
  expect:
  - security, governance, and compliance for AWS Lambda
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
A healthcare analytics team has operators connecting to EC2 hosts through a shared bastion and long-lived SSH keys. The same team is adding a generative AI assistant that can retrieve internal runbooks. Security review calls for auditable administration and controls against unsafe model inputs and outputs.
:::

## What you need to know

### Prefer managed administrative paths

Administrative access is a workload security control because a maintenance channel can become a route to data or operating system control. Systems Manager Session Manager provides interactive access to managed nodes without opening inbound ports, maintaining bastion hosts, or managing SSH keys. It uses Systems Manager permissions and agent connectivity. Administrators still need narrowly scoped authorization, and the node must meet Systems Manager prerequisites.

Session Manager is not automatically an audit solution simply because it avoids SSH. Configure session logging and access controls to meet the organization's evidence requirements. Restrict who can start sessions, which instances they may target, and which session documents they can use. Consider whether users can run privileged commands after connecting. A restricted connection can still result in broad host access if the operating system account is powerful.

EC2 Instance Connect offers a different administrative path using supported connection flows. Compare the operational requirement and supported environment. If the requirement is centralized interactive access with no inbound administration ports and managed session records, Session Manager is a strong fit. If a team uses a supported SSH path, Instance Connect can provide temporary public key delivery for the connection. In either case, secure the identity that initiates the connection and record the session where required.

A secure access design includes break-glass procedures, approval, and revocation. Test the procedure before an outage. Confirm that operators can access the right nodes while ordinary users cannot. Remove the bastion path only after the managed access path and monitoring have been validated.

### Guard the workload boundary

Runtime isolation, least privilege, network reachability, and observability all matter. EC2 security depends partly on guest operating system configuration and attached role permissions. Container task permissions should remain separate from service execution permissions. Lambda code runs with its execution role, so code paths and dependencies must be reviewed alongside the role. Do not rely on a single perimeter control to protect a compromised process.

For serverless applications, review event sources and function permissions. Resource-based policies may allow other principals or services to invoke a function. A private network attachment can control connectivity to private resources, but does not by itself make a function's public invocation policy safe. Review who can invoke, what the function can call, what data it handles, and what is logged.

### Apply layered controls to generative AI applications

A generative AI application introduces input and output paths that may cross trust boundaries. Prompt injection can cause a model to treat untrusted content as instructions. Sensitive information may appear in retrieved context or model output. Insecure tool use can let a model initiate actions beyond the user's authority. These are application design risks, so model selection alone does not solve them.

Start with a threat model: identify users, model endpoints, retrieved sources, tools, secrets, and downstream systems. Limit the data retrievable by each user and the actions available to each tool. Separate read-only retrieval from state-changing operations. Require explicit authorization and validation in conventional application code before executing a sensitive tool call. Treat model output as untrusted input when it is used in a command, query, URL, or policy decision.

Use input and output controls appropriate to the application, such as filtering, classification, grounding, and review for sensitive actions. Keep system instructions separate from user content, but do not assume prompt wording is a security boundary. Log enough request metadata and tool decisions to investigate abuse while minimizing retention of sensitive prompts and responses. Test adversarial cases and failure modes as the application changes.

The OWASP guidance for large language model applications is a useful threat taxonomy, but the control must match the specific architecture. A retrieval system needs access control on the retrieved documents, not only a prompt asking the model to respect access. A tool-enabled assistant needs server-side authorization for each tool action, not merely a model confidence threshold.

## How it works in practice

The analytics team first inventories its EC2 nodes and confirms that they are Systems Manager managed. It assigns operators a role that permits sessions only to approved production instances, configures session logs to the required destination, and alerts on privileged sessions. The team tests the path with a normal operator and a break-glass identity. It then disables inbound SSH from the shared bastion after confirming recovery procedures.

For the assistant, the team limits retrieval to documents the requesting user may access. The model can propose a report query but cannot submit arbitrary SQL. Application code maps approved requests to parameterized query templates and applies the user's authorization before execution. If the model proposes an unsupported tool call, the application rejects it and records the reason. This prevents a persuasive prompt from granting the model new authority.

Before release, security staff test direct and indirect prompt injection, attempts to retrieve another department's records, malformed tool arguments, and requests to expose credentials. They confirm that secrets are not included in prompts, logs follow the data retention policy, and sensitive actions require a human approval step. Testing is repeated after tool permissions or retrieval sources change.

### Compare administrative access choices

| Method | Access pattern | Main review questions |
| --- | --- | --- |
| Bastion with SSH | Inbound path through a managed host | Key lifecycle, ingress exposure, host hardening, session records |
| Systems Manager Session Manager | Managed interactive session without inbound ports | Node management status, IAM targeting, session logging, OS privilege |
| EC2 Instance Connect | Supported SSH workflow with temporary key delivery | Principal authorization, network path, host support, connection evidence |
| Direct long-lived SSH keys | Persistent credentials on an inbound path | Key storage, rotation, scope, exposure, and audit gaps |

### Make controls fail closed

A model service timeout should not cause the application to skip authorization. A content filter outage should not silently expose unrestricted data. A logging outage should trigger the application's defined handling for sensitive operations. Set these behaviors explicitly and exercise them in tests. The safest fallback may be to allow a low-risk read operation while blocking state changes, but that decision must come from the system's risk design.

:::predict Evidence check: The analytics team can restrict Session Manager to approved EC2 instances and log sessions, while the assistant retrieves only user-authorized runbooks. What should the security review verify before removing the bastion?
Verify managed-node connectivity, least-privilege session and operating-system permissions, log delivery, and tested break-glass access. For the assistant, confirm retrieval authorization and server-side validation of every tool action; prompt wording alone cannot enforce either boundary.
:::

:::warning Common pitfalls
- Removing a bastion before validating Systems Manager connectivity can strand responders. Test ordinary and emergency paths first.
- Treating session access as harmless ignores the operating system permissions granted after login. Restrict both connection and host privilege.
- Assuming a VPC attachment blocks public invocation confuses network egress with function authorization. Review invocation policies independently.
- Relying on prompt instructions to prevent data leakage leaves retrieved data and tools exposed. Enforce access in application services.
- Executing generated commands or queries directly turns untrusted output into authority. Validate structured arguments and use constrained operations.
- Logging complete prompts by default can preserve sensitive data unnecessarily. Define the investigation value and retention limits.
:::

:::exam-lens Exam focus
- Choose managed administrative access that reduces exposed inbound paths and supports auditing.
- Identify the IAM and node prerequisites behind an administrative session.
- Review runtime identity and invocation boundaries for compute services.
- Recognize prompt injection, excessive tool authority, and sensitive data disclosure risks.
- Apply server-side authorization and validation to model-initiated actions.
:::

## Summary

- Administrative channels need least privilege, audit evidence, and tested recovery procedures.
- Session Manager can remove the need for inbound SSH when nodes and identities are configured for it.
- Runtime roles and invocation policies remain important for serverless workloads.
- Generative AI guardrails must enforce data and action boundaries outside the model prompt.
- Validate failure behavior and retest when data sources or tools change.
