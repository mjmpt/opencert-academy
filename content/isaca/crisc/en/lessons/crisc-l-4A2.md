---
id: crisc-l-4A2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A2]
title: "Technology roadmaps and enterprise architecture: from target state to funded sequence"
summary: "Shows how enterprise architecture describes the current and target state, how a technology roadmap sequences the transition, and where a risk practitioner tests both for gaps, dependencies, and evidence."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["technology roadmaps and enterprise architecture (ea)"]
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "enterprise architecture (ea) a description of the fundamental underlying design of the business system components"
      - "change management a holistic and proactive approach to managing the transition from a current to a desired organizational state"
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT"
    checked: 2027-01-01
    expect:
      - "align governance objectives with business priorities"
      - "unique goals, risks and needs"
      - "governance system works"
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "NIST SP 800-39, Managing Information Security Risk"
    checked: 2027-01-01
    expect:
      - "integrated, organization-wide program for managing information security risk"
      - "structured, yet flexible approach for managing information security risk"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Riverton Water Authority's meter roadmap

Riverton Water Authority's board approved a target state for meter data: readings move from a nightly file transfer to a managed cloud platform, and billing moves to a supported release. The architecture team produced a one-page blueprint. The roadmap that follows it lists two lines, move to cloud and replace billing, with dates in the next two budget years. It contains no inventory of the current interfaces, no dependency on the field network upgrade, and no risk checkpoint. The board asks the risk practitioner whether the roadmap is ready for funding approval.

:::

## Two artifacts, two jobs

Enterprise architecture and a technology roadmap are often presented together, and they answer different questions. The ISACA glossary defines enterprise architecture as a statement of the core design on which an organization's business systems and their components rest. It is a statement of how the organization is built and how it should be built. A roadmap is a sequenced plan for moving from the current state to the target state.

The glossary also defines change management as a broad, forward-looking discipline for steering an organization from where it is today to the state it wants to reach. A roadmap is where that transition becomes concrete: which changes happen first, what depends on what, who funds each stage, and when the organization decides to continue, pause, or change direction.

Confusing the two creates predictable failures. An architecture diagram is treated as a plan, so no one asks who does the work or when. A roadmap is treated as a purchase list, so dependencies and current-state gaps never surface. The risk practitioner keeps the two separate and checks that the roadmap actually closes the gaps the architecture identifies.

## What enterprise architecture actually contains

An enterprise architecture describes more than a network diagram. It covers the business processes that depend on technology, the data those processes use, the applications that move the data, and the infrastructure that hosts them. It also states the principles and standards that constrain design choices.

| Architecture layer | Question it answers | Riverton example |
|---|---|---|
| Business | Which process and outcome depend on this system? | Meter reading, billing, and customer service |
| Data | What data moves, who owns it, and how long is it kept? | Meter readings, account balances, usage history |
| Application | Which applications exchange data and through what interface? | Field collection, billing, payment gateway |
| Technology | Which platforms, networks, and hosting models support them? | Field network, file transfer server, target cloud platform |

The architecture should show the current state and the target state, with the gap between them. A target state without a current-state inventory is a sketch. It cannot tell the roadmap which interfaces must be retired, which data must be migrated, or which controls already exist and can be reused.

A useful test is to ask for the artifact that answers each layer. If the business layer cannot name the process owner, the roadmap will prioritize technology work without a business decision. If the data layer cannot name the owner and retention rule, the migration plan will carry unknown obligations into the new platform.

## A roadmap is a sequence of decisions

A technology roadmap organizes change across time horizons, usually a near-term window, a middle window, and a longer view. The horizons are not a promise that every item will be funded. They show order, dependencies, and the decision points at which funding and scope are confirmed.

Build the roadmap in a sequence that keeps the logic visible:

1. Establish the current state, including asset inventory, interfaces, contracts, and known control gaps.
2. Confirm the target state and the architecture principles that constrain it.
3. List the gaps between current and target, then group them into initiatives with a measurable outcome.
4. Map dependencies, including field work, vendor delivery, data migration, training, and regulatory notice.
5. Place initiatives in horizons and mark the decision gate where funding or scope is approved.
6. Add the risk checkpoints, evidence required at each gate, and the owner who accepts the residual risk.
7. Set a review cadence so the roadmap changes when assumptions or threats change.

The roadmap is not a project schedule with every task. It is a decision tool. A project plan answers how a single initiative will be delivered. A roadmap answers why this initiative comes before that one, what must be true before it starts, and what the organization will know at the next gate.

## Where risk enters the roadmap

COBIT describes governance guidance that helps an enterprise align governance objectives with business priorities and design a governance system around its unique goals, risks and needs. That is the test for a roadmap: does the sequence serve the business priorities, and does it reflect the risks this organization actually carries?

NIST SP 800-39 describes a single program that spans the whole organization and coordinates how it handles information security risk, together with a structured but flexible way to carry that work out. The roadmap is a natural place to connect the program to delivery. Each initiative should carry the risk it addresses, the risk it introduces, and the evidence that will show whether the treatment worked.

The risk practitioner looks for four things at this stage. First, whether the roadmap is tied to the risk register and the risk profile, not only to a technology refresh calendar. Second, whether dependencies include third parties and supply chain commitments. Third, whether retiring an old system includes data retention, access removal, and contract closure. Fourth, whether the roadmap creates new concentration risk, such as moving several services to one provider in the same window.

## Worked example: Riverton's meter roadmap

The risk practitioner asks the architecture team to add the current-state inventory and the dependency map. The revised roadmap has four initiatives and two gates that appear as risk checkpoints.

| Horizon | Initiative | Gap addressed | Dependency | Gate and evidence |
|---|---|---|---|---|
| Near term | Replace nightly file transfer with managed interface | No monitoring, manual retry | Field network upgrade | Data integrity test and reconciliation report before retirement |
| Near term | Retire the old transfer server | Unsupported operating system | Interface live for two consecutive weeks | Gate 1: retire only after two consecutive weeks of stable interface readings; record access removal and media sanitization |
| Middle | Migrate billing to supported release | Vendor support ends next year | Interface stable, test environment ready | Rollback test and billing accuracy sample before change approval |
| Longer | Move meter data to cloud platform | Capacity and resilience limits | Contract, identity integration, data residency review | Gate 2: approve cutover only after an exit plan and restore test; record the contract and data residency review |

The board now sees a sequence and two explicit gates. Gate 1 holds retirement until the managed interface has two consecutive weeks of stable readings. Gate 2 holds the cloud cutover until the exit plan and restore test are ready. A slip in the field network upgrade moves the retirement date.

The risk practitioner notes that the field network upgrade is already late. The board accepts the roadmap on condition that Gate 1 waits for two consecutive weeks of stable readings and Gate 2 requires the exit plan and restore test, turning both assumptions into decision points.

## Review gates that keep a roadmap honest

A roadmap drifts when no one checks the assumptions behind it. Put a review at each gate, not only at the end of the year.

:::warning A roadmap without a current state is a wish list

If the roadmap cannot show what exists today, it cannot show what must be retired, migrated, or kept. Ask for the inventory, the interface list, and the contracts before approving the sequence. A target state with no baseline hides the work and the risk.
:::

At each gate, ask whether the previous assumptions still hold, whether dependencies moved, whether the risk remains within appetite, and whether the next horizon still matches business priorities. If a dependency slips, the roadmap should show the downstream effect rather than absorbing it silently.

## Where the decision turns

:::exam-lens Enterprise architecture, roadmap, and project plan

An architecture description is not a transition plan or a project schedule, and both have to be tested against business priorities and risk. A scenario may present a target-state blueprint with no baseline, a roadmap with dates but no dependencies, or a project plan presented as an enterprise roadmap. The analysis turns on current-state evidence, target-state scope, sequencing, dependencies, funding gates, and the risk checkpoints that make the transition accountable. Common confusions include treating an architecture diagram as a roadmap, treating a roadmap as a list of purchases, assuming a target state is funded, and approving a sequence that moves dependencies and residual risk out of view.
:::

## Back to Riverton's board

Riverton's board approves the first horizon and holds the cloud move for the next gate. The architecture team publishes the current-state inventory. The roadmap now shows why the interface comes before retirement and why the cloud move waits for the exit plan. The risk practitioner keeps the assumption about the field network on the watch list.

The value is not a longer document. It is a sequence the board can fund, stop, or change with evidence. That is what the combination of enterprise architecture and a technology roadmap provides when each artifact does its own job.
