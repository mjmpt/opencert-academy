---
id: sap-l-1.2
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.2]
lang: en
title: "Integrating managed AI and ML services into production architectures"
summary: "Managed AI services turn standard extraction and analysis tasks into API calls. SageMaker is for custom models trained on your data and deployed as endpoints. Confidence thresholds and human review queues protect quality on uncertain inputs. Storing outputs once avoids repeat call cost and makes results reproducible. Cost and privacy design belong in the integration, not after it."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
    title: "What is Amazon Comprehend (AWS)"
    checked: 2026-12-10
    expect: ["comprehend"]
  - url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
    title: "What is Amazon Rekognition (AWS)"
    checked: 2026-12-10
    expect: ["rekognition"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
    title: "What is Amazon Textract (AWS)"
    checked: 2026-12-10
    expect: ["textract"]
  - url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
    title: "What is Amazon Transcribe (AWS)"
    checked: 2026-12-10
    expect: ["transcribe"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI (AWS)"
    checked: 2026-12-10
    expect: ["sagemaker"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2 (AWS)"
    checked: 2026-12-10
    expect: ["lex v2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A logistics company receives customer emails, customs documents as images, and call recordings. Analysts open each item by hand, copy fields into a spreadsheet, and tag sentiment for a monthly report. The company wants automation for document field extraction, sentiment and entity tagging, image label detection for damaged parcels, and speech to text for calls, without building models itself. You need an architecture that calls managed AI services inside the existing application flow and handles failures, cost and privacy sensibly.
:::

## What you need to know

### Managed AI services replace model building

Amazon Comprehend provides natural language processing such as sentiment, entities, key phrases and personally identifiable information detection in text. Amazon Rekognition analyses images and video for labels, faces and text in scenes. Amazon Textract extracts text, tables and key value pairs from scanned documents and forms. Amazon Transcribe converts speech in audio or video recordings to text and can identify speakers. Amazon Polly converts text to lifelike speech, and Amazon Lex builds conversational interfaces for chat and voice bots. These services accept an API call and return structured output, so the integrating team designs prompts to no model at all: it designs input preparation, calling conventions, output validation and storage.

The architectural work moves to the edges. Inputs are normalised first: documents are rendered to a supported format and size, audio is in a supported codec, images are oriented correctly. Outputs are validated against expected fields and confidence thresholds, and low confidence items route to a human review queue rather than failing the flow. Results are stored with the source object identifier so an analyst can trace an extracted invoice number back to the scan. Batch APIs suit backlogs of documents with lower unit cost and relaxed latency. Synchronous APIs suit an interactive upload where the user waits for the extracted fields. Choosing between them is a latency and volume decision, not a model quality decision.

### Custom models with SageMaker when managed services do not fit

Amazon SageMaker is the managed platform for building, training and deploying custom models. You use it when the task is specific to your data, when a managed service lacks the required labels or language, or when you need control over features and evaluation. A typical flow prepares data in S3, runs training in a notebook or a training job, evaluates the model on held out data, deploys an endpoint behind an invocation API, and monitors data drift and prediction quality after launch. Managed services remain better for standard tasks such as generic sentiment or standard document layouts, because they carry the training and scaling burden and are updated by the provider.

Endpoint design matters as much as model accuracy. A real time endpoint charges while it runs, so idle time between requests is a cost decision that may favour a serverless inference option or batch transform for offline scoring. The application should call the endpoint through an API layer with authentication, request limits and timeouts, and it should cache or store predictions that will not change. Private connectivity through VPC endpoints keeps inference traffic off the public internet where policy requires it. Versioning and shadow evaluation protect production: deploy a new model version to a slice of traffic, compare its outputs, and promote or roll back based on measured quality rather than hope.

### Data handling, cost and quality control around AI calls

AI services process business data, so data flow design is part of the architecture. Classify inputs before sending them: a document that contains personal data needs the same encryption, access control and retention choices as the source system. Use IAM roles for the calling workload with permissions limited to the specific service actions and resources. Store raw inputs and outputs in S3 with lifecycle rules, because re-running extraction after a prompt or model change needs the original artefacts. Redact or tokenise sensitive fields before a service call when the task does not need them, for example detecting entities without retaining names in the output store.

Cost follows calls and data volume, so design for it explicitly. Batch processing, deduplication by content hash, and caching stable results cut repeat charges. Confidence thresholds trade automation against human review cost. Quality control is a production feature, not a project phase: sample outputs for accuracy, track rejection rates by document type, and alarm when input formats change and extraction quality drops. A provider model update can also change outputs, so storing model and service version with each result, and reprocessing rules for changed versions, keeps results explainable months later.

## How it works in practice

Wire the document flow through Textract and Comprehend from the existing intake queue. The command block extracts text and fields from a scanned invoice, then tags the customer email that arrived with it.

```bash
aws textract analyze-document --document file://invoice-scan.png --feature-types TABLES FORMS
aws comprehend detect-sentiment --text "The parcel arrived damaged and nobody replied to my email." --language-code en
```

Step 1: intake writes each document and recording to S3 with a manifest record containing customer, channel and arrival time. An event from S3 or the existing queue starts a Step Functions workflow per item, so retries and human review pauses do not block other items.

Step 2: the workflow calls Textract for scans, Transcribe for recordings and Rekognition for parcel photos. Each call writes raw output to a results bucket keyed by the source object. A validation step checks required fields and confidence values, and routes low confidence items to a review queue with a link to the source image.

Step 3: the email channel calls Comprehend for sentiment, entities and personal data detection before storage. Personal data found in free text is masked in the analytics copy while the operational copy stays under stricter access control.

Step 4: report generation reads the validated, stored outputs rather than calling AI services again. Track cost per thousand documents and human review rate by document type, and alarm when either moves sharply after a format or model change.

### Comparison

| Need | First choice | Move to SageMaker when |
| --- | --- | --- |
| Sentiment, entities or key phrases in text | Amazon Comprehend managed API | Custom labels or domain language are required |
| Fields and tables from scanned forms | Amazon Textract managed API | Layouts are highly custom and need trained templates |
| Labels or text in images and video | Amazon Rekognition managed API | faces or objects need a custom trained model |
| Speech to text for recordings | Amazon Transcribe managed API | Vocabulary or speaker rules need customisation |
| A proprietary prediction from your data | Managed service will not fit | SageMaker training and endpoint hosting |

### Worked review: keep service output separate from approved business data

For the logistics workflow, each input type has a different managed service fit: scanned customs forms need field extraction, recordings need transcription, parcel images need labels, and email text can be classified for sentiment or entities. The operational decision is not merely which API to call. Preserve the source object and its identity, store the service response as a derived result, and validate required fields before the spreadsheet or report consumes it. A timeout should retry the same item through a bounded workflow step rather than cause the entire daily batch to restart. A low-confidence or malformed result should go to a human review queue with the source reference and reason, not silently become a trusted field. Track request volume, cost by document type, retry rate, and the percentage escalated for review. For privacy, restrict raw inputs and raw outputs to the operational group; create a separately controlled analytics copy with personal data masked where required. This provides traceability when an analyst disputes a field and keeps a service response from becoming authoritative without validation.

:::predict A customs scan is processed twice after a transient timeout, and the generated report now shows two shipment entries; how should the workflow prevent bad data from reaching the report?
Use the source object and manifest ID as a stable processing key, make retries idempotent, and store raw service output separately from validated fields. Require schema and confidence checks before publishing a result; route ambiguous or malformed extraction to human review, and have reports read only the validated output.
:::

:::warning Common pitfalls
- Calling a managed AI service and writing its raw output straight into the system of record, with no confidence check or human review path.
- Sending unclassified personal data to an analytics store because the extraction service returned it, instead of masking and separating copies.
- Re-running AI calls on every report generation instead of storing outputs once.
- Deploying a custom SageMaker endpoint with no drift monitoring, so quality decays unnoticed.
- Ignoring batch versus synchronous cost differences for large backlogs.
:::

:::exam-lens Exam focus
- Match standard tasks to managed AI services and reserve SageMaker for custom models.
- Design input preparation, validation, confidence thresholds and human review around every AI call.
- Store inputs, outputs and service version together so any result can be reproduced and audited.
- Control cost with batch modes, deduplication, caching and stored results.
- Use IAM roles, encryption and data minimisation for workloads that process business data through AI services.
:::

## Summary

- Managed AI services turn standard extraction and analysis tasks into API calls.
- SageMaker is for custom models trained on your data and deployed as endpoints.
- Confidence thresholds and human review queues protect quality on uncertain inputs.
- Storing outputs once avoids repeat call cost and makes results reproducible.
- Cost and privacy design belong in the integration, not after it.
