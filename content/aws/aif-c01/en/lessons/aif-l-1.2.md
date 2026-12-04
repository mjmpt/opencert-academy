---
id: aif-l-1.2
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-1.2]
lang: en
title: "Practical AI use cases, when not to use AI, and choosing the ML technique"
summary: "Where AI adds value, when a rule or a report beats a model, and how to match a business question to regression, classification or clustering."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
    title: "AIF-C01 exam guide, Domain 1 (AWS)"
    checked: 2026-11-24
    expect: ["regression, classification, clustering"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
    title: "Metrics and validation (Amazon SageMaker Autopilot)"
    checked: 2026-11-24
    expect: ["regression", "binary classification", "multiclass classification"]
  - url: https://docs.aws.amazon.com/personalize/latest/dg/what-is-personalize.html
    title: "What is Amazon Personalize?"
    checked: 2026-11-24
    expect: ["personalize", "recommendations"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
    title: "Machine Learning Lens (AWS Well-Architected)"
    checked: 2026-11-24
    expect: ["machine learning lens"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics company has an "AI ideas" backlog of twelve items after a strategy workshop. The CIO asks the architecture team to triage it before the next steering meeting. Some items are good fits: predict how many parcels each depot will receive next week, flag damaged parcels from conveyor camera images, group customers by shipping behavior. Others are doubtful: "use AI to calculate the VAT on invoices", "use AI to decide which driver is legally allowed to drive tonight", and "use AI for our monthly revenue report". The team needs a clear way to say yes, no, or "use something simpler", and for each yes, which ML technique applies.

## What you need to know

### Where AI and ML add value

The exam guide names three broad kinds of value:

- **Assisting human decisions.** The model ranks, scores or suggests, and a person decides. A claims handler sees a fraud risk score; a doctor sees a highlighted region on a scan.
- **Scalability.** A model can review every transaction, every image or every support ticket, at any hour, which no team can do by hand.
- **Automation.** Repetitive judgment tasks, such as routing emails to the right queue or extracting fields from forms, can run without a person for the routine cases.

AI fits best when the problem has a **pattern hidden in data**, the rules are too many or too fuzzy to write by hand, enough **good data** exists, and a probabilistic answer that is right most of the time is acceptable.

### When AI is not the right tool

- **A specific, exact outcome is required.** VAT is defined by law as a formula. A rules engine or a simple calculation gives the exact answer every time. A model gives a prediction that is usually close, which is not good enough.
- **The rules are known and stable.** Driver hours regulations are written rules. Encode them; do not train a model to guess them.
- **The cost exceeds the benefit.** A model needs data collection, labeling, training, hosting, monitoring and retraining. If the business gain is small, a **cost-benefit analysis** will say no.
- **There is not enough data, or the data is poor.** A model trained on twenty examples or on biased history will not help.
- **Full explainability is mandatory and the model cannot provide it.** Some regulated decisions need a clear reason a person can check.
- **A report answers the question.** Monthly revenue is a sum over known data. A dashboard or a SQL query does that, with no prediction involved.

### The three core techniques

| Technique | Output | Learning type | Example question |
|---|---|---|---|
| Regression | A number on a continuous scale | Supervised | How many parcels will depot 7 receive next Monday? |
| Classification | A category (binary or multiclass) | Supervised | Is this parcel damaged or intact? Which of five queues should this email go to? |
| Clustering | Groups of similar items, no labels given | Unsupervised | What natural groups exist among our business customers? |

- **Regression** predicts a quantity: a price, a demand figure, a delivery time. **Forecasting** is regression over time series data.
- **Classification** predicts a label. **Binary** classification has two classes (fraud or not). **Multiclass** has more than two (which product category).
- **Clustering** groups records by similarity without being told the groups in advance. Marketing then names and uses the clusters.

### Real-world applications to recognize

- **Computer vision**: defect detection on a production line, reading license plates, counting people in a store.
- **NLP**: sentiment of reviews, extracting names and dates from contracts, classifying support tickets.
- **Speech recognition**: turning call recordings into text for search and compliance.
- **Recommendation systems**: "customers who bought this also bought", next video to watch. Amazon Personalize is the managed AWS service.
- **Fraud detection**: scoring payments, insurance claims or account sign-ups.
- **Forecasting**: demand, staffing, energy load.
- **Knowledge bases**: answering questions from company documents with a GenAI model grounded in those documents.
- **Agentic AI**: an assistant that completes a multi-step task, such as rebooking a delivery, by calling systems on the user's behalf.

## How it works in practice

The architecture team builds a triage table for the steering meeting.

```text
AI backlog triage (steering meeting, week 47)

ID  Idea                               Verdict      Technique / alternative
01  Parcels per depot next week        YES          Regression (time series forecast)
02  Damaged parcel from camera image   YES          Classification (computer vision)
03  Group customers by behavior        YES          Clustering (unsupervised)
04  Calculate VAT on invoices          NO           Rules engine: exact legal formula
05  Driver legally allowed tonight     NO           Rules engine on hours regulations
06  Monthly revenue report             NO           SQL query + dashboard
07  Route support emails to queues     YES          Multiclass classification (NLP)
08  Predict delivery time per parcel   YES          Regression
09  Suggest add-on services at checkout YES         Recommendation system
10  Chat assistant for tracking        YES          GenAI grounded in tracking API
11  Spot unusual fuel card use         YES          Anomaly detection / classification
12  Replace dispatchers entirely       NOT NOW      Start with decision support, measure
```

### How the team decided

For each idea they asked four questions in order. Is the answer defined by an exact rule or formula? If yes, no ML. Is there enough historical data with the needed labels? If no, start by collecting data. Is a probabilistic answer acceptable, with a person or a fallback for errors? If no, rethink. Does the expected gain cover the full cost of building and running the model? Only then did they pick the technique by the shape of the output: a number means regression, a category means classification, unknown groups mean clustering.

### A quick cost-benefit check for idea 02

```text
Damaged parcels missed today:         about 1,200 per month
Average claim cost per missed parcel:  40 (currency units)
Monthly loss:                          48,000
Estimated model cost (cameras amortized, hosting, monitoring): 9,000 per month
Expected catch rate in pilot:          70 percent -> saves about 33,600
Net monthly benefit:                   about 24,600 -> proceed to pilot
```

Numbers like these are estimates, but writing them down turns "AI sounds good" into a decision the steering group can test after the pilot.

## Common pitfalls

- **Using ML where a formula exists.** Tax, interest and legal thresholds need exact answers. Use rules.
- **Confusing regression with classification.** If the output is a number on a scale, it is regression, even if you later round it.
- **Treating clustering as classification.** Clustering has no labels in advance. If you already know the categories and have labeled examples, it is classification.
- **Skipping the cost-benefit step.** A model that saves less than it costs to run is a failed project, however accurate it is.
- **Promising full automation on day one.** Start with assisting human decisions, measure the error rate, then automate the routine cases.

## Exam focus

- Recognize when AI/ML adds value: decision support, scale and automation.
- Recognize when it does not: exact outcomes needed, known rules, poor data, cost above benefit.
- Choose regression, classification or clustering from the shape of the answer and whether labels exist.
- Map named applications (vision, NLP, speech, recommendations, fraud, forecasting, knowledge bases, agents) to example problems.

## Summary

- AI helps people decide, scales review to all the data, and automates routine judgment.
- If the answer must be exact or the rules are known, use rules or a report, not a model.
- Regression predicts numbers, classification predicts categories, clustering finds unlabeled groups.
- Forecasting is regression over time; recommendations, fraud scoring and vision are common applied patterns.
- Always weigh the full cost of a model against the business benefit before building.
