---
id: dbx-l-6.8
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-6.8]
lang: en
title: "Using AI Gateway to track LLM and agent deployments"
summary: "['AI Gateway functions track usage, payloads, and volume bounds per service.', 'Usage tables attribute tokens to services, callers, and workloads.', 'Inference tables preserve governed payloads for incident investigation.', 'Rate limiting contains bursts and rogue jobs per identity class.', 'Current gateway documentation decides exact tables and behaviours per workspace.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-gateway/overview-serving-endpoints
    title: "AI Gateway for serving endpoints (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Guardrails", "inference tables"]
  - url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
    title: "Governance for model serving endpoints (Databricks docs)"
    checked: 2026-12-10
    expect: ["Enable inference tables", "Rate limits"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Several LLM endpoints and an agent now serve the workspace through governed paths. Leadership cannot answer basic questions: how many tokens did each service consume, which callers drove spikes, what did requests and responses look like during an incident, and which services breached rate expectations. The engineer must use AI Gateway tracking features across inference tables, usage tables, and rate limiting to make deployments observable and bounded.

## What you need to know

### AI Gateway is the governed tracking layer for served models

AI Gateway, in its current Unity Gateway forms and legacy endpoint governance forms, attaches tracking, logging, guardrails, and rate controls to model and agent services. The exam vocabulary centres on inference tables, usage tables, and rate limiting as the three tracking behaviours to master. Current documentation splits these features across gateway generations, so the professional habit is to verify which form a workspace uses while keeping the three functions conceptually separate. Exam stems name the function needed, such as token attribution or payload investigation, and the correct answer enables that gateway function on the governed service path.

### Usage tables attribute volume, tokens, and callers

Usage tracking records token counts and request volumes per endpoint and caller dimensions in governed system tables, answering attribution questions finance and operations ask. Who drove the spike, which endpoint consumed the budget, and whether growth is traffic or prompt bloat all resolve from usage records rather than estimates. Endpoint usage tables in the legacy gateway and gateway usage tables in current forms serve this role under their respective schemas. The design states dimensions retained, access restricted to authorised roles, and review cadence. Stems asking which service spent the tokens point at usage tracking specifically, not payload inspection.

### Inference tables preserve payloads for investigation

Payload logging to inference tables stores request and response records in Unity Catalog Delta tables for services where the feature is enabled, supporting incident diagnosis, sampled quality review, and compliance retention. Current gateway documentation notes payload size behaviours and retention considerations that the design must read rather than assume. Privacy discipline applies with force here, because payloads carry prompts and answers. Masking, retention periods, and reader permissions are part of enablement. Exam stems asking what a service actually said during an incident point at inference tables. Usage aggregates cannot answer payload questions, and payload tables cannot answer attribution questions efficiently. Name the right table per question.

### Rate limiting bounds every service through the gateway

Rate limits at the gateway and endpoint layers cap queries or tokens per minute for services, users, or groups, containing abuse, rogue jobs, and runaway retries as domain six cost lessons covered. Limits are configured per service class with burst expectations stated, and breaches route to owners through monitoring signals. Workspace quotas for managed models sit beside configured limits as a separate ceiling the design reads from current documentation. The assessed habit is a per service tracking plan: usage attribution on, payload logging where justified with retention, limits set per identity class, and review ownership. Gateway questions in the exam name one function at a time. Answer with that function enabled correctly rather than with a generic observability slogan.

## How it works in practice

The example separates the three gateway functions leadership asked about. Each function answers a different question, so enablement decisions are per service rather than global decoration.

```python
GATEWAY_PLAN = [
    {'function': 'usage tables', 'answers': 'who spent tokens on which service'},
    {'function': 'inference tables', 'answers': 'what requests and responses occurred'},
    {'function': 'rate limiting', 'answers': 'how bursts and abuse are bounded per identity'},
]
```

Map leadership questions to rows. Token attribution by service and caller resolves from usage records. Incident payload questions resolve from inference tables under retention discipline. Spike containment resolves from rate limits scoped per identity class. A service that enables only one row answers only one leadership question, however modern its dashboard looks. Current documentation matters for exact table names, gateway generation, and payload behaviours in a given workspace. The exam tests function selection logic that survives those naming changes. When a stem asks how to track a deployment, name the gateway function matching the question, its governed data, and its owner. That precision is the objective. Keep evaluation and monitoring connected by using the same scorers and the same trace shape in both phases. Then a production quality drop can be compared directly with the offline result that justified release, and a scorer change does not create two different definitions of good. When a stem contrasts a pre-release experiment with live traffic analysis, that continuity is usually the intended distinction, and the wrong options swap the two phases. Monitoring reviews should start from decisions taken, not graphs admired. For each alert that fired, record whether it led to a rollback, an investigation, a dataset addition, or no action, and why. Signals that never change a decision are candidates for removal or threshold tuning, because they consume attention that real breaks need. Signals that repeatedly fire without owners are staffing findings, not tooling findings. This decision centred review keeps dashboards honest as traffic and features evolve. It also creates the trend history that lets a team defend alert budgets. In short, audit the monitoring system with the same rigour it applies to the monitored service. Gateway enablement should be inventoried per service with explicit exclusions justified. Some low risk internal services may reasonably skip payload logging while keeping usage attribution and limits, provided the decision and its owner are recorded. Uninventoried gaps, where nobody knows whether a service logs anything, are the actual risk. Maintain a service register mapping each endpoint and agent to its gateway functions, table placements, retention, and limit classes, reviewed when services launch or retire. Exam stems sometimes describe one governed service beside an untracked shadow endpoint. The register habit surfaces shadow services during review instead of during the incident that exposes them.

### Comparison

| Gateway function | Question it answers | Design duty |
| --- | --- | --- |
| Usage tables | Which services and callers consumed tokens | Retain dimensions, restrict readers, review cadence |
| Inference tables | What payloads were sent and returned | Retention, masking, payload limits, reader permissions |
| Rate limiting | How volume is bounded per identity | Limits per class, burst handling, breach ownership |

Usage, payload, and limits are three functions. Each answers a different tracking question.

## Common pitfalls

- Answering payload incident questions from usage aggregates alone.
- Retaining inference payloads indefinitely with no masking or reader discipline.
- Setting one global rate limit instead of per identity class limits.
- Assuming gateway table names and payload behaviours without reading current docs.
- Enabling tracking features with no owner reviewing attribution or breaches.

## Exam focus

- Match each tracking question to usage tables, inference tables, or rate limiting.
- Govern payload retention, masking, and access when inference logging is on.
- Scope rate limits per service and identity with breach ownership.
- Verify current gateway form and table behaviours in workspace documentation.

## Summary

- AI Gateway functions track usage, payloads, and volume bounds per service.
- Usage tables attribute tokens to services, callers, and workloads.
- Inference tables preserve governed payloads for incident investigation.
- Rate limiting contains bursts and rogue jobs per identity class.
- Current gateway documentation decides exact tables and behaviours per workspace.
