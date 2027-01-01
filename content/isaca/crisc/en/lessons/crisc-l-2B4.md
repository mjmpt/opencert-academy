---
id: crisc-l-2B4
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2B4]
title: "Choosing a risk analysis method that fits the decision"
summary: "Compares qualitative, semi-quantitative, and quantitative risk analysis methods, shows how scenario estimates turn frequency and loss into a defensible range, and explains how analysis differs from risk evaluation."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk analysis methodologies"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments"
    checked: 2027-01-01
    expect:
      - "guidance for conducting risk assessments"
      - "risk assessments, carried out at all three tiers in the risk management hierarchy"
      - "providing senior leaders/executives with the information needed to determine appropriate courses of action in response to identified risks"
  - url: https://csrc.nist.gov/pubs/ir/8286/a/r1/final
    title: "NIST IR 8286A, Identifying and Estimating Cybersecurity Risk for ERM"
    checked: 2027-01-01
    expect:
      - "illustrate risk tolerance, risk appetite, and methods for determining risks in that context"
      - "additional detail regarding risk guidance, identification, and analysis"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk analysis a process by which the frequency and magnitude of it risk scenarios are estimated"
      - "risk evaluation the process of comparing estimated risk against given risk criteria to determine the significance of the risk"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northgrid Power's control system upgrade

Northgrid Power plans to replace the remote terminal units on its transmission network over eighteen months. The board asks for a risk figure it can compare with the project budget. The engineering team brings a heatmap with red, amber, and green boxes and no explanation of how the colors were chosen. The regulator asks how the utility estimated the chance of a control system compromise and what evidence supports the estimate. The risk team has three weeks to produce an analysis that serves both the investment decision and the regulatory review.

:::

## The method follows the decision

A risk analysis method is a set of rules for turning uncertainty into a statement someone can act on. The method should match the decision. A team choosing between two office locations needs a quick comparison. A board approving a fifteen-year grid investment needs estimates that can be challenged and compared with financial figures. A regulator asking about a safety scenario needs the assumptions, sources, and range behind the answer.

NIST SP 800-30 provides guidance for conducting risk assessments of federal information systems and organizations, and it places assessments at all three tiers of the risk management hierarchy. Its stated purpose is to give senior leaders and executives the information they need to choose a course of action in response to identified risks. That purpose is a useful test for any method: does the output tell a decision maker what changes if they choose one option over another?

NIST also describes risk assessment as a systematic examination of risk using disciplined processes, methods, and tools. Systematic means the steps are repeatable and the assumptions are visible. A method that produces a different answer depending on who runs the workshop is not disciplined, even if the workshop is lively.

## Three families of method

Most methods fit into three families, with hybrids in between. The table compares them on the questions that matter for selection.

| Family | What it produces | Good for | Main limit |
|---|---|---|---|
| Qualitative | Ratings such as low, medium, high from defined criteria | Screening many risks, building a shared view | Ratings hide the size of the loss and resist comparison with money |
| Semi-quantitative | Scores built from ranked scales, often multiplied or weighted | Comparing risks across a portfolio with limited data | Scales imply precision they do not have if the anchors are vague |
| Quantitative | Estimated frequency and loss, often as ranges and expected values | Major investments, insurance, regulatory questions | Needs data and calibrated estimates; false precision is a risk |

The ISACA glossary defines risk analysis as a process that estimates the frequency and magnitude of IT risk scenarios. That definition applies to all three families. The difference is the form of the estimate: a label, a score, or a distribution. Whichever form you choose, the analysis should state what the frequency estimate means, events per year or a probability over a period, and what the magnitude covers, such as direct cost, downtime, regulatory penalty, or harm.

## Scenario analysis: describing frequency and magnitude

A scenario is a short story about how a threat event reaches an asset and what follows. It gives the analysis something concrete to estimate. NIST IR 8286A describes documenting the likelihood and impact of threat events through risk registers that feed the enterprise risk profile, and it offers methods for determining risks in the context of stated tolerance and appetite.

A useful scenario has five parts: the threat source, the vulnerability or condition it exploits, the event, the asset or process affected, and the consequence. For Northgrid: an external actor exploits an unpatched remote access service on a substation gateway, gains control of switching commands, and causes an unplanned outage across two feeders. With that description, engineers can argue about likelihood and operations staff can argue about impact. Without it, the debate drifts between different imagined events.

The ISACA glossary also defines a risk factor as a condition that can influence the frequency, magnitude, and ultimately the business impact of a scenario. Factors such as patch lag, network segmentation, and operator training belong in the analysis as drivers of the estimate. They also show where a control change would move the number.

## A worked example: expected loss at Northgrid

Northgrid compares two scenarios for the replacement program. The figures are illustrative estimates produced with the engineering team, and each is given as a range before a central value is chosen.

| Scenario | Frequency per year | Loss per event | Expected annual loss |
|---|---|---|---|
| Substation gateway compromise causes a two-feeder outage | 0.2 (range 0.1 to 0.4) | $3 million (range $2 million to $5 million) | $600,000 |
| Failed firmware update causes relay misoperation | 0.05 (range 0.02 to 0.1) | $15 million (range $8 million to $20 million) | $750,000 |

The calculation is simple: expected annual loss equals frequency times loss per event. The second scenario has the higher expected value, 750,000 against 600,000, even though it is much less likely. That result often surprises teams who rank by likelihood alone. It also does not end the discussion. The ranges overlap, the loss estimates have different confidence, and the second scenario may be reduced by a staged rollout that the first cannot use.

The team presents three things to the board: the central estimates, the ranges, and the assumptions behind each range. It also shows the effect of a proposed control. If a staged firmware rollout cuts the frequency of the second scenario from 0.05 to 0.02, its expected annual loss falls to 300,000 at the same loss estimate. The board can now compare the control cost with a change in expected loss, and it can see how sensitive that comparison is to the assumptions.

## Calibration, bias, and the quality of inputs

Quantitative estimates are only as good as the people and data behind them. Two biases appear often. Anchoring happens when a team starts from a vendor figure or last year's estimate and adjusts too little. Optimism happens when the people who own a system estimate its failure rate and its recovery time. Both are reduced by asking for ranges first, using independent estimates, and comparing past estimates with what actually happened.

Calibration is the practice of checking whether estimated probabilities match outcomes over time. A team that says a scenario has a 10 percent annual chance should expect roughly one occurrence in ten years, and it should review the record. Where data is scarce, structured expert judgment with documented reasoning is better than a single number with no source. The analysis should also record what evidence was unavailable, because a missing data source is a risk to the analysis itself.

The ISACA glossary separates analysis from evaluation. Risk evaluation compares the estimated risk with given risk criteria to determine its significance. That separation matters: the analysis produces frequency and magnitude, while the evaluation decides whether the result is acceptable against appetite and tolerance. Mixing the two produces circular reasoning, where a risk is rated high because it is unacceptable and unacceptable because it is rated high.

## Documenting the method and its assumptions

An analysis that cannot be repeated is an opinion with a spreadsheet. The method note should be short enough to read and specific enough to reproduce. Include the scope, the scenario statements, the scales or models used, the data sources and their dates, the assumptions, the people consulted, and the sensitivity of the result to the main assumptions.

Keep the method note beside the result, not in a separate folder. When a regulator or an auditor asks how the estimate was produced, the answer should be one document away. When a control changes, the note shows which input should move and which should stay fixed.

:::predict Northgrid's board asks for a single number for the gateway compromise scenario and rejects the range as indecisive. What should the risk team provide?

Provide the central estimate with its range and the assumptions that drive the range, and explain what decision the range supports. A single number without a range invites false confidence and cannot show how a control changes the estimate. The team can still give the board a headline figure, 600,000 in expected annual loss, while keeping the range and the main drivers visible. If the board needs a firmer number for a decision, the right response is more evidence or a narrower scope, not a quieter range.

:::

:::exam-lens Selecting qualitative or quantitative analysis methods

Choosing and using risk analysis methods means separating analysis from evaluation, rating, and response selection. A scenario may give you a decision, a data set, and two candidate methods, or it may show a heatmap being used where a financial comparison is needed. Fit is the test: qualitative methods for screening and shared understanding, quantitative methods for major investments and regulatory questions, and a documented range when estimates are uncertain. Common confusions include treating a risk rating as an analysis, comparing scores built on different scales, and presenting a point estimate as if it were measured fact. Another trap is jumping from analysis to response without evaluating the result against appetite and tolerance.

:::

:::warning A heatmap is not an estimate

A heatmap is a presentation of ratings. If the underlying criteria are vague, the colors look precise while the judgment behind them stays hidden. Two teams can both place a risk in the red box for different reasons and with different expected losses. Before a heatmap drives funding, ask what frequency and magnitude the red box implies, who assigned it, and what evidence supports the placement. If nobody can answer, the map is a conversation starter, not a basis for a major decision.

:::

## Back to Northgrid's regulatory review

Northgrid delivers two products. The investment case carries the scenario table with ranges, expected annual loss, and the sensitivity of the result to the staged rollout. The regulatory response carries the method note: how scenarios were built, which threat reports and incident data were used, who was consulted, and where evidence was thin.

The regulator does not approve the estimate. It confirms that the utility can explain how it reached the number and how it would notice if the assumptions changed. The board approves the program with a condition that the firmware rollout be staged and that the frequency estimate be revisited after the first year. The analysis did its job: it turned a colored box into a decision with a reason and a review point.
