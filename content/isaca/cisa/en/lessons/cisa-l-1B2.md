---
id: cisa-l-1B2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1B2]
title: "Design tests and samples that support the conclusion"
summary: "An online lender processed 18,000 customer access changes during a quarter. The auditor needs evidence about approval and privileged overrides but cannot inspect every record manually."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Audit Testing and Sampling Methodology", "Audit Evidence Collection Techniques"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["methodology and set of procedures for conducting assessments of security and privacy controls", "analyzing assessment results"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
An online lender processed 18,000 customer access changes during a quarter. The auditor needs evidence about approval and privileged overrides but cannot inspect every record manually.
:::


## The population comes before the sample

Sampling is a way to examine less than the full population while drawing a conclusion about that population. It does not repair a poor population. Before selecting records, the auditor must identify what counts as an item, where the records come from, and whether the population covers the entire period and system boundary. If the population excludes service accounts or manual changes, a sample from the export cannot support a conclusion about those omitted events.

The lender's access export contains 18,000 changes. The auditor should determine whether the export includes additions, modifications, removals, emergency actions, and changes performed through vendor support. Reconcile its counts to another source, such as a system event report or service desk register. Investigate gaps before choosing sample items. A complete population should also have stable identifiers, timestamps, actors, and enough detail to apply the test criteria.

Define the test objective before picking records. The auditor may test whether changes had approval before implementation, whether privileged overrides were logged and independently reviewed, or whether terminated users lost access promptly. Each objective uses a different attribute and may need a distinct population. Combining unlike transactions into one sample can obscure exceptions and produce an ambiguous result.

:::brief An export that misses the risky path
The access administrator exports ordinary employee changes from the identity system. Emergency administrator changes are stored in a separate event log. If the auditor selects a random sample from the export alone, the sample can never include an override. The first task is to combine or separately test the populations, then document the boundary and reconciliation.
:::

## Decide whether sampling fits the question

Sampling is useful when a population is large and the auditor can select items through a defined method. It is not always necessary. For a small number of high-impact transactions, inspecting all items may be practical. The auditor may also target specific unusual records to investigate a known concern. Targeted selections can find issues, but do not by themselves support a statistical estimate about all items.

The sampling unit must match the test. For access approval, a unit might be one access change. For user removal, it might be one termination event. For a batch job, the unit might be one scheduled run or one job configuration. If the unit is unclear, the auditor may count the wrong thing or test only part of the control.

Consider the nature of the evidence and control frequency. A daily reconciliation may produce 90 executions in a quarter. An access review may occur twice a year. A population of events is not necessarily the same as a population of control operations. If the conclusion concerns whether the review was performed, sampling review cycles may be more relevant than sampling each account listed in one review.

## Choose a sampling approach that fits the risk

Statistical sampling uses probability-based selection and statistical evaluation. It can support estimates about a population with a stated level of sampling risk when designed and executed correctly. Nonstatistical sampling relies on professional judgment rather than probability theory. It can be appropriate for focused testing, but the auditor should not present its results as a statistical projection.

Attribute sampling evaluates whether an item has a characteristic, such as documented approval. Monetary unit sampling selects monetary values and is often used when the audit question concerns overstatement in a recorded amount. Discovery sampling may be useful when the auditor is looking for a rare exception. These methods have different purposes. Select one based on the assertion and risk, not because a spreadsheet tool offers it by default.

Risk affects sample design. A high consequence, expected deviation, weak control history, or low tolerance for error may call for more persuasive evidence. The sample size also depends on the population, desired confidence, and expected deviation when statistical methods are used. Avoid claiming a universal sample size. A fixed number copied from a prior audit may be inappropriate after a process change or a different objective.

| Planning choice | Question to resolve | Example for access changes |
| --- | --- | --- |
| Population | Which complete set supports this objective? | Employee changes plus separately recorded privileged overrides |
| Unit | What single item will be selected and evaluated? | One change event with an actor, time, target, and approval record |
| Method | Is the goal projection, focused testing, or rare-event detection? | Probability sample for a rate estimate, targeted records for a known bypass |
| Attribute | What must be present for an item to pass? | Valid approval before implementation by an authorized person |
| Tolerance | How many or what rate of deviations can the conclusion accept? | Defined against the control objective and risk, not chosen after results |

## Select items without introducing bias

For probability sampling, selection should give each population item a known chance of selection under the chosen design. A random-number method can support this when the population is stable and items have unique identifiers. Systematic selection can be useful if the starting point is randomized and the ordering does not create a hidden pattern. Haphazard selection is not the same as random selection. Choosing records that are easy to retrieve can bias the sample toward clean, well-documented cases.

Stratification can separate items with meaningfully different risk characteristics. The auditor might analyze privileged changes separately from routine changes, or divide transactions by service, location, or month. This can improve focus, but the strata and conclusions should be documented. If riskier items are oversampled, the auditor must not simply combine pass rates as if every population item had equal selection probability.

Targeted selection may be appropriate for judgmental testing. The auditor can choose emergency changes, changes near a release, records with missing fields, or actions by unusual accounts. This is a way to investigate specific risk indicators, not a basis for estimating the population's overall error rate. State that distinction when reporting.

## Define the pass condition before inspection

Before testing, define the criteria for a passing item. For an approval test, identify who was authorized, what approval evidence is acceptable, and whether approval must precede implementation. A ticket created after a change may document the event but fail a prior-approval requirement. A supervisor's name in a comment may not prove the supervisor approved the specific action.

Define what happens when evidence is unavailable. A missing approval record may be a deviation, an evidence retention problem, or a population issue. The team should not reclassify it as passing merely because the owner says approval occurred. It should seek corroboration and apply the documented criterion consistently. If a valid alternate source exists, record why it is reliable.

## Evaluate exceptions and expand carefully

An exception should be described precisely. Identify the selected item, failed attribute, evidence inspected, and applicable criterion. Then determine whether it is isolated or related to a common cause. A late approval, a shared account, and a missing record can indicate different weaknesses. Avoid grouping unlike exceptions under a vague heading such as “process not followed.”

If the sample contains more deviations than expected, pause and reassess. The auditor may need to increase testing, inspect a targeted subset, investigate a control design issue, or revise the risk assessment. Additional sample items should answer a defined question. Adding records until the result looks favorable is unacceptable. If the population changes after extraction, preserve the original population and explain how the revised set was created.

For a statistical sample, apply the selected method's evaluation rules, including treatment of nonresponses and deviations. Consider sampling risk and the confidence needed for the planned conclusion. For a judgmental sample, describe the selection rationale and avoid statistical projection. In either case, connect the result to the tested population and scope.

## Work through the lender test

The auditor first obtains employee and privileged-change populations for the quarter. The totals are reconciled to identity-system events and service desk records. Next, ordinary and privileged changes are separated because their approval paths differ. The auditor defines prior approval as an authorized approver's recorded decision before the change was implemented. For the privileged population, the auditor also tests whether emergency use was logged and subsequently reviewed.

The auditor selects records using the documented method, preserves the selection list, and records the evidence for each item. If the system shows a change before approval, the auditor marks a deviation and checks whether a valid emergency path applied. If the ticket is missing, the auditor seeks system and workflow evidence without allowing the process owner to redefine the criterion. Results are evaluated by population and reported with the selection method and limitations.

This process supports a conclusion about approval and oversight. It does not automatically prove that every access right is appropriate, that every user is authorized, or that the identity service is secure. Those require separate objectives and tests.

## Keep the conclusion within the sample's reach

Report the population, period, selection method, sample size, criteria, deviations, and evaluation approach. For a judgmental sample, say that selection was targeted and does not provide a statistical estimate. For statistical work, explain the projection and uncertainty at the level appropriate for the report. State if the population was incomplete, if evidence was unavailable, or if the sample was adjusted.

The audit lead should preserve reproducibility. Another reviewer should be able to identify the population, see how selected items were chosen, inspect the pass criteria, and follow each exception to its evidence. Keep the query, randomization method, filtering logic, and any reconciliation. A spreadsheet with an unexplained sort is not a defensible sample record.

## What this objective tests

Look for population completeness, a clearly defined unit, an appropriate selection method, and pass criteria set before testing. Distinguish statistical projection from judgmental selection. When a deviation appears, investigate it and assess the effect without changing criteria after the fact. The best answer supports the intended conclusion and states the limits of the sample.

:::exam-lens A sample is only as sound as its population
Choose the action that establishes what was eligible for selection, selects items using a method suited to the objective, and evaluates deviations against predefined criteria. Avoid broad claims from an incomplete or convenience-based set.
:::
