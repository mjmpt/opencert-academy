---
id: lpiweb-l-002
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-031.1
lang: en
title: Use tests and version control to make changes reviewable
summary: Build confidence in a small feature with repeatable tests, debugging evidence, and a focused version control
  history.
origin: ai-draft
sources:
- url: https://www.lpi.org/our-certifications/test-wde-objectives/
  title: Web Development Essentials exam objectives (LPI)
  checked: '2026-12-13'
  expect:
  - software development
  - testing
- url: https://docs.python.org/3/tutorial/
  title: The Python Tutorial
  checked: '2026-12-13'
  expect:
  - for Statements
  - if Statements
- url: https://git-scm.com/docs/git
  title: Git reference manual
  checked: '2026-12-13'
  expect:
  - Basic Snapshotting
  - commit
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
A community health nonprofit maintains a page listing appointment locations. A deployment adds a new location, but the page unexpectedly omits locations whose postal codes begin with zero. The developer needs to find the faulty assumption, prevent a recurrence, and give the reviewer a clear record of the correction.
:::

## What you need to know

### Tests answer specific questions

A test is an executable check of expected behavior. It may inspect one function, a group of components, or an application connected to other services. A unit test commonly checks a small unit in isolation. An integration test checks that components work together. An end-to-end test exercises a user-visible flow through much of the application. These labels describe scope, and teams sometimes use them differently, so inspect what a particular test actually executes.

A useful test identifies input, action, and expected result. The postal code is an identifier, not a quantity for arithmetic. If a location record contains `"01234"`, the display should preserve its leading zero. The test should assert the displayed string, not merely that the page loaded. A test that checks only a status code may miss a content defect.

Tests do not prove that software is free of defects. They provide evidence for specific cases and protect behavior already described by those cases. Test names should state the rule being checked. For example, “preserves leading zero in postal code” communicates more than “location test.” When a bug reaches production, a regression test captures the failure before the code is changed. The developer can then confirm the test fails for the faulty behavior and passes after the correction.

### Debug with evidence

Debugging is a process of narrowing the cause. Reproduce the problem with the same input, inspect the path that transforms it, and compare actual values with expected values. In JavaScript, an accidental numeric conversion can remove leading zeros. In Python, converting a string such as `"01234"` to an integer also changes its representation. The correct model depends on meaning: identifiers should generally remain strings, while values used for arithmetic should use numeric types.

A developer can use a debugger, logging, a browser console, or a small test to inspect intermediate values. Temporary diagnostics should avoid exposing personal or sensitive data. Remove unnecessary logging before release and keep useful error reporting proportionate. Reproduction steps should include the browser or runtime context, the input shape, and the observable result, without putting confidential records in an issue.

### Version control records change

Version control stores a history of project changes and supports comparison between versions. In Git, the working tree contains current files, the index stages selected changes, and a commit records a snapshot with metadata and a message. `git status` reports the relationship between these areas. `git diff` helps inspect unstaged changes; staged changes need their own review. A commit can group related edits, but its presence does not mean tests passed or the change was approved.

A branch lets work proceed under a separate name. Teams use branches with different policies, and a branch alone does not provide review or testing. A pull request or merge request is a collaboration mechanism for discussing changes; it is not a Git object requirement. A remote is a repository location used for sharing. Pushing sends local commits to a remote, subject to access and policy. Fetching updates remote tracking information without necessarily integrating it into the current branch.

### Make a reviewable change

Keep a change focused so that the reviewer can connect it to one request. Separate unrelated formatting or cleanup when it obscures the behavior under review. Before staging, inspect `git status` and the diff. After staging, inspect the staged diff too. This catches accidental files such as local configuration, debug output, test artifacts, or data exports. Do not commit credentials or private user data.

A clear commit message describes the change in concrete terms. “Preserve postal codes as text” explains intent better than “update.” Include operational context in the review description: what failed, what changed, how it was checked, and any deployment impact. The history then serves maintenance rather than just satisfying a workflow gate.

| Check | Evidence it provides | What it does not establish |
|---|---|---|
| Unit test | A small rule behaves for selected cases | Full application behavior |
| Integration test | Connected components cooperate for selected paths | Correctness for every input |
| Browser check | A rendered page can be inspected in context | Behavior in every browser or data condition |
| Diff review | Which source changes are proposed | That the program works as intended |
| Commit history | A durable record of grouped changes | Approval or successful deployment by itself |

## How it works in practice

The developer reproduces the defect with a harmless fixture:

```python
location = {"name": "North Clinic", "postal_code": "01234"}
assert location["postal_code"] == "01234"
```

This simple assertion documents the data contract. The production defect may occur in a template or API serializer, so the developer adds a test at the layer where the conversion happens. If the page uses JavaScript, the test should inspect the rendered value and verify that the postal code remains text. The Python fragment above illustrates the meaning of the field and can be run with Python 3; it is not a substitute for testing the application’s actual rendering code.

The developer checks how the field is parsed. If code converts it to a number, they remove that conversion and preserve the original string. They run the focused regression test first, then the project’s broader test command. They also check the browser page with the fixture and inspect the console. If a test fails, they read the assertion and trace the data before changing unrelated code.

For the Git review, the developer runs `git status`, then `git diff`, and stages only the intended source and test files. After staging, they inspect `git diff --cached` to confirm no fixture containing real patient details was included. They create a commit with a message describing the preserved identifier behavior. In the review description, they note the failure mode, the regression test, and the browser verification. The reviewer can compare the source and results against the issue.

After merge and deployment, the team checks a location with a leading-zero code in the live page. If the update causes another problem, the deployment owner follows the documented rollback process. Git history can help identify and compare the change, but rollback procedure depends on the application’s release method. A database migration, for example, may need a separate recovery plan.

:::predict The fixture assertion preserves postal code `01234`, but the page still displays `1234` after deployment. What does the passing assertion prove, and where should the regression check run?

**Answer:** It proves only that the fixture value is a string at that point. The conversion occurs later, so inspect the template or serializer and assert the rendered page or API response at the layer that drops the leading zero.
:::

```oca-lab
{
  "id": "lpiweb-l-002-leading-zero-regression",
  "type": "branch",
  "title": "Protect the postal-code identifier",
  "prompt": "Use the reported output and test evidence to choose the next focused check.",
  "trademark": "Original illustrative LPI Web learning exercise.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A community clinic record contains postal code `01234`. A fixture assertion passes, but the deployed page shows `1234`. Which next check gives evidence at the faulty boundary?",
      "choices": [
        {
          "label": "Repeat the fixture assertion with another location whose code starts with zero.",
          "verdict": "avoid",
          "outcome": "The fixture still proves only the source value, not what the serializer or page renders.",
          "explain": "Follow the value through the layer where the observed difference appears."
        },
        {
          "label": "Change the expected page text to `1234` so the deployment test passes.",
          "verdict": "avoid",
          "outcome": "This records the defect as expected behavior and discards the identifier’s formatting contract.",
          "explain": "Keep the expected output tied to the approved meaning of the field."
        },
        {
          "label": "Add a regression test at the serializer or rendered-page boundary and assert the exact text `01234`.",
          "verdict": "best",
          "outcome": "The check exercises the layer that converts the value and will fail if the leading zero is lost again.",
          "explain": "The existing fixture check ends before the observed conversion. Test the actual output boundary.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The boundary test fails before the fix and passes after the serializer keeps the code as text. What should be included in the review record?",
      "choices": [
        {
          "label": "The synthetic input, exact expected and actual output, focused test command, and candidate revision.",
          "verdict": "best",
          "outcome": "Another reviewer can reproduce the original failure and confirm which revision contains the correction.",
          "explain": "A useful regression record connects the requirement, input, result, and source revision."
        },
        {
          "label": "Only a screenshot of the passing page.",
          "verdict": "avoid",
          "outcome": "A screenshot does not identify the test input, build, or whether the relevant failure was exercised.",
          "explain": "Keep a reproducible test result alongside any visual evidence."
        },
        {
          "label": "A dump of real clinic location records to show production realism.",
          "verdict": "avoid",
          "outcome": "Real records expose unnecessary operational data and are not needed to prove zero preservation.",
          "explain": "Use a synthetic fixture that preserves the relevant edge case."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Testing only that a page responds.** Assert the specific content or rule that failed.
- **Treating a passing test suite as proof of no defects.** Tests cover cases that were written and executed.
- **Converting identifiers into numbers.** Keep codes and labels as strings when formatting, including leading zeros, matters.
- **Reviewing only unstaged changes.** Inspect the staged diff because it is the content the next commit records.
- **Assuming a commit means approval.** Review, policy checks, and deployment are separate workflow steps.
- **Putting real user data in fixtures or logs.** Reproduce with synthetic values and limit diagnostic details.
:::

:::exam-lens Exam focus
- Distinguish testing scopes by what they exercise.
- Relate test input and expected output to a requirement.
- Explain working tree, staging area, commit, branch, and remote at a basic level.
- Use version history and diffs to make changes easier to review.
- Recognize why tests provide evidence but cannot prove every behavior correct.
:::

## Summary

- A useful test checks a specific rule with explicit input and expected output.
- Regression tests preserve a failure case after a defect is corrected.
- Debugging narrows causes by reproducing and inspecting data transformations.
- Git commits record selected changes, while review and testing are separate checks.
- Inspect staged content and protect sensitive data before recording a change.
