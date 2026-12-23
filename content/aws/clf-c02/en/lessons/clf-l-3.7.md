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
    checked: 2026-11-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["SageMaker AI"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-11-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-11-24
    expect: ["conversational interfaces"]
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
# Extract structured key-value fields and tables directly from a scanned S3 claim PDF
aws textract analyze-document \
  --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES
```

Low-confidence fields from Textract route to a clerk, while high-confidence claims populate the database automatically. For the custom **SageMaker AI** fraud model, human adjusters always review flagged claims before any refusal, and the team audits model outputs across customer segments for bias, matching AWS responsible AI guidance.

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
