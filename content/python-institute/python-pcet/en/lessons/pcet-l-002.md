---
id: pcet-l-002
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.2
lang: en
title: Trace a human mistake into a defect and an observed failure
summary: Distinguish the person's error, the resulting flaw in code, and the behavior a user observes.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET-30-01 Exam Syllabus
  checked: '2026-12-13'
  expect:
  - 'chain of issues: errors (human mistakes), defects (bugs), and failures (incorrect software behavior)'
  - defects can cause failures in software systems
- url: https://docs.python.org/3/tutorial/errors.html
  title: Errors and Exceptions
  checked: '2026-12-13'
  expect:
  - 'There are (at least) two distinguishable kinds of errors: syntax errors and exceptions'
- url: https://docs.python.org/3/reference/executionmodel.html
  title: Execution model
  checked: '2026-12-13'
  expect:
  - When a name is not found at all, a NameError exception is raised
  - an UnboundLocalError exception is raised
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A clinic's appointment reminder job sends a message with the wrong date for some bookings. During review, an analyst finds that a developer used the booking creation date where the appointment date was required. The operations lead needs a clear incident explanation that separates the person's action, the code flaw, and the externally visible outcome.
:::

## What you need to know

### Three terms describe different points in a chain

A human error is a mistake made by a person. It may occur while interpreting a requirement, designing a solution, writing code, reviewing a change, or configuring a system. In the clinic example, the developer may have misunderstood which date field the reminder needed. The mistake is associated with a human action or decision. It does not by itself describe what is stored in the software or what a patient sees.

A defect, also called a bug or fault, is a flaw in a work product. It could be an incorrect condition, a wrong variable, a missing validation, a bad configuration value, or an ambiguous requirement. If the code reads `created_at` instead of `appointment_at`, that source code contains a defect relative to the requirement. Defects can remain dormant. The affected code might not execute, or relevant data may not reach it, so users may not observe a problem every time.

A failure is an event in which a system's behavior differs from what is expected. When a reminder displays the booking creation date instead of the scheduled appointment date, that is a failure visible to the patient or clinic staff. A defect can cause a failure when execution reaches it under conditions that expose its effect. The relationship is causal, but the terms are not interchangeable.

The chain often appears as human error → defect → failure. It is not guaranteed that every human error creates a defect, every defect causes a failure, or every failure results from a recent human mistake. A requirement may be incomplete, a dependency may fail, an environment may differ, or several contributing conditions may combine. Incident analysis should collect evidence before assigning a cause.

### Why distinctions improve investigation

Teams investigate failures to restore service, understand impact, correct defects, and reduce recurrence. If a report only says “the developer caused the outage,” it jumps from a visible event to blame without describing the technical mechanism. A useful account records the observation, steps to reproduce it, relevant data, software version, timestamps, logs, and the expected behavior. Investigators then trace the execution path and compare it with requirements and design decisions.

The person who made an error is not automatically the only cause or the best prevention point. A reviewer may have lacked the requirement. The interface may use confusing names. Tests may have used dates where creation and appointment dates happened to match. A release process may have skipped the relevant suite. A corrective action can therefore improve requirements, code, tests, review, or deployment controls, depending on evidence.

Separating terms also improves test design. A test does not usually test a person's past mistake directly. It checks a work product or behavior that could embody a defect. A regression test reproduces the conditions of a previous failure and verifies the corrected behavior. A review might find a defect before execution, preventing a failure from reaching users. This is sometimes described as breaking or interrupting the chain early.

### Python errors and runtime behavior

Python reports syntax errors when it cannot parse source according to the language grammar. A missing colon can stop a module before its intended behavior runs. A syntactically valid program may instead raise an exception during execution. Examples include `NameError` for a name that cannot be found and `TypeError` for an operation used with an unsupported type. The exception report and traceback provide clues about where execution failed and what operation was attempted.

An exception is not automatically a software defect. A function may intentionally raise `ValueError` for invalid input, and a caller may handle that outcome correctly. Conversely, an application that catches every exception and continues can hide a serious defect or produce corrupted output. Determine the expected contract: should this input be rejected, transformed, retried, or processed successfully? Then compare the actual behavior with that contract.

Python's execution model also explains a less obvious case. If a name is assigned anywhere inside a function, Python treats it as local throughout that function unless declared otherwise. Reading that name before its local binding can raise `UnboundLocalError`, even when a global variable has the same spelling. The runtime exception is the observed failure mechanism; the misplaced assignment or mistaken scope assumption is the defect in the code; the programmer's misunderstanding may be the human error.

| Term | Where it exists | Clinic example | How testing or review can help |
|---|---|---|---|
| Human error | A person's action or decision | Misreads which date the reminder should use | Clear requirements and review prompts reduce misunderstandings |
| Defect | A work product such as code or configuration | Reminder function selects `created_at` | Static review or a targeted test can reveal the wrong field |
| Failure | Observed behavior in a particular execution | Patient receives the wrong appointment date | Reproduction and monitoring establish the impact and conditions |

## How it works in practice

The analyst begins with a concrete report: appointment `A-184` was created on March 2 for an appointment on March 9, but the reminder displayed March 2. The analyst records the service version, input record, output message, and expected result. The first question is not who typed the line. It is whether the event can be reproduced with the same data and software version.

A small Python reproduction makes the defect visible:

```python
def reminder_date(booking):
    return booking["created_at"]

booking = {
    "created_at": "2026-03-02",
    "appointment_at": "2026-03-09",
}

print(reminder_date(booking))
```

The code runs without a syntax or runtime error, but returns the wrong field for the reminder requirement. That mismatch is a behavioral failure when the message is sent. The source selection is a defect. A human error may have led to it, but additional evidence is needed to explain why it passed review.

A correction should encode the expected distinction in a repeatable test:

```python
import unittest
from reminders import reminder_date

class ReminderTests(unittest.TestCase):
    def test_uses_appointment_date(self):
        booking = {
            "created_at": "2026-03-02",
            "appointment_at": "2026-03-09",
        }
        self.assertEqual(reminder_date(booking), "2026-03-09")
```

The test uses different values for the two fields. If both dates were the same, the wrong-field defect could remain hidden while the test passed. The analyst also checks missing or malformed fields if the program contract defines their handling. A separate test might expect a clear exception for a missing appointment date rather than silently substituting another date.

Next, the team inspects why the defect entered the release. The requirement might have called the field “date” without distinguishing creation from appointment. Existing tests may have reused one timestamp for both fields. The code review checklist may not ask whether sample data distinguishes similar concepts. These are process observations, not proof that one person was careless. They point to changes that can reduce the chance of recurrence.

The team then checks whether the defect affected other reminders. Search logs and message records for the affected software version and relevant execution window. Estimate the number of reminders generated, identify whether follow-up contact is needed, and preserve the incident evidence. After fixing the code, run the focused regression test and the wider relevant suite. Confirm that deployment uses the corrected version and monitor subsequent output. A closed incident should connect the original failure, defect location, corrective change, regression evidence, and impact review.

### Worked diagnostic: one reminder exposes three different facts

Booking `A-184` was created on `2026-03-02` for an appointment on `2026-03-09`, and the message displayed the creation date. The wrong date in the sent message is the observed failure. The implementation reading `created_at` instead of `appointment_at` is the code defect relative to the requirement. A developer may have selected the wrong field while implementing the reminder, but that possible human error needs evidence such as the requirement wording, review notes, or change history. The data values make the defect reproducible because the two fields differ. Correct the field selection, add a regression test with these distinct dates, and inspect nearby records for impact. Do not collapse the investigation into a blame statement or call the exception-free run successful.

:::predict The reminder for booking `A-184` displayed `2026-03-02`, while the record has `appointment_at` set to `2026-03-09`; the code reads `created_at`. Which part is the failure, which part is the defect, and what should the regression test assert?
The displayed March 2 date is the failure, and selecting `created_at` instead of `appointment_at` is the defect. A regression test should use different values for both fields and assert that the reminder date is `2026-03-09`. Evidence about why the field was selected is needed before attributing a human error.
:::

```oca-lab
{
  "id": "pcet-l-002-separate-error-defect-failure",
  "type": "branch",
  "title": "Separate the reminder failure from its defect",
  "prompt": "Use distinct synthetic dates to trace observation, code, and corrective evidence.",
  "trademark": "Illustrative Python testing exercise based on Python documentation.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Synthetic record `A-184` has `created_at` equal to `2026-03-02` and `appointment_at` equal to `2026-03-09`. The reminder displays March 2 because `reminder_date` returns `booking['created_at']`. Which description is accurate?",
      "choices": [
        {
          "label": "The developer's action is the failure, and the displayed date is the human error.",
          "verdict": "avoid",
          "outcome": "This reverses a work-product flaw and the observed system behavior, and assigns blame without evidence.",
          "explain": "Classify the output and code separately before investigating causes."
        },
        {
          "label": "There is no defect because the Python function returned a string without raising an exception.",
          "verdict": "avoid",
          "outcome": "Successful execution does not establish that the value matches the required appointment date.",
          "explain": "Compare actual output with the approved criterion."
        },
        {
          "label": "The displayed March 2 date is the failure, and selecting `created_at` is the defect relative to the requirement.",
          "verdict": "best",
          "outcome": "The observation and the flawed source selection are described at their correct points in the chain.",
          "explain": "A possible human error needs separate evidence from the requirement and change history.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A fix changes the function to return `booking['appointment_at']`. Which regression evidence is strongest for this specific defect?",
      "choices": [
        {
          "label": "Use different creation and appointment dates and assert the result is `2026-03-09`.",
          "verdict": "best",
          "outcome": "The test would fail for the old field selection and pass for the corrected behavior.",
          "explain": "Distinct values make the wrong-field defect observable."
        },
        {
          "label": "Use the same date for both fields and assert the reminder contains a date.",
          "verdict": "avoid",
          "outcome": "The old implementation could pass because both candidate fields have the same value.",
          "explain": "Choose fixture data that distinguishes the fields."
        },
        {
          "label": "Only check that no exception was raised.",
          "verdict": "avoid",
          "outcome": "A wrong date can be returned with no runtime error.",
          "explain": "Assert the expected value derived from the requirement."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling every failure a bug.** A failure is observed behavior; investigate the responsible defect or external condition separately.
- **Treating a defect as proof of individual negligence.** Record the work-product flaw and examine requirements, review, data, and controls.
- **Assuming every defect always fails.** Identify the execution and data conditions that activate its effect.
- **Assuming every exception is unexpected.** Compare it with the function's documented input and error contract.
- **Using identical test values for similar fields.** Choose data that makes an incorrect field selection visible.
:::

:::exam-lens Exam focus
- Distinguish human mistakes, flaws in work products, and incorrect observed behavior.
- Explain how a defect may cause a failure only under particular conditions.
- Use testing or review to detect a defect before it affects users.
- Interpret Python syntax errors and runtime exceptions as evidence, then trace them to expected behavior.
:::

## Summary

- A human error is a person's mistake, a defect is a work-product flaw, and a failure is observed incorrect behavior.
- Defects can remain dormant until an execution and input expose their effect.
- Exceptions may be expected contract behavior or evidence of an unintended defect.
- Reproduction, distinct test data, and traceable incident records support accurate diagnosis.
- Prevention can improve requirements, code, tests, reviews, and release controls.
