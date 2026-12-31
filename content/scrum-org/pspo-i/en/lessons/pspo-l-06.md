---
id: pspo-l-06
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-3
lang: en
title: Run small experiments to test assumptions
summary: Shape a product experiment that reduces uncertainty and changes a decision.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - Scrum is founded on empiricism
  - The Product Owner is accountable for maximizing the value of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/evolving-the-agile-organization/evidence-based-management
  title: Product Owner Learning Path, Evidence-Based Management
  checked: '2026-12-31'
  expect:
  - Evidence-Based Management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Do not automate a weak signal
A manufacturer is considering a predictive maintenance feature for its packaging line. Sales expects fewer outages. Technicians report that vibration readings vary by machine model and shift. The Product Owner could ask the team to build alerts for all machines, but an incorrect alert may stop production and reduce trust. The team needs a learning step before taking on a broad product change.
:::

## State the assumption that matters

An experiment is useful when it tests an uncertain belief that could change a product decision. “Predictive maintenance will reduce downtime” is too broad. It contains assumptions about sensor quality, machine behavior, technician response, and how the product fits existing maintenance work. If the Product Owner and Developers do not name the uncertainty, the team can spend a Sprint building a feature without learning whether the investment makes sense.

A more testable assumption might be: “For the three packaging machines with stable vibration readings, a warning several hours before a known bearing failure gives technicians enough time to schedule inspection and avoid an unplanned stop.” This statement identifies a machine group, a warning window, a user action, and a desired consequence. It can still be wrong. The team now has a specific question to investigate.

The Product Owner should ask whether the assumption matters to the Product Goal. If a positive answer would not change the order of work or the investment decision, the experiment may be unnecessary. If the answer could determine whether the product needs a warning workflow, a data quality improvement, or no predictive feature, the assumption deserves attention.

## Choose a learning step proportionate to risk

The first step does not have to be a production feature. Developers may analyze historical readings and compare them with maintenance records. A technician can review a paper alert for a known event. A prototype may show whether the warning makes sense in the technician’s workflow. A small production pilot may be appropriate only after the team understands safety and operational concerns.

The least expensive experiment is not automatically best. A spreadsheet analysis can be cheap but useless if historical records are incomplete. A clickable prototype can reveal workflow confusion but cannot test sensor accuracy. A production pilot can provide realistic evidence but may expose workers to false alarms. Choose a method that tests the important assumption without creating avoidable harm.

| Learning method | What it can reveal | What it cannot prove alone |
|---|---|---|
| Analyze historical sensor data | Whether patterns precede recorded failures | Whether a live warning changes technician behavior |
| Interview technicians | Current maintenance decisions and constraints | Actual response under production pressure |
| Prototype alert display | Whether the information is understandable | Sensor accuracy or reduced downtime |
| Limited supervised pilot | Operational response to selected warnings | Performance across every machine and shift |

A bounded experiment specifies where it runs, how long it lasts, who can stop it, and how results will be inspected. For safety-critical or high-cost work, involve the people responsible for operating the equipment. Product learning does not override safety obligations.

## Define evidence before the experiment

Teams sometimes decide what success means after seeing the results. That invites confirmation bias. Before an experiment begins, agree on what evidence would support, weaken, or leave the assumption unresolved. The evidence should match the decision.

For the packaging line, the team could inspect warning precision, time between warning and failure, technician response, unplanned stops, and false alarms. Each measure has a limitation. A warning that predicts a failure is not useful if technicians cannot schedule a safe repair. A reduction in unplanned stops may result from a slower production schedule rather than the alert. A high precision rate can conceal missed failures if the sample contains only a few events.

Consider a pilot with 12 warning events over four weeks. Technicians confirm that 7 relate to developing bearing issues. They inspect 5 false alarms. Two failures still occur without a prior warning. The sample is too small to establish reliable predictive performance. It can, however, reveal that the current model generates nuisance alerts and misses some events. The next decision might be to improve data quality before expanding the pilot.

Do not treat an experiment as a miniature release plan with a guaranteed positive result. Its value lies in reducing uncertainty. A result that weakens the idea can save future capacity. Record what the team learned, what remains unknown, and how the evidence affects the Product Backlog.

## Protect the experiment from misleading incentives

A stakeholder may fund the feature and expect a favorable result. The Product Owner should keep the question and decision visible so the team is not pressured to reinterpret evidence. If technicians ignore alerts, that behavior is evidence about product fit. It should not be hidden as “resistance to change” without investigation.

Metric design can create harmful behavior. If the team is rewarded for reducing downtime, it may define downtime narrowly or avoid reporting near misses. If product success is measured by alert clicks, users may click alerts without acting. Pair operational measures with contextual evidence. Include the people who will experience the consequences.

The experiment should also protect customer and employee information. Sensor data may reveal production patterns, staffing conditions, or proprietary process details. Limit data collection to what the learning question needs. Clarify access and retention before the pilot. Product evidence does not justify collecting unrelated data.

## Make an explicit next decision

When results arrive, the Product Owner should not ask only whether the experiment “passed.” Ask what option is now better supported. Possible outcomes include expanding the pilot, changing the model, testing a different workflow, researching a data source, or stopping work on predictive warnings. The Product Backlog should reflect the chosen next step.

If the team continues, explain why the new evidence justifies further investment and what remaining uncertainty is acceptable. If the team stops, explain which assumption failed and what was learned. If results are inconclusive, do not report success. It may be cheaper to gather better data or to abandon the idea than to run another broad experiment.

Developers can help determine what the evidence implies technically. Technicians can explain whether a warning is actionable. The Product Owner makes product decisions and manages the Product Backlog. The Scrum Master can help the Scrum Team improve its ability to work empirically. None of these accountabilities requires the Product Owner to decide implementation details alone.

:::predict The pilot finds that 7 of 12 warnings correspond to real issues, but two failures occur without warning. What can the team conclude?
The data shows both false alarms and missed failures in a small sample. It cannot establish reliable performance. The team can use the result to decide whether sensor quality or the prediction model needs further investigation before expanding the pilot.
:::

:::warning Do not call a feature build an experiment by itself
A feature is not an experiment unless the team has a question, a way to observe evidence, and a decision that may change. Otherwise the team is delivering a solution while leaving the critical assumption untested.
:::

:::exam-lens Look for the learning loop
For a product uncertainty, favor a bounded action that produces evidence relevant to a decision. A small test is valuable when its result can change backlog ordering or investment. Do not treat activity or a positive metric as proof without context.
:::
