---
id: crisc-l-1A1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1A1]
title: "Linking IT risk work to strategy, goals, and objectives"
summary: "Shows how to connect information system risk management to the organization's strategy, goals, and objectives, and how that connection changes prioritization, reporting, and risk decisions."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["strategy, goals, and objectives"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "NIST SP 800-39, Managing Information Security Risk"
    checked: 2027-01-01
    expect:
      - "integrated, organization-wide program for managing information security risk"
      - "structured, yet flexible approach for managing information security risk"
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT (ISACA)"
    checked: 2027-01-01
    expect:
      - "align governance objectives with business priorities"
      - "governance objectives"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northwind Freight's board asks for a risk view of the expansion

Northwind Freight plans to open a distribution hub in a new country within nine months. The board approved the expansion because it supports a three-year goal to shorten delivery times on the eastern corridor. The risk team receives the plan on a Friday and is asked for a one-page risk view by Tuesday. The current risk register lists 214 risks ranked by a generic score, and none of them mentions the corridor goal. The head of risk notices that the top ten risks would barely change if the expansion were cancelled, which suggests the register is measuring the wrong thing. She rebuilds the view around the expansion objective, the deadlines that depend on it, and the systems the hub will rely on.

:::

## Why a risk register needs the strategy page

Northwind's register is not badly maintained. Every entry has an owner, a score, and a review date. The problem is that the ranking answers a question nobody in the board meeting is asking. A generic score compares a warehouse fire with a payroll outage and produces a number that cannot tell the board whether the expansion will land on time.

Risk work earns its place when it changes a decision that matters to the organization's strategy. That means starting from the goals the organization has chosen, the objectives that measure progress toward them, and the commitments (dates, budgets, service levels, regulatory promises) that make those objectives concrete. A risk is relevant when it can move one of those commitments outside its tolerance.

This is why NIST SP 800-39 describes an integrated, organization-wide program for managing information security risk rather than a series of independent system reviews. The program connects mission and business objectives to the systems that support them, then carries risk information back up so leaders can act. If your risk process produces only a technical list, the connection is missing.

## Reading strategy into risk criteria

Strategy statements are usually too broad to test a risk against. You have to translate them into criteria a risk owner can use. The table below shows the translation for Northwind.

| Strategy statement | Objective it implies | Risk question it creates |
|---|---|---|
| Shorten eastern corridor delivery times | Cut average transit time by two days in 18 months | Which failures would delay hub opening past the launch window? |
| Keep cost per shipment flat | Hold operating cost within 4 percent of plan | Which controls are needed to avoid rework and penalty costs? |
| Protect customer trust | No material customer data loss | Which new data flows does the hub create, and who owns them? |
| Operate within local law | Comply with local data residency rules | Which regulatory approvals gate the go-live? |

Notice what the table does. It turns a slogan into a test. When a team proposes a risk, the owner can ask which row it touches and how much movement it would cause.

## A worked example: scoring two projects against one objective

Northwind has two candidate projects for the same budget line. Project A adds automated customs filing at the new hub. Project B replaces the ageing warehouse management system across all sites. Both have business cases. The risk team is asked which one carries more risk to the expansion objective.

The team scores each project on two dimensions tied to the corridor goal: the chance of a delay to hub opening, and the size of that delay in weeks.

| Factor | Project A: customs filing | Project B: warehouse replacement |
|---|---|---|
| Probability of delay to go-live | 40 percent | 25 percent |
| Likely delay if it occurs | 2 weeks | 10 weeks |
| Expected delay (probability times delay) | 0.8 weeks | 2.5 weeks |
| Contingency already funded | Partial | None |
| Effect on the two-day transit goal | Neutral to positive | Positive if delivered, negative if late |

The simple expected value says Project B threatens the objective more, 2.5 weeks against 0.8 weeks. That does not automatically make Project B the wrong choice. It means Project B needs a funded contingency, an earlier decision gate, and a fallback plan before the board approves it. Project A's risk is smaller but concentrated in a regulatory approval that the team does not control, so the team also checks whether the customs agency has confirmed the filing interface.

The output of this exercise is not a score to file away. It is three decisions: what to approve, what condition to attach, and what to monitor. If the risk review cannot name a decision, it has not finished.

## The integrated program is not a central team

A common misreading of an organization-wide program is that one central risk group should own every risk. The integrated program connects levels of the organization; it does not concentrate authority at the center.

COBIT makes the same point about governance: the framework is built to align governance objectives with business priorities, and a governance system has to fit the organization's unique goals, risks, and needs. You cannot lift another company's risk taxonomy and expect it to describe your strategy.

In practice, an integrated program has three connections:

1. Business owners state objectives and the commitments that matter.
2. Risk and control teams provide methods, aggregation, and challenge.
3. System and process owners hold the risk and control decisions for their area.

The CRISC role usually sits in the second connection and moves between all three: helping a business owner state what they need to protect, giving them a consistent way to estimate it, and making sure the result reaches the people who set priorities.

## When objectives conflict or change

Objectives move. A merger adds a market, a regulator changes a deadline, or the board delays a launch. A risk register built on last year's goals will keep reporting last year's threats.

When an objective changes, do three things before re-scoring. First, mark which risks were linked to the old objective and would lose their relevance. Second, ask the objective owner what would now count as failure and by when. Third, check whether the change creates new obligations, such as a data transfer restriction or a customer commitment, that need a risk entry.

A simple test helps. Take the top five risks from the previous quarter and ask whether each one still has a path to a current objective. If four of five do not, the register is describing the past.

:::predict A risk team is asked to rank a new vendor risk. The vendor hosts no customer data and supports a back-office tool with a manual workaround. The team's generic matrix scores it high because the vendor is new. What is missing from the analysis?

The link to an objective and a commitment. A new vendor is not a risk by itself. The team should ask which objective the tool supports, what happens if the tool is unavailable, how long the workaround holds, and whether any objective deadline depends on it. With that information the rating may fall or the team may find a different concern, such as a contract term that blocks a quick exit. The generic score answered a question the business did not ask.

:::

:::exam-lens Tracing risks back to strategy and goals

The connection between risk management and strategy, goals, and objectives is the core here, along with telling that link apart from three near neighbours: generic risk scoring, a central risk team, and compliance checklists. A scenario may describe a register with scores and owners but no link to business goals, or a board asking why a risk matters. The call to make is about tracing risks to objectives and using that trace to set priorities and criteria. Common confusions include treating an integrated program as one central department, treating a high generic score as proof of business impact, and assuming that every risk must map to a goal before it can be recorded. Record the risk, then make the link explicit.

:::

:::warning A score without a decision

A risk matrix can produce a tidy number that survives every audit and changes nothing. The warning sign is a review meeting where the only output is an updated score. Before the meeting, decide which approvals, funding choices, or control changes depend on the result. If none do, cut the scoring short and spend the time with the objective owner instead. The register will be smaller and more useful.

:::

## Back to Northwind's one-page view

By Tuesday the risk team has a page the board can read. It names the expansion objective and the launch window, lists six risks that can move the window, and shows for each one the owner, the evidence, and the decision requested.

The head of risk adds one line to the page: the top risk is a customs interface approval that sits with an agency, not with Northwind. That single fact changes the ask. The board cannot remove the risk, but it can fund a fallback broker process and set a decision date. That is what alignment looks like in practice: the risk conversation produces a choice the strategy can use.
