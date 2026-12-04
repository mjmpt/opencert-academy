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

## Scenario

An insurance company receives 5,000 claim forms a day as scanned PDFs, and clerks type the fields into the claims system by hand. Customers want to report a claim by phone outside office hours. The complaints team reads every email to find the angry ones, and the data science team of two wants to build a model that predicts which claims are likely to be fraudulent. The head of operations asks the cloud architect which AWS services help each group, and which ones need machine learning skills.

## What you need to know

### Three layers of AI on AWS

AWS offers AI and machine learning at three levels. The more you build yourself, the more control you get and the more skill you need.

| Layer | What you get | Skills needed | Examples |
|---|---|---|---|
| **AI services** | A trained model behind an API for a common task | Developers call an API; no ML skills | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **Generative AI services** | Foundation models and assistants | Prompting, app integration | Amazon Bedrock, Amazon Q |
| **ML platform** | Tools to build, train and deploy your own models | Data scientists and ML engineers | Amazon SageMaker AI |

### Ready-made AI services

| Service | Task | Insurance example |
|---|---|---|
| **Amazon Textract** | Extract printed and handwritten text, forms and tables from scanned documents | Read the claim form fields |
| **Amazon Comprehend** | Natural language processing: entities, key phrases, sentiment, language | Flag angry emails by negative sentiment |
| **Amazon Rekognition** | Analyze images and video: objects, scenes, faces, text, unsafe content | Check that damage photos show a vehicle |
| **Amazon Lex** | Build conversational interfaces (chatbots) with voice and text | After-hours phone claim reporting |
| **Amazon Polly** | Turn text into lifelike speech | Read the claim status aloud on the phone line |
| **Amazon Transcribe** | Turn speech into text | Transcribe recorded calls for review |
| **Amazon Translate** | Translate text between languages | Translate claims sent in other languages |
| **Amazon Kendra** | Intelligent search over company documents | Search policy documents by question |

These services are pay as you go. You send data to the API, and you get results. You do not choose servers or train models, though some services let you add custom labels or vocabularies.

### Amazon SageMaker AI

**Amazon SageMaker AI** is a fully managed service to build, train and deploy machine learning models. It provides notebooks for data preparation, managed training on scalable compute, automatic model tuning, and endpoints to serve predictions. Data scientists use it when no ready-made service fits, such as a fraud model trained on the company's own claim history. SageMaker AI removes the work of building and running ML infrastructure; it does not remove the need to understand the data and the model.

### Amazon Bedrock

**Amazon Bedrock** gives access to **foundation models** from Amazon and other AI companies through a single API. You can use them to generate text, summarize, answer questions and build agents, without managing infrastructure. You can customize models with your own data and connect them to company knowledge with retrieval. Bedrock fits generative AI applications such as drafting replies to customers or summarizing long claim files.

### Amazon Q

**Amazon Q** is AWS's generative AI assistant. **Amazon Q Developer** helps developers and IT staff write, explain and troubleshoot code and understand AWS resources. **Amazon Q Business** answers questions and completes tasks using a company's own data sources, with access controls.

### Which one to choose

| Need | Choose |
|---|---|
| A common task such as OCR, translation or speech | An AI service (Textract, Translate, Transcribe) |
| A chatbot or voice bot | Amazon Lex |
| A generative AI app using foundation models | Amazon Bedrock |
| An assistant for developers or for company knowledge | Amazon Q |
| A custom model trained on your own data | Amazon SageMaker AI |

## How it works in practice

The architect maps each team's need to a service.

```text
Team              Need                               Service
Claims intake     Read 5,000 scanned forms a day      Amazon Textract (forms and tables)
Call center       After-hours voice claim reporting   Amazon Lex bot, Amazon Polly voice,
                                                      through the contact center
Complaints        Find angry emails                   Amazon Comprehend sentiment
Data science      Fraud prediction model              Amazon SageMaker AI
Claims handlers   Summaries of long claim files       Amazon Bedrock foundation model
```

### The intake flow

1. A scanned PDF lands in an S3 bucket.
2. An S3 event starts a Lambda function.
3. The function calls Textract to analyze the document for forms and tables.
4. Textract returns key and value pairs, such as "Policy number" and its value, with a confidence score.
5. The function writes the fields to the claims database. Fields with low confidence go to a clerk for review.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

Clerks stop typing every field and only check the uncertain ones.

### The fraud model

The data science team exports two years of labeled claims to S3, prepares features in a SageMaker AI notebook, trains a model on managed compute and deploys it to an endpoint. The claims system calls the endpoint for a risk score on each new claim. The model needs retraining as fraud patterns change, which the team schedules each quarter.

### Responsible use

The architect adds two rules to the design. A person reviews any claim the model flags before it is refused, and the team checks the model's results across customer groups for unfair bias. AWS documents responsible AI practices for both Bedrock and SageMaker AI, and the exam expects you to know that human review and monitoring stay your responsibility.

## Common pitfalls

- **Choosing SageMaker AI for a task an AI service already does.** If Textract or Translate fits, use it; no training needed.
- **Confusing Lex with Polly and Transcribe.** Lex builds the conversation. Polly speaks text. Transcribe converts speech to text.
- **Thinking Bedrock trains models from scratch.** It gives access to existing foundation models, which you can customize.
- **Confusing Comprehend with Textract.** Textract extracts text from documents. Comprehend finds meaning in text.
- **Assuming AI output needs no review.** Keep a person in the loop for decisions that affect customers.

## Exam focus

- Match a business task to a ready-made AI service such as Textract, Comprehend, Rekognition, Lex, Polly, Transcribe or Translate.
- Know that SageMaker AI is for building, training and deploying custom models.
- Recognize Amazon Bedrock as the service for foundation models and generative AI apps.
- Identify Amazon Q as the generative AI assistant for developers and business users.
- Understand that AI services need no ML expertise, while SageMaker AI does.

## Summary

- AWS AI services expose trained models through APIs for documents, text, images, speech and chat.
- Textract reads documents, Comprehend analyzes text, Rekognition analyzes images and video.
- Lex builds chatbots; Polly speaks; Transcribe listens; Translate translates.
- SageMaker AI builds, trains and deploys custom models.
- Bedrock gives access to foundation models; Amazon Q is the generative AI assistant.
