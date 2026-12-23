---
id: jf-l-10.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-10.1]
lang: en
title: "Identifying syntax, runtime, and logic errors"
summary: "How syntax, semantic, runtime, and logic errors differ, how to read javac error messages, and how to locate logic bugs by printing values."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/getStarted/problems/index.html
    title: "Common Problems and Their Solutions (Oracle)"
    checked: 2026-12-23
    expect: ["compiler may issue a syntax error", "did not successfully compile"]
  - url: https://docs.oracle.com/javase/tutorial/essential/exceptions/definition.html
    title: "What Is an Exception? (Oracle)"
    checked: 2026-12-23
    expect: ["disrupts the normal flow", "throwing an exception"]
  - url: https://docs.oracle.com/javase/8/docs/technotes/tools/windows/javac.html
    title: "javac (Oracle)"
    checked: 2026-12-23
    expect: ["compiles them into bytecode", "Enables all recommended warnings"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A compiled report still has the wrong result

A trainee comes to your desk frustrated by two different problems in the same billing program. First, `javac` refuses to build the file and prints a line with a caret `^` pointing under a line of code, and the trainee does not know why no `.class` file appeared in the folder. Second, after fixing the missing punctuation, the program compiles and finishes with no crash, yet a 20 percent discount calculation returns the full undiscounted total of `500.0` instead of `400.0`. Separating compile-time syntax errors from runtime exceptions and silent logic errors, and knowing how to print intermediate values to trace state, turns guesswork into a repeatable debugging process.

## Syntax, runtime exceptions, and logic defects

### Syntax and semantic errors caught by javac

The `javac` compiler reads Java class and interface definitions and compiles them into bytecode `.class` files. If you mistype part of a program, such as omitting a semicolon `;`, leaving out a closing brace, or misspelling a keyword, the compiler may issue a **syntax error**.

When `javac` detects an error, it prints a diagnostic showing the file name, the line number, the error description, the offending source line, and a caret `^` pointing to the position in the line:

```text
Testing.java:8: error: ';' expected
 count++
 ^
1 error
```

In addition to syntax rules, `javac` checks basic semantic correctness, such as whether a local variable was initialized before use:

```text
Testing.java:8: error: variable count might not have been initialized
 count++;
 ^
Testing.java:9: error: variable count might not have been initialized
 System.out.println("Input has " + count + " chars.");
 ^
2 errors
```

Whenever you see compiler errors, your program did not successfully compile, and `javac` did not create a `.class` file. Always fix the earliest error first, because one missing semicolon or brace can cause cascade errors on later lines. You can also pass `-Xlint` to `javac` to enable all recommended warnings, which helps catch subtle issues even when code compiles.

Watch out for command-line problems as well: running `javac HelloWorldApp` without `.java` triggers `Class names, 'HelloWorldApp', are only accepted if annotation processing is explicitly requested`, while running `java HelloWorldApp.class` instead of `java HelloWorldApp` fails at launch because `java` expects the class name, not the filename.

### Runtime errors and exceptions

Once code compiles into a `.class` file, it runs on the Java Virtual Machine. A **runtime error** happens during execution rather than compilation. In Java, an exception is an event that occurs during the execution of a program and disrupts the normal flow of instructions.

When an error occurs inside a method (such as dividing an integer by zero, indexing past an array's bounds, or calling a method on `null`), the method creates an exception object and hands it off to the runtime system. This is called throwing an exception. The runtime system searches the call stack (the ordered list of active methods) for an exception handler that can catch the exception. If no matching handler is found, the runtime system terminates the program and prints the exception type and stack trace.

### Logic errors and debugging by printing values

A **logic error** is often the hardest bug to spot because the code compiles cleanly into a `.class` file and runs to completion without throwing an exception. The program simply computes the wrong answer because the programmer wrote the wrong formula, condition, or loop bound. Common examples include integer division (`20 / 100` evaluating to `0` instead of `0.2`), off-by-one loop bounds (`<` versus `<=`), or using `=` when `==` was intended on a `boolean`.

A simple and effective way to track down a logic error is to add `System.out.println` statements before, inside, and after critical loops or calculations to print intermediate variable values. Comparing the printed values step by step against what you expected reveals the exact line where the calculation diverges. Once you fix the logic, remove or disable the temporary trace prints.

### Comparing the three error categories

| Error type | When detected | `.class` file created? | Typical symptom | How to diagnose |
|---|---|---|---|---|
| Syntax / compile error | During `javac` compilation | No | Compiler error message with file, line, and `^` | Read the first `javac` error line and fix grammar or types |
| Runtime error (exception) | While `java` runs bytecode | Yes | Program stops mid-run with an exception and stack trace | Read exception name, message, and call stack line numbers |
| Logic error | By inspecting wrong output | Yes | Program finishes normally with incorrect results | Print intermediate variables or step through calculations |

## Verify a correct result against known input

The program below models the billing ticket from the scenario. `buggyDiscountTotal` compiles and runs without crashing, yet prints `500.0` instead of `400.0`. Printing `i`, `prices[i]`, and `multiplier` on each loop pass immediately exposes why: `discountPercent / 100` performs integer division (`20 / 100 == 0`), making `multiplier` equal to `1.0`. Switching to `100.0` in `fixedDiscountTotal` fixes the bug.

```java
public class Main {
    public static void main(String[] args) {
        int[] prices = {100, 250, 150};

        System.out.println("=== Buggy calculation trace ===");
        double buggyTotal = buggyDiscountTotal(prices, 20);
        System.out.println("Buggy total: " + buggyTotal);

        System.out.println("=== Fixed calculation trace ===");
        double fixedTotal = fixedDiscountTotal(prices, 20);
        System.out.println("Fixed total: " + fixedTotal);
    }

    static double buggyDiscountTotal(int[] prices, int discountPercent) {
        double sum = 0.0;
        for (int i = 0; i < prices.length; i++) {
            double multiplier = 1-(discountPercent / 100);
            double discounted = prices[i] * multiplier;
            System.out.println("i=" + i + " price=" + prices[i] + " multiplier=" + multiplier);
            sum += discounted;
        }
        return sum;
    }

    static double fixedDiscountTotal(int[] prices, int discountPercent) {
        double sum = 0.0;
        for (int i = 0; i < prices.length; i++) {
            double multiplier = 1.0-(discountPercent / 100.0);
            double discounted = prices[i] * multiplier;
            System.out.println("i=" + i + " price=" + prices[i] + " multiplier=" + multiplier);
            sum += discounted;
        }
        return sum;
    }
}
```

```text
=== Buggy calculation trace ===
i=0 price=100 multiplier=1.0
i=1 price=250 multiplier=1.0
i=2 price=150 multiplier=1.0
Buggy total: 500.0
=== Fixed calculation trace ===
i=0 price=100 multiplier=0.8
i=1 price=250 multiplier=0.8
i=2 price=150 multiplier=0.8
Fixed total: 400.0
```

Without the trace lines, `Buggy total: 500.0` only tells you that the discount never applied. Printing `multiplier` inside the loop pinpoints the exact expression (`1-(discountPercent / 100)`) that produced `1.0` instead of `0.8`. Once `100` changes to `100.0`, floating-point division takes place, `multiplier` prints `0.8`, and the total becomes `400.0`.

## Catch an incorrect but compilable average

Oracle's [Common Problems tutorial](https://docs.oracle.com/javase/tutorial/getStarted/problems/index.html) distinguishes compilation and runtime diagnostics. The [arithmetic tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/op1.html) shows how grouping affects evaluation. Use an expected value to detect a logic defect that produces no Java exception.

```java
final class LogicProbe {
    private static int average(int east, int west) {
        return (east + west) / 2;
    }

    public static void main(String[] args) {
        if (average(8, 4) != 6 || average(4, 8) != 6) {
            throw new AssertionError("average");
        }
        System.out.println(average(8, 4));
    }
}
```

The correct program prints six. A version missing the parentheses would compile and could produce ten on the first input. The symmetric test also checks that swapping the counts preserves the result, which the intended average requires. Start from known independent values so an accepted compilation cannot be mistaken for an accepted business result. A missing semicolon is instead a compile-time fault. An operation that throws an exception at invocation is visible during execution. Diagnose which stage failed before deciding how to reproduce it.

## Find the first failing stage before editing

- **Assuming an old .class file is your new code.** If `javac` prints errors, it does not write a new `.class` file. Running `java Main` afterward executes any older `.class` file still sitting in the directory.
- **Fixing the last compiler error instead of the first.** One missing brace or semicolon early in a file often triggers misleading errors further down. Always start from the top error.
- **Forgetting the .java extension with javac, or adding .class with java.** Compile with `javac Main.java` and run with `java Main`.
- **Confusing a logic error with a runtime error.** If a program finishes normally and prints the wrong number, no exception was thrown; inspect your formulas, conditions, and types with print statements.
- **Leaving uninitialized local variables.** Unlike fields, local variables receive no default value, so reading an uninitialized local variable fails at compile time.

## Classify defects for the exam

- Classify examples as syntax errors (missing `;`, bad braces, uninitialized local variable), runtime errors (uncaught exceptions during execution), or logic errors (compiles and runs, wrong output).
- Read a `javac` error snippet to identify the filename, line number, error type, and caret location.
- Explain why no `.class` file is produced when compilation fails.
- Identify common tool invocation mistakes such as omitting `.java` in `javac` or passing `.class` to `java`.
- Use temporary print statements inside loops or methods to isolate logic bugs such as integer division or off-by-one bounds.

## Check arithmetic independently of compilation

- Syntax and semantic errors are caught by `javac` before any `.class` file is created.
- Each `javac` error message lists the file name, line number, reason, offending line, and caret `^` marker.
- Runtime errors occur while the JVM executes bytecode, creating and throwing exception objects that terminate the program if uncaught on the call stack.
- Logic errors compile and run without crashing, yet produce wrong results due to flawed formulas, bounds, or conditions.
- Printing intermediate values with `System.out.println` is a direct, reliable way to locate where actual values diverge from expected values.
