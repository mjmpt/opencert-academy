---
id: pcap-l-6.2.2b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-6.2.2]
lang: en
title: "Responding to review feedback and documenting decisions"
summary: "How an author answers each review comment with a clarification, a revision or a documented decision, how to keep the history readable, and how to record why the final design was chosen."
origin: ai-draft
sources:
  - url: https://devguide.python.org/getting-started/pull-request-lifecycle/
    title: "Lifecycle of a pull request (Python Developer's Guide)"
    checked: 2026-12-23
    expect: ["When people start adding review comments", "Keeping continuous integration green"]
  - url: https://devguide.python.org/getting-started/git-boot-camp/
    title: "Git bootcamp and cheat sheet (Python Developer's Guide)"
    checked: 2026-12-23
    expect: ["Lifecycle of a pull request"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Respond to review feedback by clarifying decisions, revising code where appropriate, and documenting resolutions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A reviewer asked why a value at the boundary is accepted

A developer opens a pull request that changes how the report script rounds money amounts. The reviewer leaves four comments. Two ask for a clearer function name and a test. One asks why the author chose to round half up instead of using the bank rounding rule. The fourth asks for a change that the author disagrees with, because it would break the export format that a partner depends on. The team lead wants every comment answered, the decisions written down, and the reason for each choice visible to the next person who reads the file. This lesson covers how to answer review feedback in three ways: clarify, revise, or document a decision, and how to keep that record useful.

## Clarification, revision, and recorded decisions

### Three kinds of response

The syllabus asks you to respond to review feedback by clarifying decisions, revising code where appropriate, and documenting resolutions. Each review comment gets one of three responses:

- **Clarify**: you explain the reason for the current code. This fits a question such as "why is this loop here?" The code stays the same, and the explanation shows the reviewer that the choice was deliberate.
- **Revise**: you change the code and say which commit contains the change. This fits a comment that points to a real defect, a missing test or an unclear name.
- **Document a decision**: you keep the code, state the reason, and record the outcome. This fits a comment that conflicts with a requirement, such as the export format in the scenario.

A reply should name the response type, so the reviewer knows what to check next. "Revised in the second commit" is clear. "OK" is not.

### The Developer's Guide workflow

The Python Developer's Guide describes the lifecycle of a pull request. When reviewers start adding comments, the author addresses them by switching to the branch, making changes and pushing new commits. The guide also says that the pull request should keep its commit history readable for reviewers, so an author should avoid rewriting history while a review is in progress unless the project asks for it. Continuous integration checks run again after each push. The guide asks contributors to keep those checks green.

Small, separate commits help here. A reviewer can see which commit answers which comment, and can check only the new commit. A single large commit that changes everything hides the connection between comment and fix.

### Documenting the decision

A decision that is not written down returns in the next review. Record the decision in the place where the next reader will look. For a single code choice, a short comment above the code is useful. For a choice that affects several files or future work, write a note in the pull request, or in the issue, and link to it from the code. The note should state the question, the options that were considered, the choice, and the reason. It should be short enough to read in a minute.

The same rule applies when the reviewer and the author cannot agree. The author writes the reason, the reviewer replies, and the team lead or the maintainer decides. The final decision is recorded, even if the code stays as the author first wrote it.

## Replay a boundary decision from a review thread

The first example shows the rounding function before the review. The reviewer asks for three changes, and the author answers each one.

```python
from decimal import Decimal, ROUND_HALF_UP

def money(amount_text):
    return Decimal(amount_text).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
```

Trace the review thread:

1. **Comment 1, name:** the reviewer asks for a clearer name. The author revises the name to `parse_money_amount` and says so in the reply: "Revised in commit 2, renamed to `parse_money_amount`."
2. **Comment 2, test:** the reviewer asks for a test on a value that ends in five. The author adds a test and answers: "Revised in commit 3, added a test for 2.345 and 2.355." The new test shows that 2.345 becomes 2.35 and 2.355 becomes 2.36 under half-up rounding.
3. **Comment 3, rounding rule:** the reviewer asks why half-up rounding was chosen. The author clarifies: "The partner export expects half-up rounding, as stated in the export specification. Bank rounding would change totals by a cent on some invoices." This is a clarification, and the code does not change.
4. **Comment 4, format:** the reviewer asks for a change that would add a currency symbol to the output. The author documents a decision: "Not changed. The partner parser reads plain numbers, so a symbol would break the import. The decision is recorded in the export notes in the issue, linked from the function."

The author then adds the decision to a short comment above the function:

```python
def parse_money_amount(amount_text):
    # Decision (see issue #41): half-up rounding to 2 places, plain numbers only.
    # The partner import reads plain numbers, so no currency symbol is added.
    return Decimal(amount_text).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
```

The comment gives the next reader the reason for the code, and the issue holds the full record. A later developer who wants a currency symbol sees the decision before changing the output.

The test that the reviewer asked for can be checked directly:

```python
import unittest

class TestParseMoneyAmount(unittest.TestCase):
    def test_half_up_rounding(self):
        self.assertEqual(str(parse_money_amount("2.345")), "2.35")
        self.assertEqual(str(parse_money_amount("2.355")), "2.36")
```

Trace the assertions. `Decimal("2.345")` quantized to two places with `ROUND_HALF_UP` gives `2.35`, because the digit after the second place is 5 and the rule rounds away from zero for positive values. `Decimal("2.355")` gives `2.36` by the same rule. Both assertions pass, and the test documents the behaviour that the partner needs.

## Comparison: response types

| Response | When to use | What the author writes | What changes |
|---|---|---|---|
| Clarify | the reviewer asks why | the reason, with a link to the requirement | no code change |
| Revise | the reviewer points to a defect or gap | the commit that answers the comment | code, tests or names |
| Document a decision | the change conflicts with a requirement | the question, the options, the choice and the reason | a note in the code or the issue |

## Link a review reply to its boundary fixture

The [Python Developer's Guide pull request workflow](https://devguide.python.org/getting-started/pull-request-lifecycle/#how-to-review-a-pull-request) describes specific review and communication practices. Apply them to a sample rate limit that allows exactly four requests per batch.

```python
def allowed_batch_size(size):
    return 0 <= size <= 4

assert allowed_batch_size(4)
assert not allowed_batch_size(5)
assert not allowed_batch_size(-1)
print(allowed_batch_size(4))
```

A fitted reply could read, “The limit counts admitted requests, so a batch of four is valid and a batch of five is rejected. I added both cases to the test and kept the configured threshold at four.” That statement documents the decision, the affected interface, and how the reviewer can reproduce it. If the feedback instead changes the policy, revise the expectation and the implementation together. Mark the review resolved only after verifying that the new evidence matches the agreed rule. Include a direct reference to the test or symbol so the decision remains findable after the thread is collapsed.

## Make the final rationale verifiable

1. **Answering with a bare "done".** The reviewer cannot see which commit or which change answers the comment.
2. **Ignoring a comment because it is not important.** Reply even when you decline the change, and give the reason.
3. **Rewriting history during review.** Readers lose the link between comments and commits. Add commits, unless the project asks for a rewrite.
4. **Recording a decision only in a chat.** Chat history is hard to find. Put the decision in the pull request, the issue or the code.
5. **Overriding a reviewer without an explanation.** Explain the requirement, and ask the maintainer to decide if the disagreement continues.

## Trace clarification, revision, and recorded decisions for the exam

- Classify a reply to a review comment as a clarification, a revision or a documented decision.
- Choose the place where a decision should be recorded, based on how many files and people it affects.
- Explain why small commits make responses to review comments easier to check.
- Recognise a clear response that names the change and the reason, and a vague one that does not.

## Review the clarification, revision, and recorded decisions contract

- Each review comment needs a response: clarify, revise, or document a decision.
- Name the response type and point to the commit or the note that holds the answer.
- Small, separate commits make each response easy to check.
- Record decisions where the next reader will find them: in the code, the pull request or the issue.
- Disagreements are settled by stating the requirement and asking the maintainer to decide.
- The final record should explain why the code is the way it is.
