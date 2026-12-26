---
id: aip-l-1.1b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.1]
lang: en
title: "Proofs of concept and standardized reviews with AWS Well-Architected lenses"
summary: "Validating generative AI feasibility with Amazon Bedrock playgrounds and API quickstarts, and standardizing architecture reviews in AWS Well-Architected Tool."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
    title: "Generate responses in the console using playgrounds"
    checked: 2026-12-06
    expect: ["experiment with foundation models", "provisioned throughput"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
    title: "Get started with the API"
    checked: 2026-12-06
    expect: ["AmazonBedrockFullAccess", "temporary credentials"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
    title: "Generative AI Lens: AWS Well-Architected Framework"
    checked: 2026-12-06
    expect: ["AWS Well-Architected Tool", "continuous improvement"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/userguide/lenses.html
    title: "Using lenses in AWS WA Tool"
    checked: 2026-12-06
    expect: ["Lens Catalog", "maximum of 20 lenses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail engineering team needs a two-week proof of concept (PoC) to test whether an Amazon Bedrock model can draft accurate customer service replies and classify returns. Developers want fast browser testing first, followed by Python scripts from local workstations and Amazon SageMaker AI notebooks. Meanwhile, the cloud architecture board requires a repeatable review process before any PoC moves to production so teams do not invent inconsistent security or cost checklists.
:::

## What you need to know

### Rapid experimentation in console playgrounds

The Amazon Bedrock console includes playgrounds where builders can experiment with foundation models interactively without writing code. Playgrounds let you adjust prompts, model configurations, and inference parameters side by side to see how different models behave on representative test inputs.

Know one documented constraint before building a PoC plan around the console: custom models, such as fine-tuned image generation models, are not supported in console playgrounds. Once your PoC uses a custom model with provisioned throughput, you must invoke it programmatically through the API.

### Moving to the API for PoC validation

To validate integration in code, AWS provides the AWS CLI, AWS SDKs, and Amazon SageMaker AI notebooks. AWS SDKs automatically handle three heavy-lifting tasks: cryptographically signing service requests, retrying failed requests, and handling error responses.

Authentication choices for a PoC depend on your security posture:

- **30-day Amazon Bedrock API key.** Suitable for quick initial API tests to make your first call rapidly.
- **IAM roles and IAM Identity Center.** Recommended for stronger security. Both IAM roles and workforce identities managed in AWS IAM Identity Center use temporary credentials to sign programmatic requests to the AWS CLI, AWS SDKs, and AWS APIs.
- **IAM user access keys (fallback only).** If a PoC environment requires IAM user access keys, treat them as long-term credentials and restrict risk. IAM recommends limiting access keys to 12 hours, and AWS recommends attaching an inline deny policy using `DateGreaterThan` on `aws:CurrentTime` so keys expire automatically. Never use root credentials, never store literal keys inside application files, and remember that shared AWS credentials files store keys in plaintext.

To authorize an IAM user or role for Amazon Bedrock API calls, attach the `AmazonBedrockFullAccess` AWS managed policy during early experimentation. If the principal must also subscribe to third-party models, attach an inline policy granting `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, and `aws-marketplace:Unsubscribe`. Once the PoC ends, replace `AmazonBedrockFullAccess` with least-privilege permissions and delete temporary IAM users.

### Standardizing reviews with AWS WA Tool lenses

After a PoC proves technical feasibility, teams need consistent governance before production deployment. In AWS Well-Architected Tool (AWS WA Tool), lenses let you measure architectures against documented best practices and produce improvement plans. Every defined workload automatically receives the AWS Well-Architected Framework Lens.

AWS WA Tool supports two lens categories:

- **Lens Catalog lenses.** Official lenses created and maintained by AWS, available immediately without installation.
- **Custom lenses.** User-defined lenses with custom pillars, questions, best practices, and improvement plans that can be shared across AWS accounts.

You can add five lenses at a time to a workload, up to a maximum of 20 lenses applied to one workload. If you remove a lens from a workload, AWS WA Tool retains the associated data and restores it if you add the lens back later.

### Applying the Generative AI Lens across the lifecycle

Because the Generative AI Lens is delivered as a custom lens, you download it from the public AWS Well-Architected custom lens GitHub repository and import it into AWS WA Tool. Once imported, architects use it to review workloads across all six lifecycle stages: scoping, model selection, customization, development, deployment, and continuous improvement.

During PoC sign-off and production readiness reviews, the lens helps teams establish repeatable success criteria around documented operational and performance goals: achieving consistent model output quality, maintaining acceptable performance levels, balancing cost and performance of inference, protecting endpoints, and validating responsible AI controls. Teams can also create custom organizational lenses tailored to internal compliance standards and share them across accounts for uniform PoC-to-production gates.

| Approach | Best stage | Credential model | Key limitation or constraint |
|---|---|---|---|
| Console playgrounds | Initial prompt and model exploration | Console session | Custom models not supported |
| API key quickstart | First programmatic call | 30-day API key | For quick starts, not strict enterprise governance |
| AWS SDK or CLI with IAM | Application PoC and automation | IAM role or Identity Center temporary credentials | Avoid plaintext keys or unexpiring user keys |
| WA Tool Generative AI Lens | Architecture and readiness review | AWS WA Tool workload governance | Must be imported as a custom lens from GitHub |

## How it works in practice

The retail team starts in the console playground using base models to verify prompt quality on sample customer emails. Once prompts stabilize, developers run automated evaluations from a SageMaker AI notebook using `boto3` and temporary credentials from IAM Identity Center.

When an isolated test pipeline temporarily requires an IAM user access key, the security engineer attaches an inline expiration policy so the key cannot be used past the two-week PoC window, plus an inline policy for model subscriptions alongside `AmazonBedrockFullAccess`:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "TimeBoundAccess",
      "Effect": "Deny",
      "Action": "*",
      "Resource": "*",
      "Condition": {
        "DateGreaterThan": {
          "aws:CurrentTime": "2026-12-20T00:00:00Z"
        }
      }
    },
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

Wait to note one critical IAM detail: an explicit `Deny` with `DateGreaterThan` blocks all actions once the timestamp passes, while `AmazonBedrockFullAccess` and `MarketplaceBedrock` allow Bedrock usage and model subscriptions during the test window. Before production promotion, the architect imports the Generative AI Lens into AWS WA Tool, adds it to the workload (staying within the 20-lens limit), and records findings and an improvement plan covering Security, Reliability, Cost optimization, and Operational excellence.

:::predict The playground trial answers 18 of 20 reviewed policy prompts correctly, but used pasted excerpts and one operator account. Is that enough to approve production?
No. The result supports a limited quality comparison, not production readiness. Test retrieval against the maintained manual source and review application credentials, permissions, operational behavior, and the remaining failures before approval.
:::

A useful proof of concept records the exact question, model identifier, inference settings, input version, and review result for each trial. Keep the comparison set small enough for reviewers to inspect, but include routine requests and known difficult cases. A playground result can reveal whether a model follows the requested format or misses a required field. It does not by itself establish production behavior under concurrent load, a service level, or safe access to business systems. Move from console exploration to an API quickstart only after the team can state what evidence supports the next decision.

For the Well-Architected review, assign an owner and evidence source to each finding. A finding about response quality may point to a reviewed evaluation set. A finding about credentials should point to the application intended access method and least necessary permissions. A finding about capacity should name expected traffic and the measurement behind it. This makes the review repeatable when a model, prompt, or data source changes. Keep the prototype data appropriate for the environment and document what must be replaced before a production deployment.

```oca-lab
{
  "id": "aip11b-branch-01",
  "type": "branch",
  "title": "Review the operational decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A prototype answers policy questions from pasted manual text. What evidence should you gather before calling it production-ready?",
      "choices": [
        {"label": "Test reviewed questions against the maintained source and inspect access and operational requirements.", "verdict": "best", "outcome": "The review checks grounding and production responsibilities.", "explain": "A playground success does not establish source freshness or deployment readiness.", "next": "second"},
        {"label": "Approve it because the demo looked convincing.", "verdict": "avoid", "outcome": "Important production evidence remains untested.", "explain": "A small demonstration is not a complete architecture review."}
      ]
    },
    "second": {
      "prompt": "The evaluation is acceptable, but one failure concerns a required response field. What is the next step?",
      "choices": [
        {"label": "Record the failure, correct or reject the candidate, then rerun the reviewed case set.", "verdict": "best", "outcome": "The decision is tied to a specific acceptance condition.", "explain": "A required field is part of the response contract."},
        {"label": "Ignore the single case and approve immediately.", "verdict": "avoid", "outcome": "A known contract failure reaches production.", "explain": "Averages do not remove a required condition."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Trying to test custom models in console playgrounds.** Console playgrounds do not support custom models; invoke custom models with provisioned throughput via the API.
- **Committing credentials into PoC repositories.** Never place literal access keys or credential files inside your project directory, and never use root user credentials for development.
- **Leaving `AmazonBedrockFullAccess` and long-term IAM keys in place.** Replace `AmazonBedrockFullAccess` with scoped policies, expire temporary IAM user keys using `aws:CurrentTime`, and delete the test IAM user when finished.
- **Skipping model marketplace permissions for third-party models.** Principals subscribing to provider models need `aws-marketplace:ViewSubscriptions`, `aws-marketplace:Subscribe`, and `aws-marketplace:Unsubscribe`.
- **Treating WA Tool reviews as one-time events.** The Generative AI Lens includes continuous improvement; re-evaluate workloads as models, prompts, and customization needs evolve.
:::

:::exam-lens Exam focus
- Know that console playgrounds let you test prompts and inference parameters interactively, but custom models require programmatic API calls with provisioned throughput.
- Prefer temporary credentials (IAM roles or IAM Identity Center) over long-term IAM user access keys; if access keys are required, enforce expiration with `DateGreaterThan` on `aws:CurrentTime`.
- Know AWS WA Tool lens mechanics: the Well-Architected Framework Lens is applied automatically, Lens Catalog lenses are AWS-maintained, Custom lenses are user-defined and shareable across accounts, and you can add 5 at a time up to 20 per workload.
- Remember that the Generative AI Lens is imported into AWS WA Tool from the public AWS Well-Architected custom lens GitHub repository.
:::

## Summary

- Start PoC exploration in Amazon Bedrock console playgrounds for fast prompt and parameter iteration, switching to SDKs or notebooks for automated tests and custom models.
- Use AWS SDKs for automatic cryptographic request signing, retries, and error handling.
- Secure programmatic PoC access with temporary credentials from IAM roles or IAM Identity Center, or apply `aws:CurrentTime` expiration policies if short-lived IAM user keys are unavoidable.
- Import the Generative AI Lens as a custom lens in AWS Well-Architected Tool to run consistent, repeatable architecture reviews across teams and accounts.
