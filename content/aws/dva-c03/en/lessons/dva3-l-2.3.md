---
id: dva3-l-2.3
exam: dva-c03
lang: en
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-2.3]
title: Protect application flows that use AWS AI services
summary: "Control model access, protect inputs and outputs, constrain agent actions, and keep sensitive content out of logs."
scenario: "A claims portal adds an AI assistant that summarizes submitted documents and can open follow-up tickets. The security review finds broad model permissions, public network routing, and raw prompts in debug logs."
origin: ai-draft
status: draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain2.html
    title: "Content Domain 2: Security in the AWS DVA-C03 exam guide"
    checked: 2026-12-13
    expect: ["Identify and mitigate security risks associated with using and integrating AI services into application development"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-prereq.html
    title: "Prerequisites for running model inference (Amazon Bedrock)"
    checked: 2026-12-13
    expect: ["allow it to perform the model invocation API actions"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
    title: "Use interface VPC endpoints with AWS PrivateLink (Amazon Bedrock)"
    checked: 2026-12-13
    expect: ["without the use of an internet gateway, NAT device, VPN connection, or Direct Connect connection"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
    title: "Remove PII from conversations by using sensitive information filters (Amazon Bedrock)"
    checked: 2026-12-13
    expect: ["block or mask PII data"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-userconfirmation.html
    title: "Get user confirmation before invoking action group functions (Amazon Bedrock)"
    checked: 2026-12-13
    expect: ["requesting confirmation from your application users before invoking the action group function"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
    title: "Monitor model invocation using CloudWatch Logs and Amazon S3 (Amazon Bedrock)"
    checked: 2026-12-13
    expect: ["Model invocation logging is disabled by default", "model input data, and model output data"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
    title: "Data retention (Amazon Bedrock)"
    checked: 2026-12-17
    expect: ["retains your inputs and outputs within the AWS boundary for up to 30 days"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/resource-based-policies.html
    title: "Resource-based policies for Amazon Bedrock AgentCore"
    checked: 2026-12-13
    expect: ["Runtime, Gateway and Memory", "identity-based and resource-based policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
---

:::brief Generative AI assistant risks leaking PII or calling unapproved tools
A regional claims team adds an assistant to summarize documents and open follow-up tickets. The application role can invoke every available model. Requests travel through a public egress path, and debug logs contain claim text. A prompt injection in a submitted document could also try to make the assistant open an unauthorized ticket.

The developer needs several independent controls. No single guardrail makes the whole workflow safe. Limit who can call which model, control the network path, filter sensitive data, restrict agent actions, and treat logs as another copy of the input.
:::

## Identify security risks in AWS AI-integrated application flows

### Scope the application identity

An application should call an AI service through its workload identity, such as an IAM role attached to the runtime. Give that role only the actions and model resources the code needs. A Bedrock application using the Converse API requires the `bedrock:InvokeModel` permission. A role that invokes one approved model should not receive a broad managed policy simply because it is convenient during development.

Separate the application role from developer and deployment roles. The application role should not create guardrails, change model access, edit account settings, or manage its own permissions. The deployment role can configure those resources through reviewed changes. This separation limits damage if application credentials are exposed or a dependency is compromised.

### Protect the path and the data

An interface VPC endpoint powered by AWS PrivateLink lets a VPC reach supported Bedrock APIs without an internet gateway or NAT device. An endpoint policy can further restrict which principals or actions can use the endpoint. Network isolation does not replace IAM. The application still needs the required API permissions, and the endpoint does not decide whether a prompt is safe to send.

Treat every prompt and completion as application data. A prompt can contain names, account numbers, health details, source code, or internal instructions. Remove fields that the model does not need. Apply application authorization before retrieval and before any data is placed into context. For Amazon Bedrock, read the current data-retention mode and the selected model requirements before transmitting data. Retention can be configured at the account or project scope in a Region. A model can require a mode that allows retention or AWS review. AWS documents that Bedrock does not share content with model providers today, but handling and retention still depend on the selected model and configured mode. Verify the current terms and settings before claiming that inputs and outputs are not used for training or are not retained. For any external AI provider, check its contract and controls separately.

Bedrock Guardrails can filter prompt attacks, denied topics, and sensitive information. Sensitive information filters can block or mask selected personally identifiable information and custom patterns. A guardrail is a content control. It does not authenticate the user, authorize access to a claim, or guarantee that all sensitive values will be found. Keep application validation and access checks in place.

### Constrain tools and agent actions

An agent that can call a business API has more risk than a text only assistant. Treat each tool as a privileged operation. The application should authenticate the caller, check that caller's permission for the specific record and action, validate all parameters, and enforce limits in the API implementation. Do not trust the model to make those checks because a user asked politely or because the model generated a plausible explanation.

For actions with financial, legal, or operational impact, configure explicit user confirmation where the integration supports it. Amazon Bedrock Agents can return a confirmation step for selected action group functions. The application presents the action and its parameters to the user, then continues only after confirmation. The function itself still needs authorization and validation. Confirmation helps stop an unintended tool call. It does not grant the agent broader rights.

Keep user sessions separate. Use a session identifier generated by the application, bind it to the authenticated user, and prevent callers from selecting another user's session. A conversation transcript or agent state can contain private details, so access to that state must follow the same record ownership rules as the original data. For Amazon Bedrock AgentCore designs, resource-based policies can control which principals invoke Runtime and Gateway resources. The downstream tool API still checks the caller’s authority for its data and action.

### Decide what goes into logs

Model invocation logging is disabled by default. When enabled, it can record model requests, responses, and metadata in CloudWatch Logs or Amazon S3. That can help diagnose a failure, but it can also create another durable copy of confidential inputs and generated outputs. Large payloads may be written to S3 objects rather than appearing inline in log events.

Before enabling invocation logs, identify the data types the application sends, the destination account and Region, access roles, encryption settings, retention needs, and deletion process. Avoid recording raw prompt content in application debug messages. Use request identifiers, model identifiers, status, latency, and error categories for routine diagnostics. If payload capture is necessary for a limited investigation, use approved access and retention controls and remove the data when the investigation ends.

```oca-lab
{
  "id": "dva3-l-2-3-ai-bedrock-policy",
  "type": "policy",
  "title": "Least-privilege policy for an AI assistant calling Amazon Bedrock",
  "prompt": "Enable only InvokeModel for assistant_role and ensure exporting raw training data from the confidential bucket is denied.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "rules": [
    {
      "id": "allow-bedrock-invoke",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "enabled": true
    },
    {
      "id": "allow-confidential-export-legacy",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": true
    },
    {
      "id": "deny-confidential-pii",
      "effect": "DENY",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "assistant_role invokes approved Bedrock model",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "expect": "ALLOW",
      "explain": "The assistant needs InvokeModel only on the approved model."
    },
    {
      "label": "assistant_role attempts to read confidential PII bucket",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "expect": "DENY",
      "explain": "Enable deny-confidential-pii (or disable the legacy Allow) to block unapproved data exposure."
    },
    {
      "label": "assistant_role attempts iam:AttachRolePolicy",
      "subject": "assistant_role",
      "action": "iam:AttachRolePolicy",
      "resource": "*",
      "expect": "DENY",
      "explain": "No Allow grants IAM privilege changes."
    }
  ]
}
```

## Enforce least privilege, guardrails, and output validation

During a change review, the team maps each control to a place where it can be enforced. The model role is restricted to the approved inference action and resource. Network engineers create a Bedrock interface endpoint in the workload VPC. The application validates that the signed in adjuster can view a claim before assembling a prompt. A sensitive information filter masks claim identifiers that do not need to reach the model.

The assistant can draft a follow-up ticket, but the ticket API checks the user's authorization and validates the allowed fields. A high-impact action requires a confirmation screen that shows the exact ticket operation. Logs contain a request ID and outcome code. Invocation payload logging stays off for normal operation. If the team later needs payload capture for a short diagnostic window, the change record specifies who can read the logs and when they will be deleted.

| Control | What it can enforce | What it does not replace |
| --- | --- | --- |
| IAM role permissions | Which APIs and model resources the workload can invoke | User level access checks inside the application |
| VPC interface endpoint | A private network path to supported Bedrock APIs | IAM authorization or prompt filtering |
| Sensitive information filter | Blocking or masking configured data patterns | Application data minimization and record authorization |
| Action confirmation | A user decision before a configured action runs | Server side permission checks or parameter validation |
| Invocation logging controls | Where selected request and response data is stored | Safe application logging and data retention decisions |

The review record should identify the exact model, API operation, role, endpoint, guardrail, action groups, and logging destination. Recheck the model's current data handling terms when the model or account configuration changes. A private endpoint is useful for traffic isolation, but it does not mean that the application can send any data without review.

:::predict Why should an AI assistant never execute database writes directly using a wildcard IAM role?
Prompt injection could steer the model into unintended actions; least-privilege scoping and deterministic validation limit blast radius.
:::

:::warning Avoid trusting unvalidated LLM outputs for privileged actions
- Giving the runtime a broad administrator or full access policy. Grant only the inference actions and model resources the workload needs.
- Assuming a private endpoint encrypts or filters prompts by itself. Use the network path together with IAM, application checks, and data controls.
- Sending an entire customer record when the model needs only two fields. Minimize the prompt before invoking the model.
- Treating a guardrail as a substitute for authorization. Check the caller and requested record in application code.
- Allowing an agent to execute a write operation without an independent server side permission check. Validate the user and arguments at the tool implementation.
- Enabling invocation logging for debugging without reviewing the payload contents, destination access, and retention. Start with metadata and add payload capture only for an approved need.
:::

:::exam-lens Mitigate prompt injection, data leakage, and excessive agency
- Match a workload role to the inference API action and model resource it needs.
- Recognize that a VPC interface endpoint provides private connectivity, while IAM still controls API access.
- Select filtering or masking controls for prompts and responses that may contain sensitive information.
- Protect agent tool use with scoped authorization, parameter checks, and confirmation for consequential actions.
- Notice that invocation logs can contain model inputs and outputs, then choose logging and retention controls accordingly.

Key takeaways:

- An AI integration inherits the application's identity, data, network, and logging risks.
- Limit model invocation permissions to the workload's required actions and resources.
- Use a private endpoint where the network design requires private connectivity, and keep IAM authorization in place.
- Minimize sensitive prompt data and configure filters for the patterns the application must block or mask.
- Check the model's current data handling terms instead of assuming every model has identical retention.
- Validate tool actions in application code and require confirmation where an action could have significant impact.
- Treat model invocation and application logs as copies of sensitive data with deliberate access and retention controls.
:::
