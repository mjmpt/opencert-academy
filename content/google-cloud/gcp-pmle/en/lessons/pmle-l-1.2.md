---
id: pmle-l-1.2
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-1.2]
lang: en
title: "Task specific AI APIs: Vision, Speech to Text, Translation, Natural Language and Document AI"
summary: "Managed APIs provide ready task capabilities by request. Vision, Speech, Translation and Natural Language cover common inputs. Document AI extracts structured fields from documents. Dialogflow fits multi turn conversational products. Custom training follows measured API error patterns."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/vision/docs/drag-and-drop
    title: "Try the Cloud Vision API (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Vision API"]
  - url: https://docs.cloud.google.com/speech-to-text/docs/overview
    title: "Cloud Speech-to-Text overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Speech-to-Text overview"]
  - url: https://docs.cloud.google.com/translate/docs/overview
    title: "Google translation offerings (Cloud Translation)"
    checked: 2026-12-10
    expect: ["Google translation offerings"]
  - url: https://docs.cloud.google.com/natural-language/docs/basics
    title: "Natural Language API Basics (Google Cloud)"
    checked: 2026-12-10
    expect: ["Natural Language API Basics"]
  - url: https://docs.cloud.google.com/document-ai/docs/overview
    title: "Document AI overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Document AI overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support centre receives tenant messages, photos of damage, recorded calls and scanned forms. The product lead proposes training three custom models in one quarter. The ML engineer argues for managed AI APIs first: call the service that already solves photo labels, call transcription, translate replies, analyse sentiment, and extract form fields with Document AI. The lead must decide which requests justify an API call in production and which ones need custom data, privacy review or a different model entirely.
:::

## What you need to know

### When a managed API beats a custom model

Task specific APIs turn a standard problem into a request and a structured response. Vision analysis returns labels and other image annotations for a photo, Speech to Text converts audio to text, Translation converts text between languages, Natural Language analyses sentiment and entities in text, and Document AI extracts structured fields from documents. For prototyping and many production features, that capability arrives without dataset collection, training or endpoint operations. The cost discussion shifts from training hardware to per request behaviour, latency, data sent to the API and the quality of built in confidence signals.

The API path stops being the obvious answer when the task needs your private label definitions, your specialised vocabulary, or data that cannot leave a boundary the API call would cross. Custom speech models, fine tuned document parsers and your own image classifier exist for those cases. The exam likes the sequencing question: prove value with the managed API on representative traffic, measure error types, then invest in custom training only where the API errors match your domain gaps. Buying a training project before measuring the API fit wastes the quarter the product lead wanted to save.

### Requests, responses and confidence signals

Each API has its own client library and request shape, so keep one thin adapter per capability in your codebase. A Vision call sends image content or a Cloud Storage reference and receives annotations, a Speech to Text call sends audio configuration and content, and a Natural Language call sends a Document with text and type. Store the raw response beside your business record for the cases that matter, because retraining and dispute handling both need to see what the service returned at decision time. When a response includes scores, treat them as ranking signals to validate, not as calibrated probabilities for your population until you test them.

Error handling belongs in the adapter. Timeouts, malformed audio, unsupported document types and quota responses should land in a retry or human review queue rather than crash the caller. Language and region settings need the same care: transcription language, translation source detection and sentiment language all change results. Log the settings with each call so a later quality review can tell whether a bad outcome came from the model or from a wrong language code in the request. This logging discipline is also what lets you compare an API against a custom model on identical inputs during evaluation.

### Dialogflow and conversational tasks

Dialogflow CX is a conversational agent platform for designing and integrating a natural language user interface into an app, device, bot or interactive voice response system. It fits intents and flows where the hard part is conversation state, branching and handoff rules rather than a single classification. A support bot that collects a tenant issue, checks the account and books a visit needs that flow structure. A one shot sentiment label on a finished message does not, and wiring a full agent for it adds operations without adding accuracy.

Keep the boundary clear in design reviews. Use Dialogflow when the product is a conversation with turns, slots and escalation paths. Use Natural Language or a foundational model endpoint when each message is independent. Use Speech to Text inside the conversation stack when voice input must become text before intent handling. Exam stems that describe multi turn flows, agent states and handoffs point to the conversational platform, while stems that describe scoring a backlog of texts point to analysis APIs or batch models. Naming the interaction shape first prevents a common over engineering error.

## How it works in practice

The support centre prototype calls three APIs from one adapter module and stores every response. The Vision snippet shows the pattern: build the image object, annotate, then persist the labels with the work order.

```python
from google.cloud import vision

client = vision.ImageAnnotatorClient()

def label_photo(image_bytes: bytes) -> list:
    image = vision.Image(content=image_bytes)
    response = client.label_detection(image=image)
    if response.error.message:
        raise RuntimeError(response.error.message)
    return [
        (annotation.description, annotation.score)
        for annotation in response.label_annotations
    ]
```

Run the adapter on a sample of real damage photos and review the returned labels with operations staff before building the workflow around them. The error check matters: an API error message should route the photo to manual review instead of being saved as an empty label set. Save the description and score pairs with the work order so a later custom classifier can train on human confirmed labels. If the same defects keep appearing under vague labels, that error pattern is the evidence you need to justify a custom image model with your own label definitions.

### Comparison

| Need | Managed option | Reason to choose it |
| --- | --- | --- |
| Label a damage photo | Vision API | Standard image annotations without training |
| Transcribe a support call | Speech to Text | Audio to text with language settings |
| Translate a tenant reply | Cloud Translation | Text in another language quickly |
| Score sentiment of a message | Natural Language API | Sentiment and entity analysis per text |
| Extract fields from a form | Document AI | Structured fields from documents |
| Multi turn support bot | Dialogflow CX | Conversation flow and handoffs |

Match the interaction shape to the service. Independent items favour analysis APIs, documents favour extraction services, and multi turn conversations favour an agent platform. Custom training enters the plan when error patterns show domain specific gaps that an API cannot close.

:::warning Common pitfalls
- Training custom models before testing whether a managed API already solves the task.
- Saving only the final label and losing the scores and raw response needed for review.
- Sending the wrong language setting and blaming the model for poor transcription or sentiment.
- Building a conversational agent for a one shot scoring job that needs no dialogue state.
- Letting API errors become empty results instead of routing items to human review.
:::

:::exam-lens Exam focus
- Choose a task specific API from the input and output shape.
- Keep confidence scores and raw responses for later review.
- Use Dialogflow for multi turn conversation design.
- Move to custom training when errors show domain gaps.
- Log request settings so failures can be diagnosed.
:::

## Summary

- Managed APIs provide ready task capabilities by request.
- Vision, Speech, Translation and Natural Language cover common inputs.
- Document AI extracts structured fields from documents.
- Dialogflow fits multi turn conversational products.
- Custom training follows measured API error patterns.

### Case evidence and decision

The approval board supplies a concrete constraint: the model must score new applications within the existing service window, and the team has limited labelled outcomes for the newest product. A larger architecture is proposed because an offline experiment gained a small amount of recall. That gain may be real, but the experiment mixed a later bureau field into the training table, so its score is not a fair comparison. A second concern is whether the current serving path can meet latency and cost limits. Separate these questions. Freeze a time-correct dataset, define the business metric and latency ceiling, and run a baseline plus candidate under the same split and feature contract. If the candidate advantage disappears, keep the simpler model and collect evidence before adding complexity. If it persists, measure resource use and operational failure behavior in a staged deployment. The model choice follows the service requirement and valid evidence, not the most impressive isolated metric. The board packet should include cohort definition, feature availability, threshold rationale, latency, and rollback owner.

:::predict The support centre's sample of damage photos returns vague labels for the same recurring defect, while the managed Vision API is otherwise handling standard photos. Should the team train a custom image model immediately?
No. Confirm the labels with operations staff and measure the error pattern on representative photos first. A persistent gap against the centre's private defect definitions is evidence for custom training; isolated vague labels are not enough.
:::

```oca-lab
{
  "id": "pmle-l-1.2-managed-api-branch",
  "type": "branch",
  "title": "Choose the support centre's next AI step",
  "prompt": "Use observed API behavior and the product requirement to choose the next administrative action.",
  "start": "photo-review",
  "nodes": {
    "photo-review": {
      "prompt": "Operations reports that Vision returns vague labels for a recurring damage type. What should the ML engineer do first?",
      "choices": [
        {
          "label": "Review representative photos with operations and measure the recurring label gap before proposing custom training.",
          "next": "compare-results",
          "verdict": "best",
          "outcome": "The team gets evidence about whether the managed API misses a domain-specific need.",
          "explain": "The lesson's workflow validates API results with operations staff and uses repeated error patterns to justify a custom classifier."
        },
        {
          "label": "Start training a custom classifier from the first vague-label example.",
          "verdict": "avoid",
          "outcome": "The team commits a quarter to training without establishing the size or consistency of the gap.",
          "explain": "A single example does not show that the API fails on representative traffic. Measure the error pattern before investing in custom training."
        }
      ]
    },
    "compare-results": {
      "prompt": "The team confirms the gap across representative photos. How should it compare a candidate custom classifier with the managed API?",
      "choices": [
        {
          "label": "Evaluate both on the same representative photos, compare the confirmed defect labels, and include latency and operating cost.",
          "verdict": "best",
          "outcome": "The decision reflects measured quality and production constraints.",
          "explain": "A fair comparison uses identical inputs and validated labels. The lesson also calls for considering per-request behavior, latency, and operational needs."
        },
        {
          "label": "Select the candidate from its training score and plan to review service constraints after rollout.",
          "verdict": "avoid",
          "outcome": "An unverified training metric drives a production choice.",
          "explain": "Training scores alone do not establish production quality or suitability. Validate against representative examples and service constraints before choosing."
        }
      ]
    }
  }
}
```
