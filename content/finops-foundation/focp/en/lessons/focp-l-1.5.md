---
id: focp-l-1.5
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-1.5]
lang: en
title: "Crawl, walk, run without turning maturity into a scoreboard"
summary: "Describes the three maturity levels and their characteristics, explains the community sample goals, and shows how to choose which capability to mature next."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/maturity-model/
    title: "FinOps Maturity Model (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "approach to performing finops enables organizations to start small"
      - "maturity of any given process, functional activity, capability or domain will improve with repetition"
      - "every capability and functional activity can be at a different level of maturity"
      - "business value should drive our decision making"
  - url: https://www.finops.org/introduction/what-is-finops/
    title: "What is FinOps? (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "organization is highly reactive and focused on addressing problems after they occur"
      - "taking quick action at a small scale and limited scope allows finops teams to assess the outcomes of their actions"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A retailer with one instruction: run everywhere

Northgate Retail operates 140 stores and an online business. Its annual FinOps assessment comes back with a mix: cost allocation reaches 88 percent of spend, forecast variance sits at 6 percent, commitment coverage is 68 percent, and anomaly detection is a set of alerts that nobody reviews on a schedule. The chief information officer reads the summary and sets a target for next year. Every capability moves to run. The practitioner who ran the assessment knows that target would consume the team's entire year and might change nothing that matters.

:::

## Maturity belongs to a capability, not to a company

The practice of FinOps is inherently iterative, and maturity of any given process, functional activity, capability, or domain improves with repetition. That sentence sets the unit of measurement. A company is not at crawl or run. A capability is, and every capability and functional activity can be at a different level of maturity at the same time.

A crawl, walk, run approach to performing FinOps enables organizations to start small and grow in scale, scope, and complexity as business value warrants maturing a functional activity. Taking quick action at a small scale and limited scope allows FinOps teams to assess the outcomes of their actions and gain insight into the value of taking further action in a larger, faster, or more granular way.

The framework is unusually direct about the goal. An organization's goal should never be simply to achieve a run maturity in every capability. Business value should drive the decision, and effort spent maturing a capability that already meets its measure of success can move that capability from crawl to walk, or walk to run, while providing no benefit to the measurement of success. Prioritize maturing the capabilities that provide your organization the highest business value.

The model is also a communication device. In an assessment, a level is a convenient shorthand that lets a finance director and a platform lead agree on where a capability stands without trading paragraphs of description. That is its main value. Treat the shorthand as the deliverable and the assessment stops being useful, because the level is a summary of evidence rather than a result in itself. The evidence is what you act on: how many cost lines have owners, how often alerts are reviewed, how far the forecast drifted last quarter.

## The three levels, characteristic by characteristic

The page gives a table of characteristics for each level. The table below compresses the ones that matter for an exam question and for a real assessment.

| Characteristic | Crawl | Walk | Run |
|---|---|---|---|
| Adoption | Understood but not followed by all the major teams | Understood and followed within the organization | Understood and followed by all teams |
| Difficult edge cases | Not yet assessed; plans target low hanging fruit | Identified, and a decision not to address them (informed ignoring) is adopted | Being addressed |
| Automation | Very little reporting and tooling | Automation and/or processes cover most requirements | Automation is the preferred approach |
| Goals and KPIs | Basic | Medium to high | Very high |
| Sample allocation goal | At least 70 percent of cost allocated to known owner commitments | At least 85 percent | Greater than 90 percent |
| Sample discount coverage goal | Approximately 60 percent | Greater than 75 percent | Greater than 80 percent |
| Sample forecast variance goal | Below 20 percent | Less than 10 percent | Less than 5 percent |

Two rows reward close reading. The walk row for edge cases is not a failure to act; the framework names informed ignoring as the deliberate decision not to address difficult edge cases once they are identified. A walk-stage practice that knows about three awkward shared-cost cases and has chosen not to fix them is behaving correctly. The crawl row describes an organization that has basic processes and policies defined around the capability but has not yet won adoption across the major teams.

## Sample goals are a reference, not a target list

The numeric rows come from sample goals and KPIs published by the FinOps community at data.finops.org. They are the community's shorthand for what a practice at each level often looks like, not a vendor requirement and not a score you have to hit. The framework calls these terms general guidelines.

That matters when a leader reads a table like this as a service level agreement. The numbers describe typical evidence. If Northgate allocates 88 percent of spend and its remaining 12 percent sits in disputed shared platforms that no team will claim, moving from 88 to 92 percent may require a political settlement, not a technical fix. The framework's advice is to ask what business value the extra four points would release before committing a quarter to them.

## Reading Northgate's scorecard

Here is how the assessment looks when each capability is scored on its evidence and given a next action with a reason.

```text
capability          evidence                                        level   next action
allocation          88 percent of spend allocated to owners         walk    settle shared platform costs only if a product needs them
forecasting         6 percent variance against actuals              run     maintain, review monthly
rate optimization   68 percent commitment coverage, 12 month plan   walk    extend coverage to the two largest steady services
anomaly management  alerts configured, no review cadence           crawl   set thresholds, assign an owner, schedule review
unit economics      cost per order reported for two product lines   crawl   add cost per active store, agree a review cadence
```

Now the recommendation writes itself. Anomaly management moves next, because unreviewed alerts mean a spike can run for weeks before anyone sees it, and the stores operate on thin margin. Unit economics follows, because cost per active store is the number the retail board already understands. Forecasting stays where it is; it already meets a strong measure of success, and spending a quarter to move a 6 percent variance to 4 percent would consume attention that anomaly detection needs more.

The allocation row shows informed ignoring in practice. The remaining 12 percent is contested shared platform cost. Northgate documented the cases, estimated the effort to resolve them, and decided the resolution was not worth the disruption this year. That is a walk-stage decision, made on purpose and recorded.

:::exam-lens Matching evidence to a level

The objective tests whether you can look at a described practice and name its level, and whether you understand that maturity is per capability. The common errors are reading the model as a company-wide stage, treating run as the required end state for every capability, and misreading informed ignoring. Expect a question where an organization has identified awkward edge cases and decided not to address them: that is walk, not crawl, and not run. Expect another where allocation sits between the sample thresholds, where the correct answer uses the evidence rather than the organization's ambition. When an option says the goal is to reach run in every capability, it contradicts the framework's own wording.

:::

:::predict An organization has walk-stage anomaly detection that has proven adequate for the few cost spikes it has experienced. Should it invest to move that capability to run this year?

No, not unless the business value justifies it. The framework uses almost this example: an organization with adequate walk-stage anomaly detection should consider investing time in other capabilities that could provide immediate benefit. Effort spent moving a capability that meets its measure of success may produce no improvement in the outcome. The better question is which capability, currently at crawl, is costing the organization money or trust today.

:::

:::warning Maturity used as a performance scorecard

The fastest way to ruin an assessment is to attach it to a team's objectives. Once a capability score becomes a performance rating, teams will optimize the evidence: tags will be applied without meaning, forecast variance will be narrowed by padding the forecast, and anomaly thresholds will be set to fire only on events already understood. The framework's own caveat is the defense. Maturity designations are a convenient shorthand for communication, and the point is the business or technology outcome the capability exists to produce. Report the level, report the outcome, and keep the score out of the appraisal.

:::

## Back to Northgate

The chief information officer did not get a plan to reach run everywhere. The practitioner brought the scorecard, three next actions with reasons, and one sentence about what the team would not do this year. Anomaly management moved to walk within a quarter, with thresholds, an owner, and a review on the calendar. Allocation stayed at 88 percent by choice.

That is the maturity model used as designed. Each capability sits at the level its evidence supports, the organization invests where value is highest, and the assessment explains a decision rather than becoming the decision.
