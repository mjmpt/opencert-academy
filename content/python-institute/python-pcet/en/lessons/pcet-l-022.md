---
id: pcet-l-022
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.6
lang: en
title: Using exploratory testing to investigate uncertain behavior
summary: Plan time-boxed exploration around risks, record observations, and turn confirmed findings into reproducible
  checks.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test fixture represents the preparation needed to perform one or more tests
  - A test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/random.html
  title: random, Generate pseudo-random numbers
  checked: '2026-12-13'
  expect:
  - By reusing a seed value, the same sequence should be reproducible from run to run as long as multiple threads are not running
  - The pseudo-random generators of this module should not be used for security purposes
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A nonprofit deploys a Python registration service before a large event. Scripted checks cover ordinary sign-up, but staff report that some visitors with unusual names or interrupted connections cannot finish. The release manager gives a tester one hour to investigate and needs findings that another person can reproduce before deciding whether to delay deployment.

## What you need to know

### Exploration is purposeful investigation

Exploratory testing combines learning, test design, and execution. The tester observes the product, forms a question, chooses a probe, studies the result, and adjusts the next probe. It is not random clicking. The work is guided by product risks, incomplete requirements, user reports, recent changes, and areas where the tester has little evidence.

A useful charter bounds the session. It names the feature, objective, time limit, risk or question, and constraints. For example: “Explore registration name handling for Unicode and whitespace for 30 minutes. Use the staging environment, create no real attendee records, and capture exact inputs and visible outcomes.” A charter focuses attention while leaving room to follow an unexpected clue.

Experience-based testing includes approaches such as error guessing, checklist-based testing, and exploratory sessions. Error guessing uses knowledge of common failure patterns to propose targeted checks. A checklist helps ensure known concerns are considered, but it can become stale and may miss behavior outside its list. Exploration can discover surprises but is less repeatable unless the tester records observations carefully. These approaches complement scripted tests rather than compete with them.

### Build a useful feedback loop

During a session, keep a concise activity log: time, action, result, question, and follow-up. Record actual data safely. Do not include production passwords, personal information, or secrets in a test note. Use fabricated accounts and approved staging data. When a result looks wrong, repeat it from a clean starting state and vary one condition at a time. This helps separate a real product defect from a transient environment issue or an accidental setup mistake.

A defect report should state what happened, what should have happened if known, the environment, preconditions, exact steps, and evidence. If expected behavior is uncertain, report the observation and ask the product owner to clarify the rule. Avoid labeling every surprising result a defect. The distinction between confirmed defect, usability concern, and unanswered requirement helps teams triage accurately.

Exploratory notes become more valuable when translated into durable regression coverage. Once a behavior is understood, add a focused automated test or a stable checklist item. A test should capture the confirmed rule, not every exploratory click. Retain the charter and notes where the team can find them, and link any regression test to the issue or requirement that prompted it.

### Manage randomness and reproducibility

Fuzzing and randomized input generation can uncover edge cases, but a failure is hard to diagnose if its input is lost. Python's `random` module supports pseudorandom sequences and seeding. A fixed seed can make a particular generated sequence repeat in a given runtime context, which helps reproduce a failure. Record the seed, software version, generated input, and setup. Prefer storing the actual failing case as well, because test code, generator behavior, or versions can change.

The standard `random` generator is deterministic and is not suitable for security purposes. For test data, that can be useful when repeatability is desired. For authentication tokens or other security-sensitive values, it is the wrong tool. Exploratory testers should use synthetic values and avoid generating or exposing live credentials.

Time-boxes provide a stopping point, not a guarantee of completeness. At the end, summarize areas explored, risks not covered, findings, and recommended next actions. A session that found no defect is still useful if it records the conditions investigated and the evidence available. Do not claim that a system is defect-free based on one exploratory pass.

## How it works in practice

The team tests a name normalizer that strips surrounding whitespace and preserves internal characters. The requirement is incomplete about Unicode normalization. A charter directs the tester to explore whitespace and non-ASCII input in staging. First, record the starting build and use synthetic values. Then vary a single feature at a time: leading spaces, trailing spaces, a composed accented character, and the corresponding combining sequence. Observe what the interface displays and what the test database stores, using the approved test account.

A small Python probe can make one observed rule repeatable once the product owner confirms it. Here the example only demonstrates a deterministic generated sequence for test exploration. The actual generated values are printed so a failure can be copied into a regression case.

```python
import random


def candidate_names(seed):
    generator = random.Random(seed)
    samples = ["Amina", "Renée", "山田", "O'Neil", "Zoë"]
    return [generator.choice(samples) for _ in range(5)]


seed = 20261213
values = candidate_names(seed)
print(f"seed={seed}")
for value in values:
    print(repr(value))
```

This probe is not a test oracle. It merely supplies a repeatable sample sequence for a session. The tester still compares the observed behavior with a confirmed requirement. If an issue appears, preserve the exact failing name and response, then create a focused test with that explicit input. Do not rely on rerunning a seed alone as the permanent regression check.

A corresponding `unittest` test could check a confirmed contract that trims only outer whitespace. This case is intentionally separate from Unicode normalization, which remains a product question until an owner defines it.

```python
import unittest


def normalize_name(value):
    return value.strip()


class NameNormalizationTests(unittest.TestCase):
    def test_outer_spaces_are_removed(self):
        self.assertEqual(normalize_name("  Renée "), "Renée")


if __name__ == "__main__":
    unittest.main()
```

The example assumes the owner has confirmed that trimming behavior. It does not declare how every language should be normalized. A tester should avoid silently expanding a narrow requirement into a universal rule. If stored text differs from visible text, capture both with the privacy controls required by the organization.

### Compare experience-based methods

| Method | Starting point | Best contribution | Evidence to retain |
|---|---|---|---|
| Exploratory session | Charter and observations | Adapt to new findings | Charter, activity log, reproduction steps |
| Error guessing | Risk knowledge and past failures | Target likely weak points quickly | Chosen risk and observed result |
| Checklist-based testing | Known prompts or controls | Consistent repeat coverage | Checklist version and completed items |
| Randomized probing | Generator and constraints | Broad input variation | Seed, actual failing input, runtime context |

## Common pitfalls

- **Exploring without a question.** Write a charter that names a feature, risk, and time limit.
- **Changing many variables at once.** Vary one condition and reset when practical.
- **Calling an uncertain rule a defect.** Record the observation and seek an authoritative expected behavior.
- **Keeping only a random seed.** Save the actual failing input and environment details too.
- **Using live user data in examples.** Use synthetic accounts and redact evidence before sharing.
- **Treating a clean session as proof of quality.** State the coverage limits and unresolved risks.

## Exam focus

- Distinguish exploratory, checklist-based, and error-guessing approaches.
- Select an appropriate charter for a time-limited investigation.
- Identify the evidence needed to reproduce and triage an observation.
- Explain how exploratory findings can become regression tests.

## Summary

- Experience-based testing uses skill and observations to guide deliberate probes.
- A charter bounds the session while allowing the tester to follow useful clues.
- Good notes capture inputs, environment, actions, outcomes, and uncertainties.
- Confirmed findings should lead to focused repeatable checks where appropriate.
- Randomized testing needs preserved inputs and must never use `random` for security purposes.
