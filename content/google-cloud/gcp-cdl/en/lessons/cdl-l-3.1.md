---
id: cdl-l-3.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.1]
lang: en
title: "\"AI and ML fundamentals: definitions, agentic AI, business value, data quality and responsible AI\""
summary: "How AI, ML, generative AI, data analytics and business intelligence differ, where agentic AI changes work, which problems ML solves, why data quality decides success, and why explainable and responsible AI matter."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-artificial-intelligence
    title: "What is artificial intelligence (AI)? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning", "generative"]
  - url: https://cloud.google.com/learn/what-is-machine-learning
    title: "What is machine learning? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://cloud.google.com/responsible-ai
    title: "Responsible AI (Google Cloud)"
    checked: 2026-11-24
    expect: ["responsible"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A mid-sized bank approves small business loans with a rule book of 400 hand-written rules. The rules miss new fraud patterns, reject good customers who do not fit old categories, and nobody fully understands how they interact. The head of lending wants to "use AI", the compliance officer worries about unfair decisions, and the data team says half the application records have missing fields. A steering committee meets with one agenda item: "What can AI really do for lending, and what must be true before we trust it?"

This objective covers the vocabulary, the business cases, data quality and responsible AI. It is about judgment, not math.

## What you need to know

### Five terms the exam separates

- **Artificial intelligence (AI)**: the broad field of building systems that perform tasks that normally need human intelligence, such as understanding language, recognizing images or making decisions.
- **Machine learning (ML)**: a subset of AI in which systems learn patterns from data instead of following rules a person wrote. Show the system thousands of past loans and outcomes, and it learns which patterns predict repayment.
- **Generative AI (gen AI)**: AI that creates new content, such as text, images, code or audio, based on patterns learned from large amounts of data. Large language models such as Gemini are generative.
- **Data analytics**: examining data to find patterns and answer questions, such as "which regions have the most late payments?" It describes and explains; it does not necessarily learn or predict.
- **Business intelligence (BI)**: the tools and practices that turn data into reports and dashboards for decision makers, such as a weekly lending dashboard in Looker.

A quick test: if a system writes a summary, that is generative AI. If it predicts a number or class from learned patterns, that is ML. If a person builds a chart to answer a question, that is analytics and BI.

### How agentic AI reshapes work

**Agentic AI** systems pursue goals with some autonomy: they plan steps, use tools and data, and take actions, with humans overseeing. The exam guide names areas where agents change work:

- **Workforce productivity**: agents draft documents, summarize meetings and fill forms.
- **Customer support**: agents answer questions, check account status and hand off complex cases to people.
- **Sales experiences**: agents research prospects and personalize offers.
- **Product innovation**: agents help teams prototype and test ideas faster.
- **Operations**: agents watch systems, open tickets and run routine fixes.
- **Research**: agents search, read and compare large bodies of information.

At the bank, a loan-intake agent could collect documents from the applicant, check them for completeness, and prepare a file for the underwriter.

### Benefits of Google Cloud's AI offerings

The guide lists the strengths Google claims: the best infrastructure for AI (AI Hypercomputer with GPUs and TPUs), an AI-ready data cloud (BigQuery and related services), sophisticated first-party (1P) models such as Gemini, an all-in-one AI developer platform (Gemini Enterprise Agent Platform), and pre-built AI agents and applications.

### Problems ML can solve

ML adds value where rules are hard to write or the data is too big for people:

- **Replacing or simplifying rule-based systems**: the 400 lending rules become one model that learns from outcomes and is retrained as patterns change.
- **Deriving insights from large datasets**, structured (transactions) and unstructured (emails, scanned documents, images).
- **Scaling business decisions**: a model can score thousands of applications an hour with consistent logic.

Good ML candidates have a clear goal, enough relevant historical data, and a decision that repeats often.

### Data quality decides success

A model learns whatever the data shows, including mistakes. The guide lists six dimensions of data quality:

| Dimension | Question it asks | Lending example of a problem |
|---|---|---|
| Completeness | Is all required data present? | Half the applications lack annual revenue |
| Uniqueness | Is each record recorded once? | The same applicant appears three times |
| Timeliness | Is the data current enough? | Credit scores are a year old |
| Validity | Does data follow the expected format and rules? | Dates in three formats, negative loan amounts |
| Accuracy | Does data reflect reality? | Wrong industry codes typed by hand |
| Consistency | Does data agree across systems? | CRM and loan system show different addresses |

Poor quality leads to poor predictions, unfair outcomes and lost trust. Fixing data often takes more time than building the model, and it is worth it.

### Explainable and responsible AI

- **Explainable AI** means people can understand why a model reached a result, such as which factors raised or lowered a loan score. Regulators, customers and staff often need that explanation.
- **Responsible AI** means designing and using AI that is fair, safe, accountable, private and transparent. Google publishes AI principles and responsible AI practices for this.

The business implications are concrete. An unfair or unexplainable model can bring regulatory fines, lawsuits, reputational damage and loss of customer trust. A responsible approach includes testing for bias, keeping humans in the loop for high-impact decisions, documenting data and models, and monitoring results after launch.

## How it works in practice

The steering committee writes a readiness checklist before any model is built.

```text
AI readiness: small business lending
Goal        Predict repayment risk to assist (not replace) underwriters
Type        ML classification (repay / default); gen AI for file summaries
Data        5 years of applications + outcomes
Quality fixes before training
  completeness  backfill revenue from tax docs, or exclude field
  uniqueness    merge duplicate applicants by tax ID
  timeliness    refresh credit data at application time
  validity      enforce one date format, reject negative amounts
  consistency   CRM is master for addresses
Responsible AI
  bias test by region, business age, owner demographics (where lawful)
  explanation of top factors shown to underwriter for every score
  human decision for all declines; appeal path for applicants
  monthly monitoring for drift
Success     fewer defaults, faster decisions, no rise in complaints
```

### What changes for the bank

Underwriters get a risk score with the top reasons, plus a generated summary of each file. They still make the decision. Approvals for clear cases happen faster; borderline cases get more human attention. Compliance can show regulators how decisions are made.

### Why the checklist comes first

The committee resists the pressure to "just try a model". If the data has gaps, the model will learn them. If nobody can explain a decline, the bank cannot defend it. Doing this work first is what separates a useful AI project from an expensive experiment.

## Common pitfalls

- **Using AI and ML as synonyms.** ML is one part of AI; generative AI is one kind of AI.
- **Calling a dashboard AI.** Reports and charts are analytics and BI unless a model learns or generates.
- **Training on dirty data.** Missing, duplicate or outdated records produce wrong and unfair results.
- **Skipping explanation for high-impact decisions.** Lending, hiring and health need decisions people can explain.
- **Letting agents act without oversight.** Keep humans in the loop where errors are costly.

## Exam focus

- Distinguish AI, ML, generative AI, data analytics and business intelligence.
- Recognize how agentic AI changes productivity, support, sales, innovation, operations and research.
- Identify good ML use cases: replacing rules, insight from large data, scaling decisions.
- Name the six data quality dimensions and why they matter.
- Explain the business risk of AI that is not explainable or responsible.

## Summary

- AI is the broad field; ML learns from data; gen AI creates content.
- Analytics and BI describe and report; they do not have to learn.
- Agentic AI plans and acts toward goals with human oversight.
- ML replaces complex rules, finds insight in large data and scales decisions.
- Data quality: completeness, uniqueness, timeliness, validity, accuracy, consistency.
- Responsible, explainable AI protects customers, trust and compliance.
