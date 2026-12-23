---
id: pcap-l-6.3.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-6.3.1]
lang: en
title: "Requesting and refining AI-assisted Python code"
summary: "Writing a clear request with requirements, context, examples and constraints, using AI assistance to draft, explain, refactor, document and test code, and refining the request when the output falls short."
origin: ai-draft
sources:
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Use AI-assisted tools to draft, explain, complete, refactor, document, and test Python code."]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python documentation)"
    checked: 2026-12-23
    expect: ["Without arguments, return the list of names in the current local scope"]
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python documentation)"
    checked: 2026-12-23
    expect: ["A test case is created by subclassing unittest.TestCase"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An AI-generated parser needs a narrower contract

A developer needs a function that turns a full name into its initials for a mailing label. The label printer allows only capital letters, so the initials must be upper case. Names may contain extra spaces, and the form sometimes sends no name at all. The developer asks an AI-assisted tool for a function. The first answer works for the simple example in the request, but it returns lower-case letters and fails on an empty value. The developer does not ignore the output. The developer refines the request with the missing rules and an example, then checks the new code with tests. This lesson covers how to ask for code, how to judge the answer, and how to refine the request until the result meets the requirement.

## Prompt scope, sample data, and explicit success cases

### What the syllabus expects

The PCAP syllabus lists AI-assisted development as a skill. It expects the candidate to provide clear requirements, relevant context, examples and constraints when requesting AI assistance. It also expects the candidate to use AI-assisted tools to draft, explain, complete, refactor, document and test Python code, to evaluate the suggestions against the stated task, and to refine the prompt when the output is incomplete, incorrect or unsuitable. The last point in the list is to use AI assistance to explore alternative implementations, and to improve readability and maintainability.

The lesson does not depend on any particular tool. The same method works with any assistant. What matters is the request, the evaluation and the refinement.

### A good request has five parts

A request that gives the assistant enough information usually includes:

- **The goal**: what the code must do, in one sentence.
- **The inputs and outputs**: the types, the expected values and the edge cases, such as an empty value.
- **The constraints**: the Python version, the libraries allowed, the naming rules and the output format.
- **The context**: the surrounding code, or the function signature that must stay the same.
- **Examples**: a few input and output pairs, including one that shows the rule that is easy to miss.

Examples are the strongest part of a request. An assistant can misread a sentence, but it is harder to misread a pair of values.

### Evaluate the answer against the task

Read the answer as a reviewer. Ask whether it meets each requirement, whether the names are clear, whether the edge cases are handled, and whether it uses any function that does not exist. Run the code on the examples from the request. A tool that explains its code can help, but the explanation must match what the code really does. Check it.

### Refine the request

When the output is wrong, do not accept it and do not rewrite everything by hand at once. Add the missing rule to the request, add an example that shows the failure, and ask for a new version. Keep the requirements that were already met, so that the answer changes only where it must. Repeat until the tests pass.

## Refine a request and verify its returned code

The first request is short, and it asks only for the main behaviour:

```
Write a Python function initials(name) that returns the initials of a name.
Example: "ana maria lopez" gives "aml".
```

The draft answer is this:

```python
def initials(name):
    return "".join(word[0] for word in name.split())
```

Evaluate the draft against the full requirements. Trace the behaviour on three inputs:

1. `initials("ana maria lopez")` splits the text into `["ana", "maria", "lopez"]`, takes the first letter of each word, and returns `"aml"`. The example passes, but the label printer needs capital letters, which the request did not say.
2. `initials("  ana  maria lopez ")` also splits into three words, because `split()` without arguments ignores extra spaces. The result is `"aml"` again.
3. `initials("")` returns `""`, which is correct for an empty string. `initials(None)` raises `AttributeError`, because `None` has no `split` method. The form can send `None`, so this is a defect.

The refined request adds the missing rules and the failing example:

```
Write a Python function initials(name) that returns upper-case initials.
Example: "ana maria lopez" gives "AML".
Ignore extra spaces. Return "" for an empty value or for None.
Use Python 3.12 or later and the standard library only.
```

A refined answer looks like this:

```python
def initials(name):
    if not name:
        return ""
    return "".join(word[0].upper() for word in name.split())
```

Trace the refined code:

1. `initials("ana maria lopez")` gives `"AML"`, because each first letter is upper-cased.
2. `initials("  ana  maria lopez ")` gives `"AML"`, because `split()` ignores the extra spaces.
3. `initials("")` and `initials(None)` both give `""`, because `not name` is true for both values.

Turn the examples into unit tests, so the check is repeatable. A test case subclasses `unittest.TestCase`, and each check is an assertion:

```python
import unittest

class TestInitials(unittest.TestCase):
    def test_simple_name(self):
        self.assertEqual(initials("ana maria lopez"), "AML")

    def test_extra_spaces(self):
        self.assertEqual(initials("  ana  maria lopez "), "AML")

    def test_empty_and_none(self):
        self.assertEqual(initials(""), "")
        self.assertEqual(initials(None), "")
```

The test module makes the evaluation concrete. It also protects the code when someone else asks an assistant to change it later.

The syllabus also mentions explanation and refactoring. Once the tests pass, you can ask the assistant to explain the function, or to write a docstring that describes the input and output rules. Check the docstring against the code, because a generated docstring can describe behaviour that the code does not have.

## Comparison: first draft and refined request

| Aspect | First request | Refined request |
|---|---|---|
| Requirements | main behaviour only | case, spaces, empty and None rules |
| Examples | one example | one example plus a failing case in the tests |
| Output | lower case, fails on None | upper case, returns `""` for None |
| Verification | run the example by eye | repeatable unit tests |

## Describe a testable queue filter without sharing production data

The [official PCAP syllabus](https://pythoninstitute.org/pcap-exam-syllabus) covers iterative AI-assisted work, and the [unittest basic example](https://docs.python.org/3/library/unittest.html#basic-example) shows how a developer can verify a returned function using concrete assertions. For this request, supply synthetic records only: `[("R14", "open"), ("R16", "ready")]`. Ask for a pure Python function that returns ready labels in their original order, leaves the input unchanged, and returns an empty list when no labels qualify.

```python
def ready_labels(records):
    return [label for label, state in records if state == "ready"]

records = [("R14", "open"), ("R16", "ready"), ("R19", "ready")]
assert ready_labels(records) == ["R16", "R19"]
assert ready_labels([]) == []
assert records[0] == ("R14", "open")
print(ready_labels(records))
```

A generated draft that uses a set would discard ordering and remove repeated labels, which changes this contract. A draft that sorts could happen to agree with the first sample by coincidence. Put later labels in a deliberately unsorted order when testing a follow-up request and include duplicate labels if the contract should preserve them. Review API choices, side effects, and test coverage yourself. The example's expected result is independent of any assistant response, which makes the next iteration measurable.

## Check a generated solution against the requirement

1. **Accepting the first answer because the example passes.** The examples in a request do not cover every edge case. Check the others.
2. **Leaving out the constraints.** An assistant does not know the printer needs upper case unless you say so.
3. **Rewriting everything in one step.** Refine one requirement at a time, and keep what already works.
4. **Trusting an explanation without running the code.** An explanation can describe the intent, not the behaviour.
5. **Sending private data in a request.** Remove passwords, credentials and personal data before you paste code or records into a prompt.

## Trace prompt scope, sample data, and explicit success cases for the exam

- Write a request that states the goal, the inputs and outputs, the constraints, the context and at least one example.
- Trace an AI-suggested function on the given inputs, and find the rule it misses.
- Choose the refinement that adds the missing requirement without changing working behaviour.
- Explain how unit tests make the evaluation of AI-assisted code repeatable.

## Review the prompt scope, sample data, and explicit success cases contract

- A clear request gives the goal, inputs and outputs, constraints, context and examples.
- AI assistance can draft, explain, complete, refactor, document and test Python code.
- Evaluate each answer against the task by reading it and running it on the examples.
- Refine the request with the missing rule and a failing example, then ask for a new version.
- Turn the examples into unit tests, so the check is repeatable.
- Remove private data from prompts before you share code or records.
