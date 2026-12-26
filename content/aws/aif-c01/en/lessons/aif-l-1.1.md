---
id: aif-l-1.1
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-1.1]
lang: en
title: "AI, ML, deep learning, generative and agentic AI: the core terms"
summary: "How the main AI terms nest, what models, algorithms, training and inference are, the kinds of data and learning, and the four ways to run inference on AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
    title: "AIF-C01 exam guide, Domain 1 (AWS)"
    checked: 2026-11-24
    expect: ["agentic ai", "batch, real-time, asynchronous, serverless"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/deploy-model.html
    title: "Deploy models for inference (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
    title: "Asynchronous inference (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["asynchronous inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
    title: "Serverless Inference (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["serverless inference"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/batch-transform.html
    title: "Batch transform (Amazon SageMaker AI)"
    checked: 2026-11-24
    expect: ["batch transform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail bank's operations director hears "AI", "ML", "GenAI" and "agents" in every vendor pitch. She has three project requests on her desk for the next planning cycle. The first is a fraud score for card payments, checked while the customer waits at the till. The second is a tool that drafts replies to customer emails for agents to approve. The third is an assistant that can raise or lower a customer's card limit by itself after a chat. Before she signs anything, she opens a ticket with the cloud team: "Tell me which of these is AI, which is ML, which is GenAI, and how each one would run in production." This lesson gives the cloud team the vocabulary to answer that ticket.
:::

## What you need to know

### How the terms nest

The main terms form a set of nested circles. Each inner circle is a special case of the one around it.

- **Artificial intelligence (AI)** is the widest term. It covers any technique that lets a machine perform tasks that normally need human intelligence: recognizing speech, spotting objects in a photo, making a recommendation, planning a route. A hand-written rules engine can be called AI too.
- **Machine learning (ML)** is a subset of AI. Instead of a person writing every rule, a model **learns patterns from data**. You show it thousands of past card payments marked fraud or not fraud, and it learns what fraud tends to look like.
- **Deep learning** is a subset of ML that uses **neural networks** with many layers. Each layer learns a more abstract feature than the one before. Deep learning powers modern **computer vision** (understanding images and video) and **natural language processing (NLP)** (understanding and producing human language).
- **Generative AI (GenAI)** is deep learning used to **create new content**: text, images, audio, video or code. **Large language models (LLMs)** are generative models for text. They are trained on very large amounts of data and can answer questions, summarize and write.
- **Agentic AI** builds on GenAI. An **agent** uses a model to plan steps toward a goal, call tools or APIs, look at the results and decide what to do next, with some autonomy.

Applied to the director's ticket: the fraud score is classic ML. The reply drafter is GenAI. The card-limit assistant is agentic AI, and it needs the strictest controls because it takes actions, not just produces text.

### Model, algorithm, training and inference

- An **algorithm** is the learning method, such as linear regression, a decision tree or a neural network architecture.
- A **model** is what you get after you run that algorithm on training data. It is a file of learned parameters that can make predictions.
- **Training** is the process of building the model from data. It is usually expensive and done occasionally.
- **Inference** is using the trained model on new data to get a prediction or a generated answer. It happens every time a user sends a request.

A common exam trap is to treat inference as training. Inference never changes the model; it only uses it.

### Fit, bias and fairness

- **Overfitting**: the model does very well on training data but poorly on new data. It memorized noise instead of learning the general pattern. Signs: high training accuracy, low validation accuracy.
- **Underfitting**: the model does poorly on both training and new data. It is too simple, or it was not trained enough.
- A **good fit** sits between the two: it generalizes to data it has not seen.
- **Bias** has two meanings. In statistics it is systematic error, often linked to underfitting. In responsible AI it means unfair treatment of a group of people. **Fairness** means outcomes do not disadvantage a group without a valid reason.

### Types of data

| Data type | Example in the bank | Notes |
|---|---|---|
| Labeled | Past payments tagged fraud or not fraud | Needed for supervised learning |
| Unlabeled | Raw customer transaction history | Used for clustering and pre-training |
| Structured / tabular | Rows and columns in a payments table | Classic ML handles this well |
| Time series | Daily cash withdrawals per ATM | Order in time matters, used for forecasting |
| Unstructured: text | Customer emails, chat logs | NLP and LLMs |
| Unstructured: image | Scanned cheques, ID photos | Computer vision |

### Types of learning

- **Supervised learning** learns from labeled examples. The fraud model is supervised: each training row has the right answer.
- **Unsupervised learning** finds structure in unlabeled data, such as grouping customers into segments by spending pattern, or flagging unusual records.
- **Reinforcement learning** learns by trial and error. An agent takes actions in an environment and receives rewards or penalties, and learns a policy that earns the most reward over time. Robots, games and some recommendation systems use it. A related idea, reinforcement learning from human feedback, is used to align LLMs with human preferences.

### Four ways to run inference

Amazon SageMaker AI documents four main deployment options. The exam lists the same four.

| Option | How it works | Fits when |
|---|---|---|
| Real-time inference | A persistent endpoint answers each request in milliseconds | Steady traffic, low latency needed (fraud check at the till) |
| Serverless inference | AWS provisions and scales compute for you, scales to zero when idle | Intermittent or unpredictable traffic that can tolerate a cold start |
| Asynchronous inference | Requests are queued, results land in Amazon S3 later | Large payloads or long processing times, near real-time not required |
| Batch transform | Runs the model over a whole dataset, no persistent endpoint | Scoring millions of records overnight |

## How it works in practice

The cloud team answers the director's ticket with a short classification and a deployment plan for each project.

```text
Ticket CHG-4471: classify AI requests

1. Card fraud score
   Category: machine learning (supervised, binary classification)
   Data: labeled, tabular (amount, merchant, country, time)
   Inference: real-time endpoint, target under 100 ms per call
   Retrain: monthly, on the last 12 months of labeled payments

2. Email reply drafter
   Category: generative AI (LLM)
   Data: unstructured text (customer email + policy documents)
   Inference: on-demand calls to a foundation model, human approves each draft
   Risk: hallucinated policy details -> ground answers in policy docs

3. Card limit assistant
   Category: agentic AI (LLM + tools)
   Tools: read account, change limit API
   Control: limit change needs a human approval step
   Inference: on-demand, plus audit log of every tool call

4. Nightly churn list (extra request from marketing)
   Category: machine learning (supervised)
   Inference: batch transform over all customers, results to S3 at 02:00
```

### Why each inference choice

The fraud score must answer while the card terminal waits, and traffic is steady all day, so a real-time endpoint is the natural fit. The churn list does not need answers within seconds. Running it as a batch job avoids paying for an endpoint that sits idle 23 hours a day. If marketing later wants on-demand scoring a few times a day, serverless inference would avoid idle cost while still answering individual requests. If the team ever scores large scanned documents that take minutes each, asynchronous inference would let the caller submit the job and pick up the result from Amazon S3 later.

### Explaining it to the director

The team adds one line to the reply: all three projects are AI. Two use machine learning in some form. Only the second and third are generative, and only the third acts on its own. That ordering also follows risk: the more autonomy, the more controls.

### Worked example: frame each request as an operating decision

The director's three requests differ in what happens after an output is produced. For the fraud score, identify the input available at checkout, the decision deadline, and the outcome label the bank can later confirm. A model that arrives after the till decision is operationally unfit even if its offline score looks strong. For the email draft, identify which policy documents may be supplied as context and what review the agent performs before sending. For the card-limit request, list each proposed tool action, its authorization boundary, and the approval that must occur before a financial change. These details turn broad labels into a production description: data, inference timing, responsible owner, and consequence of error. The same model type can have different risk when it is only advisory or when a system can act on its output. Ask the team to record how it will evaluate quality on data not used for training and how it can identify a failure after launch. A vocabulary answer is useful only when it predicts the system's behavior and operating controls.

:::predict The bank requests a card fraud score during checkout, an email reply draft for agent approval, and an assistant that can change card limits after chat; how should the cloud team classify and constrain them?
Classify the fraud score as supervised ML for a low-latency prediction, the reply draft as GenAI with human review, and the limit-changing assistant as agentic AI. Require an approval gate and an audit record for every proposed limit change because the assistant can invoke an action tool.
:::

:::warning Common pitfalls
- **Calling every AI project "GenAI".** A fraud score or demand forecast is classic ML. GenAI is about creating content.
- **Mixing up training and inference.** Training builds the model; inference uses it. Cost and scaling decisions differ for each.
- **Choosing a real-time endpoint for nightly jobs.** Batch transform scores a whole dataset with no endpoint left running.
- **Expecting serverless inference to have no cold start.** It scales to zero, so the first request after idle time can be slower.
- **Using unlabeled data for a supervised task.** Supervised learning needs the correct answer in each training example. Without labels, you need labeling first or an unsupervised method.
- **Reading high training accuracy as success.** Check performance on held-out data to catch overfitting.
:::

:::exam-lens Exam focus
- Place AI, ML, deep learning, GenAI and agentic AI in the right order and tell them apart from a short description.
- Define model, algorithm, training, inference, overfitting, underfitting, bias and fairness.
- Classify data as labeled or unlabeled, structured or unstructured, and recognize tabular, time-series, image and text data.
- Match a problem to supervised, unsupervised or reinforcement learning.
- Pick real-time, serverless, asynchronous or batch inference from latency, traffic and payload size.
:::

## Summary

- AI contains ML, ML contains deep learning, and GenAI and agentic AI are built on deep learning.
- A model is the trained result of an algorithm; inference is using it on new data.
- Overfitting memorizes training data; underfitting is too simple; aim for a model that generalizes.
- Supervised learning needs labels, unsupervised finds structure, reinforcement learns from rewards.
- Real-time for steady low latency, serverless for spiky traffic, asynchronous for large or slow jobs, batch for whole datasets.
