---
id: pcet-l-014
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.4
lang: en
title: Triage static analysis findings with evidence
summary: Investigate each checker finding against code and tests, then fix confirmed risks or document a narrow, justified exception.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/ast.html
  title: ast, Abstract syntax trees
  checked: '2026-12-13'
  expect:
  - The ast module helps Python applications to process trees of the Python abstract syntax grammar
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - supports test automation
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
A municipal data team runs a static checker on a Python 3 import job before each monthly release. The report contains a likely undefined name, a warning about an unused import, and several style notices. The release engineer needs to fix the genuine defect, assess lower-risk findings, and show that the changes did not alter file processing.
:::

## What you need to know

### Static analysis examines code without running the target path

Static analysis inspects source or related artifacts to identify suspicious patterns. It can detect syntax problems, some undefined names, unused imports, inconsistent formatting, and other rule-defined concerns before a particular execution encounters them. A tool may parse source into an abstract syntax tree, inspect tokens, or apply additional semantic checks. The exact findings depend on the tool, version, configuration, and available project context.

A static finding is evidence to investigate, not an automatic diagnosis. A checker may report a real defect, a maintainability risk, a project policy violation, or a false positive. A finding’s severity expresses the tool’s classification. It does not measure business impact for the team. A possibly undefined name in a production import path may be urgent; a line-length warning in a generated fixture may be low priority or explicitly excluded by policy.

Static analysis also has limits. It does not execute every branch with representative inputs and cannot prove that a result matches a user’s intent. Dynamic tests exercise runtime behavior. Review and requirements analysis determine whether that behavior is correct. Combining these methods gives better evidence than treating one report as a complete quality verdict.

### Read a report as a claim with a location

Start with the exact file, line, rule identifier, message, and tool version. Read the surrounding function and trace the referenced name or expression. Ask what condition the rule detects. Then consider the application context: is this code executed, generated, platform-specific, or constrained by an external interface? Reproduce the smallest relevant case when the message is ambiguous.

A useful triage record captures the finding, impact, decision, and follow-up. Fix a confirmed defect at its source. If the checker cannot understand an intentional pattern, document a narrow suppression with the reason and a link to the issue. Avoid disabling a rule globally to silence one local false positive. A broad suppression hides future findings in unrelated files and makes the checker less useful.

### Prioritize by risk and reach

Prioritize findings using likelihood, impact, exposure, and cost of correction. A possible crash on every file is more urgent than an unused import in a rarely run administrative script. A security-sensitive path deserves careful review even if the checker assigns a modest severity. Use the project’s policy for release-blocking categories, then apply engineering judgment to the remaining results.

Repeated findings can reveal a common cause. If many functions duplicate a fragile conversion, a shared helper may reduce risk. But mass fixes can also introduce wide regressions. Group related findings, estimate the blast radius, and make changes in reviewable units. Avoid altering unrelated behavior just because the checker report surfaced during the same run.

### Verify the fix with the right evidence

After changing code, rerun the same checker configuration and confirm that the finding is resolved for the intended reason. A warning can disappear because code was fixed, because its rule was disabled, or because the file was excluded. Inspect configuration changes as carefully as source changes. Run unit tests for changed behavior and add a focused test when a defect was not previously covered.

For data transformations, compare representative input and output. For error handling, test both successful and failing cases. For a branch-specific issue, construct inputs that reach that branch. A clean static report means the enabled rules found no reportable issue under the current configuration. It does not certify all behavior, dependencies, security properties, or requirements.

| Finding type | First investigation | Useful verification |
|---|---|---|
| Undefined or misspelled name | Trace scope and conditional branches | Execute focused tests and import the module |
| Unused import | Check whether dynamic registration relies on it | Remove it and run tests that cover registration |
| Risky exception handling | Inspect the exceptions and recovery path | Test expected and unexpected failures |
| Style or complexity warning | Compare against local standards and readability | Review the diff and run configured checks |
| False positive | Confirm the checker cannot model the valid pattern | Add a narrow documented suppression |

## How it works in practice

The checker reports that `row_count` may be undefined when the input file is empty. The author inspects the branch and confirms the value is assigned only inside the loop. The correct repair initializes the count before iteration. The team can then write a unit test for an empty file and a non-empty file.

```python
from pathlib import Path


def count_records(path: Path) -> int:
    """Count non-empty records in a UTF-8 text file."""
    row_count = 0
    with path.open(encoding="utf-8") as source_file:
        for line in source_file:
            if line.strip():
                row_count += 1
    return row_count
```

The code uses a context manager so the file is closed when processing completes or raises an exception. Initializing the counter makes the empty-file path explicit. The function returns zero for an empty file, which is a policy choice that should match the import contract. If an empty file should instead be rejected, that requirement belongs in a deliberate validation rule and a test.

A focused Python 3 test can check both the normal and boundary cases with `unittest`:

```python
import tempfile
import unittest
from pathlib import Path


class CountRecordsTests(unittest.TestCase):
    def test_counts_non_empty_lines(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "records.txt"
            path.write_text("A\n\nB\n", encoding="utf-8")
            self.assertEqual(count_records(path), 2)

    def test_empty_file_has_zero_records(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "records.txt"
            path.write_text("", encoding="utf-8")
            self.assertEqual(count_records(path), 0)
```

The team checks that the tests fail against the defective implementation and pass after the repair. It reruns the checker with the repository’s normal configuration, not an ad hoc command that omits project rules. It examines any new output as well as the resolved message. If the fix introduces a broad suppression or changes exclusions, the report alone would conceal that fact.

For the remaining style notice, the author checks the repository standard and adjusts the local line layout if that improves readability. If the code is generated or an external interface imposes the shape, the team records a narrow exception. The warning about an import is resolved only after verifying that no supported registration mechanism depends on the import side effect. A finding that looks trivial can still matter when import order initializes plugins.

The review record should identify what changed and why, the checker command or CI job, tests run, and any accepted exception. Do not claim that a static checker proved the job correct. State the narrower evidence: one suspicious path was fixed, the relevant empty and populated file cases passed, and the configured static checks completed without that finding.

:::predict The checker warning for `row_count` disappears after the team excludes `billing/parser.py` from analysis, while the empty-file test still fails. Has the defect been fixed?

**Answer:** No. The configuration hid the finding and the runtime failure remains. Restore coverage of the file, initialize the count before iteration, and rerun the same analyzer plus empty and populated file tests.
:::

```oca-lab
{
  "id": "pcet-l-014-triage-empty-file-warning",
  "type": "branch",
  "title": "Triage the empty-file analyzer finding",
  "prompt": "Use the report and runtime evidence to distinguish a source fix from a suppressed warning.",
  "trademark": "Illustrative Python testing exercise based on Python documentation.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The analyzer reports `row_count` possibly undefined when a file has no records. A developer excludes the entire parser module, and the empty-file unit test still errors. What is the correct next action?",
      "choices": [
        {
          "label": "Restore the module to analyzer scope, initialize the counter before the loop, and rerun analyzer and empty-file checks.",
          "verdict": "best",
          "outcome": "The source path is corrected and both static and runtime evidence cover the reported condition.",
          "explain": "A disappearing report caused by exclusion does not resolve a runtime failure.",
          "next": "second"
        },
        {
          "label": "Keep the exclusion because the analyzer is now clean.",
          "verdict": "avoid",
          "outcome": "The test failure remains and future findings in the parser are hidden.",
          "explain": "Check whether the finding disappeared because of code repair or scope removal."
        },
        {
          "label": "Suppress the warning on every line in the package.",
          "verdict": "avoid",
          "outcome": "A broad suppression conceals unrelated defects and does not change the empty-file behavior.",
          "explain": "Use a narrow reasoned suppression only for a confirmed tool limitation."
        }
      ]
    },
    "second": {
      "prompt": "The corrected function returns zero for an empty file and counts two non-empty lines in a fixture. What should the release note say?",
      "choices": [
        {
          "label": "State that the import job is defect-free because the analyzer is clean.",
          "verdict": "avoid",
          "outcome": "The claim extends beyond the enabled rules and tested file cases.",
          "explain": "Describe evidence precisely and retain known limitations."
        },
        {
          "label": "Report only that the warning count fell after exclusions changed.",
          "verdict": "avoid",
          "outcome": "The count does not establish a source fix and obscures the configuration change.",
          "explain": "Record source and configuration changes separately."
        },
        {
          "label": "State that the reported path was fixed, the same configured analyzer no longer reports it, and both file cases passed on the candidate revision.",
          "verdict": "best",
          "outcome": "The note states the scope and evidence without claiming that static analysis proves all behavior.",
          "explain": "Tie the claim to the exact finding, configured check, tests, and revision."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating every finding as a defect.** Read the rule and surrounding code before editing.
- **Ignoring severity and context.** Use likely impact and execution reach to prioritize work.
- **Suppressing a rule globally for one case.** Keep exceptions narrow and explain why they are valid.
- **Calling a clean report proof of correctness.** Add runtime tests for behavior and boundary cases.
- **Changing the checker configuration without review.** Inspect rules and exclusions as part of the change.
- **Fixing many unrelated warnings in one patch.** Keep the change set small enough to evaluate for regressions.
:::

:::exam-lens Exam focus
- Explain what static analysis can identify before code execution.
- Interpret a finding using its rule, location, context, and likely impact.
- Choose when to fix, investigate, or narrowly suppress a finding.
- Pair static checks with tests and review to validate a change.
:::

## Summary

- Static analysis reports rule-based concerns without exercising every runtime path.
- Findings require contextual triage because they can be defects, risks, or false positives.
- Fix confirmed problems at their source and keep justified suppressions narrow.
- Re-run the configured analyzer and test the behavior affected by a change.
- A clean report describes enabled checks, not a proof of overall correctness.

## Sources

- [Python `ast` documentation](https://docs.python.org/3/library/ast.html), checked 2026-12-13. Visible phrase: “The `ast` module helps Python applications to process trees of the abstract syntax grammar”.
- [Python `unittest` documentation](https://docs.python.org/3/library/unittest.html), checked 2026-12-13. Visible phrase: “A test case is the individual unit of testing”.
- [Python `warnings` documentation](https://docs.python.org/3/library/warnings.html), checked 2026-12-13. Visible phrase: “The warnings filter controls whether warnings are ignored, displayed, or turned into errors”.
