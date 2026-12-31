---
id: focp-l-5.3
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-5.3]
lang: en
title: "Assessing the practice itself: small scope, repeated cadence, honest answers"
summary: "How a FinOps assessment measures the maturity of the practice against the framework, why it works best on a narrow set of capabilities and a small target group, and how the assessment program is scheduled and measured."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/finops-assessment/
    title: "FinOps Assessment (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "conducting repeatable, measurable, thoughtful analysis of the maturity of a finops practice"
      - "assessments are more effective when assessing a subset of finops capabilities and a small target group"
      - "finops teams should self-assess before moving out to other target groups"
      - "a subset of the organization consisting of a mix of representative personas"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "domains are the outcomes of a finops practice"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Northwind Freight: a maturity score by board day
The new FinOps lead at Northwind Freight, a regional logistics firm, was asked for a maturity score covering the whole framework and every business unit before the next board meeting. She had no trained assessors, no question bank, and no record of previous assessments. Her first plan was a survey to every team lead, asking each one to rate the firm against all 22 capabilities on a five point scale. The plan would have produced a number within a week, and very little insight behind it. This lesson walks through the assessment she ran instead, and why it gave the board something it could act on.
:::

## An assessment answers three questions, not one

The capability is described as conducting repeatable, measurable, thoughtful analysis of the maturity of a FinOps practice in the context of the FinOps Framework, for insights into strengths and areas for improvement. The stated goal is to understand the current state of maturity in a particular practice or set of practices, define a goal state that is aligned to organizational objectives, and create a pathway from the current state to that goal. Attaching KPIs to the goal lets the team see where organizational objectives are not being met, and where maturity is needed.

There is a second goal that Northwind's board did not ask about and benefited from anyway: fostering collaboration and understanding across personas and organizational hierarchies. The assessment is a shared activity where the FinOps team can promote good behavior, reinforce common terminology, and promote a culture of cost awareness. That is why the conversation matters as much as the score. A survey to every team lead would have produced a rating for each capability and no shared understanding at all.

Assessment is not the same thing as an audit. It is not a compliance test, and it does not grade individual teams. It maps the practice's activities against the goals of the organization and identifies where maturing those activities would be valuable. The framework also notes that assessment can be done at every stage of an organization's FinOps work, so there is no entry requirement.

## Scope small, and start with your own team

The most common design error is breadth. The framework states that assessments are more effective when assessing a subset of finops capabilities and a small target group, rather than trying to assess the entire finops framework. It also asks the FinOps team to self-assess before moving out to other target groups. A narrower conversation lets the assessors drive deeper dialogue and a better understanding of the level of maturity and effectiveness today.

The unit of assessment is a target group: a subset of the organization consisting of a mix of representative personas. Perceptions and needs differ between target groups, and that difference may point to different capabilities needing attention in different parts of the organization. Northwind's target group for the first quarter was the core FinOps team plus four people from the finance function and one platform engineering lead.

For the self-assessment, the lead chose three capabilities rather than 22: allocation, reporting and analytics, and budgeting. She wrote down a current state, a goal state tied to a board objective, and the KPIs already tracked for each. That produced a one page gap list:

| Capability | Current state | Goal state | KPI already tracked | Gap to close |
|---|---|---|---|---|
| Allocation | Tag coverage partial, one business unit | Full coverage, all units | Share of spend tagged | Tagging policy and enforcement |
| Reporting and analytics | Monthly spreadsheet pack | Self-service dashboard by cost center | Report usage | Persona-specific views |
| Budgeting | Annual budget, no variance alerts | Monthly budget versus actual review | Forecast variance | Review cadence and owners |

## A cadence that matches the environment

The maturity levels tie assessment frequency to the complexity of the environment, and the difference is worth memorizing because exam questions often describe an environment and ask what fits.

| Level | Frequency and audience | Format and artifacts |
|---|---|---|
| Crawl | Annual assessment with the core FinOps team | Documented manually in whatever format suits the team |
| Walk | Semi-annual or quarterly with the core team, plus business units or FinOps champions on an irregular basis | Consistent format; a named assessor with a documented question bank |
| Run | Quarterly within the core team, plus business unit assessments by dedicated champions on a regular cadence | Internally consistent format; multiple trained assessors; a central repository of past assessments organized by capability |

The progression is about comparability. At walk, the framework asks for a consistent format that allows easier comparisons between target groups and over time, and a FinOps assessor on the core team who has a documented question bank. At run, the format has to be internally consistent to allow meaningful comparisons, trained assessors exist in both the core team and the business units, and there is a central repository of past assessments with standard discovery questions organized by capability. At run, results of business unit assessments are also shared back to the central team and with partner teams.

Northwind was at walk. It moved from an annual manual exercise to a quarterly cadence with the core team, appointed one assessor, and wrote the first question bank: twelve questions per capability, each phrased so a team could answer with evidence rather than an opinion. Goals are tracked and measured against the assessment output and adjusted after each assessment where necessary.

## The assessment program has its own metrics

A team can measure the health of the assessment program itself, separately from the capabilities it assesses. The framework's examples include the number of FinOps assessments completed per year by capabilities assessed, the percentage of business units assessed, the percentage of the FinOps Framework assessed, and the number of employees trained in completing assessments. For benchmarking against other organizations, the State of FinOps data is the suggested source.

That set of program metrics changes the board conversation. Instead of one maturity number, Northwind reported that three of 22 capabilities had been assessed, that one of five business units had been covered, and that two people were trained as assessors. The board could see the coverage gap as clearly as the maturity gap.

:::exam-lens Assessment mechanics that questions probe
Expect questions on three points. First, scope: a subset of capabilities and a small target group beats a framework wide survey, and the FinOps team assesses itself first. Second, cadence: crawl is annual with the core team, walk is semi-annual or quarterly plus irregular business unit involvement, run is quarterly plus regular business unit assessments by trained champions. Third, purpose: the output is a pathway from a current state to a goal state aligned to organizational objectives, not a compliance finding or a performance rating.
:::

:::predict A FinOps lead plans one survey of all 22 capabilities across every business unit. What is the main problem?
Breadth without depth. The framework recommends a subset of capabilities and a small target group so the conversation goes deep enough to be useful, and it asks the team to assess itself first.
:::

:::warning Scores that become performance ratings
If assessment results are used to rank teams, the answers stop being honest and the assessment loses its value. The framework frames assessment as a shared activity that promotes good behavior and common terminology, and it asks product, finance, procurement and engineering personas to bring open and honest dialogue and speak freely about their knowledge of a capability. Publish coverage and actions, not league tables.
:::

## Choosing the first assessment

```oca-lab
{
  "id": "focp-l-5.3-first-assessment",
  "type": "branch",
  "title": "Scope the first FinOps assessment",
  "prompt": "A new FinOps lead must choose how to run the first assessment of the practice.",
  "trademark": "Browser simulation based on FinOps Foundation framework pages (CC BY 4.0). FinOps is a trademark of the FinOps Foundation. OpenCert Academy is not affiliated with the FinOps Foundation.",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "The CFO wants a maturity score for the whole framework. What should the lead propose?",
      "choices": [
        { "label": "Assess three capabilities with the core team and a small mixed persona group first", "next": "second", "verdict": "best", "outcome": "Deep answers on the capabilities that matter now", "explain": "The framework states that a subset of capabilities and a small target group are more effective, and that the FinOps team should self-assess before moving to other target groups." },
        { "label": "Survey every team lead on all 22 capabilities", "verdict": "avoid", "outcome": "A number with no evidence behind it", "explain": "Breadth across the whole framework with a large audience trades dialogue for volume and gives no pathway to a goal state." },
        { "label": "Ask an external consultant to score the organization", "verdict": "avoid", "outcome": "Score arrives, shared understanding does not", "explain": "The assessment has a secondary goal of building collaboration and common terminology across personas, which an outside score does not deliver." }
      ]
    },
    "second": {
      "prompt": "The first assessment is done and the gaps are known. What should the lead schedule next?",
      "choices": [
        { "label": "A repeat assessment on a fixed cadence, in the same format, with goals adjusted afterward", "next": "end", "verdict": "best", "outcome": "Comparable results quarter over quarter", "explain": "Walk asks for a consistent format so results can be compared between target groups and over time, with goals tracked and adjusted after each assessment." },
        { "label": "A wider assessment of the remaining 19 capabilities next month", "verdict": "avoid", "outcome": "Coverage grows, depth collapses", "explain": "Coverage is a program metric, but expanding before the format is consistent and an assessor is trained loses comparability." }
      ]
    },
    "end": {
      "prompt": "At the next board review, what should be reported alongside the maturity scores?",
      "choices": [
        { "label": "Capabilities assessed, business units covered, and assessors trained", "verdict": "best", "outcome": "Coverage and maturity shown together", "explain": "These are the program metrics the framework lists, and they show how much of the organization the score actually represents." },
        { "label": "A single overall maturity percentage for the firm", "verdict": "avoid", "outcome": "A figure that cannot be defended", "explain": "One number hides which capabilities and which business units were assessed, so the board cannot tell what it covers." }
      ]
    }
  }
}
```

## Closing the Northwind review

Northwind's lead returned to the board with three capabilities assessed, a stated goal state for each tied to an existing board objective, the KPIs already tracked, and a named owner for each gap. She reported the coverage of the program honestly: three capabilities of 22, one target group, two trained assessors, quarterly cadence from here. The board approved the quarterly cycle and asked for the same three capabilities again in three months, in the same format, so the second set of scores could be compared with the first. The conversation in the room, where a finance analyst and a platform lead disagreed about whether tagging was enforced or merely requested, was the part that changed behavior.
