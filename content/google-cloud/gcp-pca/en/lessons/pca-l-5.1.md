---
id: pca-l-5.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-5.1]
lang: en
title: "Advising teams on deployment, API management and testing"
summary: "How architects guide development and operations teams through deployment: application and infrastructure deployment patterns, API management best practices with Apigee, testing frameworks for load, unit and integration tests, and Gemini Cloud Assist in delivery."
origin: ai-draft
sources:
  - url: https://cloud.google.com/apigee/docs/api-platform/get-started/what-apigee
    title: "What is Apigee?"
    checked: 2026-11-24
    expect: ["apigee"]
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview"
    checked: 2026-11-24
    expect: ["cloud deploy"]
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-11-24
    expect: ["cloud build"]
  - url: https://cloud.google.com/gemini/docs/cloud-assist/overview
    title: "Gemini Cloud Assist overview"
    checked: 2026-11-24
    expect: ["gemini cloud assist"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief API rollout adds Apigee rate limiting and staged integration tests
A bank's architecture team has approved a new open banking platform: account and payment APIs for licensed third-party apps, running on GKE and Cloud Run. Now four delivery teams must build and deploy it in six months. They ask practical questions: how should we deploy without downtime, how do we publish APIs to partners safely, what tests are enough before go-live, and can AI tools help us? The architect's job in this phase is to advise, set standards and remove blockers, not to write all the code.
:::

## Guide development teams on deployment, APIs, and test strategies

### Advising rather than dictating

During implementation, the architect provides reference architectures and templates, reviews designs and pull requests for key decisions, answers questions quickly, and checks that what is built matches the approved design (or that deviations are recorded). Good advice is concrete: an example pipeline, a Terraform module, a sample policy, a checklist.

### Deployment patterns

| Pattern | How | Fits |
|---|---|---|
| Rolling update | Replace instances gradually | Stateless services with backward-compatible changes |
| Blue-green | Run new version alongside old, switch traffic | Fast rollback, needs double capacity briefly |
| Canary | Send a small share of traffic to the new version, then increase | Risky changes, measure with SLOs |
| Feature flags | Deploy code dark, enable for users later | Separate deployment from release |
| Infrastructure changes | Plan, review, apply through pipelines; change sets small | All infrastructure |

On Google Cloud: Cloud Run revisions with traffic splitting, GKE rollouts and Gateway traffic splitting, managed instance group canary updates, and **Cloud Deploy** to orchestrate promotion, canaries, verification and rollback. Database schema changes must be backward compatible during canary or blue-green deployments (expand first, then contract).

### API management best practices

**Apigee** is Google Cloud's API management platform. Best practices:

- **Design first**: define APIs in OpenAPI before coding; review for consistency.
- **Security**: OAuth 2.0 and OpenID Connect for partner apps, mTLS where required, API keys only for identification, threat protection policies (JSON and XML threats, spike arrest).
- **Traffic management**: quotas per app or product, spike arrest, caching of safe responses.
- **Products**: bundle APIs into **API products** with plans; partners subscribe through a **developer portal**.
- **Versioning**: clear version strategy (path or header), deprecation notices and sunset dates.
- **Analytics and monitoring**: track usage, latency and errors per partner.
- **Mediation**: transform protocols or payloads at the proxy without changing backends.

### Testing frameworks

- **Unit tests** in each service, run on every commit.
- **Integration tests** with **emulators** (Pub/Sub, Firestore, Bigtable, Spanner) or test projects, so tests do not hit production.
- **Contract tests** between API providers and consumers.
- **Load tests** that simulate realistic traffic (open-source tools running on GKE or Compute Engine), with targets from the non-functional requirements.
- **Security tests**: dependency scanning, static analysis, dynamic scans of test environments, penetration tests before go-live.
- **Chaos and failure tests** in staging (see the reliability lesson).

### Data and system migration tooling

When implementation includes moving data, advise on the tools: Database Migration Service for databases, Datastream for change data capture, Storage Transfer Service for objects, and Migration Center for planning.

### Gemini Cloud Assist and AI in delivery

Gemini Cloud Assist can help teams generate and explain configurations, troubleshoot deployments and summarize logs; Gemini Code Assist helps developers write and review code. Advise teams to treat AI output like a colleague's suggestion: review it, test it, and never paste secrets into prompts.

### Architecture decision records during delivery

Implementation raises questions the design did not answer. Record each significant decision in a short architecture decision record: the context, the options, the decision, its consequences and its status. Keep the records in the repository next to the code, so new engineers learn why the system looks the way it does and reviewers can check new changes against earlier decisions.

## Enforce versioning, quotas, and contract tests before cutover

The architect's advice package for the open banking teams:

1. **Reference service template**: a repository template with a Dockerfile, Cloud Build configuration, Cloud Deploy pipeline with canary for production, structured logging, health endpoints and an SLO definition.
2. **API standards**: OpenAPI style guide; all external APIs published through Apigee with OAuth 2.0 client credentials and consent flows, mTLS for licensed partners, quotas per partner app, and versioning in the path (`/v1/`).
3. **Apigee proxy policies** for the payments API (excerpt):

```xml
<ProxyEndpoint name="default">
  <PreFlow>
    <Request>
      <Step><Name>VerifyAccessToken</Name></Step>
      <Step><Name>SpikeArrest-100ps</Name></Step>
      <Step><Name>Quota-PerApp</Name></Step>
      <Step><Name>JSONThreatProtection</Name></Step>
    </Request>
  </PreFlow>
</ProxyEndpoint>
```

4. **Test gates**: unit and integration tests with the Pub/Sub and Spanner emulators in CI; contract tests between account and payment services; a load test at three times the expected peak before go-live; a penetration test by an external firm.
5. **Office hours** twice a week where teams bring design questions; decisions go into architecture decision records.

Go-live happens on schedule, and the first production canary of the payments API is rolled back automatically when error rates rise, without customer impact.

### Common review checklist

When reviewing a team's implementation, check: identity (service accounts, no keys), networking (private where possible, correct ingress), secrets (Secret Manager), observability (logs, metrics, traces, SLOs), deployment (pipeline, canary, rollback), data (backups, retention, residency), cost (labels, budgets) and documentation (runbooks). A short, consistent checklist catches most issues early and makes reviews predictable for teams.

Standardize health endpoints, graceful shutdown hooks, and synthetic canary checks across services so rollouts detect regressions within seconds.

:::predict What role does an API management platform like Apigee play in enterprise microservice rollouts?
It centralizes authentication, rate limiting, quota enforcement, analytics, and version lifecycle across internal and partner APIs.
:::

:::warning Avoid launching breaking API changes without versioning and deprecation windows
- **Advice only in meetings.** Teams forget. Provide templates, examples and written standards.
- **Deploying straight to 100 percent.** Bugs reach every user. Use canaries with automatic verification.
- **Exposing backend services directly to partners.** No quotas or analytics. Use Apigee.
- **Breaking schema changes during gradual rollouts.** Old and new versions run together. Expand, migrate, then contract.
- **Tests against production services.** Risky and flaky. Use emulators and test projects.
- **Unreviewed AI-generated code or config.** It can introduce bugs or insecure settings. Review and test it.

- **No owner for shared templates.** Reference templates go stale and teams copy old versions. Give the platform team ownership and version the templates.
:::

:::exam-lens Coach teams on testable deployments and API gateway governance
- Advise on rolling, blue-green, canary and feature-flag deployments, and use Cloud Deploy.
- Apply API management best practices with Apigee: security, quotas, products, versioning, analytics.
- Recommend testing frameworks and emulators for unit, integration, contract and load testing.
- Recommend migration tooling and responsible use of Gemini Cloud Assist.

Key takeaways:

- Architects guide implementation with templates, standards and fast answers.
- Gradual deployments with verification reduce release risk.
- Apigee secures, controls and measures APIs for partners.
- Test at several levels, with emulators and load tests before go-live.
- AI assistants help delivery, with human review.
:::
