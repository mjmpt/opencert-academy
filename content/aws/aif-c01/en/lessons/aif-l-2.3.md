---
id: aif-l-2.3
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-2.3]
lang: en
title: "AWS services and infrastructure for building GenAI applications, and their cost tradeoffs"
summary: "Which AWS service fits which GenAI need (Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick, Kiro), why managed services help, and how on-demand, batch, provisioned throughput, Regions and custom models change cost."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock?"
    checked: 2026-11-24
    expect: ["amazon bedrock"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
    title: "SageMaker JumpStart (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["jumpstart"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
    title: "What is Amazon Bedrock AgentCore?"
    checked: 2026-11-24
    expect: ["agentcore"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
    title: "Provisioned Throughput (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["provisioned throughput"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
    title: "Batch inference (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["batch inference"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
    title: "Cross-Region inference (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["cross-region inference"]
  - url: https://aws.amazon.com/bedrock/pricing/
    title: "Amazon Bedrock pricing"
    checked: 2026-11-24
    expect: ["input tokens", "provisioned throughput"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS)"
    checked: 2026-11-24
    expect: ["shared responsibility"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mid-size insurer has four GenAI ideas approved and a small platform team. Claims wants a document summarizer. The data science team wants to experiment with an open-weights model it can inspect. IT wants an internal agent that files service desk tickets. The business analysts want to ask questions of their data in plain language. The platform lead must recommend which AWS services to use, and the finance partner wants a cost model before anything goes live: "What do we pay, when, and what happens to the bill if usage doubles?"
:::

## What you need to know

### The main AWS options for GenAI

| Service | What it is | Best for |
|---|---|---|
| Amazon Bedrock | Fully managed service to use foundation models from AWS and other providers through one API, with Knowledge Bases, Guardrails, evaluations and model customization | Most GenAI apps: call an FM without managing infrastructure |
| Amazon SageMaker AI | Platform to build, train, fine-tune and host models on instances you choose | Full control of models, training and hosting |
| SageMaker JumpStart | Hub inside SageMaker AI with pre-trained and open models you can deploy and fine-tune in your account | Experimenting with open models on your own endpoints |
| Amazon Bedrock AgentCore | Platform services to deploy and operate agents at scale (Runtime, Memory, Gateway, Identity, Policy, Observability) | Production agents with any framework or model |
| Strands Agents | Open-source SDK from AWS for building agents in code | Writing agent logic that runs on AgentCore or elsewhere |
| Amazon Quick | AI workspace for business users: research, automated flows, dashboards, assistants | Business users working with company data and AI without coding |
| Kiro | AWS AI development tool for writing and changing code with agents | Developers building the applications |

### Advantages of AWS GenAI services

- **Accessibility and lower barrier to entry**: call a model through an API; no GPU cluster to build.
- **Efficiency and speed to market**: managed features (retrieval, guardrails, evaluation) replace months of custom work.
- **Cost-effectiveness**: pay per use on demand; no idle hardware for prototypes.
- **Ability to meet business objectives**: choice of many models lets you match quality and price to each use case.

### Benefits of AWS infrastructure

- **Security**: IAM access control, encryption with AWS KMS, private connectivity with AWS PrivateLink, logging with AWS CloudTrail.
- **Compliance**: AWS services are covered by many compliance programs; reports are available in AWS Artifact.
- **Shared responsibility**: AWS secures the infrastructure; you secure your data, access, prompts and application.
- **Safety**: tools such as Amazon Bedrock Guardrails help filter harmful content.
- **Data handling**: Amazon Bedrock documents that model providers do not have access to customer prompts and completions in the Bedrock model deployment accounts.

### Cost tradeoffs

| Option | How you pay | Tradeoff |
|---|---|---|
| On-demand | Per input and output token | No commitment, pay only for use; subject to quotas and shared capacity |
| Batch inference | Per token at a lower price than on-demand | Results come later; good for large offline jobs |
| Provisioned Throughput | Per hour per model unit, with optional 1-month or 6-month commitment | Guaranteed capacity for steady high volume; you pay even when idle; required for some custom models |
| Service tiers | Priority costs more than standard; flex costs less | Trade price against latency priority |
| Cross-Region inference | Routes requests across Regions in a geography | Better availability and throughput; check data residency rules |
| Custom models | Training cost per token processed, plus monthly model storage, plus inference | Better task performance; extra cost and upkeep |
| Self-hosting on SageMaker AI | Per instance hour | Full control; you pay for capacity whether used or not |

Other factors on the exam list: **responsiveness** (faster models and priority capacity cost more), **availability and redundancy** (multi-Region designs cost more), **performance** (larger models cost more per token), and **regional coverage** (not every model is in every Region).

## How it works in practice

The platform lead writes the recommendation and a cost model.

```text
GenAI platform recommendation (PLAT-58)

1. Claims document summarizer
   Service: Amazon Bedrock, on-demand, mid-size text model
   Nightly backlog of old claims: Bedrock batch inference (lower price)
2. Open-weights experiments
   Service: SageMaker JumpStart, deploy to a SageMaker AI endpoint in the data science account
   Cost control: auto-stop dev endpoints at 19:00
3. Service desk agent
   Service: Strands Agents code on AgentCore Runtime, ticket API via AgentCore Gateway
4. Analyst questions on data
   Service: Amazon Quick for business users

Cost model for item 1 (monthly)
  New claims: 40,000 x (3,000 input + 400 output tokens)
  Input:  120 M tokens    Output: 16 M tokens   -> on-demand price list x volume
  Backlog: 200,000 claims once -> batch inference at the discounted batch price
  If usage doubles: on-demand cost doubles linearly
  Review point: if steady volume passes the break-even with Provisioned Throughput,
                compare 1-month commitment price per model unit with on-demand spend
```

### Reading the break-even

On-demand cost grows in a straight line with tokens. Provisioned Throughput is a flat hourly charge per model unit. At low or spiky volume, on-demand is cheaper because you pay nothing when idle. At high, steady volume, the flat charge can be lower than the token bill, and it also guarantees capacity. The platform lead sets a monthly review: when on-demand spend for the summarizer passes the cost of the needed model units, the team runs a test and decides.

### Region choice

The insurer must keep claim data in the EU. The team picks an EU Region where the chosen model is available and, if it uses cross-Region inference, an EU geographic profile so requests stay within EU Regions.

### Worked example: route each workload and compare its bill

The insurer should start the claims summarizer with Amazon Bedrock on-demand if claim volume is uncertain. This avoids paying for provisioned capacity while the team is still measuring request size and output quality. If old claims can wait for a scheduled job, batch inference is a candidate for that backlog. Compare both options using the same number of documents, token totals and acceptance checks. A lower batch price is useful only if the delivery window meets claims operations' needs.

The data science group has a different requirement: it wants to inspect and experiment with an open model. SageMaker JumpStart provides a path to deploy a selected model on a SageMaker AI endpoint. The team should include endpoint hours in the estimate, since an endpoint can incur charges while idle. An automatic stop for development endpoints reduces unused runtime, while production availability needs a separate design and cost review.

For the service desk agent, Strands Agents can define the agent logic and AgentCore can run and operate it. Gateway can expose the ticket API as a tool. The platform team still owns the permissions, identity checks and action policy around ticket creation. For analysts who need a business-facing workspace, Amazon Quick is a better fit than building a custom agent solely to provide natural-language access.

The monthly review should track actual input and output tokens, batch volume, endpoint hours and response time. If interactive usage becomes steady, compare the measured on-demand spend with the needed Provisioned Throughput commitment. Check model availability and the insurer's EU data requirement before selecting a Region or cross-Region inference profile. The recommendation follows workload timing, control needs and measured use, rather than choosing one service for every team.

:::predict The claims team can wait until overnight for a backlog, but its new claims need an interactive response and monthly volume is still uncertain. Which inference options fit these two workloads?
Use on-demand for new claims and evaluate batch inference for the backlog, since delayed results are acceptable there. Measure both with real token volumes and the backlog deadline. Do not commit to Provisioned Throughput until interactive demand is steady enough to justify paying for capacity by the hour.
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "Match workload timing to service cost",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "The insurer has interactive new claims and a large backlog that can finish overnight. The monthly volume is not yet predictable. How should the platform lead begin the cost comparison?",
      "choices": [
        {
          "label": "Start interactive requests on demand and compare batch inference for the overnight backlog.",
          "verdict": "best",
          "outcome": "Each workload is matched to its response window while usage is measured.",
          "explain": "On-demand avoids a capacity commitment, and batch suits work that can wait.",
          "next": "endpoint-hours"
        },
        {
          "label": "Buy Provisioned Throughput for both workloads before measuring demand.",
          "verdict": "avoid",
          "outcome": "The insurer may pay for capacity that the uncertain workload does not use.",
          "explain": "A fixed hourly commitment is difficult to justify before volume is steady."
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "Data scientists deploy an open model to a SageMaker AI endpoint for daytime experiments. The endpoint remains running overnight with no requests. What belongs in the cost recommendation?",
      "choices": [
        {
          "label": "Include endpoint hours and set an approved stop schedule for development use.",
          "verdict": "best",
          "outcome": "The estimate reflects capacity time and removes avoidable idle runtime.",
          "explain": "Endpoint hours are part of the cost even when no experiment is running."
        },
        {
          "label": "Count only tokens generated while a scientist is using the model.",
          "verdict": "avoid",
          "outcome": "The estimate misses charges for idle endpoint time.",
          "explain": "Self-hosted endpoint capacity can bill by instance hour even without traffic."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Buying Provisioned Throughput for a pilot.** Commitments suit steady, proven volume; start on demand.
- **Using real-time calls for big backlogs.** Batch inference is cheaper when results can wait.
- **Leaving SageMaker AI endpoints running.** Self-hosted endpoints bill per hour even with no traffic.
- **Assuming every model is in every Region.** Check model availability and data residency before you design.
- **Forgetting the customer's share of security.** AWS secures the cloud; you secure your data, access and application.
:::

:::exam-lens Exam focus
- Match a need to Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick or Kiro.
- Explain the advantages of managed GenAI services: lower barrier, speed, efficiency, cost.
- Describe the security, compliance and shared responsibility benefits of AWS infrastructure.
- Compare on-demand, batch, Provisioned Throughput and custom model costs, and the effect of latency, availability and Region.
:::

## Summary

- Bedrock is the managed path to many FMs; SageMaker AI and JumpStart give full control of open models.
- AgentCore operates agents; Strands Agents builds them; Amazon Quick serves business users; Kiro serves developers.
- On-demand bills per token, batch is cheaper for offline work, Provisioned Throughput buys fixed capacity per hour.
- Custom models add training and storage cost; self-hosted endpoints bill while idle.
- Region, availability and latency choices all change the bill.
