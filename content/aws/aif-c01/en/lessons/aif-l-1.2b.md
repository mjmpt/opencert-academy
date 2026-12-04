---
id: aif-l-1.2b
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-1.2]
lang: en
title: "AWS managed AI services, and when to pick traditional ML or a foundation model"
summary: "What Amazon Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize and SageMaker AI each do, and how regulation, explainability and operations decide between classic ML and an FM."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
    title: "What is Amazon Comprehend?"
    checked: 2026-11-24
    expect: ["comprehend", "natural language"]
  - url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
    title: "What is Amazon Transcribe?"
    checked: 2026-11-24
    expect: ["transcribe", "speech"]
  - url: https://docs.aws.amazon.com/translate/latest/dg/what-is.html
    title: "What is Amazon Translate?"
    checked: 2026-11-24
    expect: ["translate"]
  - url: https://docs.aws.amazon.com/polly/latest/dg/what-is.html
    title: "What is Amazon Polly?"
    checked: 2026-11-24
    expect: ["polly", "speech"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2?"
    checked: 2026-11-24
    expect: ["lex", "conversational"]
  - url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
    title: "What is Amazon Rekognition?"
    checked: 2026-11-24
    expect: ["rekognition"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
    title: "What is Amazon Textract?"
    checked: 2026-11-24
    expect: ["textract"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI?"
    checked: 2026-11-24
    expect: ["sagemaker"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An insurance company's contact center wants to modernize. The project brief lists six needs: turn every recorded call into text, detect whether the customer was angry, translate letters from customers who write in Portuguese or Polish, read claim forms that arrive as scanned PDFs, offer a voice bot that can take a first notice of loss by phone, and score each claim for fraud risk. The head of IT has a small team with no data scientists. Her question in the architecture review: "Which of these can we buy as a ready AWS service, which need a custom model, and where does a foundation model make sense?"

## What you need to know

### Managed AI services: pre-trained, called by API

AWS offers AI services that come with models already trained by AWS. You send data to an API and get a result. You do not need ML expertise, training data or servers. These are the services the exam expects you to recognize:

| Service | What it does | Contact center use |
|---|---|---|
| Amazon Transcribe | Automatic speech recognition: speech to text | Transcribe recorded calls |
| Amazon Comprehend | NLP: sentiment, entities, key phrases, language detection, PII detection, custom classification | Detect angry callers, find policy numbers in text |
| Amazon Translate | Neural machine translation between languages | Translate customer letters |
| Amazon Polly | Text to speech: lifelike voices | Read responses aloud in the voice bot |
| Amazon Lex | Build conversational interfaces (chatbots and voice bots) with intents and slots | First notice of loss bot by phone |
| Amazon Rekognition | Image and video analysis: objects, faces, text in images, content moderation | Check photos of vehicle damage |
| Amazon Textract | Extract printed and handwritten text, forms and tables from documents | Read scanned claim forms |
| Amazon Personalize | Real-time personalized recommendations from interaction data | Suggest relevant add-on cover |

These services are usually the fastest and cheapest path when the problem matches what they do. Several can be combined: Transcribe turns a call into text, Comprehend scores the sentiment, and Translate handles other languages.

### Amazon SageMaker AI: build your own

**Amazon SageMaker AI** is the platform for building, training and deploying your own ML models. Use it when no managed service fits, for example a fraud model trained on your own claims history. It covers data preparation, training, tuning, deployment to endpoints and monitoring. It needs more skills than the managed services, but it gives full control over data, algorithm and model.

### Foundation models

A **foundation model (FM)** is a very large model pre-trained on broad data that can handle many tasks through prompts: summarizing, answering questions, writing, classifying, and more. On AWS you reach FMs through **Amazon Bedrock** (managed API) or **SageMaker JumpStart** (deploy models into your own SageMaker environment). FMs are flexible, but they are larger, slower per call and harder to explain than a small task-specific model.

### Traditional ML or foundation model?

The exam guide names three deciding factors: regulatory concerns, explainability requirements and operational constraints.

| Factor | Points to traditional ML | Points to a foundation model |
|---|---|---|
| Regulation | Decisions that regulators audit (credit, claims, hiring) need a documented, stable model | Drafting and summarizing where a person reviews the output |
| Explainability | You must show which inputs drove a decision | A plausible, reviewed answer is enough |
| Data shape | Structured, tabular data with labels | Unstructured text, images, open-ended questions |
| Operations | Tight latency, high volume, low cost per call, predictable output | Many different tasks, fast start without training data |
| Output | A score, a class, a number | Natural language or generated content |

A fraud score on tabular claims data is a classic ML problem: it needs consistent, auditable results at scale. Summarizing a 40-minute call for the claims handler is a good FM task: the input is unstructured, the output is text, and a person reads it.

## How it works in practice

The architecture review produces a service map for the six needs.

```text
Contact center modernization: service map (architecture review AR-212)

Need                              Approach                Service
Call recordings -> text           Managed AI service      Amazon Transcribe
Angry customer detection          Managed AI service      Amazon Comprehend (sentiment)
Portuguese / Polish letters       Managed AI service      Amazon Translate
Scanned claim forms               Managed AI service      Amazon Textract (forms, tables)
Voice bot for first notice        Managed AI service      Amazon Lex + Amazon Polly
Claim fraud risk score            Custom traditional ML   Amazon SageMaker AI
Call summary for handler          Foundation model        Amazon Bedrock (human reviews)

Skills needed: API integration for 5 of 7 items; one ML engineer (contract) for fraud model.
```

### The call pipeline in order

1. A call recording lands in an Amazon S3 bucket.
2. Amazon Transcribe produces a transcript.
3. If the language is not English, Amazon Translate converts the transcript.
4. Amazon Comprehend returns sentiment and detects entities such as policy numbers.
5. An FM in Amazon Bedrock writes a short summary of the call for the claims handler.
6. The claim fields go to the SageMaker AI fraud endpoint, which returns a risk score.

### Why the fraud model is not an FM

The compliance officer requires that every declined or escalated claim can be explained to the customer and the regulator. A gradient-boosted tree model trained in SageMaker AI on labeled claims gives a stable score, can be explained with feature attributions, and costs a fraction of a cent per call. An FM could be prompted to "rate fraud risk", but its answers would vary between runs, would be hard to explain, and would cost far more at a million claims a year.

## Common pitfalls

- **Training a custom model for a solved problem.** Speech to text, translation and OCR already exist as managed services. Start there.
- **Mixing up Polly and Transcribe.** Transcribe turns speech into text. Polly turns text into speech.
- **Mixing up Textract and Rekognition.** Textract reads documents, forms and tables. Rekognition analyzes images and video for objects, faces and scenes.
- **Using an FM for regulated scoring.** Nondeterministic, hard-to-explain output is a poor fit for audited decisions on structured data.
- **Forgetting Lex for bots.** Lex provides intents, slots and dialog management; it is the managed service for conversational interfaces.

## Exam focus

- Match a business need to Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize or SageMaker AI.
- Explain that managed AI services are pre-trained and need no ML expertise, while SageMaker AI is for custom models.
- Decide between traditional ML and an FM using regulation, explainability and operational constraints.
- Recognize combined pipelines, such as Transcribe then Comprehend.

## Summary

- Managed AI services give pre-trained capabilities through an API with no training.
- Transcribe: speech to text. Polly: text to speech. Translate: languages. Comprehend: text insights. Lex: bots. Rekognition: images and video. Textract: documents.
- SageMaker AI builds, trains and hosts custom models when no managed service fits.
- Traditional ML suits structured, regulated, high-volume scoring that must be explained.
- Foundation models suit unstructured, open-ended tasks where a person reviews the output.
