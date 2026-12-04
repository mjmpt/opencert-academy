---
id: cdl-l-1.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.1]
lang: en
title: "Why the cloud changes how businesses work"
summary: "Key terms (cloud, agentic AI, infrastructure, digital transformation, open source, open standard), the benefits that drive a move, the hurdles and risks, and what sets Google Cloud apart."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/learn/what-is-digital-transformation
    title: "What is digital transformation? (Google Cloud)"
    checked: 2026-11-24
    expect: ["digital transformation"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional insurance company runs its claims system in a rented datacenter. The hardware lease ends in eighteen months. Every new product idea from the business takes a quarter to get servers. A competitor just launched a mobile claims app that settles small claims in a day, using AI to read photos of car damage. The board asks the IT director a direct question at the quarterly review: "Do we renew the datacenter lease, or do we move to the cloud, and what do we actually gain?"

The IT director needs to answer in business terms, not in server specifications. That is what this objective tests: you must explain why the cloud changes the way a business works, which words people use for it, what gets in the way, and why an organization might pick Google Cloud.

## What you need to know

### The core terms

- **Cloud** (cloud computing): on-demand access to computing resources over the internet, such as servers, storage, databases, networking, software and AI services. You rent capacity from a provider and pay for what you use, instead of buying and running hardware yourself.
- **Infrastructure**: the physical and virtual foundation that applications run on. Datacenters, servers, storage, networks, power and cooling. In the cloud, the provider owns and runs the physical layer, and you consume it as a service.
- **Digital transformation**: using modern digital technology to change how an organization works and delivers value to customers. It is more than moving servers. It changes processes, culture and products. A bank that lets customers open an account from a phone in five minutes has transformed a process, not just its hardware.
- **Agentic AI**: AI systems that can pursue a goal with some autonomy. An agent can plan steps, call tools and other systems, and act on the results, with human oversight. A claims agent could read a photo, check the policy, draft a decision and route edge cases to a human adjuster.
- **Open source**: software whose source code is published under a license that lets anyone use, study, change and share it. Kubernetes, TensorFlow and PostgreSQL are examples.
- **Open standard**: a publicly available specification that any vendor can implement, such as SQL, HTTP or the container image format. Open standards let products from different vendors work together.

### Why organizations move: the benefits

The exam guide lists the benefits people expect from the cloud. Learn them as a set, and be able to match each one to a business need.

| Benefit | What it means for the business |
|---|---|
| Scalability | Add or remove capacity in minutes when demand changes, such as a storm that triples claims |
| Cost-effectiveness | Pay for use instead of buying for peak; no idle hardware |
| Agility and speed | Teams try ideas in days because they do not wait for hardware |
| Flexibility | Choose from many services, regions and pricing models |
| Enhanced security | Use the provider's large security teams, encryption by default and managed controls |
| Global reach and high availability | Run close to customers in many regions and survive the loss of a zone |
| Data-driven insights | Combine data in one platform and analyze it at scale, including with AI |
| Strategic value and focus | Staff spend time on products customers see instead of on patching servers |

The last row matters most to executives. Running a datacenter is rarely what makes an insurer special. Settling claims faster is.

### Drivers and hurdles

**Drivers** are the forces that push an organization to change. Customers expect digital, instant service. Competitors and new entrants move fast. Data volumes grow and AI creates new possibilities. Hardware reaches end of life, and leases and support contracts end.

**Hurdles** are what slow change down. Common ones are:

- Skills gaps: staff know the old platform and not the new one.
- Legacy applications that are hard to move or change.
- Culture and fear of change, including worry about job roles.
- Unclear ownership of cloud costs, which leads to surprise bills.
- Security, compliance and data residency questions that nobody has answered yet.

### The risk of not adopting cloud

Doing nothing also has a cost. An organization that stays put may fall behind competitors who ship faster, spend capital on hardware that ages, find it harder to hire people who want modern tools, and miss the data and AI opportunities that need elastic computing. The exam may describe a company that delays and ask what the business risk is. The answer is usually lost competitiveness and agility, not a technical failure.

### Google Cloud's differentiators

The guide names several things that set Google Cloud apart:

- **World-leading AI**: Google's own models, such as Gemini, and decades of AI research.
- **Openness and interoperability**: support for open source (Kubernetes started at Google), open standards and multicloud products, so customers avoid lock-in.
- **AI Hypercomputer**: an integrated system of hardware (GPUs and Google TPUs), software and consumption models designed for AI workloads.
- **AI-ready data platform**: BigQuery and related services that bring data and AI together.
- **Security**: a secure-by-design infrastructure and services such as Google Threat Intelligence and Security Command Center.
- **Global network**: Google's private fiber network that connects its regions and edge locations.

## How it works in practice

The IT director writes a one-page board memo. It links each business goal to a cloud benefit and names the hurdles with an owner.

```text
Board memo: datacenter lease decision
Goal 1: launch a mobile claims app in 6 months
  Benefit: agility and speed (managed services, no hardware wait)
Goal 2: survive claim spikes after storms
  Benefit: scalability (scale out in minutes, scale back after)
Goal 3: use AI to assess photo claims
  Benefit: data-driven insights, Google AI models
Goal 4: stop buying hardware every 5 years
  Benefit: cost-effectiveness (pay per use, CapEx -> OpEx)
Hurdles and owners
  Skills gap        -> HR + IT: training plan, certifications
  Legacy mainframe  -> Architecture: retain for now, review in year 2
  Cost control      -> Finance: budgets and alerts from day one
  Data residency    -> Legal: confirm allowed regions
Recommendation: do not renew; migrate in phases over 18 months
```

### Talking to each audience

The same move looks different to each stakeholder. The CFO cares about predictable spend and the end of large hardware purchases. The head of claims cares about settling faster. The CISO cares about who can access customer data. A good cloud leader explains the benefit in each person's terms. That is the core skill the Cloud Digital Leader exam checks.

### Transformation is more than migration

Moving the claims system to virtual machines in Google Cloud saves some hardware cost. It does not change how fast claims are settled. The transformation happens when the insurer uses managed databases, analytics and AI to redesign the claims process itself. Keep that difference in mind: migration is a step, transformation is the outcome.

## Common pitfalls

- **Treating digital transformation as a hardware project.** Moving servers alone rarely changes how the business serves customers. Tie the move to a process or product change.
- **Mixing up open source and open standard.** Open source is published code you can change. An open standard is a published specification any vendor can implement.
- **Listing only cost as the benefit.** Savings are real but often smaller than the gains in speed, scale and insight. Executives respond to business outcomes.
- **Ignoring culture and skills.** Many cloud programs stall because people were not trained or did not trust the change. Plan for training and communication.
- **Assuming agentic AI means no humans.** Agents act with some autonomy, but organizations keep people in the loop for oversight and for decisions with high impact.

## Exam focus

- Define cloud, infrastructure, digital transformation, agentic AI, open source and open standard in plain words.
- Match a business need (spikes, speed, global customers, insight) to the cloud benefit that serves it.
- Recognize common drivers and hurdles, and the business risk of not adopting cloud.
- Name Google Cloud differentiators such as AI, openness, AI Hypercomputer, an AI-ready data platform, security and the global network.

## Summary

- Cloud computing is on-demand computing over the internet, paid for by use.
- Digital transformation changes processes and products; migration is only one step.
- Benefits include scalability, cost-effectiveness, agility, flexibility, security, global reach and insight.
- Hurdles include skills, legacy systems, culture, cost ownership and compliance questions.
- Not moving has its own risk: falling behind competitors.
- Google Cloud stands out for AI, openness, AI Hypercomputer, its data platform, security and its network.
