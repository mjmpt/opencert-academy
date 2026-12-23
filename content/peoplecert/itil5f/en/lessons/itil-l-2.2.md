---
id: itil-l-2.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-2.2]
lang: en
title: "Internal and external factors across the dimensions"
summary: "Analyse internal and external factors that influence the four dimensions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["four dimensions", "Organizations and People"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Banking Evening-Support Planning Review
A regional bank wants to launch extended evening support for small-business accounts after a rival introduced instant mobile onboarding. Internally, the bank faces evening staffing shortages, legacy identity-verification screens, and a risk policy written strictly for branch business hours. Externally, new banking regulations apply to small firms, a core software vendor raised annual fees by 18%, and business owners now expect mobile-first service. Before funding the rollout, leadership must separate **internal factors** from **external factors** and map each pressure directly to the **four dimensions**.
:::

## Separating internal factors from external factors

The four dimensions do not operate inside a vacuum. Both internal constraints and external forces (often scanned via **PESTLE**: Political, Economic, Social, Technological, Legal, and Environmental factors) continuously reshape cost, risk, and service design.

| Classification | Origin and control | Bank scenario examples | Correct management response |
|---|---|---|---|
| **Internal factor** | Originates inside the organization; controllable by an accountable internal owner (even when politically slow to change) | Evening staffing shortages, legacy identity checks, branch-hours risk policy | Assign an internal owner, fund a concrete change or workaround, and track completion |
| **External factor** | Presses from outside the organization; cannot be commanded directly | New small-business regulation, competitor onboarding launch, vendor 18% fee increase, mobile expectations | Adapt service design, renegotiate partner terms, hedge capacity, or adjust scope |

Watch for one subtle classification boundary: **separate the external trigger from the internal response**. A vendor price rise or new banking statute is an **external factor**; redesigning internal approval steps or shifting staffing rotas to absorb it is an **internal response** with a named internal owner.

## Mapping factors onto the four dimensions

Listing external trends on a slide deck achieves nothing until every pressure is mapped to the specific dimension(s) and outcome measure it threatens:

| Factor | Origin | Primary dimension pressured | Funded internal decision |
|---|---|---|---|
| Evening staff shortage | Internal | **Organizations and People** | Fund rotating evening cover and cross-train branch specialists |
| Legacy identity verification | Internal | **Information and Technology** | Automate evening identity API check so calls do not stall |
| Branch-hours risk policy | Internal | **Value Streams and Processes** | Update risk approval rules for extended-hours thresholds |
| New small-business regulation | External (Legal) | **Value Streams and Processes** + **Organizations and People** | Embed mandatory compliance prompts into onboarding scripts |
| Core vendor 18% price increase | External (Economic) | **Partners and Suppliers** | Review contract tiers, trim unused modules, negotiate multi-year cap |
| Competitor mobile-first launch | External (Social / Tech) | **Value Streams and Processes** + **Information and Technology** | Prioritize mobile onboarding speed and clear status feedback |

## Keeping a living factor register instead of a one-off workshop

External markets, regulations, and labor conditions shift every quarter. A PESTLE poster created once during project kick-off goes stale within months and leaves teams reacting in crisis mode.

Mature governance maintains a lightweight **factor register** tied to quarterly planning:
- Each material factor names its **origin** (internal vs external), **evidence date** (regulatory notice, vendor letter), and **pressured dimension**.
- Each factor has a **monitoring owner** and a **review trigger** (for example, vendor renewal minus 120 days or regulatory draft publication).
- Factors that cannot be changed immediately carry an explicit **contingency or risk-acceptance record** rather than silent hope.

```text
Evening banking factor register excerpt:
- Internal owned:  staffing cover (Ops Lead), legacy ID check (Tech Lead), policy hours (Risk Lead)
- External tracked: regulatory notice (Legal, Q3 review), vendor renewal +18% (Vendor Mgr, T-120d)
- Rule:            launch date is gated until internal responses for all four dimensions are funded
```

:::predict Predict before checking: an operations manager says "our outdated branch-hours risk policy is an external constraint we cannot change before launching evening banking." How should the planning lead classify that policy?
**As an internal factor.** Even when an internal policy feels slow or politically rigid, it is authored and governed inside the organization, meaning an internal risk owner can review, amend, or grant scoped exceptions for evening operations (unlike an external statute authored by regulators).
:::

:::warning Factor-analysis pitfalls in governance reviews
- **Labeling difficult internal habits as "external"**: legacy systems and old internal policies have internal owners who can change them.
- **Treating regulation or market pricing as controllable**: organizations adapt to external factors through owned internal responses; they do not command regulators or competitors.
- **Listing PESTLE trends without dimension impact**: unmapped trends produce commentary instead of concrete staffing, workflow, tech, or supplier decisions.
- **Scanning the environment only once at launch**: without a recurring review trigger, regulatory and supplier shifts arrive as emergencies.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-2.2 checkpoints
- Classify factors accurately as **internal** (controllable inside the organization) versus **external** (PESTLE forces pressing from outside).
- Distinguish an **external factor** (such as a supplier price hike or new law) from the **internal response** (redesigning workflows, funding staff, renegotiating terms).
- Prefer answers that map every significant factor directly to affected **four dimensions**, an accountable owner, and a recurring review cadence.
:::
