---
id: secai-l-2.3
exam: secaiplus
exam_version: "exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026"
objective_ids: [secai-2.3]
lang: en
title: "Access controls for AI models, data, agents, and APIs"
summary: "Enforce least-privilege access controls across model endpoints, training and RAG data stores, autonomous AI agents, and network API boundaries."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/security-iam.html
    title: "Identity and access management for Amazon Bedrock (AWS)"
    checked: 2026-12-08
    expect: ["iam", "bedrock"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/policy.html
    title: "Policy in Amazon Bedrock AgentCore: control agent interactions (AWS)"
    checked: 2026-12-08
    expect: ["policy", "agent"]
  - url: https://learn.microsoft.com/en-us/azure/ai-foundry/agents/overview
    title: "What is Azure AI Foundry Agent Service? (Microsoft Learn)"
    checked: 2026-12-08
    expect: ["agent", "tools"]
  - url: https://genai.owasp.org/llmrisk/llm062025-excessive-agency/
    title: "LLM06:2025 Excessive Agency (OWASP)"
    checked: 2026-12-08
    expect: ["excessive agency", "agency"]
  - url: https://www.cisa.gov/resources-tools/resources/careful-adoption-agentic-ai-services
    title: "Careful Adoption of Agentic AI Services (CISA)"
    checked: 2026-12-08
    expect: ["agentic", "services"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software engineering team deploys an internal DevOps AI agent that helps developers look up Kubernetes pod logs and restart failing staging workloads. During an access review, you find that every user shares a single static API key to invoke the hosted model, the agent's service account holds cluster-admin rights across both staging and production namespaces, and the vector database storing runbooks is reachable over a public subnet with no authentication. You need to redesign access controls across four distinct surfaces: model access, data access, agent access, and network/API access.
:::

## What you need to know

### Why AI systems create multi-layered access boundaries

In a traditional web application, IAM governs who can call an API and which database rows a user can read. An AI architecture adds two new identities and resources: the **model** itself (weights, fine-tuning jobs, inference endpoints) and the **agent** (an autonomous orchestrator that selects tools and executes actions on a user's behalf). Failing to separate user identity, application identity, and agent tool permissions creates privilege escalation paths known as confused deputy and excessive agency vulnerabilities.

### Model access

Model access controls define who can invoke, fine-tune, export, or delete specific models:

- **Role-based and attribute-based access control (RBAC/ABAC)**: separate administrative actions (creating fine-tuning jobs, modifying guardrails, exporting weights) from inference actions (`InvokeModel`). Application workloads only receive inference permissions for explicitly approved model IDs or versions.
- **Model weight protection**: store proprietary or fine-tuned model weights in restricted registries and object buckets with read permissions limited to the serving runtime identity. Never grant developers or end-user roles direct download access to production weights unless required by policy.
- **Environment isolation**: bind separate IAM roles and model deployments to development, staging, and production so experimentation traffic cannot exhaust production quotas or read production model artifacts.

### Data access

Data access governs training corpora, evaluation sets, prompt logs, and RAG knowledge bases:

- **Pipeline separation**: grant read-only access on curated training datasets to training jobs, and block inference workloads from reading raw training buckets directly.
- **Document-level authorization in RAG**: enforce the calling user's identity and group memberships when querying vector stores, rather than running retrieval under an all-powerful shared service account. If a user lacks permission to open a confidential HR file in SharePoint, the RAG retriever must never pull chunks from that file.
- **Cross-tenant isolation**: use separate namespaces, indexes, or strict tenant-ID cryptographic claims inside tokens so one customer or department can never query another's embeddings.

### Agent access

OWASP LLM06 (Excessive Agency) and CISA's guidance on agentic AI highlight three dangers when agents invoke tools: excessive functionality (giving an agent tools it does not need), excessive permissions (giving a read task write/delete credentials), and excessive autonomy (executing high-impact actions without human approval).

- **Identity delegation and scoping**: pass constrained, short-lived tokens tied to the invoking user's permissions rather than granting the agent a static superuser account. An agent acting for a junior developer must inherit the junior developer's read-only rights, never cluster-admin.
- **Tool-level least privilege**: split tools cleanly into read-only queries (`get_pod_logs`) and state-changing actions (`restart_deployment`), and assign the agent only the minimum tool set needed for its task.
- **Policy enforcement outside the LLM**: evaluate deterministic authorization policies (such as Cedar-style tool policies or API gateway RBAC) before any tool executes. Never rely on a system prompt like "Do not touch production" as an access control.
- **Human confirmation gates**: require explicit user approval before an agent executes destructive, financial, or cross-boundary tool calls.

### Network and API access

Network and API controls enforce transport boundaries and eliminate exposed endpoints:

- **Short-lived credentials over static keys**: replace long-lived API keys with managed identities, OIDC workload federation, or short-lived scoped tokens stored in a secrets vault.
- **Private networking**: route traffic between applications, vector databases, and inference endpoints over private VPC links, service endpoints, or mutual TLS (mTLS) channels, blocking public internet ingress to internal model servers and vector stores.
- **API gateway mediation**: terminate external connections at a hardened API gateway that validates JWT signatures, enforces IP allowlists, checks tenant claims, and prevents Server-Side Request Forgery (SSRF) when agents fetch external URLs.

| Access surface | Core principle | Example control | Failure mode if missing |
|---|---|---|---|
| Model access | Separate inference from admin/weights | IAM policy allowing `InvokeModel` on approved model ARN only | Unauthorized fine-tuning, weight theft, shadow model use |
| Data access | Preserve source ACLs end to end | Per-user token claims passed as vector filter | Cross-tenant or cross-department confidential data leak |
| Agent access | Limit tools, permissions, and autonomy | Deterministic policy engine blocking prod mutations | Confused deputy or prompt injection deleting production |
| Network / API access | Private paths and short-lived auth | VPC private endpoints, mTLS, OIDC workload identity | Public vector-DB scraping, leaked static API keys |

## How it works in practice

To remediate the DevOps agent from the scenario, you separate permissions across IAM model invocation, agent tool policy, and private network routing.

First, restrict the application's IAM role so it can invoke only a specific approved model and guardrail profile, with zero permissions to modify models or read training buckets:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "InvokeApprovedModelWithGuardrail",
      "Effect": "Allow",
      "Action": ["bedrock:InvokeModel"],
      "Resource": [
        "arn:aws:bedrock:us-east-1:111122223333:foundation-model/approved-model-id"
      ],
      "Condition": {
        "StringEquals": {
          "bedrock:GuardrailIdentifier": "gr-devops-prod-01"
        }
      }
    }
  ]
}
```

Second, place a deterministic policy check in front of the agent's Kubernetes tool dispatcher so tool execution checks caller role, namespace, and action type outside the LLM context:

```python
ALLOWED_ACTIONS = {
    "developer": {"namespaces": {"staging"}, "tools": {"get_pod_logs", "restart_staging_pod"}},
    "sre_lead": {"namespaces": {"staging", "production"}, "tools": {"get_pod_logs", "restart_staging_pod"}},
}

def authorize_tool_call(user_role: str, namespace: str, tool_name: str) -> bool:
    policy = ALLOWED_ACTIONS.get(user_role)
    if not policy:
        return False
    return namespace in policy["namespaces"] and tool_name in policy["tools"]
```

Third, move the vector store into a private subnet accessible only from the orchestrator security group over TLS with OIDC service authentication, and disable public IP assignment. Even if a prompt injection tells the agent to restart a production pod or query another team's runbooks, the deterministic tool dispatcher and private vector filter deny both actions.

:::predict The agent only needs to restart staging workloads, but its service identity can restart production workloads too. Which change best addresses the demonstrated excess permission?
Restrict the tool identity and deterministic authorization policy to the staging namespace and the required restart action. Verify that staging requests succeed and production requests are denied, with both decisions logged. A system prompt asking the agent to avoid production is not an authorization control, and replacing credentials without narrowing their scope would leave the excess permission intact.
:::

```oca-lab
{
  "id": "secaiplus-2-3-devops-access",
  "type": "branch",
  "title": "Scope the DevOps agent",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "A shared model key is used by all engineers. What is the first access improvement?",
      "choices": [
        {
          "label": "Move to attributable identities and scoped credentials, then verify invocation records.",
          "verdict": "best",
          "outcome": "Access can be reviewed and revoked by identity.",
          "explain": "Scoped identity improves attribution and bounds each caller's permitted model access.",
          "next": "tool"
        },
        {
          "label": "Keep the key and add a note asking users not to share it.",
          "verdict": "avoid",
          "outcome": "Attribution and individual revocation remain unavailable.",
          "explain": "A note does not create per-user identity or limit the credential's scope."
        }
      ]
    },
    "tool": {
      "prompt": "The agent is approved to restart staging workloads. Which policy should govern the action?",
      "choices": [
        {
          "label": "Permit the restart tool only for staging and verify production denial in logs.",
          "verdict": "best",
          "outcome": "The approved task is bounded and auditable.",
          "explain": "A deterministic policy checks the namespace and action before the tool executes."
        },
        {
          "label": "Allow the model to infer whether a production restart is appropriate.",
          "verdict": "avoid",
          "outcome": "Model output becomes a substitute for authorization.",
          "explain": "A natural-language instruction cannot enforce namespace permissions at execution time."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Giving an AI agent a shared superuser service account.** When an agent executes tools under global admin credentials instead of scoped user-delegated permissions, any user can trick the agent into crossing privilege boundaries.
- **Relying on prompt instructions to enforce authorization.** Telling an agent "Only restart staging pods" in the system prompt is not a security boundary; a prompt injection can override it unless code or an external policy engine enforces the restriction.
- **Sharing a single static API key across teams and environments.** Shared keys destroy audit attribution, make key rotation painful, and prevent per-team quota enforcement.
- **Leaving vector databases open inside internal networks without authentication.** Lateral movement or SSRF from another microservice can dump all indexed embeddings and document chunks if the vector store trusts all local traffic.
- **Granting fine-tuning or model-export permissions to runtime inference roles.** Compromising a web tier should never allow an attacker to alter training jobs or download proprietary model weights.
:::

:::exam-lens Exam focus
- Apply least privilege across all four surfaces: **model access**, **data access**, **agent access**, and **network/API access**.
- Recognize **excessive agency** (excessive tools, excessive permissions, excessive autonomy) and select deterministic mitigations such as scoped user-delegated tokens, read-only tool separation, external policy enforcement, and human confirmation for high-impact calls.
- Know why RAG systems must propagate user identity/ACL claims into vector queries rather than running retrieval under an unrestricted service credential.
- Identify private network controls (private endpoints, mTLS, API gateway mediation, short-lived workload tokens) that protect internal AI components.
:::

### Resolve the DevOps access review

The access review has three concrete findings: a shared model key prevents attribution, a cluster-admin agent identity spans staging and production, and the runbook index is public and unauthenticated. The team says the model is internal, so the shared key is low risk. That explanation does not address who invoked it or how to revoke one user's access. Another engineer argues that broad cluster rights are needed because the agent must restart workloads. That does not justify production scope when the stated task is staging support. A third suggests that a private subnet alone protects the vector database. Network location cannot establish user authorization or service identity.

Separate the human caller, application workload, model endpoint, data retriever, and tool identity. Replace the shared key with attributable identities and short-lived scoped credentials where supported. Limit model permissions to approved inference endpoints, with administrative and weight-export rights separated. Pass caller authorization into retrieval and filter records by document ACL and tenant or team. Keep index writes restricted to the ingestion service. Split read-only log tools from restart tools and require a deterministic policy check before any state change. Restrict the restart permission to the staging namespace and the named action. Put the index behind authenticated private connectivity, and verify that the application cannot reach it through an unintended public route.

Resolve uncertainty with evidence: inspect identity policy, token claims, vector query filters, network exposure, tool logs, and successful or denied action records. A failed request could reflect a missing role assignment rather than a network problem; a successful retrieval could still violate document ACLs. Test both. Remove the shared key only after the replacement path is verified and monitored. Maintain a rollback plan that does not reintroduce a permanent shared credential. Document the owner of each boundary and review permissions when the agent's task changes.

## Summary

- Securing AI access requires distinct controls for models, data pipelines, autonomous agents, and network/API boundaries.
- Model access separates administrative and weight-export rights from scoped inference permissions.
- Data access enforces per-user ACL filtering in RAG retrieval and isolates training corpora from runtime workloads.
- Agent access mitigates excessive agency by scoping tools, delegating caller identity, enforcing deterministic policies outside the model, and gating destructive actions with human approval.
- Network and API controls replace static keys with short-lived workload identities and place model and vector endpoints behind private links and authenticated gateways.
