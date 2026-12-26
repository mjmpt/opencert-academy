---
id: genl-l-4.3
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-4.3]
lang: en
title: "Writing software components and scripts under supervision"
summary: "Agree inputs, outputs, failure policy, and acceptance checks with the senior engineer first. Write small readable functions with configuration passed in and no secrets in code. Test edges deliberately and make every skip visible with a reason and a count. Design reruns to be safe through idempotent or versioned output. Handover means contract, tests, run instructions, and owner recorded in version control."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/index.html
    title: "Python Standard Library (Python.org)"
    checked: 2026-12-10
    expect: ["python standard library"]
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-10
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The senior engineer assigns you a script that chunks policy documents for the retrieval index and writes a nightly run summary. The task looks small, which is precisely why it needs discipline: a quiet bug in chunking poisons retrieval for weeks, and an undocumented script becomes folklore nobody dares to edit. Your deliverable is the script plus the evidence that it behaves: contract, tests, logs, and a handover note.
:::

## What you need to know

### Agree the contract before writing code

A script task starts as a contract, not as an editor session. Write down the inputs with their source and shape, the outputs with their destination and format, and the rules for records that fail validation. User needs sit behind the contract: who runs the script, on what schedule, and what decision consumes its output. Boundaries matter as much as behaviour. State what the script must never do, such as touching production indexes directly or reading credentials from a file beside the code. Agree the acceptance checks with the senior engineer before implementation: sample inputs with known expected outputs, volume limits, and the log lines that prove a run succeeded. Supervision works best when the contract is explicit, because review then checks the code against agreed behaviour instead of against taste. Small scripts fail expensively when their purpose was never pinned down.

### Write small components that a reviewer can hold

Keep units small enough that one function answers one question: read records, validate a record, chunk a record, write output. Names should carry the domain language of the team, and configuration such as paths, batch sizes, and thresholds should arrive as arguments or environment values rather than constants buried in logic. Secrets never belong in code, in comments, or in test fixtures. Log progress at boundaries that matter, such as records read, records skipped with reasons, and records written, using messages a tired operator can act on at midnight. Comments explain why a decision was made, not what the next line does, since the line can speak for itself. Prefer boring, standard library approaches where they suffice, and flag any new dependency for senior approval before it enters the codebase. Readability is a safety feature: code nobody can review quickly is code nobody reviews at all.

### Test the edges and fail loudly where it matters

Testing for a script means proving behaviour on the inputs that will actually arrive, including the awkward ones. Cover the normal case, the empty case, the malformed record, the duplicated record, and the record at the size limit. Decide error policy per failure type before coding: a structurally broken input file should stop the run loudly, while a single bad record may be skipped with a logged reason and a count in the summary. Silent skipping of everything is the worst option, because the output looks complete while content is missing. Make reruns safe by designing output writing to be idempotent or clearly versioned, so running the nightly job twice does not duplicate the index. Keep test fixtures small, synthetic, and free of personal data. A test that needs production data to run is a liability dressed as rigour, and reviewers should send it back.

### Review, version control, and handover

Supervised coding ends at handover, not at the first successful run. Submit small, explainable changes with a message that states purpose, behaviour, and checks performed. Expect review comments on naming, error policy, and logging, and treat them as the training they are. Record the script in version control with its contract note, run instructions, and known limits in the repository, not in a chat thread. The handover note states how to run the script, what success looks like in the logs, what to do when it fails, and which senior engineer owns changes. Schedule the first production run with supervision available, and watch its summary against the acceptance checks. Associates earn larger components by shipping boring reliability: contracts honoured, edges tested, failures visible, and documentation that survives the author moving to another team.

### Reading the codebase before writing new code

Supervised script work starts with reading, not typing. Study neighbouring scripts for naming conventions, logging style, configuration handling, and error policy, then mirror the patterns the team already trusts. Reuse existing helpers for reading, validating, and writing records instead of minting parallel versions with subtly different behaviour. Note how secrets and environment values are supplied in this codebase, and follow that route exactly. Check how tests are structured and where fixtures live, so new tests land where reviewers expect them. If the contract for your script conflicts with an existing convention, raise it during design review rather than deviating silently in code. Small deviations compound: one script reads settings from a file, the next from arguments, and the third from a hardcoded path, until operations cannot predict any of them. Consistency is a feature users feel during incidents. The fastest way to earn trust on a new codebase is boring agreement with its established habits, visible in the first small diff.

## How it works in practice

Deliver the chunking script the supervised way. First, write the one page contract: input folder and metadata fields, chunk output format, size limits, the rule for empty or oversized records, and the nightly summary fields. Second, implement small functions for reading, validating, chunking, and writing, with configuration passed in and progress logged at each boundary. Third, test with synthetic fixtures covering a normal paragraph, an empty record, a duplicated record, and an oversized record, and confirm the summary counts match the fixtures exactly. Fourth, run the script twice against the same input and confirm the output does not duplicate. Fifth, submit for review with the contract, tests, and a short handover note, then watch the first scheduled run with the senior engineer. The script itself may be a hundred lines. The professional artefact is the bundle around it: contract, tests, logs, and ownership.

```python
# Small validation helper with an explicit skip policy (illustrative)
def clean_records(records):
    kept = []
    skipped = 0
    for record in records:
        text = record.get('text', '').strip()
        if not text:
            skipped += 1
            continue
        kept.append({'text': text, 'source': record.get('source', 'unknown')})
    return kept, skipped

samples = [
    {'text': ' Refunds are available within 30 days. ', 'source': 'policy'},
    {'text': '', 'source': 'policy'},
]
kept, skipped = clean_records(samples)
print('kept:', len(kept), 'skipped:', skipped)
```

### Comparison

| Practice | Why it matters | Associate habit |
| --- | --- | --- |
| Written contract | Review checks agreed behaviour, not taste | Inputs, outputs, failure policy, and acceptance checks agreed before coding |
| Small functions | A reviewer can verify one behaviour at a time | One question per function, domain names, configuration as arguments |
| Explicit error policy | Missing content stays visible instead of silent | Broken files stop loudly, bad records skip with logged reasons |
| Safe reruns | Nightly jobs get run twice by accident | Idempotent or versioned output, synthetic fixtures only |
| Documented handover | The script survives its author leaving | Run instructions, success signals, and owner recorded in the repository |

:::warning Common pitfalls
- Coding before agreeing the contract: Unpinned purpose produces code that solves a nearby problem. Write inputs, outputs, and failure policy first.
- Secrets and settings buried in code: Credentials in scripts leak through repositories and screenshots. Configuration arrives as arguments or environment values.
- Silent skipping of bad records: Outputs look complete while content vanished. Log every skip with a reason and count it in the summary.
- Tests that need production data: Real data in fixtures creates privacy risk and fragile tests. Use small synthetic records that mimic the shape.
- One giant change for review: Large diffs get skimmed, not reviewed. Ship small explainable changes with checks stated in the message.
:::

:::exam-lens Exam focus
- State the supervised coding sequence: contract, small components, edge tests, review, documented handover.
- Explain configuration and secrets handling, logging at boundaries, and comments that record reasons.
- Define error policy choices: stop loudly for structural failure, logged skips for single bad records.
- Require idempotent or versioned outputs so reruns are safe, with synthetic test fixtures.
:::

### Review a utility before it becomes a scheduled job

A teammate asks for a script that reads a daily export, normalizes fields, and writes records for a downstream evaluation. The initial request says only “clean the file.” That phrase leaves important behavior undefined. Ask which columns are required, how timestamps and empty values are represented, whether duplicate identifiers are possible, and what should happen when a row is malformed. Agree whether the output replaces a dated file or appends to a store. These answers form the component contract. A reviewer can then judge whether the implementation meets the request instead of guessing at intent from code.

Competing implementation proposals may both sound reasonable. One developer wants to skip malformed rows so one bad record does not stop the batch. Another wants the entire run to fail to prevent partial data from reaching evaluation. Resolve the choice against downstream risk. If partial output is allowed, record each skipped row with a reason and count, write a run summary, and ensure the consumer knows the file is incomplete. If completeness is required, validate before publishing and leave the prior approved output intact on failure. The safest behavior is the one the contract states and the tests demonstrate.

Make inputs explicit and keep configuration separate from logic. Paths, thresholds, and destination names should be passed in or read from approved configuration, not hidden in a function. Do not place credentials in source files or sample data. Use the organization's approved secret handling and grant only the needed access. A small function that validates a row, transforms it, and returns a clear result is easier to inspect than one large routine that reads files, changes records, prints status, and silently continues after exceptions.

Reruns require special thought. A scheduled job may repeat after a timeout even when the first run partly completed. Write to a temporary or versioned destination, validate the result, and publish it only after the agreed checks pass. If the process must append, use a stable record key and a documented duplicate policy. Test an empty input, a valid input, a malformed row, a missing required field, and a repeated run. Verify not only the expected output but also the exit status, diagnostic message, and whether an existing approved artifact remains safe.

The handover should let another administrator operate the component without asking its author to interpret undocumented assumptions. Include the input and output contract, supported configuration, run instructions, test evidence, known limitations, and the responsible owner in version control. Ask the senior engineer to review changes before scheduling them. A review is most useful when the diff is small and the evidence is attached. If an edge case changes the contract, update the tests and documentation together so future maintainers can see why the behavior exists.

:::predict A daily transformation job may be retried after a timeout. It writes directly into the approved output file and silently skips malformed rows. What two changes should be agreed before scheduling it?
Define and record the malformed-row policy, including visible counts and reasons or a fail-before-publish rule, then make publication safe to rerun through a validated temporary or versioned output. Test that a repeated run does not corrupt or duplicate the approved result.
:::

## Summary

- Agree inputs, outputs, failure policy, and acceptance checks with the senior engineer first.
- Write small readable functions with configuration passed in and no secrets in code.
- Test edges deliberately and make every skip visible with a reason and a count.
- Design reruns to be safe through idempotent or versioned output.
- Handover means contract, tests, run instructions, and owner recorded in version control.
