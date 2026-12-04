---
id: aif-l-5.2
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-5.2]
lang: en
title: "Governance and compliance for AI: AWS services, data governance and governance processes"
summary: "The AWS services that help with governance and compliance (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS Trusted Advisor), data governance strategies for AI, and how to run governance reviews with frameworks such as the Generative AI Security Scoping Matrix."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-11-24
    expect: ["aws config"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-11-24
    expect: ["inspector", "vulnerability"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-11-24
    expect: ["artifact", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-11-24
    expect: ["cloudtrail"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor"
    checked: 2026-11-24
    expect: ["trusted advisor"]
  - url: https://aws.amazon.com/ai/generative-ai/security/scoping-matrix/
    title: "Generative AI Security Scoping Matrix (AWS)"
    checked: 2026-11-24
    expect: ["scoping matrix"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
    title: "AIF-C01 exam guide, Domain 5 (AWS)"
    checked: 2026-11-24
    expect: ["generative ai security scoping matrix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A European insurer has eleven AI projects in flight, from a staff chatbot using a public GenAI app to a custom fraud model and a fine-tuned claims summarizer on Amazon Bedrock. The new chief compliance officer finds no central list of these systems, no common review process and no consistent evidence for auditors. The board asks her for an AI governance program within one quarter: which projects carry which risks, what each must prove, how often they are reviewed, and which AWS services will produce the evidence.

## What you need to know

### AWS services for governance and compliance

| Service | What it does | AI governance use |
|---|---|---|
| AWS Config | Records resource configurations and changes, evaluates them against rules | Prove that buckets with training data stay encrypted and private; detect drift from approved settings |
| Amazon Inspector | Automated vulnerability management for EC2, container images and Lambda functions | Find vulnerable packages in the containers and functions that run AI apps |
| AWS Artifact | Self-service portal for AWS compliance reports and agreements | Download AWS audit reports (such as SOC and ISO reports) for your auditors |
| AWS CloudTrail | Records API activity in your accounts | Who invoked which model, changed a guardrail, or started a training job |
| AWS Trusted Advisor | Checks your accounts against best practices for security, cost, performance and fault tolerance | Flag open access, missing MFA, idle resources |

AWS Audit Manager can also collect evidence continuously and map it to compliance frameworks.

### Data governance strategies

- **Data lifecycle**: define how data is created, used, archived and deleted, including training data, prompts, outputs and embeddings.
- **Logging**: record access and model interactions (CloudTrail, model invocation logging) with protected storage.
- **Residency**: keep data in the Regions the law or contract requires; check where inference may be routed.
- **Monitoring**: watch configurations, access and model behavior continuously.
- **Observation**: review usage patterns, outputs and incidents to spot new risks.
- **Retention**: keep data and logs only as long as needed and as required, then delete them.

### Governance processes

- **Policies**: written rules on acceptable AI use, approved models and providers, data classes allowed, human oversight requirements.
- **Review cadence**: how often each system is reviewed, based on risk, for example quarterly for high risk, yearly for low risk, and on every major change.
- **Review strategies**: technical review (security, evaluation results), business review (still meeting objectives), legal and ethical review (fairness, IP, privacy).
- **Governance frameworks**: structured ways to classify and assess AI systems. The exam names the **Generative AI Security Scoping Matrix** from AWS.
- **Transparency standards**: model cards, user notices that AI is in use, published policies.
- **Team training requirements**: staff who build or use AI must be trained on the policies, risks and their responsibilities.

### The Generative AI Security Scoping Matrix

The matrix classifies GenAI use by how much of the solution you own, from using someone else's app to building your own model. The more you own, the more security and governance work you carry.

| Scope | Description | Example |
|---|---|---|
| 1 Consumer app | Use a public GenAI service | Staff use a public chatbot |
| 2 Enterprise app | Use a third-party business app with GenAI features | SaaS tool with built-in AI |
| 3 Pre-trained models | Build your app on an existing FM through an API | App calling an FM in Amazon Bedrock |
| 4 Fine-tuned models | Customize an FM with your data | Fine-tuned claims summarizer |
| 5 Self-trained models | Train your own model from scratch | Model trained on your own data only |

For scopes 1 and 2, governance focuses on usage policy, data you share and vendor terms. For scopes 3 to 5, you also own application security, data protection, model customization, evaluation and more of the operations.

## How it works in practice

The compliance officer builds the AI governance program.

```text
AI governance program (board paper GOV-2026-04)

1. Inventory (all 11 systems) with scoping matrix level, owner, data classes, risk tier
   ID   System                    Scope  Risk   Review cadence
   A01  Staff public chatbot      1      Med    6 months + usage policy
   A04  CRM with AI email drafts  2      Med    6 months + vendor review
   A06  Claims Q&A on Bedrock     3      High   Quarterly
   A07  Fine-tuned summarizer     4      High   Quarterly + on retrain
   A09  Fraud model (SageMaker)   5      High   Quarterly + on retrain

2. Policies: acceptable use, approved models list, no customer data in scope 1 tools,
   human review for decisions affecting customers

3. Evidence (per AWS account)
   AWS Config rules: S3 encryption, no public buckets, CloudTrail enabled
   CloudTrail organization trail -> central log archive account
   Bedrock model invocation logging for A06, A07 (encrypted, 1-year retention)
   Inspector on all AI app containers and Lambda functions
   Trusted Advisor security checks reviewed monthly
   AWS Artifact reports supplied to external auditors

4. Data governance: EU Regions only; retention: prompts 1 year, training data per
   contract; deletion procedure tested twice a year

5. Training: all AI project staff complete the AI policy course yearly
```

### A quarterly review for A07

The review pack contains: the model card and the latest evaluation results, Config compliance for the training data bucket, CloudTrail records of who changed the custom model or guardrail, Inspector findings for the app containers (none critical open), a sample of outputs reviewed by claims experts, and incidents since the last review. The committee approves, approves with actions, or suspends.

## Common pitfalls

- **No inventory.** You cannot govern AI systems you do not know about, including staff use of public tools.
- **One review process for all.** Match effort to risk and scoping level.
- **Confusing Artifact with CloudTrail.** Artifact gives AWS's compliance reports; CloudTrail logs your own API activity.
- **Confusing Config with Inspector.** Config tracks resource configuration compliance; Inspector finds software vulnerabilities.
- **Logs without retention rules.** Keep what policy and law require, protect it, and delete it on schedule.

## Exam focus

- Match AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail and AWS Trusted Advisor to governance needs.
- Describe data governance strategies: lifecycle, logging, residency, monitoring, observation and retention.
- Describe governance processes: policies, review cadence, review strategies, frameworks, transparency standards and training.
- Use the Generative AI Security Scoping Matrix to place a solution and its responsibilities.

## Summary

- Config proves configuration compliance, Inspector finds vulnerabilities, Artifact supplies AWS reports, CloudTrail records activity, Trusted Advisor checks best practices.
- Data governance covers lifecycle, logging, residency, monitoring and retention.
- A governance program needs an inventory, policies, risk-based review cadence and trained staff.
- The Scoping Matrix ranges from consumer apps to self-trained models; owning more means more responsibility.
- Evidence from AWS services makes reviews and audits repeatable.
