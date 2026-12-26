---
id: ghc-l-5.2
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-5.2]
lang: en
title: "Generating unit and integration tests, edge cases, and assertions"
summary: Use GitHub Copilot to scaffold unit, integration, and end-to-end tests, surface hidden edge cases, mock dependencies, and write accurate assertions.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/tutorials/write-tests
    title: "Writing tests with GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["unit and integration tests", "edge cases", "bankaccount"]
  - url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/testing-code/generate-unit-tests
    title: "Generating unit tests (GitHub Docs)"
    checked: 2026-12-18
    expect: ["/tests", "success and failure", "edge cases"]
  - url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/testing-code/create-mock-objects
    title: "Creating mock objects (GitHub Docs)"
    checked: 2026-12-18
    expect: ["mock object", "vitest", "/tests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A payments team ships a new `BankAccount` and checkout service, but code coverage sits at 32% and CI lacks tests for zero amounts, overdraft boundaries, mocked database failures, and UI error rendering. When a developer runs `/tests` with no details, Copilot generates three trivial happy-path tests that miss every failure branch. You need to guide the team on generating thorough unit, integration, and end-to-end tests with Copilot, including edge cases, mocks, and meaningful assertions.
:::

## What you need to know

### Generating unit and integration tests with Copilot

GitHub Copilot supports testing across three levels of the test pyramid:

- **Unit tests**: Validate isolated functions or classes in memory. In IDE Chat, the `/tests` slash command (or targeted natural-language prompts referencing `#file`) scaffolds test suites matching your project's runner (`pytest`, `unittest`, `jest`, `vitest`, `xUnit`, `go test`).
- **Mocking external dependencies**: For services that call databases, payment gateways, or HTTP APIs, Copilot generates **mock objects** and stubs so unit tests run deterministically offline without hitting live databases. Supplying an existing test file via `#file:path/to/example.test.ts` ensures Copilot uses your team's mocking library and setup hooks.
- **Integration and end-to-end (E2E) tests**: Copilot Chat and Agent mode can scaffold multi-component integration tests (for example, testing an API route against a test container or in-memory router) and browser E2E tests (such as Playwright or Cypress scripts that mock API responses and assert DOM rendering for loading, success, and error states).

### Identifying edge cases and writing strict assertions

A common mistake is letting Copilot generate tests that only confirm the happy path. High-value test prompts explicitly demand **both success and failure paths** and enumerate edge categories:

1. **Boundary values**: Zero (`0`), negative numbers (`-10`), maximum allowed thresholds (for example exact `1000` vs `1000.01`), empty strings, and empty arrays.
2. **Exception and error assertions**: Verify not only that an error is raised, but that the **exact exception type and message** (or HTTP status code and error payload) match specification.
3. **Null, missing, and malformed inputs**: Missing required fields, wrong types, duplicate entries, and invalid state transitions.
4. **Concurrency and ordering**: Idempotency on duplicate requests, tie-breaking in sorting, and cleanup after partial failure.

### Test-driven development (TDD) with Copilot

Copilot pairs especially well with **test-driven development**: write (or generate and verify) unit tests describing expected inputs, outputs, and exceptions *before* writing the implementation. Once you review and lock in the test assertions, ask Copilot to implement the function to satisfy those tests, then run the suite to prove every case passes. Because the tests act as executable few-shot specifications, the implementation matches edge cases far more accurately.

| Test goal | Recommended Copilot approach | Prompt detail required | Verification check |
| --- | --- | --- | --- |
| Unit tests for pure logic | `/tests` or Chat with `#file` | Target framework + success, failure, and boundary cases | Inspect assertions; verify mutation breaks a test |
| Isolating DB / API calls | Chat with `#file:existing.test.ts` | Name mocking library (`vitest`, `unittest.mock`) + failure mode | Confirm mocks are reset and error branches tested |
| E2E web UI flow | Chat / Agent mode | Specify tool (Playwright), loading/success/error UI states | Run headless browser tests against mocked/staging API |
| Test-driven development | Generate tests first -> implement second | Review and lock assertions before generating code | Watch test fail red first, then pass green |

## How it works in practice

Take a Python `BankAccount` class and generate a complete test suite covering normal operations, boundary limits, and mocked audit logging.

```python
# bank_account.py
class BankAccount:
    def __init__(self, initial_balance: float = 0):
        if initial_balance < 0:
            raise ValueError("Initial balance cannot be negative.")
        self.balance = initial_balance

    def deposit(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Deposit amount must be positive.")
        self.balance += amount

    def withdraw(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Withdrawal amount must be positive.")
        if amount > self.balance:
            raise ValueError("Cannot withdraw more than the current balance.")
        self.balance -= amount
```

Instead of typing only `/tests`, specify the framework, edge cases, and exception assertions:

```text
/tests Develop a pytest unit test suite for #file:bank_account.py.
Include:
1. Happy-path deposit and withdrawal updates to `balance`.
2. Boundary cases: `initial_balance=0`, withdrawing the exact full balance (`balance == 0` afterward), and `deposit(0)` / `withdraw(0)` raising `ValueError`.
3. Exception handling: negative initial balance, negative deposit, negative withdrawal, and overdraft withdrawal, asserting exact `ValueError` messages with `pytest.raises(..., match=...)`.
4. Parameterized tests for multiple invalid amounts using `@pytest.mark.parametrize`.
```

Copilot generates focused, verifiable tests that assert both exception class and message text:

```python
import pytest
from bank_account import BankAccount


def test_withdraw_exact_balance_leaves_zero():
    account = BankAccount(100)
    account.withdraw(100)
    assert account.balance == 0


@pytest.mark.parametrize("bad_amount", [0, -0.01, -50])
def test_deposit_non_positive_raises(bad_amount):
    account = BankAccount(50)
    with pytest.raises(ValueError, match="Deposit amount must be positive."):
        account.deposit(bad_amount)


def test_overdraft_raises_value_error():
    account = BankAccount(25)
    with pytest.raises(ValueError, match="Cannot withdraw more than the current balance."):
        account.withdraw(25.01)
```

For integration and E2E coverage (such as testing a React checkout component with Playwright), specify mocked API endpoints and assert visible error states:

```text
Using Playwright and following #file:tests/e2e/cart.spec.ts, write an E2E test for `ProductDetails` covering:
1. Mocking `/api/product/1` with HTTP 200 and asserting name, description, and formatted price render.
2. Mocking `/api/product/99` with HTTP 404 and asserting the loading indicator disappears and the error banner renders.
```

Run `pytest` and `npx playwright test` in the terminal (or let Agent mode run them after your approval) and inspect coverage gaps.

### Worked diagnostic: turn a green test file into evidence

A generated test suite can be syntactically valid and still leave important branches untested. In the BankAccount example, tests for positive deposits and withdrawals below the balance do not establish behavior for zero, a negative amount, an exact-balance withdrawal, or an overdraft. Review the implementation and list each condition that changes the result. For every condition, identify a test with an assertion that would fail if behavior were reversed or removed.

Keep expected results independent from Copilot's generated code. The exact exception messages shown in the lesson come from the supplied class. Assert those messages only when the text is part of the intended contract; otherwise, asserting exception type may be less brittle. For integration tests, distinguish the boundary being mocked from application logic being exercised. A mocked database failure should still verify the service response, while an integration test should leave enough real routing or serialization to catch wiring errors.

For TDD, review assertions before asking Copilot to implement the function. A test that only says a result is not None gives little guidance. State exact balances, status codes, or error categories where they matter. Run new tests against the current implementation first, then inspect whether each failure points to a real missing behavior rather than an incorrect generated expectation. Test output is evidence about code and assertions together, so both need review.

:::predict Evidence: the generated BankAccount suite has three passing tests, all for positive deposits and withdrawals; it has no assertions for deposit(0), withdrawing the full balance, or overdraft. Does green establish requested edge coverage?
No. It establishes only that the happy-path assertions passed. Add the listed boundary and failure cases with assertions derived from the class contract, then inspect whether each test would catch a changed boundary.
:::

:::warning Common pitfalls
- **Running `/tests` without naming framework or failure scenarios**: Unconstrained `/tests` prompts often default to a different test runner or test only valid inputs.
- **Accepting weak assertions (`assert result is not None`)**: Weak assertions pass even when values are wrong; prompt for exact value, status code, and exception message assertions.
- **Generating tests against buggy code and trusting green runs**: If Copilot derives assertions from buggy implementation lines, the tests cement the bug; verify expected outputs independently from requirements.
- **Over-mocking inside integration tests**: Mocking every internal layer in an integration test hides real serialization, SQL, or routing bugs; reserve mocks for external boundaries.
- **Forgetting to ask Copilot what edge cases are *missing***: After generating tests, run a follow-up prompt asking which boundary conditions or failure paths remain untested.
:::

:::exam-lens Exam focus
- Use Copilot (`/tests`, Chat, Agent mode, inline comments) to generate **unit tests**, **mock objects**, and **integration / E2E tests** (such as Playwright).
- Craft test prompts that specify test framework, **success and failure paths**, **boundary/edge cases** (zero, negative, exact max, null), and strict **exception/value assertions**.
- Explain how **TDD with Copilot** works (writing and reviewing unit tests first as executable context before generating the implementation).
- Identify why AI-generated test assertions must still be reviewed by developers against business requirements.
:::

## Summary

- Copilot scaffolds unit tests, dependency mocks, and integration/E2E tests rapidly when given the target framework and an exemplar file.
- Strong testing prompts explicitly request boundary values, error paths, and exact assertions rather than happy-path checks alone.
- Writing unit tests before implementation gives Copilot concrete few-shot expectations under TDD.
- Developers must inspect generated assertions and run tests to ensure failures are genuinely caught.
