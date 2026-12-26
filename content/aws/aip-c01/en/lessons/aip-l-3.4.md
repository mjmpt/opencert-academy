---
id: aip-l-3.4
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-3.4]
lang: en
title: "Responsible AI in practice: fairness checks, human review, and abuse detection"
summary: "Implementing bias and explainability analysis with SageMaker Clarify, human review loops with Amazon A2I, and abuse detection with automated and human review in Amazon Bedrock."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-configure-processing-jobs.html
    title: "Fairness, model explainability and bias detection with SageMaker Clarify"
    checked: 2026-12-06
    expect: ["Pre-training bias metrics", "shadow endpoint"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
    title: "Using Amazon Augmented AI for Human Review"
    checked: 2026-12-06
    expect: ["low-confidence predictions", "built-in human review workflows"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/abuse-detection.html
    title: "Amazon Bedrock abuse detection"
    checked: 2026-12-06
    expect: ["abuse detection mechanisms", "automated offline abuse detection"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/automated-review-human-review.html
    title: "Automated review and human review in Amazon Bedrock"
    checked: 2026-12-06
    expect: ["mode to aws_review", "Enterprise Frontier Safeguards"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regulated lending institution runs two AI systems on AWS: a custom credit-risk classifier trained and hosted in Amazon SageMaker AI, and an internal underwriting assistant built on Amazon Bedrock. Ahead of an annual compliance audit, the risk committee raises three issues. First, the team lacks documented pre-training and post-training fairness metrics, feature attributions, and production drift baselines for the lending classifier. Second, scanned mortgage applications with poor handwriting still flow straight to automated decisions even when extraction confidence is low. Third, legal counsel wants to know when Amazon Bedrock retains prompts and outputs for abuse detection, when AWS reviewers can inspect flagged transcripts, and how customer-managed review programs or Service Control Policies change that behavior. You must design a responsible AI architecture covering automated bias checks, human review loops, and Bedrock safety review controls.
:::

## What you need to know

### Fairness and explainability with SageMaker Clarify

Amazon SageMaker Clarify helps ML teams detect bias, explain predictions using feature attributions, monitor production models for bias drift and feature attribution drift, and generate governance reports for risk, compliance, and regulatory stakeholders. Note that Amazon SageMaker Clarify is no longer open to new customers; existing customers continue to use the service as normal while AWS maintains security and availability without adding new features.

A SageMaker Clarify processing job runs inside a specialized SageMaker Clarify container image that reads your input dataset and a JSON analysis configuration file from Amazon S3 and writes analysis outputs back to S3. Those outputs include a JSON file containing bias metrics and global feature attributions, a visual report, and separate files for local feature attributions. You can run Clarify processing jobs at multiple stages of the ML lifecycle:

- **Pre-training bias metrics.** Measure bias in raw training data and labels before training begins so you can modify or balance datasets (for example, using Synthetic Minority Over-sampling Technique in a pipeline) before building a model. Pre-training jobs require only the S3 dataset and the JSON analysis configuration file.
- **Post-training bias metrics.** Detect bias introduced by algorithm selection, hyperparameter choices, or patterns not visible in raw data. Because post-training analysis compares model predictions against input data and labels, the configuration must include a model name or endpoint name.
- **Shapley values.** Compute model-agnostic feature attributions showing how each input feature contributes to predictions after training.
- **Partial dependence plots (PDPs).** Show how the predicted target variable changes when you vary the value of a single feature while holding others fixed.

When a Clarify processing job needs predictions and you pass a model name rather than an existing endpoint, the Clarify container validates inputs, creates an ephemeral inference endpoint called a shadow endpoint, loads the dataset into a data frame, queries the shadow endpoint for predictions, computes bias metrics and feature attributions, and deletes the shadow endpoint automatically before writing final results to S3. In production, SageMaker Clarify integrates with Amazon SageMaker Model Monitor to watch deployed endpoints for bias drift and feature contribution drift away from the training baseline.

### Human review loops with Amazon A2I

Automated models still produce uncertain predictions on edge cases such as poor handwriting or noisy scans. Amazon Augmented AI (Amazon A2I) removes the operational burden of building custom human review pipelines, managing task queues, and coordinating large reviewer workforces. Like Clarify, Amazon SageMaker A2I is no longer open to new customers, though existing customers continue to use it normally.

Amazon A2I provides built-in human review workflows for common tasks such as content moderation and document text extraction, and it lets you define custom workflows for models hosted on SageMaker AI or external tools. You configure conditions that route low-confidence predictions or random audit samples to human reviewers, then capture their corrections for downstream verification or incremental retraining. Documented integration patterns include:

- **Amazon Textract.** Review key-value pairs on single-page scanned forms such as mortgage applications, or randomly sample documents for quality audits.
- **Amazon Rekognition.** Route images with low-confidence moderation scores for explicit adult or violent content, or audit random image samples.
- **Amazon Comprehend and Amazon Translate.** Verify sentiment, syntax, and entity detection outputs, or review low-confidence translations.
- **Amazon Transcribe.** Review audio and video transcriptions and feed human corrections into custom vocabularies to improve future transcription accuracy.
- **SageMaker AI endpoints and tabular models.** Send low-confidence real-time inferences from hosted endpoints or tabular pipelines to human reviewers and use the reviewed A2I output data in S3 for incremental model retraining.

### Amazon Bedrock abuse detection and data security

On the generative AI side, customers remain responsible for the data they and their end users send to Amazon Bedrock and the content generated from it. Amazon Bedrock operates under a zero operator access (ZOA) data security model, subject to model-specific abuse detection and universal child sexual abuse material (CSAM) detection.

Under model-specific abuse detection, retention and review depend on the third-party provider and model:

- **OpenAI models.** For all OpenAI models except GPT OSS Safeguard 120B, GPT OSS Safeguard 20B, `gpt-oss-120b`, and `gpt-oss-20b`, classifier-flagged traffic is retained for up to 30 days for automated offline abuse detection. Eligible accounts can request full zero data retention (ZDR) through their AWS account team. GPT-6 Cyber is an exception that requires 30-day data retention (or storing retained data in your own S3 bucket under the Private Safety Processing preview).
- **Anthropic Claude Fable 5, 5.1, and 5.2.** Amazon Bedrock retains all traffic for up to 30 days for automated offline abuse detection, and classifier-flagged traffic is subject to potential human review by AWS unless your account is enrolled in Anthropic Enterprise Frontier Safeguards (EFS) or Anthropic Enterprise Data Controls (EDC).

Crucially, retained inputs and outputs are stored and processed strictly by AWS and are never shared with third-party model providers. Separately, automated CSAM detection applies to every AWS account and every API request regardless of ZDR, EFS, EDC, or retention settings. When Bedrock detects apparent CSAM in image inputs or outputs, it can block the request with an HTTP 400 `ValidationException`, store and review the flagged payload solely to determine whether it is CSAM, and file a report with the National Center for Missing and Exploited Children (NCMEC) or another relevant authority. Keep your AWS account contact email current because AWS sends policy compliance inquiries there and can suspend model or service access if an account is non-responsive or violates terms.

### Automated review, human review, and customer-managed review

For models whose provider requires usage review as a condition of access, you must set your data retention mode to `aws_review` in each AWS Region where you invoke those models. Under `aws_review`, Bedrock retains all inputs and outputs for those models (not just flagged items) and runs automated review after requests finish, scanning across multiple requests for policy-violating usage patterns rather than reacting to a single isolated prompt. Inputs and outputs processed in the US or through a global Cross-Region Inference Profile (CRIS) are reviewed in the US, whereas traffic processed in the EU is reviewed in the EU. Models that do not require human review may still undergo automated review on retained data without any human inspection, and accounts approved for ZDR have no inputs or outputs retained for that model.

When automated review flags suspicious activity, it opens a case with a case ID, status, and outcome, grouping the flagged requests and their retained transcripts together. Who reviews that case depends on your account's program enrollment status (`enabled` versus `eligible` or `disabled`):

- **AWS human reviewers (default when not enrolled in EFS or EDC).** Reviewers only see the flagged transcripts inside the assigned case (never all retained traffic), alongside context such as whether the provider approved the account for a specialized use case. Access is scoped per case and recorded in an audit log. Providers receive only case metadata (case ID, case status, account ID, and review outcome), never raw prompts or outputs.
- **Customer self-review under EFS or EDC.** When enrolled in EFS, Bedrock writes cases and transcripts directly to your own S3 bucket encrypted with your AWS KMS key; you inspect the transcripts and submit a response before the review window closes. Under EDC, Bedrock keeps retained data in Amazon-managed storage and shares case metadata, copying open cases and active transcripts into your S3 bucket once you configure one. Unresolved cases past the review window can lead to model access suspension.
- **Private Safety Processing (PSP) for OpenAI models.** Enrolled accounts receive automated review only, with no human review by AWS or OpenAI.

If your organization prohibits any human review of prompts or outputs, attach an AWS Organizations Service Control Policy (SCP) that denies setting the data retention mode to `aws_review`. Any model that requires human review then becomes unavailable across governed accounts, while universal CSAM detection remains active.

## How it works in practice

In a production Bedrock gateway, you must handle HTTP 400 `ValidationException` responses returned when abuse or CSAM filters block a request, separate policy blocks from transient errors, and keep an audit trail of flagged incidents for compliance follow-up. The following Python example uses `boto3` to invoke `converse` on `bedrock-runtime`, inspects `ClientError` codes cleanly, and triggers an internal compliance log path if a request is rejected by validation or safety rules:

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def submit_underwriting_prompt(prompt_text, application_id):
    messages = [
        {
            "role": "user",
            "content": [{"text": prompt_text}],
        }
    ]
    try:
        response = bedrock_runtime.converse(
            modelId=MODEL_ID,
            messages=messages,
        )
        return {
            "status": "completed",
            "application_id": application_id,
            "reply": response["output"]["message"]["content"][0]["text"],
        }
    except ClientError as err:
        error_code = err.response["Error"]["Code"]
        error_message = err.response["Error"]["Message"]
        if error_code == "ValidationException":
            # Route blocked payloads for internal compliance triage without retrying
            return {
                "status": "blocked_validation",
                "application_id": application_id,
                "reason": error_message,
            }
        raise
```

Notice that `ValidationException` is never retried in a backoff loop: retrying a blocked payload wastes quota and repeats policy violations. For the credit-risk classifier, pair this gateway with a SageMaker Clarify processing step in your training pipeline (publishing pre-training and post-training JSON reports to S3) and, for existing A2I accounts, route low-confidence mortgage scans to an A2I human review workflow before finalizing lending decisions.

### Comparing AWS responsible AI review and analysis mechanisms

| Mechanism | Primary purpose | Who performs the review | Key operational requirement |
|---|---|---|---|
| SageMaker Clarify | Bias metrics, Shapley values, PDPs, drift checks | Automated container job with S3 reports | Requires model or endpoint for post-training; not open to new customers |
| Amazon A2I | Human review of low-confidence ML predictions | Private or vendor human reviewers | Supports built-in and custom workflows; not open to new customers |
| Bedrock AWS human review | Inspect automated abuse flags under `aws_review` | Scoped AWS reviewers with audit logging | Requires `aws_review` retention mode per Region; raw text not shared with provider |
| Bedrock EFS or EDC | Customer-owned review of Anthropic model flags | Customer security or compliance team | Customer inspects cases in own S3 bucket and responds before review window ends |
| Bedrock PSP | Automated safety review for OpenAI models | Automated review only (no human reviewer) | Retains data in customer S3 bucket; no AWS or OpenAI human inspection |

:::predict Evidence: mortgage scans with low extraction confidence currently proceed to automated decisions, and the audit also asks for fairness evidence from the classifier. What workflow change addresses both findings?
Route low-confidence extraction results to a human review workflow before a lending decision. Add Clarify analysis at the appropriate training stages and preserve its bias metrics and feature attribution reports in S3. Human review handles uncertain individual cases, while the analysis reports provide model-level evidence.
:::

:::warning Common pitfalls
- **Assuming zero data retention disables CSAM screening.** CSAM detection applies to every account and request regardless of ZDR, EFS, EDC, or SCP settings, and flagged payloads can still be blocked with HTTP 400 `ValidationException` and reviewed solely for CSAM determination.
- **Thinking third-party providers read retained Bedrock transcripts.** Even when `aws_review` retention or AWS human review is active, AWS stores and processes retained inputs and outputs internally and shares only case metadata (case ID, status, account ID, and outcome) with the model provider.
- **Letting EFS or EDC cases expire without a response.** Under self-review programs, failing to respond to an open case before its review window ends can trigger suspension of access to models requiring review.
- **Running Clarify post-training jobs without a model reference.** Pre-training bias jobs need only the S3 dataset and JSON configuration, whereas post-training bias, Shapley values, and PDPs require an endpoint name or a model name so Clarify can launch and clean up a shadow endpoint.
- **Ignoring AWS account email notifications.** Bedrock sends abuse and compliance inquiries to the email address on the AWS account; leaving an unmonitored mailbox can lead to service suspension.
:::

:::exam-lens Exam focus
- Know the difference between SageMaker Clarify pre-training bias metrics (data only), post-training bias metrics (model predictions plus data and labels), Shapley values, PDPs, and ephemeral shadow endpoints.
- Recognize Amazon A2I as the managed human-in-the-loop pattern for reviewing low-confidence predictions or random samples from Textract, Rekognition, Comprehend, Transcribe, Translate, and SageMaker endpoints.
- Understand Bedrock `aws_review` mode: automated review scans cross-request patterns on retained traffic, US and global CRIS traffic is reviewed in the US, EU traffic is reviewed in the EU, and an SCP denying `aws_review` blocks human review by disabling models that require it.
- Distinguish AWS human review (default when not enrolled) from customer-managed review (Anthropic EFS writing directly to customer S3 with KMS, EDC copying open cases once an S3 bucket is added) and OpenAI PSP (automated review only).
:::

## Summary

- SageMaker Clarify computes pre-training and post-training bias metrics, Shapley attributions, PDPs, and production drift baselines via S3-backed processing jobs and shadow endpoints.
- Amazon A2I streamlines human review workflows for low-confidence predictions and random audit samples across AWS AI services and custom SageMaker models.
- Amazon Bedrock applies a zero operator access model alongside model-specific offline abuse detection and universal CSAM detection that blocks offending requests with HTTP 400 `ValidationException`.
- Models requiring review use `aws_review` retention mode per Region; automated review opens cases reviewed either by AWS (with raw text withheld from providers) or by your own team under EFS or EDC.
- Organizations can prevent human review across accounts via an SCP denying `aws_review`, trading off access to models that mandate review.
