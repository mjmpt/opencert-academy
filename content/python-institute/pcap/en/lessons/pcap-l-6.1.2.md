---
id: pcap-l-6.1.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-6.1.2]
lang: en
title: "Debugging: syntax, runtime and logic errors, tracebacks and pdb"
summary: "The three kinds of defect, how to read a traceback from the last line upward, tracing with print and inspecting state with breakpoint() and pdb, and verifying the fix with tests."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/errors.html
    title: "Errors and Exceptions (Python tutorial)"
    checked: 2026-12-23
    expect: ["Syntax errors, also known as parsing errors", "Errors detected during execution"]
  - url: https://docs.python.org/3/library/pdb.html
    title: "The Python Debugger (pdb) (Python documentation)"
    checked: 2026-12-23
    expect: ["The typical usage to break into the debugger is to insert", "continue running without the debugger using the continue command"]
  - url: https://docs.python.org/3/library/functions.html
    title: "Built-in Functions (Python documentation)"
    checked: 2026-12-23
    expect: ["Changed in version 3.7"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Debug Python programs and identify the causes of defects"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A successful run can still produce the wrong total

A finance script prints a unit price for each line of an invoice. After a change to the import step, the script stops with a long message in the console, and the change window is at 18:00. The developer reads the message and sees a `ZeroDivisionError` at the line that divides the total by the quantity. The fix is simple once the cause is known, but the second problem is harder. A total for a different invoice is wrong, and the script gives no error at all. A reviewer asks the developer to name the kind of defect in each case, to explain how the traceback points to the cause, and to show the debugger session that found the wrong value. This lesson covers those three skills.

## Defect types, tracebacks, and inspected state

### Three kinds of defect

The syllabus asks you to distinguish syntax errors, runtime errors and logic errors. Each kind appears at a different time.

- A **syntax error** breaks the grammar of the language. The program does not run at all. The tutorial says that syntax errors, also known as parsing errors, are among the most common complaints of beginners. The parser shows the line and a marker near the place where it found the problem.
- A **runtime error** is an exception raised while the program runs. The tutorial says that errors detected during execution are called exceptions. Most exceptions are not handled by the program, so they stop it and show an error message.
- A **logic error** runs without any exception, but the result is wrong. The program does what the code says, and the code does not match the intent. Logic errors are found with tests, checks on the result, and debugging.

### Reading a traceback

A traceback starts with the words `Traceback (most recent call last)`. The frames follow, from the outermost call to the innermost one. Each frame shows a file name, a line number and the source line. The last line names the exception type and the message. Read the traceback from the bottom up. The last line tells you what went wrong. The last frame tells you where it went wrong. The frames above it show how the program got there.

The tutorial examples also show markers under the failing part of the expression. Those markers help with long lines, but the file, line and exception type are the main information.

### Tracing and inspecting state

A **trace** shows the order in which the program ran. The simplest form is a `print` call with the values of the important variables. A debugger goes further. The `breakpoint()` built-in function enters the debugger at the place where it is called. The functions reference says that `breakpoint()` lets you drop into the debugger at that point, and that its behaviour is controlled by the `sys.breakpointhook()` function.

The `pdb` reference says that the typical way to break into the debugger is to insert `breakpoint()` or `import pdb; pdb.set_trace()` at the location, and then run the program. At the `(Pdb)` prompt you can print the value of a name with `p`, step through the code, and resume normal execution with `continue`.

## Reproduce a narrow defect with known inputs

The first program contains a runtime error. The traceback below is trimmed, and the column markers are left out.

```python
def unit_price(total, qty):
    return total / qty

def line_report(lines):
    result = []
    for total, qty in lines:
        result.append(unit_price(total, qty))
    return result

print(line_report([(10, 2), (9, 0)]))
```

When the file `report.py` runs, the output is this traceback:

```
Traceback (most recent call last):
  File "report.py", line 10, in <module>
    print(line_report([(10, 2), (9, 0)]))
  File "report.py", line 7, in line_report
    result.append(unit_price(total, qty))
  File "report.py", line 2, in unit_price
    return total / qty
ZeroDivisionError: division by zero
```

Read it from the bottom:

1. The last line says `ZeroDivisionError`, so the program divided by zero.
2. The last frame is line 2, the line `return total / qty`. The division happens there, and `qty` is 0 for the second pair.
3. The frame above is line 7, which called `unit_price` with the pair from the list.
4. The first frame is line 10, the call from module level. The frames show that the call path is module, then `line_report`, then `unit_price`.

The fix is to reject zero quantities before the division, or to report the bad line. The second program has a logic error. It runs without an exception, but the result is wrong:

```python
def mean(values):
    total = 0
    for v in values[1:]:          # the slice skips the first value
        total += v
    return total / len(values)

print(round(mean([4, 6, 8]), 2))  # 4.67, but the mean is 6.0
```

Trace the function. The slice `values[1:]` gives `[6, 8]`, so `total` becomes 14. The division uses `len(values)`, which is 3, and the result is 4.666..., which rounds to 4.67. The code runs without error, so only a check on the value shows the problem. A unit test that asserts `mean([4, 6, 8]) == 6` fails.

To find the cause, use the debugger. Insert `breakpoint()` in the function, and run the program:

```python
def mean(values):
    total = 0
    breakpoint()
    for v in values[1:]:
        total += v
    return total / len(values)
```

A session at the `(Pdb)` prompt might look like this. The commands are typed after the prompt. The debugger also prints the current source line after each step, which is left out here to keep the session short:

```
(Pdb) p values
[4, 6, 8]
(Pdb) n
(Pdb) p values[1:]
[6, 8]
(Pdb) continue
```

The `p` command prints the value of an expression. The `n` command runs the next line, and `continue` runs the program to the end without the debugger. The printed slice `[6, 8]` shows that the first value is missing from the loop. The fix is to loop over `values`, not `values[1:]`. After the fix, rerun the unit test to confirm that the defect is gone and that no other test broke.

## Comparison: kinds of defect

| Kind | When it appears | Example | How to find it |
|---|---|---|---|
| Syntax error | before the program runs | missing colon after `if` | the parser message with the file and line |
| Runtime error (exception) | while the program runs | division by zero | the traceback, last line first |
| Logic error | never raised, result is wrong | slice that skips a value | tests, prints, `breakpoint()` and pdb |

## Isolate an incorrect total with a minimal test

The [Python errors tutorial](https://docs.python.org/3/tutorial/errors.html#exceptions) displays a stack traceback for an uncaught exception. The [pdb usage reference](https://docs.python.org/3/library/pdb.html#module-pdb) shows starting a script under the debugger and inspecting program state. The local fixture below addresses a logic failure whose faulty version could finish without a traceback.

```python
def total_minutes(minutes):
    total = 0
    for value in minutes:
        total += value
    return total

assert total_minutes([8, 4, 3]) == 15
assert total_minutes([]) == 0
print(total_minutes([8, 4, 3]))
```

If the faulty version wrote `total = value` inside the loop, it would return only the final value, 3. Start the script in the debugger with `python3 -m pdb report.py` in a scratch directory. Step into the helper and inspect `value` and `total` around the assignment. The desired intermediate totals are 8, 12, and 15. Compare the first unexpected intermediate value with the expression at that location. Then rerun the two assertions outside the debugger and compare the ordinary program output. The empty fixture checks initialization and a zero-iteration loop; the three-value fixture checks accumulation.

## Check the actual intermediate value before patching

1. **Reading the first line of the traceback.** The first line is only a header. Start at the bottom.
2. **Fixing the line in the first frame.** The failing line is the last frame. The earlier frames show the call path.
3. **Treating a logic error as a runtime error.** No exception is raised, so the cause is not in the traceback. Check the values.
4. **Leaving breakpoint() in the code.** It stops the program in production. Remove it after the session.
5. **Stopping after the fix.** Rerun the relevant tests, because a fix in one place can break another.

## Trace defect types, tracebacks, and inspected state for the exam

- Classify a described defect as a syntax error, a runtime error or a logic error.
- Identify the failing line and the exception type from a traceback.
- Predict the value that a `p` command or a print call shows at a given point.
- Explain why a passing run does not prove that the result is correct, and how a test or a check on the value reveals a logic error.

## Review the defect types, tracebacks, and inspected state contract

- Syntax errors stop the program before it runs, runtime errors are exceptions during execution, and logic errors give a wrong result without an exception.
- Read a traceback from the last line upward: the exception type, the failing line, then the call path.
- `print` shows values, and `breakpoint()` opens the debugger at that point.
- In pdb, `p` prints a value, `n` runs the next line, and `continue` resumes normal execution.
- Check results with tests after each fix, because a logic error is only visible in the values.
