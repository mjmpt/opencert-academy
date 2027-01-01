---
id: crisc-l-3C2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3C2]
title: "Risk data: collecting, combining, and challenging the numbers"
summary: "Shows how to collect risk and control data for a decision, aggregate it across units without losing meaning, validate it against source records, and analyze it with its limits stated."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["data collection, aggregation, analysis, and validation"]
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "NIST SP 800-137, Information Security Continuous Monitoring"
    checked: 2027-01-01
    expect:
      - "development of a continuous monitoring strategy and the implementation of a continuous monitoring program"
      - "visibility into organizational assets, awareness of threats and vulnerabilities, and visibility into the effectiveness of deployed security controls"
      - "ongoing assurance that planned and implemented security controls are aligned with organizational risk tolerance"
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "NIST SP 800-53A Rev. 5, Assessing Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "analyzing assessment results"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk aggregation the process of integrating risk assessments at a corporate level to obtain a complete view of the overall risk for the enterprise"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Continental Rail's surprising risk pack

Continental Rail's monthly enterprise risk pack reports that total exposure fell 20 percent in March. The board welcomes the news until a director asks which regions improved. The pack combines scores from three regions: one rates risks on a five-point scale, one uses a ten-point scale, and one reports expected loss in local currency. Two regions submitted late data, one incident appears twice under different reference numbers, and one region changed its scoring method in February without telling the risk team. The head of risk has five days to explain what the number means.

:::

## Start with the decision the data must support

Risk data collection is not a harvesting exercise. Every data request should trace to a decision someone needs to make: whether a risk exceeds tolerance, where to spend a control budget, whether a treatment is working, or what to tell the board. If no decision depends on a field, stop collecting it. That test keeps the data set small enough to validate.

For Continental Rail, the board wants to know whether the organization's exposure is improving and where attention is needed. The data needed to answer that is narrower than the pack contains. It needs a consistent view of the top risks, their movement since the last period, the evidence behind the movement, and any region where the method changed. It does not need every risk in every region combined into one number with a false sense of precision.

NIST SP 800-137 describes the development of a continuous monitoring strategy and the implementation of a continuous monitoring program. Its purpose includes visibility into organizational assets, awareness of threats and vulnerabilities, and visibility into the effectiveness of deployed security controls. Visibility is the right goal for collection. A metric that no one can trace to a source record is not visibility; it is an assertion.

## Collection: sources, definitions, and metadata

A risk data set usually draws from several sources: the risk register, control assessments, incident records, key indicators, vendor reports, audit findings, and business impact analyses. Each source has an owner and a collection method. The risk team should document both.

Three practices make collection reliable:

1. Define each field once, in a glossary the whole organization uses. High risk must mean the same thing in a business unit register and in the enterprise report.
2. Record the source and extraction date for every figure. A number without a date cannot be compared with another number.
3. Capture the method change. If a region changes its scale, threshold, or formula, the change is part of the data, not an explanation added later.

NIST SP 800-53A includes guidance on analyzing assessment results, and the same discipline applies to risk data: the analysis starts from documented criteria and evidence, not from a summary someone prepared. For Continental Rail, the February method change in one region is the first thing the risk team should have captured. Without it, the March comparison mixes two different rulers.

## Aggregation: common scales and lost detail

The ISACA glossary defines risk aggregation as the process of integrating risk assessments at a corporate level to obtain a complete view of the overall risk for the enterprise. Integration is the key word. Adding numbers from different scales is not integration; it is arithmetic on incompatible units.

The table below shows the March submissions before and after normalization.

| Region | Local method | Reported value | Normalized 1 to 5 score | Note |
|---|---|---|---|---|
| North | Five-point likelihood times impact | 12 | 2.4 | Stable method since January |
| South | Ten-point risk score | 74 | 3.7 | Converted with documented mapping |
| West | Expected annual loss in local currency | 2.4 million | 4.2 | Converted using finance loss bands |
| West (February method) | Five-point score | 3.1 | 3.1 | Prior method, not comparable |

Two lessons sit in the table. First, the West region's apparent improvement or deterioration depends on the method change, not on a real change in risk. Second, the enterprise total can be computed only after each source is mapped to a common scale with the mapping written down. Even then, averaging ordinal scores loses information. A region with one severe risk and nine low risks can have the same average as a region with ten moderate risks, and the two need different responses.

Good aggregation keeps the unit-level detail alongside the enterprise view. The board sees the normalized comparison, and the risk team can drill into the original score, the source record, and the mapping. If the enterprise view cannot be traced back to a regional record, it is a presentation, not an aggregation.

## Validation: completeness, accuracy, and timeliness

Validation asks whether the data is fit for the decision. Four checks cover most problems.

| Check | Question | Test |
|---|---|---|
| Completeness | Are all expected units and risks present? | Compare the submitted list to the authoritative register or org chart |
| Accuracy | Does the value match the source record? | Recalculate a sample from the source system |
| Consistency | Are definitions and scales applied the same way? | Compare method notes across periods and units |
| Timeliness | Is the data current enough for the decision? | Compare extraction dates to the reporting cutoff |

Completeness is usually the first failure. A region omits a risk because the owner did not respond, and the total falls without anyone noticing. The validator compares the submission to the prior period and to the risk register, then follows up on every missing item. Accuracy is checked by tracing a sample of figures to the source record, the way an auditor traces a transaction to a ledger. Consistency is checked by reading the method notes, not just the numbers. Timeliness is checked by the extraction date, because a report assembled from three different weeks can mix a resolved risk with a new one.

The two duplicate incidents in Continental Rail's pack illustrate a related failure: deduplication. The same event recorded under two reference numbers inflates frequency counts and can double-count impact. A matching rule on date, location, and description catches most duplicates, but someone must review the matches before the report is published.

## Analysis: trends, segments, and limits

Analysis turns validated data into a judgment. Three habits keep it honest.

First, compare like with like. A month-over-month trend is meaningful only when the method, scope, and threshold stayed constant. When a method changes, restate the prior period or mark the series as broken.

Second, segment before you summarize. Enterprise totals hide concentration. A rail operator may find that one region accounts for most of the exposure, or that most of the count comes from low-impact risks while most of the impact comes from two high-impact entries. Segmentation by region, risk category, or business process usually changes the decision.

Third, state the limit of the data. A risk score is an estimate built from assumptions. It can tell the board that exposure is concentrated in signaling systems; it cannot prove that a failure will occur next quarter. NIST SP 800-137 frames continuous monitoring as ongoing assurance that planned and implemented security controls are aligned with organizational risk tolerance. The alignment judgment needs the evidence and the assumptions, not just the score.

:::predict Continental Rail's March pack shows total exposure down 20 percent, driven mostly by the West region moving from 3.1 to 4.2 after it changed its scoring method. Should the board accept that exposure improved?

No. The West change is a measurement change, not evidence of risk reduction. The board should ask for the West risks to be restated on the old method or for the new method to be applied to the prior period, then compare. If the restated view still shows improvement, the improvement is real. If not, the pack describes a change in reporting, not a change in risk.

:::

## Worked example: rebuilding the monthly pack

The risk team rebuilds the pack in five steps.

1. List the decisions the pack supports: board oversight of the top ten risks, regional performance, and tolerance breaches.
2. Reduce the submission to the fields those decisions need: risk reference, region, owner, score, method, source date, and action status.
3. Map each region's score to the common five-point scale and publish the mapping with the pack.
4. Validate completeness against the risk register, trace five figures per region to source records, and merge duplicate incidents by matching date, location, and description.
5. Present the enterprise view with the regional detail and a separate line for method changes, so the board can see what moved and why.

The rebuilt pack shows that the true change from February to March is a 4 percent increase in exposure, not a 20 percent decrease. The difference comes from restating the West region on a consistent method and removing one duplicate incident. The board's decision changes from recognizing improvement to funding the signaling system control.

:::exam-lens Turning raw risk data into a validated view

Raw risk and control data becomes useful only after it is turned into a validated view that supports a decision. A scenario may describe scores from different scales added together, a total that fell because a unit did not report, duplicate incidents, a method change presented as improvement, or a sample traced to the wrong source. The work involves defining the question first, mapping sources to a common scale, testing completeness and accuracy, and keeping unit-level detail behind the aggregate. Common confusions include treating aggregation as simple addition, treating a reported total as complete without reconciliation, treating a method change as a risk change, and treating precision in the number as confidence in the estimate.

:::

:::warning The clean dashboard with no lineage

A dashboard that cannot show the source record behind a number is a risk in itself. Pick any figure on the page and ask for its source, extraction date, and calculation. If the answer takes more than a day, the reporting chain is broken somewhere. Fix the lineage before adding another chart, because a board decision built on an untraceable number cannot be defended when the number is challenged.

:::

## Back to Continental Rail's board

The head of risk presents the restated pack with the method changes, the duplicate, and the missing submissions called out. The board does not get a single number to remember. It gets a view it can question, which is what a risk report is for.

Objective 3C2 asks you to collect data for a purpose, aggregate it without losing its meaning, validate it against sources, and analyze it with its limits stated. That work is less visible than a dashboard, but it is what makes the dashboard trustworthy.
