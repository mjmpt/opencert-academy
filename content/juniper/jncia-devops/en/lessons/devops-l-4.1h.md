---
id: devops-l-4.1h
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Select JSNAPy operators for network checks"
summary: "Match element-existence, equality, range, and snapshot-comparison operators to the operational question."
scenario: "An audit script must check required elements and compare selected values before and after maintenance."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-snapshot/snapshot-python/topics/concept/automation-junos-snapshot-python-operators-summary.html
    title: "Junos Snapshot Administrator in Python Test Operators Summary"
    checked: 2026-12-19
    expect: ["test operators", "Test if the XML element value is within a given numeric range"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-snapshot/snapshot-python/topics/example/automation-junos-snapshot-python-test-file-creating.html
    title: "Example: Creating Junos Snapshot Administrator Test Files"
    checked: 2026-12-19
    expect: ["tests_include heading", "detail sections"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An operations team is building JSNAPy checks for a maintenance run. It needs to confirm that an expected routing element exists, that a numeric counter remains within an allowed range, and that a selected value has not changed unexpectedly. The first test file uses the same equality operator for every condition. Some checks fail because they ask the wrong question. You need to select test operators based on the type of data and the intended comparison.
:::

## What you need to know

### A test operator expresses a specific assertion

JSNAPy test files define which command or RPC output to collect, which XML nodes to inspect, and what condition to evaluate. An operator describes the assertion applied to the selected data. The test should answer one clear operational question: does an element exist, does a value equal a known value, is a number within limits, or did the value change between snapshots?

Choose the operator after defining the expected condition. A check for a required interface element is not the same as a check that a counter is below a threshold. A comparison between snapshots is different from checking one snapshot. If the test operator does not match the meaning of the field, the result can be misleading even when the XML selection is correct.

### Use existence checks for required elements

An existence operator can confirm that a required element appears in a snapshot. This is useful for data that must be present, such as a required neighbor entry or configuration value. A lack of the element should fail when absence indicates a problem. Avoid `ignore-null` for data that is required, because the tool can skip tests when selected XPath nodes are absent.

If the field is optional, document why it may be absent and decide whether a skipped test is acceptable. A missing node can indicate a feature is not configured, an RPC did not return expected data, or the XPath is wrong. The team should not suppress every missing node by default.

### Use equality and membership for exact values

Equality checks compare an XML string or integer with a specific value. Use them for a known status, protocol mode, or identifier. If the device can validly return one of several states, a membership test can check whether the value appears in an allowed set. These checks are precise when the expected values are stable and documented.

Exact matching can be too strict if the operational need is a range or category. For example, a counter that increases during normal operation should not be required to equal its previous value. Define the allowed change or range instead. Conversely, do not use a loose range check when the task requires an exact administrative state.

### Use numeric operators for thresholds

Numeric comparisons can test a value against a range, a greater-than condition, or a less-than condition. Define units and inclusive or exclusive boundaries in the test plan. Confirm the XML value parses as a number. A string field that looks numeric can produce unexpected results if the test treats it as an integer without verifying the representation.

Choose a threshold based on documented operational requirements, not an arbitrary number. If the counter is cumulative, a check of one snapshot may need a different interpretation than a comparison across two snapshots. Include the relevant collection interval in the run record when it affects the meaning of the value.

### Compare snapshots when change is the question

Some operators compare data elements across two snapshots. A no-difference test can verify that a value remained the same. A delta operator can compare the change in a value with an allowed amount or percentage. List comparison operators can detect items added or removed between snapshots. A diff report can show changes without deciding whether those changes are acceptable.

Do not treat every difference as a failure. Maintenance may intentionally change software version or interface state. Define which differences are expected and which require action. A test file should encode the acceptance condition, while the snapshot diff supplies evidence of what changed.

| Operational question | Suitable operator category | Example interpretation |
|---|---|---|
| Is the required node present? | Element existence | A missing node fails the check |
| Does state equal a required value? | String or integer equality | The observed state must match the specified value |
| Is a value inside limits? | Numeric range | Both boundaries define an allowed interval |
| Did a numeric value change too much? | Delta | Change is compared with a permitted amount |
| Were list entries added or removed? | List comparison | Compare membership between snapshots |
| What changed without pass criteria? | Diff operation | Display differences for operator review |

## How it works in practice

For maintenance validation, define three separate checks. First, an existence condition confirms the expected OSPF neighbor record is present. Second, an equality condition checks its adjacency state. Third, a numeric range condition checks a counter where the team has documented an acceptable threshold. Each test has a descriptive name and an error message that says which operational requirement failed.

Collect the pre-maintenance snapshot with the same commands, scope, and device identity used after maintenance. Run the tests on the post-maintenance snapshot. If an element is absent, determine whether the device returned unexpected XML or whether the service is actually missing. If the equality check fails, inspect the reported state. If the counter falls outside the range, compare the actual value and collection period with the threshold requirement.

Keep the raw snapshot and JSNAPy report with the change evidence. A failed test should include enough context to identify the device and selected field. Do not change the test threshold during the maintenance window merely to make the check pass. If the threshold is wrong, document the issue and review a corrected test outside the active run.

:::warning Common pitfalls
- Using equality for a counter that is expected to change over time.
- Using a range operator without defining units or limits.
- Skipping missing nodes that should be required for service health.
- Treating every snapshot difference as a failure, even when the change was planned.
- Changing a test during a maintenance run to suppress an unexpected result.
:::

:::exam-lens Exam focus
- Match element existence, equality, range, delta, and list comparisons to their use cases.
- Distinguish a snapshot diff from a pass/fail test condition.
- Explain why missing nodes and `ignore-null` need deliberate treatment.
- Recognize the need for comparable snapshots and documented thresholds.
:::

:::predict The pre-change snapshot contains `xe-0/0/1` with an expected numeric queue count of 8, and the post-change snapshot contains the same interface with a count of 12 inside the approved range of 8 to 16. Which checks answer presence, threshold, and unintended-change questions?
Use an existence operator to require the interface element, a numeric range operator to test the count against 8 through 16, and a snapshot comparison when the question is whether a selected value changed. Equality alone would only test a fixed value and would not express the allowed interval. Review each failed assertion against the maintenance record before treating it as a device fault.
:::

```oca-lab
{
  "id": "jncia-devops-41h-operator-review",
  "type": "branch",
  "title": "Choose JSNAPy assertions",
  "prompt": "Select checks from the recorded maintenance evidence.",
  "start": "required-element",
  "nodes": {
    "required-element": {
      "prompt": "The post-change snapshot lacks the required `protocol-state` element on `xe-0/0/1`. What should the test assert?",
      "choices": [
        {
          "label": "Use an existence check for the required element, then report its absence for investigation.",
          "next": "counter-range",
          "verdict": "best",
          "outcome": "The test checks the documented prerequisite directly",
          "explain": "The acceptance condition is that a named element exists. An existence assertion identifies that precise gap without inventing a value for an element that is not present."
        },
        {
          "label": "Compare a numeric value from a different interface and treat a match as proof that this element exists.",
          "verdict": "avoid",
          "outcome": "Evidence from another field cannot satisfy the requirement",
          "explain": "The ticket names one element on one interface. A value from elsewhere does not establish that the required path is present."
        }
      ]
    },
    "counter-range": {
      "prompt": "A queue counter is 12 and the maintenance acceptance range is 8 through 16. Which assertion matches the recorded criterion?",
      "choices": [
        {
          "label": "Require equality to 8 because that is the lower bound written in the change record.",
          "verdict": "avoid",
          "outcome": "A boundary value was mistaken for the complete acceptance interval",
          "explain": "Equality to the lower limit would reject the observed value of 12 even though it falls inside the approved interval."
        },
        {
          "label": "Apply the numeric range operator with inclusive bounds 8 and 16, then compare the result with the approved baseline.",
          "verdict": "best",
          "outcome": "The assertion reflects the full permitted interval",
          "explain": "The value 12 satisfies both stated bounds. A range check represents the policy and leaves snapshot comparison available for separate change detection."
        }
      ]
    }
  },
  "trademark": "Illustrative JSNAPy operations exercise. Juniper and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```

## Summary

- JSNAPy operators encode assertions about selected data.
- Use existence for required nodes, equality for exact values, and numeric operators for thresholds.
- Use comparison operators when the question concerns change between snapshots.
- A diff displays changes; test conditions decide whether those changes meet requirements.
- Missing values, thresholds, and planned changes need explicit review.
