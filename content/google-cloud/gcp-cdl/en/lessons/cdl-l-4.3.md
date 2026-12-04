---
id: cdl-l-4.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.3]
lang: en
title: "The business value of APIs and Apigee API Management"
summary: "What an API is, how organizations create new business by exposing and monetizing public APIs, and what Apigee API Management adds in security, control and insight."
origin: ai-draft
sources:
  - url: https://cloud.google.com/apigee/docs/api-platform/get-started/what-apigee
    title: "What is Apigee? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apigee", "proxy", "analytics"]
  - url: https://cloud.google.com/apigee/docs/api-platform/monetization/overview
    title: "Apigee monetization overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["monetization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A national weather service company sells forecasts to TV stations by emailing files every morning. Airlines, farms and delivery apps keep asking for live forecast data inside their own systems. The sales director wants to charge by usage, the security team is worried about scrapers and abuse, and engineering fears that partners will hit the forecast database directly and slow it down. The product manager writes the goal: "Turn forecasts into a product that partners plug into, safely, and that earns money per call."

## What you need to know

### What an API is

An **application programming interface (API)** is a defined way for one piece of software to request data or actions from another. The API states what you can ask for, how to ask, and what comes back. A delivery app might send `GET /forecast?lat=..&lon=..` and receive the next 24 hours of weather as JSON.

The API hides the internal systems. Partners do not need to know which database or service produces the forecast. That separation lets the provider change its back end without breaking partners, as long as the API contract stays the same.

### Why APIs create business value

APIs turn internal capabilities into products and connections:

- **New revenue**: charge partners for access, per call or by subscription. This is **API monetization**.
- **New channels and partners**: other companies build your service into their apps, reaching customers you could not reach alone.
- **Faster internal delivery**: teams reuse existing APIs instead of building the same integration again.
- **Ecosystems**: a public API can attract developers who build products on your platform.
- **Modernization**: APIs can wrap legacy systems so new apps use them without changes to the old code.

Banks expose payment APIs, retailers expose product catalogs to marketplaces, and logistics firms expose tracking. In each case the API is how the business plugs into others.

### Why APIs need management

Opening an API to the world raises questions. Who is calling? How many calls may they make? What happens if a partner sends too much traffic? How do you bill? How do developers learn to use it? An **API management platform** answers these questions in one place.

### Apigee API Management

**Apigee** is Google Cloud's API management platform. It sits between API consumers and your back-end services as an **API proxy**, so you can add control without changing the back end. Key capabilities:

- **Security**: authenticate callers with API keys or OAuth tokens, block threats and protect back ends.
- **Traffic management**: rate limits, quotas and spike arrest so one partner cannot overwhelm the system; caching to reduce back-end load.
- **Analytics**: see who calls which APIs, how often, how fast and with what errors.
- **Developer portal**: a site where partners discover APIs, read documentation, get keys and test calls.
- **Monetization**: define rate plans and bill developers for API usage.
- **Mediation and versioning**: transform requests and responses, and run several API versions side by side.

| Without API management | With Apigee |
|---|---|
| Partners connect to back ends directly | Partners call a managed API proxy |
| No limit per partner | Quotas and rate limits per app or plan |
| Manual onboarding by email | Self-service developer portal |
| Billing done by hand | Monetization rate plans |
| Little insight into use | Analytics dashboards on traffic and errors |

### Public, partner and private APIs

Not every API is open to the world. Organizations usually run three kinds:

- **Private (internal) APIs** connect the organization's own systems and teams. They speed up reuse.
- **Partner APIs** are shared with selected business partners under an agreement, such as a supplier checking stock levels.
- **Public APIs** are open to outside developers, often with self-service sign-up, and may be monetized.

The same management platform can govern all three, with different security and limits for each audience.

### Monetization models

Common ways to earn money from APIs include pay per call, tiered subscription plans with a quota of calls per month, revenue sharing with partners who sell through the API, and freemium plans that give a small free quota to attract developers. The right model depends on how partners get value from the data. A free tier lowers the barrier to trying the API; paid tiers capture value from heavy users.

### APIs and AI agents

AI agents act by calling tools, and most tools are APIs. An organization with well-documented, secured and managed APIs can let its own agents, and partners' agents, use its services safely. Managing those APIs with the same controls (keys, quotas, analytics) matters even more when the caller is an automated agent.

## How it works in practice

The product manager designs the forecast API product in Apigee.

```text
API product: forecast-api
  Proxy base path: /v1/forecast  -> back end: forecast service (internal)
  Security: API key per partner app; OAuth for premium plan
  Traffic:
    free plan     1,000 calls/day, spike arrest 10/sec
    pro plan      100,000 calls/day
    premium plan  custom, cached responses 5 min
  Monetization: pro and premium billed per 1,000 calls
  Developer portal: docs, sample code, sign-up, keys
  Analytics: calls by partner, latency, error rate, top endpoints
```

### Launch week

An agriculture app signs up on the developer portal, gets a free key and tests the API in an afternoon. A large airline moves to the premium plan. When a scraper starts calling 500 times a second with a free key, spike arrest blocks it and the forecast database never notices. Analytics show which endpoints partners use most, so the team knows where to invest.

### The business result

Forecasts that used to be emailed files are now a product with usage-based revenue. New partners onboard themselves. The back end is protected, and the company knows exactly how its data is used.

## Common pitfalls

- **Exposing back ends directly to partners.** Put an API management layer in front for security and limits.
- **Treating APIs as only a technical concern.** APIs are products with customers, pricing and roadmaps.
- **No quotas per consumer.** One partner's spike can slow everyone down.
- **Skipping the developer experience.** Without good docs and a portal, partners do not adopt the API.
- **Breaking the contract.** Change APIs through versioning so existing partners keep working.

## Exam focus

- Define an API and explain how it separates consumers from back-end systems.
- Describe how exposing and monetizing public APIs creates new business opportunities.
- Describe the business value of Apigee: security, traffic control, analytics, developer portal and monetization.

## Summary

- An API is a contract for how software asks another system for data or actions.
- APIs open new revenue, partners and ecosystems, and speed up internal reuse.
- API management adds security, limits, analytics, onboarding and billing.
- Apigee is Google Cloud's API management platform, acting as a proxy in front of back ends.
- Monetization turns API usage into revenue through rate plans.
