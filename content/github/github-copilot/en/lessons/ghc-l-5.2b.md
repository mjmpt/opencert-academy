---
id: ghc-l-5.2b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-5.2]
lang: en
title: "Security improvements and performance optimizations"
summary: Use GitHub Copilot to detect and remediate common vulnerabilities, optimize algorithmic hotspots, and pair AI suggestions with CodeQL and benchmarking.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/analyze-security/find-vulnerabilities
    title: "Finding existing vulnerabilities in code (GitHub Docs)"
    checked: 2026-12-18
    expect: ["cross-site scripting", "sql injection", "code scanning"]
  - url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/refactor-for-optimization
    title: "Refactoring for performance optimization (GitHub Docs)"
    checked: 2026-12-18
    expect: ["performance bottlenecks", "hashmaps", "non-deterministic"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a pre-release audit of an internal analytics portal, reviewers spot two problems: a search handler constructs a SQL string by concatenating query parameters and renders usernames via `innerHTML`, and a batch reporting endpoint takes 14 seconds on 10,000 records because of nested loops and repeated database lookups. You need to use GitHub Copilot to spot and fix common security vulnerabilities and optimize performance bottlenecks while backing every change with deterministic security scans and benchmarks.

## What you need to know

### Identifying and remediating security issues with Copilot

Most newly introduced application flaws fall into well-known classes: **cross-site scripting (XSS)**, **SQL injection**, **cross-site request forgery (CSRF)**, hardcoded secrets, insecure deserialization, and missing authorization checks. GitHub Copilot Chat and Copilot code review help developers spot these patterns quickly and rewrite them using secure APIs:

- **SQL injection**: Replace string concatenation or template interpolation in queries with **parameterized queries** (`$1`, `?`, or ORM bind parameters).
- **Cross-site scripting (XSS)**: Replace unsafe DOM sinks (`innerHTML`, `dangerouslySetInnerHTML`) with safe text assignment (`textContent`) or framework-escaped templates, and validate/sanitize untrusted input.
- **Secrets and configuration hardening**: Move hardcoded keys or tokens to environment variables or secret managers, enforce TLS verification, and apply least-privilege checks before accessing user resources.

Important GH-300 boundary: GitHub explicitly notes that while Copilot Chat helps find and fix common vulnerabilities, **you must not rely on Copilot Chat alone for comprehensive security analysis**. Always pair Copilot fixes with deterministic **GitHub code scanning (CodeQL)**, **Dependabot**, and **secret scanning**.

### Suggesting performance optimizations

Existing code can pass every functional test while failing under production scale due to:

- **Inefficient algorithmic complexity**: Nested loops causing quadratic `O(n^2)` scans where a **hashmap/dictionary** (`O(1)` lookup) or mathematical sieve reduces runtime dramatically.
- **Redundant computation and N+1 queries**: Recomputing invariant values inside loops or firing one SQL query per loop iteration instead of batching or `JOIN`ing.
- **Excessive memory allocation**: Building large arrays or concatenating huge strings in memory when streaming iterators or buffered writers suffice.

When asking Copilot for performance optimizations, require **measurement before and after** (execution timing, profiler output, or `EXPLAIN ANALYZE` query plans) and verify that edge-case behavior remains identical.

| Focus area | Typical flaw | Copilot remediation pattern | Mandatory deterministic partner |
| --- | --- | --- | --- |
| XSS in frontend JS | `el.innerHTML = "Hi " + name` | Switch to `el.textContent` or safe DOM construction | CodeQL JS/TS analysis and XSS unit test |
| SQL injection | `"SELECT ... WHERE id = " + id` | Parameterized query placeholders + input validation | CodeQL taint tracking and negative SQLi test |
| Linear scan inside loop | `O(n^2)` nested array membership checks | Index into `Set` or hashmap (`dict`) for `O(1)` lookup | Benchmark comparison + equivalence tests |
| N+1 database queries | Querying child records inside `for` loop | Single batched `WHERE id IN (...)` or `JOIN` query | Database `EXPLAIN ANALYZE` + integration test |
| Prime / compute hotspot | Naive trial division per item | Precompute via Sieve of Eratosthenes or memoization | Timing harness + parity check against baseline |

## How it works in practice

Work through both problems in the scenario: first security hardening, then measurable performance refactoring.

### Step 1: Remediate XSS and SQL injection

Given an unsafe JavaScript DOM renderer and a Node SQL handler:

```javascript
// Unsafe before
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.innerHTML = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query(`SELECT id, total_cents FROM invoices WHERE user_id = '${userId}'`);
}
```

Ask Copilot Chat (attaching the file via `#file`):

```text
Analyze #file:src/portal.js for security vulnerabilities (XSS, SQL injection, missing validation).
Explain each vulnerability briefly and provide a hardened version using safe DOM APIs and parameterized SQL queries without changing valid output.
```

Copilot suggests replacing `innerHTML` with `textContent` (neutralizing HTML/script injection) and converting template interpolation into parameterized query bindings:

```javascript
// Hardened after
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.textContent = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query("SELECT id, total_cents FROM invoices WHERE user_id = $1", [userId]);
}
```

Confirm the fix by running your CodeQL scan (or GitHub Actions code scanning workflow) and adding a regression test passing `<img src=x onerror=alert(1)>` as `name` and `' OR '1'='1` as `userId`.

### Step 2: Optimize a computational or lookup hotspot

Suppose a reporting script matches 50,000 transaction records against 20,000 flagged account IDs using nested list membership (`if tx.account_id in flagged_list`), causing quadratic runtime. Prompt Copilot with profiling context and strict equivalence constraints:

```text
Optimize #file:reports/match_flagged.py for time complexity while preserving exact output order and return schema.
Include a short timing harness using `time.perf_counter()` so I can verify speedup on 50,000 records.
```

Copilot converts `flagged_list` into a Python `set` (hashmap lookup) or dictionary, reducing matching from `O(n * m)` to `O(n + m)`. Run the benchmark harness before and after, and diff the serialized output on identical test inputs so you prove the faster code produces identical results.

## Common pitfalls

- **Treating Copilot Chat security review as a substitute for CodeQL**: Chat can miss multi-file taint flows across controllers, middleware, and ORMs; always run dedicated SAST and secret scanning.
- **Accepting "optimized" code without benchmarking**: Micro-optimizations proposed by an LLM can occasionally allocate *more* memory or hurt readability without helping the real bottleneck; measure before and after.
- **Breaking subtle behavior during performance refactors**: Switching a list to a `set` silently drops duplicates or changes iteration order if you did not ask Copilot to preserve order and cardinality.
- **Forgetting that AI-generated fixes can be non-deterministic**: Running the same security prompt twice may yield different validation libraries; standardize preferred sanitizers in `.github/copilot-instructions.md`.
- **Optimizing before profiling**: Rewriting cold startup code while ignoring an unindexed SQL query wastes effort; paste profiler or `EXPLAIN` output into your prompt first.

## Exam focus

- Identify how Copilot helps detect and fix common security vulnerabilities (**XSS**, **SQL injection**, **CSRF**, hardcoded secrets) using parameterized queries, safe DOM APIs, and input validation.
- Know the boundary of Copilot Chat security checks: it assists remediation, yet **GitHub code scanning (CodeQL)** is required for thorough security analysis.
- Apply Copilot to **performance optimization** (replacing nested loops with hashmaps/sets, eliminating redundant computations, improving algorithmic efficiency) backed by benchmarking and equivalence tests.

## Summary

- GitHub Copilot identifies common flaws like XSS and SQL injection and proposes concrete fixes such as `textContent` and parameterized queries.
- Comprehensive security assurance still requires deterministic code scanning (CodeQL), Dependabot, and secret scanning alongside Copilot.
- For performance hotspots, Copilot recommends better data structures (hashmaps, sets) and algorithmic improvements when given profiler or timing context.
- Always benchmark before and after optimization and verify output parity with automated tests.
