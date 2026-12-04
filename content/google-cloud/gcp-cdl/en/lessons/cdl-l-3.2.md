---
id: cdl-l-3.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: en
title: "\"Choosing Google Cloud AI: strategic considerations, pre-trained APIs, Gemini and AI Hypercomputer\""
summary: "How to weigh speed, effort, differentiation, skills and flexibility when choosing an AI approach, which pre-trained API or model fits a use case, and what AI Hypercomputer provides."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["gemini enterprise agent platform"]
  - url: https://cloud.google.com/vision/docs/features-list
    title: "Cloud Vision API features (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["label", "text"]
  - url: https://cloud.google.com/translate/docs/overview
    title: "Cloud Translation overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["translation"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["Speech-to-Text"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["TPU"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["AI Hypercomputer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics company has four AI ideas on its innovation board. Customer service wants to transcribe and translate calls from drivers in five languages. The warehouse team wants to read labels on damaged parcels from photos. Marketing wants a chatbot that writes shipment updates in a friendly tone. The pricing team wants a model trained on ten years of its own route data to quote prices, which it sees as its main competitive edge. The CTO has a small ML team and asks: "Which of these do we buy, which do we build, and on what?"

## What you need to know

### Strategic considerations

The exam guide lists five factors to weigh when selecting a Google Cloud AI solution:

- **Implementation speed**: how fast you need results. Pre-trained APIs work in days.
- **Development effort**: how much work the team must do to build, train and maintain.
- **Potential for business differentiation**: whether the AI gives a unique edge. Reading a parcel label is not unique; a pricing model trained on your own data may be.
- **Technical expertise requirements**: what skills you have. A team with no ML engineers should start with ready-made options.
- **Choice and flexibility**: freedom to pick models (Google, partner or open), tools and deployment options, and to change later.

The general pattern: the more an AI capability differentiates the business, the more it is worth customizing with your own data. Common, non-differentiating tasks are best bought ready-made.

| Approach | Speed | Effort | Differentiation | Expertise needed |
|---|---|---|---|---|
| Pre-trained API | Fastest | Lowest | Low | Developers |
| Foundation model (such as Gemini) with prompts and grounding | Fast | Low to medium | Medium | Developers, some AI skills |
| Custom model with low code (AutoML) | Medium | Medium | High | Analysts, some ML |
| Fully custom training | Slowest | Highest | Highest | ML engineers, data scientists |

### Pre-trained APIs

Pre-trained APIs are models Google has already trained. You send data and get results, with no training needed.

- **Vision API**: detects labels, objects, faces, logos and landmarks in images, and reads printed and handwritten text (optical character recognition).
- **Cloud Translation API**: translates text between many languages.
- **Speech-to-Text API**: converts spoken audio into text, such as call transcripts.
- **Agent Platform API**: gives programmatic access to the models and capabilities of Gemini Enterprise Agent Platform, including Gemini.

### Gemini and foundation models

**Gemini** is Google's family of multimodal foundation models. It can understand and generate text, code and images, and reason across them. Through Gemini Enterprise Agent Platform, organizations call Gemini and other Google, partner and open models, ground answers in their own data, and build agents. A friendly shipment update chatbot is a classic foundation model use case: no training, just good prompts and grounding in shipment data.

### Matching use cases

| Use case | Best fit |
|---|---|
| Read text from parcel photos | Vision API |
| Translate driver messages | Cloud Translation API |
| Transcribe calls | Speech-to-Text API |
| Write friendly status messages, summarize, answer questions | Gemini through Agent Platform |
| Predict prices from your own route data | Custom model on Agent Platform or BigQuery ML |

### AI Hypercomputer

**AI Hypercomputer** is Google Cloud's integrated supercomputing system for AI. The guide names its core components:

- **Performance-optimized hardware**: GPUs and Google's own **TPUs** (Tensor Processing Units), chips designed for the math of neural networks.
- **Industry-leading software and open standards**: support for open frameworks such as JAX, PyTorch and TensorFlow, and for open orchestration such as Kubernetes through GKE.
- **Flexible consumption models**: ways to control cost, such as on-demand use, committed use discounts, Spot VMs, and Dynamic Workload Scheduler to get scarce GPU and TPU capacity for a job.

The business benefit is better performance and efficiency for AI training and serving, without building your own AI datacenter. Most organizations use AI Hypercomputer indirectly through managed services; teams that train large models use it directly.

### Grounding and customization levels

Between "use as is" and "train your own" there are middle steps. Grounding connects a foundation model to your own data at answer time, so replies use current company facts without retraining. Tuning adjusts a model with a smaller set of your examples so it follows your style or domain more closely. Each step adds effort and control. Most organizations start with prompts and grounding, measure the results, and move to tuning or custom models only when the simpler step is not good enough.

## How it works in practice

The CTO sorts the four ideas on a simple grid.

```text
Idea                     Differentiates?  Choice                          Time
Call transcripts + MT    no               Speech-to-Text + Translation    2 weeks
Parcel label reading     no               Vision API (text detection)     2 weeks
Shipment update chatbot  somewhat         Gemini on Agent Platform,       1 month
                                          grounded in shipment database
Route pricing model      yes (core edge)  custom model on Agent Platform  1 quarter
                                          trained on 10 years of routes,
                                          GPUs via AI Hypercomputer
```

### Why this order

The first two are solved problems. Building them would waste the small ML team. The chatbot needs no training; prompt design and grounding in company data give good results fast. The pricing model is where the company is different from competitors, so it is worth the custom effort. The ML team's time goes there.

### Watching cost

For the pricing model's training runs, the team uses Spot VMs for jobs that can restart, and plans larger runs through Dynamic Workload Scheduler when GPUs are in short supply. That keeps the experiment within budget.

## Common pitfalls

- **Building custom models for common tasks.** Use pre-trained APIs for labels, text, translation and speech.
- **Training a model when a foundation model would do.** Prompts and grounding often meet the need faster.
- **Ignoring skills.** A team with no ML engineers should not start with fully custom training.
- **Treating AI Hypercomputer as one product to buy.** It is an integrated system of hardware, software and consumption models.
- **Locking into one model.** Choice and flexibility let you switch models as better ones appear.

## Exam focus

- Weigh implementation speed, development effort, differentiation, expertise and flexibility.
- Match Vision, Translation, Speech-to-Text, the Agent Platform API and Gemini to use cases.
- Explain when to buy pre-trained AI and when to build custom models with your own data.
- Name AI Hypercomputer's components: GPUs and TPUs, open software, flexible consumption.

## Summary

- Buy ready-made AI for common tasks; customize where the business is unique.
- Vision reads images, Translation translates, Speech-to-Text transcribes.
- Gemini is Google's multimodal foundation model family, used through Agent Platform.
- AI Hypercomputer combines GPUs, TPUs, open software and flexible consumption.
- Skills, time and differentiation decide the right level of customization.
