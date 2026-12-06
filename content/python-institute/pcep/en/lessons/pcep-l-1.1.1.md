---
id: pcep-l-1.1.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-1.1.1]
lang: en
title: "How a Python program is structured and executed"
summary: "Lexis, syntax and semantics, the three kinds of programming errors, interpreters and compilers, and how CPython turns source code into a running program."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/introduction.html
    title: "Introduction (Python Language Reference)"
    checked: 2026-12-05
    expect: ["CPython", "interpreter"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["bytecode", "interpreted"]
  - url: https://docs.python.org/3/tutorial/interpreter.html
    title: "Using the Python Interpreter (Python Tutorial)"
    checked: 2026-12-05
    expect: ["interactive mode", "script"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A junior developer on an operations team gets a ticket: "The nightly disk report script crashes. Please fix it." She opens `disk_report.py`, runs it, and sees an error before a single line of output appears. After she fixes that, the script starts, prints half of the report, and then stops with a different kind of error. After she fixes that too, the script runs to the end, but the totals are wrong by a factor of ten. Three different problems, three different moments, three different fixes. To work out why they appear at different times, you need to know what a programming language is made of and what happens between pressing Enter and seeing output.

## What you need to know

### Lexis, syntax and semantics

Every programming language has three layers of rules.

- **Lexis** is the vocabulary: the set of valid words and symbols. In Python the lexis includes keywords such as `if` and `while`, names you invent, numbers, strings, operators such as `+`, and punctuation such as `:` and `(`. A character that is not part of the language at all, for example a stray `$` in the middle of an expression, is a lexical problem.
- **Syntax** is the grammar: how valid words may be combined. `print("hello")` follows the grammar of a function call. `print("hello"` is missing a closing parenthesis, so the words are valid but the sentence is not.
- **Semantics** is the meaning: what a correct sentence actually does. `"5" + 3` is grammatically fine, because it is a value, an operator and a value. It still has no sensible meaning, because Python does not add text to a number.

An English comparison helps. "Colourless green ideas sleep furiously" has valid words and valid grammar and still means nothing. "Ideas the sleep" has valid words and broken grammar. "Sleep ideas" with a symbol like `#@` in the middle has words that are not words at all.

### The three kinds of errors

Each layer produces its own kind of error, and they show up at different moments.

| Error kind | What is wrong | When Python notices | Typical result |
|---|---|---|---|
| Lexical | A symbol or character that is not valid in the language | Before the program starts running | `SyntaxError` |
| Syntactic | Valid words in an invalid order, such as a missing colon or bracket | Before the program starts running | `SyntaxError` |
| Semantic | Valid code that cannot do what it says, or does the wrong thing | While the program runs (or never, if it just gives a wrong answer) | An exception such as `TypeError` or `ZeroDivisionError`, or a silent wrong result |

Python reports lexical and syntactic errors in the same way, as a `SyntaxError`, and it reports them **before any line of your script runs**. This is why the junior developer saw no output at all the first time. The last kind is the dangerous one. An exception at least stops the program and prints a traceback that points at a line. A **logic error**, the factor-of-ten bug in the scenario, produces no message at all. The program does exactly what you wrote, and what you wrote was wrong.

### Interpretation and compilation

A computer's processor only understands machine code. Source code written by people must be translated. There are two classic ways.

- A **compiler** translates the whole program into machine code (or another low-level form) once, ahead of time. You then run the result. Examples of compiled languages are C and Go. The compiler finds many errors before the program ever starts, and the result usually runs fast.
- An **interpreter** reads the program and carries it out directly, instruction by instruction, each time you run it. Changes take effect immediately, with no separate build step, which makes experimenting easy. The cost is usually slower execution.

| Aspect | Compiled model | Interpreted model |
|---|---|---|
| Translation | Whole program, once, before running | Read and executed while running |
| Build step | Required | Not required |
| Distributing the program | Ship the compiled result | Ship the source, the user needs the interpreter |
| Error discovery | Many errors found before running | Some errors found only when that line runs |
| Speed | Usually faster | Usually slower |

### What Python actually does

Python is usually called an interpreted language, and the Python glossary describes it that way. The reference implementation, **CPython**, is a bit more subtle, and the language reference names it as the original and most widely used implementation. CPython works in two steps. First it **compiles** your source text into **bytecode**, a compact set of instructions for a virtual machine. Then it **interprets** that bytecode in a loop. You never have to run the first step by hand. The glossary entry for bytecode explains that this intermediate form is what makes a second run of the same module faster, because Python can keep the compiled result in `.pyc` files inside a `__pycache__` folder.

The practical consequence: syntax errors are found during the compile step, before any of your code runs. Runtime errors are found only when the interpreter reaches the line that causes them. A script can print five lines of output and then fail on line six.

You can use the interpreter in two ways. In **interactive mode** you start `python` with no file name and type one statement at a time, which is ideal for trying things out. In **script mode** you save statements in a file and run `python filename.py`, which is how real programs are run.

## How it works in practice

Take the disk report script from the scenario. This is the first version, with a syntax problem:

```python
# disk_report.py, first version
disks = {"sda": 120, "sdb": 480}
total = 0
for name in disks
    total = total + disks[name]
print("Total GB:", total)
```

The `for` line has no colon at the end. Python compiles the whole file first, finds the grammar error, reports a `SyntaxError` that points at that line, and runs nothing. Not even the first two assignments happen. Add the colon:

```python
# disk_report.py, second version
disks = {"sda": 120, "sdb": 480}
total = 0
for name in disks:
    total = total + disks[name]
print("Total GB:", total)
print("Average:", total / count)
```

Now the file compiles. The first `print` runs and shows `Total GB: 600`. On the last line, Python reaches the name `count`, which was never defined, and raises a `NameError`. This is an error that appears at runtime, after output was already produced. The program also shows a traceback that names the file and the line.

Define `count = len(disks)` before that line and the script finishes. Suppose the report must show gigabytes, but the numbers in the dictionary are in tens of gigabytes. Python has no way to know that. The output `Total GB: 600` is a perfectly valid answer to the question that was coded. This is a **semantic or logic error**, and only a person who understands the problem, or a test that checks a known result, can find it.

You can watch the difference between compile time and run time in the interactive interpreter:

```python
>>> print("start")
start
>>> print("oops"
  File "<stdin>", line 1
    print("oops"
                ^
SyntaxError: '(' was never closed
>>> 10 / 0
Traceback (most recent call last):
  File "<stdin>", line 1, in <module>
ZeroDivisionError: division by zero
```

The exact wording of the message depends on the Python version, but the class names `SyntaxError` and `ZeroDivisionError` are stable. Notice that the `SyntaxError` arrives with the statement still unfinished, while `ZeroDivisionError` needs a complete, valid statement that fails when executed.

### Where each error is found

| Moment | Error found | Fix by |
|---|---|---|
| Compile step, before any output | `SyntaxError` (lexical or syntactic) | Read the pointed line, fix the grammar |
| Run step, after some output | Exception such as `NameError`, `TypeError`, `ZeroDivisionError` | Read the traceback from the bottom |
| Never reported | Logic error, wrong result | Test with known inputs and outputs |

## Common pitfalls

- **Expecting a syntax error to appear only when its line runs.** Python checks the grammar of the entire file first. A typo on the last line of a 200-line script stops the whole script, and nothing runs.
- **Calling every error "a syntax error".** Only broken grammar and invalid symbols are syntax errors. A `TypeError` or `ZeroDivisionError` is a runtime error and comes from valid syntax.
- **Treating "no error message" as "correct program".** A program with a logic error finishes normally. Always compare output with a result you worked out by hand.
- **Saying Python is only interpreted or only compiled.** CPython compiles to bytecode and then interprets it. On an exam, "interpreter" is the answer for who executes the code, and "compiled to bytecode first" is the detail that completes the picture.
- **Reading a traceback from the top.** The most useful line is the last one: it names the error class and a short message. The lines above show the path of calls that led to it.
- **Editing the script while it runs and expecting the change to apply.** The interpreter has already compiled the file. Save, then run it again.

## Exam focus

- Define lexis, syntax and semantics in your own words and match each one to an example of what can go wrong in it.
- Tell lexical, syntactic and semantic errors apart, and say whether each is found before or while the program runs.
- Explain the roles of an interpreter and a compiler, and compare the two models in terms of when translation happens.
- Describe the path from source file to running program in CPython: source, compilation to bytecode, execution of the bytecode.
- Recognize that a program with no error message can still be wrong.

## Summary

- Lexis is the vocabulary, syntax is the grammar and semantics is the meaning of a program.
- Lexical and syntactic errors show up as `SyntaxError` before the program runs. Semantic errors show up as exceptions at run time, or as silently wrong results.
- A compiler translates the whole program ahead of time. An interpreter executes the program while it reads it.
- CPython compiles source code to bytecode and then runs the bytecode on a virtual machine.
- Interactive mode runs one statement at a time. Script mode runs a saved file from top to bottom.
- Reading the last line of a traceback is the fastest way to find out what failed.
