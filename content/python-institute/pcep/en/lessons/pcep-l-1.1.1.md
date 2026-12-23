---
id: pcep-l-1.1.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-1.1.1]
lang: en
title: "How a Python program is structured and executed"
summary: "Lexis, syntax and semantics, the three kinds of programming errors, interpreters and compilers, and how CPython turns source code into a running program."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/introduction.html
    title: "Introduction (Python Language Reference)"
    checked: 2026-12-23
    expect: ["CPython", "interpreter"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["bytecode", "interpreted"]
  - url: https://docs.python.org/3/tutorial/interpreter.html
    title: "Using the Python Interpreter (Python Tutorial)"
    checked: 2026-12-23
    expect: ["interactive mode", "script"]
  - url: https://docs.python.org/3/library/dis.html
    title: "CPython bytecode disassembler"
    checked: 2026-12-23
    expect: ["implementation detail", "disassembler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Report: Three Different Failures in `disk_report.py`
A junior developer opens `disk_report.py` after a nightly monitoring script crashes. On run 1, Python fails before printing a single line. After fixing that line, run 2 prints half the report and crashes with a traceback. After fixing the traceback, run 3 finishes with no error at all, yet the total gigabytes are off by a factor of ten. Knowing why each failure strikes at a different stage is the foundation of Python execution.
:::

## Lexis, syntax, and semantics

Every programming language rests on three layers of rules:

- **Lexis** is the vocabulary: valid keywords (`if`, `while`, `for`), identifiers, literals, operators (`+`, `/`), and punctuation (`:`, `(`). A stray character that does not belong to Python's vocabulary, such as `$` outside a string literal, violates lexis.
- **Syntax** is the grammar: how valid tokens combine into statements. `print("hello")` is valid syntax; `print("hello"` leaves a parenthesis open and breaks grammar even though every symbol is valid.
- **Semantics** is the meaning: what a syntactically valid statement actually does at runtime. `"5" + 3` is grammatically valid (value, operator, value), yet Python refuses to add a string and an integer because the operation has no defined meaning.

| Error layer | What went wrong | When Python detects it | Observable outcome |
|---|---|---|---|
| Lexical | Character or token not in Python's vocabulary (for example stray `$`) | Compile step, before line 1 executes | `SyntaxError` |
| Syntactic | Valid tokens in invalid grammar (missing `:` or `)`) | Compile step, before line 1 executes | `SyntaxError` |
| Semantic (runtime) | Valid grammar with an invalid operation at runtime (`"5" + 3`, `10 / 0`, undefined name) | While executing that exact line | Exception (`TypeError`, `ZeroDivisionError`, `NameError`) |
| Semantic (logic) | Valid program that computes the wrong answer | Never flagged by Python | Wrong output with exit code `0` |

## Compilation, interpretation, and how CPython executes code

Processors run machine code, not source text. A **compiler** translates code into another representation, such as a native executable or bytecode. An **interpreter** runs instructions from source or an intermediate representation. A runtime can use both approaches.

| Aspect | Compiled model | Interpreted model |
|---|---|---|
| Translation moment | Ahead of time for a native executable | May compile the source internally before executing it |
| Separate build step | Required | Not required |
| Distribution | Ship compiled executable | Ship source; target machine needs interpreter |
| Error discovery | Build catches grammar and some type errors | May catch grammar errors before executing the code and raise runtime exceptions during execution |

Python is commonly described as interpreted. **CPython**, the reference implementation, typically compiles the source code into **bytecode**, then executes bytecode instructions. It may cache bytecode for imported modules as `.pyc` files under `__pycache__`.

```oca-walkthrough
{
  "id": "pcep-l-1-1-1-cpython",
  "mode": "flow",
  "platform": "CPython Reference Interpreter",
  "title": "How CPython moves from source text to runtime output",
  "caption": "Why SyntaxError stops execution before line 1 while TypeError and NameError happen mid-run.",
  "trademark": "Illustrative execution diagram. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "nodes": [
    { "id": "src", "role": "Input", "label": "disk_report.py" },
    { "id": "parse", "role": "Stage 1", "label": "Lexer & Parser" },
    { "id": "bc", "role": "Intermediate", "label": "Bytecode" },
    { "id": "pvm", "role": "Stage 2", "label": "Python Virtual Machine" }
  ],
  "edges": [
    { "from": "src", "to": "parse", "label": "tokenize & parse" },
    { "from": "parse", "to": "bc", "label": "compile" },
    { "from": "bc", "to": "pvm", "label": "execute" }
  ],
  "steps": [
    {
      "label": "1. Lexical & syntax check across the whole file",
      "note": "A missing colon or stray $ anywhere in the file triggers SyntaxError here. Line 1 never runs.",
      "activeNodes": ["src", "parse"],
      "activeEdge": "src->parse",
      "states": { "parse": "SyntaxError check" },
      "badge": "Zero output produced if Stage 1 fails"
    },
    {
      "label": "2. Compile valid AST into bytecode",
      "note": "Once grammar is valid, CPython compiles instructions into compact bytecode for its virtual machine.",
      "activeNodes": ["parse", "bc"],
      "activeEdge": "parse->bc",
      "states": { "bc": "bytecode ready" },
      "badge": "CPython can cache imported bytecode under __pycache__"
    },
    {
      "label": "3. Execute bytecode instruction by instruction",
      "note": "Runtime exceptions (NameError, TypeError, ZeroDivisionError) happen only when execution reaches the offending line.",
      "activeNodes": ["bc", "pvm"],
      "activeEdge": "bc->pvm",
      "states": { "pvm": "running statements" },
      "badge": "Earlier print() calls succeed before a later line raises an exception"
    }
  ]
}
```

You can interact with CPython in **interactive mode** (running `python` with no filename to test one statement at a time) or **script mode** (running `python disk_report.py` to execute a saved file top to bottom).

## Annotated walkthrough of the three bugs

First, a missing colon on the `for` header causes CPython's compile phase to stop with `SyntaxError` before `disks` or `total` is even assigned:

```python
disks = {"sda": 120, "sdb": 480}
total = 0
for name in disks
    total = total + disks[name]
print("Total GB:", total)
```

Second, adding the colon allows compilation to succeed. `Total GB: 600` prints normally, and only then does line 6 fail with `NameError` because `count` was never defined:

```python
disks = {"sda": 120, "sdb": 480}
total = 0
for name in disks:
    total = total + disks[name]
print("Total GB:", total)
print("Average:", total / count)
```

Third, once `count = len(disks)` is defined, the script exits cleanly. If the source units were tens of gigabytes instead of single gigabytes, Python has no way to detect that mismatch: only human verification or automated tests catch a **logic error**.

:::predict Predict before running: if line 1 is `print("ok")` and line 50 has `print("broken"`, what prints?
Nothing prints. CPython parses the entire file before executing line 1, so the unclosed parenthesis on line 50 triggers a `SyntaxError` during compilation and line 1 never executes.
:::

## Browser code workbench: diagnose and fix real Python errors

Edit the code below directly in your browser (zero local setup required) and click **Run & Check**. Observe how fixing the lexical/syntax bug reveals the runtime `TypeError`, and how converting types produces the expected output `600`.

```oca-lab
{
  "id": "pcep-l-1-1-1-code",
  "type": "code",
  "lang": "python",
  "file": "disk_report.py",
  "title": "Fix lexical, syntax, and runtime type errors in a disk total script",
  "prompt": "The snippet below has three bugs: a stray '$' lexical error, an unclosed parenthesis, and string-plus-int TypeError. Fix all three so the script prints 600.",
  "trademark": "Browser-based Python syntax and runtime validator. Python is a registered trademark of the Python Software Foundation.",
  "starter": "$sda = \"120\"\nsdb = 480\ntotal = sda + sdb\nprint(total",
  "hint": "Remove '$', convert sda with int(sda) (or make sda = 120), and close the parenthesis on print(total).",
  "diagnostics": [
    { "match": "\\$", "why": "Lexical error: '$' is not a valid identifier character in Python. Remove '$' before sda." },
    { "match": "print\\([^)\\n]*$", "why": "Syntax error: the opening '(' in print(total is never closed. Add ')' at the end." }
  ],
  "tests": [
    {
      "name": "No lexical or syntax errors and prints 600",
      "mustMatch": "^\\s*total\\s*=.*\\bsda\\b.*\\bsdb\\b|^\\s*total\\s*=.*\\bsdb\\b.*\\bsda\\b",
      "expectOutput": "600",
      "okMsg": "Clean compilation and runtime execution: printed 600.",
      "failMsg": "Calculate total from sda and sdb, then print exactly 600 without runtime errors."
    }
  ]
}
```

## Verify three separate stages before accepting a disk report

The Python reference explains the language and distinguishes it from a particular implementation. The [CPython disassembler reference](https://docs.python.org/3/library/dis.html#module-dis) gives a vendor example that defines a small function and calls `dis.dis()` to inspect it. The example below applies that same documented pattern to the disk total. The function, numbers, and check are course examples. Run the script with CPython outside the browser workbench.

```python
import dis

def disk_total(first, second):
    return first + second

dis.dis(disk_total)
assert disk_total(120, 480) == 600
```

Defining the function creates a function object. Calling `dis.dis(disk_total)` shows instructions for its body without adding the disks. Calling `disk_total(120, 480)` runs the body and returns `600`. The output from the disassembler includes an instruction listing. Its exact instructions and formatting can change with the CPython release, so a report test should assert the numeric result. A bytecode cache is also separate from the compilation step. CPython can execute code after compiling it in memory. Running the report as the main script does not require the report to appear as a `.pyc` file.

Suppose the first run in the incident has an open parenthesis in a print statement. Running the first, valid line by itself in an interactive session can print a status message. That observation says nothing about whether the original file can compile. In script mode CPython works with the whole submitted file as one unit. Compare the behavior by submitting a simple expression such as `120 + 480` at the interactive prompt and placing the same expression alone in a script. The prompt displays `600`. The script needs a print statement to display it.

Once the file compiles, compare an ordinary run with a run whose first capacity is the text `"120"`. Expect the string case to raise `TypeError` on addition. The script still reaches any output statements before the failing addition. This test answers whether the program reached the arithmetic. It does not answer whether the capacities use the same units. For the third check, choose a pair whose result is established independently. Confirm the units, the total, and the number of records. A successful process can still give a total of 60 when the ticket calls for 600. An independent expectation can catch that discrepancy.

The browser workbench exercises a subset of Python and simulates particular errors. Use the vendor interpreter for version-specific diagnostics and for imports such as `dis`.

:::warning Subtle traps on PCEP-30-03
- **Calling every crash a syntax error**: `TypeError`, `NameError`, and `ZeroDivisionError` are runtime exceptions arising from syntactically valid code.
- **Assuming syntax errors wait for their line to run**: a syntax error on the last line blocks line 1 from executing.
- **Assuming "no traceback" means correct logic**: logic errors finish silently with exit status `0`.
- **Reading a traceback top-down**: jump to the bottom line first to read the exception class and message, then trace upward to the offending line.
- **Forgetting CPython's bytecode step**: Python is an interpreted language whose reference CPython runtime compiles source to bytecode before interpreting it.
:::

:::exam-lens PCEP objective 1.1.1 checklist
- Distinguish lexis, syntax, and semantics and classify concrete errors into each layer.
- Contrast ahead-of-time compilation with interpretation (build step, distribution, error discovery).
- Trace CPython's two steps: source -> bytecode -> virtual machine execution.
- Distinguish interactive mode from script mode and recognize silent logic errors.
:::
