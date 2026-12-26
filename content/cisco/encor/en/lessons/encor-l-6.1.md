---
id: encor-l-6.1
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.1]
lang: en
title: "Interpreting basic Python components and scripts for network automation"
summary: "Variables hold typed values that change through ordered execution. Lists and dictionaries model device inventories and status data. Indentation defines loop, conditional and function blocks in Python. Functions return values only when called with matching arguments. Line by line tracing predicts output more reliably than intent guessing."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python documentation)"
    checked: 2026-12-10
    expect: ["Python"]
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python documentation)"
    checked: 2026-12-10
    expect: ["defining functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A junior engineer inherits a script that logs in to switches, collects interface status and prints one line per port. The team wants the script explained before it is modified for a larger rollout. The lead reviews variables, data structures, loops, functions, imports and error handling in plain language. The lesson teaches students to read a short automation script the way an exam stem presents one: predict output, spot the failing line and name the component that controls behavior.
:::

## What you need to know

### Variables, values and expressions carry state

Python scripts store values in variables and combine them with expressions. A hostname string, a port number integer and a boolean flag each behave according to their type. Assignment binds a name to a value, while later assignment rebinds the name. String formatting and f-strings insert variables into readable output. Comments explain intent for humans and are ignored by the interpreter. Exam script reading begins by tracking values through assignments in order. A variable reassigned inside a loop changes meaning for later iterations. A variable used before assignment raises an error that stops execution. Type matters operationally when a port collected as text is compared with an integer threshold, or when input() returns a string that must be converted before arithmetic. Network scripts often store device dictionaries and interface lists, so value tracking includes container contents rather than single names. Naming the type and current value at each line is the disciplined method. It converts a confusing script into a short execution trace that predicts the printed result

### Lists, dictionaries and loops process device data

Network automation data arrives as collections. A list of hostnames preserves order for sequential device visits. A dictionary maps keys such as hostname or interface to values such as status or description, which matches device inventory thinking. A loop iterates over each item and applies the same operation, which is the core pattern in scripts that collect status from many devices. Indexing lists by position and accessing dictionaries by key retrieve individual values. Conditional statements branch on state, for example printing an alert only when oper-status differs from up. Functions group a reusable operation such as collecting one device, returning a result dictionary to the caller. Indentation defines blocks for loops, conditionals and functions, so a line indented at the wrong level changes program meaning directly. Exam stems show short scripts with one indentation or indexing fault. The answer follows from execution order rather than network knowledge. Reading the loop variable, the indent block and the return path resolves most basic script questions

### Imports, requests and libraries extend the script

The import statement loads library code, such as json for parsing data, requests for HTTP calls or a vendor library for device connection. A module exposes functions and classes that the script calls with arguments and receives return values from. Network scripts commonly send a REST request, check the HTTP status, parse JSON into dictionaries and extract fields. Error handling patterns include checking status before parsing, catching exceptions around network calls and exiting with a clear message when a required device is unreachable. Exam reading at this level rarely requires library internals. Students must recognize that an imported name is used later, that a function call with wrong argument count fails, and that a response object holds status and content attributes. A script that defines a function but never calls it produces no device output. A script that calls a function before definition in execution order can fail depending on placement. Those structural checks come before any Cisco API knowledge and often decide the answer alone

### Reading a script like an operator

A reliable reading pass uses four questions. What data enters the script and from where. What state changes as each line runs. What branch or loop repeats the work. What output or side effect leaves the script, such as a print, a file write or a device change. Network context then attaches to the exit point: a script that only prints status is read only automation, while a script that sends a PUT request changes device state and needs authorization awareness from the REST security lesson. Defensive reading also checks for hardcoded secrets, missing timeouts and broad exception handlers that hide the failing device. Exam items at blueprint level 6.1 stay basic because the objective is interpretation rather than software engineering. A stem will show variables, a loop, a conditional and a function call, then ask what prints for a given input list. Tracing values line by line in the margin is slower to describe than guessing and faster to score. The skill is execution simulation with network examples attached

## How it works in practice

The inherited status collector visits three switches, builds a result dictionary per device and prints an alert only for interfaces that are not up. The script below is the reading exercise for this lesson.

```text
devices = ["SW1", "SW2", "SW3"]
status = {"SW1": "up", "SW2": "down", "SW3": "up"}

def report(host):
    state = status[host]
    if state != "up":
        return host + " needs attention: " + state
    return host + " ok"

for device in devices:
    print(report(device))
```

Execution tracing gives the output directly. The loop visits SW1 first, the function reads the dictionary value up, the conditional does not trigger and the function returns SW1 ok. SW2 returns a dictionary value of down, the conditional triggers and the alert string returns. SW3 follows the healthy path and returns SW3 ok. Three printed lines result, with the middle line carrying the attention message. An exam variant that changes the dictionary value for SW3 or removes the return statement changes output in a way the trace predicts before any network meaning is considered.

The operator review then attaches production concerns to the traced script. Hardcoded status data would be replaced by a device library call in a real collector, timeouts and exception handling would protect the loop from one unreachable host, and secrets would move out of source code. Those concerns do not alter the basic execution trace. Keeping interpretation and production hardening as separate passes lets students answer the objective question first and discuss operational quality second, which matches how timed exam options are constructed

### Comparison

| Script component | Reading question | Common fault |
| --- | --- | --- |
| Variable assignment | What value and type does this name hold now | Use before assignment or wrong type |
| Loop and indent block | Which lines repeat for each item | Line outside the loop runs once only |
| Function definition and call | What arguments enter and what returns | Defined but never called, or no return |
| Import and library call | Which external capability is invoked here | Missing import name at call time |

:::warning Common pitfalls
- Guessing output from the intended purpose instead of tracing values in execution order.
- Missing that a line dedented out of a loop executes once after all iterations.
- Assuming a defined function runs by itself without a call site.
- Comparing a string collected value with an integer threshold without conversion.
- Hardcoding device passwords in a script that will be copied across the team.
:::

:::exam-lens Exam focus
- Trace variables, loops, conditionals and function returns to predict exact output.
- Name list and dictionary access patterns for device and interface data.
- Recognize imports, function calls and exception handling structure in short scripts.
- Separate basic interpretation from production hardening concerns such as secrets and timeouts.
:::

:::predict A script loops over interfaces with statuses `up` and `down`, appending only `up` names to a list, then prints the list length. A supplied run records three `up` statuses and one `down`. What value prints, and which operation determines it?
It prints `3`. The conditional controls which loop iterations append to the list, and the final length reflects only those matching interfaces.
:::

## Summary

- Variables hold typed values that change through ordered execution.
- Lists and dictionaries model device inventories and status data.
- Indentation defines loop, conditional and function blocks in Python.
- Functions return values only when called with matching arguments.
- Line by line tracing predicts output more reliably than intent guessing.
