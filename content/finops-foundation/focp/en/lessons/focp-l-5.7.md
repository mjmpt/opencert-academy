---
id: focp-l-5.7
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-5.7]
lang: en
title: "Who Else Owns a Piece of This Bill"
summary: "How a FinOps practice coordinates with ITAM, ITFM, ITSM, security and the rest of the technology estate, and why renewal and exit ownership has to be assigned at signature."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/intersecting-disciplines/
    title: "Intersecting Disciplines (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "coordinating finops activities with other interconnected disciplines"
      - "define intersecting and shared data, resources, and terminology"
      - "renewal and exit ownership is undefined until the contract is close to expiring"
      - "allied personas are consulted regularly for decision making"
  - url: https://www.finops.org/framework/
    title: "FinOps Framework (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "teams need to collaborate"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The renewal nobody costed
Northwind Logistics signs a three-year renewal for a data platform on a Friday. Procurement runs the negotiation, the platform team signs the technical terms, and the FinOps lead reads about it in the following week's cost report. Two findings follow. The contract commits to a consumption floor that the current workload will not reach for another year. And the software asset records show 900 licensed seats against 640 active users, a discrepancy that the asset team raised six months ago in a meeting nobody from procurement attended. The audit committee asks a simple question: who owned the renewal decision, and when was that decided.
:::

## What this capability is and is not

Intersecting disciplines is about coordinating FinOps activities with other interconnected disciplines or allied personas that exist in the organization, and which manage related technology responsibilities that also contribute to organizational strategy and value. The framework lists ITAM, ITFM, sustainability and security among them.

The intention is narrow, and the framework says so plainly. This capability is not about defining how FinOps teams should perform those other disciplines. It provides a common set of activities so that FinOps can coordinate, cooperate and collaborate with other technology and IT management disciplines when they are in place. Not every organization has all of them, or any of them. In some organizations the FinOps team performs the software asset management functions itself, and in others there is no IT financial management team outside finance. The point is not to encourage adoption of those disciplines but to prepare FinOps teams to work with the ones that exist.

That framing matters for the Northwind audit question. Nobody needs to argue that FinOps should own software licensing. They need to establish who does, what data each team holds, and where the two meet.

The framework names the allied disciplines and what each manages. The table below adds the place where coordination usually breaks, drawn from what each discipline is responsible for.

| Discipline | What it manages | Where coordination breaks |
| --- | --- | --- |
| IT financial management (ITFM) | Reflective IT cost categorization | Two cost taxonomies, one for the general ledger and one for the cloud bill |
| IT asset management (ITAM) or software asset management (SAM) | Contractual value and risk over the lifecycle of software and hardware assets | Entitlement counts that never meet consumption data |
| IT service management (ITSM) | Delivery of IT services, with operational responsibility for some systems | Cost treated as an incident category rather than a service attribute |
| Security | The IT security posture, internally and externally | Controls proposed with no view of the cost of enforcing them |
| Enterprise architecture | Overall standards and technology strategy | Standards set before cost is compared across options |
| Platform engineering | Key portions of the IT infrastructure used to deliver value | Shared platform cost with no agreed consumption measure |
| DevOps or SRE organizations | Implementation, delivery or operations across application teams | Optimization work competing with reliability targets |
| Portfolio management | Logical groupings of applications in business portfolios | Investment decisions taken without total cost of ownership |

The framework's own example of good coordination is specific. At the walk level, allied personas are consulted regularly for decision making, and it cites a FinOps team that includes the software asset management team when suggesting bring your own license models, because of the well understood impact on existing contractual commitments with software publishers.

## Two sets of activities worth memorizing

The capability's functional activities come in two groups. The first is collaboration with allied personas: create a common understanding of organizational goals, align goals and objectives across intersecting disciplines, define team responsibilities, enablement and interaction including shared objectives across teams, and coordinate and confirm organizational responsibilities and expected outcomes with leadership.

The second is information and data coordination. Define intersecting and shared data, resources, and terminology to be used in coordination, with FOCUS named as an example. Establish key metadata, data access, data resolution, exchange format and data refresh cadence for information sharing or access. Define common decision making workflows, communication channels and cross-team notifications.

The second group is where most of the work sits, because shared terminology is a concrete deliverable. If the SAM team counts a seat as an entitlement and FinOps counts a seat as a monthly active user, the 900 against 640 conversation cannot be resolved by either team alone. If the sustainability team reports emissions by region and FinOps reports cost by cost center, the two cannot be joined without agreed metadata. The framework's guidance to understand the goals, actions and granular data used by any intersecting discipline is the practical version of this. To support real time decision making across the technology estate, FinOps teams need that understanding, not a summary.

## Ownership at signature

The framework devotes specific attention to where accountability sits in the life of a contract. Shifting left in intersecting disciplines means defining, at the point of signature, who owns the renewal, exit and consumption accountability decision later, rather than leaving it to whoever inherits the contract. At the walk level, renewal, exit and consumption accountability are assigned at signature, alongside procurement and finance. At the run level, they are monitored continuously against usage and entitlement data, triggering proactive renegotiation or exit before the contract anniversary.

Northwind sits at the crawl end of that scale. Renewal and exit ownership is undefined until the contract is close to expiring, which is exactly what happened on the Friday. A useful exercise is to take the next five contracts on the renewal calendar and write three names against each one: the person who owns the renewal decision, the person who owns the exit path, and the person accountable for consumption of what the contract buys. A name that does not exist is a finding.

:::warning Two reports, two answers, one budget owner
The trap in this capability is duplication. A FinOps team builds a cost taxonomy, the ITFM team keeps its own, the SAM team tracks entitlements in a vendor portal, and the platform team has its own chargeback spreadsheet. Every one of these is defensible in isolation and together they produce three answers to the question a budget owner actually asks. The framework's remedy is the data coordination activity: shared data, shared terminology, agreed metadata, exchange format and refresh cadence, plus common decision workflows and notification paths. Two smaller traps sit beside it. Do not treat the capability as a mandate to absorb another team's function; the framework is explicit that the purpose is coordination, not adoption. And do not wait for the renewal date to start the conversation, because by then the negotiation window has closed and the only remaining decision is how to absorb the cost.
:::

## How the relationship matures

The framework describes the maturity of the relationship rather than of the team, and it is worth reading as a set of signals.

At crawl, FinOps and the other teams may report into separate structures. Practitioners are aware of one another but each owns its own understanding of its area. Coordination happens only when required, and renewal and exit ownership is undefined until the contract is close to expiring.

At walk, the teams share a reporting structure. They share a view of usage and cost, and of how those costs are forecasted, budgeted, reported and charged back. Allied personas are consulted regularly for decision making, there is a shared understanding of organizational data related to cost, usage and business context, and renewal, exit and consumption accountability are assigned at signature alongside procurement and finance.

At run, the teams are integrated or operate within a single team. There is a common data repository for the management of cost, usage and context, so the organization can build an understanding of total cost of ownership and return on investment. A common toolset is used, and renewal, exit and consumption accountability are monitored continuously against usage and entitlement data.

The framework also notes that the importance of close interaction changes over time and differs by scope. An organization that consolidated FinOps with the platform team last year may need a different arrangement for a SaaS-heavy portfolio this year.

:::exam-lens What the objective tests
Expect questions that name a discipline and ask how FinOps should engage with it, or that ask what this capability does and does not do. The distinctions that carry the marks are these. The capability coordinates; it does not redefine how other disciplines are performed, and it does not require their existence. The FinOps team may itself perform SAM or ITFM functions in some organizations. The functional activities split into collaboration (goals, responsibilities, shared objectives, leadership confirmation) and data coordination (shared data, terminology, metadata, access, resolution, exchange format, refresh cadence, decision workflows, communication channels). Shift-left here means assigning renewal, exit and consumption accountability at the point of signature. Confusions to avoid: assuming FinOps owns licensing once the SAM team is absent, assuming the capability only applies to large organizations, and assuming the value is a merged org chart. Shared terminology and shared data count as outcomes on their own.
:::

:::predict A FinOps team proposes bring your own license for a vendor to cut consumption cost, and the contract has two years left with a minimum commitment. Whom should the team consult before the proposal goes to finance?
The software asset management or ITAM team that owns the contractual commitments and entitlements, along with procurement and finance, because the proposal changes obligations that are already signed.
:::

## Back to the audit committee

Northwind's answer is three documents rather than a reorganization. A one-page list of allied disciplines with the data each one holds and the refresh cadence for sharing it. A shared terminology note that defines a seat as an active user in the identity system, which reconciles the 900 against 640 to 900 entitlements and 640 active users and makes the renewal conversation a rightsizing conversation. And an ownership register that assigns renewal, exit and consumption accountability for the next five contracts, with procurement and finance named at signature. The FinOps lead does not take over licensing. She makes the renewal decision arrive with cost, usage and entitlement data already attached, which is what the capability asks for.
