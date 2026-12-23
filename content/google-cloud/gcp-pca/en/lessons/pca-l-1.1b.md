---
id: pca-l-1.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.1]
lang: en
title: "Reading a case study like an architect"
summary: "How to work through the case studies used in the exam: extracting business and technical requirements, constraints and existing environments, and mapping them to Google Cloud services and design choices."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework
    title: "Google Cloud Well-Architected Framework"
    checked: 2026-11-24
    expect: ["well-architected framework"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: reliability pillar"
    checked: 2026-11-24
    expect: ["reliability"]
  - url: https://cloud.google.com/architecture/framework/security
    title: "Well-Architected Framework: security pillar"
    checked: 2026-11-24
    expect: ["security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Board review tests case-study constraints under tight timelines
A candidate opens the exam and sees a split screen: on one side a two-page description of a fictitious company, on the other a question such as "Which storage option best meets the company's requirements for patient records?" Google states that each exam includes two case studies and that case study questions make up 20 to 30 percent of the exam. The four case studies (Altostrat Media, Cymbal Retail, EHR Healthcare and KnightMotives Automotive) are published in the exam guide, so you can study them in advance. The skill being tested is not memorizing the text but reading it the way an architect reads a customer brief.
:::

## Extract functional, technical, and business clues from case studies

### The structure of a case study

Case studies usually describe:

- **Company overview**: industry, size, markets, what makes the business special.
- **Solution concept**: what the company wants to do (for example use generative AI to personalize content, modernize retail operations, or move a healthcare platform to the cloud).
- **Existing technical environment**: data centers, databases, applications, networks, current cloud use.
- **Business requirements**: growth, cost, time to market, customer experience, compliance.
- **Technical requirements**: availability, latency, scalability, security, integration, data handling.
- **Executive statement**: the CEO's or CTO's view, which often reveals the real priority.

### Extracting requirements

Read each case study with a notepad and build a table: requirement, type (business or technical), source sentence, and the design implication. Words that matter:

| Phrase in the text | Likely implication |
|---|---|
| "Reduce operational overhead", "small IT team" | Managed and serverless services (Cloud Run, GKE Autopilot, Cloud SQL, BigQuery) |
| "Global users", "low latency worldwide" | Global load balancing, CDN, multi-region data where needed |
| "Regulated data", "health records", "privacy laws" | Data residency, CMEK, VPC Service Controls, audit logging, access controls |
| "Legacy applications that cannot change" | Rehost to Compute Engine or Google Cloud VMware Engine first |
| "Seasonal peaks" | Autoscaling, managed instance groups, serverless, capacity planning |
| "Use generative AI", "agents" | Gemini models through Gemini Enterprise Agent Platform, Model Garden, grounding with company data, Model Armor |
| "Analytics on large datasets" | BigQuery, Dataflow, Pub/Sub |
| "Must keep running if a region fails" | Multi-region design with tested failover |

### Constraints and existing environment

Constraints narrow the options: existing licenses, contracts with data centers, skills of the team, required on-premises systems, budget limits and deadlines. The existing environment tells you what must integrate or migrate, and often which migration path is realistic (rehost first, modernize later).

### Using the Well-Architected Framework as a checklist

For each case study, walk through the framework pillars: operational excellence (how it will be run), security (identity, data protection, compliance), reliability (availability and recovery), cost optimization, performance optimization and sustainability. A good answer satisfies the stated requirements without violating any pillar the text emphasizes.

### Answering case study questions

1. Read the question first, then find the relevant requirement in the case study.
2. Eliminate options that break an explicit requirement (wrong region, unmanaged when "minimize operations" is stated, no encryption control when compliance needs it).
3. Among the remaining options, choose the one that is most managed, simplest and most aligned with the stated priorities.
4. Watch for options that are technically possible but excessive (multi-region everything when the text asks for cost savings).

### Building a requirement map per case study

Before the exam, prepare a one-page map for each of the four published case studies: the company's main goal, its three to five most important requirements, its constraints, the systems it has today and a sketch of a target architecture. Note the phrases you expect to drive answers, such as a data residency rule or a small team. During the exam, you then only need to confirm details in the split screen instead of reading from scratch, which saves several minutes per case study and reduces the risk of missing a requirement hidden in the middle of a paragraph.

Practice with the map: for each requirement, write down one wrong answer that would be tempting and why it fails. This trains the elimination step that most case study questions depend on.

```oca-lab
{
  "id": "pca-l-1-1b-case-tradeoff",
  "type": "branch",
  "title": "Select the right architecture tradeoff for a case study",
  "prompt": "A retail case study requires rapid expansion into two new continents, strong transactional inventory consistency, and minimal ops staff.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "start": "db",
  "nodes": {
    "db": {
      "prompt": "Which database choice satisfies global strong consistency with minimal ops toil?",
      "choices": [
        {
          "label": "Cloud Spanner with multi-region configuration",
          "next": "compute",
          "verdict": "best",
          "outcome": "Global ACID consistency and horizontal scale with managed operations",
          "explain": "Spanner matches global relational consistency and low-ops requirements."
        },
        {
          "label": "Self-managed PostgreSQL VMs with manual replication",
          "verdict": "avoid",
          "outcome": "High operational burden and split-brain failover risk",
          "explain": "Self-managed VMs contradict the minimal ops staff requirement."
        }
      ]
    },
    "compute": {
      "prompt": "Stateless checkout APIs see sharp seasonal bursts. Which runtime minimizes ops overhead?",
      "choices": [
        {
          "label": "Cloud Run behind a global external Application Load Balancer",
          "verdict": "best",
          "outcome": "Automatic scaling to zero and low operational effort",
          "explain": "Serverless containers fit bursty stateless APIs with minimal ops."
        },
        {
          "label": "Static Compute Engine VMs sized for peak holiday traffic",
          "verdict": "avoid",
          "outcome": "Wastes budget year-round and increases patching effort",
          "explain": "Over-provisioned static VMs violate cost and low-ops goals."
        }
      ]
    }
  }
}
```

## Trace constraints directly to Google Cloud design choices

Take a short invented case in the same style (not one of Google's): "TerraFresh, a meal-kit company, runs its order system on two on-premises servers with MySQL. Marketing wants recommendations based on purchase history. The IT team has four people. Orders spike before holidays. Customer data must stay in the EU."

The architect's extraction:

| Requirement | Type | Design implication |
|---|---|---|
| Four-person IT team | Business / constraint | Prefer managed services |
| Holiday spikes | Technical | Autoscaling compute, managed database with read replicas |
| EU data residency | Compliance | EU regions only; organization policy to restrict resource locations |
| Recommendations from history | Business | BigQuery for analytics, a recommendation model or Gemini-based personalization |
| Existing MySQL | Existing environment | Migrate to Cloud SQL for MySQL with Database Migration Service |

A possible design: the web and API tier on Cloud Run in `europe-west1`, Cloud SQL for MySQL with high availability, order events published to Pub/Sub and loaded into BigQuery, recommendations computed in BigQuery and served through the API, and an organization policy that restricts resource locations to EU regions:

```bash
gcloud resource-manager org-policies allow \
  constraints/gcp.resourceLocations in:eu-locations \
  --organization=123456789012
```

A question such as "TerraFresh wants to reduce the effort of patching database servers. What should they do?" is then easy to answer: migrate to Cloud SQL, not to MySQL on Compute Engine.

Read every bullet of the technical and business requirements section twice. Words like 'no downtime,' 'strict data residency,' or 'existing mainframe' eliminate otherwise attractive answer choices immediately.

:::predict When a case study asks for rapid expansion into new regions with minimal ops staff, which trade-off matters most?
Managed and serverless services (Cloud Run, GKE Autopilot, Spanner, BigQuery) minimize operational toil compared with self-managed VMs.
:::

:::warning Avoid proposing a generic reference diagram that ignores case-study facts
- **Answering from general knowledge instead of the case text.** The case study states priorities; use them.
- **Missing the executive statement.** It often decides between two reasonable options.
- **Over-engineering.** Multi-region and custom solutions are wrong when the text stresses cost or simplicity.
- **Ignoring the existing environment.** A legacy app that "cannot be modified" rules out refactoring answers.
- **Forgetting compliance words.** "Health", "children", "card data" and "sovereignty" change storage, location and access designs.
- **Not studying the published case studies in advance.** You lose time reading them for the first time during the exam.
:::

:::exam-lens Read exam case studies for exact phrases that eliminate distractors
- Extract business requirements, technical requirements and constraints from case studies.
- Map key phrases to Google Cloud design choices.
- Use the Well-Architected Framework pillars as a checklist for answers.
- Eliminate options that break explicit requirements and prefer the simplest managed solution that fits.

Key takeaways:

- Case studies describe the company, the solution concept, the current environment and requirements.
- Turn each sentence into a requirement and a design implication.
- Constraints and the existing environment narrow realistic options.
- The Well-Architected Framework helps check each answer.
- Study the four published case studies before the exam.
:::
