---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: en
title: "AI and machine learning services on AWS"
summary: "Ready-made AI services for documents, text, images, speech and chat, Amazon SageMaker AI for building your own models, and Amazon Bedrock and Amazon Q for generative AI."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Insurance Claims AI Automation Strategy
An insurer processes 5,000 scanned PDF claim forms daily by hand, wants after-hours phone claim reporting, needs customer complaints triaged by emotional sentiment, wants claim-file summaries for adjusters, and has two data scientists tasked with building a proprietary fraud-detection model. Picking the right layer across **ready-made AWS AI APIs**, **Generative AI (Bedrock / Q)**, and **Amazon SageMaker AI** prevents building custom ML infrastructure when a turnkey API already solves the job.
:::

## Three tiers of AI and Machine Learning on AWS

| AI Tier | Who uses it | Infrastructure & ML skill needed | AWS Services |
|---|---|---|---|
| **1. Ready-made AI Services** | Application developers calling a managed API | **Zero ML expertise**; pay per API call | **Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, Kendra** |
| **2. Generative AI Services** | Developers, IT admins, and business users | Prompting, RAG, API integration (no GPU cluster management) | **Amazon Bedrock** (foundation models API), **Amazon Q** (Developer & Business AI assistant) |
| **3. Custom ML Platform** | Data scientists & ML engineers | Build, train, tune, and deploy custom models on your own datasets | **Amazon SageMaker AI** |

## Rapid-fire CLF-C02 AI service matcher

| Business requirement | Exact AWS Service | One-line differentiator |
|---|---|---|
| Extract printed/handwritten text, **forms, and tables** from scanned PDFs | **Amazon Textract** | Goes beyond basic OCR to return structured key-value form fields |
| Analyze **sentiment**, key phrases, entities, or language inside text | **Amazon Comprehend** | Natural Language Processing (NLP) for meaning & angry-email triage |
| Analyze **images and video** (objects, scenes, faces, unsafe content) | **Amazon Rekognition** | Computer vision verification (e.g., verify vehicle damage photos) |
| Build **conversational chatbots** (voice and text) | **Amazon Lex** | Same conversational engine behind Alexa; integrates with Amazon Connect |
| Convert **text into lifelike speech** | **Amazon Polly** | Reads claim status aloud over phone lines |
| Convert **recorded speech into text** | **Amazon Transcribe** | Turns call-center audio into searchable transcripts |
| Translate text across languages | **Amazon Translate** | Fast neural machine translation |
| Natural-language **enterprise document search** | **Amazon Kendra** | Intelligent search over internal policy repositories |
| Build generative AI apps using **foundation models** via one API | **Amazon Bedrock** | Serverless access to Amazon and third-party foundation models, RAG knowledge bases, and agents |
| Ready-made **generative AI assistant** for code or company knowledge | **Amazon Q** | **Q Developer** (code/AWS troubleshooting) and **Q Business** (access-controlled enterprise Q&A) |
| Build, train, tune, and deploy **custom ML models** | **Amazon SageMaker AI** | Managed notebooks, training jobs, tuning, and inference endpoints (e.g., custom fraud scoring) |

## Automating claims intake with responsible AI oversight

```bash
# Extract forms and tables from one synthetic, single-page claim in the training bucket.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

Confirm the output reports one page and contains the relevant Textract block types for the expected form fields and tables. This command requests billable analysis when run against AWS. Use a permitted training account and a synthetic single-page document in a bucket in the same Region. Multi-page processing uses the asynchronous workflow. Route missing or low-confidence fields to a clerk and keep the extracted values as draft data for the claims process. For the custom **SageMaker AI** fraud model, human adjusters review flags before making a claim decision. Compare model errors across representative groups as part of the approval review.

:::predict Predict before checking: a customer-service architect needs to (1) convert recorded phone calls into text transcripts, (2) detect which customer emails express anger, and (3) build a generative AI assistant that summarizes long claim files using foundation models without managing GPUs. Name all three exact AWS services.
**1. Amazon Transcribe** (speech to text), **2. Amazon Comprehend** (sentiment / NLP analysis), and **3. Amazon Bedrock** (serverless foundation models API for summarization and generative AI apps).
:::

:::warning Common AI/ML exam mix-ups
- **Choosing SageMaker AI when a turnkey AI API already exists**: never train a custom OCR or translation model when **Textract** or **Translate** works out of the box.
- **Confusing Lex, Polly, and Transcribe**: **Lex** = conversational chatbot; **Polly** = text-to-speech (speaks); **Transcribe** = speech-to-text (listens).
- **Confusing Textract with Comprehend**: **Textract** extracts text/forms/tables from documents; **Comprehend** extracts *meaning and sentiment* from text.
- **Assuming Bedrock trains foundation models from scratch**: Bedrock exposes pre-trained **foundation models** via API that you can customize or ground with company data.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 AI/ML) checkpoints
- Match all ready-made APIs instantaneously: **Textract** (documents/forms), **Comprehend** (NLP/sentiment), **Rekognition** (image/video), **Lex** (chatbots), **Polly** (text-to-speech), **Transcribe** (speech-to-text), **Translate** (translation), **Kendra** (intelligent enterprise search).
- Distinguish **Amazon Bedrock** (serverless API to **foundation models**), **Amazon Q** (Developer & Business AI assistant), and **Amazon SageMaker AI** (build/train/deploy custom ML models).
:::


## Review an AI request before choosing a service

The claims team submits a change request for an assistant that summarizes policy documents and suggests which parts of a claim file need human review. The requested product needs an existing foundation model, retrieval from approved company documents, and a way to control the response. It does not need the company to invent a new model architecture. Amazon Bedrock is the initial service to evaluate because it provides managed access to foundation models and tools for building generative AI applications. The team must still configure the model, grounding data, access, and safeguards. “Managed” does not mean the answer is always correct or that sensitive claims can be sent without policy review.

A different ticket asks the data science group to predict fraud from an insurer’s own historical claim outcomes, structured attributes, and approved labels. Amazon SageMaker AI supports a broader model development path: data preparation, training, tuning, evaluation, and deployment. The team can compare candidates using a holdout set and monitor performance across relevant claim categories. A SageMaker AI training job does not decide the insurer’s policy for denying a claim. A human claims reviewer remains responsible for adverse decisions under the company process.

AWS also has the broader Amazon SageMaker platform, which spans data, analytics, and AI capabilities. The exam service name **Amazon SageMaker AI** identifies the model-building and deployment service. Do not describe the entire SageMaker platform as only a training notebook, or use the broader platform name to imply that Bedrock and SageMaker AI are interchangeable. Amazon Bedrock focuses on building applications and agents with foundation models; SageMaker AI is used for custom AI, predictive machine learning, and classical machine learning workflows with greater model-development control. A team may use both if a model developed or customized with SageMaker AI is later served through a generative application path, but that is a design choice rather than a requirement for every project.

### Accept, defer, or reject the proposed AI scope

For the assistant pilot, define an acceptance set before connecting claim documents. Use a small authorized sample without personal identifiers, verify that each response cites or points to source material, and test questions that have no answer in the approved corpus. Accept the pilot only if the assistant declines to invent unsupported policy language, access stays within the approved role, and human reviewers can distinguish generated suggestions from source text. If a response confidently gives a claim decision without evidence, pause rollout and correct the retrieval, prompt, or review workflow.

For the custom fraud model, keep a separate validation ticket. Record the versioned training set, the split date, the expected false-positive review rate, and the threshold that routes a claim for manual review. Compare a baseline model with the proposed one on held-out records. A successful result should improve the agreed measure without creating a large unexplained gap for a customer group. If the gain appears only on training examples or if a particular segment has a materially higher false-positive rate, reject the release and investigate the data and evaluation design. The Cloud Practitioner decision is to select the service category and oversight boundary, not to memorize a particular model algorithm.

:::warning Managed AI still needs a decision owner
Amazon Bedrock can reduce infrastructure work for foundation-model applications, and Amazon SageMaker AI can manage model-development infrastructure. Neither service can replace a company’s review of data rights, access, accuracy, bias, privacy, and consequential decisions. Keep generated text as an assistive output until a responsible owner verifies it.
:::

:::exam-lens Service choice for objective clf-3.7
Use ready-made services such as Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, and Kendra when the requested capability is already available as a managed API. Use Amazon Bedrock when the requirement is a generative AI application using foundation models. Use Amazon SageMaker AI when the requirement is building, training, tuning, or deploying a custom model. Recognize that SageMaker is the broader platform and SageMaker AI is the named AI service. Select the least complex service that meets the task and retain human oversight for consequential decisions.
:::
