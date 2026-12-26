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

:::brief Scenario
A European insurer has eleven AI projects in flight, from a staff chatbot using a public GenAI app to a custom fraud model and a fine-tuned claims summarizer on Amazon Bedrock. The new chief compliance officer finds no central list of these systems, no common review process and no consistent evidence for auditors. The board asks her for an AI governance program within one quarter: which projects carry which risks, what each must prove, how often they are reviewed, and which AWS services will produce the evidence.
:::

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

### Worked governance review for a changing AI system

A governance inventory is a working control record, not a catalog of project names. Give every AI system a stable identifier, accountable owner, business purpose, model and provider, data classes, user population, deployment account and Region, and current scoping level. Record whether the system uses a public consumer tool, a third-party application, an existing model API, a fine-tuned model, or a model trained by the organization. The inventory should also show which systems affect customers, which use personal or regulated data, and which depend on human review. A project that changes scope must be reassessed instead of inheriting its old approval because the endpoint name stayed the same.

Match evidence sources to the questions they answer. AWS Config can record configuration and evaluate rules such as storage encryption and public access. Inspector reports software vulnerabilities for supported compute and image resources. CloudTrail records account API activity, including model and guardrail changes when those calls are logged. Artifact supplies AWS compliance reports and agreements for the auditor's review; it is not the record of the customer's own API activity. Trusted Advisor highlights selected best-practice concerns such as access and idle resources. Audit Manager can help collect evidence continuously and map it to a framework. These services do not replace an owner who decides whether a finding is relevant and closes it with proof.

Data governance follows the full data lifecycle. Identify which source records, prompts, outputs, embeddings, and logs are created, who may use them, where they reside, and when they must be archived or deleted. Define retention before collecting more data than the business needs. Review whether inference and storage locations meet contract and legal requirements. Restrict access to each class and preserve logs in a protected location. A retention rule should be testable: document the deletion process, verify that it reaches copies or derived data where applicable, and keep evidence that the procedure ran. Do not retain prompts indefinitely just because they might help a future model evaluation.

Review effort should follow risk and change. A high-impact system that affects customers or uses sensitive information needs an accountable owner, a scheduled review, and a review after material changes such as new data, model retraining, a new tool, or a new user group. Technical review can examine configurations, access, evaluations, vulnerability findings, and incident records. Business review checks whether the system still serves its approved purpose. Legal and ethical review considers fairness, privacy, licensing, and the notice or appeal provided to affected people. Training records show whether staff know the permitted uses and how to report a concern.

The Generative AI Security Scoping Matrix helps teams identify how much of a solution they own. A public chatbot may have a different responsibility profile from an application using a pre-trained model API. Fine-tuning adds control over training data and model customization; training a model from scratch adds still more responsibility. The scoping label should lead to a list of controls and evidence, not become a risk score by itself. Record which party controls each layer and where the customer must implement safeguards. For external applications, review provider terms and the data employees may share. For a custom system, include data protection, application security, evaluation, monitoring, and operational ownership in the review plan.

A governance committee should be able to follow a finding from discovery to closure. Attach the system identifier, requirement, observed evidence, owner, due date, decision, remediation, and verification result. A finding that remains open should show why it is accepted temporarily and when that exception expires. Aggregate status can help leadership prioritize, but a dashboard count is not remediation proof. Sample the underlying records and verify that evidence is current, tied to the correct account and system, and protected from unauthorized edits. This keeps the governance program useful between formal audits rather than turning it into a quarterly document exercise.

Review evidence should be operationally useful and proportionate. Define which signal triggers investigation, who can approve a temporary exception, and how the team confirms that a change worked. A critical Inspector finding may have different urgency from a low-severity package in a non-production image, but each still needs an owner and disposition. Config compliance can show a bucket remains private while a separate access review determines whether the permitted principals are appropriate. CloudTrail provides activity context, but staff must know how to correlate it with the system inventory and change ticket. Build a review pack from current evidence, sample important controls manually, and record unresolved assumptions. If a data class, provider, or user group changes, reopen the governance decision instead of waiting for the next calendar review.

:::predict A claims summarizer was approved as an application using a pre-trained model API. The team now fine-tunes it on customer claim records and retrains monthly, but the inventory still lists the prior scope and annual review. What should the compliance owner change before approving the next release?
Update the inventory and scoping assessment to reflect the fine-tuned model, customer data, and retraining process. Reassess access, data lifecycle, residency, retention, evaluations, and the owners responsible for training and deployment. Set a risk-based review cadence that includes each material retraining or change, and collect current evidence from the relevant AWS controls. Do not treat the previous application approval as covering the new data and customization.
:::

:::warning Common pitfalls
- **No inventory.** You cannot govern AI systems you do not know about, including staff use of public tools.
- **One review process for all.** Match effort to risk and scoping level.
- **Confusing Artifact with CloudTrail.** Artifact gives AWS's compliance reports; CloudTrail logs your own API activity.
- **Confusing Config with Inspector.** Config tracks resource configuration compliance; Inspector finds software vulnerabilities.
- **Logs without retention rules.** Keep what policy and law require, protect it, and delete it on schedule.
:::

:::exam-lens Exam focus
- Match AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail and AWS Trusted Advisor to governance needs.
- Describe data governance strategies: lifecycle, logging, residency, monitoring, observation and retention.
- Describe governance processes: policies, review cadence, review strategies, frameworks, transparency standards and training.
- Use the Generative AI Security Scoping Matrix to place a solution and its responsibilities.
:::

## Summary

- Config proves configuration compliance, Inspector finds vulnerabilities, Artifact supplies AWS reports, CloudTrail records activity, Trusted Advisor checks best practices.
- Data governance covers lifecycle, logging, residency, monitoring and retention.
- A governance program needs an inventory, policies, risk-based review cadence and trained staff.
- The Scoping Matrix ranges from consumer apps to self-trained models; owning more means more responsibility.
- Evidence from AWS services makes reviews and audits repeatable.
