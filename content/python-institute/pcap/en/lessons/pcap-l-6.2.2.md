---
id: pcap-l-6.2.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-6.2.2]
lang: en
title: "Communicating, reviewing and validating changes in team workflows"
summary: "Issue descriptions, specific code review comments, responses to feedback, automated tests and continuous integration, and the checks that decide whether a change is ready to merge."
origin: ai-draft
sources:
  - url: https://devguide.python.org/getting-started/pull-request-lifecycle/
    title: "Lifecycle of a pull request (Python Developer's Guide)"
    checked: 2026-12-23
    expect: ["Keeping continuous integration green", "The entire test suite needs to"]
  - url: https://devguide.python.org/testing/
    title: "Running & writing tests (Python Developer's Guide)"
    checked: 2026-12-23
    expect: ["Running and writing tests"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Participate in code reviews by examining proposed changes and providing specific, constructive feedback"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Review feedback needs a reproducible case

A team receives a bug report: the invoice export writes a blank line between records when a customer has no discount. A developer opens an issue with the steps to reproduce, the expected output, the actual output and the file that shows the problem. A second developer writes a fix and opens a pull request. The reviewer finds one unclear name and one missing test. The fix passes the automated tests, but the continuous integration job fails on a style check. The team lead asks three questions before the merge: is the issue clear, is the review feedback specific and answered, and does the automated check confirm the change? This lesson covers how to communicate and validate a change in a team workflow, with the same care as the code itself.

## Review evidence, specific comments, and CI outcomes

### Issues describe the work

An issue is a record of a requirement, a defect or a task. Its description should let someone else understand the problem without asking questions. A good issue states the expected result, the actual result, the steps to reproduce, and the version or environment. It should also name the decision that is still open. The syllabus asks you to use issue descriptions, task records and project documentation to communicate requirements, defects, progress and development decisions. Keep the record current, so that the next person can see what was decided and why.

### Code review is specific and constructive

The syllabus asks you to take part in code reviews by examining proposed changes and giving specific, constructive feedback. A review comment is specific when it names the line, states the concern and suggests a direction. "This is unclear" is not specific. "The name `x` does not say what the value is, so `invoice_total` would help the next reader" is specific.

The Developer's Guide describes review as part of the pull request lifecycle. Reviewers comment on the proposed change, and the author answers the comments. Both sides keep the discussion focused on the code, and they record the outcome of each comment, even when the comment is closed without a change.

### Responding to feedback

The syllabus asks you to respond to review feedback by clarifying decisions, revising code where appropriate, and documenting the resolution. A response can be a new commit, a short reply that explains why the code stays as it is, or a question. Do not ignore a comment. A reply such as "done in the next commit" or "I kept the name because the field uses it in the report" is enough. If the reviewer and the author disagree, the decision belongs in the issue or the pull request, so that the next reader can see it.

### Automated tests and continuous integration

Automated tests run the same checks on every change, without a person having to remember them. The Developer's Guide says that the entire test suite needs to run without failure because of your changes. It also describes keeping continuous integration green. Continuous integration (CI) is a service that runs the agreed checks on every push, often in a clean environment. Because every contributor gets the same result from the same checks, CI gives consistent feedback on shared code.

A change is ready to merge when the review comments are answered, the required tests pass, and the CI checks are green. A failing check is a signal to read the output, not a reason to merge anyway. Automated tests cannot judge readability or design, so the human review still matters.

## Describe and verify an exact regression

The example below shows one review thread on a small function. The function formats an invoice line. Each step is a message or a check, so the flow is easy to follow.

```python
# Before the change
def line_text(name, amount):
    return name + ": " + str(amount) + "\n\n"

# After the author's fix
def line_text(name, amount):
    return f"{name}: {amount}\n"
```

The reviewer writes a comment on the change:

> The extra `\n` at the end of the old version creates the blank line in the export. The new version keeps one newline. Please add a test for a name with no discount so the blank line does not come back.

The author responds in the review thread and adds a test:

```python
import unittest

class TestLineText(unittest.TestCase):
    def test_one_newline_at_end(self):
        self.assertEqual(line_text("Ana", 12), "Ana: 12\n")

    def test_no_blank_line(self):
        self.assertFalse(line_text("Ben", 0).endswith("\n\n"))
```

Trace the test results:

1. `line_text("Ana", 12)` builds `"Ana: 12"` and adds one newline, which gives `"Ana: 12\n"`. The first test passes.
2. `line_text("Ben", 0)` gives `"Ben: 0\n"`. It does not end with two newlines, so `endswith("\n\n")` is false, and `assertFalse` passes.
3. The CI service runs the same test command on the pull request. Both tests pass, and the job reports success.

The style check that fails in the scenario is a separate job. The author reads its output, sees a line that is too long, and splits the line. The author then pushes the new commit. CI runs again, and the pull request shows a green result. The reviewer marks the thread resolved and approves the change.

The team lead checks the three questions. The issue states the expected output and the steps. The review thread shows the comment, the answer and the new test. The CI result is green. The change is ready to merge.

## Comparison: review comment styles

| Style | Example | Useful? | Why |
|---|---|---|---|
| Vague | "This is confusing." | no | the author cannot act on it |
| Specific | "Rename `x` to `invoice_total`." | yes | names the change |
| Constructive | "Add a test for the blank case so it stays fixed." | yes | gives a reason and a next step |
| Personal | "You always write this badly." | no | attacks the person, not the code |

## Turn one review finding into a demonstrable test

The [Python Developer's Guide review workflow](https://devguide.python.org/getting-started/pull-request-lifecycle/#keeping-continuous-integration-green) recommends identifying the actual failing check and passing its evidence to the author. The review below concerns a synthetic duration formatter.

```python
def hours_and_minutes(total):
    return divmod(total, 60)

assert hours_and_minutes(60) == (1, 0)
assert hours_and_minutes(61) == (1, 1)
print(hours_and_minutes(60))
```

A useful review comment can state that the exact boundary is 60 minutes and include the actual incorrect result, such as a prior version reporting `(0, 60)`. The proposed fixture isolates an inclusive boundary, and a second case checks the remainder after crossing it. The author can reproduce the mismatch and verify a correction without rereading the entire ticket. The final review should compare the test result with the approved display contract. Python tuple arithmetic is one part of that contract, and the final string formatting may need its own check if the change affects what a user sees.

## Keep review approval grounded in behavior

1. **Writing an issue without the expected result.** The reader cannot tell whether the behaviour is a bug. State both results.
2. **Vague review comments.** Name the line and the reason. Suggest a direction.
3. **Leaving a comment without a reply.** Every comment needs a response, even a short one.
4. **Merging with a failing check.** Read the failure. Fix it, or document why it does not apply.
5. **Trusting tests alone.** Tests check behaviour. A reviewer still checks design, naming and risk.

## Trace review evidence, specific comments, and ci outcomes for the exam

- Write or judge an issue description that states the expected result, the actual result and the steps.
- Recognise a specific, constructive review comment, and choose the response that resolves it.
- Explain how automated tests and continuous integration give the same checks to every contributor.
- Decide whether a change is ready to merge from review outcomes and check results.

## Review the review evidence, specific comments, and ci outcomes contract

- Issues and task records communicate requirements, defects and decisions, so keep them complete.
- Review comments are specific, constructive and focused on the code.
- Respond to every comment with a clarification, a revision or a documented decision.
- Automated tests and continuous integration run the agreed checks on every change.
- A change is ready to merge when reviews are resolved and the required checks pass.
- A passing check does not replace human review of design and readability.
